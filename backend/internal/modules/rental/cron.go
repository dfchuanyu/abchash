package rental

import (
	"fmt"
	"time"

	"cloud-platform/backend/internal/farm"
	"cloud-platform/backend/internal/modules/miner"
	"cloud-platform/backend/internal/shared/db"
	"cloud-platform/backend/internal/shared/logger"

	"go.uber.org/zap"
)

type expiringRentalContract struct {
	ID         int64  `xorm:"'id'"`
	ResourceNo string `xorm:"'resource_no'"`
	MinerID    int64  `xorm:"'miner_id'"`
}

func (expiringRentalContract) TableName() string { return "rental_contracts" }

// ExpireRentalContracts terminates contracts past their end_date.
// For each expired contract:
// 1. Switch miner back to the farm's default pool (keep it running)
// 2. Release the physical miner resource (unbind from contract)
// 3. Mark contract as expired
func ExpireRentalContracts() error {
	now := time.Now()

	var contracts []expiringRentalContract
	err := db.Engine().
		Where("status = 'active' AND end_date IS NOT NULL AND end_date <= ?", now).
		Find(&contracts)
	if err != nil {
		return err
	}

	var expired, failed int
	for _, ct := range contracts {
		if err := expireSingleRentalContract(ct); err != nil {
			logger.Warn("expire rental contract failed",
				zap.Int64("contract_id", ct.ID),
				zap.Error(err),
			)
			failed++
		} else {
			expired++
		}
	}

	if expired > 0 || failed > 0 {
		logger.Info("expire rental contracts completed",
			zap.Int("expired", expired),
			zap.Int("failed", failed),
		)
	}
	return nil
}

func expireSingleRentalContract(ct expiringRentalContract) error {
	// 合约从未分配到物理矿机（分配失败或重试尚未成功）
	// 直接标记到期，无需切池/释放资源。
	if ct.ResourceNo == "" {
		_, err := db.Engine().Exec(
			"UPDATE rental_contracts SET status = 'expired', updated_at = NOW() WHERE id = ? AND status = 'active'",
			ct.ID,
		)
		if err != nil {
			return fmt.Errorf("expire unbound rental contract %d: %w", ct.ID, err)
		}
		logger.Info("rental contract expired (was unbound, no resource to release)",
			zap.Int64("contract_id", ct.ID))
		return nil
	}

	// 1. Look up the farm via the resource -> miner_resource -> farm_id
	resource, err := farm.GetMinerResourceByNo(ct.ResourceNo)
	if err != nil || resource == nil {
		return fmt.Errorf("resource not found: %s", ct.ResourceNo)
	}
	f, err := farm.GetFarmByID(resource.FarmID)
	if err != nil || f == nil {
		return fmt.Errorf("farm not found for resource %s", ct.ResourceNo)
	}

	// 2. 切换到矿场默认矿池（保持矿机运行）
	strategy, err := buildDefaultPoolStrategy(f)
	if err != nil {
		// 矿场漏配默认池或币种 — 这是配置错误，必须告警让运维补齐，不能静默放过
		logger.Error("farm missing default pool config, rental expiry blocked",
			zap.Int64("contract_id", ct.ID),
			zap.Int64("farm_id", f.ID),
			zap.String("farm_code", f.Code),
			zap.Bool("has_pool_url", f.DefaultPoolURL != ""),
			zap.Bool("has_pool_coin", f.DefaultPoolCoin != ""),
		)
		return err
	}
	if err := farm.SetMinerStrategy(&farm.SetStrategyRequest{
		No:       ct.ResourceNo,
		Strategy: strategy,
	}); err != nil {
		// 切池失败 → 保留 active，下轮 cron 重试。不释放资源、不标记到期。
		return fmt.Errorf("switch to default pool failed (will retry next tick): %w", err)
	}

	// 3. 切池成功后才释放物理矿机
	if err := farm.ReleaseMinerResource(ct.ResourceNo); err != nil {
		logger.Warn("release miner on rental expiry failed",
			zap.Int64("contract_id", ct.ID),
			zap.String("resource_no", ct.ResourceNo),
			zap.Error(err),
		)
	}

	// 4. 标记合同到期
	_, err = db.Engine().Exec(
		"UPDATE rental_contracts SET status = 'expired', updated_at = NOW() WHERE id = ? AND status = 'active'",
		ct.ID,
	)
	return err
}

// RetryUnboundRentalContracts retries miner assignment for rental contracts
// that were created but never got a physical miner (distribution failed).
// Only retries contracts older than 5 minutes to avoid conflicting with initial assignment.
func RetryUnboundRentalContracts() error {
	cutoff := time.Now().Add(-5 * time.Minute)
	var contracts []RentalContract
	err := db.Engine().
		Where("status = 'active' AND (resource_no = '' OR resource_no IS NULL)").
		Where("created_at < ?", cutoff).
		Find(&contracts)
	if err != nil {
		return fmt.Errorf("query unbound rental contracts: %w", err)
	}

	var assigned, failed int
	for _, ct := range contracts {
		rental, err := GetRentalByID(ct.RentalMinerID)
		if err != nil || rental == nil {
			failed++
			continue
		}

		userEmail := getUserEmail(ct.UserID)
		baseMiner, _ := miner.GetMinerByID(rental.MinerID)
		minerCode := ""
		if baseMiner != nil {
			minerCode = baseMiner.Model
		}

		resp, err := farm.DistributeMiner(&farm.DistributeRequest{
			ContractNo: ct.ContractNo,
			Email:      userEmail,
			FarmCode:   rental.Location,
			MinerCode:  minerCode,
		})
		if err != nil {
			logger.Warn("retry distribute for rental failed",
				zap.Int64("contract_id", ct.ID),
				zap.String("contract_no", ct.ContractNo),
				zap.Error(err))
			failed++
			continue
		}

		ct.ResourceNo = resp.ResourceNo
		if _, err := db.Engine().ID(ct.ID).
			Cols("resource_no", "updated_at").
			Update(&ct); err != nil {
			logger.Error("update rental contract resource_no on retry failed",
				zap.Int64("contract_id", ct.ID), zap.Error(err))
			failed++
			continue
		}

		assigned++
		logger.Info("unbound rental contract assigned via retry",
			zap.Int64("contract_id", ct.ID),
			zap.String("contract_no", ct.ContractNo),
			zap.String("resource_no", resp.ResourceNo))
	}

	if assigned > 0 || failed > 0 {
		logger.Info("retry unbound rental contracts completed",
			zap.Int("assigned", assigned),
			zap.Int("failed", failed),
			zap.Int("total", len(contracts)))
	}
	return nil
}

// buildDefaultPoolStrategy 根据矿场配置构造切回默认池所需的 strategy map。
// 必须包含 _bb_coin_type（否则下游 farm.SetMinerStrategy 会拒绝）。
// 失败时返回明确错误，调用方据此决定是否阻断到期流程。
func buildDefaultPoolStrategy(f *farm.Farm) (map[string]string, error) {
	if f == nil {
		return nil, fmt.Errorf("farm is nil")
	}
	if f.DefaultPoolURL == "" || f.DefaultPoolCoin == "" {
		return nil, fmt.Errorf("farm %s missing default pool config (url/coin)", f.Code)
	}
	return map[string]string{
		"_bb_coin_type": f.DefaultPoolCoin,
		"_bb_pool1url":  f.DefaultPoolURL,
		"_bb_pool1user": f.DefaultPoolUser,
		"_bb_pool1pw":   f.DefaultPoolPass,
		"_bb_pool2url":  "",
		"_bb_pool2user": "",
		"_bb_pool2pw":   "",
		"_bb_pool3url":  "",
		"_bb_pool3user": "",
		"_bb_pool3pw":   "",
	}, nil
}

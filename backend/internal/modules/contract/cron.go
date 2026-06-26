package contract

import (
	"fmt"
	"time"

	"cloud-platform/backend/internal/farm"
	"cloud-platform/backend/internal/modules/miner"
	"cloud-platform/backend/internal/modules/strategy"
	"cloud-platform/backend/internal/shared/db"
	"cloud-platform/backend/internal/shared/logger"
	"cloud-platform/backend/internal/shared/mailer"
	"go.uber.org/zap"
)

// ===== P0: 合约到期处理 =====

// ExpireContracts checks active contracts whose EndDate has passed,
// shuts down the physical miner, releases the resource, and marks the contract expired.
func ExpireContracts() error {
	logger.Info("checking for expired contracts")

	now := time.Now()
	var contracts []*miner.MinerContract
	err := db.Engine().
		Where("status = ?", string(miner.ContractStatusActive)).
		Where("end_date IS NOT NULL AND end_date <= ?", now).
		Find(&contracts)
	if err != nil {
		return fmt.Errorf("query expired contracts: %w", err)
	}

	if len(contracts) == 0 {
		return nil
	}

	var expired, failed int
	for _, ct := range contracts {
		if err := expireSingleContract(ct); err != nil {
			logger.Error("expire contract failed",
				zap.String("contract_no", ct.ContractNo),
				zap.Error(err),
			)
			failed++
		} else {
			expired++
		}
	}

	logger.Info("expire contracts completed",
		zap.Int("expired", expired),
		zap.Int("failed", failed),
	)
	return nil
}

func expireSingleContract(ct *miner.MinerContract) error {
	// 1. Shut down physical miner
	if ct.ResourceNo != "" {
		if err := farm.ShutdownMiner(ct.ResourceNo, "contract expired"); err != nil {
			logger.Warn("shutdown miner on expiry failed",
				zap.String("resource_no", ct.ResourceNo),
				zap.Error(err),
			)
		}
		// 2. Release physical miner (set back to unbound)
		if err := farm.ReleaseMinerResource(ct.ResourceNo); err != nil {
			logger.Warn("release miner resource on expiry failed",
				zap.String("resource_no", ct.ResourceNo),
				zap.Error(err),
			)
		}
	}

	// 3. Mark contract as expired
	ct.Status = string(miner.ContractStatusExpired)
	if _, err := db.Engine().ID(ct.ID).
		Cols("status", "updated_at").
		Update(ct); err != nil {
		return fmt.Errorf("update contract status: %w", err)
	}

	// 4. Notify user
	user, _ := getUserByID(ct.UserID)
	if user != nil && user.Email != "" {
		subject, body := mailer.ContractExpiredEmail(ct.ContractNo)
		mailer.SendAsync(user.Email, subject, body)
	}

	logger.Info("contract expired",
		zap.String("contract_no", ct.ContractNo),
		zap.String("resource_no", ct.ResourceNo),
	)
	return nil
}

// ===== P1: pending 合约重试分配 =====

// RetryPendingContracts retries miner distribution for contracts stuck in pending state.
// Only retries contracts older than 5 minutes (to avoid conflicting with initial assignment).
// After successful assignment, checks if the parent order can be promoted to completed.
func RetryPendingContracts() error {
	logger.Info("retrying pending contracts")

	cutoff := time.Now().Add(-5 * time.Minute)
	var contracts []*miner.MinerContract
	err := db.Engine().
		Where("status = ?", string(miner.ContractStatusPending)).
		Where("resource_no = '' OR resource_no IS NULL").
		Where("created_at < ?", cutoff).
		Find(&contracts)
	if err != nil {
		return fmt.Errorf("query pending contracts: %w", err)
	}

	if len(contracts) == 0 {
		return nil
	}

	affectedOrders := make(map[int64]bool)
	var assigned, failed int
	for _, ct := range contracts {
		hosted, _ := getHostedMinerByID(ct.HostedMinerID)
		baseMiner, _ := getBaseMinerByID(ct.MinerID)
		user, _ := getUserByID(ct.UserID)

		minerCode := ""
		if baseMiner != nil {
			minerCode = baseMiner.Model
		}
		farmCode := ""
		if hosted != nil {
			farmCode = hosted.Location
		}
		email := ""
		if user != nil {
			email = user.Email
		}

		resp, err := farm.DistributeMiner(&farm.DistributeRequest{
			ContractNo: ct.ContractNo,
			Email:      email,
			FarmCode:   farmCode,
			MinerCode:  minerCode,
		})
		if err != nil {
			logger.Warn("retry distribute failed",
				zap.String("contract_no", ct.ContractNo),
				zap.Error(err),
			)
			failed++
			continue
		}

		now := time.Now()
		ct.ResourceNo = resp.ResourceNo
		ct.Status = string(miner.ContractStatusActive)
		ct.StartDate = &now
		if hosted != nil && hosted.ContractDays > 0 {
			endDate := now.AddDate(0, 0, hosted.ContractDays)
			ct.EndDate = &endDate
		}
		if _, err := db.Engine().ID(ct.ID).
			Cols("resource_no", "status", "start_date", "end_date", "updated_at").
			Update(ct); err != nil {
			logger.Error("activate retried contract failed",
				zap.String("contract_no", ct.ContractNo),
				zap.Error(err),
			)
			failed++
			continue
		}

		assigned++
		affectedOrders[ct.OrderID] = true

		notifyContractActivated(email, ct.ContractNo, resp.ResourceNo, ct.MinerName)

		logger.Info("pending contract assigned via retry",
			zap.String("contract_no", ct.ContractNo),
			zap.String("resource_no", resp.ResourceNo),
		)
	}

	// Promote processing orders to completed if all their contracts are now active
	for orderID := range affectedOrders {
		tryCompleteOrder(orderID)
	}

	logger.Info("retry pending contracts completed",
		zap.Int("assigned", assigned),
		zap.Int("failed", failed),
		zap.Int("total", len(contracts)),
	)
	return nil
}

// tryCompleteOrder checks if all contracts for an order are assigned and promotes to completed.
func tryCompleteOrder(orderID int64) {
	order, err := getOrderByID(orderID)
	if err != nil || order == nil {
		return
	}
	if order.Status != "processing" && order.Status != "paid" {
		return
	}

	var pendingCount int64
	pendingCount, err = db.Engine().
		Where("order_id = ? AND status = ?", orderID, string(miner.ContractStatusPending)).
		Count(&miner.MinerContract{})
	if err != nil || pendingCount > 0 {
		return
	}

	now := time.Now()
	order.Status = "completed"
	order.CompletedAt = &now
	if _, err := db.Engine().ID(order.ID).
		Cols("status", "completed_at", "updated_at").
		Update(order); err != nil {
		logger.Error("tryCompleteOrder: update failed",
			zap.Int64("order_id", orderID), zap.Error(err))
		return
	}

	logger.Info("order promoted to completed after retry",
		zap.Int64("order_id", orderID))
}

// ===== P1: 充值后自动恢复 suspended 合约 =====

// ResumeSuspendedContracts checks suspended contracts and resumes them
// if the user's electricity balance can cover at least one day's fee.
type suspendedContractRow struct {
	tableName       string  `xorm:"-"`
	ID              int64   `xorm:"'id' pk"`
	ContractNo      string  `xorm:"'contract_no'"`
	UserID          int64   `xorm:"'user_id'"`
	ResourceNo      string  `xorm:"'resource_no'"`
	DailyHostingFee float64 `xorm:"'daily_hosting_fee'"`
	StrategyID      *int64  `xorm:"'strategy_id'"`
	Email           string  `xorm:"'email'"`
}

type elecAccountRow struct {
	ID      int64   `xorm:"'id' pk"`
	UserID  int64   `xorm:"'user_id'"`
	Balance float64 `xorm:"'balance'"`
}

func resumeContracts(contracts []suspendedContractRow) (int, int) {
	var resumed, skipped int
	for _, ct := range contracts {
		acct := &elecAccountRow{}
		has, _ := db.Engine().Table("electricity_accounts").
			Where("user_id = ?", ct.UserID).Get(acct)
		if !has || acct.Balance < ct.DailyHostingFee {
			skipped++
			continue
		}

		// Balance sufficient → resume contract
		if _, err := db.Engine().Exec(
			"UPDATE "+ct.tableName+" SET status = 'active', updated_at = NOW() WHERE id = ? AND status = 'suspended'",
			ct.ID,
		); err != nil {
			logger.Error("resume contract failed",
				zap.String("contract_no", ct.ContractNo),
				zap.Error(err),
			)
			continue
		}

		// Restart physical miner
		if ct.ResourceNo != "" {
			if err := farm.StartMiner(ct.ResourceNo); err != nil {
				logger.Warn("start miner on resume failed",
					zap.String("resource_no", ct.ResourceNo),
					zap.Error(err),
				)
			}
		}

		// 重新推送策略（暂停后矿机切回矿池默认账户，需要重新设置用户策略）
		if ct.StrategyID != nil && *ct.StrategyID > 0 && ct.ResourceNo != "" {
			if s, _ := strategy.GetStrategyByID(*ct.StrategyID); s != nil {
				minerConf := s.BuildMinerConf()
				if err := farm.SetMinerStrategy(&farm.SetStrategyRequest{
					No:       ct.ResourceNo,
					Email:    ct.Email,
					Strategy: minerConf,
				}); err != nil {
					logger.Warn("push strategy on resume failed",
						zap.String("resource_no", ct.ResourceNo),
						zap.Int64("strategy_id", *ct.StrategyID),
						zap.Error(err),
					)
				} else {
					logger.Info("strategy re-pushed on resume",
						zap.String("resource_no", ct.ResourceNo),
					)
				}
			}
		}

		resumed++
		logger.Info("suspended contract resumed",
			zap.String("contract_no", ct.ContractNo),
			zap.Int64("user_id", ct.UserID),
		)
	}
	return resumed, skipped
}

func ResumeSuspendedContracts() error {
	logger.Info("checking suspended contracts for auto-resume")

	// ===== 托管合约 =====
	var minerContracts []suspendedContractRow
	err := db.Engine().Table("miner_contracts").
		Select("miner_contracts.id, miner_contracts.contract_no, miner_contracts.user_id, miner_contracts.resource_no, miner_contracts.daily_hosting_fee, miner_contracts.strategy_id, users.email").
		Join("LEFT", "users", "users.id = miner_contracts.user_id").
		Where("miner_contracts.status = ?", string(miner.ContractStatusSuspended)).
		Find(&minerContracts)
	if err != nil {
		return fmt.Errorf("query suspended miner contracts: %w", err)
	}
	for i := range minerContracts {
		minerContracts[i].tableName = "miner_contracts"
	}
	minerResumed, minerSkipped := resumeContracts(minerContracts)
	logger.Info("resume suspended miner contracts completed",
		zap.Int("resumed", minerResumed),
		zap.Int("skipped", minerSkipped),
		zap.Int("total", len(minerContracts)),
	)

	// ===== 租赁合约 =====
	var rentalContracts []suspendedContractRow
	err = db.Engine().Table("rental_contracts").
		Select("rental_contracts.id, rental_contracts.contract_no, rental_contracts.user_id, rental_contracts.resource_no, rental_contracts.daily_hosting_fee, rental_contracts.strategy_id, users.email").
		Join("LEFT", "users", "users.id = rental_contracts.user_id").
		Where("rental_contracts.status = ?", "suspended").
		Find(&rentalContracts)
	if err != nil {
		logger.Error("query suspended rental contracts failed", zap.Error(err))
	} else {
		for i := range rentalContracts {
			rentalContracts[i].tableName = "rental_contracts"
		}
		rentalResumed, rentalSkipped := resumeContracts(rentalContracts)
		logger.Info("resume suspended rental contracts completed",
			zap.Int("resumed", rentalResumed),
			zap.Int("skipped", rentalSkipped),
			zap.Int("total", len(rentalContracts)),
		)
	}

	return nil
}

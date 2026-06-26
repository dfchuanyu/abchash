package contract

import (
	"fmt"
	"math/rand"
	"time"

	"cloud-platform/backend/internal/farm"
	"cloud-platform/backend/internal/modules/miner"
	"cloud-platform/backend/internal/modules/rental"
	"cloud-platform/backend/internal/modules/strategy"
	"cloud-platform/backend/internal/shared/db"
	"cloud-platform/backend/internal/shared/logger"
	"cloud-platform/backend/internal/shared/mailer"
	"go.uber.org/zap"
	"xorm.io/xorm"
)

func generateContractNo() string {
	now := time.Now()
	return fmt.Sprintf("MC%s%06d", now.Format("060102150405"), rand.Intn(1000000))
}

// AssignMinersForOrder creates contracts and distributes physical miners for a paid order.
// Called asynchronously after payment confirmation.
func AssignMinersForOrder(orderID int64) error {
	order, err := getOrderByID(orderID)
	if err != nil || order == nil {
		return fmt.Errorf("order not found: %d", orderID)
	}
	if order.Status != "paid" && order.Status != "processing" {
		return nil
	}

	items, err := getOrderItemsByOrderID(orderID)
	if err != nil {
		return fmt.Errorf("get order items: %w", err)
	}

	user, err := getUserByID(order.UserID)
	if err != nil || user == nil {
		return fmt.Errorf("user not found: %d", order.UserID)
	}

	var totalHosted, assignedCount int

	err = db.Transaction(func(session *xorm.Session) error {
		for _, item := range items {
			if item.ProductType != "hosted" {
				continue
			}

			hosted, _ := getHostedMinerByID(item.ProductID)

			for i := 0; i < item.Quantity; i++ {
				totalHosted++

				contract := &miner.MinerContract{
					ContractNo:    generateContractNo(),
					UserID:        order.UserID,
					OrderID:       order.ID,
					OrderItemID:   item.ID,
					HostedMinerID: item.ProductID,
					MinerID:       item.MinerID,
					Quantity:      1,
					Status:        string(miner.ContractStatusPending),
					MinerName:     item.ProductName,
					Hashrate:      item.ProductSpec,
					Location:      item.Region,
					ElecPriceKwh:  item.ElecPrice,
				}

				if hosted != nil {
					contract.DailyHostingFee, _ = parseFloat(hosted.HostingDaily)
					contract.DepositAmount, _ = parseFloat(hosted.Deposit)
					contract.Pool = hosted.Pool
					if hosted.ContractDays > 0 {
						endDate := time.Now().AddDate(0, 0, hosted.ContractDays)
						contract.EndDate = &endDate
					}
				}

				if _, err := session.Insert(contract); err != nil {
					return fmt.Errorf("create contract: %w", err)
				}

				baseMiner, _ := getBaseMinerByID(item.MinerID)
				minerCode := ""
				if baseMiner != nil {
					minerCode = baseMiner.Model
				}
				farmCode := ""
				if hosted != nil {
					farmCode = hosted.Location
				}

				resp, err := farm.DistributeMiner(&farm.DistributeRequest{
					ContractNo: contract.ContractNo,
					Email:      user.Email,
					FarmCode:   farmCode,
					MinerCode:  minerCode,
				})
				if err != nil {
					logger.Error("distribute miner failed, contract stays pending",
						zap.String("contract_no", contract.ContractNo),
						zap.Error(err),
					)
					continue
				}

				now := time.Now()
				contract.ResourceNo = resp.ResourceNo
				contract.Status = string(miner.ContractStatusActive)
				contract.StartDate = &now
				if hosted != nil && hosted.ContractDays > 0 {
					endDate := now.AddDate(0, 0, hosted.ContractDays)
					contract.EndDate = &endDate
				}
				if _, err := session.ID(contract.ID).
					Cols("resource_no", "status", "start_date", "end_date", "updated_at").
					Update(contract); err != nil {
					return fmt.Errorf("activate contract: %w", err)
				}

				assignedCount++
				logger.Info("miner distributed",
					zap.String("contract_no", contract.ContractNo),
					zap.String("resource_no", resp.ResourceNo),
				)

				notifyContractActivated(user.Email, contract.ContractNo, resp.ResourceNo, item.ProductName)
			}
		}

		now := time.Now()
		if totalHosted == 0 || assignedCount == totalHosted {
			order.Status = "completed"
			order.CompletedAt = &now
			if _, err := session.ID(order.ID).
				Cols("status", "completed_at", "updated_at").
				Update(order); err != nil {
				return fmt.Errorf("complete order: %w", err)
			}
		} else {
			order.Status = "processing"
			if _, err := session.ID(order.ID).
				Cols("status", "updated_at").
				Update(order); err != nil {
				return fmt.Errorf("update order to processing: %w", err)
			}
			logger.Warn("order partially assigned, set to processing",
				zap.Int64("order_id", orderID),
				zap.Int("total", totalHosted),
				zap.Int("assigned", assignedCount),
			)
		}

		return nil
	})

	if err != nil {
		return err
	}

	logger.Info("AssignMinersForOrder completed",
		zap.Int64("order_id", orderID),
		zap.Int("total_hosted", totalHosted),
		zap.Int("assigned", assignedCount),
	)
	return nil
}

// notifyContractActivated sends an email when a contract is activated.
func notifyContractActivated(email, contractNo, resourceNo, minerName string) {
	if email == "" {
		return
	}
	go func() {
		subject, body := mailer.ContractActivatedEmail(contractNo, resourceNo, minerName)
		mailer.Send(email, subject, body)
	}()
}

// SetContractStrategy binds a mining strategy to a contract and pushes it to MineFarm
func SetContractStrategy(userID int64, contractID int64, strategyID int64) error {
	contract, err := GetContractByID(contractID)
	if err != nil || contract == nil {
		return fmt.Errorf("contract not found")
	}
	if contract.UserID != userID {
		return fmt.Errorf("unauthorized")
	}
	if contract.Status != string(miner.ContractStatusActive) {
		return fmt.Errorf("contract is not active, current status: %s", contract.Status)
	}
	if contract.ResourceNo == "" {
		return fmt.Errorf("contract has no assigned miner resource")
	}

	s, err := strategy.GetStrategyByID(strategyID)
	if err != nil || s == nil {
		return fmt.Errorf("strategy not found")
	}
	if s.UserID != userID {
		return fmt.Errorf("strategy does not belong to you")
	}

	contract.StrategyID = &strategyID
	if err := UpdateContract(contract); err != nil {
		return fmt.Errorf("update contract strategy: %w", err)
	}

	user, _ := getUserByID(userID)
	email := ""
	if user != nil {
		email = user.Email
	}

	minerConf := s.BuildMinerConf()
	if err := farm.SetMinerStrategy(&farm.SetStrategyRequest{
		No:       contract.ResourceNo,
		Email:    email,
		Strategy: minerConf,
	}); err != nil {
		return fmt.Errorf("push strategy to farm failed: %w", err)
	}

	logger.Info("strategy set on contract",
		zap.String("contract_no", contract.ContractNo),
		zap.Int64("strategy_id", strategyID),
	)
	return nil
}

// SetRentalContractStrategy sets a mining strategy on a rental contract and pushes to MineFarm.
func SetRentalContractStrategy(userID int64, contractID int64, strategyID int64) error {
	rc, err := rental.GetContractByID(contractID)
	if err != nil || rc == nil {
		return fmt.Errorf("rental contract not found")
	}
	if rc.UserID != userID {
		return fmt.Errorf("unauthorized")
	}
	if rc.Status != "active" {
		return fmt.Errorf("contract is not active, current status: %s", rc.Status)
	}
	if rc.ResourceNo == "" {
		return fmt.Errorf("contract has no assigned miner resource")
	}

	s, err := strategy.GetStrategyByID(strategyID)
	if err != nil || s == nil {
		return fmt.Errorf("strategy not found")
	}
	if s.UserID != userID {
		return fmt.Errorf("strategy does not belong to you")
	}

	rc.StrategyID = &strategyID
	if err := rental.UpdateContract(rc); err != nil {
		return fmt.Errorf("update rental contract strategy: %w", err)
	}

	user, _ := getUserByID(userID)
	email := ""
	if user != nil {
		email = user.Email
	}

	minerConf := s.BuildMinerConf()
	if err := farm.SetMinerStrategy(&farm.SetStrategyRequest{
		No:       rc.ResourceNo,
		Email:    email,
		Strategy: minerConf,
	}); err != nil {
		return fmt.Errorf("push strategy to farm failed: %w", err)
	}

	logger.Info("strategy set on rental contract",
		zap.String("contract_no", rc.ContractNo),
		zap.Int64("strategy_id", strategyID),
	)
	return nil
}

// GetFormattedRentalContract returns a rental contract formatted like a MinerContract for the detail page.
func GetFormattedRentalContract(userID int64, contractID int64) (*miner.MinerContract, error) {
	rc, err := rental.GetContractByID(contractID)
	if err != nil || rc == nil {
		return nil, fmt.Errorf("rental contract not found")
	}
	if rc.UserID != userID {
		return nil, fmt.Errorf("contract not found")
	}

	// Fetch display fields from joined tables
	var display struct {
		MinerName string
		Hashrate  string
		Location  string
	}
	has, _ := db.Engine().Table("miner_rentals").
		Select("miners.name as miner_name, miners.hashrate, miner_rentals.location").
		Join("INNER", "miners", "miners.id = miner_rentals.miner_id").
		Where("miner_rentals.id = ?", rc.RentalMinerID).
		Get(&display)
	if !has {
		display.MinerName = ""
		display.Hashrate = ""
		display.Location = ""
	}

	return &miner.MinerContract{
		ID:              rc.ID,
		ContractNo:      rc.ContractNo,
		UserID:          rc.UserID,
		OrderID:         rc.OrderID,
		OrderItemID:     rc.OrderItemID,
		ResourceNo:      rc.ResourceNo,
		StrategyID:      rc.StrategyID,
		Quantity:        1,
		Status:          rc.Status,
		MinerName:       display.MinerName,
		Hashrate:        display.Hashrate,
		Location:        display.Location,
		DailyHostingFee: rc.DailyHostingFee,
		ElecPriceKwh:    rc.ElecPriceKwh,
		StartDate:       rc.StartDate,
		EndDate:         rc.EndDate,
	}, nil
}

// ListUserContracts returns all contracts for a user
func ListUserContracts(userID int64, status string, page, pageSize int) ([]*miner.MinerContract, int64, error) {
	return GetContractsByUserID(userID, status, page, pageSize)
}

// GetUserContract returns a single contract for a user
func GetUserContract(userID int64, contractID int64) (*miner.MinerContract, error) {
	c, err := GetContractByID(contractID)
	if err != nil {
		return nil, err
	}
	if c == nil || c.UserID != userID {
		return nil, fmt.Errorf("contract not found")
	}
	return c, nil
}

// ===== Mining Status (calls MineFarm via farmclient) =====

type MiningStatusResponse struct {
	ContractNo string  `json:"contract_no"`
	ResourceNo string  `json:"resource_no"`
	Status     string  `json:"status"`
	GHs5s      float64 `json:"ghs5s"`
	GHsAv      float64 `json:"ghsav"`
	Elapsed    int64   `json:"elapsed"`
	Online     bool    `json:"online"`
}

func GetContractMiningStatus(userID int64, contractID int64) (*MiningStatusResponse, error) {
	ct, err := GetContractByID(contractID)
	if err != nil || ct == nil || ct.UserID != userID {
		return nil, fmt.Errorf("contract not found")
	}
	if ct.ResourceNo == "" {
		return &MiningStatusResponse{
			ContractNo: ct.ContractNo,
			Status:     ct.Status,
		}, nil
	}

	minerStatus, err := farm.GetMinerCurrentStatus(ct.ResourceNo)
	if err != nil || minerStatus == nil {
		logger.Warn("failed to get miner status from farm",
			zap.String("resource_no", ct.ResourceNo),
			zap.Error(err),
		)
		return &MiningStatusResponse{
			ContractNo: ct.ContractNo,
			ResourceNo: ct.ResourceNo,
			Status:     ct.Status,
		}, nil
	}

	return &MiningStatusResponse{
		ContractNo: ct.ContractNo,
		ResourceNo: ct.ResourceNo,
		Status:     ct.Status,
		GHs5s:      minerStatus.GHs5s,
		GHsAv:      minerStatus.GHsAv,
		Elapsed:    minerStatus.Elapsed,
		Online:     (minerStatus.GHs5s > 0 || minerStatus.GHsAv > 0) && minerStatus.ErrorCode == 0,
	}, nil
}

type HashratePoint struct {
	Time  int64   `json:"time"`
	GHs5s float64 `json:"ghs5s"`
	GHsAv float64 `json:"ghsav"`
}

func GetContractHashrateCurve(userID int64, contractID int64, hours int) ([]HashratePoint, error) {
	ct, err := GetContractByID(contractID)
	if err != nil || ct == nil || ct.UserID != userID {
		return nil, fmt.Errorf("contract not found")
	}
	if ct.ResourceNo == "" {
		return []HashratePoint{}, nil
	}

	minerRes, err := farm.GetMinerResourceByNo(ct.ResourceNo)
	if err != nil || minerRes == nil {
		return []HashratePoint{}, nil
	}

	curve, err := farm.GetHashrateCurve(minerRes.ID, hours)
	if err != nil {
		return nil, fmt.Errorf("get hashrate curve: %w", err)
	}

	points := make([]HashratePoint, 0, len(curve))
	for _, p := range curve {
		points = append(points, HashratePoint{
			Time:  p.Time,
			GHs5s: p.GHs5s,
			GHsAv: p.GHsAv,
		})
	}
	return points, nil
}

// getRentalContractMiningStatus is the rental-contract fallback for GetContractMiningStatus.
func getRentalContractMiningStatus(userID int64, contractID int64) (*MiningStatusResponse, error) {
	rc, err := rental.GetContractByID(contractID)
	if err != nil || rc == nil || rc.UserID != userID {
		return nil, fmt.Errorf("contract not found")
	}
	if rc.ResourceNo == "" {
		return &MiningStatusResponse{
			ContractNo: rc.ContractNo,
			Status:     rc.Status,
		}, nil
	}

	minerStatus, err := farm.GetMinerCurrentStatus(rc.ResourceNo)
	if err != nil || minerStatus == nil {
		logger.Warn("failed to get miner status from farm",
			zap.String("resource_no", rc.ResourceNo),
			zap.Error(err),
		)
		return &MiningStatusResponse{
			ContractNo: rc.ContractNo,
			ResourceNo: rc.ResourceNo,
			Status:     rc.Status,
		}, nil
	}

	return &MiningStatusResponse{
		ContractNo: rc.ContractNo,
		ResourceNo: rc.ResourceNo,
		Status:     rc.Status,
		GHs5s:      minerStatus.GHs5s,
		GHsAv:      minerStatus.GHsAv,
		Elapsed:    minerStatus.Elapsed,
		Online:     (minerStatus.GHs5s > 0 || minerStatus.GHsAv > 0) && minerStatus.ErrorCode == 0,
	}, nil
}

// getRentalContractHashrateCurve is the rental-contract fallback for GetContractHashrateCurve.
func getRentalContractHashrateCurve(userID int64, contractID int64, hours int) ([]HashratePoint, error) {
	rc, err := rental.GetContractByID(contractID)
	if err != nil || rc == nil || rc.UserID != userID {
		return nil, fmt.Errorf("contract not found")
	}
	if rc.ResourceNo == "" {
		return []HashratePoint{}, nil
	}

	minerRes, err := farm.GetMinerResourceByNo(rc.ResourceNo)
	if err != nil || minerRes == nil {
		return []HashratePoint{}, nil
	}

	curve, err := farm.GetHashrateCurve(minerRes.ID, hours)
	if err != nil {
		return nil, fmt.Errorf("get hashrate curve: %w", err)
	}

	points := make([]HashratePoint, 0, len(curve))
	for _, p := range curve {
		points = append(points, HashratePoint{
			Time:  p.Time,
			GHs5s: p.GHs5s,
			GHsAv: p.GHsAv,
		})
	}
	return points, nil
}

package billing

import (
	"fmt"
	"math"
	"strconv"
	"time"

	"cloud-platform/backend/internal/farm"
	"cloud-platform/backend/internal/modules/wallet"
	"cloud-platform/backend/internal/shared/db"
	"cloud-platform/backend/internal/shared/logger"
	"cloud-platform/backend/internal/shared/mailer"
	"go.uber.org/zap"
	"xorm.io/xorm"
)

// contractSuspendRow is a minimal view for suspend operations
type contractSuspendRow struct {
	ContractNo string `xorm:"'contract_no'"`
	ResourceNo string `xorm:"'resource_no'"`
	UserID     int64  `xorm:"'user_id'"`
}

func (contractSuspendRow) TableName() string { return "miner_contracts" }

type userEmailRow struct {
	Email string `xorm:"'email'"`
}

func (userEmailRow) TableName() string { return "users" }

// contractRow is a minimal view of miner_contracts for billing
type contractRow struct {
	ID              int64   `xorm:"'id' pk"`
	UserID          int64   `xorm:"'user_id'"`
	Status          string  `xorm:"'status'"`
	DailyHostingFee float64 `xorm:"'daily_hosting_fee'"`
	ElecPriceKwh    string  `xorm:"'elec_price_kwh'"`
	Hashrate        string  `xorm:"'hashrate'"`
}

func (contractRow) TableName() string { return "miner_contracts" }

// rentalContractRow is a minimal view of rental_contracts for billing
type rentalContractRow struct {
	ID              int64   `xorm:"'id' pk"`
	UserID          int64   `xorm:"'user_id'"`
	Status          string  `xorm:"'status'"`
	DailyHostingFee float64 `xorm:"'daily_hosting_fee'"`
	ElecPriceKwh    string  `xorm:"'elec_price_kwh'"`
}

func (rentalContractRow) TableName() string { return "rental_contracts" }

type rentalContractSuspendRow struct {
	ContractNo string `xorm:"'contract_no'"`
	ResourceNo string `xorm:"'resource_no'"`
	UserID     int64  `xorm:"'user_id'"`
}

func (rentalContractSuspendRow) TableName() string { return "rental_contracts" }

// DailyElectricityDeduction runs once per day to deduct electricity fees
// from each user's electricity account based on their active contracts.
func DailyElectricityDeduction() error {
	logger.Info("starting daily electricity deduction")

	var contracts []contractRow
	err := db.Engine().Where("status = ?", "active").Find(&contracts)
	if err != nil {
		return fmt.Errorf("query active contracts: %w", err)
	}

	today := time.Now().Format("2006-01-02")
	var deducted, skipped, suspended int

	// Reset all yesterday_cost to 0 before today's deductions accumulate
	if _, err := db.Engine().Exec("UPDATE electricity_accounts SET yesterday_cost = 0"); err != nil {
		logger.Warn("reset yesterday_cost failed", zap.Error(err))
	}

	for _, c := range contracts {
		baseAmount := c.DailyHostingFee
		if baseAmount <= 0 {
			skipped++
			continue
		}

		// Calculate actual runtime hours from MinerStatus snapshots
		actualHours := getContractRuntimeHours(c.ID, today, "miner_contracts")
		billedHours := math.Ceil(actualHours)
		if billedHours > 24 {
			billedHours = 24
		}
		amount := baseAmount * billedHours / 24.0

		// Check if already deducted today for this contract
		existing := &ElectricityConsumption{}
		has, _ := db.Engine().Where("contract_id = ? AND date = ? AND contract_type = ?", c.ID, today, "miner").Get(existing)
		if has {
			skipped++
			continue
		}

		err := db.Transaction(func(session *xorm.Session) error {
			// Get or create electricity account
			account := &ElectricityAccount{}
			has, err := session.Where("user_id = ?", c.UserID).ForUpdate().Get(account)
			if err != nil {
				return err
			}
			if !has {
				account = &ElectricityAccount{UserID: c.UserID}
				if _, err := session.Insert(account); err != nil {
					return err
				}
			}

			if account.Balance < amount {
				// Insufficient balance → suspend contract
				if _, err := session.Exec(
					"UPDATE miner_contracts SET status = 'suspended', updated_at = NOW() WHERE id = ? AND status = 'active'",
					c.ID,
				); err != nil {
					return err
				}
				suspended++
				logger.Warn("contract suspended due to insufficient electricity balance",
					zap.Int64("contract_id", c.ID),
					zap.Int64("user_id", c.UserID),
					zap.Float64("balance", account.Balance),
					zap.Float64("required", amount),
				)

				// Shut down the physical miner to stop wasting electricity
				csr := &contractSuspendRow{}
				if has, _ := session.Where("id = ?", c.ID).Get(csr); has && csr.ResourceNo != "" {
					go func(resourceNo string) {
						if err := farm.ShutdownMiner(resourceNo, "suspended: insufficient electricity balance"); err != nil {
							logger.Error("shutdown miner on suspend failed",
								zap.String("resource_no", resourceNo),
								zap.Error(err),
							)
						}
					}(csr.ResourceNo)
				}

				// Notify user via email
				go func(userID int64, contractNo string) {
					u := &userEmailRow{}
					if has, _ := db.Engine().Where("id = ?", userID).Get(u); has && u.Email != "" {
						subject, body := mailer.ContractSuspendedEmail(contractNo)
						mailer.SendAsync(u.Email, subject, body)
					}
				}(c.UserID, csr.ContractNo)

				return nil
			}

			// Deduct
			balanceBefore := account.Balance
			newBalance := balanceBefore - amount
			account.Balance = newBalance
			account.TotalConsume += amount
			account.YesterdayCost += amount

			if _, err := session.ID(account.ID).
				Cols("balance", "total_consume", "yesterday_cost", "updated_at").
				Update(account); err != nil {
				return err
			}

			// Back-compute power_usage from amount/unit_price so the flow records
			// carry kWh and rate alongside the dollar amount. ElecPriceKwh is the
			// per-kWh rate stored on the contract at provisioning time.
			unitPrice, _ := strconv.ParseFloat(c.ElecPriceKwh, 64)
			var powerUsage float64
			if unitPrice > 0 {
				powerUsage = amount / unitPrice
			}

			// Record consumption (electricity-specific table with kWh detail)
			consumption := &ElectricityConsumption{
				UserID:       c.UserID,
				ContractID:   c.ID,
				ContractType: "miner",
				Date:         today,
				PowerUsage:   powerUsage,
				UnitPrice:    unitPrice,
				Amount:       amount,
				BalanceAfter: newBalance,
			}
			if _, err := session.Insert(consumption); err != nil {
				return err
			}

			// Mirror into the unified transactions ledger so it surfaces in the
			// "电费" tab of the user/admin transactions view. Balance before/after
			// refer to the electricity account (not the wallet balance).
			desc := fmt.Sprintf("电费扣款 合约#%d", c.ID)
			if unitPrice > 0 {
				desc = fmt.Sprintf("电费扣款 合约#%d (%.4f kWh @ $%.6f/kWh)", c.ID, powerUsage, unitPrice)
			}
			ledger := &wallet.Transaction{
				UserID:        c.UserID,
				Type:          string(wallet.TransactionTypeElectricity),
				Amount:        -amount,
				BalanceBefore: balanceBefore,
				BalanceAfter:  newBalance,
				Description:   desc,
				ReferenceID:   strconv.FormatInt(c.ID, 10),
				Status:        string(wallet.TransactionStatusCompleted),
			}
			if _, err := session.Insert(ledger); err != nil {
				return err
			}

			deducted++
			return nil
		})

		if err != nil {
			logger.Error("deduction failed for contract",
				zap.Int64("contract_id", c.ID),
				zap.Error(err),
			)
		}
	}

	// Also process rental contracts
	var rentalContracts []rentalContractRow
	err = db.Engine().Where("status = ?", "active").Find(&rentalContracts)
	if err != nil {
		logger.Error("query active rental contracts failed", zap.Error(err))
	} else {
		for _, c := range rentalContracts {
			rBaseAmount := c.DailyHostingFee
			if rBaseAmount <= 0 {
				skipped++
				continue
			}

			// Calculate actual runtime hours from MinerStatus snapshots
			rActualHours := getContractRuntimeHours(c.ID, today, "rental_contracts")
			rBilledHours := math.Ceil(rActualHours)
			if rBilledHours > 24 {
				rBilledHours = 24
			}
			rAmount := rBaseAmount * rBilledHours / 24.0

			// Check if already deducted today for this contract
			existing := &ElectricityConsumption{}
			has, _ := db.Engine().Where("contract_id = ? AND date = ? AND contract_type = ?", c.ID, today, "rental").Get(existing)
			if has {
				skipped++
				continue
			}

			err := db.Transaction(func(session *xorm.Session) error {
				// Get or create electricity account
				account := &ElectricityAccount{}
				has, err := session.Where("user_id = ?", c.UserID).ForUpdate().Get(account)
				if err != nil {
					return err
				}
				if !has {
					account = &ElectricityAccount{UserID: c.UserID}
					if _, err := session.Insert(account); err != nil {
						return err
					}
				}

				if account.Balance < rAmount {
					// Insufficient balance -> suspend contract
					if _, err := session.Exec(
						"UPDATE rental_contracts SET status = 'suspended', updated_at = NOW() WHERE id = ? AND status = 'active'",
						c.ID,
					); err != nil {
						return err
					}
					suspended++
					logger.Warn("rental contract suspended due to insufficient electricity balance",
						zap.Int64("contract_id", c.ID),
						zap.Int64("user_id", c.UserID),
						zap.Float64("balance", account.Balance),
						zap.Float64("required", rAmount),
					)

					// Shut down the physical miner to stop wasting electricity
					csr := &rentalContractSuspendRow{}
					if has, _ := session.Where("id = ?", c.ID).Get(csr); has && csr.ResourceNo != "" {
						go func(resourceNo string) {
							if err := farm.ShutdownMiner(resourceNo, "suspended: insufficient electricity balance"); err != nil {
								logger.Error("shutdown miner on suspend failed",
									zap.String("resource_no", resourceNo),
									zap.Error(err),
								)
							}
						}(csr.ResourceNo)
					}

					// Notify user via email
					go func(userID int64, contractNo string) {
						u := &userEmailRow{}
						if has, _ := db.Engine().Where("id = ?", userID).Get(u); has && u.Email != "" {
							subject, body := mailer.ContractSuspendedEmail(contractNo)
							mailer.SendAsync(u.Email, subject, body)
						}
					}(c.UserID, csr.ContractNo)

					return nil
				}

				// Deduct
				balanceBefore := account.Balance
				newBalance := balanceBefore - rAmount
				account.Balance = newBalance
				account.TotalConsume += rAmount
				account.YesterdayCost += rAmount

				if _, err := session.ID(account.ID).
					Cols("balance", "total_consume", "yesterday_cost", "updated_at").
					Update(account); err != nil {
					return err
				}

				// Back-compute power_usage from amount/unit_price
				rUnitPrice, _ := strconv.ParseFloat(c.ElecPriceKwh, 64)
				var rPowerUsage float64
				if rUnitPrice > 0 {
					rPowerUsage = rAmount / rUnitPrice
				}

				// Record consumption
				consumption := &ElectricityConsumption{
					UserID:       c.UserID,
					ContractID:   c.ID,
					ContractType: "rental",
					Date:         today,
					PowerUsage:   rPowerUsage,
					UnitPrice:    rUnitPrice,
					Amount:       rAmount,
					BalanceAfter: newBalance,
				}
				if _, err := session.Insert(consumption); err != nil {
					return err
				}

				// Mirror into the unified transactions ledger
				desc := fmt.Sprintf("电费扣款 租赁合约#%d", c.ID)
				if rUnitPrice > 0 {
					desc = fmt.Sprintf("电费扣款 租赁合约#%d (%.4f kWh @ $%.6f/kWh)", c.ID, rPowerUsage, rUnitPrice)
				}
				ledger := &wallet.Transaction{
					UserID:        c.UserID,
					Type:          string(wallet.TransactionTypeElectricity),
					Amount:        -rAmount,
					BalanceBefore: balanceBefore,
					BalanceAfter:  newBalance,
					Description:   desc,
					ReferenceID:   strconv.FormatInt(c.ID, 10),
					Status:        string(wallet.TransactionStatusCompleted),
				}
				if _, err := session.Insert(ledger); err != nil {
					return err
				}

				deducted++
				return nil
			})

			if err != nil {
				logger.Error("deduction failed for rental contract",
					zap.Int64("contract_id", c.ID),
					zap.Error(err),
				)
			}
		}
	}

	logger.Info("daily electricity deduction completed",
		zap.Int("deducted", deducted),
		zap.Int("skipped", skipped),
		zap.Int("suspended", suspended),
		zap.Int("miner_contracts", len(contracts)),
		zap.Int("rental_contracts", len(rentalContracts)),
	)
	return nil
}

// getContractRuntimeHours sums elapsed deltas from MinerStatus snapshots
// for the given contract on the given date. Returns total runtime in hours.
// Handles miner reboots (elapsed reset to 0) gracefully.
// contractTable is "miner_contracts" or "rental_contracts".
func getContractRuntimeHours(contractID int64, date string, contractTable string) float64 {
	start := date + " 00:00:00"
	end := date + " 23:59:59"

	// Get the contract's resource_no
	var resourceNo struct {
		ResourceNo string `xorm:"'resource_no'"`
	}
	has, err := db.Engine().Table(contractTable).Where("id = ?", contractID).Get(&resourceNo)
	if err != nil || !has || resourceNo.ResourceNo == "" {
		return 24.0 // no resource binding -> assume full day
	}

	type statusRow struct {
		Elapsed   int64     `xorm:"'elapsed'"`
		CreatedAt time.Time `xorm:"'created_at'"`
	}

	// Join through farm_miner_resources to resolve resource_no -> miner_resource_id
	var rows []statusRow
	err = db.Engine().Table("farm_miner_statuses").
		Join("INNER", "farm_miner_resources", "farm_miner_resources.id = farm_miner_statuses.miner_resource_id").
		Where("farm_miner_resources.no = ?", resourceNo.ResourceNo).
		Where("farm_miner_statuses.created_at >= ?", start).
		Where("farm_miner_statuses.created_at <= ?", end).
		OrderBy("farm_miner_statuses.created_at ASC").
		Find(&rows)
	if err != nil || len(rows) == 0 {
		return 24.0 // no status data -> assume full day
	}

	var totalSeconds float64
	var prevElapsed int64

	for i, row := range rows {
		if i == 0 {
			prevElapsed = row.Elapsed
			continue
		}

		if row.Elapsed < prevElapsed {
			// Reboot detected: elapsed reset. Runtime since reboot = elapsed.
			totalSeconds += float64(row.Elapsed)
		} else {
			totalSeconds += float64(row.Elapsed - prevElapsed)
		}
		prevElapsed = row.Elapsed
	}

	hours := totalSeconds / 3600.0
	if hours <= 0 {
		// Miner is reporting status but elapsed counter is zero (firmware issue).
		// Bill for full 24 hours to avoid zero charges on running miners.
		return 24.0
	}
	return hours
}

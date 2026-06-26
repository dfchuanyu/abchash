package rental

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"cloud-platform/backend/internal/farm"
	"cloud-platform/backend/internal/modules/miner"
	"cloud-platform/backend/internal/shared/db"
	"cloud-platform/backend/internal/shared/logger"
	"go.uber.org/zap"
	"xorm.io/xorm"
)

func parseFloat(s string) (float64, error) {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "$")
	if idx := strings.Index(s, "/"); idx != -1 {
		s = s[:idx]
	}
	return strconv.ParseFloat(s, 64)
}

// RentalDetail is the API response struct for rental listing/detail.
type RentalDetail struct {
	MinerRental `json:",inline"`
	MinerBase   *miner.Miner `json:"miner"`
}

// ListActiveRentalDetails returns active rental products with joined miner base data.
func ListActiveRentalDetails(rentalType string) ([]*RentalDetail, error) {
	rentals, err := ListActiveRentals(rentalType)
	if err != nil {
		return nil, err
	}
	details := make([]*RentalDetail, 0, len(rentals))
	for _, r := range rentals {
		base, _ := miner.GetMinerByID(r.MinerID)
		details = append(details, &RentalDetail{
			MinerRental: *r,
			MinerBase:   base,
		})
	}
	return details, nil
}

// GetMinerRentalBySlug returns rental product detail with base miner info.
func GetMinerRentalBySlug(slug string) (*MinerRental, *miner.Miner, error) {
	r, err := GetRentalBySlug(slug)
	if err != nil || r == nil {
		return nil, nil, err
	}
	base, err := miner.GetMinerByID(r.MinerID)
	if err != nil {
		return nil, nil, err
	}
	return r, base, nil
}

// AssignRentalMiners creates rental contracts from order items after payment confirmation.
func AssignRentalMiners(orderID int64, items []*RentalOrderItem) error {
	now := time.Now()

	return db.Transaction(func(session *xorm.Session) error {
		for _, item := range items {
			rental, err := GetRentalByID(item.RentalMinerID)
			if err != nil || rental == nil {
				return fmt.Errorf("rental miner %d not found", item.RentalMinerID)
			}

			userEmail := getUserEmail(item.UserID)
			baseMiner, _ := miner.GetMinerByID(rental.MinerID)
			minerCode := ""
			if baseMiner != nil {
				minerCode = baseMiner.Model
			}

			for i := 0; i < item.Quantity; i++ {
				endDate := now.AddDate(0, 0, rental.Days)
				contract := &RentalContract{
					ContractNo:    fmt.Sprintf("RC%d%d%d", time.Now().UnixNano()/1000000, item.UserID, i),
					UserID:        item.UserID,
					OrderID:       orderID,
					OrderItemID:   item.OrderItemID,
					RentalMinerID: rental.ID,
					MinerID:       rental.MinerID,
					RentalType:    rental.RentalType,
					Days:          rental.Days,
					StartDate:     &now,
					EndDate:       &endDate,
					Status:        string(ContractStatusActive),
				}

				if rental.RentalType == string(RentalTypeDaily) {
					contract.ElecPriceKwh = rental.HostingFee
					dailyFee, _ := parseFloat(rental.HostingDaily)
					contract.DailyHostingFee = dailyFee
				}

				if _, err := session.Insert(contract); err != nil {
					return fmt.Errorf("insert contract: %w", err)
				}

				// Assign a physical miner resource from the farm pool
				resp, err := farm.DistributeMiner(&farm.DistributeRequest{
					ContractNo: contract.ContractNo,
					Email:      userEmail,
					FarmCode:   rental.Location,
					MinerCode:  minerCode,
				})
				if err != nil {
					logger.Error("distribute miner for rental failed, contract stays unbound",
						zap.String("contract_no", contract.ContractNo),
						zap.Error(err),
					)
					continue
				}

				contract.ResourceNo = resp.ResourceNo
				if _, err := session.ID(contract.ID).
					Cols("resource_no", "updated_at").
					Update(contract); err != nil {
					return fmt.Errorf("update rental contract resource_no: %w", err)
				}

				logger.Info("miner distributed for rental",
					zap.String("contract_no", contract.ContractNo),
					zap.String("resource_no", resp.ResourceNo),
				)
			}
		}
		return nil
	})
}

type userEmailRow struct {
	Email string `xorm:"'email'"`
}

func (userEmailRow) TableName() string { return "users" }

// getUserEmail returns the email for a user by user_id.
func getUserEmail(userID int64) string {
	var u userEmailRow
	has, _ := db.Engine().ID(userID).Cols("email").Get(&u)
	if has {
		return u.Email
	}
	return ""
}

// RentalOrderItem is used by the order module to pass rental line items.
type RentalOrderItem struct {
	UserID        int64
	OrderItemID   int64
	RentalMinerID int64
	Quantity      int
}

// CheckRentalStock validates stock for a rental product.
func CheckRentalStock(rentalID int64, qty int) error {
	r, err := GetRentalByID(rentalID)
	if err != nil || r == nil {
		return fmt.Errorf("rental product not found")
	}
	if r.Status != string(RentalStatusActive) {
		return fmt.Errorf("rental product is not available")
	}
	if r.AvailableQty < qty {
		return fmt.Errorf("insufficient stock: %d available", r.AvailableQty)
	}
	return nil
}

// GetDailyHostingFee extracts the numeric daily hosting fee from a rental's hosting_daily string.
func GetDailyHostingFee(r *MinerRental) float64 {
	if r == nil || r.RentalType != string(RentalTypeDaily) {
		return 0
	}
	v, _ := parseFloat(r.HostingDaily)
	return v
}

// CeilHours rounds hours up to the nearest integer, capped at 24.
func CeilHours(hours float64) float64 {
	h := math.Ceil(hours)
	if h > 24 {
		h = 24
	}
	return h
}

// RentalContractListItem formats a rental contract for the contract list API.
type RentalContractListItem struct {
	ID              int64   `json:"id"`
	ContractNo      string  `json:"contract_no"`
	ContractType    string  `json:"contract_type"` // "rental"
	MinerName       string  `json:"miner_name"`
	Hashrate        string  `json:"hashrate"`
	DailyHostingFee float64 `json:"daily_hosting_fee"`
	Location        string  `json:"location"`
	Status          string  `json:"status"`
	ResourceNo      string  `json:"resource_no"`
	StrategyID      *int64  `json:"strategy_id"`
	UpdatedAt       string  `json:"updated_at"`
}

// FormatForContractList returns rental contracts formatted for the contract list API.
func FormatForContractList(userID int64, status string) []RentalContractListItem {
	sess := db.Engine().Table("rental_contracts").
		Select("rental_contracts.id, rental_contracts.contract_no, rental_contracts.status, rental_contracts.resource_no, rental_contracts.updated_at, rental_contracts.rental_type, rental_contracts.days, rental_contracts.daily_hosting_fee, rental_contracts.strategy_id, miner_rentals.location, miners.name as miner_name, miners.hashrate").
		Join("INNER", "miner_rentals", "miner_rentals.id = rental_contracts.rental_miner_id").
		Join("INNER", "miners", "miners.id = rental_contracts.miner_id").
		Where("rental_contracts.user_id = ?", userID)
	if status != "" {
		sess = sess.And("rental_contracts.status = ?", status)
	}
	sess = sess.OrderBy("rental_contracts.created_at DESC")

	rows, err := sess.Query()
	if err != nil || len(rows) == 0 {
		return nil
	}

	var items []RentalContractListItem
	for _, row := range rows {
		item := RentalContractListItem{
			ContractType: "rental",
		}
		if v, ok := row["id"]; ok {
			item.ID = -atoi(v) // negative to avoid collision with miner_contracts IDs
		}
		if v, ok := row["contract_no"]; ok {
			item.ContractNo = string(v)
		}
		if v, ok := row["status"]; ok {
			item.Status = string(v)
		}
		if v, ok := row["resource_no"]; ok {
			item.ResourceNo = string(v)
		}
		if v, ok := row["updated_at"]; ok {
			item.UpdatedAt = string(v)
		}
		if v, ok := row["miner_name"]; ok {
			item.MinerName = string(v)
		}
		if v, ok := row["hashrate"]; ok {
			item.Hashrate = string(v)
		}
		if v, ok := row["daily_hosting_fee"]; ok && len(v) > 0 {
			if f, err := strconv.ParseFloat(string(v), 64); err == nil {
				item.DailyHostingFee = f
			}
		}
		if v, ok := row["strategy_id"]; ok && len(v) > 0 {
			sid := atoi(v)
			if sid > 0 {
				item.StrategyID = &sid
			}
		}
		if v, ok := row["location"]; ok {
			item.Location = string(v)
		}
		items = append(items, item)
	}
	return items
}

func atoi(v []byte) int64 {
	var n int64
	for _, b := range v {
		if b >= '0' && b <= '9' {
			n = n*10 + int64(b-'0')
		}
	}
	return n
}

// RepairMissingRentalResources assigns physical miners to active rental contracts
// that are missing a resource_no. Returns count of repaired contracts.
func RepairMissingRentalResources() (int, error) {
	var contracts []RentalContract
	err := db.Engine().
		Where("status = 'active' AND (resource_no IS NULL OR resource_no = '')").
		Find(&contracts)
	if err != nil {
		return 0, err
	}

	repaired := 0
	for _, ct := range contracts {
		rental, err := GetRentalByID(ct.RentalMinerID)
		if err != nil || rental == nil {
			logger.Warn("repair: rental product not found for contract",
				zap.Int64("contract_id", ct.ID),
				zap.Int64("rental_miner_id", ct.RentalMinerID),
			)
			continue
		}

		userEmail := getUserEmail(ct.UserID)
		baseMiner, _ := miner.GetMinerByID(ct.MinerID)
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
			logger.Error("repair: distribute miner failed",
				zap.Int64("contract_id", ct.ID),
				zap.String("contract_no", ct.ContractNo),
				zap.Error(err),
			)
			continue
		}

		ct.ResourceNo = resp.ResourceNo
		if _, err := db.Engine().ID(ct.ID).
			Cols("resource_no", "updated_at").
			Update(&ct); err != nil {
			logger.Error("repair: update resource_no failed",
				zap.Int64("contract_id", ct.ID),
				zap.Error(err),
			)
			continue
		}

		logger.Info("repair: miner assigned to rental contract",
			zap.Int64("contract_id", ct.ID),
			zap.String("contract_no", ct.ContractNo),
			zap.String("resource_no", resp.ResourceNo),
		)
		repaired++
	}
	return repaired, nil
}

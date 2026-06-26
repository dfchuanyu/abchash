package billing

import (
	"context"
	"time"

	"cloud-platform/backend/internal/shared/db"
)

// Repository handles billing data access
type Repository struct{}

// NewRepository creates a new billing repository
func NewRepository() *Repository {
	return &Repository{}
}

// Create creates a new bill
func (r *Repository) Create(ctx context.Context, bill *Bill) error {
	_, err := db.Engine().Insert(bill)
	return err
}

// ListByUser lists bills by user
func (r *Repository) ListByUser(ctx context.Context, userID int64, query ListBillsQuery) ([]*Bill, int64, error) {
	bills := make([]*Bill, 0)
	session := db.Engine().Where("user_id = ?", userID)

	if query.Type != "" {
		session = session.Where("type = ?", query.Type)
	}
	if query.StartDate != "" {
		session = session.Where("created_at >= ?", query.StartDate)
	}
	if query.EndDate != "" {
		session = session.Where("created_at <= ?", query.EndDate)
	}

	total, err := session.
		Desc("created_at").
		Limit(query.PageSize, (query.Page-1)*query.PageSize).
		FindAndCount(&bills)
	if err != nil {
		return nil, 0, err
	}

	return bills, total, nil
}

// GetSummary gets billing summary
func (r *Repository) GetSummary(ctx context.Context, userID int64) (*Summary, error) {
	summary := &Summary{}

	// Get total spent
	_, err := db.Engine().SQL("SELECT COALESCE(SUM(amount), 0) FROM bills WHERE user_id = ? AND type = ?", userID, BillTypeUsage).Get(&summary.TotalSpent)
	if err != nil {
		return nil, err
	}

	// Get total recharge
	_, err = db.Engine().SQL("SELECT COALESCE(SUM(amount), 0) FROM bills WHERE user_id = ? AND type = ?", userID, BillTypeRecharge).Get(&summary.TotalRecharge)
	if err != nil {
		return nil, err
	}

	// Get current balance
	_, err = db.Engine().SQL("SELECT COALESCE(balance, 0) FROM users WHERE id = ?", userID).Get(&summary.CurrentBalance)
	if err != nil {
		return nil, err
	}

	// Get monthly spent
	startOfMonth := time.Now().Format("2006-01-01")
	_, err = db.Engine().SQL("SELECT COALESCE(SUM(amount), 0) FROM bills WHERE user_id = ? AND type = ? AND created_at >= ?", userID, BillTypeUsage, startOfMonth).Get(&summary.MonthlySpent)
	if err != nil {
		return nil, err
	}

	return summary, nil
}

// GetUsage gets usage records
func (r *Repository) GetUsage(ctx context.Context, userID int64, query GetUsageQuery) ([]*UsageRecord, error) {
	records := make([]*UsageRecord, 0)
	session := db.Engine().Where("user_id = ?", userID)

	if query.StartDate != "" {
		session = session.Where("start_time >= ?", query.StartDate)
	}
	if query.EndDate != "" {
		session = session.Where("end_time <= ?", query.EndDate)
	}

	err := session.Desc("created_at").Find(&records)
	return records, err
}

// CreateUsageRecord creates a usage record
func (r *Repository) CreateUsageRecord(ctx context.Context, record *UsageRecord) error {
	_, err := db.Engine().Insert(record)
	return err
}

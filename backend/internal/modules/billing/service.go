package billing

import (
	"context"
	"time"
)

// Service handles billing business logic
type Service struct {
	repo *Repository
}

// NewService creates a new billing service
func NewService() *Service {
	return &Service{
		repo: NewRepository(),
	}
}

// Summary represents billing summary
type Summary struct {
	TotalSpent     float64 `json:"total_spent"`
	TotalRecharge  float64 `json:"total_recharge"`
	CurrentBalance float64 `json:"current_balance"`
	MonthlySpent   float64 `json:"monthly_spent"`
}

// ListByUser lists bills by user
func (s *Service) ListByUser(ctx context.Context, userID int64, query ListBillsQuery) ([]*Bill, int64, error) {
	return s.repo.ListByUser(ctx, userID, query)
}

// GetSummary gets billing summary for a user
func (s *Service) GetSummary(ctx context.Context, userID int64) (*Summary, error) {
	return s.repo.GetSummary(ctx, userID)
}

// GetUsage gets usage records for a user
func (s *Service) GetUsage(ctx context.Context, userID int64, query GetUsageQuery) ([]*UsageRecord, error) {
	return s.repo.GetUsage(ctx, userID, query)
}

// CreateBill creates a new billing record
func (s *Service) CreateBill(ctx context.Context, bill *Bill) error {
	return s.repo.Create(ctx, bill)
}

// RecordUsage records resource usage
func (s *Service) RecordUsage(ctx context.Context, userID, jobID, resourceID int64, startTime, endTime time.Time, pricePerHour float64) error {
	duration := int(endTime.Sub(startTime).Seconds())
	totalCost := pricePerHour * float64(duration) / 3600

	record := &UsageRecord{
		UserID:       userID,
		JobID:        jobID,
		ResourceID:   resourceID,
		StartTime:    startTime,
		EndTime:      endTime,
		Duration:     duration,
		PricePerHour: pricePerHour,
		TotalCost:    totalCost,
		Billed:       false,
	}

	return s.repo.CreateUsageRecord(ctx, record)
}

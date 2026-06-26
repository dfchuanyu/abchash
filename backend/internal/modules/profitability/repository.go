package profitability

import (
	"context"

	"cloud-platform/backend/internal/shared/db"
)

type EarningsRepository struct{}

func NewEarningsRepository() *EarningsRepository {
	return &EarningsRepository{}
}

func (r *EarningsRepository) ListByMinerAndDateRange(ctx context.Context, minerID int64, startDate string, endDate string) ([]*DailyEarningRecord, error) {
	records := make([]*DailyEarningRecord, 0)
	err := db.Engine().
		Where("miner_id = ? AND date >= ? AND date <= ?", minerID, startDate, endDate).
		Asc("date").
		Find(&records)
	return records, err
}

func (r *EarningsRepository) Upsert(ctx context.Context, record *DailyEarningRecord) error {
	existing := &DailyEarningRecord{}
	has, err := db.Engine().
		Where("miner_id = ? AND date = ?", record.MinerID, record.Date).
		Get(existing)
	if err != nil {
		return err
	}
	if has {
		record.ID = existing.ID
		_, err = db.Engine().ID(existing.ID).AllCols().Update(record)
		return err
	}
	_, err = db.Engine().Insert(record)
	return err
}

package farm

import (
	"fmt"
	"time"

	"cloud-platform/backend/internal/shared/db"
	"cloud-platform/backend/internal/shared/logger"
	"cloud-platform/backend/internal/shared/rabbitmq"
	"go.uber.org/zap"
)

// PeriodicStatusScan polls all bound miners with known IPs across every active
// farm and sends a miner_status job to the farm's agent queue.
// Falls back to IP-range scanning for farms that have ranges configured.
func PeriodicStatusScan() error {
	farms, err := GetAllFarms("")
	if err != nil {
		return fmt.Errorf("list farms: %w", err)
	}

	for _, f := range farms {
		if err := pollBoundMiners(f); err != nil {
			logger.Error("periodic status poll failed",
				zap.String("farm", f.Code),
				zap.Error(err),
			)
		}
	}
	return nil
}

// pollBoundMiners builds a miner_status job from the farm's MinerResource IPs
// and publishes it to the agent queue. It groups IPs by brand so the agent can
// use the correct adapter and credentials for each miner.
func pollBoundMiners(f *Farm) error {
	// Fetch all miners that have an IP address assigned.
	var miners []*MinerResource
	if err := db.Engine().
		Where("farm_id = ? AND ip != ''", f.ID).
		Find(&miners); err != nil {
		return fmt.Errorf("fetch miners: %w", err)
	}

	if len(miners) == 0 {
		// No individual IPs — fall back to IP-range scanning.
		return ScanFarmMiners(f.ID)
	}

	// Cache brand records to avoid N+1 queries.
	brandCache := make(map[string]*MinerBrand)
	for _, m := range miners {
		if m.Brand == "" || brandCache[m.Brand] != nil {
			continue
		}
		if b, err := GetMinerBrandByCode(m.Brand); err == nil && b != nil {
			brandCache[m.Brand] = b
		}
	}

	// Build one IPRange entry per miner (BeginIP == EndIP == single IP).
	type ipRangeMsg struct {
		IPR      string `json:"ipr"`
		Brand    string `json:"brand,omitempty"`
		Username string `json:"username,omitempty"`
		Password string `json:"password,omitempty"`
		AuthType string `json:"auth_type,omitempty"`
		Port     int    `json:"port,omitempty"`
		Scheme   string `json:"scheme,omitempty"`
	}
	var ranges []ipRangeMsg
	for _, m := range miners {
		entry := ipRangeMsg{IPR: m.IP, Brand: m.Brand}
		if b, ok := brandCache[m.Brand]; ok {
			entry.Username = b.DefaultUser
			entry.Password = b.DefaultPass
			entry.AuthType = b.AuthType
			if b.DefaultPort > 0 && b.DefaultPort != 80 {
				entry.Port = b.DefaultPort
			}
		}
		ranges = append(ranges, entry)
	}

	msg := map[string]interface{}{
		"ips":          ranges,
		"farm_code":    f.Code,
		"include_conf": true,
	}

	if err := rabbitmq.Publish(FarmQueue(QueueMinerStatus, f.Code), msg); err != nil {
		return fmt.Errorf("publish miner_status: %w", err)
	}

	logger.Info("periodic status job sent",
		zap.String("farm", f.Code),
		zap.Int("miners", len(miners)),
	)
	return nil
}

// DetectOfflineMiners marks miners as offline if heartbeat exceeds threshold
func DetectOfflineMiners(threshold time.Duration) error {
	cutoff := time.Now().Add(-threshold)
	affected, err := db.Engine().
		Where("status = ? AND heartbeat_time < ?", string(MinerResourceBound), cutoff).
		Cols("status").
		Update(&MinerResource{Status: string(MinerResourceDownline)})
	if err != nil {
		return fmt.Errorf("detect offline: %w", err)
	}
	if affected > 0 {
		logger.Warn("miners marked offline due to heartbeat timeout",
			zap.Int64("count", affected),
			zap.Duration("threshold", threshold),
		)
	}
	return nil
}

// CleanOldStatuses removes status snapshots older than given days
func CleanOldStatuses(daysBefore int) error {
	deleted, err := DeleteOldMinerStatuses(daysBefore)
	if err != nil {
		return err
	}
	if deleted > 0 {
		logger.Info("cleaned old miner statuses",
			zap.Int64("deleted", deleted),
			zap.Int("days_before", daysBefore),
		)
	}
	return nil
}

// CleanOldAgentLogs removes agent logs older than given days.
func CleanOldAgentLogs(daysBefore int) error {
	cutoff := time.Now().Add(-time.Duration(daysBefore) * 24 * time.Hour)
	deleted, err := DeleteAgentLogsBefore(cutoff)
	if err != nil {
		return err
	}
	if deleted > 0 {
		logger.Info("cleaned old agent logs",
			zap.Int64("deleted", deleted),
			zap.Int("days_before", daysBefore),
		)
	}
	return nil
}

// GetHashrateCurve returns the hashrate history for a miner resource (for charts)
func GetHashrateCurve(minerResourceID int64, hours int) ([]HashratePoint, error) {
	if hours <= 0 {
		hours = 24
	}

	statuses, err := GetMinerStatusHistory(minerResourceID, hours*6) // ~10min intervals
	if err != nil {
		return nil, err
	}

	// statuses are ordered by created_at DESC; charts usually expect ASC.
	points := make([]HashratePoint, 0, len(statuses))
	for i := len(statuses) - 1; i >= 0; i-- {
		s := statuses[i]
		ghs5s, ghsav := s.GHs5s, s.GHsAv
		if new5s, newAv, changed := fillGHsFromChainInfo(ghs5s, ghsav, s.ChainInfo); changed {
			ghs5s, ghsav = new5s, newAv
		}
		points = append(points, HashratePoint{
			Time:  s.CreatedAt.Unix(),
			GHs5s: ghs5s,
			GHsAv: ghsav,
		})
	}

	return points, nil
}

type HashratePoint struct {
	Time  int64   `json:"time"`
	GHs5s float64 `json:"ghs5s"`
	GHsAv float64 `json:"ghsav"`
}

// FarmOverview returns aggregate stats for a farm
type FarmOverview struct {
	FarmID      int64   `json:"farm_id"`
	FarmName    string  `json:"farm_name"`
	FarmCode    string  `json:"farm_code"`
	TotalMiners int64   `json:"total_miners"`
	BoundMiners int64   `json:"bound_miners"`
	OnlineRate  float64 `json:"online_rate"`
	TotalGHs5s  float64 `json:"total_ghs5s"`
	TotalGHsAv  float64 `json:"total_ghsav"`
}

func GetFarmOverview(farmID int64) (*FarmOverview, error) {
	f, err := GetFarmByID(farmID)
	if err != nil || f == nil {
		return nil, fmt.Errorf("farm not found")
	}

	type countResult struct {
		Total    int64   `xorm:"total"`
		Bound    int64   `xorm:"bound"`
		SumGHs5s float64 `xorm:"sum_ghs5s"`
		SumGHsAv float64 `xorm:"sum_ghsav"`
	}
	var result countResult

	_, err = db.Engine().SQL(`
		SELECT 
			COUNT(*) as total,
			SUM(CASE WHEN status = 'bound' THEN 1 ELSE 0 END) as bound,
			COALESCE(SUM(ghs5s), 0) as sum_ghs5s,
			COALESCE(SUM(ghsav), 0) as sum_ghsav
		FROM farm_miner_resources 
		WHERE farm_id = ?
	`, farmID).Get(&result)
	if err != nil {
		return nil, err
	}

	onlineRate := 0.0
	if result.Total > 0 {
		// "online" = bound + heartbeat within 10min
		var onlineCount int64
		cutoff := time.Now().Add(-10 * time.Minute)
		onlineCount, _ = db.Engine().Where("farm_id = ? AND heartbeat_time > ?", farmID, cutoff).Count(&MinerResource{})
		onlineRate = float64(onlineCount) / float64(result.Total) * 100
	}

	return &FarmOverview{
		FarmID:      f.ID,
		FarmName:    f.Name,
		FarmCode:    f.Code,
		TotalMiners: result.Total,
		BoundMiners: result.Bound,
		OnlineRate:  onlineRate,
		TotalGHs5s:  result.SumGHs5s,
		TotalGHsAv:  result.SumGHsAv,
	}, nil
}

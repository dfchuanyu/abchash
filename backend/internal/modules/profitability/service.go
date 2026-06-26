package profitability

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"cloud-platform/backend/internal/modules/miner"
	"cloud-platform/backend/internal/shared/logger"
	"go.uber.org/zap"
)

type Service struct {
	provider *NetworkProvider
}

func NewService() *Service {
	return &Service{
		provider: GetNetworkProvider(),
	}
}

func (s *Service) getNetworkStats(coin string) *NetworkStats {
	return s.provider.GetStats(coin)
}

// parseHashrateToTH 将算力字符串转换为 TH/s
// "18G" / "18GH/S" → 0.018 TH/s (18 GH/s)
// "9500MH/S" → 0.0095 TH/s
// "1.5T" / "1.5TH/S" → 1.5 TH/s
func parseHashrateToTH(hashrate string) float64 {
	hashrate = strings.TrimSpace(hashrate)
	if hashrate == "" {
		return 0
	}

	var multiplier float64 = 1
	hashrate = strings.ToUpper(hashrate)
	if strings.HasSuffix(hashrate, "TH/S") {
		hashrate = strings.TrimSuffix(hashrate, "TH/S")
		multiplier = 1
	} else if strings.HasSuffix(hashrate, "T") {
		hashrate = strings.TrimSuffix(hashrate, "T")
		multiplier = 1
	} else if strings.HasSuffix(hashrate, "GH/S") {
		hashrate = strings.TrimSuffix(hashrate, "GH/S")
		multiplier = 0.001
	} else if strings.HasSuffix(hashrate, "G") {
		hashrate = strings.TrimSuffix(hashrate, "G")
		multiplier = 0.001
	} else if strings.HasSuffix(hashrate, "MH/S") {
		hashrate = strings.TrimSuffix(hashrate, "MH/S")
		multiplier = 0.000001
	}

	val, err := strconv.ParseFloat(strings.TrimSpace(hashrate), 64)
	if err != nil {
		return 0
	}

	return val * multiplier
}

// parsePowerToWatt 将功耗字符串转换为瓦特: "3725W" → 3725
func parsePowerToWatt(power string) float64 {
	power = strings.TrimSpace(power)
	if power == "" {
		return 0
	}
	power = strings.ToUpper(power)
	power = strings.TrimSuffix(power, "W")
	power = strings.Split(power, "±")[0]
	power = strings.TrimSpace(power)

	val, err := strconv.ParseFloat(power, 64)
	if err != nil {
		return 0
	}
	return val
}

// parseHostingFee 解析托管费字符串 "$0.0780/kWh" → 0.0780
func parseHostingFee(fee string) float64 {
	fee = strings.TrimSpace(fee)
	if fee == "" {
		return 0
	}
	fee = strings.Replace(fee, "$", "", 1)
	fee = strings.Split(fee, "/")[0]
	fee = strings.TrimSpace(fee)

	val, err := strconv.ParseFloat(fee, 64)
	if err != nil {
		return 0
	}
	return val
}

// calculateDailyCoins 计算每日币收益（BTC/LTC 通用）
// 公式: (hashrate_H/s * 86400 * block_reward) / (difficulty * 2^32)
func calculateDailyCoins(hashrateTH float64, stats *NetworkStats) float64 {
	if stats.Difficulty <= 0 || hashrateTH <= 0 {
		return 0
	}
	hashPerSecond := hashrateTH * 1e12
	daily := (hashPerSecond * 86400 * stats.BlockReward) / (stats.Difficulty * math.Pow(2, 32))
	return daily
}

// GetEarnings 获取收益走势数据
func (s *Service) GetEarnings(ctx context.Context, query EarningsQuery) (*EarningsResponse, error) {
	var minerBase *miner.Miner
	var err error

	if query.HostedMinerID > 0 {
		hosted, e := miner.GetHostedMinerByID(query.HostedMinerID)
		if e != nil {
			return nil, fmt.Errorf("在架矿机不存在")
		}
		minerBase, err = miner.GetMinerByID(hosted.MinerID)
		if err != nil {
			return nil, fmt.Errorf("矿机基础信息不存在")
		}
	} else if query.MinerID > 0 {
		minerBase, err = miner.GetMinerByID(query.MinerID)
		if err != nil {
			return nil, fmt.Errorf("矿机不存在")
		}
	} else {
		return nil, fmt.Errorf("请指定矿机ID")
	}

	days := query.Days
	if days <= 0 || days > 90 {
		days = 30
	}

	coin := algorithmToCoin(minerBase.Algorithm)
	stats := s.getNetworkStats(coin)
	unit := strings.ToLower(strings.TrimSpace(query.Unit))
	if unit != "usd" {
		unit = "coin"
	}
	if err := s.ensureRecentDailyEarnings(ctx, minerBase, days); err != nil {
		return nil, err
	}

	endDate := time.Now()
	startDate := endDate.AddDate(0, 0, -days+1)
	repo := NewEarningsRepository()
	records, err := repo.ListByMinerAndDateRange(ctx, minerBase.ID, startDate.Format("2006-01-02"), endDate.Format("2006-01-02"))
	if err != nil {
		return nil, err
	}
	recordMap := make(map[string]*DailyEarningRecord)
	for _, r := range records {
		recordMap[r.Date] = r
	}

	earnings := make([]DailyEarning, 0, days)
	totalCoin := 0.0
	totalUSD := 0.0

	for i := 0; i < days; i++ {
		date := startDate.AddDate(0, 0, i)
		key := date.Format("2006-01-02")
		if rec, ok := recordMap[key]; ok {
			earnings = append(earnings, DailyEarning{
				Date:        date.Format("01/02"),
				EarningCoin: rec.EarningCoin,
				EarningUSD:  rec.EarningUSD,
				Difficulty:  rec.Difficulty,
				CoinPrice:   rec.CoinPrice,
			})
			totalCoin += rec.EarningCoin
			totalUSD += rec.EarningUSD
		} else {
			earnings = append(earnings, DailyEarning{
				Date:        date.Format("01/02"),
				EarningCoin: 0,
				EarningUSD:  0,
				Difficulty:  0,
				CoinPrice:   0,
			})
		}
	}

	return &EarningsResponse{
		MinerName: minerBase.Name,
		Hashrate:  minerBase.Hashrate,
		Algorithm: minerBase.Algorithm,
		Coin:      func() string { if unit == "usd" { return "USD" }; return coin }(),
		Unit:      unit,
		Days:      days,
		Earnings:  earnings,
		Summary: EarningsSummary{
			TotalCoin:        math.Round(totalCoin*100000000) / 100000000,
			TotalUSD:         math.Round(totalUSD*100) / 100,
			AvgDailyCoin:     math.Round(totalCoin/float64(days)*100000000) / 100000000,
			AvgDailyUSD:      math.Round(totalUSD/float64(days)*100) / 100,
			CurrentCoinPrice: stats.CoinPrice,
		},
	}, nil
}

// GenerateDailyEarnings calculates and stores daily earnings for all miners
func GenerateDailyEarnings() error {
	service := NewService()
	return service.GenerateDailyEarningsForDate(context.Background(), time.Now())
}

func (s *Service) GenerateDailyEarningsForDate(ctx context.Context, date time.Time) error {
	repo := &miner.Repository{}
	miners, _, err := repo.ListMiners(ctx, miner.ListQuery{Page: 1, PageSize: 1000, ShowAll: true})
	if err != nil {
		return fmt.Errorf("获取矿机列表失败: %w", err)
	}
	dateStr := date.Format("2006-01-02")
	earnRepo := NewEarningsRepository()
	for _, m := range miners {
		if m == nil {
			continue
		}
		if err := s.upsertDailyEarning(ctx, earnRepo, m, dateStr); err != nil {
			logger.Warn("daily earnings upsert failed",
				zap.Int64("miner_id", m.ID),
				zap.String("date", dateStr),
				zap.Error(err),
			)
		}
	}
	return nil
}

func (s *Service) ensureRecentDailyEarnings(ctx context.Context, minerBase *miner.Miner, days int) error {
	if minerBase == nil {
		return fmt.Errorf("矿机不存在")
	}
	if days <= 0 || days > 90 {
		days = 30
	}
	endDate := time.Now()
	startDate := endDate.AddDate(0, 0, -days+1)
	repo := NewEarningsRepository()
	records, err := repo.ListByMinerAndDateRange(ctx, minerBase.ID, startDate.Format("2006-01-02"), endDate.Format("2006-01-02"))
	if err != nil {
		return err
	}
	exists := make(map[string]bool)
	for _, r := range records {
		exists[r.Date] = true
	}
	date := startDate
	for date.After(endDate) == false {
		key := date.Format("2006-01-02")
		if !exists[key] {
			if err := s.upsertDailyEarning(ctx, repo, minerBase, key); err != nil {
				logger.Warn("daily earnings backfill failed",
					zap.Int64("miner_id", minerBase.ID),
					zap.String("date", key),
					zap.Error(err),
				)
			}
		}
		date = date.AddDate(0, 0, 1)
	}
	return nil
}

func (s *Service) upsertDailyEarning(ctx context.Context, repo *EarningsRepository, minerBase *miner.Miner, dateStr string) error {
	coin := algorithmToCoin(minerBase.Algorithm)
	stats := s.getNetworkStats(coin)
	hashrateTH := parseHashrateToTH(minerBase.Hashrate)
	dailyCoin := calculateDailyCoins(hashrateTH, stats)
	dailyUSD := dailyCoin * stats.CoinPrice

	record := &DailyEarningRecord{
		MinerID:     minerBase.ID,
		Date:        dateStr,
		MinerName:   minerBase.Name,
		Hashrate:    minerBase.Hashrate,
		Algorithm:   minerBase.Algorithm,
		Coin:        coin,
		EarningCoin: math.Round(dailyCoin*100000000) / 100000000,
		EarningUSD:  math.Round(dailyUSD*100) / 100,
		CoinPrice:   stats.CoinPrice,
		Difficulty:  stats.Difficulty,
		HashrateTH:  hashrateTH,
	}
	return repo.Upsert(ctx, record)
}

// EstimateProfit 收益预估
func (s *Service) EstimateProfit(ctx context.Context, req ProfitEstimateRequest) (*ProfitEstimateResponse, error) {
	var minerBase *miner.Miner
	var err error
	var hostedMinerData *miner.HostedMiner

	if req.MinerID > 0 {
		minerBase, err = miner.GetMinerByID(req.MinerID)
		if err != nil {
			return nil, fmt.Errorf("矿机不存在")
		}
	} else {
		return nil, fmt.Errorf("请指定矿机ID")
	}

	if req.HostedMinerID > 0 {
		hostedMinerData, err = miner.GetHostedMinerByID(req.HostedMinerID)
		if err != nil {
			hostedMinerData = nil
		}
	}

	coin := algorithmToCoin(minerBase.Algorithm)
	stats := s.getNetworkStats(coin)

	quantity := req.Quantity
	if quantity <= 0 {
		quantity = 1
	}
	days := req.Days
	if days <= 0 {
		days = 365
	}
	coinPrice := req.CoinPrice
	if coinPrice <= 0 {
		coinPrice = stats.CoinPrice
	}
	var elecPrice float64
	if req.ElecPrice != nil {
		elecPrice = *req.ElecPrice
		if elecPrice < 0 {
			elecPrice = 0
		}
	} else {
		if hostedMinerData != nil {
			elecPrice = parseHostingFee(hostedMinerData.HostingFee)
		}
		if elecPrice <= 0 {
			elecPrice = 0.078
		}
	}

	hashrateTH := parseHashrateToTH(minerBase.Hashrate)
	powerWatt := parsePowerToWatt(minerBase.Power)

	// LTC 收入
	dailyCoinPerUnit := calculateDailyCoins(hashrateTH, stats)
	dailyCoin := dailyCoinPerUnit * float64(quantity)
	dailyIncomeUSD := dailyCoin * coinPrice

	// DOGE 联合挖矿收入（Scrypt merged mining — 同算力零额外成本）
	dailyDoge := 0.0
	dailyDogeUSD := 0.0
	dogePrice := 0.0
	if coin == "LTC" {
		dogeStats := s.getNetworkStats("DOGE")
		dailyDogePerUnit := calculateDailyCoins(hashrateTH, dogeStats)
		dailyDoge = dailyDogePerUnit * float64(quantity)
		dogePrice = dogeStats.CoinPrice
		dailyDogeUSD = dailyDoge * dogePrice
	}

	dailyTotalIncomeUSD := dailyIncomeUSD + dailyDogeUSD

	dailyElecKWh := powerWatt / 1000 * 24 * float64(quantity)
	dailyElecCost := dailyElecKWh * elecPrice

	dailyHostingFee := 0.0
	if hostedMinerData != nil {
		dailyHostingFee = parseHostingFee(hostedMinerData.HostingDaily) * float64(quantity)
	}

	dailyProfit := dailyTotalIncomeUSD - dailyElecCost - dailyHostingFee

	machinePrice := 0.0
	if hostedMinerData != nil {
		machinePrice = hostedMinerData.Price * float64(quantity)
	}
	roiDays := 0
	if dailyProfit > 0 && machinePrice > 0 {
		roiDays = int(math.Ceil(machinePrice / dailyProfit))
	}

	dailyProfitRate := 0.0
	if dailyTotalIncomeUSD > 0 {
		dailyProfitRate = math.Round(dailyProfit/dailyTotalIncomeUSD*10000) / 100
	}
	roundedDailyProfit := math.Round(dailyProfit*100) / 100
	monthlyProfit := roundedDailyProfit * 30
	monthlyProfitRate := dailyProfitRate

	return &ProfitEstimateResponse{
		MinerName:           minerBase.Name,
		Hashrate:            minerBase.Hashrate,
		Power:               minerBase.Power,
		Coin:                coin,
		Algorithm:           minerBase.Algorithm,
		Quantity:            quantity,
		DailyIncomeCoin:     math.Round(dailyCoin*100000000) / 100000000,
		DailyIncomeUSD:      math.Round(dailyIncomeUSD*100) / 100,
		TotalIncomeCoin:     math.Round(dailyCoin*float64(days)*100000000) / 100000000,
		TotalIncomeUSD:      math.Round(dailyIncomeUSD*float64(days)*100) / 100,
		DailyIncomeDoge:     math.Round(dailyDoge*100) / 100,
		DailyIncomeDogeUSD:  math.Round(dailyDogeUSD*100) / 100,
		DogePrice:           dogePrice,
		DailyTotalIncomeUSD: math.Round(dailyTotalIncomeUSD*100) / 100,
		DailyElecCost:       math.Round(dailyElecCost*100) / 100,
		TotalElecCost:       math.Round(dailyElecCost*float64(days)*100) / 100,
		DailyHostingFee:     math.Round(dailyHostingFee*100) / 100,
		TotalHostingFee:     math.Round(dailyHostingFee*float64(days)*100) / 100,
		DailyProfitUSD:      math.Round(dailyProfit*100) / 100,
		TotalProfitUSD:      math.Round(dailyProfit*float64(days)*100) / 100,
		DailyProfitRate:     dailyProfitRate,
		MonthlyProfitUSD:    math.Round(monthlyProfit*100) / 100,
		MonthlyProfitRate:   monthlyProfitRate,
		ROIDays:             roiDays,
		MinerPrice:          machinePrice,
		CoinPrice:           coinPrice,
		ElecPrice:           elecPrice,
		NetworkDifficulty:   stats.Difficulty,
		Days:                days,
	}, nil
}

// GetNetworkStats 获取网络统计数据
func (s *Service) GetNetworkStats(ctx context.Context, coin string) *NetworkStats {
	if coin == "" {
		coin = "BTC"
	}
	return s.getNetworkStats(coin)
}

// GetAllNetworkStats 获取所有币种的网络统计数据
func (s *Service) GetAllNetworkStats(ctx context.Context) map[string]*NetworkStats {
	return s.provider.GetAllStats()
}

// ListMinersForCalculator 获取可用矿机列表（供计算器下拉选择）
func (s *Service) ListMinersForCalculator(ctx context.Context) ([]MinerForCalculator, error) {
	repo := &miner.Repository{}
	miners, _, err := repo.ListMiners(ctx, miner.ListQuery{
		Page:     1,
		PageSize: 100,
	})
	if err != nil {
		return nil, fmt.Errorf("获取矿机列表失败: %v", err)
	}

	result := make([]MinerForCalculator, 0, len(miners))
	for _, m := range miners {
		result = append(result, MinerForCalculator{
			ID:        m.ID,
			Name:      m.Name,
			Hashrate:  m.Hashrate,
			Power:     m.Power,
			Algorithm: m.Algorithm,
			Currency:  m.Currency,
		})
	}
	return result, nil
}

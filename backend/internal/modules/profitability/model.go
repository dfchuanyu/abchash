package profitability

import (
	"fmt"
	"time"
)

// ===== API 请求/响应 =====

// EarningsQuery 收益查询参数
type EarningsQuery struct {
	MinerID       int64  `form:"miner_id"`
	HostedMinerID int64  `form:"hosted_miner_id"`
	Days          int    `form:"days"`
	Unit          string `form:"unit"`
}

// DailyEarning 单日收益数据
type DailyEarning struct {
	Date        string  `json:"date"`
	EarningCoin float64 `json:"earning_coin"`
	EarningUSD  float64 `json:"earning_usd"`
	Difficulty  float64 `json:"difficulty"`
	CoinPrice   float64 `json:"coin_price"`
}

// DailyEarningRecord stores daily earnings for each miner type
type DailyEarningRecord struct {
	ID          int64     `json:"id" xorm:"'id' pk autoincr"`
	MinerID     int64     `json:"miner_id" xorm:"'miner_id' notnull index unique(uniq_miner_date)"`
	Date        string    `json:"date" xorm:"varchar(10) notnull unique(uniq_miner_date)"`
	MinerName   string    `json:"miner_name" xorm:"varchar(200) notnull"`
	Hashrate    string    `json:"hashrate" xorm:"varchar(50)"`
	Algorithm   string    `json:"algorithm" xorm:"varchar(50)"`
	Coin        string    `json:"coin" xorm:"varchar(20)"`
	EarningCoin float64   `json:"earning_coin" xorm:"decimal(20,8) notnull"`
	EarningUSD  float64   `json:"earning_usd" xorm:"'earning_usd' decimal(20,2) notnull"`
	CoinPrice   float64   `json:"coin_price" xorm:"decimal(20,6)"`
	Difficulty  float64   `json:"difficulty" xorm:"decimal(30,6)"`
	HashrateTH  float64   `json:"hashrate_th" xorm:"'hashrate_th' decimal(20,8)"`
	CreatedAt   time.Time `json:"created_at" xorm:"created"`
	UpdatedAt   time.Time `json:"updated_at" xorm:"updated"`
}

func (DailyEarningRecord) TableName() string { return "miner_daily_earnings" }

// EarningsResponse 收益走势响应
type EarningsResponse struct {
	MinerName string          `json:"miner_name"`
	Hashrate  string          `json:"hashrate"`
	Algorithm string          `json:"algorithm"`
	Coin      string          `json:"coin"`
	Unit      string          `json:"unit"`
	Days      int             `json:"days"`
	Earnings  []DailyEarning  `json:"earnings"`
	Summary   EarningsSummary `json:"summary"`
}

// EarningsSummary 收益汇总
type EarningsSummary struct {
	TotalCoin        float64 `json:"total_coin"`
	TotalUSD         float64 `json:"total_usd"`
	AvgDailyCoin     float64 `json:"avg_daily_coin"`
	AvgDailyUSD      float64 `json:"avg_daily_usd"`
	CurrentCoinPrice float64 `json:"current_coin_price"`
}

// ProfitEstimateRequest 收益预估请求
type ProfitEstimateRequest struct {
	MinerID       int64    `json:"miner_id"`
	HostedMinerID int64    `json:"hosted_miner_id"`
	Quantity      int      `json:"quantity"`
	ElecPrice     *float64 `json:"elec_price"`
	CoinPrice     float64  `json:"coin_price"`
	Days          int      `json:"days"`
}

// ProfitEstimateResponse 收益预估响应
type ProfitEstimateResponse struct {
	MinerName string `json:"miner_name"`
	Hashrate  string `json:"hashrate"`
	Power     string `json:"power"`
	Coin      string `json:"coin"`
	Algorithm string `json:"algorithm"`
	Quantity  int    `json:"quantity"`
	// LTC 收入
	DailyIncomeCoin float64 `json:"daily_income_coin"`
	DailyIncomeUSD  float64 `json:"daily_income_usd"`
	TotalIncomeCoin float64 `json:"total_income_coin"`
	TotalIncomeUSD  float64 `json:"total_income_usd"`
	// DOGE 联合挖矿收入（Scrypt merged mining）
	DailyIncomeDoge    float64 `json:"daily_income_doge"`
	DailyIncomeDogeUSD float64 `json:"daily_income_doge_usd"`
	DogePrice          float64 `json:"doge_price"`
	// 合计收入（LTC + DOGE）
	DailyTotalIncomeUSD float64 `json:"daily_total_income_usd"`
	// 成本
	DailyElecCost   float64 `json:"daily_elec_cost"`
	TotalElecCost   float64 `json:"total_elec_cost"`
	DailyHostingFee float64 `json:"daily_hosting_fee"`
	TotalHostingFee float64 `json:"total_hosting_fee"`
	// 利润（基于 LTC + DOGE 合计收入）
	DailyProfitUSD    float64 `json:"daily_profit_usd"`
	TotalProfitUSD    float64 `json:"total_profit_usd"`
	DailyProfitRate   float64 `json:"daily_profit_rate"`
	MonthlyProfitUSD  float64 `json:"monthly_profit_usd"`
	MonthlyProfitRate float64 `json:"monthly_profit_rate"`
	ROIDays           int     `json:"roi_days"`
	// 矿机价格
	MinerPrice float64 `json:"miner_price"`
	// 参数
	CoinPrice         float64 `json:"coin_price"`
	ElecPrice         float64 `json:"elec_price"`
	NetworkDifficulty float64 `json:"network_difficulty"`
	Days              int     `json:"days"`
}

// MinerForCalculator 计算器用矿机简要信息
type MinerForCalculator struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Hashrate  string `json:"hashrate"`
	Power     string `json:"power"`
	Algorithm string `json:"algorithm"`
	Currency  string `json:"currency"`
}

// ===== 网络数据 =====

// NetworkStats 全网数据（支持多币种）
type NetworkStats struct {
	Coin              string    `json:"coin"`
	Algorithm         string    `json:"algorithm"`
	Difficulty        float64   `json:"difficulty"`
	DifficultyDisplay string    `json:"difficulty_display"`
	HashRate          float64   `json:"hash_rate"`
	HashRateDisplay   string    `json:"hash_rate_display"`
	CoinPrice         float64   `json:"coin_price"`
	BlockReward       float64   `json:"block_reward"`
	UpdatedAt         time.Time `json:"updated_at"`
}

func (n *NetworkStats) FillDisplay() {
	n.HashRateDisplay = FormatHashRate(n.HashRate)
	n.DifficultyDisplay = FormatDifficulty(n.Difficulty)
}

func FormatHashRate(hps float64) string {
	switch {
	case hps >= 1e18:
		return fmt.Sprintf("%.2f EH/s", hps/1e18)
	case hps >= 1e15:
		return fmt.Sprintf("%.2f PH/s", hps/1e15)
	case hps >= 1e12:
		return fmt.Sprintf("%.2f TH/s", hps/1e12)
	case hps >= 1e9:
		return fmt.Sprintf("%.2f GH/s", hps/1e9)
	case hps >= 1e6:
		return fmt.Sprintf("%.2f MH/s", hps/1e6)
	default:
		return fmt.Sprintf("%.0f H/s", hps)
	}
}

func FormatDifficulty(d float64) string {
	switch {
	case d >= 1e15:
		return fmt.Sprintf("%.2f P", d/1e15)
	case d >= 1e12:
		return fmt.Sprintf("%.2f T", d/1e12)
	case d >= 1e9:
		return fmt.Sprintf("%.2f G", d/1e9)
	case d >= 1e6:
		return fmt.Sprintf("%.2f M", d/1e6)
	case d >= 1e3:
		return fmt.Sprintf("%.2f K", d/1e3)
	default:
		return fmt.Sprintf("%.0f", d)
	}
}

// algorithmToCoin 根据算法判断币种
func algorithmToCoin(algorithm string) string {
	switch algorithm {
	case "Scrypt":
		return "LTC"
	default:
		return "BTC"
	}
}

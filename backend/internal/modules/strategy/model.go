package strategy

import (
	"time"
)

// ===== 币种 =====

type Coin struct {
	ID        int64     `json:"id" xorm:"'id' pk autoincr"`
	Name      string    `json:"name" xorm:"varchar(50) notnull"`           // Bitcoin, Litecoin
	Code      string    `json:"code" xorm:"varchar(20) notnull unique"`    // BTC, LTC, DOGE
	Algorithm string    `json:"algorithm" xorm:"varchar(50)"`              // SHA256, Scrypt
	Frequency string    `json:"frequency" xorm:"varchar(50)"`             // 默认挖矿频率
	Icon      string    `json:"icon" xorm:"varchar(500)"`
	Status    string    `json:"status" xorm:"varchar(20) notnull default 'active'"`
	SortOrder int       `json:"sort_order" xorm:"notnull default 0"`
	CreatedAt time.Time `json:"created_at" xorm:"created"`
	UpdatedAt time.Time `json:"updated_at" xorm:"updated"`
}

func (Coin) TableName() string { return "coins" }

// ===== 矿池 =====

type Pool struct {
	ID        int64     `json:"id" xorm:"'id' pk autoincr"`
	Name      string    `json:"name" xorm:"varchar(100) notnull"`         // F2Pool, AntPool
	URL       string    `json:"url" xorm:"'url' varchar(500) notnull"`    // stratum+tcp://...
	CoinCode  string    `json:"coin_code" xorm:"varchar(20) notnull index"` // BTC
	Region    string    `json:"region" xorm:"varchar(50)"`                // US, Asia
	Website   string    `json:"website" xorm:"varchar(500)"`
	Status    string    `json:"status" xorm:"varchar(20) notnull default 'active'"`
	SortOrder int       `json:"sort_order" xorm:"notnull default 0"`
	CreatedAt time.Time `json:"created_at" xorm:"created"`
	UpdatedAt time.Time `json:"updated_at" xorm:"updated"`
}

func (Pool) TableName() string { return "pools" }

// ===== 挖矿策略 =====

type Strategy struct {
	ID        int64     `json:"id" xorm:"'id' pk autoincr"`
	UserID    int64     `json:"user_id" xorm:"'user_id' notnull index"`
	Name      string    `json:"name" xorm:"varchar(100) notnull"`
	CoinCode  string    `json:"coin_code" xorm:"varchar(20) notnull"`
	// 主矿池
	Pool1URL  string    `json:"pool1_url" xorm:"'pool1_url' varchar(500) notnull"`
	Pool1User string    `json:"pool1_user" xorm:"varchar(200) notnull"`
	Pool1Pass string    `json:"pool1_pass" xorm:"varchar(200) default 'x'"`
	// 备矿池 2
	Pool2URL  string    `json:"pool2_url" xorm:"'pool2_url' varchar(500)"`
	Pool2User string    `json:"pool2_user" xorm:"varchar(200)"`
	Pool2Pass string    `json:"pool2_pass" xorm:"varchar(200)"`
	// 备矿池 3
	Pool3URL  string    `json:"pool3_url" xorm:"'pool3_url' varchar(500)"`
	Pool3User string    `json:"pool3_user" xorm:"varchar(200)"`
	Pool3Pass string    `json:"pool3_pass" xorm:"varchar(200)"`
	// VolcMiner 扩展参数
	Freq         string `json:"freq" xorm:"varchar(20)"`
	RunMode      string `json:"run_mode" xorm:"varchar(10) default '0'"`
	Voltage      string `json:"voltage" xorm:"varchar(20)"`
	SramVoltage  string `json:"sram_voltage" xorm:"varchar(10)"`
	FanCustomize string `json:"fan_customize" xorm:"varchar(10) default 'false'"`
	FanFront     string `json:"fan_front" xorm:"varchar(10)"`
	FanBack      string `json:"fan_back" xorm:"varchar(10)"`
	//
	Status    string    `json:"status" xorm:"varchar(20) notnull default 'active'"`
	CreatedAt time.Time `json:"created_at" xorm:"created"`
	UpdatedAt time.Time `json:"updated_at" xorm:"updated"`
}

func (Strategy) TableName() string { return "strategies" }

type StrategyStatus string

const (
	StrategyStatusActive   StrategyStatus = "active"
	StrategyStatusDisabled StrategyStatus = "disabled"
)

// BuildMinerConf converts a strategy to the miner config format expected by VolcMiner set_miner_conf.cgi
func (s *Strategy) BuildMinerConf() map[string]string {
	conf := map[string]string{
		"_bb_pool1url":                  s.Pool1URL,
		"_bb_pool1user":                 s.Pool1User,
		"_bb_pool1pw":                   emptyFallback(s.Pool1Pass, "x"),
		"_bb_pool2url":                  s.Pool2URL,
		"_bb_pool2user":                 s.Pool2User,
		"_bb_pool2pw":                   s.Pool2Pass,
		"_bb_pool3url":                  s.Pool3URL,
		"_bb_pool3user":                 s.Pool3User,
		"_bb_pool3pw":                   s.Pool3Pass,
		"_bb_coin_type":                 s.CoinCode,
		"_bb_freq":                      emptyFallback(s.Freq, "1800"),
		"_bb_runmode":                   emptyFallback(s.RunMode, "0"),
		"_bb_voltage_customize_value":   s.Voltage,
		"_bb_ema":                       s.SramVoltage,
		"_bb_fan_customize_switch":      emptyFallback(s.FanCustomize, "false"),
		"_bb_fan_customize_value_front": s.FanFront,
		"_bb_fan_customize_value_back":  s.FanBack,
		"_bb_nobeeper":                  "",
		"_bb_notempoverctrl":            "false",
		"_bb_debug":                     "false",
	}
	return conf
}

func emptyFallback(val, fallback string) string {
	if val == "" {
		return fallback
	}
	return val
}

// ===== API 请求结构 =====

type CreateStrategyRequest struct {
	Name         string `json:"name" binding:"required"`
	CoinCode     string `json:"coin_code" binding:"required"`
	Pool1URL     string `json:"pool1_url" binding:"required"`
	Pool1User    string `json:"pool1_user" binding:"required"`
	Pool1Pass    string `json:"pool1_pass"`
	Pool2URL     string `json:"pool2_url"`
	Pool2User    string `json:"pool2_user"`
	Pool2Pass    string `json:"pool2_pass"`
	Pool3URL     string `json:"pool3_url"`
	Pool3User    string `json:"pool3_user"`
	Pool3Pass    string `json:"pool3_pass"`
	Freq         string `json:"freq"`
	RunMode      string `json:"run_mode"`
	Voltage      string `json:"voltage"`
	SramVoltage  string `json:"sram_voltage"`
	FanCustomize string `json:"fan_customize"`
	FanFront     string `json:"fan_front"`
	FanBack      string `json:"fan_back"`
}

type UpdateStrategyRequest struct {
	Name         string `json:"name"`
	CoinCode     string `json:"coin_code"`
	Pool1URL     string `json:"pool1_url"`
	Pool1User    string `json:"pool1_user"`
	Pool1Pass    string `json:"pool1_pass"`
	Pool2URL     string `json:"pool2_url"`
	Pool2User    string `json:"pool2_user"`
	Pool2Pass    string `json:"pool2_pass"`
	Pool3URL     string `json:"pool3_url"`
	Pool3User    string `json:"pool3_user"`
	Pool3Pass    string `json:"pool3_pass"`
	Freq         string `json:"freq"`
	RunMode      string `json:"run_mode"`
	Voltage      string `json:"voltage"`
	SramVoltage  string `json:"sram_voltage"`
	FanCustomize string `json:"fan_customize"`
	FanFront     string `json:"fan_front"`
	FanBack      string `json:"fan_back"`
}

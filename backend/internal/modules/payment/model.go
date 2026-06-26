package payment

import "time"

// ===== 支付方式配置 =====

// PaymentMethod 支持的加密货币支付方式
type PaymentMethod struct {
	ID            int64     `json:"id" xorm:"'id' pk autoincr"`
	Currency      string    `json:"currency" xorm:"varchar(20) notnull unique"`        // USDT, USDC, BTC, ETH
	Name          string    `json:"name" xorm:"varchar(50) notnull"`                   // 显示名称
	Icon          string    `json:"icon" xorm:"varchar(10)"`                           // 图标字符，如 T, S, B, E
	IconClass     string    `json:"icon_class" xorm:"varchar(30)"`                     // CSS 图标样式类名
	ExchangeRate  float64   `json:"exchange_rate" xorm:"decimal(20,8) notnull default 1"` // 对 USD 汇率（1 该币 = ? USD）
	RateDesc      string    `json:"rate_desc" xorm:"varchar(100)"`                     // 汇率描述，如 "1 USDT ≈ $1.00"
	Networks      string    `json:"networks" xorm:"text"`                              // 支持的网络列表，JSON 数组
	Enabled       bool      `json:"enabled" xorm:"notnull default true"`               // 是否启用
	SortOrder     int       `json:"sort_order" xorm:"notnull default 0"`               // 排序
	CreatedAt     time.Time `json:"created_at" xorm:"created"`
	UpdatedAt     time.Time `json:"updated_at" xorm:"updated"`
}

func (PaymentMethod) TableName() string { return "payment_methods" }

// ===== API 响应 =====

// PaymentMethodOption 前端支付方式选项
type PaymentMethodOption struct {
	Currency     string   `json:"currency"`
	Name         string   `json:"name"`
	Icon         string   `json:"icon"`
	IconClass    string   `json:"icon_class"`
	ExchangeRate float64  `json:"exchange_rate"`
	RateDesc     string   `json:"rate_desc"`
	Networks     []string `json:"networks"`
}

// PaymentInfo 支付发起后返回给前端的收款信息
type PaymentInfo struct {
	PaymentNo      string  `json:"payment_no"`       // 支付流水号
	WalletAddress  string  `json:"wallet_address"`   // 收款钱包地址
	Currency       string  `json:"currency"`         // 加密货币
	Network        string  `json:"network"`          // 支付网络
	AmountUSD      float64 `json:"amount_usd"`       // USD 金额
	CryptoAmount   string  `json:"crypto_amount"`    // 需支付的加密货币数量
	ExchangeRate   float64 `json:"exchange_rate"`    // 汇率快照
	ExpiredAt      string  `json:"expired_at"`       // 过期时间
}

package billing

import (
	"time"
)

const ElectricityRechargeWindow = 24 * time.Hour

type ElectricityRechargeStatus string

const (
	ElectricityRechargeStatusPending    ElectricityRechargeStatus = "pending"
	ElectricityRechargeStatusCompleted  ElectricityRechargeStatus = "completed"
	ElectricityRechargeStatusExpired    ElectricityRechargeStatus = "expired"
	ElectricityRechargeStatusFailed     ElectricityRechargeStatus = "failed"
	ElectricityRechargeStatusConfirming ElectricityRechargeStatus = "confirming"
)

// Bill represents a billing record
type Bill struct {
	ID          int64     `json:"id" xorm:"'id' pk autoincr"`
	UserID      int64     `json:"user_id" xorm:"'user_id' notnull index"`
	JobID       *int64    `json:"job_id,omitempty" xorm:"'job_id' index"`
	ResourceID  *int64    `json:"resource_id,omitempty" xorm:"'resource_id' index"`
	Type        string    `json:"type" xorm:"varchar(20) notnull"` // usage, recharge, refund
	Amount      float64   `json:"amount" xorm:"decimal(20,4) notnull"`
	Balance     float64   `json:"balance" xorm:"decimal(20,2)"` // balance after this transaction
	Description string    `json:"description" xorm:"varchar(255)"`
	Status      string    `json:"status" xorm:"varchar(20) notnull default 'completed'"`
	CreatedAt   time.Time `json:"created_at" xorm:"created"`
}

// TableName returns the table name
func (Bill) TableName() string {
	return "bills"
}

// BillType represents bill type
type BillType string

const (
	BillTypeUsage    BillType = "usage"
	BillTypeRecharge BillType = "recharge"
	BillTypeRefund   BillType = "refund"
)

// UsageRecord represents hourly usage record
type UsageRecord struct {
	ID           int64     `json:"id" xorm:"'id' pk autoincr"`
	UserID       int64     `json:"user_id" xorm:"'user_id' notnull index"`
	JobID        int64     `json:"job_id" xorm:"'job_id' notnull index"`
	ResourceID   int64     `json:"resource_id" xorm:"'resource_id' notnull index"`
	StartTime    time.Time `json:"start_time" xorm:"notnull"`
	EndTime      time.Time `json:"end_time" xorm:"notnull"`
	Duration     int       `json:"duration" xorm:"notnull"` // in seconds
	PricePerHour float64   `json:"price_per_hour" xorm:"decimal(10,4) notnull"`
	TotalCost    float64   `json:"total_cost" xorm:"decimal(20,4) notnull"`
	Billed       bool      `json:"billed" xorm:"notnull default false"`
	CreatedAt    time.Time `json:"created_at" xorm:"created"`
}

// TableName returns the table name
func (UsageRecord) TableName() string {
	return "usage_records"
}

// ===== 电费账户 =====

// ElectricityAccount 用户电费账户（托管矿机的电费余额）
type ElectricityAccount struct {
	ID            int64     `json:"id" xorm:"'id' pk autoincr"`
	UserID        int64     `json:"user_id" xorm:"'user_id' notnull unique"`               // 每个用户一个电费账户
	Balance       float64   `json:"balance" xorm:"decimal(14,4) notnull default 0"`        // 电费余额 (USDT)
	TotalRecharge float64   `json:"total_recharge" xorm:"decimal(14,4) notnull default 0"` // 累计充值
	TotalConsume  float64   `json:"total_consume" xorm:"decimal(14,4) notnull default 0"`  // 累计消耗
	YesterdayCost float64   `json:"yesterday_cost" xorm:"decimal(14,4) default 0"`         // 昨日消耗
	CreatedAt     time.Time `json:"created_at" xorm:"created"`
	UpdatedAt     time.Time `json:"updated_at" xorm:"updated"`
}

func (ElectricityAccount) TableName() string { return "electricity_accounts" }

// ElectricityRecharge 电费充值记录
type ElectricityRecharge struct {
	ID            int64      `json:"id" xorm:"'id' pk autoincr"`
	UserID        int64      `json:"user_id" xorm:"'user_id' notnull index"`
	OrderNo       string     `json:"order_no" xorm:"varchar(64) notnull unique"`
	Amount        float64    `json:"amount" xorm:"decimal(14,4) notnull"`
	Discount      string     `json:"discount" xorm:"varchar(20)"`
	BonusAmount   float64    `json:"bonus_amount" xorm:"decimal(14,4) notnull default 0"`
	ActualAmount  float64    `json:"actual_amount" xorm:"decimal(14,4) notnull"`
	BalanceAfter  float64    `json:"balance_after" xorm:"decimal(14,4) notnull"`
	PaymentMethod string     `json:"payment_method" xorm:"varchar(50)"`
	Network       string     `json:"network" xorm:"varchar(50)"`
	WalletAddress string     `json:"wallet_address" xorm:"varchar(500)"`
	EncryptedKey  string     `json:"-" xorm:"text"`
	CryptoAmount  string     `json:"crypto_amount" xorm:"varchar(50)"`
	ExchangeRate  float64    `json:"exchange_rate" xorm:"decimal(20,8)"`
	TxHash        string     `json:"tx_hash,omitempty" xorm:"varchar(200)"`
	Confirmations int        `json:"confirmations" xorm:"default 0"`
	// 优惠券
	CouponID       *int64  `json:"coupon_id" xorm:"'coupon_id'"`
	CouponDiscount float64 `json:"coupon_discount" xorm:"decimal(10,2) notnull default 0"`
	//
	Status        string     `json:"status" xorm:"varchar(20) notnull default 'pending'"`
	PaidAt        *time.Time `json:"paid_at"`
	ExpiredAt     *time.Time `json:"expired_at"`
	CreatedAt     time.Time  `json:"created_at" xorm:"created"`
	UpdatedAt     time.Time  `json:"updated_at" xorm:"updated"`
}

func (ElectricityRecharge) TableName() string { return "electricity_recharges" }

// ElectricityConsumption 电费消耗记录（每日扣费）
type ElectricityConsumption struct {
	ID           int64     `json:"id" xorm:"'id' pk autoincr"`
	UserID       int64     `json:"user_id" xorm:"'user_id' notnull index"`
	ContractID   int64     `json:"contract_id" xorm:"'contract_id' notnull index"`         // 关联矿机合约
	ContractType string    `json:"contract_type" xorm:"varchar(20) notnull default 'miner'"` // miner / rental 区分合约类型
	Date         string    `json:"date" xorm:"varchar(10) notnull index"`                  // 消耗日期 2025-01-01
	PowerUsage   float64   `json:"power_usage" xorm:"decimal(10,4)"`                       // 用电量 kWh
	UnitPrice    float64   `json:"unit_price" xorm:"decimal(10,6)"`                        // 单价 $/kWh
	Amount       float64   `json:"amount" xorm:"decimal(14,4) notnull"`                    // 扣费金额
	BalanceAfter float64   `json:"balance_after" xorm:"decimal(14,4)"`                     // 扣费后余额
	CreatedAt    time.Time `json:"created_at" xorm:"created"`
}

func (ElectricityConsumption) TableName() string { return "electricity_consumptions" }

package wallet

import (
	"time"
)

// Transaction represents a wallet transaction (USD balance ledger)
type Transaction struct {
	ID            int64     `json:"id" xorm:"'id' pk autoincr"`
	UserID        int64     `json:"user_id" xorm:"'user_id' notnull index"`
	Type          string    `json:"type" xorm:"varchar(20) notnull"`
	Amount        float64   `json:"amount" xorm:"decimal(20,2) notnull"`
	BalanceBefore float64   `json:"balance_before" xorm:"decimal(20,2) notnull"`
	BalanceAfter  float64   `json:"balance_after" xorm:"decimal(20,2) notnull"`
	Description   string    `json:"description" xorm:"varchar(255)"`
	ReferenceID   string    `json:"reference_id,omitempty" xorm:"'reference_id' varchar(100)"`
	Status        string    `json:"status" xorm:"varchar(20) notnull default 'completed'"`
	CreatedAt     time.Time `json:"created_at" xorm:"created"`
}

func (Transaction) TableName() string { return "transactions" }

type TransactionType string

const (
	TransactionTypeDeposit      TransactionType = "deposit"
	TransactionTypeWithdraw     TransactionType = "withdraw"
	TransactionTypePayment      TransactionType = "payment"
	TransactionTypeRefund       TransactionType = "refund"
	TransactionTypeElectricity  TransactionType = "electricity"
)

type TransactionStatus string

const (
	TransactionStatusPending   TransactionStatus = "pending"
	TransactionStatusCompleted TransactionStatus = "completed"
	TransactionStatusFailed    TransactionStatus = "failed"
)

// RechargeOrder represents a crypto recharge order
type RechargeOrder struct {
	ID            int64      `json:"id" xorm:"'id' pk autoincr"`
	UserID        int64      `json:"user_id" xorm:"'user_id' notnull index"`
	OrderNo       string     `json:"order_no" xorm:"varchar(64) notnull unique"`
	AmountUSD     float64    `json:"amount_usd" xorm:"'amount_usd' decimal(20,2) notnull"`
	Currency      string     `json:"currency" xorm:"varchar(20) notnull"`
	Network       string     `json:"network" xorm:"varchar(50) notnull"`
	WalletAddress string     `json:"wallet_address" xorm:"varchar(500) notnull"`
	CryptoAmount  string     `json:"crypto_amount" xorm:"varchar(50) notnull"`
	ExchangeRate  float64    `json:"exchange_rate" xorm:"decimal(20,8) notnull"`
	TxHash        string     `json:"tx_hash,omitempty" xorm:"varchar(200)"`
	Confirmations int        `json:"confirmations" xorm:"notnull default 0"`
	Status        string     `json:"status" xorm:"varchar(20) notnull default 'pending' index"`
	PaidAt        *time.Time `json:"paid_at,omitempty"`
	ExpiredAt     time.Time  `json:"expired_at" xorm:"notnull"`
	CreatedAt     time.Time  `json:"created_at" xorm:"created"`
	UpdatedAt     time.Time  `json:"updated_at" xorm:"updated"`
}

func (RechargeOrder) TableName() string { return "recharge_orders" }

// DepositAddress stores a per-order generated deposit address with encrypted private key.
type DepositAddress struct {
	ID              int64     `json:"id" xorm:"'id' pk autoincr"`
	Source          string    `json:"source" xorm:"varchar(20) notnull default 'recharge' index"`
	RechargeOrderID int64     `json:"recharge_order_id" xorm:"'recharge_order_id' index"`
	OrderPaymentID  int64     `json:"order_payment_id" xorm:"'order_payment_id' index"`
	Currency        string    `json:"currency" xorm:"varchar(20) notnull"`
	Network         string    `json:"network" xorm:"varchar(50) notnull"`
	Address         string    `json:"address" xorm:"varchar(500) notnull index"`
	DerivationPath  string    `json:"derivation_path" xorm:"varchar(100)"`
	DerivationIndex uint32    `json:"derivation_index" xorm:"notnull default 0"`
	EncryptedKey    string    `json:"-" xorm:"text notnull"`
	DetectedTxHash  string    `json:"detected_tx_hash,omitempty" xorm:"varchar(200)"`
	DetectedAmount  float64   `json:"detected_amount" xorm:"decimal(20,8) default 0"`
	Swept           bool      `json:"swept" xorm:"notnull default false"`
	SweptTxHash     string    `json:"swept_tx_hash,omitempty" xorm:"varchar(200)"`
	CreatedAt       time.Time `json:"created_at" xorm:"created"`
	UpdatedAt       time.Time `json:"updated_at" xorm:"updated"`
}

const (
	DepositSourceRecharge    = "recharge"
	DepositSourceOrder       = "order"
	DepositSourceElectricity = "electricity"
)

func (DepositAddress) TableName() string { return "deposit_addresses" }

type RechargeStatus string

const (
	RechargeStatusPending    RechargeStatus = "pending"
	RechargeStatusSubmitted  RechargeStatus = "submitted"
	RechargeStatusConfirming RechargeStatus = "confirming"
	RechargeStatusCompleted  RechargeStatus = "completed"
	RechargeStatusExpired    RechargeStatus = "expired"
	RechargeStatusFailed     RechargeStatus = "failed"
)

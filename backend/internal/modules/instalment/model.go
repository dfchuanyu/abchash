package instalment

import "time"

type Instalment struct {
	ID           int64     `json:"id" xorm:"'id' pk autoincr"`
	SalesBatchID int64     `json:"sales_batch_id" xorm:"'sales_batch_id' index"`
	Period       int       `json:"period" xorm:"notnull"`            // 3, 6, 12
	FeeRate      float64   `json:"fee_rate" xorm:"decimal(5,4)"`    // 0.05 = 5%
	DownPayment  float64   `json:"down_payment" xorm:"decimal(5,4)"` // 0.3 = 30%
	Status       string    `json:"status" xorm:"varchar(20) default 'active'"` // active, stopped
	CreatedAt    time.Time `json:"created_at" xorm:"created"`
	UpdatedAt    time.Time `json:"updated_at" xorm:"updated"`
}

func (Instalment) TableName() string { return "instalments" }

type InstalmentOrder struct {
	ID              int64      `json:"id" xorm:"'id' pk autoincr"`
	UserID          int64      `json:"user_id" xorm:"'user_id' notnull index"`
	OrderID         int64      `json:"order_id" xorm:"'order_id' notnull index"`
	InstalmentID    int64      `json:"instalment_id" xorm:"'instalment_id' notnull"`
	TotalAmount     float64    `json:"total_amount" xorm:"decimal(14,2)"`
	PaidAmount      float64    `json:"paid_amount" xorm:"decimal(14,2) default 0"`
	Period          int        `json:"period" xorm:"notnull"`
	RemainderPeriod int        `json:"remainder_period" xorm:"notnull"`
	MonthlyAmount   float64    `json:"monthly_amount" xorm:"decimal(14,2)"`
	Status          string     `json:"status" xorm:"varchar(20) default 'new'"` // new, active, overdue, finished
	NextPayDate     *time.Time `json:"next_pay_date"`
	CreatedAt       time.Time  `json:"created_at" xorm:"created"`
	UpdatedAt       time.Time  `json:"updated_at" xorm:"updated"`
}

func (InstalmentOrder) TableName() string { return "instalment_orders" }

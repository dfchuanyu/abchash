package rental

import "time"

type RentalType string

const (
	RentalTypePackage RentalType = "package"
	RentalTypeDaily   RentalType = "daily"
)

type RentalStatus string

const (
	RentalStatusActive  RentalStatus = "active"
	RentalStatusSoldOut RentalStatus = "sold_out"
	RentalStatusOffline RentalStatus = "offline"
)

type ContractStatus string

const (
	ContractStatusActive    ContractStatus = "active"
	ContractStatusExpired   ContractStatus = "expired"
	ContractStatusSuspended ContractStatus = "suspended"
)

// MinerRental 租赁矿机产品
type MinerRental struct {
	ID           int64   `json:"id" xorm:"'id' pk autoincr"`
	MinerID      int64   `json:"miner_id" xorm:"'miner_id' notnull"`
	Slug         string  `json:"slug" xorm:"varchar(100) notnull unique"`
	RentalType   string  `json:"rental_type" xorm:"varchar(20) notnull"` // "package" | "daily"
	Days         int     `json:"days" xorm:"notnull default 1"`
	// 打包价
	Price float64 `json:"price" xorm:"decimal(12,2) default 0"`
	// 分开算
	TotalRent    float64 `json:"total_rent" xorm:"decimal(12,2) default 0"`
	HostingFee   string  `json:"hosting_fee" xorm:"varchar(50)"`
	HostingDaily string  `json:"hosting_daily" xorm:"varchar(50)"`
	// 通用
	AvailableQty int    `json:"available_qty" xorm:"notnull default 0"`
	Status       string `json:"status" xorm:"varchar(20) notnull default 'active'"`
	Pool         string `json:"pool" xorm:"varchar(100)"`
	Location     string `json:"location" xorm:"varchar(100)"`
	Badge        string `json:"badge" xorm:"varchar(50)"`

	CreatedAt time.Time `json:"created_at" xorm:"created"`
	UpdatedAt time.Time `json:"updated_at" xorm:"updated"`
}

func (MinerRental) TableName() string { return "miner_rentals" }

// RentalContract 租赁合约
type RentalContract struct {
	ID            int64      `json:"id" xorm:"'id' pk autoincr"`
	ContractNo    string     `json:"contract_no" xorm:"varchar(64) notnull unique"`
	UserID        int64      `json:"user_id" xorm:"'user_id' notnull index"`
	OrderID       int64      `json:"order_id" xorm:"'order_id' notnull"`
	OrderItemID   int64      `json:"order_item_id" xorm:"'order_item_id'"`
	RentalMinerID int64      `json:"rental_miner_id" xorm:"'rental_miner_id' notnull"`
	MinerID       int64      `json:"miner_id" xorm:"'miner_id' notnull"`
	RentalType    string     `json:"rental_type" xorm:"varchar(20) notnull"`
	Days          int        `json:"days" xorm:"notnull default 1"`
	StartDate     *time.Time `json:"start_date"`
	EndDate       *time.Time `json:"end_date"`
	Status        string     `json:"status" xorm:"varchar(20) notnull default 'active'"`
	ResourceNo    string     `json:"resource_no" xorm:"varchar(50)"`
	StrategyID    *int64     `json:"strategy_id" xorm:"'strategy_id'"`
	// 分开算专用
	ElecPriceKwh    string  `json:"elec_price_kwh" xorm:"varchar(50)"`
	DailyHostingFee float64 `json:"daily_hosting_fee" xorm:"decimal(10,4) default 0"`

	CreatedAt time.Time `json:"created_at" xorm:"created"`
	UpdatedAt time.Time `json:"updated_at" xorm:"updated"`
}

func (RentalContract) TableName() string { return "rental_contracts" }

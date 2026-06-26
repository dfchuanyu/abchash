package channel

import "time"

type ChannelStatus string

const (
	ChannelStatusActive   ChannelStatus = "active"
	ChannelStatusDisabled ChannelStatus = "disabled"
)

// Channel 分销渠道
type Channel struct {
	ID             int64     `json:"id" xorm:"'id' pk autoincr"`
	Name           string    `json:"name" xorm:"varchar(100) notnull"`
	Code           string    `json:"code" xorm:"varchar(50) notnull unique"`
	CommissionRate float64   `json:"commission_rate" xorm:"decimal(6,4) notnull default 0"`
	Status         string    `json:"status" xorm:"varchar(20) notnull default 'active'"`
	Remark         string    `json:"remark" xorm:"varchar(500)"`
	CreatedAt      time.Time `json:"created_at" xorm:"created"`
	UpdatedAt      time.Time `json:"updated_at" xorm:"updated"`
}

func (Channel) TableName() string { return "channels" }

// ChannelUserLink 渠道-用户绑定
type ChannelUserLink struct {
	ID           int64     `json:"id" xorm:"'id' pk autoincr"`
	ChannelID    int64     `json:"channel_id" xorm:"'channel_id' notnull index"`
	UserID       int64     `json:"user_id" xorm:"'user_id' notnull unique"`
	RegisteredAt time.Time `json:"registered_at" xorm:"notnull"`
	CreatedAt    time.Time `json:"created_at" xorm:"created"`
}

func (ChannelUserLink) TableName() string { return "channel_user_links" }

// ChannelCommission 佣金记录
type ChannelCommission struct {
	ID               int64     `json:"id" xorm:"'id' pk autoincr"`
	ChannelID        int64     `json:"channel_id" xorm:"'channel_id' notnull index"`
	UserID           int64     `json:"user_id" xorm:"'user_id' notnull"`
	OrderID          int64     `json:"order_id" xorm:"'order_id' notnull"`
	OrderNo          string    `json:"order_no" xorm:"varchar(64) notnull"`
	OrderAmount      float64   `json:"order_amount" xorm:"decimal(14,2) notnull"`
	CommissionAmount float64   `json:"commission_amount" xorm:"decimal(14,2) notnull"`
	CreatedAt        time.Time `json:"created_at" xorm:"created"`
}

func (ChannelCommission) TableName() string { return "channel_commissions" }

// ChannelWithStats 渠道 + 统计数据（列表用）
type ChannelWithStats struct {
	Channel   `json:",inline"`
	UserCount int64   `json:"user_count"`
	OrderCount int64  `json:"order_count"`
	TotalCommission float64 `json:"total_commission"`
}

package channel

import (
	"time"

	"cloud-platform/backend/internal/shared/db"
)

// ===== Channel =====

func CreateChannel(c *Channel) error {
	_, err := db.Engine().Insert(c)
	return err
}

func UpdateChannel(c *Channel) error {
	_, err := db.Engine().ID(c.ID).AllCols().Update(c)
	return err
}

func DeleteChannel(id int64) error {
	_, err := db.Engine().ID(id).Delete(&Channel{})
	return err
}

func GetChannelByID(id int64) (*Channel, error) {
	c := &Channel{}
	has, err := db.Engine().ID(id).Get(c)
	if err != nil || !has {
		return nil, err
	}
	return c, nil
}

func GetChannelByCode(code string) (*Channel, error) {
	c := &Channel{}
	has, err := db.Engine().Where("code = ?", code).Get(c)
	if err != nil || !has {
		return nil, err
	}
	return c, nil
}

func ListAllChannels() ([]*Channel, error) {
	var list []*Channel
	return list, db.Engine().OrderBy("id DESC").Find(&list)
}

// ===== ChannelUserLink =====

// ChannelUserView 渠道用户视图（带用户邮箱）
type ChannelUserView struct {
	ID           int64     `json:"id"`
	ChannelID    int64     `json:"channel_id"`
	ChannelName  string    `json:"channel_name"`
	UserID       int64     `json:"user_id"`
	UserEmail    string    `json:"user_email"`
	RegisteredAt time.Time `json:"registered_at"`
	CreatedAt    time.Time `json:"created_at"`
}

// ChannelCommissionView 渠道佣金视图（带用户名和渠道名）
type ChannelCommissionView struct {
	ID               int64     `json:"id"`
	ChannelID        int64     `json:"channel_id"`
	ChannelName      string    `json:"channel_name"`
	UserID           int64     `json:"user_id"`
	UserEmail        string    `json:"user_email"`
	OrderID          int64     `json:"order_id"`
	OrderNo          string    `json:"order_no"`
	OrderAmount      float64   `json:"order_amount"`
	CommissionAmount float64   `json:"commission_amount"`
	CreatedAt        time.Time `json:"created_at"`
}

// ===== ChannelUserLink =====

func CreateChannelUserLink(link *ChannelUserLink) error {
	_, err := db.Engine().Insert(link)
	return err
}

func GetChannelUserLinkByUserID(userID int64) (*ChannelUserLink, error) {
	m := &ChannelUserLink{}
	has, err := db.Engine().Where("user_id = ?", userID).Get(m)
	if err != nil || !has {
		return nil, err
	}
	return m, nil
}

func CountChannelUsers(channelID int64) (int64, error) {
	return db.Engine().Where("channel_id = ?", channelID).Count(&ChannelUserLink{})
}

func ListChannelUsers(channelID int64, page, pageSize int) ([]*ChannelUserLink, int64, error) {
	var list []*ChannelUserLink
	total, err := db.Engine().Where("channel_id = ?", channelID).
		OrderBy("id DESC").
		Limit(pageSize, (page-1)*pageSize).
		FindAndCount(&list)
	return list, total, err
}

// ===== ChannelCommission =====

func GetCommissionByOrderID(orderID int64) (*ChannelCommission, error) {
	cc := &ChannelCommission{}
	has, err := db.Engine().Where("order_id = ?", orderID).Get(cc)
	if err != nil || !has {
		return nil, err
	}
	return cc, nil
}

func CreateChannelCommission(cc *ChannelCommission) error {
	_, err := db.Engine().Insert(cc)
	return err
}

func CountChannelOrders(channelID int64) (int64, error) {
	return db.Engine().Where("channel_id = ?", channelID).Count(&ChannelCommission{})
}

func SumChannelCommission(channelID int64) (float64, error) {
	var result struct {
		Total float64 `xorm:"'total'"`
	}
	_, err := db.Engine().Table("channel_commissions").
		Select("COALESCE(SUM(commission_amount), 0) as total").
		Where("channel_id = ?", channelID).
		Get(&result)
	return result.Total, err
}

func ListChannelCommissions(channelID int64, page, pageSize int) ([]*ChannelCommission, int64, error) {
	var list []*ChannelCommission
	total, err := db.Engine().Where("channel_id = ?", channelID).
		OrderBy("id DESC").
		Limit(pageSize, (page-1)*pageSize).
		FindAndCount(&list)
	return list, total, err
}

// ===== 渠道用户列表（跨渠道） =====

func ListAllChannelUsers(channelID int64, page, pageSize int) ([]*ChannelUserView, int64, error) {
	session := db.Engine().Table("channel_user_links").
		Select("channel_user_links.id, channel_user_links.channel_id, channels.name as channel_name, channel_user_links.user_id, users.email as user_email, channel_user_links.registered_at, channel_user_links.created_at").
		Join("LEFT", "channels", "channels.id = channel_user_links.channel_id").
		Join("LEFT", "users", "users.id = channel_user_links.user_id")
	if channelID > 0 {
		session = session.Where("channel_user_links.channel_id = ?", channelID)
	}
	var list []*ChannelUserView
	total, err := session.OrderBy("channel_user_links.id DESC").
		Limit(pageSize, (page-1)*pageSize).
		FindAndCount(&list)
	return list, total, err
}

// ===== 渠道订单列表（跨渠道） =====

func ListAllChannelCommissions(channelID int64, page, pageSize int) ([]*ChannelCommissionView, int64, error) {
	session := db.Engine().Table("channel_commissions").
		Select("channel_commissions.id, channel_commissions.channel_id, channels.name as channel_name, channel_commissions.user_id, users.email as user_email, channel_commissions.order_id, channel_commissions.order_no, channel_commissions.order_amount, channel_commissions.commission_amount, channel_commissions.created_at").
		Join("LEFT", "channels", "channels.id = channel_commissions.channel_id").
		Join("LEFT", "users", "users.id = channel_commissions.user_id")
	if channelID > 0 {
		session = session.Where("channel_commissions.channel_id = ?", channelID)
	}
	var list []*ChannelCommissionView
	total, err := session.OrderBy("channel_commissions.id DESC").
		Limit(pageSize, (page-1)*pageSize).
		FindAndCount(&list)
	return list, total, err
}

// ===== ChannelWithStats =====

func ListChannelsWithStats() ([]*ChannelWithStats, error) {
	channels, err := ListAllChannels()
	if err != nil {
		return nil, err
	}
	result := make([]*ChannelWithStats, 0, len(channels))
	for _, c := range channels {
		userCount, _ := CountChannelUsers(c.ID)
		orderCount, _ := CountChannelOrders(c.ID)
		totalComm, _ := SumChannelCommission(c.ID)
		result = append(result, &ChannelWithStats{
			Channel:         *c,
			UserCount:       userCount,
			OrderCount:      orderCount,
			TotalCommission: totalComm,
		})
	}
	return result, nil
}

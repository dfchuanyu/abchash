package order

import (
	"time"

	"cloud-platform/backend/internal/shared/db"
)

// ===== CartItem Repository =====

func CreateCartItem(item *CartItem) error {
	_, err := db.Engine().Insert(item)
	return err
}

func GetCartItemByID(id int64) (*CartItem, error) {
	item := &CartItem{}
	has, err := db.Engine().ID(id).Get(item)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, nil
	}
	return item, nil
}

func GetCartItemsByUserID(userID int64) ([]*CartItem, error) {
	var items []*CartItem
	err := db.Engine().Where("user_id = ?", userID).OrderBy("created_at DESC").Find(&items)
	return items, err
}

func GetCartItemsByUserIDAndType(userID int64, productType string) ([]*CartItem, error) {
	var items []*CartItem
	err := db.Engine().Where("user_id = ? AND product_type = ?", userID, productType).OrderBy("created_at DESC").Find(&items)
	return items, err
}

// GetCartItemByUserAndProduct 查找用户购物车中是否已有相同商品
func GetCartItemByUserAndProduct(userID int64, productType string, productID int64) (*CartItem, error) {
	item := &CartItem{}
	has, err := db.Engine().Where("user_id = ? AND product_type = ? AND product_id = ?", userID, productType, productID).Get(item)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, nil
	}
	return item, nil
}

func UpdateCartItem(item *CartItem) error {
	_, err := db.Engine().ID(item.ID).Update(item)
	return err
}

func DeleteCartItem(id int64) error {
	_, err := db.Engine().ID(id).Delete(&CartItem{})
	return err
}

func DeleteCartItemsByIDs(ids []int64) error {
	_, err := db.Engine().In("id", ids).Delete(&CartItem{})
	return err
}

func DeleteCartItemsByUserID(userID int64) error {
	_, err := db.Engine().Where("user_id = ?", userID).Delete(&CartItem{})
	return err
}

func GetCartItemsByIDs(ids []int64) ([]*CartItem, error) {
	var items []*CartItem
	err := db.Engine().In("id", ids).Find(&items)
	return items, err
}

func CountCartItems(userID int64) (int64, error) {
	return db.Engine().Where("user_id = ?", userID).Count(&CartItem{})
}

// ===== Order Repository =====

func CreateOrder(order *Order) error {
	_, err := db.Engine().Insert(order)
	return err
}

func GetOrderByID(id int64) (*Order, error) {
	order := &Order{}
	has, err := db.Engine().ID(id).Get(order)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, nil
	}
	return order, nil
}

func GetOrderByOrderNo(orderNo string) (*Order, error) {
	order := &Order{}
	has, err := db.Engine().Where("order_no = ?", orderNo).Get(order)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, nil
	}
	return order, nil
}

func GetOrdersByUserID(userID int64, status string, productType string, page, pageSize int) ([]*Order, int64, error) {
	var orders []*Order
	session := db.Engine().Where("user_id = ?", userID)
	if status != "" {
		session = session.And("status = ?", status)
	}
	if productType != "" {
		session = session.And("id IN (SELECT order_id FROM order_items WHERE product_type = ?)", productType)
	}

	total, err := session.OrderBy("created_at DESC").Limit(pageSize, (page-1)*pageSize).FindAndCount(&orders)
	return orders, total, err
}

// GetOrderProductTypes returns a map[orderID] -> []productType for the given order IDs.
func GetOrderProductTypes(orderIDs []int64) (map[int64][]string, error) {
	if len(orderIDs) == 0 {
		return nil, nil
	}
	type row struct {
		OrderID     int64  `xorm:"order_id"`
		ProductType string `xorm:"product_type"`
	}
	var rows []row
	err := db.Engine().Table("order_items").
		Cols("order_id", "product_type").
		In("order_id", orderIDs).
		GroupBy("order_id, product_type").
		Find(&rows)
	if err != nil {
		return nil, err
	}
	result := make(map[int64][]string)
	for _, r := range rows {
		result[r.OrderID] = append(result[r.OrderID], r.ProductType)
	}
	return result, nil
}

func UpdateOrder(order *Order) error {
	_, err := db.Engine().ID(order.ID).Update(order)
	return err
}

// GetPendingOrdersByUserID 获取用户所有待支付订单
func GetPendingOrdersByUserID(userID int64) ([]*Order, error) {
	var orders []*Order
	err := db.Engine().Where("user_id = ? AND status = ?", userID, string(OrderStatusPending)).Find(&orders)
	return orders, err
}

// FindExistingPendingOrder 查找用户对同一产品已有的未过期待支付订单
// 返回 nil 表示可以创建新订单
func FindExistingPendingOrder(userID int64, productType string, productID int64) (*Order, error) {
	now := time.Now()
	// 分两步查询，避免 JOIN 时 orders 和 order_items 的 id/created_at 列歧义
	var rows []struct {
		OrderID int64 `xorm:"'order_id'"`
	}
	err := db.Engine().
		Table("order_items").
		Join("INNER", "orders", "orders.id = order_items.order_id").
		Where("orders.user_id = ?", userID).
		And("orders.status = ?", string(OrderStatusPending)).
		And("orders.expired_at IS NOT NULL AND orders.expired_at > ?", now).
		And("order_items.product_type = ?", productType).
		And("order_items.product_id = ?", productID).
		OrderBy("order_items.order_id DESC").
		Limit(1).
		Select("order_items.order_id").
		Find(&rows)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, nil
	}
	return GetOrderByID(rows[0].OrderID)
}

// GetPendingOrdersPastPaymentExpiry 待支付且已超过订单支付截止时间（含从未发起链上支付）
func GetPendingOrdersPastPaymentExpiry(before time.Time) ([]*Order, error) {
	var orders []*Order
	err := db.Engine().
		Where("status = ?", string(OrderStatusPending)).
		And("expired_at IS NOT NULL").
		And("expired_at < ?", before).
		Find(&orders)
	return orders, err
}

func UpdateOrderStatus(id int64, status string) error {
	_, err := db.Engine().ID(id).Cols("status", "updated_at").Update(&Order{Status: status})
	return err
}

// ===== OrderItem Repository =====

func CreateOrderItems(items []*OrderItem) error {
	_, err := db.Engine().Insert(&items)
	return err
}

func GetOrderItemsByOrderID(orderID int64) ([]*OrderItem, error) {
	var items []*OrderItem
	err := db.Engine().Where("order_id = ?", orderID).Find(&items)
	return items, err
}

// ===== OrderPayment Repository =====

func CreateOrderPayment(payment *OrderPayment) error {
	_, err := db.Engine().Insert(payment)
	return err
}

func GetOrderPaymentByPaymentNo(paymentNo string) (*OrderPayment, error) {
	payment := &OrderPayment{}
	has, err := db.Engine().Where("payment_no = ?", paymentNo).Get(payment)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, nil
	}
	return payment, nil
}

func GetOrderPaymentsByOrderID(orderID int64) ([]*OrderPayment, error) {
	var payments []*OrderPayment
	err := db.Engine().Where("order_id = ?", orderID).OrderBy("created_at DESC").Find(&payments)
	return payments, err
}

func UpdateOrderPayment(payment *OrderPayment) error {
	_, err := db.Engine().ID(payment.ID).Update(payment)
	return err
}

func GetPendingPayments() ([]*OrderPayment, error) {
	var payments []*OrderPayment
	err := db.Engine().Where("status = ?", string(PaymentStatusPending)).Find(&payments)
	return payments, err
}

func ExpirePayment(paymentID int64) error {
	_, err := db.Engine().ID(paymentID).Cols("status", "updated_at").Update(&OrderPayment{
		Status: string(PaymentStatusExpired),
	})
	return err
}

// ===== ShippingAddress Repository =====

func CreateShippingAddress(addr *ShippingAddress) error {
	_, err := db.Engine().Insert(addr)
	return err
}

func GetShippingAddressByID(id int64) (*ShippingAddress, error) {
	addr := &ShippingAddress{}
	has, err := db.Engine().ID(id).Get(addr)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, nil
	}
	return addr, nil
}

func GetShippingAddressesByUserID(userID int64) ([]*ShippingAddress, error) {
	var addrs []*ShippingAddress
	err := db.Engine().Where("user_id = ?", userID).OrderBy("is_default DESC, created_at DESC").Find(&addrs)
	return addrs, err
}

func GetDefaultShippingAddress(userID int64) (*ShippingAddress, error) {
	addr := &ShippingAddress{}
	has, err := db.Engine().Where("user_id = ? AND is_default = ?", userID, true).Get(addr)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, nil
	}
	return addr, nil
}

func UpdateShippingAddress(addr *ShippingAddress) error {
	_, err := db.Engine().ID(addr.ID).Update(addr)
	return err
}

func DeleteShippingAddress(id int64) error {
	_, err := db.Engine().ID(id).Delete(&ShippingAddress{})
	return err
}

// ClearDefaultAddress 清除用户的默认地址标记
func ClearDefaultAddress(userID int64) error {
	_, err := db.Engine().Where("user_id = ? AND is_default = ?", userID, true).Cols("is_default").Update(&ShippingAddress{IsDefault: false})
	return err
}

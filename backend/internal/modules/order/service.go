package order

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"time"

	"cloud-platform/backend/internal/modules/billing"
	"cloud-platform/backend/internal/modules/channel"
	"cloud-platform/backend/internal/modules/contract"
	"cloud-platform/backend/internal/modules/coupon"
	"cloud-platform/backend/internal/modules/miner"
	"cloud-platform/backend/internal/modules/payment"
	"cloud-platform/backend/internal/modules/rental"
	"cloud-platform/backend/internal/modules/user"
	"cloud-platform/backend/internal/modules/wallet"
	"cloud-platform/backend/internal/shared/blockchain"
	"cloud-platform/backend/internal/shared/db"
	"cloud-platform/backend/internal/shared/hdwallet"
	"cloud-platform/backend/internal/shared/logger"
	"cloud-platform/backend/internal/shared/mailer"
	"cloud-platform/backend/internal/shared/taskqueue"
	"go.uber.org/zap"
	"xorm.io/xorm"
)

var (
	ErrShippingAddressRequired = errors.New("shipping_address_required")
	ErrShippingAddressInvalid  = errors.New("shipping_address_invalid")
)

// parseFirstImage 从 JSON 数组字符串中提取第一张图片路径
func parseFirstImage(imagesJSON string) string {
	if imagesJSON == "" {
		return ""
	}
	var imgs []string
	if err := json.Unmarshal([]byte(imagesJSON), &imgs); err != nil {
		return imagesJSON // 如果解析失败，可能本身就是单个路径
	}
	if len(imgs) > 0 {
		return imgs[0]
	}
	return ""
}

func contains[T comparable](slice []T, item T) bool {
	for _, v := range slice {
		if v == item {
			return true
		}
	}
	return false
}

func parseAllowedTypes(types string) []string {
	var result []string
	for _, t := range strings.Split(types, ",") {
		t = strings.TrimSpace(t)
		switch t {
		case "rental":
			result = append(result, "rental_package", "rental_daily")
		case "":
			// skip
		default:
			result = append(result, t)
		}
	}
	return result
}

// ===== 工具函数 =====

// generateOrderNo 生成订单编号 DD + 18位数字
func generateOrderNo() string {
	now := time.Now()
	return fmt.Sprintf("DD%s%06d", now.Format("060102150405"), rand.Intn(1000000))
}

// generatePaymentNo 生成支付流水号
func generatePaymentNo() string {
	now := time.Now()
	return fmt.Sprintf("PAY%s%06d", now.Format("060102150405"), rand.Intn(1000000))
}

// ===== Cart Service =====

// AddToCart 添加商品到购物车
func AddToCart(userID int64, productType string, productID int64, quantity int) (*CartItem, error) {
	// 验证商品类型
	if productType != string(ProductTypeHosted) && productType != string(ProductTypeDirect) && productType != string(ProductTypeHostingFee) {
		return nil, fmt.Errorf("invalid product type: %s", productType)
	}

	// 验证商品是否存在，获取快照信息
	var snapshotName, snapshotImage, snapshotSpec string
	var snapshotPrice float64
	var baseMinerID int64
	var snapshotRegion, snapshotElecPrice, snapshotDeliveryTime, snapshotShippingFrom string

	switch productType {
	case string(ProductTypeHosted):
		hosted, err := miner.GetHostedMinerByID(productID)
		if err != nil {
			return nil, fmt.Errorf("failed to get hosted miner: %w", err)
		}
		if hosted == nil {
			return nil, fmt.Errorf("hosted miner not found: %d", productID)
		}
		// 检查商品状态和库存
		if hosted.Status == string(miner.MinerStatusSoldOut) {
			return nil, fmt.Errorf("该商品已售罄")
		}
		if hosted.Status == string(miner.MinerStatusOffline) {
			return nil, fmt.Errorf("该商品已下架")
		}
		if hosted.AvailableQty < quantity {
			return nil, fmt.Errorf("库存不足，剩余%d台", hosted.AvailableQty)
		}
		// 获取基础矿机信息
		base, err := miner.GetMinerByID(hosted.MinerID)
		if err != nil {
			return nil, fmt.Errorf("failed to get base miner: %w", err)
		}
		if base != nil {
			snapshotName = base.Name
			snapshotImage = parseFirstImage(base.Images)
			snapshotSpec = fmt.Sprintf("%s / %s / %s", base.Hashrate, base.Power, base.Efficiency)
		}
		snapshotPrice = hosted.Price
		baseMinerID = hosted.MinerID
		snapshotRegion = hosted.Location
		snapshotElecPrice = hosted.HostingFee

	case string(ProductTypeDirect):
		direct, err := miner.GetDirectMinerByID(productID)
		if err != nil {
			return nil, fmt.Errorf("failed to get direct miner: %w", err)
		}
		if direct == nil {
			return nil, fmt.Errorf("direct miner not found: %d", productID)
		}
		// 检查商品状态和库存
		if direct.Status == string(miner.MinerStatusSoldOut) {
			return nil, fmt.Errorf("该商品已售罄")
		}
		if direct.Status == string(miner.MinerStatusOffline) {
			return nil, fmt.Errorf("该商品已下架")
		}
		if direct.AvailableQty < quantity {
			return nil, fmt.Errorf("库存不足，剩余%d台", direct.AvailableQty)
		}
		base, err := miner.GetMinerByID(direct.MinerID)
		if err != nil {
			return nil, fmt.Errorf("failed to get base miner: %w", err)
		}
		if base != nil {
			snapshotName = base.Name
			snapshotImage = parseFirstImage(base.Images)
			snapshotSpec = fmt.Sprintf("%s / %s / %s", base.Hashrate, base.Power, base.Efficiency)
		}
		snapshotPrice = direct.Price
		baseMinerID = direct.MinerID
		snapshotDeliveryTime = direct.ShippingDate
		// DirectMiner 暂无 ShippingFrom 字段，留空或用默认值
		_ = snapshotShippingFrom
	}

	// 检查购物车中是否已有相同商品
	existing, err := GetCartItemByUserAndProduct(userID, productType, productID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		// 校验加入后总数量是否超过库存
		totalQty := existing.Quantity + quantity
		switch productType {
		case string(ProductTypeHosted):
			if err := miner.CheckHostedStock(productID, totalQty); err != nil {
				return nil, err
			}
		case string(ProductTypeDirect):
			if err := miner.CheckDirectStock(productID, totalQty); err != nil {
				return nil, err
			}
		}
		existing.Quantity = totalQty
		existing.SnapshotPrice = snapshotPrice // 更新价格快照
		if err := UpdateCartItem(existing); err != nil {
			return nil, err
		}
		return existing, nil
	}

	// 新增
	item := &CartItem{
		UserID:               userID,
		ProductType:          productType,
		ProductID:            productID,
		MinerID:              baseMinerID,
		Quantity:             quantity,
		SnapshotName:         snapshotName,
		SnapshotImage:        snapshotImage,
		SnapshotSpec:         snapshotSpec,
		SnapshotPrice:        snapshotPrice,
		SnapshotRegion:       snapshotRegion,
		SnapshotElecPrice:    snapshotElecPrice,
		SnapshotDeliveryTime: snapshotDeliveryTime,
		SnapshotShippingFrom: snapshotShippingFrom,
	}
	if err := CreateCartItem(item); err != nil {
		return nil, err
	}
	return item, nil
}

// GetUserCart 获取用户购物车
func GetUserCart(userID int64) (map[string][]*CartItem, error) {
	items, err := GetCartItemsByUserID(userID)
	if err != nil {
		return nil, err
	}

	result := map[string][]*CartItem{
		"hosted":      {},
		"direct":      {},
		"hosting_fee": {},
	}
	for _, item := range items {
		if _, ok := result[item.ProductType]; ok {
			result[item.ProductType] = append(result[item.ProductType], item)
		}
	}
	return result, nil
}

// UpdateCartItemQuantity 更新购物车数量
func UpdateCartItemQuantity(userID int64, itemID int64, quantity int) error {
	item, err := GetCartItemByID(itemID)
	if err != nil {
		return err
	}
	if item == nil || item.UserID != userID {
		return fmt.Errorf("cart item not found")
	}
	if quantity <= 0 {
		return DeleteCartItem(itemID)
	}

	// 校验库存
	switch item.ProductType {
	case string(ProductTypeHosted):
		if err := miner.CheckHostedStock(item.ProductID, quantity); err != nil {
			return err
		}
	case string(ProductTypeDirect):
		if err := miner.CheckDirectStock(item.ProductID, quantity); err != nil {
			return err
		}
	}

	item.Quantity = quantity
	return UpdateCartItem(item)
}

// RemoveFromCart 从购物车移除
func RemoveFromCart(userID int64, itemID int64) error {
	item, err := GetCartItemByID(itemID)
	if err != nil {
		return err
	}
	if item == nil || item.UserID != userID {
		return fmt.Errorf("cart item not found")
	}
	return DeleteCartItem(itemID)
}

// ===== Order Service =====

// CreateOrderFromCart 从购物车创建订单
func CreateOrderFromCart(userID int64, req *CreateOrderRequest) (*OrderDetail, error) {
	// 获取选中的购物车项
	cartItems, err := GetCartItemsByIDs(req.CartItemIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to get cart items: %w", err)
	}
	if len(cartItems) == 0 {
		return nil, fmt.Errorf("no items selected")
	}

	// 验证所有购物车项属于当前用户
	for _, item := range cartItems {
		if item.UserID != userID {
			return nil, fmt.Errorf("unauthorized cart item: %d", item.ID)
		}
	}

	// 检查是否已有相同购物车项的待支付订单，有则直接复用
	pendingOrders, err := GetPendingOrdersByUserID(userID)
	if err != nil {
		logger.Warn("GetPendingOrdersByUserID failed, skipping reuse check",
			zap.Int64("user_id", userID),
			zap.Error(err),
		)
	}
	if pendingOrders != nil {
		now := time.Now()
		// 构建当前选中购物车项的 ID 集合
		selectedIDs := make(map[int64]bool, len(cartItems))
		for _, ci := range cartItems {
			selectedIDs[ci.ID] = true
		}
		for _, po := range pendingOrders {
			if po.ExpiredAt != nil && now.After(*po.ExpiredAt) {
				continue
			}
			if po.CartItemIDs == "" {
				continue
			}
			var ids []int64
			if err := json.Unmarshal([]byte(po.CartItemIDs), &ids); err != nil {
				continue
			}
			// 检查旧订单的购物车项是否与当前选中完全一致
			if len(ids) != len(selectedIDs) {
				continue
			}
			allMatch := true
			for _, usedID := range ids {
				if !selectedIDs[usedID] {
					allMatch = false
					break
				}
			}
			if allMatch {
				logger.Info("reusing existing pending order for cart items",
					zap.Int64("existing_order_id", po.ID),
					zap.Int64("user_id", userID),
				)
				return GetOrderDetail(userID, po.ID)
			}
		}
	}

	// 计算金额
	var totalAmount float64
	var itemCount int
	var orderItems []*OrderItem

	for _, ci := range cartItems {
		subtotal := ci.SnapshotPrice * float64(ci.Quantity)
		totalAmount += subtotal
		itemCount += ci.Quantity

		oi := &OrderItem{
			ProductType:  ci.ProductType,
			ProductID:    ci.ProductID,
			ProductName:  ci.SnapshotName,
			ProductImage: ci.SnapshotImage,
			ProductSpec:  ci.SnapshotSpec,
			UnitPrice:    ci.SnapshotPrice,
			Quantity:     ci.Quantity,
			Subtotal:     subtotal,
		}

		// 获取额外信息
		switch ci.ProductType {
		case string(ProductTypeHosted):
			hosted, _ := miner.GetHostedMinerByID(ci.ProductID)
			if hosted != nil {
				oi.MinerID = hosted.MinerID
				oi.ProductSlug = hosted.Slug
				oi.Region = hosted.Location
				oi.ElecPrice = hosted.HostingFee
				oi.HostingFee = hosted.HostingDaily
			}
		case string(ProductTypeDirect):
			direct, _ := miner.GetDirectMinerByID(ci.ProductID)
			if direct != nil {
				oi.MinerID = direct.MinerID
				oi.ProductSlug = direct.Slug
				oi.DeliveryTime = direct.ShippingDate
			}
		}

		orderItems = append(orderItems, oi)
	}

	// 计算优惠
	var discountAmount float64
	var userCouponID int64
	if req.CouponID != nil {
		uc, err := coupon.GetUserCouponByID(*req.CouponID)
		if err != nil || uc == nil {
			return nil, fmt.Errorf("优惠券不存在")
		}
		if uc.UserID != userID {
			return nil, fmt.Errorf("优惠券不属于当前用户")
		}
		if uc.Status != string(coupon.UserCouponAvailable) {
			return nil, fmt.Errorf("优惠券不可用")
		}
		if time.Now().After(uc.ExpiredAt) {
			return nil, fmt.Errorf("优惠券已过期")
		}
		cp, err := coupon.GetCouponByID(uc.CouponID)
		if err != nil || cp == nil {
			return nil, fmt.Errorf("优惠券模板不存在")
		}
			// 电费券不可用于下单
			if cp.Type == "electricity" {
				return nil, fmt.Errorf("电费券仅可用于充电费，不可用于下单")
			}
		if cp.MinSpend > 0 && totalAmount < cp.MinSpend {
			return nil, fmt.Errorf("订单金额不满足优惠券最低消费 $%.2f", cp.MinSpend)
		}
		// 类型→商品类型映射
		allowedTypes := coupon.GetAllowedProductTypes(cp.Type)
		if cp.ProductType != "" {
			allowedTypes = parseAllowedTypes(cp.ProductType)
		}
		if len(allowedTypes) > 0 {
			matched := false
			for _, ci := range cartItems {
				for _, t := range allowedTypes {
					if ci.ProductType == t {
						matched = true
						break
					}
				}
				if matched {
					break
				}
			}
			if !matched {
				return nil, fmt.Errorf("优惠券不适用于当前商品类型")
			}
		}
		// 限定矿机型号
		if cp.MinerIDs != "" {
			var minerIDs []int64
			if err := json.Unmarshal([]byte(cp.MinerIDs), &minerIDs); err == nil && len(minerIDs) > 0 {
				matched := false
				for _, ci := range cartItems {
					for _, mid := range minerIDs {
						if ci.MinerID == mid {
							matched = true
							break
						}
					}
					if matched {
						break
					}
				}
				if !matched {
					return nil, fmt.Errorf("优惠券不适用于当前矿机型号")
				}
			}
		}
		discountAmount = cp.Amount
		if discountAmount > totalAmount {
			discountAmount = totalAmount
		}
		userCouponID = uc.ID
	}

	// 计算运费 (TODO: 根据商品类型和地址计算)
	shippingFee := 0.0
	hasDirect := false
	for _, ci := range cartItems {
		if ci.ProductType == string(ProductTypeDirect) {
			hasDirect = true
			break
		}
	}
	if hasDirect {
		shippingFee = 80.0 // 默认运费
	}

	payableAmount := totalAmount - discountAmount + shippingFee

	// 获取收货地址快照
	var shippingName, shippingAddr, shippingPhone, shippingZip string
	if req.ShippingAddressID != nil {
		addr, err := GetShippingAddressByID(*req.ShippingAddressID)
		if err != nil {
			return nil, err
		}
		if addr == nil || addr.UserID != userID {
			return nil, ErrShippingAddressInvalid
		}
		shippingName = addr.ContactName
		shippingPhone = addr.Phone
		shippingAddr = fmt.Sprintf("%s %s %s %s %s", addr.Country, addr.Province, addr.City, addr.District, addr.Address)
		shippingZip = addr.ZipCode
	}

	// 序列化购物车项ID，支付成功后用于清理购物车
	cartIDsJSON, _ := json.Marshal(req.CartItemIDs)

	// 创建订单 — 使用事务
	order := &Order{
		OrderNo:         generateOrderNo(),
		UserID:          userID,
		Status:          string(OrderStatusPending),
		TotalAmount:     totalAmount,
		DiscountAmount:  discountAmount,
		ShippingFee:     shippingFee,
		PayableAmount:   payableAmount,
		Currency:        "USD",
		PaymentStatus:   string(PaymentStatusUnpaid),
		ShippingAddressID: req.ShippingAddressID,
		ShippingName:    shippingName,
		ShippingPhone:   shippingPhone,
		ShippingAddress: shippingAddr,
		ShippingZipCode: shippingZip,
		CouponID:        req.CouponID,
		CartItemIDs:     string(cartIDsJSON),
		ItemCount:       itemCount,
		Remark:          req.Remark,
	}

	// 设置支付过期时间（24 小时内需完成支付，超时自动关单释放库存）
	expireTime := time.Now().Add(OrderPaymentWindow)
	order.ExpiredAt = &expireTime

	err = db.Transaction(func(session *xorm.Session) error {
		// 1. 扣减库存（带行锁，防止超卖）
		for _, ci := range cartItems {
			switch ci.ProductType {
			case string(ProductTypeHosted):
				if err := miner.DeductHostedStock(session, ci.ProductID, ci.Quantity); err != nil {
					return fmt.Errorf("扣减库存失败: %w", err)
				}
			case string(ProductTypeDirect):
				if err := miner.DeductDirectStock(session, ci.ProductID, ci.Quantity); err != nil {
					return fmt.Errorf("扣减库存失败: %w", err)
				}
			}
		}

		// 2. 创建订单
		if _, err := session.Insert(order); err != nil {
			return err
		}

		// 设置订单项的 OrderID
		for _, oi := range orderItems {
			oi.OrderID = order.ID
		}

		// 3. 创建订单项
		if _, err := session.Insert(&orderItems); err != nil {
			return err
		}

		// 4. 标记优惠券已使用
		if userCouponID > 0 {
			if err := coupon.UseCoupon(userCouponID, order.ID); err != nil {
				return fmt.Errorf("使用优惠券失败: %w", err)
			}
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to create order: %w", err)
	}

	return &OrderDetail{
		Order: *order,
		Items: orderItems,
	}, nil
}

// parseHostingDaily extracts a numeric dollar amount from a hosting_daily string.
// Accepts formats like "$10.06", "$10.06/unit/day", "10.06".
func parseHostingDaily(s string) float64 {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "$")
	if idx := strings.Index(s, "/"); idx != -1 {
		s = s[:idx]
	}
	v, _ := strconv.ParseFloat(s, 64)
	return v
}

// CreateDirectOrder creates an order directly (skip cart) for a hosted miner
// with mandatory electricity prepayment. The order contains two items: the
// miner itself and the hosting fee prepayment.
// validateDirectOrderCoupon validates and applies a coupon for direct orders.
// Returns discount amount and user coupon ID.
func validateDirectOrderCoupon(userID int64, couponID *int64, totalAmount float64, productTypes []string, minerIDs []int64) (float64, int64, error) {
	if couponID == nil {
		return 0, 0, nil
	}
	uc, err := coupon.GetUserCouponByID(*couponID)
	if err != nil || uc == nil {
		return 0, 0, fmt.Errorf("优惠券不存在")
	}
	if uc.UserID != userID {
		return 0, 0, fmt.Errorf("优惠券不属于当前用户")
	}
	if uc.Status != string(coupon.UserCouponAvailable) {
		return 0, 0, fmt.Errorf("优惠券不可用")
	}
	if time.Now().After(uc.ExpiredAt) {
		return 0, 0, fmt.Errorf("优惠券已过期")
	}
	cp, err := coupon.GetCouponByID(uc.CouponID)
	if err != nil || cp == nil {
		return 0, 0, fmt.Errorf("优惠券模板不存在")
	}
	if cp.Type == "electricity" {
		return 0, 0, fmt.Errorf("电费券仅可用于充电费")
	}
	if cp.MinSpend > 0 && totalAmount < cp.MinSpend {
		return 0, 0, fmt.Errorf("订单金额不满足优惠券最低消费 $%.2f", cp.MinSpend)
	}
	// Type-based product type restriction
	allowedTypes := coupon.GetAllowedProductTypes(cp.Type)
	if cp.ProductType != "" {
		allowedTypes = parseAllowedTypes(cp.ProductType)
	}
	if len(allowedTypes) > 0 {
		matched := false
		for _, pt := range productTypes {
			for _, t := range allowedTypes {
				if pt == t {
					matched = true
					break
				}
			}
			if matched {
				break
			}
		}
		if !matched {
			return 0, 0, fmt.Errorf("优惠券不适用于当前商品类型")
		}
	}
	// Miner ID restriction
	if cp.MinerIDs != "" {
		var mids []int64
		if err := json.Unmarshal([]byte(cp.MinerIDs), &mids); err == nil && len(mids) > 0 {
			matched := false
			for _, mid := range minerIDs {
				for _, cm := range mids {
					if mid == cm {
						matched = true
						break
					}
				}
				if matched {
					break
				}
			}
			if !matched {
				return 0, 0, fmt.Errorf("优惠券不适用于当前矿机型号")
			}
		}
	}
	discount := cp.Amount
	if discount > totalAmount {
		discount = totalAmount
	}
	return discount, uc.ID, nil
}

func CreateDirectOrder(userID int64, req *CreateDirectOrderRequest) (*OrderDetail, error) {
	// 检查是否已有相同产品的待支付订单，有则直接复用
	productType := string(ProductTypeHosted)
	productID := req.HostedMinerID
	if req.ProductType == string(ProductTypeRentalPackage) || req.ProductType == string(ProductTypeRentalDaily) {
		productType = req.ProductType
		productID = req.RentalMinerID
	} else if req.HostedMinerID == 0 {
		return nil, fmt.Errorf("hosted_miner_id is required")
	}
	existing, err := FindExistingPendingOrder(userID, productType, productID)
	if err != nil {
		logger.Warn("FindExistingPendingOrder failed, falling through to create new order",
			zap.Int64("user_id", userID),
			zap.Error(err),
		)
	} else if existing != nil {
		logger.Info("reusing existing pending direct order",
			zap.Int64("existing_order_id", existing.ID),
			zap.Int64("user_id", userID),
			zap.String("product_type", productType),
		)
		return GetOrderDetail(userID, existing.ID)
	}

	// Route rental product orders to the rental-specific handler
	if req.ProductType == string(ProductTypeRentalPackage) || req.ProductType == string(ProductTypeRentalDaily) {
		return createDirectRentalOrder(userID, req)
	}

	hosted, err := miner.GetHostedMinerByID(req.HostedMinerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get hosted miner: %w", err)
	}
	if hosted == nil {
		return nil, fmt.Errorf("hosted miner not found: %d", req.HostedMinerID)
	}
	if hosted.Status == string(miner.MinerStatusSoldOut) {
		return nil, fmt.Errorf("该商品已售罄")
	}
	if hosted.Status == string(miner.MinerStatusOffline) {
		return nil, fmt.Errorf("该商品已下架")
	}
	if hosted.AvailableQty < req.Quantity {
		return nil, fmt.Errorf("库存不足，剩余%d台", hosted.AvailableQty)
	}
	if req.ElectricityDays < 10 {
		return nil, fmt.Errorf("初始电费最少充值10天")
	}

	base, err := miner.GetMinerByID(hosted.MinerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get base miner (miner_id=%d): %w", hosted.MinerID, err)
	}
	if base == nil {
		return nil, fmt.Errorf("base miner not found: miner_id=%d", hosted.MinerID)
	}

	hostingDaily := parseHostingDaily(hosted.HostingDaily)
	if hostingDaily <= 0 {
		return nil, fmt.Errorf("无法获取日托管费")
	}

	minerSubtotal := hosted.Price * float64(req.Quantity)
	electricitySubtotal := hostingDaily * float64(req.ElectricityDays) * float64(req.Quantity)
	totalAmount := minerSubtotal + electricitySubtotal

	// Validate coupon
	discountAmount, userCouponID, err := validateDirectOrderCoupon(
		userID, req.CouponID, totalAmount,
		[]string{string(ProductTypeHosted)},
		[]int64{hosted.MinerID},
	)
	if err != nil {
		return nil, err
	}
	payableAmount := totalAmount - discountAmount

	now := time.Now()
	expireTime := now.Add(OrderPaymentWindow)

	order := &Order{
		OrderNo:        generateOrderNo(),
		UserID:         userID,
		Status:         string(OrderStatusPending),
		TotalAmount:    totalAmount,
		DiscountAmount: discountAmount,
		PayableAmount:  payableAmount,
		Currency:       "USD",
		PaymentStatus:  string(PaymentStatusUnpaid),
		PaymentMethod:  req.PaymentMethod,
		PaymentNetwork: req.PaymentNetwork,
		ItemCount:      req.Quantity,
		CouponID:       req.CouponID,
		ExpiredAt:      &expireTime,
	}

	items := []*OrderItem{
		{
			ProductType:  string(ProductTypeHosted),
			ProductID:    req.HostedMinerID,
			MinerID:      hosted.MinerID,
			ProductName:  base.Name,
			ProductSlug:  hosted.Slug,
			ProductImage: parseFirstImage(base.Images),
			ProductSpec:  fmt.Sprintf("%s / %s / %s", base.Hashrate, base.Power, base.Efficiency),
			UnitPrice:    hosted.Price,
			Quantity:     req.Quantity,
			Subtotal:     minerSubtotal,
			Region:       hosted.Location,
			ElecPrice:    hosted.HostingFee,
			HostingFee:   hosted.HostingDaily,
		},
		{
			ProductType: string(ProductTypeHostingFee),
			ProductID:   req.HostedMinerID,
			MinerID:     hosted.MinerID,
			ProductName: fmt.Sprintf("初始电费 %d天", req.ElectricityDays),
			ProductSlug: hosted.Slug,
			UnitPrice:   hostingDaily,
			Quantity:    req.Quantity * req.ElectricityDays,
			Subtotal:    electricitySubtotal,
		},
	}

	err = db.Transaction(func(session *xorm.Session) error {
		if err := miner.DeductHostedStock(session, req.HostedMinerID, req.Quantity); err != nil {
			return fmt.Errorf("扣减库存失败: %w", err)
		}
		if _, err := session.Insert(order); err != nil {
			return err
		}
		for _, oi := range items {
			oi.OrderID = order.ID
		}
		if _, err := session.Insert(&items); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create order: %w", err)
	}

	if userCouponID > 0 {
		if err := coupon.UseCoupon(userCouponID, order.ID); err != nil {
			return nil, fmt.Errorf("使用优惠券失败: %w", err)
		}
	}

	return &OrderDetail{
		Order: *order,
		Items: items,
	}, nil
}

// createDirectRentalOrder creates an order for a rental miner product.
func createDirectRentalOrder(userID int64, req *CreateDirectOrderRequest) (*OrderDetail, error) {
	rentalProduct, err := rental.GetRentalByID(req.RentalMinerID)
	if err != nil || rentalProduct == nil {
		return nil, fmt.Errorf("rental product not found: %d", req.RentalMinerID)
	}
	if rentalProduct.Status != "active" {
		return nil, fmt.Errorf("rental product is not available")
	}
	if rentalProduct.AvailableQty < req.Quantity {
		return nil, fmt.Errorf("insufficient stock: %d available", rentalProduct.AvailableQty)
	}

	base, err := miner.GetMinerByID(rentalProduct.MinerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get base miner (miner_id=%d): %w", rentalProduct.MinerID, err)
	}
	if base == nil {
		return nil, fmt.Errorf("base miner not found: miner_id=%d", rentalProduct.MinerID)
	}

	var items []*OrderItem
	var totalAmount float64

	if rentalProduct.RentalType == string(rental.RentalTypePackage) {
		// 打包价：一口价含所有费用
		subtotal := rentalProduct.Price * float64(req.Quantity)
		totalAmount = subtotal
		items = append(items, &OrderItem{
			ProductType:  string(ProductTypeRentalPackage),
			ProductID:    rentalProduct.ID,
			MinerID:      rentalProduct.MinerID,
			ProductName:  fmt.Sprintf("%s (%d天体验)", base.Name, rentalProduct.Days),
			ProductSlug:  rentalProduct.Slug,
			ProductImage: parseFirstImage(base.Images),
			ProductSpec:  fmt.Sprintf("%s / %s / %s", base.Hashrate, base.Power, base.Efficiency),
			UnitPrice:    rentalProduct.Price,
			Quantity:     req.Quantity,
			Subtotal:     subtotal,
			Region:       rentalProduct.Location,
			ElecPrice:    "0",
			HostingFee:   "0",
		})
	} else {
		// 分开算：总租金 + 初始电费
		rentSubtotal := rentalProduct.TotalRent * float64(req.Quantity)
		hostingDaily := rental.GetDailyHostingFee(rentalProduct)
		if req.ElectricityDays < 10 {
			req.ElectricityDays = rentalProduct.Days // default to rental period
		}
		electricitySubtotal := hostingDaily * float64(req.ElectricityDays) * float64(req.Quantity)
		totalAmount = rentSubtotal + electricitySubtotal

		items = append(items, &OrderItem{
			ProductType: string(ProductTypeRentalDaily),
			ProductID:   rentalProduct.ID,
			MinerID:     rentalProduct.MinerID,
			ProductName: fmt.Sprintf("%s (%d天长租)", base.Name, rentalProduct.Days),
			ProductSlug: rentalProduct.Slug,
			ProductImage: parseFirstImage(base.Images),
			ProductSpec:  fmt.Sprintf("%s / %s / %s", base.Hashrate, base.Power, base.Efficiency),
			UnitPrice:    rentalProduct.TotalRent,
			Quantity:     req.Quantity,
			Subtotal:     rentSubtotal,
			Region:       rentalProduct.Location,
			ElecPrice:    rentalProduct.HostingFee,
			HostingFee:   rentalProduct.HostingDaily,
		})
		items = append(items, &OrderItem{
			ProductType: string(ProductTypeHostingFee),
			ProductID:   rentalProduct.ID,
			MinerID:     rentalProduct.MinerID,
			ProductName: fmt.Sprintf("初始电费 %d天", req.ElectricityDays),
			ProductSlug: rentalProduct.Slug,
			UnitPrice:   hostingDaily,
			Quantity:    req.Quantity * req.ElectricityDays,
			Subtotal:    electricitySubtotal,
		})
	}

	// Validate coupon
	var discountAmount float64
	var userCouponID int64
	if req.CouponID != nil {
		ptypes := []string{req.ProductType}
		discountAmount, userCouponID, err = validateDirectOrderCoupon(
			userID, req.CouponID, totalAmount, ptypes, []int64{rentalProduct.MinerID},
		)
		if err != nil {
			return nil, err
		}
	}
	payableAmount := totalAmount - discountAmount

	now := time.Now()
	expireTime := now.Add(OrderPaymentWindow)

	order := &Order{
		OrderNo:        generateOrderNo(),
		UserID:         userID,
		Status:         string(OrderStatusPending),
		TotalAmount:    totalAmount,
		DiscountAmount: discountAmount,
		PayableAmount:  payableAmount,
		Currency:       "USD",
		PaymentStatus:  string(PaymentStatusUnpaid),
		PaymentMethod:  req.PaymentMethod,
		PaymentNetwork: req.PaymentNetwork,
		ItemCount:      req.Quantity,
		CouponID:       req.CouponID,
		ExpiredAt:      &expireTime,
	}

	err = db.Transaction(func(session *xorm.Session) error {
		if err := rental.DeductRentalStock(session, rentalProduct.ID, req.Quantity); err != nil {
			return fmt.Errorf("deduct rental stock: %w", err)
		}
		if _, err := session.Insert(order); err != nil {
			return err
		}
		for _, oi := range items {
			oi.OrderID = order.ID
		}
		if _, err := session.Insert(&items); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create rental order: %w", err)
	}

	if userCouponID > 0 {
		if err := coupon.UseCoupon(userCouponID, order.ID); err != nil {
			return nil, fmt.Errorf("使用优惠券失败: %w", err)
		}
	}

	return &OrderDetail{
		Order: *order,
		Items: items,
	}, nil
}

// GetOrderDetail 获取订单详情
func GetOrderDetail(userID int64, orderID int64) (*OrderDetail, error) {
	order, err := GetOrderByID(orderID)
	if err != nil {
		return nil, err
	}
	if order == nil || order.UserID != userID {
		return nil, fmt.Errorf("order not found")
	}

	items, err := GetOrderItemsByOrderID(orderID)
	if err != nil {
		return nil, err
	}

	payments, err := GetOrderPaymentsByOrderID(orderID)
	if err != nil {
		return nil, err
	}

	return &OrderDetail{
		Order:    *order,
		Items:    items,
		Payments: payments,
	}, nil
}

// GetOrderDetailByOrderNo 根据订单号获取详情
func GetOrderDetailByOrderNo(userID int64, orderNo string) (*OrderDetail, error) {
	order, err := GetOrderByOrderNo(orderNo)
	if err != nil {
		return nil, err
	}
	if order == nil || order.UserID != userID {
		return nil, fmt.Errorf("order not found")
	}

	items, err := GetOrderItemsByOrderID(order.ID)
	if err != nil {
		return nil, err
	}

	payments, err := GetOrderPaymentsByOrderID(order.ID)
	if err != nil {
		return nil, err
	}

	return &OrderDetail{
		Order:    *order,
		Items:    items,
		Payments: payments,
	}, nil
}

// PayOrder 发起支付（支持钱包余额 + 加密货币两种方式）
func PayOrder(userID int64, orderID int64, req *PayOrderRequest) (*payment.PaymentInfo, error) {
	order, err := GetOrderByID(orderID)
	if err != nil {
		return nil, err
	}
	if order == nil || order.UserID != userID {
		return nil, fmt.Errorf("order not found")
	}
	if order.Status != string(OrderStatusPending) {
		return nil, fmt.Errorf("order cannot be paid in current status: %s", order.Status)
	}

	// 订单已超过支付截止时间且无有效链上待支付记录时不可继续支付
	if order.ExpiredAt != nil && time.Now().After(*order.ExpiredAt) {
		if findReusableOrderPayment(order.ID) == nil {
			return nil, fmt.Errorf("订单支付已超时，请取消订单后重新下单")
		}
	}

	items, err := GetOrderItemsByOrderID(order.ID)
	if err != nil {
		return nil, err
	}
	hasDirect := false
	for _, item := range items {
		if item.ProductType == string(ProductTypeDirect) {
			hasDirect = true
			break
		}
	}
	if hasDirect {
		if err := ensureOrderShippingAddress(userID, order, req); err != nil {
			return nil, err
		}
	}

	// 钱包余额支付 — 直接扣款并确认订单
	if req.PaymentMethod == "wallet" {
		return payWithWalletBalance(userID, order)
	}

	// === 加密货币支付 ===

	// 若已存在未过期的待支付记录，则复用同一收款地址
	if existing := findReusableOrderPayment(orderID); existing != nil {
		order.PaymentMethod = existing.PaymentMethod
		order.PaymentNetwork = existing.PaymentNetwork
		order.PaymentStatus = string(PaymentStatusPending)
		if effectiveExpiredAt := resolveOrderPaymentExpiredAt(existing); effectiveExpiredAt != nil {
			order.ExpiredAt = effectiveExpiredAt
		}
		if err := UpdateOrder(order); err != nil {
			return nil, err
		}
		return buildPaymentInfoFromOrderPayment(existing), nil
	}

	// 1. 获取汇率
	exchangeRate, err := payment.GetExchangeRate(req.PaymentMethod)
	if err != nil {
		return nil, fmt.Errorf("获取汇率失败: %w", err)
	}

	// 2. 计算加密货币数量
	cryptoAmount := payment.CalcCryptoAmount(order.PayableAmount, exchangeRate, req.PaymentMethod)

	// 3. HD 派生独立收款地址
	w, err := hdwallet.Generate(req.PaymentMethod, req.PaymentNetwork)
	if err != nil {
		return nil, fmt.Errorf("生成收款地址失败: %w", err)
	}

	encKey, err := hdwallet.Encrypt(w.PrivateKey)
	if err != nil {
		return nil, fmt.Errorf("加密私钥失败: %w", err)
	}

	// 4. 创建支付记录
	expireTime := time.Now().Add(OrderPaymentWindow)
	orderPayment := &OrderPayment{
		OrderID:         orderID,
		UserID:          userID,
		PaymentNo:       generatePaymentNo(),
		PaymentMethod:   req.PaymentMethod,
		PaymentNetwork:  req.PaymentNetwork,
		Amount:          order.PayableAmount,
		CryptoAmount:    cryptoAmount,
		CryptoCurrency:  req.PaymentMethod,
		ExchangeRate:    fmt.Sprintf("%.8f", exchangeRate),
		WalletAddress:   w.Address,
		RequiredConfirm: payment.GetRequiredConfirmations(req.PaymentMethod, req.PaymentNetwork),
		Status:          string(PaymentStatusPending),
		ExpiredAt:       &expireTime,
	}

	if err := CreateOrderPayment(orderPayment); err != nil {
		return nil, err
	}

	// 5. 保存 HD 派生地址信息（用于后续归集）
	depositAddr := &wallet.DepositAddress{
		Source:          wallet.DepositSourceOrder,
		OrderPaymentID:  orderPayment.ID,
		Currency:        req.PaymentMethod,
		Network:         req.PaymentNetwork,
		Address:         w.Address,
		DerivationPath:  w.DerivationPath,
		DerivationIndex: w.Index,
		EncryptedKey:    encKey,
	}
	walletSvc := wallet.NewService()
	if err := walletSvc.CreateDepositAddress(context.Background(), depositAddr); err != nil {
		logger.Error("save order deposit address failed", zap.Error(err))
	}

	// 6. 更新订单支付信息（与链上支付单共享同一截止时间，供前端倒计时展示）
	order.PaymentMethod = req.PaymentMethod
	order.PaymentNetwork = req.PaymentNetwork
	order.PaymentStatus = string(PaymentStatusPending)
	order.ExpiredAt = &expireTime
	if err := UpdateOrder(order); err != nil {
		return nil, err
	}

	// 7. 返回收款信息给前端展示
	return &payment.PaymentInfo{
		PaymentNo:     orderPayment.PaymentNo,
		WalletAddress: w.Address,
		Currency:      req.PaymentMethod,
		Network:       req.PaymentNetwork,
		AmountUSD:     order.PayableAmount,
		CryptoAmount:  cryptoAmount,
		ExchangeRate:  exchangeRate,
		ExpiredAt:     expireTime.Format(time.RFC3339),
	}, nil
}

func findReusableOrderPayment(orderID int64) *OrderPayment {
	payments, err := GetOrderPaymentsByOrderID(orderID)
	if err != nil {
		return nil
	}
	now := time.Now()
	for _, p := range payments {
		if p.Status != string(PaymentStatusPending) {
			continue
		}
		if p.WalletAddress == "" {
			continue
		}
		effectiveExpiredAt := resolveOrderPaymentExpiredAt(p)
		if effectiveExpiredAt != nil && now.After(*effectiveExpiredAt) {
			_ = ExpirePayment(p.ID)
			continue
		}
		if p.ExpiredAt == nil && effectiveExpiredAt != nil {
			p.ExpiredAt = effectiveExpiredAt
		}
		return p
	}
	return nil
}

func resolveOrderPaymentExpiredAt(payment *OrderPayment) *time.Time {
	if payment == nil {
		return nil
	}
	if payment.ExpiredAt != nil && !payment.ExpiredAt.IsZero() {
		return payment.ExpiredAt
	}
	if payment.CreatedAt.IsZero() {
		return nil
	}
	expiredAt := payment.CreatedAt.Add(OrderPaymentWindow)
	return &expiredAt
}

func orderHasShippingSnapshot(order *Order) bool {
	if order == nil {
		return false
	}
	return order.ShippingName != "" || order.ShippingPhone != "" || order.ShippingAddress != ""
}

func ensureOrderShippingAddress(userID int64, order *Order, req *PayOrderRequest) error {
	if order == nil {
		return ErrShippingAddressRequired
	}
	if req == nil || req.ShippingAddressID == nil {
		if orderHasShippingSnapshot(order) {
			return nil
		}
		return ErrShippingAddressRequired
	}

	addr, err := GetShippingAddressByID(*req.ShippingAddressID)
	if err != nil {
		return err
	}
	if addr == nil || addr.UserID != userID {
		return ErrShippingAddressInvalid
	}

	order.ShippingAddressID = req.ShippingAddressID
	order.ShippingName = addr.ContactName
	order.ShippingPhone = addr.Phone
	order.ShippingAddress = fmt.Sprintf("%s %s %s %s %s", addr.Country, addr.Province, addr.City, addr.District, addr.Address)
	order.ShippingZipCode = addr.ZipCode
	return UpdateOrder(order)
}

func buildPaymentInfoFromOrderPayment(p *OrderPayment) *payment.PaymentInfo {
	rate, _ := strconv.ParseFloat(p.ExchangeRate, 64)
	expiredAt := ""
	if effectiveExpiredAt := resolveOrderPaymentExpiredAt(p); effectiveExpiredAt != nil {
		expiredAt = effectiveExpiredAt.Format(time.RFC3339)
	}
	currency := p.CryptoCurrency
	if currency == "" {
		currency = p.PaymentMethod
	}
	return &payment.PaymentInfo{
		PaymentNo:     p.PaymentNo,
		WalletAddress: p.WalletAddress,
		Currency:      currency,
		Network:       p.PaymentNetwork,
		AmountUSD:     p.Amount,
		CryptoAmount:  p.CryptoAmount,
		ExchangeRate:  rate,
		ExpiredAt:     expiredAt,
	}
}

// payWithWalletBalance 使用钱包余额支付订单（即时到账）
func payWithWalletBalance(userID int64, order *Order) (*payment.PaymentInfo, error) {
	walletSvc := wallet.NewService()

	description := fmt.Sprintf("订单支付 %s", order.OrderNo)
	ctx := context.Background()
	if err := walletSvc.Deduct(ctx, userID, order.PayableAmount, description); err != nil {
		return nil, fmt.Errorf("钱包余额不足: %w", err)
	}

	paymentNo := generatePaymentNo()

	orderPayment := &OrderPayment{
		OrderID:       order.ID,
		UserID:        userID,
		PaymentNo:     paymentNo,
		PaymentMethod: "wallet",
		Amount:        order.PayableAmount,
		Status:        string(PaymentStatusPending),
	}
	if err := CreateOrderPayment(orderPayment); err != nil {
		return nil, err
	}

	if err := ConfirmPayment(order.ID, paymentNo, "wallet-balance"); err != nil {
		return nil, err
	}

	return &payment.PaymentInfo{
		PaymentNo: paymentNo,
		Currency:  "USD",
		AmountUSD: order.PayableAmount,
	}, nil
}

// ConfirmPayment 确认支付（管理员或回调触发：验证链上交易后确认支付）
func ConfirmPayment(orderID int64, paymentNo string, txHash string) error {
	orderPayment, err := GetOrderPaymentByPaymentNo(paymentNo)
	if err != nil {
		return fmt.Errorf("payment not found: %w", err)
	}
	if orderPayment == nil {
		return fmt.Errorf("payment record not found: %s", paymentNo)
	}
	if orderPayment.OrderID != orderID {
		return fmt.Errorf("payment does not belong to this order")
	}
	if orderPayment.Status != string(PaymentStatusPending) {
		return fmt.Errorf("payment is not in pending status: %s", orderPayment.Status)
	}

	now := time.Now()

	// 更新支付记录
	orderPayment.Status = string(PaymentStatusPaid)
	orderPayment.TxHash = txHash
	orderPayment.PaidAt = &now
	if err := UpdateOrderPayment(orderPayment); err != nil {
		return err
	}

	// 更新订单状态
	order, err := GetOrderByID(orderID)
	if err != nil {
		return err
	}
	order.Status = string(OrderStatusPaid)
	order.PaymentStatus = string(PaymentStatusPaid)
	order.PaidAt = &now
	order.PaidAmount = order.PayableAmount
	if err := UpdateOrder(order); err != nil {
		return err
	}

	finalizePaymentSuccess(order)
	return nil
}

// finalizePaymentSuccess handles post-payment tasks: cart cleanup, miner assignment,
// electricity credit, and email notification.
func finalizePaymentSuccess(order *Order) {
	if order.CartItemIDs != "" {
		var cartIDs []int64
		if err := json.Unmarshal([]byte(order.CartItemIDs), &cartIDs); err == nil && len(cartIDs) > 0 {
			_ = DeleteCartItemsByIDs(cartIDs)
		}
	}

	items, err := GetOrderItemsByOrderID(order.ID)
	if err != nil {
		logger.Error("finalizePaymentSuccess: get order items failed", zap.Int64("order_id", order.ID), zap.Error(err))
	}

	var hasHosted bool
	var rentalItems []*rental.RentalOrderItem
	for _, item := range items {
		if item.ProductType == string(ProductTypeHostingFee) {
			if err := billing.CreditRecharge(order.UserID, item.Subtotal, order.ID); err != nil {
				logger.Error("credit electricity on payment failed",
					zap.Int64("order_id", order.ID),
					zap.Int64("user_id", order.UserID),
					zap.Float64("amount", item.Subtotal),
					zap.Error(err))
			} else {
				logger.Info("electricity credited from order payment",
					zap.Int64("order_id", order.ID),
					zap.Float64("amount", item.Subtotal))
			}
		}
		if item.ProductType == string(ProductTypeHosted) {
			hasHosted = true
		}
		if item.ProductType == string(ProductTypeRentalPackage) || item.ProductType == string(ProductTypeRentalDaily) {
			rentalItems = append(rentalItems, &rental.RentalOrderItem{
				UserID:        order.UserID,
				OrderItemID:   item.ID,
				RentalMinerID: item.ProductID,
				Quantity:      item.Quantity,
			})
		}
	}

	if len(rentalItems) > 0 {
		if err := rental.AssignRentalMiners(order.ID, rentalItems); err != nil {
			logger.Error("assign rental miners failed",
				zap.Int64("order_id", order.ID),
				zap.Error(err))
		} else {
			logger.Info("rental miners assigned",
				zap.Int64("order_id", order.ID))
		}
	}

	if hasHosted {
		if err := taskqueue.Enqueue("assign_miners", func(payload interface{}) error {
			oid := payload.(int64)
			return contract.AssignMinersForOrder(oid)
		}, order.ID); err != nil {
			logger.Error("failed to enqueue assign_miners, running synchronously",
				zap.Int64("order_id", order.ID), zap.Error(err))
			go func(oid int64) {
				if err := contract.AssignMinersForOrder(oid); err != nil {
					logger.Error("sync assign_miners failed", zap.Int64("order_id", oid), zap.Error(err))
				}
			}(order.ID)
		} else {
			logger.Info("assign_miners task enqueued", zap.Int64("order_id", order.ID))
		}
	}

	go func() {
		u, err := user.GetByID(order.UserID)
		if err == nil && u != nil && u.Email != "" {
			subj, body := mailer.OrderPaidEmail(order.OrderNo, order.PayableAmount, order.Currency)
			mailer.Send(u.Email, subj, body)
		}
	}()

	// 计算分销佣金
	channel.CalcAndCreateCommission(order.UserID, order.ID, order.OrderNo, order.PaidAmount)
}

// AdminOfflineConfirm 管理端线下/人工确认支付（自动创建 payment 记录并完成确认）
func AdminOfflineConfirm(orderID int64, paymentMethod string, remark string) error {
	order, err := GetOrderByID(orderID)
	if err != nil {
		return err
	}
	if order == nil {
		return fmt.Errorf("order not found")
	}
	if order.Status != string(OrderStatusPending) {
		return fmt.Errorf("订单当前状态不允许确认支付: %s", order.Status)
	}

	if paymentMethod == "" {
		paymentMethod = "offline"
	}

	paymentNo := generatePaymentNo()

	op := &OrderPayment{
		OrderID:       orderID,
		UserID:        order.UserID,
		PaymentNo:     paymentNo,
		PaymentMethod: paymentMethod,
		Amount:        order.PayableAmount,
		Status:        string(PaymentStatusPending),
	}
	if err := CreateOrderPayment(op); err != nil {
		return fmt.Errorf("创建支付记录失败: %w", err)
	}

	if remark != "" {
		order.AdminRemark = remark
		_ = UpdateOrder(order)
	}

	return ConfirmPayment(orderID, paymentNo, "offline-"+paymentMethod)
}

// AdminForceConfirmPayment 管理端强制确认支付（可处理已过期/已取消的订单）
func AdminForceConfirmPayment(orderID int64, txHash string, remark string) error {
	order, err := GetOrderByID(orderID)
	if err != nil {
		return err
	}
	if order == nil {
		return fmt.Errorf("order not found")
	}
	if order.Status == string(OrderStatusPaid) || order.Status == string(OrderStatusCompleted) {
		return fmt.Errorf("订单已处于已支付/已完成状态，无需重复确认")
	}

	now := time.Now()

	// 查找该订单的支付记录，优先使用已有记录
	payments, _ := GetOrderPaymentsByOrderID(orderID)
	var targetPayment *OrderPayment
	for _, p := range payments {
		if p.Status == string(PaymentStatusPending) || p.Status == string(PaymentStatusExpired) {
			targetPayment = p
			break
		}
	}

	if targetPayment == nil {
		targetPayment = &OrderPayment{
			OrderID:        orderID,
			UserID:         order.UserID,
			PaymentNo:      generatePaymentNo(),
			PaymentMethod:  order.PaymentMethod,
			PaymentNetwork: order.PaymentNetwork,
			Amount:         order.PayableAmount,
			Status:         string(PaymentStatusPending),
		}
		if targetPayment.PaymentMethod == "" {
			targetPayment.PaymentMethod = "admin_force"
		}
		if err := CreateOrderPayment(targetPayment); err != nil {
			return fmt.Errorf("创建支付记录失败: %w", err)
		}
	}

	if targetPayment.Status == string(PaymentStatusExpired) {
		targetPayment.Status = string(PaymentStatusPending)
		if err := UpdateOrderPayment(targetPayment); err != nil {
			return fmt.Errorf("恢复支付记录状态失败: %w", err)
		}
	}

	// 如果订单已取消，需要重新扣减库存并恢复为 pending
	if order.Status == string(OrderStatusCancelled) {
		items, err := GetOrderItemsByOrderID(orderID)
		if err != nil {
			return fmt.Errorf("获取订单项失败: %w", err)
		}
		err = db.Transaction(func(session *xorm.Session) error {
			for _, item := range items {
				switch item.ProductType {
				case string(ProductTypeHosted):
					if err := miner.DeductHostedStock(session, item.ProductID, item.Quantity); err != nil {
						return fmt.Errorf("扣减库存失败（可能库存不足）: %w", err)
					}
				case string(ProductTypeDirect):
					if err := miner.DeductDirectStock(session, item.ProductID, item.Quantity); err != nil {
						return fmt.Errorf("扣减库存失败（可能库存不足）: %w", err)
					}
				}
			}
			order.Status = string(OrderStatusPending)
			order.CancelledAt = nil
			if _, err := session.ID(order.ID).Cols("status", "cancelled_at", "updated_at").Update(order); err != nil {
				return err
			}
			return nil
		})
		if err != nil {
			return fmt.Errorf("恢复已取消订单失败: %w", err)
		}
	}

	if remark != "" {
		order.AdminRemark = remark
		_ = UpdateOrder(order)
	}

	// 更新支付记录
	targetPayment.Status = string(PaymentStatusPaid)
	targetPayment.TxHash = txHash
	targetPayment.PaidAt = &now
	if err := UpdateOrderPayment(targetPayment); err != nil {
		return err
	}

	// 更新订单状态
	order, _ = GetOrderByID(orderID)
	order.Status = string(OrderStatusPaid)
	order.PaymentStatus = string(PaymentStatusPaid)
	order.PaidAt = &now
	order.PaidAmount = order.PayableAmount
	if err := UpdateOrder(order); err != nil {
		return err
	}

	finalizePaymentSuccess(order)
	logger.Info("force confirm: payment finalized", zap.Int64("order_id", order.ID))

	return nil
}

// GetPaymentStatus 查询支付状态
func GetPaymentStatus(userID int64, orderID int64) (*OrderPayment, error) {
	order, err := GetOrderByID(orderID)
	if err != nil {
		return nil, err
	}
	if order == nil || order.UserID != userID {
		return nil, fmt.Errorf("order not found")
	}

	// 获取最新一笔支付记录
	payments, err := GetOrderPaymentsByOrderID(orderID)
	if err != nil {
		return nil, err
	}
	if len(payments) == 0 {
		return nil, fmt.Errorf("no payment record found")
	}
	return payments[len(payments)-1], nil
}

// CancelOrder 取消订单（恢复库存）
func CancelOrder(userID int64, orderID int64) error {
	order, err := GetOrderByID(orderID)
	if err != nil {
		return err
	}
	if order == nil || order.UserID != userID {
		return fmt.Errorf("order not found")
	}
	if order.Status != string(OrderStatusPending) {
		return fmt.Errorf("order cannot be cancelled in current status: %s", order.Status)
	}

	// 获取订单项，用于恢复库存
	items, err := GetOrderItemsByOrderID(orderID)
	if err != nil {
		return fmt.Errorf("获取订单项失败: %w", err)
	}

	now := time.Now()
	return db.Transaction(func(session *xorm.Session) error {
		// 1. 恢复库存
		for _, item := range items {
			switch item.ProductType {
			case string(ProductTypeHosted):
				if err := miner.RestoreHostedStock(session, item.ProductID, item.Quantity); err != nil {
					return fmt.Errorf("恢复库存失败: %w", err)
				}
			case string(ProductTypeDirect):
				if err := miner.RestoreDirectStock(session, item.ProductID, item.Quantity); err != nil {
					return fmt.Errorf("恢复库存失败: %w", err)
				}
				case string(ProductTypeRentalPackage), string(ProductTypeRentalDaily):
					if err := rental.RestoreRentalStock(session, item.ProductID, item.Quantity); err != nil {
						return fmt.Errorf("恢复租赁库存失败: %w", err)
					}
				}
			}

		// 2. 退还优惠券
		if order.CouponID != nil {
			if err := coupon.ReturnCoupon(*order.CouponID); err != nil {
				return fmt.Errorf("退还优惠券失败: %w", err)
			}
		}

		// 3. 更新订单状态
		order.Status = string(OrderStatusCancelled)
		order.CancelledAt = &now
		if _, err := session.ID(order.ID).Cols("status", "cancelled_at", "updated_at").Update(order); err != nil {
			return err
		}
		return nil
	})
}

// AdminCancelOrder 管理端取消订单（恢复库存，不校验用户）
func AdminCancelOrder(orderID int64, adminRemark string) error {
	order, err := GetOrderByID(orderID)
	if err != nil {
		return err
	}
	if order == nil {
		return fmt.Errorf("order not found")
	}
	if order.Status == string(OrderStatusCancelled) {
		return fmt.Errorf("订单已取消")
	}

	// 获取订单项，用于恢复库存
	items, err := GetOrderItemsByOrderID(orderID)
	if err != nil {
		return fmt.Errorf("获取订单项失败: %w", err)
	}

	now := time.Now()
	return db.Transaction(func(session *xorm.Session) error {
		// 1. 恢复库存（仅待支付和已支付状态需要恢复，已完成的不恢复）
		if order.Status == string(OrderStatusPending) || order.Status == string(OrderStatusPaid) || order.Status == string(OrderStatusProcessing) {
			for _, item := range items {
				switch item.ProductType {
				case string(ProductTypeHosted):
					if err := miner.RestoreHostedStock(session, item.ProductID, item.Quantity); err != nil {
						return fmt.Errorf("恢复库存失败: %w", err)
					}
				case string(ProductTypeDirect):
					if err := miner.RestoreDirectStock(session, item.ProductID, item.Quantity); err != nil {
						return fmt.Errorf("恢复库存失败: %w", err)
					}
				case string(ProductTypeRentalPackage), string(ProductTypeRentalDaily):
					if err := rental.RestoreRentalStock(session, item.ProductID, item.Quantity); err != nil {
						return fmt.Errorf("恢复租赁库存失败: %w", err)
					}
				}
			}
		}

		// 2. 退还优惠券
		if order.CouponID != nil {
			if err := coupon.ReturnCoupon(*order.CouponID); err != nil {
				return fmt.Errorf("退还优惠券失败: %w", err)
			}
		}

		// 3. 更新订单状态
		order.Status = string(OrderStatusCancelled)
		order.CancelledAt = &now
		if adminRemark != "" {
			order.AdminRemark = adminRemark
		}
		if _, err := session.ID(order.ID).Cols("status", "cancelled_at", "admin_remark", "updated_at").Update(order); err != nil {
			return err
		}
		return nil
	})
}

// ===== ShippingAddress Service =====

// AddShippingAddress 添加收货地址
func AddShippingAddress(userID int64, addr *ShippingAddress) error {
	addr.UserID = userID

	// 如果设为默认，先清除其他默认
	if addr.IsDefault {
		if err := ClearDefaultAddress(userID); err != nil {
			return err
		}
	}

	return CreateShippingAddress(addr)
}

// UpdateUserShippingAddress 更新收货地址
func UpdateUserShippingAddress(userID int64, addr *ShippingAddress) error {
	existing, err := GetShippingAddressByID(addr.ID)
	if err != nil {
		return err
	}
	if existing == nil || existing.UserID != userID {
		return fmt.Errorf("address not found")
	}

	// 如果设为默认，先清除其他默认
	if addr.IsDefault {
		if err := ClearDefaultAddress(userID); err != nil {
			return err
		}
	}

	addr.UserID = userID
	return UpdateShippingAddress(addr)
}

// DeleteUserShippingAddress 删除收货地址
func DeleteUserShippingAddress(userID int64, addrID int64) error {
	existing, err := GetShippingAddressByID(addrID)
	if err != nil {
		return err
	}
	if existing == nil || existing.UserID != userID {
		return fmt.Errorf("address not found")
	}
	return DeleteShippingAddress(addrID)
}

// ===== 链上支付自动验证 =====

// CheckPendingPayments 定时检查待确认的链上支付（每2分钟执行一次）
func CheckPendingPayments() error {
	payments, err := GetPendingPayments()
	if err != nil {
		logger.Error("CheckPendingPayments: failed to query pending payments", zap.Error(err))
		return err
	}

	now := time.Now()
	for _, p := range payments {
		effectiveExpiredAt := resolveOrderPaymentExpiredAt(p)
		if effectiveExpiredAt != nil && now.After(*effectiveExpiredAt) {
			_ = ExpirePayment(p.ID)
			tryAutoCancelOrderIfNoValidPendingPayment(p.OrderID)
			logger.Info("payment expired", zap.Int64("payment_id", p.ID))
			continue
		}

		if p.TxHash != "" {
			verifyTxHash(p)
			continue
		}

		scanWalletForPayment(p)
			time.Sleep(2 * time.Second) // rate limit TronGrid API
		}

	// 从未发起链上支付、但订单已超过 expired_at 的待支付单
	cancelUnpaidOrdersPastOrderExpiry()
	return nil
}

// tryAutoCancelOrderIfNoValidPendingPayment 链上支付超时后：若仍无未过期的 pending 支付则自动取消订单并释放库存
func tryAutoCancelOrderIfNoValidPendingPayment(orderID int64) {
	o, err := GetOrderByID(orderID)
	if err != nil || o == nil || o.Status != string(OrderStatusPending) {
		return
	}
	payments, err := GetOrderPaymentsByOrderID(orderID)
	if err != nil {
		return
	}
	now := time.Now()
	for _, pay := range payments {
		if pay.Status != string(PaymentStatusPending) {
			continue
		}
		effectiveExpiredAt := resolveOrderPaymentExpiredAt(pay)
		if effectiveExpiredAt == nil {
			return
		}
		if now.Before(*effectiveExpiredAt) {
			return
		}
	}
	if err := CancelOrder(o.UserID, o.ID); err != nil {
		logger.Warn("auto cancel order after payment expiry failed",
			zap.Int64("order_id", orderID), zap.Error(err))
	}
}

func cancelUnpaidOrdersPastOrderExpiry() {
	orders, err := GetPendingOrdersPastPaymentExpiry(time.Now())
	if err != nil {
		logger.Error("cancelUnpaidOrdersPastOrderExpiry: query failed", zap.Error(err))
		return
	}
	for _, o := range orders {
		if err := CancelOrder(o.UserID, o.ID); err != nil {
			logger.Warn("auto cancel unpaid expired order failed",
				zap.Int64("order_id", o.ID), zap.Error(err))
		}
	}
}

func verifyTxHash(p *OrderPayment) {
	provider, err := blockchain.GetProvider(p.PaymentNetwork)
	if err != nil {
		logger.Warn("no provider for network", zap.String("network", p.PaymentNetwork))
		return
	}

	confirms, err := provider.GetConfirmations(p.TxHash)
	if err != nil {
		logger.Warn("GetConfirmations failed", zap.Error(err), zap.String("tx", p.TxHash))
		return
	}

	required := blockchain.RequiredConfirmations(p.PaymentNetwork)
	p.Confirmations = confirms
	p.RequiredConfirm = required
	_ = UpdateOrderPayment(p)

	if confirms >= required {
		if err := ConfirmPayment(p.OrderID, p.PaymentNo, p.TxHash); err != nil {
			logger.Error("auto confirm payment failed", zap.Error(err), zap.Int64("payment_id", p.ID))
		} else {
			logger.Info("payment auto-confirmed", zap.Int64("payment_id", p.ID), zap.String("tx", p.TxHash))
		}
	}
}

func scanWalletForPayment(p *OrderPayment) {
	if p.WalletAddress == "" {
		return
	}
	provider, err := blockchain.GetProvider(p.PaymentNetwork)
	if err != nil {
		logger.Warn("scanWalletForPayment: no provider for network",
			zap.Int64("payment_id", p.ID),
			zap.String("network", p.PaymentNetwork),
			zap.Error(err))
		return
	}

	since := p.CreatedAt.Add(-24 * time.Hour) // wide window to tolerate TZ skew
	txs, err := provider.GetIncomingTransactions(p.WalletAddress, since)
	if err != nil {
		logger.Warn("scan wallet failed",
			zap.Int64("payment_id", p.ID),
			zap.String("address", p.WalletAddress),
			zap.Error(err))
		return
	}

	var expectedAmount float64
	if p.CryptoAmount != "" {
		fmt.Sscanf(p.CryptoAmount, "%f", &expectedAmount)
	}

	logger.Info("scanWalletForPayment: checking transactions",
		zap.Int64("payment_id", p.ID),
		zap.String("address", p.WalletAddress),
		zap.String("currency", p.CryptoCurrency),
		zap.String("expected_amount", p.CryptoAmount),
		zap.Int("tx_count", len(txs)),
	)

	for _, tx := range txs {
		tokenMatch := strings.EqualFold(tx.Token, p.CryptoCurrency)
		amountMatch := blockchain.AmountMatches(expectedAmount, tx.Amount, p.CryptoCurrency)
		if !tokenMatch || !amountMatch {
			logger.Info("scanWalletForPayment: tx not matched",
				zap.Int64("payment_id", p.ID),
				zap.String("tx", tx.TxHash),
				zap.String("tx_token", tx.Token),
				zap.Float64("tx_amount", tx.Amount),
				zap.Bool("token_match", tokenMatch),
				zap.Bool("amount_match", amountMatch),
			)
			continue
		}
		p.TxHash = tx.TxHash
		p.Confirmations = tx.Confirms
		p.RequiredConfirm = blockchain.RequiredConfirmations(p.PaymentNetwork)
		_ = UpdateOrderPayment(p)

		if tx.Confirms >= p.RequiredConfirm {
			if err := ConfirmPayment(p.OrderID, p.PaymentNo, tx.TxHash); err != nil {
				logger.Error("auto confirm from scan failed", zap.Error(err))
			} else {
				logger.Info("payment confirmed from wallet scan",
					zap.Int64("payment_id", p.ID), zap.String("tx", tx.TxHash))
			}
		}
		break
	}
}

// ScanPaymentResult 链上扫描结果（用于管理端诊断）
type ScanPaymentResult struct {
	PaymentID      int64   `json:"payment_id"`
	PaymentNo      string  `json:"payment_no"`
	Network        string  `json:"network"`
	WalletAddress  string  `json:"wallet_address"`
	Currency       string  `json:"currency"`
	ExpectedAmount string  `json:"expected_amount"`
	TxCount        int     `json:"tx_count"`
	MatchedTxHash  string  `json:"matched_tx_hash,omitempty"`
	MatchedAmount  float64 `json:"matched_amount,omitempty"`
	MatchedToken   string  `json:"matched_token,omitempty"`
	Confirmations  int     `json:"confirmations,omitempty"`
	RequiredConfirm int    `json:"required_confirm,omitempty"`
	Confirmed      bool    `json:"confirmed"`
	Error          string  `json:"error,omitempty"`
}

// AdminScanPayment 触发对指定订单待付款的立即链上扫描，返回扫描诊断结果。
// 若扫描匹配成功且确认数足够，会自动完成确认（与定时任务行为一致）。
func AdminScanPayment(orderID int64) (*ScanPaymentResult, error) {
	payments, err := GetOrderPaymentsByOrderID(orderID)
	if err != nil {
		return nil, err
	}

	// 找到 pending 状态的支付记录
	var pending *OrderPayment
	for _, p := range payments {
		if p.Status == string(PaymentStatusPending) {
			pending = p
			break
		}
	}
	if pending == nil {
		return nil, fmt.Errorf("no pending payment found for order %d", orderID)
	}

	res := &ScanPaymentResult{
		PaymentID:     pending.ID,
		PaymentNo:     pending.PaymentNo,
		Network:       pending.PaymentNetwork,
		WalletAddress: pending.WalletAddress,
		Currency:      pending.CryptoCurrency,
		ExpectedAmount: pending.CryptoAmount,
	}

	provider, err := blockchain.GetProvider(pending.PaymentNetwork)
	if err != nil {
		res.Error = fmt.Sprintf("no provider for network %q: %v", pending.PaymentNetwork, err)
		return res, nil
	}

	since := pending.CreatedAt.Add(-1 * time.Minute)
	txs, err := provider.GetIncomingTransactions(pending.WalletAddress, since)
	if err != nil {
		res.Error = fmt.Sprintf("GetIncomingTransactions failed: %v", err)
		return res, nil
	}
	res.TxCount = len(txs)

	var expectedAmount float64
	if pending.CryptoAmount != "" {
		fmt.Sscanf(pending.CryptoAmount, "%f", &expectedAmount)
	}

	for _, tx := range txs {
		tokenMatch := strings.EqualFold(tx.Token, pending.CryptoCurrency)
		amountMatch := blockchain.AmountMatches(expectedAmount, tx.Amount, pending.CryptoCurrency)
		if !tokenMatch || !amountMatch {
			continue
		}
		res.MatchedTxHash = tx.TxHash
		res.MatchedAmount = tx.Amount
		res.MatchedToken = tx.Token
		res.Confirmations = tx.Confirms
		res.RequiredConfirm = blockchain.RequiredConfirmations(pending.PaymentNetwork)

		pending.TxHash = tx.TxHash
		pending.Confirmations = tx.Confirms
		pending.RequiredConfirm = res.RequiredConfirm
		_ = UpdateOrderPayment(pending)

		if tx.Confirms >= res.RequiredConfirm {
			if err := ConfirmPayment(pending.OrderID, pending.PaymentNo, tx.TxHash); err != nil {
				res.Error = fmt.Sprintf("ConfirmPayment failed: %v", err)
			} else {
				res.Confirmed = true
			}
		}
		break
	}

	return res, nil
}

// SubmitTxHash 用户主动提交交易哈希加速确认
func SubmitTxHash(userID int64, orderID int64, txHash string) error {
	order, err := GetOrderByID(orderID)
	if err != nil {
		return err
	}
	if order == nil || order.UserID != userID {
		return fmt.Errorf("order not found")
	}

	payments, err := GetOrderPaymentsByOrderID(orderID)
	if err != nil {
		return err
	}
	if len(payments) == 0 {
		return fmt.Errorf("no payment record found")
	}

	latestPayment := payments[0]
	if latestPayment.Status != string(PaymentStatusPending) {
		return fmt.Errorf("payment is not pending")
	}

	latestPayment.TxHash = txHash
	if err := UpdateOrderPayment(latestPayment); err != nil {
		return err
	}

	go verifyTxHash(latestPayment)
	return nil
}

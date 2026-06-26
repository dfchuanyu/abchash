package order

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"cloud-platform/backend/internal/modules/wallet"
	"cloud-platform/backend/internal/shared/db"
	"cloud-platform/backend/internal/shared/hdwallet"
	"github.com/gin-gonic/gin"
)

// getUserID 从 JWT context 中获取用户ID
func getUserID(c *gin.Context) int64 {
	userID, exists := c.Get("user_id")
	if !exists {
		return 0
	}
	switch v := userID.(type) {
	case float64:
		return int64(v)
	case int64:
		return v
	case int:
		return int64(v)
	default:
		return 0
	}
}

// RegisterRoutes 注册用户端路由
func RegisterRoutes(rg *gin.RouterGroup) {
	// ===== 购物车 =====
	cart := rg.Group("/cart")
	{
		cart.GET("", handleGetCart)                 // 获取购物车
		cart.POST("", handleAddToCart)              // 添加到购物车
		cart.PUT("/:id", handleUpdateCartItem)      // 更新数量
		cart.DELETE("/:id", handleRemoveCartItem)   // 删除单个
		cart.POST("/batch-delete", handleBatchDeleteCartItems) // 批量删除
		cart.DELETE("", handleClearCart)             // 清空购物车
		cart.GET("/count", handleCartCount)         // 购物车数量
	}

	// ===== 订单 =====
	orders := rg.Group("/orders")
	{
		orders.POST("", handleCreateOrder)            // 创建订单（购物车）
		orders.POST("/direct", handleCreateDirectOrder) // 直接购买+电费
		orders.GET("", handleListOrders)              // 订单列表
		orders.GET("/:id", handleGetOrderDetail)    // 订单详情
		orders.POST("/:id/pay", handlePayOrder)     // 发起支付
		orders.GET("/:id/payment-status", handleGetPaymentStatus) // 查询支付状态
		orders.POST("/:id/cancel", handleCancelOrder) // 取消订单
		orders.POST("/:id/submit-txhash", handleSubmitTxHash) // 提交交易哈希
	}

	// ===== 收货地址 =====
	addresses := rg.Group("/addresses")
	{
		addresses.GET("", handleListAddresses)         // 地址列表
		addresses.POST("", handleAddAddress)           // 新增地址
		addresses.PUT("/:id", handleUpdateAddress)     // 修改地址
		addresses.DELETE("/:id", handleDeleteAddress)  // 删除地址
	}
}

// RegisterAdminRoutes 注册管理端路由
func RegisterAdminRoutes(rg *gin.RouterGroup) {
	rg.GET("/orders", handleAdminListOrders)
	rg.GET("/orders/:id", handleAdminGetOrderDetail)
	rg.PUT("/orders/:id/status", handleAdminUpdateOrderStatus)
	rg.PUT("/orders/:id/shipping", handleAdminUpdateShipping)
	rg.POST("/orders/:id/confirm-payment", handleAdminConfirmPayment)
	rg.POST("/orders/:id/offline-confirm", handleAdminOfflineConfirm)
	rg.POST("/orders/:id/force-confirm", handleAdminForceConfirmPayment)
	rg.POST("/orders/:id/scan-payment", handleAdminScanPayment)
}

// ===== 购物车 Handlers =====

func handleGetCart(c *gin.Context) {
	userID := getUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	cart, err := GetUserCart(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": cart})
}

type addToCartRequest struct {
	ProductType string `json:"product_type" binding:"required"`
	ProductID   int64  `json:"product_id" binding:"required"`
	Quantity    int    `json:"quantity"`
}

func handleAddToCart(c *gin.Context) {
	userID := getUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req addToCartRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Quantity <= 0 {
		req.Quantity = 1
	}

	item, err := AddToCart(userID, req.ProductType, req.ProductID, req.Quantity)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": item})
}

func handleUpdateCartItem(c *gin.Context) {
	userID := getUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	itemID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid item id"})
		return
	}

	var req struct {
		Quantity int `json:"quantity" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := UpdateCartItemQuantity(userID, itemID, req.Quantity); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "updated"})
}

func handleRemoveCartItem(c *gin.Context) {
	userID := getUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	itemID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid item id"})
		return
	}

	if err := RemoveFromCart(userID, itemID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "removed"})
}

func handleBatchDeleteCartItems(c *gin.Context) {
	userID := getUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req struct {
		IDs []int64 `json:"ids" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 验证这些购物车项属于当前用户
	items, err := GetCartItemsByIDs(req.IDs)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	var validIDs []int64
	for _, item := range items {
		if item.UserID == userID {
			validIDs = append(validIDs, item.ID)
		}
	}
	if len(validIDs) == 0 {
		c.JSON(http.StatusOK, gin.H{"message": "no items to delete"})
		return
	}

	if err := DeleteCartItemsByIDs(validIDs); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "deleted", "count": len(validIDs)})
}

func handleClearCart(c *gin.Context) {
	userID := getUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	if err := DeleteCartItemsByUserID(userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "cleared"})
}

func handleCartCount(c *gin.Context) {
	userID := getUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	count, err := CountCartItems(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"count": count})
}

// ===== 订单 Handlers =====

func handleCreateOrder(c *gin.Context) {
	userID := getUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	detail, err := CreateOrderFromCart(userID, &req)
	if err != nil {
		switch {
		case errors.Is(err, ErrShippingAddressRequired):
			c.JSON(http.StatusBadRequest, gin.H{
				"error_code": "shippingAddressRequired",
				"error":      "直购矿机需选择收货地址",
			})
		case errors.Is(err, ErrShippingAddressInvalid):
			c.JSON(http.StatusBadRequest, gin.H{
				"error_code": "shippingAddressInvalid",
				"error":      "收货地址无效",
			})
		default:
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		}
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": detail})
}

func handleListOrders(c *gin.Context) {
	userID := getUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	status := c.Query("status")
	productType := c.Query("product_type")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	orders, total, err := GetOrdersByUserID(userID, status, productType, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Batch-fetch product types for all orders
	var orderIDs []int64
	for _, o := range orders {
		orderIDs = append(orderIDs, o.ID)
	}
	ptMap, _ := GetOrderProductTypes(orderIDs)

	type orderWithTypes struct {
		*Order
		ProductTypes []string `json:"product_types"`
	}
	result := make([]orderWithTypes, len(orders))
	for i, o := range orders {
		result[i] = orderWithTypes{Order: o, ProductTypes: ptMap[o.ID]}
	}

	c.JSON(http.StatusOK, gin.H{
		"data":      result,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

func handleGetOrderDetail(c *gin.Context) {
	userID := getUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	// 支持 ID 或 订单号
	idStr := c.Param("id")
	orderID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		// 可能是订单号
		detail, err := GetOrderDetailByOrderNo(userID, idStr)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"data": detail})
		return
	}

	detail, err := GetOrderDetail(userID, orderID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": detail})
}

func handlePayOrder(c *gin.Context) {
	userID := getUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	orderID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid order id"})
		return
	}

	var req PayOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	payment, err := PayOrder(userID, orderID, &req)
	if err != nil {
		switch {
		case errors.Is(err, ErrShippingAddressRequired):
			c.JSON(http.StatusBadRequest, gin.H{
				"error_code": "shippingAddressRequired",
				"error":      "直购矿机需选择收货地址",
			})
		case errors.Is(err, ErrShippingAddressInvalid):
			c.JSON(http.StatusBadRequest, gin.H{
				"error_code": "shippingAddressInvalid",
				"error":      "收货地址无效",
			})
		default:
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		}
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": payment})
}

func handleCancelOrder(c *gin.Context) {
	userID := getUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	orderID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid order id"})
		return
	}

	if err := CancelOrder(userID, orderID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "cancelled"})
}

// ===== 收货地址 Handlers =====

func handleListAddresses(c *gin.Context) {
	userID := getUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	addrs, err := GetShippingAddressesByUserID(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": addrs})
}

func handleAddAddress(c *gin.Context) {
	userID := getUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var addr ShippingAddress
	if err := c.ShouldBindJSON(&addr); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := AddShippingAddress(userID, &addr); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": addr})
}

func handleUpdateAddress(c *gin.Context) {
	userID := getUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	addrID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid address id"})
		return
	}

	var addr ShippingAddress
	if err := c.ShouldBindJSON(&addr); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	addr.ID = addrID

	if err := UpdateUserShippingAddress(userID, &addr); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": addr})
}

func handleDeleteAddress(c *gin.Context) {
	userID := getUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	addrID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid address id"})
		return
	}

	if err := DeleteUserShippingAddress(userID, addrID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

// ===== Admin Handlers =====

func handleAdminListOrders(c *gin.Context) {
	status := c.Query("status")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	// Admin 可查看所有用户的订单
	var orders []*Order
	session := db.Engine().NewSession()
	defer session.Close()

	if status != "" {
		session = session.Where("status = ?", status)
	}

	total, err := session.OrderBy("created_at DESC").Limit(pageSize, (page-1)*pageSize).FindAndCount(&orders)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  orders,
		"total": total,
		"page":  page,
		"page_size": pageSize,
	})
}

func handleAdminGetOrderDetail(c *gin.Context) {
	orderID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid order id"})
		return
	}

	order, err := GetOrderByID(orderID)
	if err != nil || order == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "order not found"})
		return
	}

	items, _ := GetOrderItemsByOrderID(orderID)
	payments, _ := GetOrderPaymentsByOrderID(orderID)

	type paymentWithDeposit struct {
		*OrderPayment
		Deposit   *wallet.DepositAddress `json:"deposit,omitempty"`
		HotWallet string                 `json:"hot_wallet,omitempty"`
	}

	var enriched []paymentWithDeposit
	for _, p := range payments {
		pwd := paymentWithDeposit{OrderPayment: p}
		dep := &wallet.DepositAddress{}
		has, _ := db.Engine().
			Where("order_payment_id = ?", p.ID).
			Get(dep)
		if has {
			pwd.Deposit = dep
		}
		if p.PaymentMethod != "" && p.PaymentNetwork != "" {
			pwd.HotWallet = hdwallet.GetHotWalletAddress(p.PaymentMethod, p.PaymentNetwork)
		}
		enriched = append(enriched, pwd)
	}

	c.JSON(http.StatusOK, gin.H{
		"data": gin.H{
			"order":    order,
			"items":    items,
			"payments": enriched,
		},
	})
}

func handleAdminUpdateOrderStatus(c *gin.Context) {
	orderID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid order id"})
		return
	}

	var req struct {
		Status      string `json:"status" binding:"required"`
		AdminRemark string `json:"admin_remark"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	order, err := GetOrderByID(orderID)
	if err != nil || order == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "order not found"})
		return
	}

	// 管理端取消订单 — 恢复库存
	if req.Status == string(OrderStatusCancelled) && order.Status != string(OrderStatusCancelled) {
		if err := AdminCancelOrder(orderID, req.AdminRemark); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		// 重新读取更新后的订单
		order, _ = GetOrderByID(orderID)
		c.JSON(http.StatusOK, gin.H{"data": order})
		return
	}

	order.Status = req.Status
	if req.AdminRemark != "" {
		order.AdminRemark = req.AdminRemark
	}

	now := time.Now()
	switch req.Status {
	case string(OrderStatusShipping):
		order.ShippedAt = &now
	case string(OrderStatusCompleted):
		order.CompletedAt = &now
	}

	if err := UpdateOrder(order); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": order})
}

func handleAdminUpdateShipping(c *gin.Context) {
	orderID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid order id"})
		return
	}

	var req struct {
		TrackingNo      string `json:"tracking_no"`
		ShippingCompany string `json:"shipping_company"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	order, err := GetOrderByID(orderID)
	if err != nil || order == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "order not found"})
		return
	}

	order.TrackingNo = req.TrackingNo
	order.ShippingCompany = req.ShippingCompany
	order.Status = string(OrderStatusShipping)
	now := time.Now()
	order.ShippedAt = &now

	if err := UpdateOrder(order); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": order})
}

// handleGetPaymentStatus 查询支付状态
func handleGetPaymentStatus(c *gin.Context) {
	userID := getUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	orderID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid order id"})
		return
	}

	p, err := GetPaymentStatus(userID, orderID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": p})
}

// handleAdminConfirmPayment 管理端确认支付（手动确认链上到账）
func handleAdminConfirmPayment(c *gin.Context) {
	orderID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid order id"})
		return
	}

	var req struct {
		PaymentNo string `json:"payment_no" binding:"required"`
		TxHash    string `json:"tx_hash"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := ConfirmPayment(orderID, req.PaymentNo, req.TxHash); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "payment confirmed"})
}

// handleSubmitTxHash 用户提交交易哈希
func handleSubmitTxHash(c *gin.Context) {
	userID := getUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	orderID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid order id"})
		return
	}

	var req struct {
		TxHash string `json:"tx_hash" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := SubmitTxHash(userID, orderID, req.TxHash); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "tx_hash submitted, verifying..."})
}

// handleAdminForceConfirmPayment 管理端强制确认支付（支持已过期/已取消的订单）
func handleAdminForceConfirmPayment(c *gin.Context) {
	orderID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid order id"})
		return
	}

	var req struct {
		TxHash string `json:"tx_hash"`
		Remark string `json:"remark"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := AdminForceConfirmPayment(orderID, req.TxHash, req.Remark); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "payment force confirmed"})
}

// handleAdminScanPayment 管理端立即触发链上扫描（诊断用，与定时任务行为一致）
func handleAdminScanPayment(c *gin.Context) {
	orderID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid order id"})
		return
	}
	result, err := AdminScanPayment(orderID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}

// handleAdminOfflineConfirm 管理端线下/人工确认支付（无需已有 payment 记录）
func handleAdminOfflineConfirm(c *gin.Context) {
	orderID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid order id"})
		return
	}

	var req struct {
		PaymentMethod string `json:"payment_method"` // offline / bank_transfer / cash 等
		Remark        string `json:"remark"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := AdminOfflineConfirm(orderID, req.PaymentMethod, req.Remark); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "payment confirmed (offline)"})
}

// handleCreateDirectOrder creates an order directly (skip cart) for hosted miner + electricity prepayment.
func handleCreateDirectOrder(c *gin.Context) {
	userID := getUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req CreateDirectOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	detail, err := CreateDirectOrder(userID, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": detail})
}

package wallet

import (
	"net/http"
	"strconv"

	"cloud-platform/backend/internal/shared/db"
	"cloud-platform/backend/internal/shared/hdwallet"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes registers user wallet routes (JWT protected)
func RegisterRoutes(r *gin.RouterGroup) {
	service := NewService()
	h := NewHandler(service)

	r.GET("/balance", h.GetBalance)
	r.GET("/transactions", h.ListTransactions)
	r.POST("/recharge", h.CreateRechargeOrder)
	r.GET("/recharges", h.ListRechargeOrders)
	r.POST("/recharge/:order_no/submit-txhash", h.SubmitTxHash)
}

// RegisterAdminRoutes registers admin wallet management routes
func RegisterAdminRoutes(r *gin.RouterGroup) {
	service := NewService()
	h := NewHandler(service)

	walletAdmin := r.Group("/wallet")
	{
		walletAdmin.GET("/recharges", h.AdminListRechargeOrders)
		walletAdmin.GET("/recharges/:id", h.AdminGetRechargeDetail)
		walletAdmin.PUT("/recharges/:id/confirm", h.AdminConfirmRecharge)
		walletAdmin.GET("/transactions", h.AdminListTransactions)
		walletAdmin.POST("/adjust-balance", h.AdminAdjustBalance)

		walletAdmin.GET("/hd/overview", h.AdminHDOverview)
		walletAdmin.GET("/hd/addresses", h.AdminListHDAddresses)
		walletAdmin.POST("/hd/sweep/:id", h.AdminSweepAddress)
	}
}

// ===== User Endpoints =====

func (h *Handler) GetBalance(c *gin.Context) {
	userID := c.GetInt64("user_id")

	balance, err := h.service.GetBalance(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"balance": balance})
}

func (h *Handler) ListTransactions(c *gin.Context) {
	userID := c.GetInt64("user_id")

	var query ListTransactionsQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if query.Page < 1 {
		query.Page = 1
	}
	if query.PageSize < 1 || query.PageSize > 100 {
		query.PageSize = 20
	}

	transactions, total, err := h.service.ListTransactions(c.Request.Context(), userID, query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"transactions": transactions,
		"total":        total,
		"page":         query.Page,
		"page_size":    query.PageSize,
	})
}

type CreateRechargeRequest struct {
	AmountUSD float64 `json:"amount_usd" binding:"required,gt=0"`
	Currency  string  `json:"currency" binding:"required"`
	Network   string  `json:"network" binding:"required"`
}

func (h *Handler) CreateRechargeOrder(c *gin.Context) {
	userID := c.GetInt64("user_id")

	var req CreateRechargeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请选择币种、网络并输入充值金额"})
		return
	}

	order, _, err := h.service.CreateRechargeOrder(c.Request.Context(), userID, req.AmountUSD, req.Currency, req.Network)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"data": order})
}

type SubmitTxHashRequest struct {
	TxHash string `json:"tx_hash" binding:"required"`
}

func (h *Handler) SubmitTxHash(c *gin.Context) {
	userID := c.GetInt64("user_id")
	orderNo := c.Param("order_no")

	var req SubmitTxHashRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请输入交易哈希"})
		return
	}

	if err := h.service.SubmitTxHash(c.Request.Context(), userID, orderNo, req.TxHash); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "交易哈希已提交，等待确认"})
}

func (h *Handler) ListRechargeOrders(c *gin.Context) {
	userID := c.GetInt64("user_id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	orders, total, err := h.service.ListRechargeOrders(c.Request.Context(), userID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":      orders,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// ===== Admin Endpoints =====

func (h *Handler) AdminListRechargeOrders(c *gin.Context) {
	status := c.Query("status")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	orders, total, err := h.service.AdminListRechargeOrders(c.Request.Context(), status, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":      orders,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

func (h *Handler) AdminConfirmRecharge(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	if err := h.service.AdminConfirmRecharge(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "充值已确认"})
}

func (h *Handler) AdminGetRechargeDetail(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	order := &RechargeOrder{}
	has, err := db.Engine().ID(id).Get(order)
	if err != nil || !has {
		c.JSON(http.StatusNotFound, gin.H{"error": "recharge order not found"})
		return
	}

	deposit := &DepositAddress{}
	hasDeposit, _ := db.Engine().
		Where("source = ?", DepositSourceRecharge).
		Where("recharge_order_id = ?", id).
		Get(deposit)

	hotWallet := ""
	if order.Currency != "" && order.Network != "" {
		hotWallet = hdwallet.GetHotWalletAddress(order.Currency, order.Network)
	}

	result := gin.H{
		"recharge":   order,
		"hot_wallet": hotWallet,
	}
	if hasDeposit {
		result["deposit"] = deposit
	}
	c.JSON(http.StatusOK, gin.H{"data": result})
}

func (h *Handler) AdminListTransactions(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	userIDStr := c.Query("user_id")
	txType := c.Query("type")

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	ctx := c.Request.Context()
	var transactions []*Transaction
	var total int64
	var err error

	if userIDStr != "" {
		userID, _ := strconv.ParseInt(userIDStr, 10, 64)
		transactions, total, err = h.service.AdminListTransactions(ctx, userID, txType, page, pageSize)
	} else {
		transactions, total, err = h.service.AdminAllTransactions(ctx, txType, page, pageSize)
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":      transactions,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

type AdminAdjustBalanceRequest struct {
	UserID int64   `json:"user_id" binding:"required"`
	Amount float64 `json:"amount" binding:"required"`
	Reason string  `json:"reason" binding:"required"`
}

func (h *Handler) AdminAdjustBalance(c *gin.Context) {
	var req AdminAdjustBalanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请填写用户ID、金额和原因"})
		return
	}

	if req.Amount == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "调整金额不能为0"})
		return
	}

	if err := h.service.AdminAdjustBalance(c.Request.Context(), req.UserID, req.Amount, req.Reason); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "余额调整成功"})
}

// ===== Admin HD Wallet Endpoints =====

func (h *Handler) AdminHDOverview(c *gin.Context) {
	overview, err := h.service.AdminGetHDOverview(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": overview})
}

func (h *Handler) AdminListHDAddresses(c *gin.Context) {
	var q AdminDepositQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	addrs, total, err := h.service.AdminListDepositAddresses(c.Request.Context(), q)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":      addrs,
		"total":     total,
		"page":      q.Page,
		"page_size": q.PageSize,
	})
}

func (h *Handler) AdminSweepAddress(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	txHash, err := h.service.AdminSweepAddress(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "归集成功",
		"tx_hash": txHash,
	})
}

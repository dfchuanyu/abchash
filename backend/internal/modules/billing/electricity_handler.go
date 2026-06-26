package billing

import (
	"net/http"
	"strconv"
	"time"

	"cloud-platform/backend/internal/shared/hdwallet"

	"github.com/gin-gonic/gin"
)

// RegisterElectricityRoutes 注册用户端电费路由
func RegisterElectricityRoutes(rg *gin.RouterGroup) {
	rg.GET("/account", handleGetElectricityAccount)
	rg.POST("/recharge", handleCreateRecharge)
	rg.GET("/recharges", handleListRecharges)
	rg.POST("/recharge/:order_no/submit-txhash", handleSubmitElectricityTxHash)
	rg.POST("/recharge/:order_no/regenerate", handleRegeneratePayment)
}

// RegisterElectricityAdminRoutes 注册管理端电费路由
func RegisterElectricityAdminRoutes(rg *gin.RouterGroup) {
	elec := rg.Group("/billing/electricity")
	{
		elec.GET("/recharges", handleAdminListRecharges)
		elec.GET("/recharges/:id", handleAdminGetRechargeDetail)
		elec.PUT("/recharges/:id/confirm", handleAdminConfirmRecharge)
	}
}

// ===== 用户端 =====

func handleGetElectricityAccount(c *gin.Context) {
	userID := c.GetInt64("user_id")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	account, err := GetElectricityBalance(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": account})
}

type createRechargeReq struct {
	Amount         float64 `json:"amount" binding:"required,gt=0"`
	PaymentMethod  string  `json:"payment_method"`
	PaymentNetwork string  `json:"payment_network"`
		CouponID       *int64  `json:"coupon_id"`
}

func handleCreateRecharge(c *gin.Context) {
	userID := c.GetInt64("user_id")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req createRechargeReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请输入有效的充值金额"})
		return
	}

	currency := req.PaymentMethod
	if currency == "" {
		currency = "USDT"
	}
	network := req.PaymentNetwork
	if network == "" {
		network = defaultNetwork
	}

	paymentInfo, err := CreateRechargeOrder(userID, req.Amount, currency, network, req.CouponID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"data": paymentInfo})
}

func handleListRecharges(c *gin.Context) {
	userID := c.GetInt64("user_id")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	list, total, err := ListElectricityRecharges(userID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":      list,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

func handleSubmitElectricityTxHash(c *gin.Context) {
	userID := c.GetInt64("user_id")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	orderNo := c.Param("order_no")

	var req struct {
		TxHash string `json:"tx_hash" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请输入交易哈希"})
		return
	}

	recharge, err := GetElectricityRechargeByOrderNo(orderNo)
	if err != nil || recharge == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "充值记录不存在"})
		return
	}
	if recharge.UserID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "无权操作"})
		return
	}
	if recharge.Status != "pending" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "该充值记录已处理"})
		return
	}
	if err := syncElectricityRechargeExpiredAt(recharge); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if isElectricityRechargeExpired(recharge, time.Now()) {
		if err := markElectricityRechargeExpired(recharge); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": "该充值订单已超时"})
		return
	}

	recharge.TxHash = req.TxHash
	if err := UpdateElectricityRecharge(recharge); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "交易哈希已提交，等待确认"})
}

func handleRegeneratePayment(c *gin.Context) {
	userID := c.GetInt64("user_id")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	orderNo := c.Param("order_no")

	paymentInfo, err := RegenerateRechargePayment(userID, orderNo)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": paymentInfo})
}

// ===== 管理端 =====

func handleAdminListRecharges(c *gin.Context) {
	status := c.Query("status")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	list, total, err := AdminListElectricityRecharges(status, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":      list,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

func handleAdminGetRechargeDetail(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	recharge, err := GetElectricityRechargeByID(id)
	if err != nil || recharge == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}

	deposit := GetDepositAddressByElectricityID(id)

	hotWallet := ""
	if recharge.PaymentMethod != "" && recharge.Network != "" {
		hotWallet = hdwallet.GetHotWalletAddress(recharge.PaymentMethod, recharge.Network)
	}

	c.JSON(http.StatusOK, gin.H{
		"data": gin.H{
			"recharge":    recharge,
			"deposit":     deposit,
			"hot_wallet":  hotWallet,
		},
	})
}

func handleAdminConfirmRecharge(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	if err := ConfirmRechargePayment(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "ok"})
}

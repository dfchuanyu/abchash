package coupon

import (
	"net/http"
	"strconv"

	"cloud-platform/backend/internal/modules/user"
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
	rg.GET("", handleListUserCoupons)        // 我的优惠券列表
	rg.GET("/available", handleAvailableCoupons) // 可领取的优惠券
	rg.POST("/claim", handleClaimCoupon)     // 领取优惠券
	rg.POST("/claim-code", handleClaimByCode) // 通过优惠码领取
	rg.GET("/count", handleCouponCount)      // 各状态数量
	rg.POST("/:id/transfer", handleTransferCoupon) // 转赠优惠券
	rg.POST("/:id/recharge-electricity", handleRechargeElectricity) // 充电费
}

// RegisterAdminRoutes 注册管理端路由
func RegisterAdminRoutes(rg *gin.RouterGroup) {
	rg.GET("", handleAdminListCoupons)
	rg.POST("", handleAdminCreateCoupon)
	rg.PUT("/:id", handleAdminUpdateCoupon)
	rg.DELETE("/:id", handleAdminDeleteCoupon)
	rg.POST("/:id/issue", handleAdminIssueCoupon)
}

// ===== 用户端 Handlers =====

func handleListUserCoupons(c *gin.Context) {
	userID := getUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	status := c.Query("status") // available / used / expired
	coupons, err := GetUserAllCoupons(userID, status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": coupons})
}

func handleAvailableCoupons(c *gin.Context) {
	// 返回当前可领取的优惠券列表
	coupons, err := ListActiveCoupons()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": coupons})
}

func handleClaimCoupon(c *gin.Context) {
	userID := getUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req struct {
		CouponID int64 `json:"coupon_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	uc, err := ClaimCoupon(userID, req.CouponID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": uc})
}

func handleClaimByCode(c *gin.Context) {
	userID := getUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req struct {
		Code string `json:"code" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	uc, err := ClaimCouponByCode(userID, req.Code)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": uc})
}

func handleCouponCount(c *gin.Context) {
	userID := getUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	available, used, expired, err := CountUserCouponsByStatus(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"available": available,
		"used":      used,
		"expired":   expired,
	})
}

// ===== 管理端 Handlers =====

func handleAdminListCoupons(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	coupons, total, err := ListAllCoupons(page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"data":      coupons,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

func handleAdminCreateCoupon(c *gin.Context) {
	var cp Coupon
	if err := c.ShouldBindJSON(&cp); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := CreateCoupon(&cp); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": cp})
}

func handleAdminUpdateCoupon(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	existing, err := GetCouponByID(id)
	if err != nil || existing == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "coupon not found"})
		return
	}

	var cp Coupon
	if err := c.ShouldBindJSON(&cp); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	cp.ID = id

	if err := UpdateCoupon(&cp); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": cp})
}

func handleAdminDeleteCoupon(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	if err := DeleteCoupon(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func handleAdminIssueCoupon(c *gin.Context) {
	couponID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var req struct {
		UserIDs  []int64 `json:"user_ids"`
		AllUsers bool    `json:"all_users"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userIDs := req.UserIDs
	if req.AllUsers {
		ids, err := user.GetAllActiveUserIDs()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get users: " + err.Error()})
			return
		}
		userIDs = ids
	}

	if len(userIDs) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "no users specified"})
		return
	}

	issued, err := IssueCoupon(couponID, userIDs)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "issued",
		"issued":  issued,
		"total":   len(userIDs),
	})
}

func handleTransferCoupon(c *gin.Context) {
	uid := getUserID(c)
	if uid == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var req struct {
		RecipientEmail string `json:"recipient_email" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := TransferCoupon(uid, id, req.RecipientEmail); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "transferred"})
}

func handleRechargeElectricity(c *gin.Context) {
	uid := getUserID(c)
	if uid == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := RechargeElectricity(uid, id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "recharged"})
}

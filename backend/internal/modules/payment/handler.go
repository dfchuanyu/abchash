package payment

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// RegisterRoutes 注册用户端路由（只读）
func RegisterRoutes(rg *gin.RouterGroup) {
	rg.GET("/payment-methods", handleGetPaymentMethods)
}

// RegisterAdminRoutes 注册管理端路由
func RegisterAdminRoutes(rg *gin.RouterGroup) {
	// 支付方式管理
	methods := rg.Group("/payment-methods")
	{
		methods.GET("", handleAdminListPaymentMethods)
		methods.POST("", handleAdminCreatePaymentMethod)
		methods.PUT("/:id", handleAdminUpdatePaymentMethod)
		methods.DELETE("/:id", handleAdminDeletePaymentMethod)
	}

}

// ===== 用户端 =====

func handleGetPaymentMethods(c *gin.Context) {
	options, err := GetAvailablePaymentOptions()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": options})
}

// ===== 管理端：支付方式 =====

func handleAdminListPaymentMethods(c *gin.Context) {
	methods, err := GetAllPaymentMethods()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": methods})
}

func handleAdminCreatePaymentMethod(c *gin.Context) {
	var method PaymentMethod
	if err := c.ShouldBindJSON(&method); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := CreatePaymentMethod(&method); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": method})
}

func handleAdminUpdatePaymentMethod(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var method PaymentMethod
	if err := c.ShouldBindJSON(&method); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	method.ID = id
	if err := UpdatePaymentMethod(&method); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": method})
}

func handleAdminDeletePaymentMethod(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := DeletePaymentMethod(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}


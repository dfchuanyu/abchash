package instalment

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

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

func RegisterRoutes(rg *gin.RouterGroup) {
	rg.GET("/instalments", handleListInstalments)
	rg.GET("/instalment-orders", handleListInstalmentOrders)
	rg.POST("/instalment-orders/:id/pay-all", handlePayAll)
}

func RegisterAdminRoutes(rg *gin.RouterGroup) {
	inst := rg.Group("/instalments")
	{
		inst.GET("", handleAdminListInstalments)
		inst.POST("", handleCreateInstalment)
		inst.PUT("/:id", handleUpdateInstalment)
	}
}

func handleListInstalments(c *gin.Context) {
	list, _ := GetInstalments()
	c.JSON(http.StatusOK, gin.H{"data": list})
}

func handleListInstalmentOrders(c *gin.Context) {
	userID := getUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	list, _ := GetInstalmentOrdersByUserID(userID)
	c.JSON(http.StatusOK, gin.H{"data": list})
}

func handlePayAll(c *gin.Context) {
	userID := getUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := PayAllRemaining(userID, id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "paid in full"})
}

func handleAdminListInstalments(c *gin.Context) {
	list, _ := GetInstalments()
	c.JSON(http.StatusOK, gin.H{"data": list})
}

func handleCreateInstalment(c *gin.Context) {
	var inst Instalment
	if err := c.ShouldBindJSON(&inst); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := CreateInstalment(&inst); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": inst})
}

func handleUpdateInstalment(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	inst, _ := GetInstalmentByID(id)
	if inst == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	if err := c.ShouldBindJSON(inst); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	inst.ID = id
	_ = UpdateInstalment(inst)
	c.JSON(http.StatusOK, gin.H{"data": inst})
}

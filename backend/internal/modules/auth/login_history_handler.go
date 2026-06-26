package auth

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func RegisterLoginHistoryRoutes(rg *gin.RouterGroup) {
	rg.GET("/login-histories", handleGetLoginHistories)
}

func handleGetLoginHistories(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var uid int64
	switch v := userID.(type) {
	case float64:
		uid = int64(v)
	case int64:
		uid = v
	case int:
		uid = int64(v)
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}

	list, total, err := GetLoginHistories(uid, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": list, "total": total})
}

package site_config

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// RegisterRoutes 公开路由（前端读取配置）
func RegisterRoutes(rg *gin.RouterGroup) {
	rg.GET("/:key", handleGetConfig)
}

// RegisterAdminRoutes 管理端路由
func RegisterAdminRoutes(rg *gin.RouterGroup) {
	sc := rg.Group("/site-config")
	{
		sc.GET("", handleListConfigs)
		sc.PUT("/:key", handleSetConfig)
	}
}

func handleGetConfig(c *gin.Context) {
	key := c.Param("key")
	val, err := GetConfig(key)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"key": key, "value": val}})
}

func handleListConfigs(c *gin.Context) {
	configs, err := ListConfigs()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": configs})
}

type setConfigReq struct {
	Value  string `json:"value" binding:"required"`
	Remark string `json:"remark"`
}

func handleSetConfig(c *gin.Context) {
	key := c.Param("key")
	var req setConfigReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := SetConfig(key, req.Value, req.Remark); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "ok"})
}

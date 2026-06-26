package channel

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func RegisterAdminRoutes(rg *gin.RouterGroup) {
	ch := rg.Group("/channels")
	{
		ch.GET("", handleListChannels)
		ch.POST("", handleCreateChannel)
		ch.GET("/users", handleListChannelUsers)
		ch.GET("/orders", handleListChannelOrders)
		ch.GET("/:id", handleGetChannelDetail)
		ch.PUT("/:id", handleUpdateChannel)
		ch.DELETE("/:id", handleDeleteChannel)
		ch.GET("/:id/commissions", handleListCommissions)
	}
}

func handleListChannels(c *gin.Context) {
	list, err := ListChannelsWithStats()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": list})
}

func handleCreateChannel(c *gin.Context) {
	var req struct {
		Name           string  `json:"name" binding:"required"`
		CommissionRate float64 `json:"commission_rate"`
		Remark         string  `json:"remark"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.CommissionRate < 0 || req.CommissionRate > 1 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "佣金比例必须在 0~1 之间"})
		return
	}
	code, err := GenerateChannelCode()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "生成标识码失败"})
		return
	}
	ch := &Channel{
		Name:           req.Name,
		Code:           code,
		CommissionRate: req.CommissionRate,
		Remark:         req.Remark,
		Status:         string(ChannelStatusActive),
	}
	if err := CreateChannel(ch); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": ch})
}

func handleGetChannelDetail(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	ch, err := GetChannelByID(id)
	if err != nil || ch == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "channel not found"})
		return
	}

	userCount, _ := CountChannelUsers(id)
	orderCount, _ := CountChannelOrders(id)
	totalComm, _ := SumChannelCommission(id)

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	users, userTotal, _ := ListChannelUsers(id, page, pageSize)

	// 拼接推广链接
	link := ""
	if c.Request != nil {
		scheme := "https"
		if c.Request.TLS == nil && c.GetHeader("X-Forwarded-Proto") != "https" {
			scheme = "http"
		}
		link = scheme + "://" + c.Request.Host + "?ref=" + ch.Code
	}

	c.JSON(http.StatusOK, gin.H{
		"data": gin.H{
			"channel":         ch,
			"link":            link,
			"user_count":      userCount,
			"order_count":     orderCount,
			"total_commission": totalComm,
			"users":           users,
			"user_total":      userTotal,
			"page":            page,
			"page_size":       pageSize,
		},
	})
}

func handleUpdateChannel(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	existing, err := GetChannelByID(id)
	if err != nil || existing == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "channel not found"})
		return
	}

	var req struct {
		Name           string   `json:"name"`
		CommissionRate *float64 `json:"commission_rate"`
		Status         string   `json:"status"`
		Remark         string   `json:"remark"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Name != "" {
		existing.Name = req.Name
	}
	if req.CommissionRate != nil {
		if *req.CommissionRate < 0 || *req.CommissionRate > 1 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "佣金比例必须在 0~1 之间"})
			return
		}
		existing.CommissionRate = *req.CommissionRate
	}
	if req.Status != "" {
		existing.Status = req.Status
	}
	if req.Remark != "" {
		existing.Remark = req.Remark
	}

	if err := UpdateChannel(existing); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": existing})
}

func handleDeleteChannel(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	userCount, _ := CountChannelUsers(id)
	if userCount > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "该渠道已有绑定用户，不可删除"})
		return
	}
	if err := DeleteChannel(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func handleListCommissions(c *gin.Context) {
	channelID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	list, total, err := ListChannelCommissions(channelID, page, pageSize)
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

// handleListChannelUsers 列出所有渠道绑定的用户（支持渠道筛选）
func handleListChannelUsers(c *gin.Context) {
	channelID, _ := strconv.ParseInt(c.Query("channel_id"), 10, 64)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	list, total, err := ListAllChannelUsers(channelID, page, pageSize)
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

// handleListChannelOrders 列出所有渠道订单/佣金（支持渠道筛选）
func handleListChannelOrders(c *gin.Context) {
	channelID, _ := strconv.ParseInt(c.Query("channel_id"), 10, 64)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	list, total, err := ListAllChannelCommissions(channelID, page, pageSize)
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

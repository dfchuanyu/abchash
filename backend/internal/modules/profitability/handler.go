package profitability

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func RegisterRoutes(r *gin.RouterGroup) {
	service := NewService()
	h := NewHandler(service)

	r.GET("/earnings", h.GetEarnings)
	r.POST("/estimate", h.EstimateProfit)
	r.GET("/network", h.GetNetworkStats)
	r.GET("/network/all", h.GetAllNetworkStats)
	r.GET("/miners", h.ListMiners)
}

func (h *Handler) GetEarnings(c *gin.Context) {
	var query EarningsQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := h.service.GetEarnings(c.Request.Context(), query)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": result})
}

func (h *Handler) EstimateProfit(c *gin.Context) {
	var req ProfitEstimateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请提供有效的参数"})
		return
	}

	result, err := h.service.EstimateProfit(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": result})
}

func (h *Handler) GetNetworkStats(c *gin.Context) {
	coin := c.DefaultQuery("coin", "BTC")
	stats := h.service.GetNetworkStats(c.Request.Context(), coin)
	stats.FillDisplay()
	c.JSON(http.StatusOK, gin.H{"data": stats})
}

func (h *Handler) GetAllNetworkStats(c *gin.Context) {
	all := h.service.GetAllNetworkStats(c.Request.Context())
	for _, s := range all {
		s.FillDisplay()
	}
	c.JSON(http.StatusOK, gin.H{"data": all})
}

func (h *Handler) ListMiners(c *gin.Context) {
	miners, err := h.service.ListMinersForCalculator(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": miners})
}

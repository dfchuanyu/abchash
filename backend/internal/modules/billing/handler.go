package billing

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Handler handles billing requests
type Handler struct {
	service *Service
}

// NewHandler creates a new billing handler
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes registers billing routes
func RegisterRoutes(r *gin.RouterGroup) {
	service := NewService()
	h := NewHandler(service)

	r.GET("", h.ListBills)
	r.GET("/summary", h.GetSummary)
	r.GET("/usage", h.GetUsage)
}

// ListBillsQuery represents list bills query params
type ListBillsQuery struct {
	Page      int    `form:"page,default=1"`
	PageSize  int    `form:"page_size,default=20"`
	Type      string `form:"type"`
	StartDate string `form:"start_date"`
	EndDate   string `form:"end_date"`
}

// ListBills lists user's bills
func (h *Handler) ListBills(c *gin.Context) {
	userID := c.GetInt64("user_id")

	var query ListBillsQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	bills, total, err := h.service.ListByUser(c.Request.Context(), userID, query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"bills":     bills,
		"total":     total,
		"page":      query.Page,
		"page_size": query.PageSize,
	})
}

// GetSummary gets billing summary
func (h *Handler) GetSummary(c *gin.Context) {
	userID := c.GetInt64("user_id")

	summary, err := h.service.GetSummary(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"summary": summary})
}

// GetUsageQuery represents get usage query params
type GetUsageQuery struct {
	StartDate string `form:"start_date"`
	EndDate   string `form:"end_date"`
}

// GetUsage gets usage records
func (h *Handler) GetUsage(c *gin.Context) {
	userID := c.GetInt64("user_id")

	var query GetUsageQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	usage, err := h.service.GetUsage(c.Request.Context(), userID, query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"usage": usage})
}

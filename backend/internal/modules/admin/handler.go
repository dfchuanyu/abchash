package admin

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// Handler handles admin requests
type Handler struct {
	service *Service
}

// NewHandler creates a new admin handler
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes 注册 admin 模块自有路由（管理员管理、仪表盘、个人资料）
// 注意：用户管理、资源管理、任务管理已各自独立到对应模块的 RegisterAdminRoutes
func RegisterRoutes(r *gin.RouterGroup) {
	service := NewService()
	h := NewHandler(service)

	// Admin management (backend admins)
	admins := r.Group("/admins")
	{
		admins.GET("", h.ListAdmins)
		admins.GET("/:id", h.GetAdminByID)
		admins.POST("", h.CreateAdmin)
		admins.PUT("/:id", h.UpdateAdminInfo)
		admins.PUT("/:id/status", h.UpdateAdminStatus)
		admins.PUT("/:id/password", h.ResetAdminPassword)
		admins.DELETE("/:id", h.DeleteAdmin)
	}

	// Current admin profile
	r.GET("/profile", h.GetCurrentAdmin)

	// Dashboard
	r.GET("/dashboard", h.GetDashboard)
}

// ========== 仪表盘 ==========

// GetDashboard gets dashboard stats
func (h *Handler) GetDashboard(c *gin.Context) {
	stats, err := h.service.GetDashboardStats(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"stats": stats})
}

// ========== 管理员管理 ==========

// ListAdminsQuery represents list admins query params
type ListAdminsQuery struct {
	Page     int    `form:"page,default=1"`
	PageSize int    `form:"page_size,default=20"`
	Status   string `form:"status"`
	Search   string `form:"search"`
}

// ListAdmins lists all admins
func (h *Handler) ListAdmins(c *gin.Context) {
	var query ListAdminsQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	admins, total, err := h.service.ListAdmins(c.Request.Context(), query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"admins":    admins,
		"total":     total,
		"page":      query.Page,
		"page_size": query.PageSize,
	})
}

// GetAdminByID gets an admin by ID
func (h *Handler) GetAdminByID(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)

	admin, err := h.service.GetAdminByID(c.Request.Context(), id)
	if err != nil || admin == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "管理员不存在"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"admin": admin})
}

// GetCurrentAdmin gets the current logged-in admin profile
func (h *Handler) GetCurrentAdmin(c *gin.Context) {
	adminID := c.GetInt64("user_id")

	admin, err := h.service.GetAdminByID(c.Request.Context(), adminID)
	if err != nil || admin == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "管理员不存在"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"admin": admin})
}

// CreateAdminRequest represents a create admin request
type CreateAdminRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required,min=8,max=20"`
}

// CreateAdmin creates a new admin
func (h *Handler) CreateAdmin(c *gin.Context) {
	var req CreateAdminRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请填写正确的信息（邮箱、用户名、密码8-20位）"})
		return
	}

	admin, err := h.service.CreateAdmin(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "管理员创建成功",
		"admin":   admin,
	})
}

// UpdateAdminRequest represents an update admin request
type UpdateAdminRequest struct {
	Username string `json:"username,omitempty"`
	Email    string `json:"email,omitempty"`
	Avatar   string `json:"avatar,omitempty"`
}

// UpdateAdminInfo updates an admin's info
func (h *Handler) UpdateAdminInfo(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)

	var req UpdateAdminRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	admin, err := h.service.UpdateAdminInfo(c.Request.Context(), id, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"admin": admin})
}

// UpdateAdminStatusRequest represents an update admin status request
type UpdateAdminStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

// UpdateAdminStatus updates admin status
func (h *Handler) UpdateAdminStatus(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	currentAdminID := c.GetInt64("user_id")

	// Prevent self-disable
	if id == currentAdminID {
		c.JSON(http.StatusBadRequest, gin.H{"error": "不能修改自己的状态"})
		return
	}

	var req UpdateAdminStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.service.UpdateAdminStatus(c.Request.Context(), id, req.Status); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "状态更新成功"})
}

// ResetAdminPasswordRequest represents a reset admin password request
type ResetAdminPasswordRequest struct {
	NewPassword string `json:"new_password" binding:"required,min=8,max=20"`
}

// ResetAdminPassword resets an admin's password
func (h *Handler) ResetAdminPassword(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)

	var req ResetAdminPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "新密码需要8-20位"})
		return
	}

	if err := h.service.ResetAdminPassword(c.Request.Context(), id, req.NewPassword); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "密码重置成功"})
}

// DeleteAdmin deletes an admin
func (h *Handler) DeleteAdmin(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	currentAdminID := c.GetInt64("user_id")

	// Prevent self-delete
	if id == currentAdminID {
		c.JSON(http.StatusBadRequest, gin.H{"error": "不能删除自己的账号"})
		return
	}

	if err := h.service.DeleteAdmin(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "管理员已删除"})
}

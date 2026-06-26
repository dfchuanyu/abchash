package user

import (
	"net/http"
	"strconv"

	redisClient "cloud-platform/backend/internal/shared/redis"

	"github.com/gin-gonic/gin"
)

// Handler handles user requests
type Handler struct {
	service *Service
}

// NewHandler creates a new user handler
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes registers user routes
func RegisterRoutes(r *gin.RouterGroup) {
	service := NewService()
	h := NewHandler(service)

	r.GET("/me", h.GetCurrentUser)
	r.PUT("/me", h.UpdateCurrentUser)
	r.PUT("/me/password", h.ChangePassword)
	r.PUT("/me/fund-password", h.SetFundPassword)
	r.PUT("/me/email", h.ChangeEmail)
	r.PUT("/me/phone", h.ChangePhone)
	r.POST("/me/avatar", h.UploadAvatar)
}

// GetCurrentUser returns the current authenticated user
func (h *Handler) GetCurrentUser(c *gin.Context) {
	userID := c.GetInt64("user_id")

	user, err := h.service.GetByID(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"user":              user,
		"has_fund_password": user.HasFundPassword(),
	})
}

// UpdateUserRequest represents an update user request
type UpdateUserRequest struct {
	Username string `json:"username,omitempty"`
	Phone    string `json:"phone,omitempty"`
	Avatar   string `json:"avatar,omitempty"`
}

// UpdateCurrentUser updates the current user
func (h *Handler) UpdateCurrentUser(c *gin.Context) {
	userID := c.GetInt64("user_id")

	var req UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := h.service.Update(c.Request.Context(), userID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"user": user})
}

// ChangePasswordRequest represents a change password request
type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=6"`
}

// ChangePassword changes the user's password
func (h *Handler) ChangePassword(c *gin.Context) {
	userID := c.GetInt64("user_id")

	var req ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.service.ChangePassword(c.Request.Context(), userID, req.OldPassword, req.NewPassword); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "password changed successfully"})
}

// SetFundPasswordRequest represents a set/change fund password request
type SetFundPasswordRequest struct {
	OldPassword string `json:"old_password"`
	NewPassword string `json:"new_password" binding:"required,min=6"`
}

// SetFundPassword sets or changes the fund password
func (h *Handler) SetFundPassword(c *gin.Context) {
	userID := c.GetInt64("user_id")

	var req SetFundPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.service.SetFundPassword(c.Request.Context(), userID, req.OldPassword, req.NewPassword); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "资金密码设置成功"})
}

// ChangeEmailRequest represents a change email request
type ChangeEmailRequest struct {
	NewEmail string `json:"new_email" binding:"required,email"`
	Code     string `json:"code" binding:"required"`
}

// ChangeEmail changes the user's email
func (h *Handler) ChangeEmail(c *gin.Context) {
	userID := c.GetInt64("user_id")

	var req ChangeEmailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	codeKey := "verify_code:" + req.NewEmail
	storedCode, err := redisClient.Get(c.Request.Context(), codeKey)
	if err != nil || storedCode != req.Code {
		c.JSON(http.StatusBadRequest, gin.H{"error": "验证码错误或已过期"})
		return
	}
	_ = redisClient.Del(c.Request.Context(), codeKey)

	if err := h.service.ChangeEmail(c.Request.Context(), userID, req.NewEmail); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "邮箱更改成功"})
}

// ChangePhoneRequest represents a change phone request
type ChangePhoneRequest struct {
	Phone string `json:"phone" binding:"required"`
}

// ChangePhone binds or changes the user's phone
func (h *Handler) ChangePhone(c *gin.Context) {
	userID := c.GetInt64("user_id")

	var req ChangePhoneRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.service.ChangePhone(c.Request.Context(), userID, req.Phone); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "手机号绑定成功"})
}

// UploadAvatar handles avatar file upload
func (h *Handler) UploadAvatar(c *gin.Context) {
	userID := c.GetInt64("user_id")

	file, header, err := c.Request.FormFile("avatar")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请选择头像文件"})
		return
	}
	defer file.Close()

	avatarURL, err := h.service.UploadAvatar(c.Request.Context(), userID, file, header)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"avatar": avatarURL})
}

// GetUserByID returns a user by ID (for internal use)
func (h *Handler) GetUserByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	user, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"user": user})
}

// ===== 后台管理 Handlers =====

// RegisterAdminRoutes 注册后台管理路由
func RegisterAdminRoutes(r *gin.RouterGroup) {
	service := NewService()
	h := NewHandler(service)

	r.GET("", h.AdminListUsers)           // GET    /admin/users
	r.GET("/:id", h.AdminGetUser)         // GET    /admin/users/:id
	r.PUT("/:id", h.AdminUpdateUser)      // PUT    /admin/users/:id
	r.PUT("/:id/status", h.AdminUpdateUserStatus) // PUT /admin/users/:id/status
}

// AdminListUsersQuery represents admin list users query params
type AdminListUsersQuery struct {
	Page     int    `form:"page,default=1"`
	PageSize int    `form:"page_size,default=20"`
	Status   string `form:"status"`
	Search   string `form:"search"`
}

// AdminListUsers 管理端列表（查看所有用户）
func (h *Handler) AdminListUsers(c *gin.Context) {
	var query AdminListUsersQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	users, total, err := h.service.AdminList(c.Request.Context(), query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"users":     users,
		"total":     total,
		"page":      query.Page,
		"page_size": query.PageSize,
	})
}

// AdminGetUser 管理端获取用户详情
func (h *Handler) AdminGetUser(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的 ID"})
		return
	}

	user, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil || user == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"user": user})
}

// AdminUpdateUserRequest represents an admin update user request
type AdminUpdateUserRequest struct {
	Username string  `json:"username,omitempty"`
	Email    string  `json:"email,omitempty"`
	Balance  float64 `json:"balance,omitempty"`
}

// AdminUpdateUser 管理端编辑用户
func (h *Handler) AdminUpdateUser(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的 ID"})
		return
	}

	var req AdminUpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := h.service.AdminUpdate(c.Request.Context(), id, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"user": user})
}

// AdminUpdateUserStatusRequest represents an update user status request
type AdminUpdateUserStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

// AdminUpdateUserStatus 管理端更新用户状态
func (h *Handler) AdminUpdateUserStatus(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的 ID"})
		return
	}

	var req AdminUpdateUserStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.service.AdminUpdateStatus(c.Request.Context(), id, req.Status); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "状态更新成功"})
}

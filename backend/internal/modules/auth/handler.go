package auth

import (
	"cloud-platform/backend/internal/modules/channel"
	"net/http"
	"strings"

	"cloud-platform/backend/internal/modules/coupon"
	"cloud-platform/backend/internal/shared/turnstile"
	"github.com/gin-gonic/gin"
)

// Handler handles authentication requests
type Handler struct {
	service *Service
}

// NewHandler creates a new auth handler
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes registers public auth routes (no JWT required)
func RegisterRoutes(r *gin.RouterGroup) {
	service := NewService()
	h := NewHandler(service)

	r.POST("/login", h.Login)
	r.POST("/register", h.Register)
	r.POST("/send-code", h.SendCode)
	r.POST("/forgot-password", h.ForgotPassword)
	r.POST("/reset-password", h.ResetPassword)
}

// RegisterProtectedAuthRoutes registers auth routes that require JWT
func RegisterProtectedAuthRoutes(r *gin.RouterGroup) {
	service := NewService()
	h := NewHandler(service)

	r.POST("/auth/logout", h.Logout)
	r.POST("/auth/refresh", h.RefreshToken)
}

// LoginRequest represents a login request
// 仅支持邮箱登录
type LoginRequest struct {
	Email          string `json:"email" binding:"required,email"`
	Password       string `json:"password" binding:"required,min=6"`
	TurnstileToken string `json:"turnstile_token"`
}

// RegisterRequest represents a registration request
// 前端注册流程：邮箱 + 验证码 + 密码，用户名从邮箱自动生成
type RegisterRequest struct {
	Email          string `json:"email" binding:"required,email"`
	Code           string `json:"code" binding:"required"`
	Password       string `json:"password" binding:"required,min=8,max=20"`
	TurnstileToken string `json:"turnstile_token"`
	Ref            string `json:"ref"`
}

// SendCodeRequest represents a send verification code request
type SendCodeRequest struct {
	Email string `json:"email" binding:"required,email"`
}

// ResetPasswordRequest represents a reset password request
type ResetPasswordRequest struct {
	Email       string `json:"email" binding:"required,email"`
	Code        string `json:"code" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=8,max=20"`
}

// Login handles user login
func (h *Handler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请输入有效的邮箱和密码"})
		return
	}

	if ok, err := turnstile.Verify(req.TurnstileToken); err != nil || !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "human verification failed"})
		return
	}

	token, u, err := h.service.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	go RecordLoginHistory(u.ID, c.ClientIP(), c.Request.UserAgent())

	c.JSON(http.StatusOK, gin.H{
		"token": token,
		"user":  u,
	})
}

// Register handles user registration
func (h *Handler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请填写正确的注册信息（邮箱、验证码、密码8-20位）"})
		return
	}

	if ok, err := turnstile.Verify(req.TurnstileToken); err != nil || !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "human verification failed"})
		return
	}

	user, err := h.service.Register(c.Request.Context(), req.Email, req.Code, req.Password)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 自动发放新用户优惠券
	coupon.IssueCouponsOnRegister(user.ID)
	channel.BindUserToChannel(user.ID, req.Ref)

	c.JSON(http.StatusCreated, gin.H{
		"message": "注册成功",
		"user":    user,
	})
}

// SendCode handles sending verification code to email
func (h *Handler) SendCode(c *gin.Context) {
	var req SendCodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请输入有效的邮箱地址"})
		return
	}

	if err := h.service.SendVerificationCode(c.Request.Context(), req.Email); err != nil {
		c.JSON(http.StatusTooManyRequests, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "验证码已发送",
	})
}

// RefreshToken issues a new token and invalidates the old one
func (h *Handler) RefreshToken(c *gin.Context) {
	tokenString := extractToken(c)
	if tokenString == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "missing token"})
		return
	}

	newToken, err := h.service.RefreshToken(c.Request.Context(), tokenString)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token":   newToken,
		"message": "token 已刷新",
	})
}

// Logout invalidates the current token
func (h *Handler) Logout(c *gin.Context) {
	tokenString := extractToken(c)
	if tokenString == "" {
		c.JSON(http.StatusOK, gin.H{"message": "已登出"})
		return
	}

	if err := h.service.Logout(c.Request.Context(), tokenString); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "登出失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "已登出"})
}

func extractToken(c *gin.Context) string {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		return ""
	}
	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || parts[0] != "Bearer" {
		return ""
	}
	return parts[1]
}

// ForgotPassword handles forgot password request - sends verification code
func (h *Handler) ForgotPassword(c *gin.Context) {
	var req SendCodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请输入有效的邮箱地址"})
		return
	}

	if err := h.service.ForgotPassword(c.Request.Context(), req.Email); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "验证码已发送到您的邮箱",
	})
}

// ResetPassword handles password reset with verification code
func (h *Handler) ResetPassword(c *gin.Context) {
	var req ResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请填写正确的信息（邮箱、验证码、新密码8-20位）"})
		return
	}

	if err := h.service.ResetPassword(c.Request.Context(), req.Email, req.Code, req.NewPassword); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "密码重置成功",
	})
}

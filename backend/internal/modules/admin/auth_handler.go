package admin

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// AdminLoginRequest represents admin login request
type AdminLoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

// AdminRegisterRequest represents admin registration request
type AdminRegisterRequest struct {
	Email      string `json:"email" binding:"required,email"`
	Password   string `json:"password" binding:"required,min=8,max=20"`
	InviteCode string `json:"invite_code" binding:"required"`
}

// RegisterAuthRoutes registers admin auth routes (public, no JWT required)
func RegisterAuthRoutes(r *gin.RouterGroup) {
	service := NewService()
	h := NewHandler(service)

	r.POST("/login", h.AdminLogin)
	r.POST("/register", h.AdminRegister)
}

// AdminLogin handles admin login with the admins table
func (h *Handler) AdminLogin(c *gin.Context) {
	var req AdminLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请输入有效的邮箱和密码"})
		return
	}

	token, admin, err := h.service.AdminLogin(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token": token,
		"admin": admin,
	})
}

// AdminRegister handles admin registration with invite code
func (h *Handler) AdminRegister(c *gin.Context) {
	var req AdminRegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请填写正确的注册信息（邮箱、密码8-20位、邀请码）"})
		return
	}

	admin, err := h.service.AdminRegister(c.Request.Context(), req.Email, req.Password, req.InviteCode)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "管理员注册成功",
		"admin":   admin,
	})
}

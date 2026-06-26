package admin

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"time"

	"cloud-platform/backend/internal/shared/config"
	"cloud-platform/backend/internal/shared/db"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"xorm.io/xorm"
)

// Service handles admin business logic
// 只管理 admin 自身的实体（管理员账号、仪表盘统计）
// 用户/资源/任务管理已独立到各自模块的 RegisterAdminRoutes
type Service struct {
	adminRepo *AdminRepository
}

// NewService creates a new admin service
func NewService() *Service {
	return &Service{
		adminRepo: NewAdminRepository(),
	}
}

// ========== 仪表盘 ==========

// MonthPoint is a single month bucket in the revenue trend series.
type MonthPoint struct {
	Month string  `json:"month"` // YYYY-MM
	Value float64 `json:"value"`
}

// DayPoint is a single day bucket in the order statistics series.
type DayPoint struct {
	Date      string `json:"date"` // YYYY-MM-DD
	Completed int64  `json:"completed"`
	Cancelled int64  `json:"cancelled"`
}

// DashboardStats represents dashboard statistics.
// Field names reflect the cloud-mining product (miners/contracts/orders),
// not the legacy generic-cloud schema (resources/GPU/jobs).
type DashboardStats struct {
	TotalUsers      int64        `json:"total_users"`
	ActiveUsers     int64        `json:"active_users"`
	TotalMiners     int64        `json:"total_miners"`
	OnlineMiners    int64        `json:"online_miners"`
	ActiveContracts int64        `json:"active_contracts"`
	PendingOrders   int64        `json:"pending_orders"`
	TotalRevenue    float64      `json:"total_revenue"`
	MonthlyRevenue  float64      `json:"monthly_revenue"`
	RevenueTrend    []MonthPoint `json:"revenue_trend"`
	OrderStats      []DayPoint   `json:"order_stats"`
}

// GetDashboardStats gets dashboard statistics
// 仪表盘统计使用直接 SQL 查询，不依赖其他模块的 Repository
func (s *Service) GetDashboardStats(ctx context.Context) (*DashboardStats, error) {
	stats := &DashboardStats{}
	eng := db.Engine()

	// Users
	eng.SQL("SELECT COUNT(*) FROM users").Get(&stats.TotalUsers)
	eng.SQL("SELECT COUNT(*) FROM users WHERE status = 'active'").Get(&stats.ActiveUsers)

	// Miners (physical farm fleet). "Online" = heartbeat seen in the last 15 minutes,
	// matching the threshold used by detect_offline_miners.
	eng.SQL("SELECT COUNT(*) FROM farm_miner_resources").Get(&stats.TotalMiners)
	eng.SQL("SELECT COUNT(*) FROM farm_miner_resources WHERE heartbeat_time >= NOW() - INTERVAL 15 MINUTE").Get(&stats.OnlineMiners)

	// Contracts & pending orders
	eng.SQL("SELECT COUNT(*) FROM miner_contracts WHERE status = 'active'").Get(&stats.ActiveContracts)
	eng.SQL("SELECT COUNT(*) FROM orders WHERE payment_status IN ('unpaid', 'pending')").Get(&stats.PendingOrders)

	// Revenue (sum of actually-paid order amounts)
	eng.SQL("SELECT COALESCE(SUM(paid_amount), 0) FROM orders WHERE payment_status = 'paid'").Get(&stats.TotalRevenue)
	eng.SQL("SELECT COALESCE(SUM(paid_amount), 0) FROM orders WHERE payment_status = 'paid' AND paid_at >= DATE_FORMAT(NOW(), '%Y-%m-01')").Get(&stats.MonthlyRevenue)

	stats.RevenueTrend = loadRevenueTrend(eng)
	stats.OrderStats = loadOrderStats(eng)

	return stats, nil
}

// loadRevenueTrend returns the last 6 calendar months of paid revenue,
// gap-filled with zeros for months without paid orders.
func loadRevenueTrend(eng *xorm.Engine) []MonthPoint {
	const months = 6
	now := time.Now()
	out := make([]MonthPoint, months)
	keyed := make(map[string]int, months)
	for i := 0; i < months; i++ {
		t := now.AddDate(0, -(months - 1 - i), 0)
		key := t.Format("2006-01")
		out[i] = MonthPoint{Month: key, Value: 0}
		keyed[key] = i
	}

	rows, err := eng.SQL(`
		SELECT DATE_FORMAT(paid_at, '%Y-%m') ym, COALESCE(SUM(paid_amount), 0) total
		FROM orders
		WHERE payment_status = 'paid'
		  AND paid_at >= DATE_FORMAT(NOW() - INTERVAL ? MONTH, '%Y-%m-01')
		GROUP BY ym
	`, months-1).Query()
	if err != nil {
		return out
	}
	for _, r := range rows {
		ym := string(r["ym"])
		if idx, ok := keyed[ym]; ok {
			out[idx].Value, _ = strconv.ParseFloat(string(r["total"]), 64)
		}
	}
	return out
}

// loadOrderStats returns the last 7 days of order outcomes (completed vs cancelled).
func loadOrderStats(eng *xorm.Engine) []DayPoint {
	const days = 7
	now := time.Now()
	out := make([]DayPoint, days)
	keyed := make(map[string]int, days)
	for i := 0; i < days; i++ {
		t := now.AddDate(0, 0, -(days - 1 - i))
		key := t.Format("2006-01-02")
		out[i] = DayPoint{Date: key}
		keyed[key] = i
	}

	rows, err := eng.SQL(`
		SELECT
			DATE_FORMAT(created_at, '%Y-%m-%d') d,
			SUM(payment_status = 'paid')    completed,
			SUM(status = 'cancelled')       cancelled
		FROM orders
		WHERE created_at >= DATE(NOW() - INTERVAL ? DAY)
		GROUP BY d
	`, days-1).Query()
	if err != nil {
		return out
	}
	for _, r := range rows {
		d := string(r["d"])
		if idx, ok := keyed[d]; ok {
			out[idx].Completed, _ = strconv.ParseInt(string(r["completed"]), 10, 64)
			out[idx].Cancelled, _ = strconv.ParseInt(string(r["cancelled"]), 10, 64)
		}
	}
	return out
}

// ========== 管理员管理 ==========

// ListAdmins lists all admins
func (s *Service) ListAdmins(ctx context.Context, query ListAdminsQuery) ([]*Admin, int64, error) {
	return s.adminRepo.List(ctx, query.Page, query.PageSize)
}

// GetAdminByID gets an admin by ID
func (s *Service) GetAdminByID(ctx context.Context, id int64) (*Admin, error) {
	return s.adminRepo.FindByID(ctx, id)
}

// CreateAdmin creates a new admin (by another admin, no invite code needed)
func (s *Service) CreateAdmin(ctx context.Context, req CreateAdminRequest) (*Admin, error) {
	// Check if email already registered
	existing, _ := s.adminRepo.FindByEmail(ctx, req.Email)
	if existing != nil {
		return nil, errors.New("该邮箱已注册")
	}

	// Check if username already exists
	existingByName, _ := s.adminRepo.FindByUsername(ctx, req.Username)
	if existingByName != nil {
		return nil, errors.New("该用户名已存在")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.New("创建失败，请稍后重试")
	}

	admin := &Admin{
		Username:     req.Username,
		Email:        req.Email,
		PasswordHash: string(hashedPassword),
		Status:       string(AdminStatusActive),
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := s.adminRepo.Create(ctx, admin); err != nil {
		return nil, errors.New("创建失败，请稍后重试")
	}

	return admin, nil
}

// UpdateAdminInfo updates admin basic info
func (s *Service) UpdateAdminInfo(ctx context.Context, id int64, req UpdateAdminRequest) (*Admin, error) {
	admin, err := s.adminRepo.FindByID(ctx, id)
	if err != nil || admin == nil {
		return nil, errors.New("管理员不存在")
	}

	if req.Username != "" {
		existing, _ := s.adminRepo.FindByUsername(ctx, req.Username)
		if existing != nil && existing.ID != id {
			return nil, errors.New("该用户名已存在")
		}
		admin.Username = req.Username
	}
	if req.Email != "" {
		existing, _ := s.adminRepo.FindByEmail(ctx, req.Email)
		if existing != nil && existing.ID != id {
			return nil, errors.New("该邮箱已注册")
		}
		admin.Email = req.Email
	}
	if req.Avatar != "" {
		admin.Avatar = req.Avatar
	}

	if err := s.adminRepo.Update(ctx, admin); err != nil {
		return nil, err
	}

	return admin, nil
}

// UpdateAdminStatus updates admin status
func (s *Service) UpdateAdminStatus(ctx context.Context, id int64, status string) error {
	admin, err := s.adminRepo.FindByID(ctx, id)
	if err != nil || admin == nil {
		return errors.New("管理员不存在")
	}

	admin.Status = status
	return s.adminRepo.Update(ctx, admin)
}

// ResetAdminPassword resets an admin's password
func (s *Service) ResetAdminPassword(ctx context.Context, id int64, newPassword string) error {
	admin, err := s.adminRepo.FindByID(ctx, id)
	if err != nil || admin == nil {
		return errors.New("管理员不存在")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return errors.New("密码重置失败")
	}

	return s.adminRepo.UpdatePassword(ctx, id, string(hashedPassword))
}

// DeleteAdmin deletes an admin
func (s *Service) DeleteAdmin(ctx context.Context, id int64) error {
	admin, err := s.adminRepo.FindByID(ctx, id)
	if err != nil || admin == nil {
		return errors.New("管理员不存在")
	}

	return s.adminRepo.Delete(ctx, id)
}

// ========== 管理员认证 ==========

// getAdminInviteCode returns the valid admin invite code
func getAdminInviteCode() string {
	if code := os.Getenv("ADMIN_INVITE_CODE"); code != "" {
		return code
	}

	cfg, err := config.Load()
	if err == nil && cfg.Server.Mode == "debug" {
		return "admin123"
	}

	return "ADMIN_INVITE_2024"
}

// generateAdminUsername extracts username from email address
func generateAdminUsername(email string) string {
	parts := strings.Split(email, "@")
	if len(parts) > 0 && parts[0] != "" {
		return parts[0]
	}
	return fmt.Sprintf("admin_%d", rand.Intn(100000))
}

// generateAdminToken generates a JWT token for an admin user
func (s *Service) generateAdminToken(admin *Admin) (string, error) {
	cfg, err := config.Load()
	if err != nil {
		return "", err
	}

	claims := jwt.MapClaims{
		"user_id":  admin.ID,
		"username": admin.Username,
		"email":    admin.Email,
		"role":     "admin",
		"jti":      uuid.New().String(),
		"exp":      time.Now().Add(time.Duration(cfg.JWT.ExpireHour) * time.Hour).Unix(),
		"iat":      time.Now().Unix(),
		"iss":      cfg.JWT.Issuer,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(cfg.JWT.Secret))
}

// AdminLogin authenticates an admin user from the admins table
func (s *Service) AdminLogin(ctx context.Context, email, password string) (string, *Admin, error) {
	admin, err := s.adminRepo.FindByEmail(ctx, email)
	if err != nil || admin == nil {
		return "", nil, errors.New("该邮箱未注册")
	}

	if admin.Status != string(AdminStatusActive) {
		return "", nil, errors.New("账号已被禁用，请联系超级管理员")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(password)); err != nil {
		return "", nil, errors.New("密码错误")
	}

	token, err := s.generateAdminToken(admin)
	if err != nil {
		return "", nil, errors.New("登录失败，请稍后重试")
	}

	return token, admin, nil
}

// AdminRegister creates a new admin user in the admins table with invite code verification
func (s *Service) AdminRegister(ctx context.Context, email, password, inviteCode string) (*Admin, error) {
	validCode := getAdminInviteCode()
	if inviteCode != validCode {
		return nil, errors.New("邀请码无效")
	}

	existing, _ := s.adminRepo.FindByEmail(ctx, email)
	if existing != nil {
		return nil, errors.New("该邮箱已注册")
	}

	username := generateAdminUsername(email)
	existingAdmin, _ := s.adminRepo.FindByUsername(ctx, username)
	if existingAdmin != nil {
		username = fmt.Sprintf("%s_%d", username, rand.Intn(10000))
	}

	if len(password) < 8 {
		return nil, errors.New("密码长度至少8位")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.New("注册失败，请稍后重试")
	}

	admin := &Admin{
		Username:     username,
		Email:        email,
		PasswordHash: string(hashedPassword),
		Status:       string(AdminStatusActive),
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := s.adminRepo.Create(ctx, admin); err != nil {
		return nil, errors.New("注册失败，请稍后重试")
	}

	return admin, nil
}

package auth

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"strings"
	"time"

	"cloud-platform/backend/internal/modules/user"
	"cloud-platform/backend/internal/shared/config"
	"cloud-platform/backend/internal/shared/mailer"
	redisClient "cloud-platform/backend/internal/shared/redis"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

const (
	verificationCodePrefix = "verify_code:"
	verificationCodeExpiry = 5 * time.Minute
	sendCodeCooldownPrefix = "send_cooldown:"
	sendCodeCooldown       = 60 * time.Second
	tokenBlacklistPrefix   = "token_blacklist:"
)

// Service handles authentication logic
type Service struct {
	userRepo *user.Repository
}

// NewService creates a new auth service
func NewService() *Service {
	return &Service{
		userRepo: user.NewRepository(),
	}
}

// isDevMode checks if the server is running in debug/development mode
func isDevMode() bool {
	cfg, err := config.Load()
	if err != nil {
		return false
	}
	return cfg.Server.Mode == "debug"
}

// SendVerificationCode generates and stores a verification code in Redis
func (s *Service) SendVerificationCode(ctx context.Context, email string) error {
	// 开发环境：固定验证码 123456，跳过冷却时间和邮件发送
	if isDevMode() {
		codeKey := verificationCodePrefix + email
		_ = redisClient.Set(ctx, codeKey, "123456", verificationCodeExpiry)
		fmt.Printf("[DEV] 验证码 - 邮箱: %s, 验证码: 123456 (开发模式固定)\n", email)
		return nil
	}

	// 检查发送冷却时间，防止频繁发送
	cooldownKey := sendCodeCooldownPrefix + email
	exists, _ := redisClient.Exists(ctx, cooldownKey)
	if exists > 0 {
		return errors.New("验证码已发送，请60秒后重试")
	}

	// 生成 6 位随机验证码
	code := fmt.Sprintf("%06d", rand.Intn(1000000))

	// 存储验证码到 Redis，5 分钟有效
	codeKey := verificationCodePrefix + email
	if err := redisClient.Set(ctx, codeKey, code, verificationCodeExpiry); err != nil {
		return errors.New("发送验证码失败，请稍后重试")
	}

	// 设置发送冷却时间，60 秒内不允许重复发送
	_ = redisClient.Set(ctx, cooldownKey, "1", sendCodeCooldown)

	subject, body := mailer.VerificationCodeEmail(code)
	mailer.SendAsync(email, subject, body)

	return nil
}

// verifyCode checks if the provided code matches the stored code in Redis
func (s *Service) verifyCode(ctx context.Context, email, code string) error {
	// 开发环境：直接接受 123456
	if isDevMode() && code == "123456" {
		// 清理 Redis 中的验证码（如果有）
		codeKey := verificationCodePrefix + email
		_ = redisClient.Del(ctx, codeKey)
		return nil
	}

	codeKey := verificationCodePrefix + email
	storedCode, err := redisClient.Get(ctx, codeKey)
	if err != nil {
		return errors.New("验证码已过期或不存在，请重新获取")
	}

	if storedCode != code {
		return errors.New("验证码错误")
	}

	// 验证成功后删除验证码，防止重复使用
	_ = redisClient.Del(ctx, codeKey)

	return nil
}

// Login authenticates a user by email and returns a JWT token
func (s *Service) Login(ctx context.Context, email, password string) (string, *user.User, error) {
	u, err := s.userRepo.FindByEmail(ctx, email)
	if err != nil || u == nil {
		return "", nil, errors.New("该邮箱未注册")
	}

	// 检查账号状态
	if u.Status != string(user.UserStatusActive) {
		return "", nil, errors.New("账号已被禁用，请联系管理员")
	}

	// 校验密码
	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
		return "", nil, errors.New("密码错误")
	}

	// 生成 JWT token
	token, err := s.generateToken(u)
	if err != nil {
		return "", nil, errors.New("登录失败，请稍后重试")
	}

	return token, u, nil
}

// Register creates a new user with email verification
func (s *Service) Register(ctx context.Context, email, code, password string) (*user.User, error) {
	// 验证邮箱验证码
	if err := s.verifyCode(ctx, email, code); err != nil {
		return nil, err
	}

	// 检查邮箱是否已注册
	existing, _ := s.userRepo.FindByEmail(ctx, email)
	if existing != nil {
		return nil, errors.New("该邮箱已注册")
	}

	// 从邮箱生成用户名（@ 符号前的部分）
	username := generateUsernameFromEmail(email)

	// 如果用户名已存在，追加随机后缀
	existingUser, _ := s.userRepo.FindByUsername(ctx, username)
	if existingUser != nil {
		username = fmt.Sprintf("%s_%d", username, rand.Intn(10000))
	}

	// 密码强度校验
	if len(password) < 8 {
		return nil, errors.New("密码长度至少8位")
	}

	// 加密密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.New("注册失败，请稍后重试")
	}

	u := &user.User{
		UID:          generateUID(),
		Username:     username,
		Email:        email,
		PasswordHash: string(hashedPassword),
		Status:       string(user.UserStatusActive),
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := s.userRepo.Create(ctx, u); err != nil {
		errMsg := err.Error()
		if strings.Contains(errMsg, "duplicate key") || strings.Contains(errMsg, "Duplicate entry") || strings.Contains(errMsg, "unique") {
			if strings.Contains(errMsg, "email") {
				return nil, errors.New("该邮箱已注册")
			}
			if strings.Contains(errMsg, "username") {
				return nil, errors.New("用户名已被占用，请重试")
			}
			return nil, errors.New("注册信息冲突，请修改后重试")
		}
		return nil, fmt.Errorf("注册失败: %v", err)
	}

	subj, body := mailer.WelcomeEmail(u.Username)
	mailer.SendAsync(email, subj, body)

	return u, nil
}

// ForgotPassword sends a verification code for password reset
func (s *Service) ForgotPassword(ctx context.Context, email string) error {
	u, err := s.userRepo.FindByEmail(ctx, email)
	if err != nil || u == nil {
		return errors.New("该邮箱未注册")
	}

	if isDevMode() {
		codeKey := verificationCodePrefix + email
		_ = redisClient.Set(ctx, codeKey, "123456", verificationCodeExpiry)
		fmt.Printf("[DEV] 重置密码验证码 - 邮箱: %s, 验证码: 123456\n", email)
		return nil
	}

	cooldownKey := sendCodeCooldownPrefix + email
	exists, _ := redisClient.Exists(ctx, cooldownKey)
	if exists > 0 {
		return errors.New("验证码已发送，请60秒后重试")
	}

	code := fmt.Sprintf("%06d", rand.Intn(1000000))
	codeKey := verificationCodePrefix + email
	if err := redisClient.Set(ctx, codeKey, code, verificationCodeExpiry); err != nil {
		return errors.New("发送验证码失败，请稍后重试")
	}
	_ = redisClient.Set(ctx, cooldownKey, "1", sendCodeCooldown)

	subject, body := mailer.PasswordResetEmail(code)
	mailer.SendAsync(email, subject, body)

	return nil
}

// ResetPassword resets user password with email verification code
func (s *Service) ResetPassword(ctx context.Context, email, code, newPassword string) error {
	// 验证邮箱验证码
	if err := s.verifyCode(ctx, email, code); err != nil {
		return err
	}

	// 查找用户
	u, err := s.userRepo.FindByEmail(ctx, email)
	if err != nil || u == nil {
		return errors.New("该邮箱未注册")
	}

	// 密码强度校验
	if len(newPassword) < 8 {
		return errors.New("密码长度至少8位")
	}

	// 加密新密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return errors.New("重置密码失败，请稍后重试")
	}

	// 更新密码
	if err := s.userRepo.UpdatePassword(ctx, u.ID, string(hashedPassword)); err != nil {
		return errors.New("重置密码失败，请稍后重试")
	}

	return nil
}

// generateUID generates a 16-digit unique identifier (format: XXXX XXXX XXXX XXXX)
func generateUID() string {
	digits := make([]byte, 16)
	for i := range digits {
		digits[i] = byte('0' + rand.Intn(10))
	}
	return fmt.Sprintf("%s %s %s %s",
		string(digits[0:4]), string(digits[4:8]), string(digits[8:12]), string(digits[12:16]))
}

// generateUsernameFromEmail extracts username from email address
func generateUsernameFromEmail(email string) string {
	parts := strings.Split(email, "@")
	if len(parts) > 0 && parts[0] != "" {
		return parts[0]
	}
	return fmt.Sprintf("user_%d", rand.Intn(100000))
}

// Logout invalidates a JWT token by adding its JTI to a Redis blacklist
func (s *Service) Logout(ctx context.Context, tokenString string) error {
	cfg, err := config.Load()
	if err != nil {
		return errors.New("登出失败")
	}

	claims := jwt.MapClaims{}
	_, err = jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(cfg.JWT.Secret), nil
	})
	if err != nil {
		return nil
	}

	jti, _ := claims["jti"].(string)
	if jti == "" {
		return nil
	}

	exp, _ := claims["exp"].(float64)
	remaining := time.Until(time.Unix(int64(exp), 0))
	if remaining <= 0 {
		return nil
	}

	return redisClient.Set(ctx, tokenBlacklistPrefix+jti, "1", remaining)
}

// RefreshToken validates the current token and issues a new one
func (s *Service) RefreshToken(ctx context.Context, tokenString string) (string, error) {
	cfg, err := config.Load()
	if err != nil {
		return "", errors.New("刷新失败")
	}

	claims := jwt.MapClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(cfg.JWT.Secret), nil
	})
	if err != nil || !token.Valid {
		return "", errors.New("token 无效或已过期")
	}

	userIDFloat, _ := claims["user_id"].(float64)
	userID := int64(userIDFloat)
	if userID == 0 {
		return "", errors.New("token 无效")
	}

	u, err := s.userRepo.FindByID(ctx, userID)
	if err != nil || u == nil {
		return "", errors.New("用户不存在")
	}
	if u.Status != string(user.UserStatusActive) {
		return "", errors.New("账号已被禁用")
	}

	if jti, _ := claims["jti"].(string); jti != "" {
		if exp, _ := claims["exp"].(float64); exp > 0 {
			remaining := time.Until(time.Unix(int64(exp), 0))
			if remaining > 0 {
				_ = redisClient.Set(ctx, tokenBlacklistPrefix+jti, "1", remaining)
			}
		}
	}

	return s.generateToken(u)
}

// IsTokenBlacklisted checks if a token's JTI is in the blacklist
func IsTokenBlacklisted(ctx context.Context, jti string) bool {
	if jti == "" {
		return false
	}
	n, _ := redisClient.Exists(ctx, tokenBlacklistPrefix+jti)
	return n > 0
}

// generateToken generates a JWT token for a user with a unique JTI
func (s *Service) generateToken(u *user.User) (string, error) {
	cfg, err := config.Load()
	if err != nil {
		return "", err
	}

	claims := jwt.MapClaims{
		"user_id":  u.ID,
		"username": u.Username,
		"email":    u.Email,
		"role":     "user",
		"jti":      uuid.New().String(),
		"exp":      time.Now().Add(time.Duration(cfg.JWT.ExpireHour) * time.Hour).Unix(),
		"iat":      time.Now().Unix(),
		"iss":      cfg.JWT.Issuer,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(cfg.JWT.Secret))
}

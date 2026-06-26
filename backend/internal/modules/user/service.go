package user

import (
	"context"
	"errors"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"

	"cloud-platform/backend/internal/shared/storage"

	"golang.org/x/crypto/bcrypt"
)

// Service handles user business logic
type Service struct {
	repo *Repository
}

// NewService creates a new user service
func NewService() *Service {
	return &Service{
		repo: NewRepository(),
	}
}

// GetByID gets a user by ID
func (s *Service) GetByID(ctx context.Context, id int64) (*User, error) {
	return s.repo.FindByID(ctx, id)
}

// GetByEmail gets a user by email
func (s *Service) GetByEmail(ctx context.Context, email string) (*User, error) {
	return s.repo.FindByEmail(ctx, email)
}

// Update updates a user
func (s *Service) Update(ctx context.Context, id int64, req UpdateUserRequest) (*User, error) {
	user, err := s.repo.FindByID(ctx, id)
	if err != nil || user == nil {
		return nil, errors.New("user not found")
	}

	if req.Username != "" {
		user.Username = req.Username
	}
	if req.Phone != "" {
		user.Phone = req.Phone
	}
	if req.Avatar != "" {
		user.Avatar = req.Avatar
	}

	if err := s.repo.Update(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

// ChangePassword changes user password
func (s *Service) ChangePassword(ctx context.Context, id int64, oldPassword, newPassword string) error {
	user, err := s.repo.FindByID(ctx, id)
	if err != nil || user == nil {
		return errors.New("user not found")
	}

	// Verify old password
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(oldPassword)); err != nil {
		return errors.New("incorrect old password")
	}

	// Hash new password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user.PasswordHash = string(hashedPassword)
	return s.repo.Update(ctx, user)
}

// SetFundPassword sets or changes the fund password
func (s *Service) SetFundPassword(ctx context.Context, id int64, oldPassword, newPassword string) error {
	user, err := s.repo.FindByID(ctx, id)
	if err != nil || user == nil {
		return errors.New("user not found")
	}

	if user.FundPasswordHash != "" {
		if oldPassword == "" {
			return errors.New("请输入旧资金密码")
		}
		if err := bcrypt.CompareHashAndPassword([]byte(user.FundPasswordHash), []byte(oldPassword)); err != nil {
			return errors.New("旧资金密码错误")
		}
	}

	if len(newPassword) < 6 {
		return errors.New("资金密码长度至少6位")
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user.FundPasswordHash = string(hashed)
	return s.repo.Update(ctx, user)
}

// ChangeEmail changes user email with verification code
func (s *Service) ChangeEmail(ctx context.Context, id int64, newEmail string) error {
	user, err := s.repo.FindByID(ctx, id)
	if err != nil || user == nil {
		return errors.New("user not found")
	}

	existing, _ := s.repo.FindByEmail(ctx, newEmail)
	if existing != nil {
		return errors.New("该邮箱已被使用")
	}

	user.Email = newEmail
	return s.repo.Update(ctx, user)
}

// ChangePhone binds or changes user phone number
func (s *Service) ChangePhone(ctx context.Context, id int64, phone string) error {
	user, err := s.repo.FindByID(ctx, id)
	if err != nil || user == nil {
		return errors.New("user not found")
	}

	user.Phone = phone
	return s.repo.Update(ctx, user)
}

// UploadAvatar uploads avatar to S3 and updates user record
func (s *Service) UploadAvatar(ctx context.Context, id int64, file multipart.File, header *multipart.FileHeader) (string, error) {
	user, err := s.repo.FindByID(ctx, id)
	if err != nil || user == nil {
		return "", errors.New("user not found")
	}

	ext := strings.ToLower(filepath.Ext(header.Filename))
	allowed := map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".gif": true, ".webp": true}
	if !allowed[ext] {
		return "", errors.New("不支持的图片格式，请上传 jpg/png/gif/webp")
	}

	if header.Size > 5*1024*1024 {
		return "", errors.New("图片大小不能超过 5MB")
	}

	contentTypeMap := map[string]string{
		".jpg": "image/jpeg", ".jpeg": "image/jpeg",
		".png": "image/png", ".gif": "image/gif", ".webp": "image/webp",
	}
	contentType := contentTypeMap[ext]
	if contentType == "" {
		buf := make([]byte, 512)
		n, _ := file.Read(buf)
		contentType = http.DetectContentType(buf[:n])
		if _, err := file.Seek(0, 0); err != nil {
			return "", errors.New("读取文件失败")
		}
	}

	key := storage.GenerateAvatarKey(id, ext)
	avatarURL, err := storage.Upload(ctx, key, file, contentType)
	if err != nil {
		return "", errors.New("上传头像失败")
	}

	user.Avatar = avatarURL
	if err := s.repo.Update(ctx, user); err != nil {
		return "", err
	}

	return avatarURL, nil
}

// List lists users with pagination
func (s *Service) List(ctx context.Context, page, pageSize int) ([]*User, int64, error) {
	return s.repo.List(ctx, page, pageSize)
}

// UpdateBalance updates user balance
func (s *Service) UpdateBalance(ctx context.Context, id int64, amount float64) error {
	return s.repo.UpdateBalance(ctx, id, amount)
}

// ===== 管理端专用方法 =====

// AdminList 管理端列出所有用户（支持搜索和状态过滤）
func (s *Service) AdminList(ctx context.Context, query AdminListUsersQuery) ([]*User, int64, error) {
	return s.repo.AdminList(ctx, query)
}

// AdminUpdate 管理端编辑用户信息
func (s *Service) AdminUpdate(ctx context.Context, id int64, req AdminUpdateUserRequest) (*User, error) {
	u, err := s.repo.FindByID(ctx, id)
	if err != nil || u == nil {
		return nil, errors.New("用户不存在")
	}

	if req.Username != "" {
		u.Username = req.Username
	}
	if req.Email != "" {
		u.Email = req.Email
	}

	if err := s.repo.Update(ctx, u); err != nil {
		return nil, err
	}

	return u, nil
}

// AdminUpdateStatus 管理端更新用户状态
func (s *Service) AdminUpdateStatus(ctx context.Context, id int64, status string) error {
	u, err := s.repo.FindByID(ctx, id)
	if err != nil || u == nil {
		return errors.New("用户不存在")
	}

	u.Status = status
	return s.repo.Update(ctx, u)
}

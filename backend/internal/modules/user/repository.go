package user

import (
	"context"

	"cloud-platform/backend/internal/shared/db"
)

// Repository handles user data access
type Repository struct{}

// NewRepository creates a new user repository
func NewRepository() *Repository {
	return &Repository{}
}

// Create creates a new user
func (r *Repository) Create(ctx context.Context, user *User) error {
	_, err := db.Engine().Insert(user)
	return err
}

// FindByID finds a user by ID
func (r *Repository) FindByID(ctx context.Context, id int64) (*User, error) {
	user := &User{}
	has, err := db.Engine().ID(id).Get(user)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, nil
	}
	return user, nil
}

// FindByEmail finds a user by email
func (r *Repository) FindByEmail(ctx context.Context, email string) (*User, error) {
	user := &User{}
	has, err := db.Engine().Where("email = ?", email).Get(user)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, nil
	}
	return user, nil
}

// FindByUsername finds a user by username
func (r *Repository) FindByUsername(ctx context.Context, username string) (*User, error) {
	user := &User{}
	has, err := db.Engine().Where("username = ?", username).Get(user)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, nil
	}
	return user, nil
}

// Update updates a user
func (r *Repository) Update(ctx context.Context, user *User) error {
	_, err := db.Engine().ID(user.ID).Update(user)
	return err
}

// Delete deletes a user
func (r *Repository) Delete(ctx context.Context, id int64) error {
	_, err := db.Engine().ID(id).Delete(&User{})
	return err
}

// List lists users with pagination
func (r *Repository) List(ctx context.Context, page, pageSize int) ([]*User, int64, error) {
	users := make([]*User, 0)
	total, err := db.Engine().
		Limit(pageSize, (page-1)*pageSize).
		FindAndCount(&users)
	if err != nil {
		return nil, 0, err
	}
	return users, total, nil
}

// UpdatePassword updates user password
func (r *Repository) UpdatePassword(ctx context.Context, id int64, passwordHash string) error {
	_, err := db.Engine().Exec("UPDATE users SET password_hash = ?, updated_at = NOW() WHERE id = ?", passwordHash, id)
	return err
}

// UpdateBalance updates user balance
func (r *Repository) UpdateBalance(ctx context.Context, id int64, amount float64) error {
	_, err := db.Engine().Exec("UPDATE users SET balance = balance + ? WHERE id = ?", amount, id)
	return err
}

// GetByID finds a user by ID (package-level helper)
func GetByID(id int64) (*User, error) {
	u := &User{}
	has, err := db.Engine().ID(id).Get(u)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, nil
	}
	return u, nil
}

// GetByOAuth finds a user by OAuth provider and ID
func GetByOAuth(provider, oauthID string) (*User, error) {
	u := &User{}
	has, err := db.Engine().Where("oauth_provider = ? AND oauth_id = ?", provider, oauthID).Get(u)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, nil
	}
	return u, nil
}

// GetByEmail finds a user by email (package-level helper)
func GetByEmail(email string) (*User, error) {
	u := &User{}
	has, err := db.Engine().Where("email = ?", email).Get(u)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, nil
	}
	return u, nil
}

// GetAllActiveUserIDs 获取所有活跃用户的 ID 列表
func GetAllActiveUserIDs() ([]int64, error) {
	var ids []int64
	err := db.Engine().Table("users").Where("status = ?", "active").Cols("id").Find(&ids)
	return ids, err
}

// AdminList 管理端列出所有用户（支持搜索和状态过滤）
func (r *Repository) AdminList(ctx context.Context, query AdminListUsersQuery) ([]*User, int64, error) {
	if query.Page <= 0 {
		query.Page = 1
	}
	if query.PageSize <= 0 {
		query.PageSize = 20
	}

	users := make([]*User, 0)
	session := db.Engine().NewSession()
	defer session.Close()

	if query.Status != "" {
		session = session.Where("status = ?", query.Status)
	}
	if query.Search != "" {
		session = session.Where("username LIKE ? OR email LIKE ?", "%"+query.Search+"%", "%"+query.Search+"%")
	}

	total, err := session.
		Desc("created_at").
		Limit(query.PageSize, (query.Page-1)*query.PageSize).
		FindAndCount(&users)
	if err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

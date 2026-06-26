package admin

import (
	"context"

	"cloud-platform/backend/internal/shared/db"
)

// AdminRepository handles admin data access
type AdminRepository struct{}

// NewAdminRepository creates a new admin repository
func NewAdminRepository() *AdminRepository {
	return &AdminRepository{}
}

// Create creates a new admin
func (r *AdminRepository) Create(ctx context.Context, admin *Admin) error {
	_, err := db.Engine().Insert(admin)
	return err
}

// FindByID finds an admin by ID
func (r *AdminRepository) FindByID(ctx context.Context, id int64) (*Admin, error) {
	admin := &Admin{}
	has, err := db.Engine().ID(id).Get(admin)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, nil
	}
	return admin, nil
}

// FindByEmail finds an admin by email
func (r *AdminRepository) FindByEmail(ctx context.Context, email string) (*Admin, error) {
	admin := &Admin{}
	has, err := db.Engine().Where("email = ?", email).Get(admin)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, nil
	}
	return admin, nil
}

// FindByUsername finds an admin by username
func (r *AdminRepository) FindByUsername(ctx context.Context, username string) (*Admin, error) {
	admin := &Admin{}
	has, err := db.Engine().Where("username = ?", username).Get(admin)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, nil
	}
	return admin, nil
}

// Update updates an admin
func (r *AdminRepository) Update(ctx context.Context, admin *Admin) error {
	_, err := db.Engine().ID(admin.ID).Update(admin)
	return err
}

// UpdatePassword updates admin password
func (r *AdminRepository) UpdatePassword(ctx context.Context, id int64, passwordHash string) error {
	_, err := db.Engine().Exec("UPDATE admins SET password_hash = ?, updated_at = NOW() WHERE id = ?", passwordHash, id)
	return err
}

// List lists admins with pagination
func (r *AdminRepository) List(ctx context.Context, page, pageSize int) ([]*Admin, int64, error) {
	admins := make([]*Admin, 0)
	total, err := db.Engine().
		Limit(pageSize, (page-1)*pageSize).
		Desc("created_at").
		FindAndCount(&admins)
	if err != nil {
		return nil, 0, err
	}
	return admins, total, nil
}

// Delete deletes an admin
func (r *AdminRepository) Delete(ctx context.Context, id int64) error {
	_, err := db.Engine().ID(id).Delete(&Admin{})
	return err
}

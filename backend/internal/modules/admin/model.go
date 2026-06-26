package admin

import (
	"time"
)

// Admin represents a backend admin user
// 后台管理员表，与前台用户分离
type Admin struct {
	ID           int64     `json:"id" xorm:"'id' pk autoincr"`
	Username     string    `json:"username" xorm:"varchar(50) notnull unique"`
	Email        string    `json:"email" xorm:"varchar(100) notnull unique"`
	PasswordHash string    `json:"-" xorm:"varchar(255) notnull"`
	Avatar       string    `json:"avatar,omitempty" xorm:"varchar(255)"`
	Status       string    `json:"status" xorm:"varchar(20) notnull default 'active'"`
	CreatedAt    time.Time `json:"created_at" xorm:"created"`
	UpdatedAt    time.Time `json:"updated_at" xorm:"updated"`
}

// TableName returns the table name
func (Admin) TableName() string {
	return "admins"
}

// AdminStatus represents admin status
type AdminStatus string

const (
	AdminStatusActive    AdminStatus = "active"
	AdminStatusInactive  AdminStatus = "inactive"
	AdminStatusSuspended AdminStatus = "suspended"
)

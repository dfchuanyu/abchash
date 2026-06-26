package user

import (
	"time"
)

// User represents a frontend user in the system
// 前台用户表，与后台管理员分离
type User struct {
	ID               int64     `json:"id" xorm:"'id' pk autoincr"`
	UID              string    `json:"uid" xorm:"'uid' varchar(20) unique"`
	Username         string    `json:"username" xorm:"varchar(50) notnull unique"`
	Email            string    `json:"email" xorm:"varchar(100) notnull unique"`
	PasswordHash     string    `json:"-" xorm:"varchar(255) notnull"`
	FundPasswordHash string    `json:"-" xorm:"varchar(255)"`
	Phone            string    `json:"phone,omitempty" xorm:"varchar(20)"`
	Avatar           string    `json:"avatar,omitempty" xorm:"varchar(255)"`
	Status           string    `json:"status" xorm:"varchar(20) notnull default 'active'"`
	Balance          float64   `json:"balance" xorm:"decimal(20,2) notnull default 0"`
	OAuthProvider    string    `json:"oauth_provider,omitempty" xorm:"varchar(20)"` // google, x, ""
	OAuthID          string    `json:"oauth_id,omitempty" xorm:"'oauth_id' varchar(200)"`
	CreatedAt        time.Time `json:"created_at" xorm:"created"`
	UpdatedAt        time.Time `json:"updated_at" xorm:"updated"`
}

// HasFundPassword returns whether the user has set a fund password
func (u *User) HasFundPassword() bool {
	return u.FundPasswordHash != ""
}

// TableName returns the table name
func (User) TableName() string {
	return "users"
}

// UserStatus represents user status
type UserStatus string

const (
	UserStatusActive    UserStatus = "active"
	UserStatusInactive  UserStatus = "inactive"
	UserStatusSuspended UserStatus = "suspended"
)

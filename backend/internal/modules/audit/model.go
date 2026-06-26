package audit

import (
	"time"
)

// Log represents an audit log entry
type Log struct {
	ID         int64     `json:"id" xorm:"'id' pk autoincr"`
	UserID     *int64    `json:"user_id,omitempty" xorm:"index"`
	Action     string    `json:"action" xorm:"varchar(50) notnull index"`
	Resource   string    `json:"resource" xorm:"varchar(50) notnull"`
	ResourceID int64     `json:"resource_id,omitempty"`
	OldValue   string    `json:"old_value,omitempty" xorm:"text"`
	NewValue   string    `json:"new_value,omitempty" xorm:"text"`
	IPAddress  string    `json:"ip_address" xorm:"varchar(45)"`
	UserAgent  string    `json:"user_agent" xorm:"varchar(255)"`
	Status     string    `json:"status" xorm:"varchar(20) notnull default 'success'"`
	Message    string    `json:"message,omitempty" xorm:"text"`
	CreatedAt  time.Time `json:"created_at" xorm:"created index"`
}

// TableName returns the table name
func (Log) TableName() string {
	return "audit_logs"
}

// Action constants
const (
	ActionCreate = "create"
	ActionUpdate = "update"
	ActionDelete = "delete"
	ActionLogin  = "login"
	ActionLogout = "logout"
	ActionStart  = "start"
	ActionStop   = "stop"
)

// Resource constants
const (
	ResourceUser     = "user"
	ResourceJob      = "job"
	ResourceResource = "resource"
	ResourceWallet   = "wallet"
	ResourceBilling  = "billing"
)

// Status constants
const (
	StatusSuccess = "success"
	StatusFailure = "failure"
)

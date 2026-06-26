package kyc

import "time"

// ===== KYC 状态 =====

type KYCStatus string

const (
	KYCStatusPending  KYCStatus = "pending"
	KYCStatusApproved KYCStatus = "approved"
	KYCStatusRejected KYCStatus = "rejected"
)

// KYCRequest 用户 KYC 申请
type KYCRequest struct {
	ID         int64      `json:"id" xorm:"'id' pk autoincr"`
	UserID     int64      `json:"user_id" xorm:"'user_id' notnull index"`
	Level      int        `json:"level" xorm:"notnull default 1"`
	FullName   string     `json:"full_name" xorm:"varchar(100) notnull"`
	Country    string     `json:"country" xorm:"varchar(100) notnull"`
	IDType     string     `json:"id_type" xorm:"varchar(50) notnull"`
	IDNumber   string     `json:"id_number" xorm:"varchar(100) notnull"`
	IDFrontURL string     `json:"id_front_url" xorm:"varchar(500) notnull"`
	IDBackURL  string     `json:"id_back_url" xorm:"varchar(500)"`
	SelfieURL  string     `json:"selfie_url" xorm:"varchar(500) notnull"`
	Address    string     `json:"address" xorm:"varchar(200)"`
	Status     string     `json:"status" xorm:"varchar(20) notnull default 'pending' index"`
	AdminID    *int64     `json:"admin_id" xorm:"'admin_id'"`
	AdminRemark string    `json:"admin_remark" xorm:"varchar(500)"`
	ReviewedAt *time.Time `json:"reviewed_at"`
	CreatedAt  time.Time  `json:"created_at" xorm:"created"`
	UpdatedAt  time.Time  `json:"updated_at" xorm:"updated"`
}

func (KYCRequest) TableName() string { return "kyc_requests" }

// ===== API 请求结构 =====

type SubmitKYCReq struct {
	FullName   string `json:"full_name" binding:"required"`
	Country    string `json:"country" binding:"required"`
	IDType     string `json:"id_type" binding:"required"`
	IDNumber   string `json:"id_number" binding:"required"`
	IDFrontURL string `json:"id_front_url" binding:"required"`
	IDBackURL  string `json:"id_back_url"`
	SelfieURL  string `json:"selfie_url" binding:"required"`
	Address    string `json:"address"`
}

type ReviewKYCReq struct {
	Status string `json:"status" binding:"required"` // approved / rejected
	Remark string `json:"remark"`
}

// ===== 管理端响应结构 =====

type AdminKYCItem struct {
	*KYCRequest
	UserEmail string `json:"user_email"`
	Username  string `json:"username"`
}

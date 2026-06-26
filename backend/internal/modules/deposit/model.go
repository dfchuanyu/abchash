package deposit

import "time"

// ===== 退还申请状态 =====

type RefundStatus string

const (
	RefundStatusPending   RefundStatus = "pending"
	RefundStatusApproved  RefundStatus = "approved"
	RefundStatusRejected  RefundStatus = "rejected"
	RefundStatusCompleted RefundStatus = "completed"
)

// DepositRefundRequest 押金退还申请
type DepositRefundRequest struct {
	ID            int64      `json:"id" xorm:"'id' pk autoincr"`
	RequestNo     string     `json:"request_no" xorm:"varchar(64) notnull unique index"`
	UserID        int64      `json:"user_id" xorm:"'user_id' notnull index"`
	Amount        float64    `json:"amount" xorm:"decimal(14,2) notnull"`
	Chain         string     `json:"chain" xorm:"varchar(50) notnull"`
	WalletAddress string     `json:"wallet_address" xorm:"varchar(200) notnull"`
	Status        string     `json:"status" xorm:"varchar(20) notnull default 'pending' index"`
	AdminID       *int64     `json:"admin_id" xorm:"'admin_id'"`
	AdminRemark   string     `json:"admin_remark" xorm:"varchar(500)"`
	ReviewedAt    *time.Time `json:"reviewed_at"`
	CompletedAt   *time.Time `json:"completed_at"`
	CreatedAt     time.Time  `json:"created_at" xorm:"created"`
	UpdatedAt     time.Time  `json:"updated_at" xorm:"updated"`
}

func (DepositRefundRequest) TableName() string { return "deposit_refund_requests" }

// ===== API 请求/响应结构 =====

type SubmitRefundReq struct {
	Chain         string `json:"chain" binding:"required"`
	WalletAddress string `json:"wallet_address" binding:"required"`
}

type ReviewRefundReq struct {
	Status string `json:"status" binding:"required"` // approved / rejected
	Remark string `json:"remark"`
}

type DepositBalanceResp struct {
	TotalDeposit    float64 `json:"total_deposit"`
	RefundedAmount  float64 `json:"refunded_amount"`
	PendingAmount   float64 `json:"pending_amount"`
	AvailableAmount float64 `json:"available_amount"`
}

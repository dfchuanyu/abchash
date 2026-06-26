package deposit

import (
	"cloud-platform/backend/internal/shared/db"
)

// GetTotalDepositByUserID 从 miner_contracts 聚合计算用户的总押金
func GetTotalDepositByUserID(userID int64) (float64, error) {
	type result struct {
		Total float64 `xorm:"total"`
	}
	var r result
	_, err := db.Engine().
		SQL("SELECT COALESCE(SUM(deposit_amount * quantity), 0) AS total FROM miner_contracts WHERE user_id = ? AND status IN ('active', 'pending', 'suspended')", userID).
		Get(&r)
	if err != nil {
		return 0, err
	}
	return r.Total, nil
}

// GetRefundedAmountByUserID 获取已完成退还的总金额
func GetRefundedAmountByUserID(userID int64) (float64, error) {
	type result struct {
		Total float64 `xorm:"total"`
	}
	var r result
	_, err := db.Engine().
		SQL("SELECT COALESCE(SUM(amount), 0) AS total FROM deposit_refund_requests WHERE user_id = ? AND status IN ('approved', 'completed')", userID).
		Get(&r)
	if err != nil {
		return 0, err
	}
	return r.Total, nil
}

// GetPendingAmountByUserID 获取待审核退还的总金额
func GetPendingAmountByUserID(userID int64) (float64, error) {
	type result struct {
		Total float64 `xorm:"total"`
	}
	var r result
	_, err := db.Engine().
		SQL("SELECT COALESCE(SUM(amount), 0) AS total FROM deposit_refund_requests WHERE user_id = ? AND status = 'pending'", userID).
		Get(&r)
	if err != nil {
		return 0, err
	}
	return r.Total, nil
}

// CreateRefundRequest 创建退还申请
func CreateRefundRequest(req *DepositRefundRequest) error {
	_, err := db.Engine().Insert(req)
	return err
}

// GetRefundRequestByID 获取退还申请详情
func GetRefundRequestByID(id int64) (*DepositRefundRequest, error) {
	req := &DepositRefundRequest{}
	has, err := db.Engine().ID(id).Get(req)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, nil
	}
	return req, nil
}

// ListRefundsByUserID 获取用户的退还申请列表
func ListRefundsByUserID(userID int64) ([]*DepositRefundRequest, error) {
	var list []*DepositRefundRequest
	err := db.Engine().Where("user_id = ?", userID).Desc("created_at").Find(&list)
	return list, err
}

// AdminListRefundRequests 管理端列表（支持筛选和分页）
func AdminListRefundRequests(status string, page, pageSize int) ([]*DepositRefundRequest, int64, error) {
	var list []*DepositRefundRequest
	session := db.Engine().NewSession()
	defer session.Close()

	if status != "" {
		session = session.Where("status = ?", status)
	}

	total, err := session.Desc("created_at").
		Limit(pageSize, (page-1)*pageSize).
		FindAndCount(&list)
	if err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// UpdateRefundRequest 更新退还申请
func UpdateRefundRequest(req *DepositRefundRequest) error {
	_, err := db.Engine().ID(req.ID).AllCols().Update(req)
	return err
}

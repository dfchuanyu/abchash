package deposit

import (
	"errors"
	"fmt"
	"time"
)

// GetDepositBalance 获取用户押金余额信息
func GetDepositBalance(userID int64) (*DepositBalanceResp, error) {
	totalDeposit, err := GetTotalDepositByUserID(userID)
	if err != nil {
		return nil, err
	}

	refundedAmount, err := GetRefundedAmountByUserID(userID)
	if err != nil {
		return nil, err
	}

	pendingAmount, err := GetPendingAmountByUserID(userID)
	if err != nil {
		return nil, err
	}

	available := totalDeposit - refundedAmount - pendingAmount
	if available < 0 {
		available = 0
	}

	return &DepositBalanceResp{
		TotalDeposit:    totalDeposit,
		RefundedAmount:  refundedAmount,
		PendingAmount:   pendingAmount,
		AvailableAmount: available,
	}, nil
}

// SubmitRefundRequest 提交退还申请
func SubmitRefundRequest(userID int64, chain, walletAddress string) (*DepositRefundRequest, error) {
	balance, err := GetDepositBalance(userID)
	if err != nil {
		return nil, err
	}

	if balance.AvailableAmount <= 0 {
		return nil, errors.New("no available deposit to refund")
	}

	requestNo := fmt.Sprintf("DR%d%d", time.Now().UnixNano()/1000000, userID)

	req := &DepositRefundRequest{
		RequestNo:     requestNo,
		UserID:        userID,
		Amount:        balance.AvailableAmount,
		Chain:         chain,
		WalletAddress: walletAddress,
		Status:        string(RefundStatusPending),
	}

	if err := CreateRefundRequest(req); err != nil {
		return nil, err
	}

	return req, nil
}

// AdminReviewRefund 管理端审核退还申请
func AdminReviewRefund(id int64, status string, adminID int64, remark string) error {
	req, err := GetRefundRequestByID(id)
	if err != nil {
		return err
	}
	if req == nil {
		return errors.New("refund request not found")
	}
	if req.Status != string(RefundStatusPending) {
		return errors.New("refund request already processed")
	}

	if status != string(RefundStatusApproved) && status != string(RefundStatusRejected) {
		return errors.New("invalid status, must be approved or rejected")
	}

	now := time.Now()
	req.Status = status
	req.AdminID = &adminID
	req.AdminRemark = remark
	req.ReviewedAt = &now

	if status == string(RefundStatusApproved) {
		req.CompletedAt = &now
	}

	return UpdateRefundRequest(req)
}

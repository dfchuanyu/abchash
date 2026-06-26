package coupon

import (
	"fmt"
	"time"

	"cloud-platform/backend/internal/shared/db"
)

// ClaimCoupon 用户领取优惠券
func ClaimCoupon(userID int64, couponID int64) (*UserCoupon, error) {
	coupon, err := GetCouponByID(couponID)
	if err != nil {
		return nil, err
	}
	if coupon == nil {
		return nil, fmt.Errorf("coupon not found")
	}
	if coupon.Status != string(CouponStatusActive) {
		return nil, fmt.Errorf("coupon is not available")
	}

	// 检查有效期
	now := time.Now()
	if now.Before(coupon.StartDate) || now.After(coupon.EndDate) {
		return nil, fmt.Errorf("coupon is not in valid period")
	}

	// 发放规则校验
	if err := validateIssueRule(userID, coupon); err != nil {
		return nil, err
	}

	// 检查总量
	if coupon.TotalCount > 0 && coupon.ClaimedCount >= coupon.TotalCount {
		return nil, fmt.Errorf("coupon is fully claimed")
	}

	// 检查用户限领
	claimed, err := CountUserCouponForCoupon(userID, couponID)
	if err != nil {
		return nil, err
	}
	if int(claimed) >= coupon.PerUserLimit {
		return nil, fmt.Errorf("you have reached the claim limit for this coupon")
	}

	return issueCouponToUser(userID, coupon)
}

// validateIssueRule checks whether the user qualifies for the coupon based on issue rules.
func validateIssueRule(userID int64, c *Coupon) error {
	switch c.IssueRule {
	case "new_user":
		// 注册N天内可领
		type userRow struct{ CreatedAt time.Time }
		var u userRow
		has, _ := db.Engine().Table("users").Where("id = ?", userID).Get(&u)
		if !has {
			return fmt.Errorf("user not found")
		}
		days := c.IssueValue
		if days <= 0 {
			days = 7 // default 7 days
		}
		if time.Since(u.CreatedAt) > time.Duration(days)*24*time.Hour {
			return fmt.Errorf("此优惠券仅限注册%d天内新用户领取", days)
		}
	case "first_order":
		count, _ := GetUserOrderCount(userID)
		if count > 0 {
			return fmt.Errorf("此优惠券仅限首单用户领取")
		}
	}
	return nil
}

// issueCouponToUser creates a user coupon and increments the claim count.
func issueCouponToUser(userID int64, coupon *Coupon) (*UserCoupon, error) {
	uc := &UserCoupon{
		UserID:    userID,
		CouponID:  coupon.ID,
		Status:    string(UserCouponAvailable),
		ExpiredAt: coupon.EndDate,
	}
	if err := CreateUserCoupon(uc); err != nil {
		return nil, err
	}
	coupon.ClaimedCount++
	_ = UpdateCoupon(coupon)
	return uc, nil
}

// ClaimCouponByCode 通过优惠码领取
func ClaimCouponByCode(userID int64, code string) (*UserCoupon, error) {
	coupon, err := GetCouponByCode(code)
	if err != nil {
		return nil, err
	}
	if coupon == nil {
		return nil, fmt.Errorf("invalid coupon code")
	}
	return ClaimCoupon(userID, coupon.ID)
}

// UseCoupon 使用优惠券（下单时调用）
func UseCoupon(userCouponID int64, orderID int64) error {
	uc, err := GetUserCouponByID(userCouponID)
	if err != nil {
		return err
	}
	if uc == nil {
		return fmt.Errorf("user coupon not found")
	}
	if uc.Status != string(UserCouponAvailable) {
		return fmt.Errorf("coupon is not available")
	}

	// 检查过期
	if time.Now().After(uc.ExpiredAt) {
		uc.Status = string(UserCouponExpired)
		_ = UpdateUserCoupon(uc)
		return fmt.Errorf("coupon has expired")
	}

	now := time.Now()
	uc.Status = string(UserCouponUsed)
	uc.OrderID = &orderID
	uc.UsedAt = &now
	if err := UpdateUserCoupon(uc); err != nil {
		return err
	}

	// 更新优惠券使用数量
	coupon, err := GetCouponByID(uc.CouponID)
	if err == nil && coupon != nil {
		coupon.UsedCount++
		_ = UpdateCoupon(coupon)
	}

	return nil
}

// ReturnCoupon 退还优惠券（取消订单时调用）
func ReturnCoupon(userCouponID int64) error {
	uc, err := GetUserCouponByID(userCouponID)
	if err != nil {
		return err
	}
	if uc == nil {
		return fmt.Errorf("user coupon not found")
	}
	if uc.Status != string(UserCouponUsed) {
		return nil
	}

	uc.Status = string(UserCouponAvailable)
	uc.OrderID = nil
	uc.UsedAt = nil
	if err := UpdateUserCoupon(uc); err != nil {
		return err
	}

	cp, err := GetCouponByID(uc.CouponID)
	if err == nil && cp != nil && cp.UsedCount > 0 {
		cp.UsedCount--
		_ = UpdateCoupon(cp)
	}
	return nil
}

// IssueCoupon 管理员向指定用户发放优惠券（跳过规则校验），返回成功发放数量
func IssueCoupon(couponID int64, userIDs []int64) (int, error) {
	cp, err := GetCouponByID(couponID)
	if err != nil {
		return 0, err
	}
	if cp == nil {
		return 0, fmt.Errorf("coupon not found")
	}
	if cp.Status != string(CouponStatusActive) {
		return 0, fmt.Errorf("coupon is not active")
	}

	issued := 0
	for _, uid := range userIDs {
		if cp.TotalCount > 0 && cp.ClaimedCount >= cp.TotalCount {
			break
		}

		claimed, err := CountUserCouponForCoupon(uid, couponID)
		if err != nil {
			continue
		}
		if cp.PerUserLimit > 0 && int(claimed) >= cp.PerUserLimit {
			continue
		}

		if _, err := issueCouponToUser(uid, cp); err != nil {
			continue
		}
		issued++
	}

	if issued > 0 {
		_ = UpdateCoupon(cp)
	}
	return issued, nil
}

// IssueCouponsOnRegister auto-issues matching coupons when a user registers.
func IssueCouponsOnRegister(userID int64) {
	coupons, err := ListAutoIssueCoupons()
	if err != nil {
		return
	}
	for _, cp := range coupons {
		if err := validateIssueRule(userID, cp); err != nil {
			continue
		}
		// Check per-user limit
		claimed, _ := CountUserCouponForCoupon(userID, cp.ID)
		if cp.PerUserLimit > 0 && int(claimed) >= cp.PerUserLimit {
			continue
		}
		// Check total limit
		if cp.TotalCount > 0 && cp.ClaimedCount >= cp.TotalCount {
			continue
		}
		_, _ = issueCouponToUser(userID, cp)
	}
}

// GetUserAvailableCoupons 获取用户可用优惠券列表
func GetUserAvailableCoupons(userID int64) ([]*UserCouponDetail, error) {
	return GetUserCouponsByUserIDWithCoupon(userID, string(UserCouponAvailable))
}

// GetUserAllCoupons 获取用户所有优惠券
func GetUserAllCoupons(userID int64, status string) ([]*UserCouponDetail, error) {
	return GetUserCouponsByUserIDWithCoupon(userID, status)
}

// ExpireOverdueCoupons 过期处理（可定时调用）
func ExpireOverdueCoupons() error {
	ucs, err := GetExpiredAvailableCoupons()
	if err != nil {
		return err
	}

	for _, uc := range ucs {
		uc.Status = string(UserCouponExpired)
		_ = UpdateUserCoupon(uc)
	}
	return nil
}

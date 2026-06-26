package coupon

import (
	"time"

	"cloud-platform/backend/internal/shared/db"
)

// ===== Coupon Repository =====

func CreateCoupon(c *Coupon) error {
	_, err := db.Engine().Insert(c)
	return err
}

func GetCouponByID(id int64) (*Coupon, error) {
	c := &Coupon{}
	has, err := db.Engine().ID(id).Get(c)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, nil
	}
	return c, nil
}

func GetCouponByCode(code string) (*Coupon, error) {
	c := &Coupon{}
	has, err := db.Engine().Where("code = ?", code).Get(c)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, nil
	}
	return c, nil
}

func ListActiveCoupons() ([]*Coupon, error) {
	var coupons []*Coupon
	err := db.Engine().Where("status = ?", string(CouponStatusActive)).OrderBy("sort_order ASC, created_at DESC").Find(&coupons)
	return coupons, err
}

func ListAllCoupons(page, pageSize int) ([]*Coupon, int64, error) {
	var coupons []*Coupon
	total, err := db.Engine().OrderBy("created_at DESC").Limit(pageSize, (page-1)*pageSize).FindAndCount(&coupons)
	return coupons, total, err
}

func UpdateCoupon(c *Coupon) error {
	_, err := db.Engine().ID(c.ID).Update(c)
	return err
}

func DeleteCoupon(id int64) error {
	_, err := db.Engine().ID(id).Delete(&Coupon{})
	return err
}

// ===== UserCoupon Repository =====

func CreateUserCoupon(uc *UserCoupon) error {
	_, err := db.Engine().Insert(uc)
	return err
}

func GetUserCouponByID(id int64) (*UserCoupon, error) {
	uc := &UserCoupon{}
	has, err := db.Engine().ID(id).Get(uc)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, nil
	}
	return uc, nil
}

func GetUserCouponsByUserID(userID int64, status string) ([]*UserCoupon, error) {
	var ucs []*UserCoupon
	session := db.Engine().Where("user_id = ?", userID)
	if status != "" {
		session = session.And("status = ?", status)
	}
	err := session.OrderBy("created_at DESC").Find(&ucs)
	return ucs, err
}

func GetUserCouponsByUserIDWithCoupon(userID int64, status string) ([]*UserCouponDetail, error) {
	ucs, err := GetUserCouponsByUserID(userID, status)
	if err != nil {
		return nil, err
	}

	var details []*UserCouponDetail
	for _, uc := range ucs {
		coupon, err := GetCouponByID(uc.CouponID)
		if err != nil {
			continue
		}
		details = append(details, &UserCouponDetail{
			UserCoupon: *uc,
			Coupon:     coupon,
		})
	}
	return details, nil
}

func CountUserCouponsByStatus(userID int64) (available int64, used int64, expired int64, err error) {
	available, err = db.Engine().Where("user_id = ? AND status = ?", userID, string(UserCouponAvailable)).Count(&UserCoupon{})
	if err != nil {
		return
	}
	used, err = db.Engine().Where("user_id = ? AND status = ?", userID, string(UserCouponUsed)).Count(&UserCoupon{})
	if err != nil {
		return
	}
	expired, err = db.Engine().Where("user_id = ? AND status = ?", userID, string(UserCouponExpired)).Count(&UserCoupon{})
	return
}

// CountUserCouponForCoupon 统计用户已领取某优惠券的数量
func CountUserCouponForCoupon(userID int64, couponID int64) (int64, error) {
	return db.Engine().Where("user_id = ? AND coupon_id = ?", userID, couponID).Count(&UserCoupon{})
}

func UpdateUserCoupon(uc *UserCoupon) error {
	_, err := db.Engine().ID(uc.ID).Update(uc)
	return err
}

// GetExpiredAvailableCoupons 查询所有已过期但状态仍为 available 的用户优惠券
func GetExpiredAvailableCoupons() ([]*UserCoupon, error) {
	var ucs []*UserCoupon
	err := db.Engine().Where("status = ? AND expired_at < ?", string(UserCouponAvailable), time.Now()).Find(&ucs)
	return ucs, err
}

// ListAutoIssueCoupons 查询所有开启了自动发放且处于有效期内的优惠券模板
func ListAutoIssueCoupons() ([]*Coupon, error) {
	var coupons []*Coupon
	now := time.Now()
	err := db.Engine().
		Where("auto_issue = 1 AND status = ? AND start_date <= ? AND end_date >= ?", string(CouponStatusActive), now, now).
		Find(&coupons)
	return coupons, err
}

// GetUserOrderCount 查询用户已完成订单数
func GetUserOrderCount(userID int64) (int64, error) {
	return db.Engine().Table("orders").Where("user_id = ? AND status != 'cancelled'", userID).Count()
}

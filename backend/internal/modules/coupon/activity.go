package coupon

import (
	"fmt"
	"time"

	"cloud-platform/backend/internal/shared/db"
)

type ActivityCoupon struct {
	ID         int64      `json:"id" xorm:"'id' pk autoincr"`
	Name       string     `json:"name" xorm:"varchar(100) notnull"`
	Code       string     `json:"code" xorm:"varchar(50) unique"`
	Amount     float64    `json:"amount" xorm:"decimal(10,2) notnull"`
	Stock      int        `json:"stock" xorm:"notnull default 0"`
	Category   string     `json:"category" xorm:"varchar(30) default 'order_coupon'"` // order_coupon, gift_coupon
	ProductIDs string     `json:"product_ids" xorm:"'product_ids' text"`              // JSON
	ExpireDays int        `json:"expire_days" xorm:"default 30"`
	Status     string     `json:"status" xorm:"varchar(20) default 'running'"` // running, finished
	DueTime    *time.Time `json:"due_time"`
	CreatedAt  time.Time  `json:"created_at" xorm:"created"`
	UpdatedAt  time.Time  `json:"updated_at" xorm:"updated"`
}

func (ActivityCoupon) TableName() string { return "activity_coupons" }

type CouponEvent struct {
	ID           int64     `json:"id" xorm:"'id' pk autoincr"`
	UserCouponID int64     `json:"user_coupon_id" xorm:"'user_coupon_id' notnull index"`
	FromUserID   int64     `json:"from_user_id" xorm:"'from_user_id' notnull"`
	ToUserID     int64     `json:"to_user_id" xorm:"'to_user_id' notnull"`
	EventType    string    `json:"event_type" xorm:"varchar(20)"` // transfer, recharge
	CreatedAt    time.Time `json:"created_at" xorm:"created"`
}

func (CouponEvent) TableName() string { return "coupon_events" }

// Repository

func CreateActivityCoupon(a *ActivityCoupon) error {
	_, err := db.Engine().Insert(a)
	return err
}

func GetActivityCoupons(status string) ([]*ActivityCoupon, error) {
	var list []*ActivityCoupon
	sess := db.Engine().NewSession()
	defer sess.Close()
	if status != "" {
		sess = sess.Where("status = ?", status)
	}
	return list, sess.OrderBy("created_at DESC").Find(&list)
}

func GetActivityCouponByCode(code string) (*ActivityCoupon, error) {
	a := &ActivityCoupon{}
	has, err := db.Engine().Where("code = ?", code).Get(a)
	if err != nil || !has {
		return nil, err
	}
	return a, nil
}

func UpdateActivityCoupon(a *ActivityCoupon) error {
	_, err := db.Engine().ID(a.ID).AllCols().Update(a)
	return err
}

func CreateCouponEvent(e *CouponEvent) error {
	_, err := db.Engine().Insert(e)
	return err
}

// Service

func TransferCoupon(fromUserID int64, userCouponID int64, toEmail string) error {
	uc, err := GetUserCouponByID(userCouponID)
	if err != nil || uc == nil {
		return fmt.Errorf("coupon not found")
	}
	if uc.UserID != fromUserID {
		return fmt.Errorf("not your coupon")
	}
	if uc.Status != string(UserCouponAvailable) {
		return fmt.Errorf("coupon not available")
	}

	toUser := struct {
		ID int64 `xorm:"'id'"`
	}{}
	has, err := db.Engine().Table("users").Where("email = ?", toEmail).Get(&toUser)
	if err != nil || !has {
		return fmt.Errorf("recipient not found")
	}

	uc.UserID = toUser.ID
	if err := UpdateUserCoupon(uc); err != nil {
		return err
	}

	_ = CreateCouponEvent(&CouponEvent{
		UserCouponID: userCouponID,
		FromUserID:   fromUserID,
		ToUserID:     toUser.ID,
		EventType:    "transfer",
	})

	return nil
}

func RechargeElectricity(userID int64, userCouponID int64) error {
	uc, err := GetUserCouponByID(userCouponID)
	if err != nil || uc == nil {
		return fmt.Errorf("coupon not found")
	}
	if uc.UserID != userID {
		return fmt.Errorf("not your coupon")
	}
	if uc.Status != string(UserCouponAvailable) {
		return fmt.Errorf("coupon not available")
	}

	cp, err := GetCouponByID(uc.CouponID)
	if err != nil || cp == nil {
		return fmt.Errorf("coupon template not found")
	}
	if cp.Type != string(CouponTypeElectricity) && cp.Type != string(CouponTypeGeneral) {
		return fmt.Errorf("此优惠券不支持充电费")
	}

	now := time.Now()
	uc.Status = string(UserCouponUsed)
	uc.UsedAt = &now
	if err := UpdateUserCoupon(uc); err != nil {
		return err
	}

	type elecAccount struct {
		ID      int64   `xorm:"'id' pk"`
		UserID  int64   `xorm:"'user_id'"`
		Balance float64 `xorm:"'balance'"`
	}
	acc := &elecAccount{}
	has, _ := db.Engine().Table("electricity_accounts").Where("user_id = ?", userID).Get(acc)
	if has {
		acc.Balance += cp.Amount
		_, _ = db.Engine().Table("electricity_accounts").ID(acc.ID).Cols("balance").Update(acc)
	}

	_ = CreateCouponEvent(&CouponEvent{
		UserCouponID: userCouponID,
		FromUserID:   userID,
		ToUserID:     userID,
		EventType:    "recharge",
	})

	return nil
}

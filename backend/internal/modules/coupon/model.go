package coupon

import (
	"time"
)

// ===== 优惠券类型 =====

type CouponType string

const (
	CouponTypeComputing   CouponType = "computing"   // 算力费优惠券
	CouponTypeService     CouponType = "service"     // 服务费优惠券
	CouponTypeElectricity CouponType = "electricity" // 电费优惠券
	CouponTypeGeneral     CouponType = "general"     // 通用优惠券
)

// ===== 优惠券状态 =====

type CouponStatus string

const (
	CouponStatusActive   CouponStatus = "active"   // 可领取
	CouponStatusInactive CouponStatus = "inactive" // 已下架
)

// ===== 用户优惠券状态 =====

type UserCouponStatus string

const (
	UserCouponAvailable UserCouponStatus = "available" // 可使用
	UserCouponUsed      UserCouponStatus = "used"      // 已使用
	UserCouponExpired   UserCouponStatus = "expired"   // 已过期
)

// ===== 优惠券模板 =====

// Coupon 优惠券模板/定义
type Coupon struct {
	ID          int64     `json:"id" xorm:"'id' pk autoincr"`
	Name        string    `json:"name" xorm:"varchar(100) notnull"`                        // 优惠券名称，如 "算力费优惠券"
	Code        string    `json:"code" xorm:"varchar(50) unique"`                          // 优惠码（可选，用于手动领取）
	Type        string    `json:"type" xorm:"varchar(20) notnull"`                         // computing / service / general
	// 优惠规则
	Amount      float64   `json:"amount" xorm:"decimal(10,2) notnull"`                     // 优惠金额 $5, $15, $25
	MinSpend    float64   `json:"min_spend" xorm:"decimal(10,2) notnull default 0"`        // 最低消费金额 满$100可用
	// 适用范围
	Scope       string    `json:"scope" xorm:"varchar(200)"`                               // 适用范围描述，如 "分期付挖矿、矿租宝"
	ProductType string    `json:"product_type" xorm:"varchar(50)"`                         // 限定商品类型：hosted/direct/rental/空=全部，逗号分隔支持多个
	MinerIDs    string    `json:"miner_ids" xorm:"text"`                                   // 限定矿机型号 JSON: [1,3,5] 空=不限
	// 发放控制
	TotalCount   int       `json:"total_count" xorm:"notnull default 0"`                   // 发放总量，0=不限
	UsedCount    int       `json:"used_count" xorm:"notnull default 0"`                    // 已使用数量
	ClaimedCount int       `json:"claimed_count" xorm:"notnull default 0"`                 // 已领取数量
	PerUserLimit int       `json:"per_user_limit" xorm:"notnull default 1"`                // 每人限领数量
	// 发放规则
	IssueRule   string    `json:"issue_rule" xorm:"varchar(30)"`                           // new_user / first_order / 空=无限制
	IssueValue  int       `json:"issue_value" xorm:"notnull default 0"`                    // 配套值：new_user=注册N天内
	AutoIssue   bool      `json:"auto_issue" xorm:"tinyint(1) notnull default 0"`          // 注册时是否自动发放
	// 有效期
	StartDate   time.Time `json:"start_date" xorm:"notnull"`
	EndDate     time.Time `json:"end_date" xorm:"notnull"`
	//
	Status      string    `json:"status" xorm:"varchar(20) notnull default 'active'"`
	SortOrder   int       `json:"sort_order" xorm:"notnull default 0"`
	CreatedAt   time.Time `json:"created_at" xorm:"created"`
	UpdatedAt   time.Time `json:"updated_at" xorm:"updated"`
}

func (Coupon) TableName() string { return "coupons" }

// ===== 用户优惠券 =====

// UserCoupon 用户领取的优惠券
type UserCoupon struct {
	ID         int64      `json:"id" xorm:"'id' pk autoincr"`
	UserID     int64      `json:"user_id" xorm:"'user_id' notnull index"`
	CouponID   int64      `json:"coupon_id" xorm:"'coupon_id' notnull index"`
	OrderID    *int64     `json:"order_id" xorm:"'order_id'"`                              // 使用时关联的订单
	Status     string     `json:"status" xorm:"varchar(20) notnull default 'available'"`   // available / used / expired
	UsedAt     *time.Time `json:"used_at"`
	ExpiredAt  time.Time  `json:"expired_at" xorm:"notnull"`                               // 过期时间（从优惠券继承）
	CreatedAt  time.Time  `json:"created_at" xorm:"created"`
}

func (UserCoupon) TableName() string { return "user_coupons" }

// ===== API 响应结构 =====

// UserCouponDetail 用户优惠券详情
type UserCouponDetail struct {
	UserCoupon `json:",inline"`
	Coupon     *Coupon `json:"coupon"`
}

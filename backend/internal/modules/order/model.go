package order

import (
	"time"
)

// ===== 商品类型常量 =====

type ProductType string

const (
	ProductTypeHosted        ProductType = "hosted"         // 在线矿机（托管）
	ProductTypeDirect        ProductType = "direct"         // 矿机直购
	ProductTypeHostingFee    ProductType = "hosting_fee"    // 托管费充值
	ProductTypeRentalPackage ProductType = "rental_package" // 租赁打包价
	ProductTypeRentalDaily   ProductType = "rental_daily"   // 租赁分开算
)

// ===== 订单状态 =====

type OrderStatus string

const (
	OrderStatusPending    OrderStatus = "pending"    // 待支付
	OrderStatusPaid       OrderStatus = "paid"       // 已支付
	OrderStatusProcessing OrderStatus = "processing" // 处理中
	OrderStatusShipping   OrderStatus = "shipping"   // 发货中（直购）
	OrderStatusDelivered  OrderStatus = "delivered"  // 已签收（直购）
	OrderStatusCompleted  OrderStatus = "completed"  // 已完成
	OrderStatusCancelled  OrderStatus = "cancelled"  // 已取消
	OrderStatusRefunded   OrderStatus = "refunded"   // 已退款
)

// OrderPaymentWindow 订单/链上支付有效时长（超时后不可继续支付，定时任务将关闭订单并释放库存）
const OrderPaymentWindow = 24 * time.Hour

// ===== 支付状态 =====

type PaymentStatus string

const (
	PaymentStatusUnpaid   PaymentStatus = "unpaid"   // 未支付
	PaymentStatusPending  PaymentStatus = "pending"  // 支付处理中
	PaymentStatusPaid     PaymentStatus = "paid"     // 已支付
	PaymentStatusFailed   PaymentStatus = "failed"   // 支付失败
	PaymentStatusRefunded PaymentStatus = "refunded" // 已退款
	PaymentStatusExpired  PaymentStatus = "expired"  // 支付已超时（链上地址失效）
)

// ===== 购物车 =====

// CartItem 购物车条目
type CartItem struct {
	ID          int64  `json:"id" xorm:"'id' pk autoincr"`
	UserID      int64  `json:"user_id" xorm:"'user_id' notnull index"`
	ProductType string `json:"product_type" xorm:"varchar(20) notnull"` // hosted / direct / hosting_fee
	ProductID   int64  `json:"product_id" xorm:"'product_id' notnull"`  // hosted_miners.id 或 direct_miners.id
	MinerID      int64  `json:"miner_id" xorm:"'miner_id'"`                                // 基础矿机 miners.id（快照）
	Quantity    int    `json:"quantity" xorm:"notnull default 1"`
	// 快照字段（加入购物车时记录，防止商品信息变更）
	SnapshotName  string  `json:"snapshot_name" xorm:"varchar(200)"`
	SnapshotImage string  `json:"snapshot_image" xorm:"varchar(500)"`
	SnapshotSpec  string  `json:"snapshot_spec" xorm:"varchar(200)"`
	SnapshotPrice float64 `json:"snapshot_price" xorm:"decimal(12,2) default 0"`
	// 扩展快照（用于购物车列表展示）
	SnapshotRegion       string `json:"snapshot_region" xorm:"varchar(50)"`        // 托管区域（在架矿机）
	SnapshotElecPrice    string `json:"snapshot_elec_price" xorm:"varchar(50)"`    // 电费单价
	SnapshotDeliveryTime string `json:"snapshot_delivery_time" xorm:"varchar(50)"` // 交付时间（直购）
	SnapshotShippingFrom string `json:"snapshot_shipping_from" xorm:"varchar(50)"` // 发货地（直购）
	//
	CreatedAt time.Time `json:"created_at" xorm:"created"`
	UpdatedAt time.Time `json:"updated_at" xorm:"updated"`
}

func (CartItem) TableName() string { return "cart_items" }

// ===== 订单 =====

// Order 订单主表
type Order struct {
	ID      int64  `json:"id" xorm:"'id' pk autoincr"`
	OrderNo string `json:"order_no" xorm:"varchar(64) notnull unique index"` // 订单编号，如 DD239472530109384729
	UserID  int64  `json:"user_id" xorm:"'user_id' notnull index"`
	Status  string `json:"status" xorm:"varchar(20) notnull default 'pending' index"`
	// 金额
	TotalAmount    float64 `json:"total_amount" xorm:"decimal(14,2) notnull default 0"`   // 商品总金额
	DiscountAmount float64 `json:"discount_amount" xorm:"decimal(14,2) default 0"`        // 优惠金额
	ShippingFee    float64 `json:"shipping_fee" xorm:"decimal(10,2) default 0"`           // 邮寄费用
	PayableAmount  float64 `json:"payable_amount" xorm:"decimal(14,2) notnull default 0"` // 应付金额 = 总金额 - 优惠 + 运费
	PaidAmount     float64 `json:"paid_amount" xorm:"decimal(14,2) default 0"`            // 实付金额
	Currency       string  `json:"currency" xorm:"varchar(10) notnull default 'USD'"`
	// 支付信息
	PaymentMethod  string `json:"payment_method" xorm:"varchar(50)"`  // USDC / USDT / BTC / ETH
	PaymentNetwork string `json:"payment_network" xorm:"varchar(50)"` // Ethereum ERC20 / Tron TRC20 等
	PaymentStatus  string `json:"payment_status" xorm:"varchar(20) notnull default 'unpaid'"`
	// 收货地址（下单时快照）
	ShippingAddressID *int64 `json:"shipping_address_id" xorm:"'shipping_address_id'"`
	ShippingName      string `json:"shipping_name" xorm:"varchar(100)"`
	ShippingPhone     string `json:"shipping_phone" xorm:"varchar(30)"`
	ShippingAddress   string `json:"shipping_address" xorm:"varchar(500)"`
	ShippingZipCode   string `json:"shipping_zip_code" xorm:"varchar(20)"`
	// 物流信息
	TrackingNo      string `json:"tracking_no" xorm:"varchar(100)"`
	ShippingCompany string `json:"shipping_company" xorm:"varchar(100)"`
	// 备注
	Remark      string `json:"remark" xorm:"varchar(500)"`
	AdminRemark string `json:"admin_remark" xorm:"varchar(500)"`
	// 优惠券
	CouponID *int64 `json:"coupon_id" xorm:"'coupon_id'"`
	// 关联的购物车项ID（JSON数组，支付成功后清理）
	CartItemIDs string `json:"cart_item_ids" xorm:"'cart_item_ids' text"`
	// 商品件数
	ItemCount int `json:"item_count" xorm:"notnull default 0"`
	// 时间线
	PaidAt      *time.Time `json:"paid_at"`
	ShippedAt   *time.Time `json:"shipped_at"`
	DeliveredAt *time.Time `json:"delivered_at"`
	CompletedAt *time.Time `json:"completed_at"`
	CancelledAt *time.Time `json:"cancelled_at"`
	ExpiredAt   *time.Time `json:"expired_at"` // 支付过期时间
	CreatedAt   time.Time  `json:"created_at" xorm:"created"`
	UpdatedAt   time.Time  `json:"updated_at" xorm:"updated"`
}

func (Order) TableName() string { return "orders" }

// ===== 订单项 =====

// OrderItem 订单明细
type OrderItem struct {
	ID          int64  `json:"id" xorm:"'id' pk autoincr"`
	OrderID     int64  `json:"order_id" xorm:"'order_id' notnull index"`
	ProductType string `json:"product_type" xorm:"varchar(20) notnull"` // hosted / direct / hosting_fee
	ProductID   int64  `json:"product_id" xorm:"'product_id' notnull"`  // hosted_miners.id 或 direct_miners.id
	MinerID     int64  `json:"miner_id" xorm:"'miner_id'"`              // 基础矿机 miners.id
	// 商品快照（下单时记录，订单不受商品后续修改影响）
	ProductName  string `json:"product_name" xorm:"varchar(200) notnull"`
	ProductSlug  string `json:"product_slug" xorm:"varchar(100)"`
	ProductImage string `json:"product_image" xorm:"varchar(500)"`
	ProductSpec  string `json:"product_spec" xorm:"varchar(200)"` // 16G / 3725W / 229J/GH
	// 定价
	UnitPrice float64 `json:"unit_price" xorm:"decimal(12,2) notnull"`
	Quantity  int     `json:"quantity" xorm:"notnull default 1"`
	Subtotal  float64 `json:"subtotal" xorm:"decimal(14,2) notnull"`
	// 在架矿机特有
	Region        string  `json:"region" xorm:"varchar(50)"`                     // 托管区域
	ElecPrice     string  `json:"elec_price" xorm:"varchar(50)"`                 // 电费单价
	HostingFee    string  `json:"hosting_fee" xorm:"varchar(50)"`                // 托管费
	DepositAmount float64 `json:"deposit_amount" xorm:"decimal(12,2) default 0"` // 押金
	// 直购矿机特有
	DeliveryTime string `json:"delivery_time" xorm:"varchar(50)"` // 交付时间 Spot/Futures
	ShippingFrom string `json:"shipping_from" xorm:"varchar(50)"` // 发货地
	//
	CreatedAt time.Time `json:"created_at" xorm:"created"`
}

func (OrderItem) TableName() string { return "order_items" }

// ===== 支付记录 =====

// OrderPayment 订单支付记录（一个订单可能多次尝试支付）
type OrderPayment struct {
	ID             int64   `json:"id" xorm:"'id' pk autoincr"`
	OrderID        int64   `json:"order_id" xorm:"'order_id' notnull index"`
	UserID         int64   `json:"user_id" xorm:"'user_id' notnull index"`
	PaymentNo      string  `json:"payment_no" xorm:"varchar(100) notnull unique"` // 支付流水号
	PaymentMethod  string  `json:"payment_method" xorm:"varchar(50) notnull"`     // USDC / USDT / BTC / ETH
	PaymentNetwork string  `json:"payment_network" xorm:"varchar(50)"`            // Arbitrum One / Ethereum ERC20 等
	Amount         float64 `json:"amount" xorm:"decimal(14,2) notnull"`           // USD 金额
	CryptoAmount   string  `json:"crypto_amount" xorm:"varchar(50)"`              // 加密货币数量
	CryptoCurrency string  `json:"crypto_currency" xorm:"varchar(10)"`            // USDC/USDT/BTC/ETH
	ExchangeRate   string  `json:"exchange_rate" xorm:"varchar(50)"`              // 汇率快照
	// 链上信息
	WalletAddress   string `json:"wallet_address" xorm:"varchar(200)"` // 收款钱包地址
	TxHash          string `json:"tx_hash" xorm:"varchar(200)"`        // 链上交易哈希
	Confirmations   int    `json:"confirmations" xorm:"default 0"`     // 区块确认数
	RequiredConfirm int    `json:"required_confirm" xorm:"default 0"`  // 所需确认数
	//
	Status    string     `json:"status" xorm:"varchar(20) notnull default 'pending'"`
	PaidAt    *time.Time `json:"paid_at"`
	ExpiredAt *time.Time `json:"expired_at"`
	CreatedAt time.Time  `json:"created_at" xorm:"created"`
	UpdatedAt time.Time  `json:"updated_at" xorm:"updated"`
}

func (OrderPayment) TableName() string { return "order_payments" }

// ===== 收货地址 =====

// ShippingAddress 用户收货地址
type ShippingAddress struct {
	ID          int64     `json:"id" xorm:"'id' pk autoincr"`
	UserID      int64     `json:"user_id" xorm:"'user_id' notnull index"`
	ContactName string    `json:"contact_name" xorm:"varchar(100) notnull"` // 收件人名称
	Phone       string    `json:"phone" xorm:"varchar(30)"`                 // 联系电话
	Email       string    `json:"email" xorm:"varchar(100)"`
	Country     string    `json:"country" xorm:"varchar(50)"`              // 国家
	Province    string    `json:"province" xorm:"varchar(50)"`             // 省/州
	City        string    `json:"city" xorm:"varchar(50)"`                 // 城市
	District    string    `json:"district" xorm:"varchar(50)"`             // 区
	Address     string    `json:"address" xorm:"varchar(500) notnull"`     // 详细地址
	ZipCode     string    `json:"zip_code" xorm:"varchar(20)"`             // 邮编
	IsDefault   bool      `json:"is_default" xorm:"notnull default false"` // 是否默认地址
	CreatedAt   time.Time `json:"created_at" xorm:"created"`
	UpdatedAt   time.Time `json:"updated_at" xorm:"updated"`
}

func (ShippingAddress) TableName() string { return "shipping_addresses" }

// ===== API 响应结构 =====

// OrderDetail 订单详情（包含订单项）
type OrderDetail struct {
	Order    `json:",inline"`
	Items    []*OrderItem    `json:"items"`
	Payments []*OrderPayment `json:"payments,omitempty"`
}

// CartItemDetail 购物车项详情
type CartItemDetail struct {
	CartItem `json:",inline"`
	// 可选：关联的矿机信息
	MinerName    string  `json:"miner_name,omitempty"`
	MinerImage   string  `json:"miner_image,omitempty"`
	MinerSpec    string  `json:"miner_spec,omitempty"`
	CurrentPrice float64 `json:"current_price,omitempty"`
}

// CreateOrderRequest 创建订单请求
type CreateOrderRequest struct {
	CartItemIDs       []int64 `json:"cart_item_ids" binding:"required"` // 选中的购物车项
	ShippingAddressID *int64  `json:"shipping_address_id"`              // 收货地址（直购时必填）
	CouponID          *int64  `json:"coupon_id"`                        // 优惠券ID
	Remark            string  `json:"remark"`                           // 备注
}

// PayOrderRequest 支付订单请求
type PayOrderRequest struct {
	PaymentMethod     string `json:"payment_method" binding:"required"` // USDC / USDT / BTC / ETH
	PaymentNetwork    string `json:"payment_network"`                   // 网络
	ShippingAddressID *int64 `json:"shipping_address_id"`               // 直购矿机收货地址
}

// CreateDirectOrderRequest 跳过购物车直接下单（托管矿机 + 电费预付 / 租赁产品）
type CreateDirectOrderRequest struct {
	HostedMinerID   int64  `json:"hosted_miner_id"`
	Quantity        int    `json:"quantity" binding:"required"`
	ElectricityDays int    `json:"electricity_days"`
	PaymentMethod   string `json:"payment_method" binding:"required"`
	PaymentNetwork  string `json:"payment_network"`
	// 租赁产品专用字段（可选）
	ProductType   string `json:"product_type"`   // rental_package / rental_daily
	RentalMinerID int64  `json:"rental_miner_id"` // miner_rentals.id
	// 优惠券
	CouponID *int64 `json:"coupon_id"`
}

// CheckoutSummary 结算摘要
type CheckoutSummary struct {
	Items          []*CartItemDetail `json:"items"`
	TotalAmount    float64           `json:"total_amount"`
	DiscountAmount float64           `json:"discount_amount"`
	ShippingFee    float64           `json:"shipping_fee"`
	PayableAmount  float64           `json:"payable_amount"`
	ItemCount      int               `json:"item_count"`
}

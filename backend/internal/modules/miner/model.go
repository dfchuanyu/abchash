package miner

import (
	"time"
)

// ===== 状态常量 =====

type MinerStatus string

const (
	MinerStatusActive  MinerStatus = "active"   // 在售
	MinerStatusSoldOut MinerStatus = "sold_out"  // 售罄
	MinerStatusOffline MinerStatus = "offline"   // 下架
	MinerStatusFutures MinerStatus = "futures"   // 期货/预售
)

// ===== 矿机基础表 =====

// Miner 矿机产品基础信息（共享数据）
// 例如 "VolcMiner D3" 就是一条记录，不分在架/直购
type Miner struct {
	ID              int64     `json:"id" xorm:"'id' pk autoincr"`
	Slug            string    `json:"slug" xorm:"varchar(100) notnull unique"`             // URL 友好标识
	Name            string    `json:"name" xorm:"varchar(200) notnull"`                    // 矿机名称
	// 数值+单位字段（管理后台编辑用）
	HashrateValue   float64   `json:"hashrate_value" xorm:"decimal(12,2) default 0"`
	HashrateUnit    string    `json:"hashrate_unit" xorm:"varchar(10) default 'G'"`
	PowerValue      float64   `json:"power_value" xorm:"decimal(12,2) default 0"`
	PowerUnit       string    `json:"power_unit" xorm:"varchar(10) default 'W'"`
	EfficiencyValue float64   `json:"efficiency_value" xorm:"decimal(12,4) default 0"`
	EfficiencyUnit  string    `json:"efficiency_unit" xorm:"varchar(10) default 'J/GH'"`
	// 展示字符串（兼容旧字段，由 value+unit 自动生成，也接受手动填写作为兜底）
	Hashrate        string    `json:"hashrate" xorm:"varchar(50)"`                         // 算力展示，如 "16 GH/s"
	Power           string    `json:"power" xorm:"varchar(50)"`                            // 功耗展示，如 "3725 W"
	Efficiency      string    `json:"efficiency" xorm:"varchar(50)"`                       // 能效比展示，如 "229 J/GH"
	Algorithm       string    `json:"algorithm" xorm:"varchar(50)"`                        // 算法，如 SHA256, Scrypt
	Currency        string    `json:"currency" xorm:"varchar(50)"`                         // 挖矿币种
	CoolingMethod   string    `json:"cooling_method" xorm:"varchar(50)"`                   // 散热方式
	FunctionDesc    string    `json:"function_desc" xorm:"varchar(500)"`                   // 功能描述
	Images          string    `json:"images" xorm:"text"`                                  // 图片数组 JSON
	// 详细规格
	Model           string    `json:"model" xorm:"varchar(100)"`                           // 型号
	AlgorithmDetail string    `json:"algorithm_detail" xorm:"varchar(200)"`                // SHA256 | BTC + BCH + BSV
	HashrateDetail  string    `json:"hashrate_detail" xorm:"varchar(100)"`                 // 18000 ±3% GH/s
	PowerDetail     string    `json:"power_detail" xorm:"varchar(100)"`                    // 3725 ±10% Watt
	EfficiencyDetail string   `json:"efficiency_detail" xorm:"varchar(100)"`               // 229 ±10% J/GH
	// 电气特性
	PowerSupply     string    `json:"power_supply" xorm:"varchar(100)"`
	Voltage         string    `json:"voltage" xorm:"varchar(100)"`
	Frequency       string    `json:"frequency" xorm:"varchar(100)"`
	Amperage        string    `json:"amperage" xorm:"varchar(100)"`
	// 硬件信息
	Ethernet        string    `json:"ethernet" xorm:"varchar(100)"`
	Dimensions      string    `json:"dimensions" xorm:"varchar(200)"`
	PackageDimensions string  `json:"package_dimensions" xorm:"varchar(200)"`
	NetWeight       string    `json:"net_weight" xorm:"varchar(50)"`
	GrossWeight     string    `json:"gross_weight" xorm:"varchar(50)"`
	NoiseLevel      string    `json:"noise_level" xorm:"varchar(50)"`
	// 文本说明（JSON 数组）
	Notes           string    `json:"notes" xorm:"text"`                                   // 使用注意事项
	PurchaseGuide   string    `json:"purchase_guide" xorm:"text"`                          // 购买须知
	ShippingDetails string    `json:"shipping_details" xorm:"text"`                        // 发货说明
	Warranty        string    `json:"warranty" xorm:"text"`                                // 保修条款
	//
	SortOrder       int       `json:"sort_order" xorm:"notnull default 0"`
	CreatedAt       time.Time `json:"created_at" xorm:"created"`
	UpdatedAt       time.Time `json:"updated_at" xorm:"updated"`
}

func (Miner) TableName() string { return "miners" }

// ===== 在架矿机（托管） =====

// HostedMiner 在架矿机 — 每条记录是一个具体的在售批次
// 一个 Miner 可以对应多个 HostedMiner（不同批次/矿场）
type HostedMiner struct {
	ID                int64     `json:"id" xorm:"'id' pk autoincr"`
	MinerID           int64     `json:"miner_id" xorm:"'miner_id' notnull index"`          // 关联 miners.id
	Slug              string    `json:"slug" xorm:"varchar(100) notnull unique"`            // 独立标识
	Badge             string    `json:"badge" xorm:"varchar(20)"`                           // HOT, FUTURES
	Status            string    `json:"status" xorm:"varchar(20) notnull default 'active' index"`
	// 定价
	Price             float64   `json:"price" xorm:"decimal(12,2) notnull default 0"`      // 单台售价
	PriceUnit         string    `json:"price_unit" xorm:"varchar(20) default '$'"`
	UnitPrice         string    `json:"unit_price" xorm:"varchar(50)"`                      // $15.30/T
	Deposit           string    `json:"deposit" xorm:"varchar(50)"`                         // $301.58/台
	OtherFee          string    `json:"other_fee" xorm:"varchar(50)"`
	HostingFee        string    `json:"hosting_fee" xorm:"varchar(50)"`                     // $0.0780/kWh
	HostingDaily      string    `json:"hosting_daily" xorm:"varchar(50)"`                   // $10.06/台/天
	HostingFeeUnit    string    `json:"hosting_fee_unit" xorm:"varchar(50)"`
	// 库存
	BatchTotal        int       `json:"batch_total" xorm:"notnull default 0"`
	AvailableQty      int       `json:"available_qty" xorm:"notnull default 0"`
	SoldPercentage    string    `json:"sold_percentage" xorm:"varchar(20)"`
	TotalSold         string    `json:"total_sold" xorm:"varchar(50)"`
	// 日期 & 位置
	Pool              string    `json:"pool" xorm:"varchar(50)"`
	EffectiveDate     string    `json:"effective_date" xorm:"varchar(100)"`
	ListDate          string    `json:"list_date" xorm:"varchar(50)"`
	EstimatedDelivery string    `json:"estimated_delivery" xorm:"varchar(100)"`
	Location          string    `json:"location" xorm:"varchar(100)"`
	SaleStatus        string    `json:"sale_status" xorm:"varchar(50)"`
	PaymentMethod     string    `json:"payment_method" xorm:"varchar(200)"`
	// 税费信息
	TaxRate           float64   `json:"tax_rate" xorm:"decimal(6,4) default 0"`              // 消费税率，如 0.06 = 6%
	TaxDesc           string    `json:"tax_desc" xorm:"varchar(100)"`                        // 税费说明，如 "消费税"
	// 押金说明
	DepositHint       string    `json:"deposit_hint" xorm:"varchar(200)"`                    // 押金提示，如 "需预付1月托管作为押金"
	// 库存扩展信息
	WarrantyPeriod    string    `json:"warranty_period" xorm:"varchar(50)"`                  // 质保期限，如 "2025/12/30"
	HasAfterSale      string    `json:"has_after_sale" xorm:"varchar(50)"`                   // 有无售后记录
	PaybackPeriod     string    `json:"payback_period" xorm:"varchar(50)"`                   // 静态回本周期，如 "355天"
	OpexRatio         string    `json:"opex_ratio" xorm:"varchar(50)"`                       // 运维电费占比，如 "30%"
	// 合约期限（天数，0 表示无固定期限）
	ContractDays      int       `json:"contract_days" xorm:"notnull default 0"`
	// 文本说明（JSON 数组）
	FeeDescription    string    `json:"fee_description" xorm:"text"`
	FAQ               string    `json:"faq" xorm:"'faq' text"`
	Disclaimer        string    `json:"disclaimer" xorm:"text"`
	// 首页推荐
	Featured          bool      `json:"featured" xorm:"notnull default false"`              // 是否首页推荐
	FeaturedSort      int       `json:"featured_sort" xorm:"notnull default 0"`             // 推荐排序（越小越靠前）
	//
	SortOrder         int       `json:"sort_order" xorm:"notnull default 0"`
	CreatedAt         time.Time `json:"created_at" xorm:"created"`
	UpdatedAt         time.Time `json:"updated_at" xorm:"updated"`
}

func (HostedMiner) TableName() string { return "hosted_miners" }

// ===== 矿机直购 =====

// DirectMiner 矿机直购 — 每条记录是一个具体的直购商品
// 一个 Miner 可以对应多个 DirectMiner（不同配置/批次）
type DirectMiner struct {
	ID              int64     `json:"id" xorm:"'id' pk autoincr"`
	MinerID         int64     `json:"miner_id" xorm:"'miner_id' notnull index"`            // 关联 miners.id
	Slug            string    `json:"slug" xorm:"varchar(100) notnull unique"`              // 独立标识
	Badge           string    `json:"badge" xorm:"varchar(20)"`                             // SALE, HOT, NEW, SOLD OUT
	Status          string    `json:"status" xorm:"varchar(20) notnull default 'active' index"`
	// 定价
	Price           float64   `json:"price" xorm:"decimal(12,2) notnull default 0"`
	OriginalPrice   float64   `json:"original_price" xorm:"decimal(12,2) default 0"`
	PriceUnit       string    `json:"price_unit" xorm:"varchar(20) default '$'"`
	PricePerG       string    `json:"price_per_g" xorm:"varchar(50)"`                      // 单位算力价格
	// 库存
	BatchTotal      int       `json:"batch_total" xorm:"notnull default 0"`                // 批次总量
	AvailableQty    int       `json:"available_qty" xorm:"notnull default 0"`              // 可售数量
	// 发货 & 支付
	Specification   string    `json:"specification" xorm:"varchar(200)"`                    // 规格简述
	ShippingDate    string    `json:"shipping_date" xorm:"varchar(100)"`
	PaymentMethods  string    `json:"payment_methods" xorm:"text"`                          // JSON 数组
	//
	SortOrder       int       `json:"sort_order" xorm:"notnull default 0"`
	CreatedAt       time.Time `json:"created_at" xorm:"created"`
	UpdatedAt       time.Time `json:"updated_at" xorm:"updated"`
}

func (DirectMiner) TableName() string { return "direct_miners" }

// ===== 矿机托管合约 =====

// MinerContract 矿机托管合约（用户购买在架矿机后自动生成）
// 每台购买的在架矿机对应一条合约记录
type MinerContract struct {
	ID              int64      `json:"id" xorm:"'id' pk autoincr"`
	ContractNo      string     `json:"contract_no" xorm:"varchar(64) notnull unique index"`
	UserID          int64      `json:"user_id" xorm:"'user_id' notnull index"`
	OrderID         int64      `json:"order_id" xorm:"'order_id' notnull index"`
	OrderItemID     int64      `json:"order_item_id" xorm:"'order_item_id' notnull"`
	HostedMinerID   int64      `json:"hosted_miner_id" xorm:"'hosted_miner_id' notnull index"`
	MinerID         int64      `json:"miner_id" xorm:"'miner_id' notnull"`
	// 物理矿机绑定（由 MineFarm 分配）
	ResourceNo      string     `json:"resource_no" xorm:"varchar(100) index"`               // MineFarm 侧物理矿机编号
	// 挖矿策略
	StrategyID      *int64     `json:"strategy_id" xorm:"'strategy_id' index"`              // 关联策略
	// 合约信息
	Quantity        int        `json:"quantity" xorm:"notnull default 1"`
	Status          string     `json:"status" xorm:"varchar(20) notnull default 'pending' index"`
	// 矿机信息快照
	MinerName       string     `json:"miner_name" xorm:"varchar(200)"`
	Hashrate        string     `json:"hashrate" xorm:"varchar(50)"`
	// 托管信息
	Location        string     `json:"location" xorm:"varchar(100)"`
	Pool            string     `json:"pool" xorm:"varchar(100)"`
	MiningAddress   string     `json:"mining_address" xorm:"varchar(200)"`
	// 费用
	DailyHostingFee float64    `json:"daily_hosting_fee" xorm:"decimal(10,4) default 0"`
	ElecPriceKwh    string     `json:"elec_price_kwh" xorm:"varchar(50)"`
	DepositAmount   float64    `json:"deposit_amount" xorm:"decimal(12,2) default 0"`
	// 时间
	StartDate       *time.Time `json:"start_date"`
	EndDate         *time.Time `json:"end_date"`
	// 购入信息
	PurchaseChannel string     `json:"purchase_channel" xorm:"varchar(50)"`
	WarrantyEnd     *time.Time `json:"warranty_end"`
	//
	CreatedAt       time.Time  `json:"created_at" xorm:"created"`
	UpdatedAt       time.Time  `json:"updated_at" xorm:"updated"`
}

func (MinerContract) TableName() string { return "miner_contracts" }

// 合约状态
type ContractStatus string

const (
	ContractStatusPending    ContractStatus = "pending"    // 待激活（付款后待分配物理矿机）
	ContractStatusActive     ContractStatus = "active"     // 运行中（已绑定物理矿机）
	ContractStatusSuspended  ContractStatus = "suspended"  // 暂停（电费不足）
	ContractStatusExpired    ContractStatus = "expired"    // 已到期
	ContractStatusTerminated ContractStatus = "terminated" // 已终止
)

// ===== API 响应结构 =====

// HostedMinerDetail 在架矿机详情 = HostedMiner + Miner 基础数据
type HostedMinerDetail struct {
	HostedMiner `json:",inline"`
	MinerBase   *Miner `json:"miner"`
}

// DirectMinerDetail 直购矿机详情 = DirectMiner + Miner 基础数据
type DirectMinerDetail struct {
	DirectMiner `json:",inline"`
	MinerBase   *Miner `json:"miner"`
}

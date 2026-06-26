# 租赁矿机产品实现计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 新增租赁型托管矿机产品（打包价引流 + 分开算长租），全局电费改为按实际运行小时扣费。

**Architecture:** 新增 `rental` 模块复用现有 miner/order/billing 模块。租赁产品走 `miner_rentals` 表，合约走 `rental_contracts` 表。下单复用 `POST /api/v1/orders/direct` 扩展 product_type。计费改造 `DailyElectricityDeduction` 从固定扣费改为按 MinerStatus 快照计算实际运行小时。

**Tech Stack:** Go 1.24 / Gin / XORM / Next.js 14 / Ant Design / TypeScript

---

## 文件规划

| 操作 | 文件 | 职责 |
|------|------|------|
| 新建 | `backend/internal/modules/rental/model.go` | MinerRental, RentalContract 模型 |
| 新建 | `backend/internal/modules/rental/repository.go` | DB CRUD |
| 新建 | `backend/internal/modules/rental/service.go` | 业务逻辑：下单分配、到期处理、续租 |
| 新建 | `backend/internal/modules/rental/handler.go` | 用户端 + 管理端路由 |
| 新建 | `backend/internal/modules/rental/cron.go` | 每日电费扣费 + 到期终止 |
| 修改 | `backend/internal/transport/http/router/router.go` | 注册 rental 路由 |
| 修改 | `backend/internal/app/app.go` | SyncTables + cron 注册 |
| 修改 | `backend/internal/modules/order/service.go` | 扩展支持 rental_package / rental_daily |
| 修改 | `backend/internal/modules/billing/cron.go` | 按实际运行小时扣费 |
| 修改 | `backend/internal/modules/contract/repository.go` | parseFloat 提升为可复用（或被 rental 模块 import） |
| 新建 | `frontend-user/app/locale/miners/rental/[id]/page.tsx` | 租赁详情页 |
| 新建 | `frontend-user/app/locale/miners/rental/[id]/page.module.css` | 租赁详情页样式 |
| 修改 | `frontend-user/app/locale/miners/page.tsx` | 新增租赁 tab |
| 修改 | `frontend-user/lib/api.ts` | 新增 rental API 函数 |
| 修改 | `frontend-user/messages/en.json` | 英文翻译 |
| 修改 | `frontend-user/messages/zh.json` | 中文翻译 |
| 新建 | `frontend-admin/app/main/rentals/page.tsx` | 管理端租赁 CRUD |

---

### Task 1: 数据模型 `rental/model.go`

**Files:**
- Create: `backend/internal/modules/rental/model.go`

- [ ] **Step 1: 写入 MinerRental 和 RentalContract 模型**

```go
package rental

import "time"

type RentalType string

const (
	RentalTypePackage RentalType = "package"
	RentalTypeDaily   RentalType = "daily"
)

type RentalStatus string

const (
	RentalStatusActive  RentalStatus = "active"
	RentalStatusSoldOut RentalStatus = "sold_out"
	RentalStatusOffline RentalStatus = "offline"
)

type ContractStatus string

const (
	ContractStatusActive    ContractStatus = "active"
	ContractStatusExpired   ContractStatus = "expired"
	ContractStatusSuspended ContractStatus = "suspended"
)

// MinerRental 租赁矿机产品
type MinerRental struct {
	ID           int64   `json:"id" xorm:"'id' pk autoincr"`
	MinerID      int64   `json:"miner_id" xorm:"'miner_id' notnull"`
	Slug         string  `json:"slug" xorm:"varchar(100) notnull unique"`
	RentalType   string  `json:"rental_type" xorm:"varchar(20) notnull"` // "package" | "daily"
	Days         int     `json:"days" xorm:"notnull default 1"`
	// 打包价
	Price float64 `json:"price" xorm:"decimal(12,2) default 0"`
	// 分开算
	TotalRent    float64 `json:"total_rent" xorm:"decimal(12,2) default 0"`
	HostingFee   string  `json:"hosting_fee" xorm:"varchar(50)"`
	HostingDaily string  `json:"hosting_daily" xorm:"varchar(50)"`
	// 通用
	AvailableQty int    `json:"available_qty" xorm:"notnull default 0"`
	Status       string `json:"status" xorm:"varchar(20) notnull default 'active'"`
	Pool         string `json:"pool" xorm:"varchar(100)"`
	Location     string `json:"location" xorm:"varchar(100)"`
	Badge        string `json:"badge" xorm:"varchar(50)"`

	CreatedAt time.Time `json:"created_at" xorm:"created"`
	UpdatedAt time.Time `json:"updated_at" xorm:"updated"`
}

func (MinerRental) TableName() string { return "miner_rentals" }

// RentalContract 租赁合约
type RentalContract struct {
	ID            int64      `json:"id" xorm:"'id' pk autoincr"`
	ContractNo    string     `json:"contract_no" xorm:"varchar(64) notnull unique"`
	UserID        int64      `json:"user_id" xorm:"'user_id' notnull index"`
	OrderID       int64      `json:"order_id" xorm:"'order_id' notnull"`
	OrderItemID   int64      `json:"order_item_id" xorm:"'order_item_id'"`
	RentalMinerID int64      `json:"rental_miner_id" xorm:"'rental_miner_id' notnull"`
	MinerID       int64      `json:"miner_id" xorm:"'miner_id' notnull"`
	RentalType    string     `json:"rental_type" xorm:"varchar(20) notnull"`
	Days          int        `json:"days" xorm:"notnull default 1"`
	StartDate     *time.Time `json:"start_date"`
	EndDate       *time.Time `json:"end_date"`
	Status        string     `json:"status" xorm:"varchar(20) notnull default 'active'"`
	ResourceNo    string     `json:"resource_no" xorm:"varchar(50)"`
	// 分开算专用
	ElecPriceKwh    string  `json:"elec_price_kwh" xorm:"varchar(50)"`
	DailyHostingFee float64 `json:"daily_hosting_fee" xorm:"decimal(10,4) default 0"`

	CreatedAt time.Time `json:"created_at" xorm:"created"`
	UpdatedAt time.Time `json:"updated_at" xorm:"updated"`
}

func (RentalContract) TableName() string { return "rental_contracts" }
```

- [ ] **Step 2: 编译验证**

```bash
cd backend && go build ./cmd/api/
```

- [ ] **Step 3: 提交**

```bash
git add backend/internal/modules/rental/model.go
git commit -m "feat: add MinerRental and RentalContract models"
```

---

### Task 2: 数据仓库 `rental/repository.go`

**Files:**
- Create: `backend/internal/modules/rental/repository.go`

- [ ] **Step 1: 写入基础 CRUD 操作**

```go
package rental

import (
	"cloud-platform/backend/internal/shared/db"
	"xorm.io/xorm"
)

// MinerRental

func GetRentalByID(id int64) (*MinerRental, error) {
	r := &MinerRental{}
	has, err := db.Engine().ID(id).Get(r)
	if err != nil || !has {
		return nil, err
	}
	return r, nil
}

func GetRentalBySlug(slug string) (*MinerRental, error) {
	r := &MinerRental{}
	has, err := db.Engine().Where("slug = ?", slug).Get(r)
	if err != nil || !has {
		return nil, err
	}
	return r, nil
}

func ListActiveRentals(rentalType string) ([]*MinerRental, error) {
	s := db.Engine().Where("status = ?", "active")
	if rentalType != "" {
		s = s.Where("rental_type = ?", rentalType)
	}
	var list []*MinerRental
	err := s.OrderBy("created_at DESC").Find(&list)
	return list, err
}

func AdminListRentals(rentalType string, page, pageSize int) ([]*MinerRental, int64, error) {
	s := db.Engine().NewSession()
	defer s.Close()
	if rentalType != "" {
		s = s.Where("rental_type = ?", rentalType)
	}
	list := make([]*MinerRental, 0)
	total, err := s.Desc("created_at").Limit(pageSize, (page-1)*pageSize).FindAndCount(&list)
	return list, total, err
}

func CreateRental(r *MinerRental) error {
	_, err := db.Engine().Insert(r)
	return err
}

func UpdateRental(r *MinerRental) error {
	_, err := db.Engine().ID(r.ID).AllCols().Update(r)
	return err
}

func DeleteRental(id int64) error {
	_, err := db.Engine().ID(id).Delete(&MinerRental{})
	return err
}

func DeductRentalStock(session *xorm.Session, rentalID int64, qty int) error {
	result, err := session.Exec(
		"UPDATE miner_rentals SET available_qty = available_qty - ?, updated_at = NOW() WHERE id = ? AND available_qty >= ?",
		qty, rentalID, qty,
	)
	if err != nil {
		return err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return xorm.ErrConditionNotMatch
	}
	return nil
}

func RestoreRentalStock(session *xorm.Session, rentalID int64, qty int) error {
	_, err := session.Exec(
		"UPDATE miner_rentals SET available_qty = available_qty + ?, updated_at = NOW() WHERE id = ?",
		qty, rentalID,
	)
	return err
}

// RentalContract

func CreateContract(c *RentalContract) error {
	_, err := db.Engine().Insert(c)
	return err
}

func GetActiveRentalContracts() ([]*RentalContract, error) {
	var list []*RentalContract
	err := db.Engine().Where("status = ?", "active").Find(&list)
	return list, err
}

func GetContractByID(id int64) (*RentalContract, error) {
	c := &RentalContract{}
	has, err := db.Engine().ID(id).Get(c)
	if err != nil || !has {
		return nil, err
	}
	return c, nil
}

func UpdateContract(c *RentalContract) error {
	_, err := db.Engine().ID(c.ID).AllCols().Update(c)
	return err
}
```

- [ ] **Step 2: 编译验证**

```bash
cd backend && go build ./cmd/api/
```

- [ ] **Step 3: 提交**

---

### Task 3: 核心业务逻辑 `rental/service.go`

**Files:**
- Create: `backend/internal/modules/rental/service.go`

- [ ] **Step 1: 写入核心服务函数**

```go
package rental

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"cloud-platform/backend/internal/modules/miner"
	"cloud-platform/backend/internal/shared/db"
	"xorm.io/xorm"
)

func parseFloat(s string) (float64, error) {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "$")
	if idx := strings.Index(s, "/"); idx != -1 {
		s = s[:idx]
	}
	return strconv.ParseFloat(s, 64)
}

// GetMinerRentalBySlug returns rental product detail with base miner info.
func GetMinerRentalBySlug(slug string) (*MinerRental, *miner.Miner, error) {
	r, err := GetRentalBySlug(slug)
	if err != nil || r == nil {
		return nil, nil, err
	}
	base, err := miner.GetMinerByID(r.MinerID)
	if err != nil {
		return nil, nil, err
	}
	return r, base, nil
}

// AssignRentalMiners creates rental contracts from order items.
// Called after order payment is confirmed.
func AssignRentalMiners(orderID int64, orderItems []*RentalOrderItem) error {
	now := time.Now()

	return db.Transaction(func(session *xorm.Session) error {
		for _, item := range orderItems {
			rental, err := GetRentalByID(item.RentalMinerID)
			if err != nil || rental == nil {
				return fmt.Errorf("rental miner %d not found", item.RentalMinerID)
			}

			for i := 0; i < item.Quantity; i++ {
				endDate := now.AddDate(0, 0, rental.Days)
				contract := &RentalContract{
					ContractNo:    fmt.Sprintf("RC%d%d%d", time.Now().UnixNano()/1000000, item.UserID, i),
					UserID:        item.UserID,
					OrderID:       orderID,
					OrderItemID:   item.OrderItemID,
					RentalMinerID: rental.ID,
					MinerID:       rental.MinerID,
					RentalType:    rental.RentalType,
					Days:          rental.Days,
					StartDate:     &now,
					EndDate:       &endDate,
					Status:        string(ContractStatusActive),
				}

				if rental.RentalType == string(RentalTypeDaily) {
					contract.ElecPriceKwh = rental.HostingFee
					dailyFee, _ := parseFloat(rental.HostingDaily)
					contract.DailyHostingFee = dailyFee
				}

				if _, err := session.Insert(contract); err != nil {
					return fmt.Errorf("insert contract: %w", err)
				}
			}
		}
		return nil
	})
}

// RentalOrderItem is used by the order module to pass rental line items for contract creation.
type RentalOrderItem struct {
	UserID         int64
	OrderItemID    int64
	RentalMinerID  int64
	Quantity       int
}

// CheckRentalStock validates stock for a rental product.
func CheckRentalStock(rentalID int64, qty int) error {
	r, err := GetRentalByID(rentalID)
	if err != nil || r == nil {
		return fmt.Errorf("rental product not found")
	}
	if r.Status != string(RentalStatusActive) {
		return fmt.Errorf("rental product is not available")
	}
	if r.AvailableQty < qty {
		return fmt.Errorf("insufficient stock: %d available", r.AvailableQty)
	}
	return nil
}

// GetDailyHostingFee from rental's hosting_daily string.
func GetDailyHostingFee(r *MinerRental) float64 {
	if r == nil || r.RentalType != string(RentalTypeDaily) {
		return 0
	}
	v, _ := parseFloat(r.HostingDaily)
	return v
}

// ceilHours rounds hours up to the nearest integer, capped at 24.
func ceilHours(hours float64) float64 {
	h := math.Ceil(hours)
	if h > 24 {
		h = 24
	}
	return h
}
```

- [ ] **Step 2: 编译验证**

```bash
cd backend && go build ./cmd/api/
```

- [ ] **Step 3: 提交**

---

### Task 4: 租赁定时任务 `rental/cron.go`

**Files:**
- Create: `backend/internal/modules/rental/cron.go`

- [ ] **Step 1: 写入到期终止定时任务**

```go
package rental

import (
	"time"

	"cloud-platform/backend/internal/shared/db"
	"cloud-platform/backend/internal/shared/logger"
	"go.uber.org/zap"
)

// ExpireRentalContracts terminates contracts past their end_date.
func ExpireRentalContracts() error {
	now := time.Now()
	result, err := db.Engine().Exec(
		"UPDATE rental_contracts SET status = 'expired', updated_at = NOW() WHERE status = 'active' AND end_date IS NOT NULL AND end_date <= ?",
		now,
	)
	if err != nil {
		return err
	}
	n, _ := result.RowsAffected()
	if n > 0 {
		logger.Info("expired rental contracts", zap.Int64("count", n))
	}
	return nil
}
```

- [ ] **Step 2: 编译验证**

```bash
cd backend && go build ./cmd/api/
```

- [ ] **Step 3: 提交**

---

### Task 5: Handler + 路由注册

**Files:**
- Create: `backend/internal/modules/rental/handler.go`
- Modify: `backend/internal/transport/http/router/router.go`

- [ ] **Step 1: 写入 handler.go**

```go
package rental

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// RegisterRoutes 用户端路由
func RegisterRoutes(rg *gin.RouterGroup) {
	rg.GET("/rentals", handleListRentals)
	rg.GET("/rentals/:slug", handleGetRental)
}

// RegisterAdminRoutes 管理端路由
func RegisterAdminRoutes(rg *gin.RouterGroup) {
	rg.GET("/rentals", handleAdminListRentals)
	rg.POST("/rentals", handleAdminCreateRental)
	rg.PUT("/rentals/:id", handleAdminUpdateRental)
	rg.DELETE("/rentals/:id", handleAdminDeleteRental)
}

func handleListRentals(c *gin.Context) {
	rentalType := c.Query("type")
	list, err := ListActiveRentals(rentalType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if list == nil {
		list = make([]*MinerRental, 0)
	}
	c.JSON(http.StatusOK, gin.H{"data": list})
}

func handleGetRental(c *gin.Context) {
	slug := c.Param("slug")
	r, base, err := GetMinerRentalBySlug(slug)
	if err != nil || r == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "rental not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{
		"rental": r,
		"miner":  base,
	}})
}

func handleAdminListRentals(c *gin.Context) {
	rentalType := c.Query("type")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 { page = 1 }
	if pageSize < 1 || pageSize > 100 { pageSize = 20 }

	list, total, err := AdminListRentals(rentalType, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": list, "total": total, "page": page, "page_size": pageSize})
}

func handleAdminCreateRental(c *gin.Context) {
	var r MinerRental
	if err := c.ShouldBindJSON(&r); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := CreateRental(&r); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": r})
}

func handleAdminUpdateRental(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	existing, err := GetRentalByID(id)
	if err != nil || existing == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	var r MinerRental
	if err := c.ShouldBindJSON(&r); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	r.ID = id
	if err := UpdateRental(&r); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	r2, _ := GetRentalByID(id)
	c.JSON(http.StatusOK, gin.H{"data": r2})
}

func handleAdminDeleteRental(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := DeleteRental(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}
```

- [ ] **Step 2: 在 router.go 注册路由**

添加 import：`"cloud-platform/backend/internal/modules/rental"`

在公开路由区（`/miners` 部分后）：
```go
// 租赁矿机（公开查询）
rental.RegisterRoutes(minerRoutes)
```

在管理端路由区（`/admin/miners` 部分后）：
```go
// rental 模块：租赁矿机管理
rental.RegisterAdminRoutes(adminRoutes)
```

- [ ] **Step 3: 编译验证**

```bash
cd backend && go build ./cmd/api/
```

- [ ] **Step 4: 提交**

---

### Task 6: 注册 SyncTables 和 Cron

**Files:**
- Modify: `backend/internal/app/app.go`

- [ ] **Step 1: 注册 SyncTables**

在现有 SyncTables 调用中添加两行（矿机产品区域之后）：
```go
// 租赁矿机
new(rental.MinerRental),
new(rental.RentalContract),
```

引入 import：`"cloud-platform/backend/internal/modules/rental"`

- [ ] **Step 2: 注册定时任务**

在 cron 注册区末尾添加：
```go
// Rental contract expiry
cron.Register("expire_rental_contracts", 1*time.Hour, rental.ExpireRentalContracts)
```

- [ ] **Step 3: 编译验证**

```bash
cd backend && go build ./cmd/api/
```

- [ ] **Step 4: 提交**

---

### Task 7: 扩展下单流程支持租赁产品

**Files:**
- Modify: `backend/internal/modules/order/model.go`
- Modify: `backend/internal/modules/order/service.go`

- [ ] **Step 1: 在 model.go 添加 ProductType 常量**

```go
const (
	ProductTypeRentalPackage ProductType = "rental_package" // 租赁打包价
	ProductTypeRentalDaily   ProductType = "rental_daily"   // 租赁分开算
)
```

- [ ] **Step 2: 在 service.go 扩展 CreateDirectOrder**

在现有 `CreateDirectOrder` 函数开头，添加租赁产品分支：

```go
// Extract rental product type from request
if req.ProductType != "" && (req.ProductType == string(ProductTypeRentalPackage) || req.ProductType == string(ProductTypeRentalDaily)) {
	return createDirectRentalOrder(userID, req)
}
```

新增 `createDirectRentalOrder` 函数：

```go
func createDirectRentalOrder(userID int64, req *CreateDirectOrderRequest) (*OrderDetail, error) {
	rental, err := rental.GetRentalByID(req.HostedMinerID)
	// (use rental as the product source)
	// ... similar to hosted logic but using MinerRental fields
}
```

由于 rental 模块有独立的 `GetRentalByID` 和 stock check，需要 import `"cloud-platform/backend/internal/modules/rental"`。

完整的 createDirectRentalOrder 逻辑：
- 用 `rental.GetRentalByID` 获取产品
- 用 `rental.CheckRentalStock` 检查库存
- 打包价：创建 1 个 OrderItem，product_type = `rental_package`，subtotal = price × qty
- 分开算：创建 2 个 OrderItem — ① `rental_daily`（总租金 × qty）② `hosting_fee`（initial electricity × days × qty）
- 在 `CreateDirectOrderRequest` 增加字段 `ProductType` 和 `RentalMinerID`

在 model.go 扩展 `CreateDirectOrderRequest`：
```go
type CreateDirectOrderRequest struct {
	HostedMinerID   int64  `json:"hosted_miner_id"`
	RentalMinerID   int64  `json:"rental_miner_id"`
	ProductType     string `json:"product_type"`
	Quantity        int    `json:"quantity" binding:"required"`
	ElectricityDays int    `json:"electricity_days"`
	PaymentMethod   string `json:"payment_method" binding:"required"`
	PaymentNetwork  string `json:"payment_network"`
}
```

- [ ] **Step 3: 修改 finalizePaymentSuccess 添加 rental 分发**

在 `finalizePaymentSuccess` 中，对 `rental_package` 和 `rental_daily` 类型调用 `rental.AssignRentalMiners`。

- [ ] **Step 4: 编译验证**

```bash
cd backend && go build ./cmd/api/
```

- [ ] **Step 5: 提交**

---

### Task 8: 全局电费按实际运行小时扣费

**Files:**
- Modify: `backend/internal/modules/billing/cron.go`

- [ ] **Step 1: 修改 DailyElectricityDeduction 计费逻辑**

当前逻辑：`amount = c.DailyHostingFee`（固定全额）

改为：
```go
// Calculate actual runtime hours from MinerStatus snapshots
actualHours := getContractRuntimeHours(c.ID, today)
billedHours := rental.CeilHours(actualHours) // reusable ceil function
amount := c.DailyHostingFee * billedHours / 24.0
```

- [ ] **Step 2: 新增 getContractRuntimeHours 函数**

```go
// getContractRuntimeHours sums the elapsed deltas from MinerStatus snapshots
// for the given contract on the given date, accounting for miner reboots.
func getContractRuntimeHours(contractID int64, date string) float64 {
	start := date + " 00:00:00"
	end := date + " 23:59:59"

	rows, err := db.Engine().QueryString(
		`SELECT ms.elapsed, ms.created_at
		 FROM farm_miner_statuses ms
		 JOIN miner_contracts mc ON mc.resource_no = ms.miner_resource_no
		 WHERE mc.id = ? AND ms.created_at >= ? AND ms.created_at <= ?
		 ORDER BY ms.created_at ASC`,
		contractID, start, end,
	)
	if err != nil || len(rows) == 0 {
		return 24.0 // no data → assume full day
	}

	var totalSeconds float64
	var prevElapsed int64
	var prevTime time.Time

	for i, row := range rows {
		elapsed, _ := strconv.ParseInt(row["elapsed"], 10, 64)
		createdAt, _ := time.Parse("2006-01-02 15:04:05", row["created_at"])

		if i == 0 {
			prevElapsed = elapsed
			prevTime = createdAt
			continue
		}

		if elapsed < prevElapsed {
			// Reboot detected — runtime from reboot to now
			totalSeconds += float64(elapsed)
		} else {
			totalSeconds += float64(elapsed - prevElapsed)
		}
		prevElapsed = elapsed
		prevTime = createdAt
	}

	return totalSeconds / 3600.0
}
```

- [ ] **Step 3: 编译验证**

```bash
cd backend && go build ./cmd/api/
```

- [ ] **Step 4: 提交**

---

### Task 9: 前端 — API 层 + 翻译

**Files:**
- Modify: `frontend-user/lib/api.ts`
- Modify: `frontend-user/messages/en.json`
- Modify: `frontend-user/messages/zh.json`

- [ ] **Step 1: 在 api.ts 添加 rental API**

```ts
export const rentalApi = {
  list: (params?: any) => api.get('/miners/rentals', { params }),
  get: (slug: string) => api.get(`/miners/rentals/${slug}`),
}
```

- [ ] **Step 2: 添加 i18n 翻译**

在 en.json 新增命名空间 `rental`：
```json
"rental": {
  "title": "Rental Miners",
  "packageLabel": "Trial",
  "dailyLabel": "Long-term Rental",
  "days": "{days} Days",
  "packagePrice": "Package Price",
  "totalRent": "Total Rent",
  "dailyRent": "Daily Rent",
  "elecPrice": "Electricity Rate",
  "elecPrepaid": "Initial Electricity",
  "buyNow": "Rent Now",
  "soldOut": "Sold Out",
  "contractDays": "Rental Period",
  "contractStart": "Starts Immediately",
  "hostingPool": "Hosting Pool",
  "location": "Location"
}
```

zh.json 对应中文翻译。

- [ ] **Step 3: 编译验证**

```bash
cd frontend-user && npx tsc --noEmit
```

- [ ] **Step 4: 提交**

---

### Task 10: 前端 — 矿机列表页新增租赁 Tab

**Files:**
- Modify: `frontend-user/app/locale/miners/page.tsx`

- [ ] **Step 1: 添加租赁 Tab**

在现有 tab 切换逻辑中新增第三个 tab "租赁矿机"，调用 `rentalApi.list()` 获取数据。

租赁产品卡片展示：
- 打包价：`badge + 价格 + "X天体验"`
- 分开算：`badge + 总租金 + "日$xx.xx 电费另计"`

- [ ] **Step 2: 编译验证 + 提交**

---

### Task 11: 前端 — 租赁产品详情页

**Files:**
- Create: `frontend-user/app/locale/miners/rental/[id]/page.tsx`
- Create: `frontend-user/app/locale/miners/rental/[id]/page.module.css`

- [ ] **Step 1: 创建详情页**

参考 `hosted/[id]/page.tsx` 结构：
- 调用 `rentalApi.get(slug)` 获取产品
- 展示矿机参数（名称、算力、功耗等）
- 打包价：固定天数 + 一口价 + [立即购买]
- 分开算：固定天数 + 总租金 + 电费单价 + 初始电费天数选择 + [立即购买]
- "立即购买" 跳转 `/checkout` 传参 `product_type=rental_package|rental_daily`

- [ ] **Step 2: 编译验证 + 提交**

---

### Task 12: 前端 — 管理后台租赁 CRUD

**Files:**
- Create: `frontend-admin/app/main/rentals/page.tsx`

- [ ] **Step 1: 创建管理页面**

Standard Ant Design Pro CRUD 页面：
- 表格列：ID、基础矿机、类型、天数、价格/租金、库存、状态
- 类型筛选：打包价 / 分开算
- 新增/编辑表单：选择 base miner、类型、天数、定价字段

- [ ] **Step 2: 编译验证 + 提交**

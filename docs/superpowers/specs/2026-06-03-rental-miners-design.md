# 租赁矿机产品设计

**日期**: 2026-06-03
**状态**: 待实现

## 概述

新增租赁型托管矿机产品 `rental`。用户租赁矿机而非购买，租期内矿机运行，到期矿机合约终止、矿机回池。与 `hosted`（买断托管）区分。

## 产品类型

| 类型 | rental_type | 定价 | 天数 | 用途 |
|------|-------------|------|------|------|
| 打包价 | `package` | 一口价（含电费含租金） | 固定一个天数 | 引流 |
| 分开算 | `daily` | 总租金（一次性）+ 电费/kWh（按天扣） | 固定一个天数 | 长租 |

- 打包价产品到期只能转长租，不可续租
- 分开算产品到期前可续租
- 天数由管理员发布时固定，用户不可选

## 数据模型

### 新表 `miner_rentals`

```
miner_rentals
├── miner_id          # 关联基础矿机 (miners.id)
├── slug              # URL 友好标识
├── rental_type       # "package"(打包价引流) | "daily"(分开算长租)
├── days              # 固定租期天数
│
├── [打包价]          # rental_type = "package"
│   └── price         # 一口价 ($)，到期终止，无后续扣费
│
├── [分开算]          # rental_type = "daily"
│   ├── total_rent    # 总租金 ($)，一次性随订单支付
│   ├── hosting_fee   # 电费单价 ($/kWh)，用于每日扣费
│   └── hosting_daily # 日托管费 ($/天)，= hosting_fee × 功率 × 24h
│
├── available_qty     # 可租数量 (台)
├── status            # active(在租) / sold_out(售罄) / offline(下架)
├── pool              # 矿池名称
├── location          # 托管矿场位置
└── badge             # 角标标签
```

### 新表 `rental_contracts`

```
rental_contracts
├── contract_no       # 合约号
├── user_id           # 用户
├── order_id          # 关联订单
├── order_item_id     # 关联订单项
├── rental_miner_id   # 关联 miner_rentals.id
├── miner_id          # 关联基础矿机
├── rental_type       # "package" | "daily"
├── days              # 租期天数（快照）
├── start_date        # 生效时间（支付确认即生效）
├── end_date          # 到期时间
├── status            # active / expired / suspended
├── resource_no       # 关联物理矿机
│
├── [仅分开算]
│   ├── elec_price_kwh    # 电价快照
│   └── daily_hosting_fee # 日电费扣费金额
```

## 计费规则（全局变更）

电费扣费改为按实际运行小时计费：

```
当日电费 = daily_hosting_fee × min(ceil(实际运行小时), 24) / 24
```

- 实际运行小时：当日 `MinerStatus` 快照的 `Elapsed` 差值累加 ÷ 3600
- 重启时 `Elapsed` 归零，差值取新值（重启后运行时长）
- 向上取整，不超过 24 小时
- 适用于租赁 + 托管所有产品

## 业务流程

### 打包价购买

```
详情页 → [立即购买] → 结算页（一口价 + 支付方式）
→ 支付确认 → 创建 RentalContract (status=active, start_date=now)
→ 矿机即时生效，无日扣费
→ days 天后 → 定时任务到期终止，矿机回池
```

### 分开算购买

```
详情页 → [立即购买] → 结算页（总租金 + 初始电费 + 支付方式）
→ 支付确认 → 创建 RentalContract + 总租金入账 + 电费充值
→ 每日定时任务按实际运行小时扣 daily_hosting_fee
→ 余额不足 → suspend 合约
→ days 天后 → 到期终止
```

## 后端改动

### 新模块 `internal/modules/rental/`

| 文件 | 职责 |
|------|------|
| `model.go` | MinerRental, RentalContract 模型 |
| `handler.go` | 用户端列表/详情 + 管理端 CRUD 路由 |
| `service.go` | 下单分配矿机、到期处理、续租 |
| `repository.go` | DB 操作 |
| `cron.go` | 每日电费扣费 + 到期终止 |

### API

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/v1/miners/rentals` | 租赁产品列表 |
| GET | `/api/v1/miners/rentals/:slug` | 租赁产品详情 |
| GET | `/api/v1/admin/rentals` | 管理端列表 |
| POST | `/api/v1/admin/rentals` | 管理端新增 |
| PUT | `/api/v1/admin/rentals/:id` | 管理端编辑 |
| DELETE | `/api/v1/admin/rentals/:id` | 管理端删除 |

下单复用 `POST /api/v1/orders/direct`，扩展支持 `product_type: rental_package / rental_daily`。

### 全局计费改动

修改 `billing/cron.go` 的 `DailyElectricityDeduction`，从固定扣费改为按实际运行小时扣费。

## 前端改动

### 矿机列表页 `/miners`

新增第 3 个 tab「租赁矿机」

### 租赁详情页 `/miners/rental/[id]/page.tsx`（新建）

- 打包价：天数 + 一口价 + 数量 + [立即购买]
- 分开算：天数 + 总租金 + 电费单价 + 初始电费天数 + [立即购买]

### 结算页 `/checkout`

复用现有页面，适配租赁产品类型参数。

### 管理后台 `/admin/main/rentals/`（新建）

租赁产品 CRUD，含类型筛选。

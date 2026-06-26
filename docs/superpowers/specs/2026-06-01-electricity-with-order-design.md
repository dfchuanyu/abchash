# 矿机详情页 — 电费绑定下单

**日期**: 2026-06-01
**状态**: 待实现

## 概述

托管矿机购买时，要求用户必须支付一笔初始电费。电费以 10 天为颗粒度（最少 10 天，可选 20/30/60/90 天），电费与矿机合并为一个订单结算，支付后电费自动充值到用户电费账户。

## 流程

```
矿机详情页                       结算页                          支付
┌──────────────┐    ┌──────────────────────────┐    ┌──────────────┐
│ 选择数量      │    │ 矿机费用  $xxx           │    │ USDT/BTC/ETH │
│ 选择电费天数   │───▶│ 电费预付  $xxx (可调天数) │───▶│ 或钱包余额    │
│ [立即购买]    │    │ 选择支付方式              │    │              │
└──────────────┘    └──────────────────────────┘    └──────────────┘
                                                          │
                                          ┌───────────────┘
                                          ▼
                                    ┌──────────────┐
                                    │ 支付确认后     │
                                    │ 创建矿机合约   │
                                    │ 电费充值到账   │
                                    └──────────────┘
```

## 前端改动

### 1. 托管矿机详情页

**文件**: `frontend-user/app/[locale]/miners/hosted/[id]/page.tsx`

- 新增电费天数选择器（预设按钮：10/20/30/60/90 天）
- 电费小计联动：`hosting_daily × 天数 × 数量`
- 底部费用汇总（矿机 + 电费）
- 「加入购物车」保持原有行为（只加矿机）
- 新增「立即购买」按钮，跳转结算页，携带参数：`miner_id`, `quantity`, `electricity_days`

### 2. 结算页（新建）

**新文件**: `frontend-user/app/[locale]/checkout/page.tsx`

- 展示矿机信息、数量、电费天数（可在此页调整）
- 费用明细：矿机费用 / 电费预付 / 合计
- 支付方式选择（USDT/BTC/ETH/钱包余额）
- 「确认并支付」→ 调后端创建订单 → 进入现有支付流程

## 后端改动

### 3. 新增接口 `POST /api/v1/orders/direct`

跳过购物车，直接创建含矿机和电费的订单。

请求体：
```json
{
  "hosted_miner_id": 1,
  "quantity": 3,
  "electricity_days": 30,
  "payment_method": "USDT",
  "payment_network": "Tron TRC20"
}
```

处理流程：
1. 查询 HostedMiner，验证 `status=active` 且 `available_qty >= quantity`
2. 事务中：`SELECT ... FOR UPDATE` 扣减库存
3. 创建 Order
4. 插入两条 OrderItem：
   - `product_type: "hosted"` — 矿机费用
   - `product_type: "hosting_fee"` — 电费预付（`unit_price=hosting_daily, quantity=天数×数量, subtotal=电费总额`）
5. 返回 order + payment_info，复用现有支付流程

### 4. 支付确认后分发

修改 `order/service.go` 的 `finalizePaymentSuccess`：

- `hosted` item → 现有逻辑（创建 MinerContract）
- `hosting_fee` item → 调用 `electricitySvc.CreditRecharge(userID, amount, orderID)`

### 5. 新增 `CreditRecharge` 方法

**文件**: `billing/electricity_service.go`

- 获取或创建 `ElectricityAccount`
- `balance += amount`，`total_recharge += amount`
- 创建 `ElectricityRecharge` 记录（状态直接 `completed`，来源标注订单号）
- 创建 `Transaction`（类型 `electricity`，正数）

## 改动文件清单

| 层 | 文件 | 改动 |
|---|------|------|
| 前端 | `miners/hosted/[id]/page.tsx` | 新增电费天数选择器 + 立即购买按钮 |
| 前端 | `checkout/page.tsx` | 新建结算页 |
| 路由 | `router/router.go` | 新增 `POST /orders/direct` |
| 订单 handler | `order/handler.go` | 新增 `CreateDirectOrder` |
| 订单 service | `order/service.go` | 新增 `CreateDirectOrder`，修改 `finalizePaymentSuccess` |
| 电费 service | `billing/electricity_service.go` | 新增 `CreditRecharge` |

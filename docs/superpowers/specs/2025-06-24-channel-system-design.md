# 分销渠道系统 — 设计文档

2025-06-24 | abchash

## 概述

在管理后台新增分销渠道（渠道商/代理商）管理功能。管理员创建渠道商、生成推广链接，用户通过链接注册后自动归因，订单完成后按比例计算佣金。渠道商不登录系统，纯后台管理。

## 数据模型

### channels — 渠道表

| 字段 | 类型 | 说明 |
|------|------|------|
| id | bigint PK | |
| name | varchar(100) | 渠道名称，如 "深圳矿工社区" |
| code | varchar(50) unique | 唯一标识码，用于推广链接，如 "SZMINER" |
| commission_rate | decimal(6,4) | 佣金比例，如 0.05 = 5% |
| status | varchar(20) | active / disabled |
| remark | varchar(500) | 备注 |
| created_at / updated_at | timestamp | |

### channel_user_links — 渠道用户关联

| 字段 | 类型 | 说明 |
|------|------|------|
| id | bigint PK | |
| channel_id | bigint FK | |
| user_id | bigint unique | 每个用户只能属于一个渠道 |
| registered_at | timestamp | 绑定时用户注册时间 |
| created_at | timestamp | |

### channel_commissions — 佣金记录

| 字段 | 类型 | 说明 |
|------|------|------|
| id | bigint PK | |
| channel_id | bigint FK | |
| user_id | bigint | 下单用户 |
| order_id | bigint | 关联订单 |
| order_amount | decimal(14,2) | 订单金额 |
| commission_amount | decimal(14,2) | 佣金金额 |
| order_no | varchar(64) | 订单编号（冗余，方便查询） |
| created_at | timestamp | |

## 流程

### 1. 用户追踪

```
用户访问 https://abchash.com?ref=VOLC01
  → 前端存储 ref 到 localStorage
  → 注册时 POST /api/v1/auth/register body 带 ref
  → 后端：查找 channel WHERE code='VOLC01' AND status='active'
  → 找到 → INSERT channel_user_links
  → 没找到 → 忽略，正常注册
```

### 2. 佣金计算

```
订单支付确认（ConfirmPayment / ConfirmRechargePayment 之后）
  → 查 channel_user_links WHERE user_id = order.user_id
  → 找到 → 查 channel，取 commission_rate
  → INSERT channel_commissions
      commission_amount = order.paid_amount * commission_rate
```

> **注意**: 佣金基于 `order.paid_amount`（实付金额），而非 `payable_amount`（应付金额）。用户使用优惠券后实际支付减少，佣金也相应减少。

### 3. 渠道禁用

禁用后：新用户通过该渠道链接注册不再绑定，已有绑定关系保持不变，已产生的佣金不受影响。

## API

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/v1/admin/channels | 渠道列表（含统计数据） |
| POST | /api/v1/admin/channels | 创建渠道 |
| PUT | /api/v1/admin/channels/:id | 编辑渠道 |
| DELETE | /api/v1/admin/channels/:id | 删除渠道（仅无关联用户时可删） |
| GET | /api/v1/admin/channels/:id | 渠道详情（用户列表+佣金明细） |
| GET | /api/v1/admin/channels/:id/commissions | 佣金明细（分页） |

## 管理后台页面

### 渠道列表页 `/admin/channels`
- 表格：名称、标识码、推广链接、佣金比例、注册用户数、订单数、佣金总额
- 操作：新增、编辑、删除、查看详情

### 渠道创建/编辑弹窗
- 名称、标识码（创建后不可改）、佣金比例（支持小数，如 5.5）、备注

### 渠道详情页 `/admin/channels/:id`
- 顶部：渠道信息卡片 + 统计数据（注册数/订单数/佣金总额）
- 注册用户列表（用户ID、邮箱、注册时间）
- 佣金明细表（订单号、用户、订单金额、佣金金额、时间），支持日期筛选

## 不做的事
- 渠道商登录后台
- 在线提现/结算
- 多级分销
- 趋势图/导出（可后续加）

## 改动范围

| 层 | 位置 | 内容 |
|---|------|------|
| 后端 | `modules/channel/` | 新模块：model, repository, service, handler |
| 后端 | `modules/auth/` | 注册接口加 ref 参数 |
| 后端 | `modules/order/` | ConfirmPayment 后计算佣金 |
| 后端 | `transport/http/` | 注册 admin 路由 |
| 前端 | `frontend-admin/app/main/channels/` | 渠道管理页面 |
| 前端 | `frontend-admin/app/main/layout.tsx` | 侧边栏菜单 |
| 前端 | `frontend-user` | 注册页带 ref 参数 |

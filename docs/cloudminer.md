# CloudMiner — 用户业务平台详细分析

## 项目概述

CloudMiner 是 HashAltcoin 云算力平台的用户侧业务系统，提供矿机购买、挖矿策略管理、电费计费、充值提现等核心功能。采用 Rails API-only 模式，作为前端和矿场管理系统之间的业务中枢。

## 技术栈

| 组件 | 技术 |
|------|------|
| 语言 | Ruby |
| 框架 | Rails 6.0 (API-only) |
| 数据库 | MySQL |
| 缓存/会话 | Redis |
| 任务队列 | Sidekiq |
| 消息队列 | RabbitMQ (Bunny/AMQP) |
| Web 服务器 | Puma |
| 部署工具 | Capistrano |
| 监控 | New Relic |
| 邮件 | Mailgun / Gmail SMTP |
| 文件上传 | CarrierWave |
| GeoIP | MaxMind GeoIP2 |
| gRPC | BTC/DGB/ETH/TRX 钱包节点 |

## 目录结构

```
cloudminer/
├── app/
│   ├── controllers/
│   │   ├── api/v1/              # 用户 API 控制器
│   │   ├── manage_api/v1/       # 管理后台 API (/2018_manage_api/v1)
│   │   └── concerns/
│   ├── models/                  # ActiveRecord 模型
│   │   └── concerns/            # MiningFarm, MinerConf, GeoIP 等
│   ├── jobs/                    # Sidekiq 后台任务
│   ├── mailers/                 # 邮件发送 (UserMailer)
│   ├── views/                   # 邮件模板
│   ├── jsons/                   # JSON 序列化器 (web/, manage/)
│   └── uploaders/               # CarrierWave 文件上传
├── config/
│   ├── deploy/                  # Capistrano 部署配置
│   ├── initializers/            # Redis, Sidekiq, AMQP, Settings 等
│   ├── locales/                 # 国际化
│   └── environments/
├── db/
│   ├── migrate/                 # 数据库迁移
│   └── schema.rb               # 数据库结构
├── lib/
│   ├── *.proto, *_pb.rb         # gRPC Protobuf 定义
│   └── geoip.mmdb              # MaxMind GeoIP 数据库
└── test/
```

## 核心数据模型

### 用户相关

| 模型 | 说明 | 关键字段 |
|------|------|---------|
| **User** | 终端用户 | email, password, state (new/active/locked), digi_id, invitation_code |
| **AdminUser** | 管理员 | email, password |
| **Address** | 收货地址 | user_id, country, city, address |

### 矿机资源

| 模型 | 说明 | 关键字段 |
|------|------|---------|
| **Miner** | 矿机型号 (F1/F2) | power, electricity, maintenance, weight, hashrate |
| **MinerResource** | 用户持有的矿机实例 | user_id, miner_id, state (running/pause/shutdown/upgrade), ip, mac |
| **MinerStatus** | 矿机实时状态 | miner_resource_id, hashrate, pool_info |
| **MinerGroup** | 矿机分组 | user_id, name, strategy |
| **Strategy** | 挖矿策略 | coin, pool_url, username, password |

### 订单与计费

| 模型 | 说明 | 关键字段 |
|------|------|---------|
| **SalesBatch** | 可售矿机批次 | miner_id, stock, price, category |
| **Order** | 购买订单 | user_id, sales_batch_id, state (no_pay/pay/completed), amount |
| **RunningRecord** | 费用流水 | user_id, type (electricity/deposit/fee), amount |
| **CoinAccount** | 用户余额 | user_id, currency, balance |
| **Operation** | 加密货币充提 | user_id, currency (BTC/DGB/USDT), amount, state |
| **VirtualCurrency** | 充值地址 | user_id, currency, address, private_key |
| **Coupon** | 优惠券/抵扣券 | user_id, amount, state |
| **Instalment** | 分期计划 | order_id, periods, rate |

### 矿池与币种

| 模型 | 说明 | 关键字段 |
|------|------|---------|
| **Pool** | 矿池 | url, name, coin |
| **TryMiner** | 试用矿机 | user_id, state |

## API 端点

### 用户 API (`/api/v1`)

| 模块 | 端点 | 方法 | 说明 |
|------|------|------|------|
| **认证** | `/sign_in` | POST | 用户登录，返回 Bearer Token |
| | `/sign_up` | POST | 用户注册 |
| | `/logout` | DELETE | 登出 |
| | `/confirmation` | POST | 邮箱验证 |
| **密码** | `/passwords` | POST | 发送重置邮件 |
| | `/passwords/reset` | POST | 重置密码 |
| **用户** | `/users/info` | GET | 获取用户信息 |
| | `/users/change_avatar` | POST | 修改头像 |
| **订单** | `/orders` | GET/POST | 订单列表/创建 |
| | `/orders/:id/cancel` | POST | 取消订单 |
| **矿机** | `/miner_resources` | GET | 矿机列表 |
| | `/miner_resources/set_strategy` | POST | 设置策略 |
| | `/miner_resources/shutdown` | POST | 关机 |
| | `/miner_resources/start` | POST | 开机 |
| **策略** | `/strategies` | GET/POST | 策略 CRUD |
| | `/strategies/coins` | GET | 支持的币种 |
| **矿池** | `/pools` | GET/POST | 矿池管理 |
| **账单** | `/running_records` | GET | 费用流水 |
| **充提** | `/operations` | GET/POST | 充值/提现 |
| | `/operations/currencies` | GET | 支持的币种 |
| **优惠券** | `/coupons` | GET | 优惠券列表 |
| | `/coupons/recharge_electricity` | POST | 充电费 |

### 管理后台 API (`/2018_manage_api/v1`)

管理员专用接口，提供订单审核、用户管理、销售批次管理、矿机资源管理、公告管理等功能。

### 矿场通信 API（Basic Auth）

| 端点 | 方法 | 说明 |
|------|------|------|
| `/mining_farms/sync_place` | POST | 矿场同步 |
| `/miner_statuses/bind` | POST | 矿机绑定 |
| `/miner_statuses/unbind` | POST | 矿机解绑 |
| `/miner_statuses/set_strategy` | POST | 策略同步 |

## 后台任务 (Sidekiq)

| 任务 | 队列 | 触发方式 | 说明 |
|------|------|---------|------|
| **PayElectricityJob** | electricity | 每日 8:00 定时 | 计算并扣除电费/维护费 |
| **PlaceActualPowerJob** | actual_power | 每日 8:00 定时 | 统计实际功耗 |
| **AssignMinerJob** | assign_miner_queue | 订单完成触发 | 分配矿机资源给用户 |
| **SetMinerJob** | miner_config_queue | 策略变更触发 | 将策略推送到矿场 |
| **CheckOrderPayJob** | default | 异步 | 检查订单支付状态 |
| **CheckOperationJob** | default | 异步 | 确认加密货币充值 |
| **InstalmentPaymentJob** | instalment | 定时 | 分期扣款 |
| **AddTryMinerJob** | default | 异步 | 试用矿机配置 |
| **GiftMinerJob** | default | 异步 | 赠送矿机 |

## 外部服务集成

| 服务 | 用途 | 通信方式 |
|------|------|---------|
| Farm-Manage/Farm-Agent | 矿机控制与状态 | HTTP API + RabbitMQ |
| BTC/DGB/ETH/TRX 钱包节点 | 地址生成与余额查询 | gRPC |
| DigiID | DigiByte 钱包登录 | gRPC |
| Mailgun | 事务性邮件 | HTTP API |
| 腾讯云 COS | 文件存储 (STS 临时凭证) | HTTP API |
| MaxMind GeoIP2 | IP 地理位置查询 | 本地 mmdb |
| 企业微信 | 内部告警通知 | HTTP API |
| reCAPTCHA / RuCaptcha | 人机验证 | HTTP API |
| New Relic | 应用性能监控 | Agent |

## 认证与安全

- **用户认证**: Bearer Token 存储在 Redis，2小时自动过期
- **管理员认证**: 同上，独立 AdminUser 模型
- **服务间认证**: HTTP Basic Auth（固定凭证）
- **密码加密**: `SHA256 + Salt`，格式 `sha256$salt$hash`
- **验证码**: 登录/注册使用 reCAPTCHA 或 RuCaptcha
- **邮箱验证**: 注册后发送确认邮件

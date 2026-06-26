# 数据模型与关系

## 模型关系总览

```
┌──────────────────────────────────────────────────────────────────┐
│                     CloudMiner 数据模型                           │
│                                                                  │
│  User ─┬── has_many ── MinerResource ── belongs_to ── Miner     │
│         │               ├── has_one ── MinerStatus               │
│         │               └── belongs_to ── MinerGroup             │
│         │                                                        │
│         ├── has_many ── Order ── belongs_to ── SalesBatch        │
│         │               └── has_one ── Instalment                │
│         │                                                        │
│         ├── has_many ── CoinAccount                              │
│         ├── has_many ── Operation                                │
│         ├── has_many ── VirtualCurrency                          │
│         ├── has_many ── RunningRecord                            │
│         ├── has_many ── Strategy                                 │
│         ├── has_many ── Coupon                                   │
│         ├── has_many ── TryMiner                                 │
│         └── has_many ── Address                                  │
│                                                                  │
│  MinerGroup ── has_many ── MinerResource                        │
│             └── belongs_to ── Strategy                           │
│                                                                  │
│  Strategy ── belongs_to ── Pool                                 │
│                                                                  │
│  SalesBatch ── belongs_to ── Miner                              │
│                                                                  │
└──────────────────────────────────────────────────────────────────┘

┌──────────────────────────────────────────────────────────────────┐
│                    Farm-Manage 数据模型                           │
│                                                                  │
│  Farm ─┬── has_many ── IpRange                                  │
│         └── has_many ── MinerResource                            │
│                          ├── has_many ── MinerStatus             │
│                          ├── belongs_to ── Strategy              │
│                          ├── has_many ── MinerFreq               │
│                          └── has_many ── ShutdownRecord          │
│                                                                  │
│  Strategy ── belongs_to ── Coin                                 │
│                                                                  │
│  ScanTask ── has_many ── ScanResult                             │
│           └── belongs_to ── Farm                                │
│                                                                  │
│  Rootf (独立)                                                    │
│  MinerBit (独立)                                                 │
│  CorrectIpRule (独立)                                            │
│                                                                  │
└──────────────────────────────────────────────────────────────────┘
```

## CloudMiner 数据模型详解

### User（用户）

| 字段 | 类型 | 说明 |
|------|------|------|
| id | int | 主键 |
| email | string | 登录邮箱（唯一） |
| password_digest | string | SHA256+Salt 密码 |
| state | string | new / active / locked |
| username | string | 用户名 |
| avatar | string | 头像 URL |
| digi_id | string | DigiByte 钱包地址 |
| invitation_code | string | 邀请码 |
| country | string | 国家 |
| ip | string | 注册 IP |

### MinerResource（矿机资源）

| 字段 | 类型 | 说明 |
|------|------|------|
| id | int | 主键 |
| user_id | int | 所属用户 |
| miner_id | int | 矿机型号 |
| miner_group_id | int | 所属分组 |
| code | string | 矿机编号 |
| ip | string | 矿机 IP |
| mac | string | MAC 地址 |
| state | string | running / pause / shutdown / upgrade |
| farm_code | string | 矿场编号 |
| strategy | json | 当前挖矿策略 |
| started_at | datetime | 开始运行时间 |

### Order（订单）

| 字段 | 类型 | 说明 |
|------|------|------|
| id | int | 主键 |
| user_id | int | 所属用户 |
| sales_batch_id | int | 销售批次 |
| quantity | int | 购买数量 |
| amount | decimal | 总金额 |
| state | string | no_pay / pay / completed / cancelled |
| payment_method | string | 支付方式 |
| paid_at | datetime | 支付时间 |

### CoinAccount（余额账户）

| 字段 | 类型 | 说明 |
|------|------|------|
| id | int | 主键 |
| user_id | int | 所属用户 |
| currency | string | 币种 (USD/BTC/DGB 等) |
| balance | decimal | 可用余额 |
| frozen | decimal | 冻结金额 |

### RunningRecord（费用流水）

| 字段 | 类型 | 说明 |
|------|------|------|
| id | int | 主键 |
| user_id | int | 所属用户 |
| record_type | string | electricity / maintenance / deposit / fee |
| amount | decimal | 金额 |
| balance_after | decimal | 操作后余额 |
| description | string | 描述 |

### Strategy（挖矿策略）

| 字段 | 类型 | 说明 |
|------|------|------|
| id | int | 主键 |
| user_id | int | 所属用户 |
| name | string | 策略名称 |
| coin | string | 币种 |
| pool_url | string | 矿池 URL |
| pool_url2 | string | 备用矿池1 |
| pool_url3 | string | 备用矿池2 |
| username | string | 矿池用户名 |
| password | string | 矿池密码 |

## Farm-Manage 数据模型详解

### Farm（矿场）

| 字段 | 类型 | 说明 |
|------|------|------|
| id | int | 主键 |
| name | string | 矿场名称 |
| code | string | 矿场编号（唯一，用于 MQ 路由） |
| state | string | running / stopped |
| location | string | 地理位置 |

### IpRange（IP 段）

| 字段 | 类型 | 说明 |
|------|------|------|
| id | int | 主键 |
| farm_id | int | 所属矿场 |
| base_ip | string | 基础 IP (如 192.168.1) |
| begin_ip | int | 起始 IP 末段 |
| end_ip | int | 结束 IP 末段 |
| code | string | IP 段编号 |

### MinerResource（物理矿机）

| 字段 | 类型 | 说明 |
|------|------|------|
| id | int | 主键 |
| farm_id | int | 所属矿场 |
| ip | string | 矿机 IP |
| mac | string | MAC 地址 |
| code | string | 矿机编号 |
| version | string | 固件版本 |
| miner_type | string | 矿机型号 |
| state | string | unbound / bound / running / overdue / upgrade / maintain / downline |
| strategy_id | int | 当前策略 |
| error_code | string | 异常码 (dishashrate/offline/short_time/fail) |

### MinerStatus（矿机状态快照）

| 字段 | 类型 | 说明 |
|------|------|------|
| id | int | 主键 |
| miner_resource_id | int | 所属矿机 |
| ghs5s | float | 5秒平均算力 |
| ghsav | float | 总平均算力 |
| elapsed | int | 运行时长(秒) |
| accepted | int | 接受数 |
| rejected | int | 拒绝数 |
| hw | int | 硬件错误数 |
| pool_url | string | 当前矿池 |
| pool_user | string | 矿池用户名 |

### ScanTask（扫描任务）

| 字段 | 类型 | 说明 |
|------|------|------|
| id | int | 主键 |
| farm_id | int | 所属矿场 |
| ip_range_id | int | 目标 IP 段 |
| state | string | pending / running / completed |
| total_count | int | 总 IP 数 |
| scanned_count | int | 已扫描数 |

## 跨服务数据同步

### CloudMiner ↔ Farm-Manage 矿机数据映射

| CloudMiner 字段 | Farm-Manage 字段 | 同步方向 |
|----------------|-----------------|---------|
| MinerResource.code | MinerResource.code | 双向 (唯一标识) |
| MinerResource.ip | MinerResource.ip | Farm-Manage → CloudMiner |
| MinerResource.mac | MinerResource.mac | Farm-Manage → CloudMiner |
| MinerResource.state | MinerResource.state | 双向 |
| MinerStatus.hashrate | MinerStatus.ghs5s/ghsav | Farm-Manage → CloudMiner |
| Strategy (各字段) | Strategy (各字段) | CloudMiner → Farm-Manage |

数据通过矿机编号 `code` 进行关联，两个系统各自维护自己的数据库，通过 HTTP API 同步关键字段。

# Farm-Manage — 矿场管理平台详细分析

## 项目概述

Farm-Manage（内部名称 mine-farm）是矿场管理的中间层 API 服务，为矿场管理员提供矿场配置、矿机资源管理、策略下发、固件升级、扫描任务等功能。它在 CloudMiner（用户平台）和 Farm-Agent（矿场代理）之间起到桥梁作用。

## 技术栈

| 组件 | 技术 |
|------|------|
| 语言 | Ruby |
| 框架 | Rails 6.0.3.1 (API-only) |
| 数据库 | MySQL (InnoDB, utf8) |
| 缓存/会话 | Redis |
| 任务队列 | Sidekiq |
| 消息队列 | RabbitMQ (Bunny gem) |
| 状态机 | AASM |
| Web 服务器 | Puma |
| 部署工具 | Capistrano |
| 监控 | New Relic |

## 目录结构

```
farm-manage/
├── app/
│   ├── controllers/         # API 控制器
│   │   └── api/v1/          # 版本化 API
│   ├── models/              # ActiveRecord 模型
│   │   └── concerns/        # 模型关注点
│   ├── jobs/                # Sidekiq 后台任务
│   ├── jsons/               # JSON 序列化器
│   ├── mailers/             # 邮件发送 (minimal)
│   └── channels/            # ActionCable (minimal)
├── config/
│   ├── deploy/              # Capistrano 部署 (production, staging)
│   ├── initializers/        # RabbitMQ, Redis, Sidekiq, CORS
│   └── *.yml                # database, amqp, sidekiq, schedule
├── db/
│   ├── migrate/             # 数据库迁移
│   └── schema.rb            # 数据库结构
├── lib/
│   └── daemons/             # AMQP 守护进程 (Bunny 消费者)
└── miner.god                # God 进程监控
```

## 核心数据模型

### 矿场管理

| 模型 | 说明 | 关键字段 |
|------|------|---------|
| **User** | 管理员用户 | email, password, state (active/locked) |
| **Farm** | 矿场 | name, code, state (running/stopped) |
| **IpRange** | IP 段 | farm_id, base_ip, begin_ip, end_ip, code |

### 矿机资源

| 模型 | 说明 | 关键字段 |
|------|------|---------|
| **MinerResource** | 物理矿机 | ip, mac, code, version, state, strategy_id, farm_id |
| **MinerStatus** | 矿机状态快照 | miner_resource_id, hashrate, accepted, rejected, elapsed, pool_info |
| **Strategy** | 挖矿策略 | coin_id, pool_url1/2/3, username1/2/3, password1/2/3 |
| **Coin** | 支持的币种 | name, algo, freq_settings |
| **Pool** | 矿池 | name, url |

### 固件与升级

| 模型 | 说明 | 关键字段 |
|------|------|---------|
| **Rootf** | 根文件系统镜像 | version, url, checksum |
| **MinerBit** | 矿机比特流 | algo, version, checksum, url |
| **MinerFreq** | 频率覆盖 | miner_resource_id, freq, coin |

### 扫描与运维

| 模型 | 说明 | 关键字段 |
|------|------|---------|
| **ScanTask** | 扫描任务 | farm_id, ip_range_id, state |
| **ScanResult** | 扫描结果 | scan_task_id, ip, status, error_code |
| **CorrectIpRule** | IP 频率/面板规则 | ip_range, freq, panel |
| **ShutdownRecord** | 关机记录 | miner_resource_id, reason |

### 矿机资源状态机 (AASM)

```
unbound → bound → running
                → overdue
                → upgrade
                → maintain
                → downline
```

## API 端点 (`/api/v1`)

### 管理员操作

| 端点 | 方法 | 认证 | 说明 |
|------|------|------|------|
| `/sign_in` | POST | 无 | 管理员登录 |
| `/users` | GET/POST | Token + Admin | 用户列表/创建 |
| `/users/:id/lock` | POST | Token + Admin | 锁定用户 |
| `/users/:id/unlock` | POST | Token + Admin | 解锁用户 |

### 矿场管理

| 端点 | 方法 | 认证 | 说明 |
|------|------|------|------|
| `/farms` | CRUD | Token | 矿场管理 |
| `/ip_ranges` | CRUD | Token | IP 段管理 |
| `/ip_ranges/:id/scan` | POST | Token | 扫描 IP 段 |
| `/ip_ranges/:id/upgrade` | POST | Token | 升级 IP 段所有矿机 |

### 矿机资源管理

| 端点 | 方法 | 认证 | 说明 |
|------|------|------|------|
| `/miner_resources` | GET/POST | Token/Basic | 矿机列表/注册 |
| `/miner_resources/bind` | POST | Basic Auth | 矿机绑定 (Farm-Agent 调用) |
| `/miner_resources/update_conf` | POST | Basic Auth | 更新配置 (Farm-Agent 调用) |
| `/miner_resources/set_strategy` | POST | Token | 设置策略 |
| `/miner_resources/upgrade` | POST | Token | 固件升级 |

### 状态与扫描

| 端点 | 方法 | 认证 | 说明 |
|------|------|------|------|
| `/miner_statuses` | POST | Basic Auth | 接收状态上报 (Farm-Agent) |
| `/farm_scans` | CRUD | Token | 扫描任务管理 |
| `/farm_scans/upload_scan_result` | POST | Basic Auth | 接收扫描结果 (Farm-Agent) |

### 配置数据

| 端点 | 方法 | 说明 |
|------|------|------|
| `/strategies` | CRUD + open/close | 策略管理 |
| `/coins` | CRUD | 币种管理 |
| `/pools` | CRUD | 矿池管理 |
| `/rootfs` | CRUD | 固件管理 |
| `/miner_bits` | CRUD | 比特流管理 |
| `/miner_freqs` | CRUD | 频率覆盖管理 |
| `/correct_ip_rules` | CRUD | IP 规则管理 |

## RabbitMQ 消息发布

Farm-Manage 作为消息发布方，通过 RabbitMQ 向 Farm-Agent 下发指令：

| Exchange | 路由键 | 触发场景 | 消息内容 |
|----------|--------|---------|---------|
| `cloudminer.miner_upgrade` | `miner_upgrade_{farm_code}` | 管理员触发升级 | IP、类型、下载 URL |
| `cloudminer.scan_miners` | `{farm_code}_scan_miner` | 管理员发起扫描 | IP 列表 |
| `cloudminer.miner_status` | `scan_{farm_code}_miner_status` | 定时任务 (5分钟) | 运行中矿机 IP 列表 |
| `cloudminer.miner_scan_task` | `miner_{farm_code}_scan_task` | 管理员创建扫描任务 | 任务 ID、IP 列表 |

## 后台任务 (Sidekiq)

| 任务 | 频率 | 说明 |
|------|------|------|
| **MinerStatusJob** | 每 5 分钟 | 触发所有运行中矿场的状态采集 |
| **ClearMinerStatusJob** | 每 20 分钟 | 清理 7 天前的 MinerStatus 数据 |

## 与其他服务的交互

### → Farm-Agent (RabbitMQ)

Farm-Manage 发布消息到 RabbitMQ Exchange，Farm-Agent 按 `farm_code` 消费对应队列。

### ← Farm-Agent (HTTP)

Farm-Agent 通过 HTTP POST 调用 Farm-Manage API 上报数据，使用 Basic Auth 认证：
- 矿机注册: `POST /miner_resources`
- 配置更新: `POST /miner_resources/update_conf`
- 状态上报: `POST /miner_statuses`
- 扫描结果: `POST /farm_scans/upload_scan_result`

### ↔ CloudMiner (HTTP)

Farm-Manage 与 CloudMiner 双向同步：
- `upload_info` → `hashaltcoin.com/api/v1/miner_statuses/bind` 上报矿机信息
- `download_strategy` → `hashaltcoin.com/api/v1/miner_statuses/set_strategy` 拉取策略
- `down_info` → `hashaltcoin.com/api/v1/miner_statuses/unbind` 下线通知
- `sync_place` → 矿场信息同步

## 部署配置

| 配置项 | 值 |
|--------|-----|
| 应用名称 | mine-farm |
| 代码仓库 | `git@github.com:hashaltcoin/mine.git` |
| 部署路径 | `/home/ubuntu/app/mine-farm` |
| 服务器 | `119.28.178.83` (production) |
| Redis | `redis://172.16.0.4:6379/3` |
| 进程 | Puma + Sidekiq |
| 链接文件 | database.yml, settings.yml, sidekiq.yml, amqp.yml |

## 运维与监控

- **New Relic**: 应用性能监控
- **Sidekiq Web**: `/sidekiq` 任务监控面板
- **状态采集**: 每 5 分钟全量采集一次
- **数据保留**: MinerStatus 保留 7 天
- **异常码**: `dishashrate` (低算力)、`offline` (离线)、`short_time` (运行时间短)、`fail` (故障)
- **关机记录**: ShutdownRecord 追踪关机事件

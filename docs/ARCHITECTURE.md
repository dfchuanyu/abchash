# HashAltcoin 云算力平台 - 整体架构文档

## 系统概述

HashAltcoin 云算力平台是一个完整的 ASIC/GPU 矿机托管与云挖矿解决方案，由三个核心服务组成：

| 服务 | 仓库 | 技术栈 | 角色 |
|------|------|--------|------|
| **CloudMiner** | `cloudminer` | Ruby on Rails 6 (API) | 用户业务平台 — 用户购买、托管矿机，管理挖矿策略，充值提现 |
| **Farm-Manage** | `farm-manage` | Ruby on Rails 6 (API) | 矿场管理平台 — 管理员管理矿场、IP段、矿机资源、固件升级 |
| **Farm-Agent** | `farm-agent` | Go 1.13 | 矿场端代理 — 部署在矿场本地，直接控制 ASIC 矿机硬件 |

---

## 系统架构图

```
┌─────────────────────────────────────────────────────────────────────┐
│                           用户层                                     │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐               │
│  │  用户 Web/App │  │  管理员后台   │  │  矿场管理后台 │               │
│  └──────┬───────┘  └──────┬───────┘  └──────┬───────┘               │
└─────────┼─────────────────┼─────────────────┼───────────────────────┘
          │ HTTPS           │ HTTPS           │ HTTPS
          ▼                 ▼                 ▼
┌─────────────────────────────────────────────────────────────────────┐
│                         服务层                                       │
│                                                                     │
│  ┌────────────────────┐          ┌────────────────────┐             │
│  │    CloudMiner       │  HTTP   │    Farm-Manage      │             │
│  │   (Rails API)       │◄───────►│   (Rails API)       │             │
│  │                     │         │                     │             │
│  │  · 用户注册/登录     │         │  · 矿场 CRUD        │             │
│  │  · 矿机购买/订单     │         │  · IP段管理          │             │
│  │  · 挖矿策略配置      │         │  · 矿机资源管理      │             │
│  │  · 电费/维护费计费    │         │  · 策略下发          │             │
│  │  · 充值/提现         │         │  · 固件升级          │             │
│  │  · 矿机状态展示      │         │  · 扫描任务          │             │
│  └────────┬───────────┘         └────────┬───────────┘             │
│           │                              │                         │
└───────────┼──────────────────────────────┼─────────────────────────┘
            │                              │
            │                              │ RabbitMQ (AMQP)
            │                              │  · 升级指令
            │                              │  · 扫描指令
            │                              │  · 状态采集指令
            │                              ▼
┌───────────┼─────────────────────────────────────────────────────────┐
│           │              矿场层                                      │
│           │                                                         │
│           │         ┌────────────────────┐                          │
│           │         │    Farm-Agent       │                          │
│           └────────►│   (Go Agent)        │                          │
│              HTTP   │                     │                          │
│                     │  · 消费 MQ 指令      │                          │
│                     │  · 矿机发现/扫描     │                          │
│                     │  · 状态采集上报      │                          │
│                     │  · 固件升级执行      │                          │
│                     │  · 策略配置下发      │                          │
│                     └────────┬───────────┘                          │
│                              │                                      │
│                              │ HTTP/HTTPS (CGI API)                 │
│                              ▼                                      │
│                     ┌────────────────────┐                          │
│                     │  ASIC 矿机集群      │                          │
│                     │  (Blackminer F1/F2) │                          │
│                     │                     │                          │
│                     │  · get_miner_status │                          │
│                     │  · get_miner_conf   │                          │
│                     │  · set_miner_conf   │                          │
│                     │  · upgrade          │                          │
│                     │  · reboot           │                          │
│                     └────────────────────┘                          │
│                                                                     │
└─────────────────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────────────────┐
│                        基础设施层                                    │
│                                                                     │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────────────┐    │
│  │  MySQL   │  │  Redis   │  │ RabbitMQ │  │  gRPC 钱包节点    │    │
│  │          │  │          │  │          │  │ (BTC/DGB/ETH/TRX) │    │
│  └──────────┘  └──────────┘  └──────────┘  └──────────────────┘    │
│                                                                     │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐                          │
│  │ Sidekiq  │  │ Mailgun  │  │ New Relic│                          │
│  │ (定时任务) │  │ (邮件)    │  │ (APM)   │                          │
│  └──────────┘  └──────────┘  └──────────┘                          │
│                                                                     │
└─────────────────────────────────────────────────────────────────────┘
```

---

## 核心数据流

### 1. 用户购买矿机

```
用户下单 → CloudMiner 创建 Order → 支付确认 →
AssignMinerJob → 分配 MinerResource → 通知 Farm-Manage 绑定
```

### 2. 设置挖矿策略

```
用户选择币种/矿池 → CloudMiner 保存 Strategy →
SetMinerJob → HTTP 调用 Farm-Manage →
Farm-Manage 发送 RabbitMQ 消息 →
Farm-Agent 消费消息 → CGI 调用 set_miner_conf → 矿机执行
```

### 3. 矿机状态采集

```
MinerStatusJob 定时触发 → Farm-Manage 发送 MQ 指令 →
Farm-Agent 消费 → CGI 调用 get_miner_status →
Farm-Agent HTTP POST 状态数据 → Farm-Manage 保存 MinerStatus →
CloudMiner 拉取/同步状态 → 用户界面展示
```

### 4. 矿机固件升级

```
管理员触发升级 → Farm-Manage 发送 MQ 升级指令 →
Farm-Agent 消费 → 下载固件文件(SHA256校验) →
CGI 调用 upgrade → 矿机重启
```

### 5. 电费计费

```
PayElectricityJob (每日 8:00) → 遍历运行中的 MinerResource →
计算: 功率 × 运行时长 × 电价 → 从用户 USD 余额扣除 →
生成 RunningRecord → 余额不足则暂停矿机
```

---

## 服务间通信协议

### HTTP API 调用

| 调用方 | 被调用方 | 认证方式 | 用途 |
|--------|---------|---------|------|
| CloudMiner → Farm-Manage | Farm-Manage API | HTTP Basic Auth | 策略下发、矿机分配 |
| Farm-Agent → Farm-Manage | Farm-Manage API | HTTP Basic Auth | 状态上报、扫描结果、矿机注册 |
| Farm-Agent → CloudMiner | CloudMiner API | HTTP Basic Auth | 矿机绑定/解绑/状态同步 |
| Farm-Agent → ASIC 矿机 | CGI API | Digest Auth | 配置/状态/升级/重启 |

### RabbitMQ 消息队列

| Exchange | 路由 | 发布方 | 消费方 | 用途 |
|----------|------|--------|--------|------|
| `cloudminer.miner_upgrade` | `miner_upgrade_{farm_code}` | Farm-Manage | Farm-Agent | 固件/比特流/配置升级 |
| `cloudminer.scan_miners` | `{farm_code}_scan_miner` | Farm-Manage | Farm-Agent | 矿机发现扫描 |
| `cloudminer.miner_status` | `scan_{farm_code}_miner_status` | Farm-Manage | Farm-Agent | 状态采集请求 |
| `cloudminer.miner_scan_task` | `miner_{farm_code}_scan_task` | Farm-Manage | Farm-Agent | 扫描任务执行 |

### gRPC 服务

| 服务 | 端口 | 用途 |
|------|------|------|
| BTC 钱包节点 | 51051 | BTC 地址生成、余额查询 |
| DGB 钱包节点 | 51053 | DGB 地址生成 |
| ETH 钱包节点 | 9099 | ETH/USDT 地址生成 |
| TRX 钱包节点 | 19891 | TRX 地址生成 |
| DigiID | 51054 | DigiByte 钱包登录认证 |

---

## 部署架构

所有服务部署在同一台服务器 `119.28.178.83`（腾讯云），使用 Capistrano 部署：

| 服务 | 部署路径 | 进程 |
|------|---------|------|
| CloudMiner | `/home/ubuntu/app/cloudminer` | Puma + Sidekiq |
| Farm-Manage | `/home/ubuntu/app/mine-farm` | Puma + Sidekiq |
| Farm-Agent | 矿场本地 / Docker 容器 | Go 二进制 |

### 依赖服务

| 服务 | 地址 |
|------|------|
| MySQL | 本地或 `172.16.0.x` |
| Redis | `redis://172.16.0.4:6379` (多个 DB) |
| RabbitMQ | `127.0.0.1:5672` |
| gRPC 钱包节点 | `0.0.0.0:51051-51054`, `9099`, `19891` |

---

## 认证机制

| 场景 | 方式 | 详情 |
|------|------|------|
| 用户 API | Bearer Token | Token 存储在 Redis，2小时 TTL |
| 管理员 API | Bearer Token | 同上，AdminUser 模型 |
| 服务间 HTTP | HTTP Basic Auth | 固定用户名密码 |
| 矿机 CGI API | HTTP Digest Auth | 矿机内置认证 |
| DigiID 登录 | gRPC | DigiByte 钱包签名认证 |
| 密码存储 | SHA256 + Salt | `sha256$salt$hash` 格式 |

---

## 与新平台 (abchash) 的映射关系

| 旧系统模块 | 旧系统服务 | 新平台对应模块 |
|-----------|-----------|--------------|
| 用户认证 | CloudMiner | `auth` 模块 |
| 用户管理 | CloudMiner | `user` 模块 |
| 管理员功能 | CloudMiner + Farm-Manage | `admin` 模块 |
| 矿机/GPU 资源 | Farm-Manage + Farm-Agent | `resource` 模块 |
| 任务调度 (策略/状态) | Farm-Manage (MQ) + Farm-Agent | `scheduler` 模块 |
| 电费/维护费计费 | CloudMiner | `billing` 模块 |
| 充值/提现/加密货币 | CloudMiner (gRPC) | `wallet` 模块 |
| 操作日志 | 各服务 | `audit` 模块 |

---

## 子文档索引

- [CloudMiner 详细分析](./cloudminer.md) — 用户业务平台
- [Farm-Manage 详细分析](./farm-manage.md) — 矿场管理平台
- [Farm-Agent 详细分析](./farm-agent.md) — 矿场端代理
- [数据模型与关系](./data-models.md) — 数据库模型
- [API 与通信协议](./api-protocols.md) — 接口与消息协议

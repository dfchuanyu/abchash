# VolcMiner 矿场管理系统 — 技术设计文档

> 版本：v1.1  
> 日期：2026-03-13  
> 状态：已实现

---

## 1. 系统概述

VolcMiner 矿场管理系统实现了从云平台用户侧到物理矿机的全链路管控，包含三大组件：

| 组件 | 位置 | 职责 |
|------|------|------|
| **Farm API**（volcminer-manage） | `abchash/backend/cmd/farm-api/` | 矿场管理后台 API，管理矿机资源、调度任务、接收 agent 上报 |
| **volcminer-agent** | `abchash/volcminer-agent/` | 部署在矿场本地，消费 MQ 任务，直接调用矿机 CGI API |
| **Main API** | `abchash/backend/cmd/api/` | 云平台用户侧 API，通过 FarmClient 调用 Farm API |

---

## 2. 系统架构

```
┌─────────────────────────────────────────────────────────────────────┐
│                          用户侧                                      │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐              │
│  │ frontend-user│  │frontend-admin│  │ frontend-farm│              │
│  └──────┬───────┘  └──────┬───────┘  └──────┬───────┘              │
│         │ JWT              │ JWT              │ JWT                  │
└─────────┼──────────────────┼─────────────────┼─────────────────────┘
          ▼                  ▼                  ▼
┌─────────────────────────────────────────────────────────────────────┐
│                     abchash/backend                                  │
│  ┌────────────────────┐          ┌────────────────────┐            │
│  │   Main API :8080   │─AppToken→│  Farm API :8180    │            │
│  │                    │          │                    │            │
│  │ - 用户/订单/合约    │◄─────────│ - 矿场/IP段/矿机    │            │
│  │ - 策略/钱包/账单    │ FarmClient│ - 扫描/状态/事件    │            │
│  │ - 收益/电费        │          │ - 固件/升级/控制    │            │
│  └────────────────────┘          └─────────┬──────────┘            │
└────────────────────────────────────────────┼────────────────────────┘
                                              │ Publish / Consume
                                              ▼
                                    ┌──────────────────┐
                                    │    RabbitMQ       │
                                    │                  │
                                    │  Farm → Agent:   │
                                    │ - miner_upgrade  │
                                    │ - miner_status   │
                                    │ - scan_miners    │
                                    │ - miner_control  │
                                    │ - miner_network  │
                                    │                  │
                                    │  Agent → Farm:   │
                                    │ - agent_result   │
                                    │ - agent_status   │
                                    │   _report        │
                                    │ - agent_scan     │
                                    │   _result        │
                                    └────────┬─────────┘
                                              │ Consume / Publish
                                              ▼
┌─────────────────────────────────────────────────────────────────────┐
│                    volcminer-agent                                    │
│  ┌─────────────┐ ┌─────────────┐ ┌──────────────┐                 │
│  │  Jobs       │ │  MinerAPI   │ │  Reporter    │                 │
│  │             │ │  Client     │ │              │                 │
│  │ status_job  │→│ 22 CGI APIs │ │ Publish to   │                 │
│  │ scan_job    │ │             │ │ MQ queues    │                 │
│  │ upgrade_job │ │ Digest Auth │ │              │                 │
│  │ control_job │ │ Form/Multi  │ │              │                 │
│  │ network_job │ │             │ │              │                 │
│  └─────────────┘ └──────┬──────┘ └──────────────┘                 │
└──────────────────────────┼─────────────────────────────────────────┘
                           │ POST /cgi-bin/*.cgi
                           ▼
              ┌────────────────────────┐
              │   VolcMiner 物理矿机    │
              │  D1 / D1 MINI / ...    │
              └────────────────────────┘
```

---

## 3. volcminer-agent 设计

### 3.1 项目结构

```
abchash/volcminer-agent/
├── main.go                        # 入口：加载配置 → 连接 MQ → 启动 5 个消费者
├── go.mod                         # module volcminer-agent (Go 1.24)
├── config/
│   ├── config.go                  # 配置结构体 + Viper 加载
│   ├── config.yaml                # 运行时配置
│   └── logger.go                  # Zap 日志初始化
├── minerapi/                      # VolcMiner CGI API 客户端（22 个接口）
│   ├── client.go                  # HTTP 封装：Digest Auth、form-urlencoded、multipart
│   ├── types.go                   # 全部请求/响应结构体（~280 行）
│   ├── status.go                  # GetMinerStatus
│   ├── config.go                  # GetMinerConf / SetMinerConf
│   ├── network.go                 # GetNetworkInfo / SetNetworkConf
│   ├── system.go                  # GetSystemInfo / SyncTime
│   ├── control.go                 # Reboot / KillCgminer / ClearRefine / ResetConf / ChangePassword
│   ├── backup.go                  # CreateBackup
│   ├── upgrade.go                 # UpgradeFirmware / UploadConf
│   ├── monitor.go                 # GetMonitor / GetLogFileList / GetKernelLog
│   ├── led.go                     # SetLED
│   ├── diag.go                    # NetworkDiag
│   └── settings.go                # SetNoNetworkRun / Set|GetSilentReboot
├── jobs/                          # MQ 消费者
│   ├── consumer.go                # StartAll：注册 5 个队列消费者
│   ├── status_job.go              # miner_status → 批量采集 4 个查询接口 → 上报
│   ├── scan_job.go                # scan_miners → 展开 IP → GetSystemInfo → 上报
│   ├── upgrade_job.go             # miner_upgrade → minerconf/rootfs/bit/shutdown/start
│   ├── control_job.go             # miner_control → 15 种 action 分发
│   └── network_job.go             # miner_network → SetNetworkConf → 上报
├── reporter/
│   └── client.go                  # Farm API HTTP 客户端 (Basic Auth)
├── utils/
│   ├── mq.go                      # RabbitMQ 连接封装
│   ├── digest.go                  # HTTP Digest Auth 实现
│   ├── iprange.go                 # IP 范围解析与展开
│   └── concurrent.go              # 并发控制 worker pool
├── Dockerfile                     # 多阶段构建
└── Makefile
```

### 3.2 VolcMiner CGI API 映射（22 个接口）

| Go 函数 | CGI 路径 | 请求类型 | 响应类型 |
|---------|----------|---------|---------|
| `GetMinerStatus(ip)` | `get_miner_statusV1.cgi` | form-empty | JSON |
| `GetNetworkInfo(ip)` | `get_network_infoV1.cgi` | form-empty | JSON |
| `SetNetworkConf(ip, req)` | `set_network_conf.cgi` | form-data | JSON |
| `GetMinerConf(ip)` | `get_miner_confV1.cgi` | form-empty | JSON |
| `SetMinerConf(ip, conf)` | `set_miner_conf.cgi` | form-data | JSON |
| `ChangePassword(ip, cur, new)` | `passwdV1.cgi` | form-data | JSON |
| `CreateBackup(ip)` | `create_conf_backupV1.cgi` | form-empty | JSON (filename) |
| `ResetConf(ip)` | `reset_conf.cgi` | form-empty | JSON |
| `UploadConf(ip, file)` | `upload_confV1.cgi` | multipart | JSON |
| `Reboot(ip)` | `reboot.cgi` | form-empty | JSON |
| `ClearRefine(ip)` | `clear_refine.cgi` | form-empty | JSON |
| `KillCgminer(ip)` | `kill_bmminer.cgi` | form-empty | JSON |
| `UpgradeFirmware(ip, file)` | `upgradeV1.cgi` | multipart | JSON |
| `GetSystemInfo(ip)` | `get_system_infoV1.cgi` | form-empty | JSON |
| `SyncTime(ip)` | `sync_timeV1.cgi` | form-empty | JSON (time) |
| `GetMonitor(ip)` | `monitor.cgi` | form-empty | text |
| `GetLogFileList(ip)` | `get_kernel_log_file_list.cgi` | form-empty | text |
| `GetKernelLog(ip, filename)` | `get_kernel_log.cgi` | form-data | text |
| `SetLED(ip, type)` | `post_led_onoff.cgi` | form-data | text |
| `NetworkDiag(ip, type, addr)` | `network_diag.cgi` | form-data | text |
| `SetNoNetworkRun(ip, mode)` | `set_nonetworkrun_mode.cgi` | form-data | JSON |
| `Set/GetSilentReboot(ip)` | `get_silent_reboot.cgi` | form-data/empty | JSON |

### 3.3 MQ 队列与消费者

**任务队列（Farm API → Agent）— 按矿场路由**

队列命名规则：`{base}.{farm_code}`，例如 `miner_status.farm-01`。

| 基础队列名 | 实际队列示例 | 消费者 | 说明 |
|-----------|------------|--------|------|
| `miner_status` | `miner_status.farm-01` | `status_job` | 批量采集矿机状态 |
| `scan_miners` | `scan_miners.farm-01` | `scan_job` | 扫描 IP 范围发现矿机 |
| `miner_upgrade` | `miner_upgrade.farm-01` | `upgrade_job` | 配置下发、固件升级、关机/启动 |
| `miner_control` | `miner_control.farm-01` | `control_job` | 重启/LED/备份/密码/诊断等 |
| `miner_network` | `miner_network.farm-01` | `network_job` | 网络配置变更 |

Agent 根据 `farm_codes` 配置，为每个矿场的 5 个队列注册消费者。

**结果队列（Agent → Farm API）— 共享**

| 队列名 | 说明 |
|--------|------|
| `agent_result` | 任务执行结果回报 |
| `agent_status_report` | 批量矿机状态上报 |
| `agent_scan_result` | 矿机扫描结果上报 |

### 3.4 配置文件

```yaml
miner:
  username: "root"
  password: "root"
  timeout: 30
  scheme: "http"

farm_codes:                 # 本 agent 管理的矿场列表
  - "farm-01"
  - "farm-02"

max_concurrency: 20

rabbitmq:
  host: "127.0.0.1"
  port: 5672
  username: "guest"
  password: "guest"
  vhost: "/"
```

> - Agent 支持管理多个矿场，按 `farm_codes` 列表为每个矿场订阅独立的任务队列
> - Agent 与 Farm API 之间的所有通信均通过 RabbitMQ 完成，不再需要 HTTP 直连配置

---

## 4. Farm API 增强设计

### 4.1 数据模型

#### MinerResource（物理矿机资源表 `farm_miner_resources`）

| 字段 | 类型 | 说明 | 来源 |
|------|------|------|------|
| id | int64 | 主键 | 自增 |
| no | varchar(100) | 合约编号（绑定后） | 分配 |
| email | varchar(200) | 用户邮箱 | 分配 |
| contract_no | varchar(100) | 合约编号 | 分配 |
| farm_id | int64 | 所属矿场 | 扫描/注册 |
| code | varchar(50) | 矿机代码 | 扫描 |
| ip | varchar(50) | IP 地址 | agent 上报 |
| mac | varchar(50) | MAC 地址 | agent 上报 |
| status | varchar(20) | 状态（unbound/bound/maintain/...） | 业务逻辑 |
| ghs5s | decimal(20,4) | 实时算力 | agent 上报 |
| ghsav | decimal(20,4) | 平均算力 | agent 上报 |
| elapsed | int64 | 运行时长 | agent 上报 |
| error_code | int | 错误码 | agent 上报 |
| **miner_type** | varchar(100) | 矿机型号（如 "VolcMiner D1 MINI"） | get_system_infoV1 |
| **hostname** | varchar(100) | 主机名 | get_system_infoV1 |
| **power** | varchar(20) | 功率 | get_miner_statusV1 |
| **voltage** | varchar(20) | 电压 | get_miner_statusV1 |
| **current** | varchar(20) | 电流 | get_miner_statusV1 |
| **running_mode** | varchar(20) | 运行模式 | get_miner_statusV1 |
| **coin_type** | varchar(20) | 币种 | get_miner_confV1 |
| **freq** | varchar(20) | 频率 | get_miner_confV1 |
| **firmware_version** | varchar(100) | 固件版本 | get_system_infoV1 |
| **chain_info** | text | 运算板 JSON | get_miner_statusV1 |
| **fan_info** | text | 风扇 JSON | get_miner_statusV1 |
| **pool_info** | text | 矿池 JSON | get_miner_statusV1 |
| **network_conf** | text | 网络配置 JSON | get_network_infoV1 |
| heartbeat_time | datetime | 最后心跳 | agent 上报 |

> 粗体字段为本次新增的 VolcMiner 扩展字段。

#### MinerStatus（状态快照表 `farm_miner_statuses`）

| 字段 | 类型 | 说明 |
|------|------|------|
| ghs5s / ghsav | decimal(20,4) | 算力 |
| accepted / rejected / hw | int64 | 矿池统计 |
| elapsed | int64 | 运行时长 |
| **power / voltage / current** | varchar(20) | 功率/电压/电流 |
| **chain_info / fan_info** | text | 运算板/风扇 JSON |

### 4.2 RabbitMQ 队列

| 队列常量 | 实际队列名 | 方向 | 路由方式 | 说明 |
|---------|----------|------|---------|------|
| `QueueMinerUpgrade` | `miner_upgrade.{farm_code}` | Farm → Agent | 按矿场 | 配置下发/固件升级/开关机 |
| `QueueMinerStatus` | `miner_status.{farm_code}` | Farm → Agent | 按矿场 | 定时状态采集 |
| `QueueScanMiners` | `scan_miners.{farm_code}` | Farm → Agent | 按矿场 | 矿机扫描发现 |
| `QueueMinerControl` | `miner_control.{farm_code}` | Farm → Agent | 按矿场 | 运维控制操作 |
| `QueueMinerNetwork` | `miner_network.{farm_code}` | Farm → Agent | 按矿场 | 网络配置变更 |
| `QueueAgentResult` | `agent_result` | Agent → Farm | 共享 | 任务执行结果回报 |
| `QueueAgentStatusReport` | `agent_status_report` | Agent → Farm | 共享 | 批量矿机状态上报 |
| `QueueAgentScanResult` | `agent_scan_result` | Agent → Farm | 共享 | 矿机扫描结果上报 |

Agent 结果回报支持的 category：

```
minerconf, rootfs, bit, scan, shutdown, start,
network_conf, reboot, reset, backup, led, kill_cgminer,
clear_refine, sync_time, change_password, upgrade_conf,
network_diag, monitor, kernel_log, log_file_list,
set_silent_reboot, set_no_network
```

### 4.3 Farm API 路由

#### App Token 路由（Main API → Farm API）

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/miner_resources/distribute` | 为合约分配矿机 |
| POST | `/miner_resources/set_strategy` | 下发挖矿策略 |
| POST | `/miner_resources/miner_status` | 查询矿机状态 |
| POST | `/miner_resources/cloud_hashrate` | 查询算力曲线 |
| POST | `/miner_resources/shutdown` | 关机 |
| POST | `/miner_resources/start` | 启动 |
| POST | `/miner_resources/transfer_miner` | 转移矿机 |

#### Agent Basic Auth 路由（Agent → Farm API）

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/miner_resources` | 注册/更新矿机 |
| POST | `/miner_resources/update_conf` | 更新矿机配置 |
| POST | `/miner_statuses` | 单条状态上报 |

> 注：批量状态上报、扫描结果上传、任务结果回报已迁移至 RabbitMQ 通信，不再通过 HTTP 路由。

#### Admin JWT 路由（frontend-farm → Farm API）

| 方法 | 路径 | 说明 |
|------|------|------|
| CRUD | `/admin/farms` | 矿场管理 |
| CRUD | `/admin/ip_ranges` | IP 段管理 |
| GET | `/admin/miners` | 矿机列表（分页） |
| GET | `/admin/miners/:id` | 矿机详情 |
| GET | `/admin/miners/:id/statuses` | 状态历史 |
| GET | `/admin/miners/:id/hashrate_curve` | 算力曲线 |
| GET | `/admin/miners/:id/events` | 配置变更事件 |
| POST | `/admin/miners/:id/upgrade` | 固件升级 |
| POST | `/admin/miners/:id/reboot` | 重启 |
| POST | `/admin/miners/:id/reset` | 恢复出厂 |
| POST | `/admin/miners/:id/led` | LED 开关 |
| POST | `/admin/miners/:id/kill_cgminer` | 杀掉 cgminer |
| POST | `/admin/miners/:id/clear_refine` | 清除自适应 |
| POST | `/admin/miners/:id/sync_time` | 同步时间 |
| POST | `/admin/miners/:id/backup` | 生成备份 |
| POST | `/admin/miners/:id/upload_conf` | 上传配置 |
| POST | `/admin/miners/:id/set_network` | 设置网络 |
| POST | `/admin/miners/:id/change_password` | 修改密码 |
| POST | `/admin/miners/:id/network_diag` | 网络诊断 |
| POST | `/admin/miners/:id/set_silent_reboot` | 设置静默恢复 |
| POST | `/admin/miners/:id/set_no_network` | 设置无网络运行 |
| GET | `/admin/miners/:id/monitor` | 系统监控 |
| GET | `/admin/miners/:id/logs` | 日志文件列表 |
| GET | `/admin/miners/:id/logs/:filename` | 日志内容 |
| POST | `/admin/miners/batch_reboot` | 批量重启 |
| POST | `/admin/miners/batch_config` | 批量配置 |
| POST | `/admin/miners/batch_upgrade` | 批量升级 |
| POST | `/admin/farms/:id/scan` | 触发矿机扫描 |
| GET | `/admin/dashboard` | 仪表盘 |

### 4.4 Strategy 模型增强

Strategy 新增字段：

| 字段 | 类型 | 对应矿机参数 | 说明 |
|------|------|-------------|------|
| `Freq` | varchar(20) | `_bb_freq` | 工作频率 |
| `RunMode` | varchar(10) | `_bb_runmode` | 运行模式（0=正常） |
| `Voltage` | varchar(20) | `_bb_voltage_customize_value` | 自定义电压 |
| `SramVoltage` | varchar(10) | `_bb_ema` | 自定义内存参数 |
| `FanCustomize` | varchar(10) | `_bb_fan_customize_switch` | 是否自定义风扇 |
| `FanFront` | varchar(10) | `_bb_fan_customize_value_front` | 前风扇转速% |
| `FanBack` | varchar(10) | `_bb_fan_customize_value_back` | 后风扇转速% |

`BuildMinerConf()` 输出完整的 `set_miner_conf.cgi` 请求参数 map。

### 4.5 FarmClient 扩展

新增方法供 Main API 调用：

| 方法 | 说明 |
|------|------|
| `GetMinerDetailStatus(resourceNo)` | 获取包含 chains/fan/pools 的完整状态 |
| `RebootMiner(resourceNo)` | 远程重启 |
| `SetMinerNetwork(resourceNo, conf)` | 修改网络配置 |

---

## 5. 端到端数据流

### 5.1 用户设置策略 → 矿机生效

```
frontend-user
  → POST /api/v1/contracts/:id/set-strategy
  → Main API: strategy.BuildMinerConf()
  → farmclient.SetStrategy(resourceNo, minerConf)
  → Farm API: CreateMinerEvent + UpdateMinerResource
  → RabbitMQ: Publish "miner_upgrade" {category:"minerconf", strategy_data:"..."}
  → volcminer-agent: consume → SetMinerConf(ip, conf)
  → POST /cgi-bin/set_miner_conf.cgi → VolcMiner
  → reporter.ReportTaskResult() → MQ "agent_result"
  → Farm API consumer → handleMinerConfResult() → 更新 MinerResource
```

### 5.2 定时状态采集 → 用户查看算力

```
Farm API Cron (每 10 分钟)
  → ScanFarmMiners() → 展开所有 IP 范围
  → RabbitMQ: Publish "miner_status" {ips:[{begin_ip, end_ip}], farm_code}
  → volcminer-agent: consume → 并发 (max_concurrency=20)
    → GetMinerStatus(ip)  → 算力/功率/矿池/运算板/风扇
    → GetSystemInfo(ip)   → 型号/MAC/固件版本
    → GetMinerConf(ip)    → 币种/频率
    → GetNetworkInfo(ip)  → 网络配置
  → reporter.ReportMinerStatuses() → MQ "agent_status_report"
  → Farm API consumer → 更新 MinerResource + 插入 MinerStatus 快照
  → frontend-user: 通过 Main API → farmclient.GetMinerStatus() 查询
```

### 5.3 管理员扫描矿机 → 发现入库

```
frontend-farm
  → POST /api/v1/admin/farms/:id/scan
  → Farm API: InitiateScanTask() → 创建 ScanTask
  → RabbitMQ: Publish "scan_miners" {ips:[...], scan_task_id}
  → volcminer-agent: consume → 展开 IP → 并发 GetSystemInfo(ip)
  → reporter.ReportScanResults() → MQ "agent_scan_result"
  → Farm API consumer → CreateScanResult + 自动注册 MinerResource (MAC 去重)
```

### 5.4 管理员远程操作

```
frontend-farm
  → POST /api/v1/admin/miners/:id/reboot
  → Farm API: ControlMiner(id, "reboot", nil)
  → RabbitMQ: Publish "miner_control" {ip, action:"reboot"}
  → volcminer-agent: consume → minerapi.Reboot(ip)
  → POST /cgi-bin/reboot.cgi → VolcMiner
  → reporter.ReportTaskResult({category:"reboot", success:true}) → MQ "agent_result"
  → Farm API consumer → handleGenericResult() → 日志记录
```

---

## 6. 定时任务

| 任务 | 频率 | 函数 | 说明 |
|------|------|------|------|
| `periodic_status_scan` | 10 分钟 | `farm.PeriodicStatusScan` | 对所有 running 矿场发布状态采集 |
| `detect_offline_miners` | 5 分钟 | `farm.DetectOfflineMiners(15min)` | 心跳超时 15 分钟标记为 maintain |
| `clean_old_statuses` | 24 小时 | `farm.CleanOldStatuses(30)` | 删除 30 天前的状态快照 |

---

## 7. 认证机制

| 调用方向 | 认证方式 | 凭据 |
|---------|---------|------|
| frontend → Main API | JWT | 用户登录获取 |
| frontend-farm → Farm API | JWT | 管理员登录获取 |
| Main API → Farm API | App Token | `Authorization: <app_token>` |
| Agent ↔ Farm API | RabbitMQ | AMQP 账号密码（共享 MQ 实例） |
| Agent → VolcMiner | HTTP Digest | `root` / 配置密码 |

---

## 8. 技术栈

| 组件 | 技术 |
|------|------|
| 语言 | Go 1.24 |
| Web 框架 | Gin |
| ORM | XORM (MySQL) |
| 消息队列 | RabbitMQ (amqp091-go) |
| 缓存 | Redis |
| HTTP 客户端 | go-resty/v2 |
| 配置管理 | Viper |
| 日志 | Zap |
| 部署 | Docker |

---

## 9. 已修复的历史问题

1. **IP 范围生成** — `generateIPs(beginIP, endIP)` 原先只返回 `[beginIP, endIP]` 两个元素，现已实现完整的 IP 逐一展开（基于 uint32 转换）。

2. **算力曲线** — `GetHashrateCurve` 在 farm 层已实现但未暴露到 HTTP handler，现已添加 `GET /admin/miners/:id/hashrate_curve?hours=24` 路由。

3. **Agent 结果处理** — `handleMinerConfResult` 原先仅记录日志，现已实现更新 MinerResource 的 status/error_code 到数据库。

4. **矿机扫描自动注册** — 扫描结果上传时自动按 MAC/IP 去重注册新发现的矿机。

5. **云端算力查询** — `handleCloudHashrate` 现在支持传入 `hours` 参数返回历史算力曲线数据。

---

## 10. 代码量统计

| 模块 | 文件数 | 代码行数 |
|------|--------|---------|
| volcminer-agent | 27 个 .go 文件 | ~2,100 行 |
| Farm API 增强 | 9 个 .go 文件 | ~3,100 行 |
| **合计** | **36 个文件** | **~5,200 行** |

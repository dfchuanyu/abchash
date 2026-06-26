# Farm-Agent — 矿场端代理详细分析

## 项目概述

Farm-Agent 是部署在矿场本地的 Go 语言代理程序，负责接收来自 Farm-Manage 的指令，直接与 ASIC 矿机硬件交互。它是整个系统中唯一直接接触物理矿机的组件，承担矿机发现、状态采集、策略配置和固件升级等关键职责。

## 技术栈

| 组件 | 技术 |
|------|------|
| 语言 | Go 1.13 |
| HTTP 客户端 | go-resty v2.3.0 |
| 消息队列 | streadway/amqp v1.0.0 (RabbitMQ) |
| 日志 | logrus v1.6.0 |
| 构建产物 | 静态链接 ELF 64-bit 可执行文件 |
| 容器化 | Docker (Ubuntu 22.04) |

## 目录结构

```
farm-agent/
├── main.go                 # 入口，启动 4 个 goroutine 消费者
├── config.json             # 运行时配置
├── config.json.example     # 配置示例
├── go.mod / go.sum         # Go Modules 依赖
├── Dockerfile              # Docker 构建
├── farm-agent              # 预编译二进制
│
├── config/                 # 配置管理
│   ├── config.go           # JSON 配置解析，Config 结构体
│   └── logger.go           # logrus 日志封装
│
├── miner_api/              # 矿机设备 API
│   └── miner.go            # 矿机 CGI 接口调用
│
├── center_service/         # 中心服务 API
│   └── api.go              # Farm-Manage / CloudMiner HTTP 客户端
│
├── jobs/                   # RabbitMQ 任务消费者
│   ├── upgrade.go          # 固件升级任务
│   ├── scan.go             # 矿机发现任务
│   ├── miner_status.go     # 矿机状态采集任务
│   └── scan_task.go        # 扫描任务执行
│
├── service/                # 业务逻辑
│   └── upgrade.go          # 文件下载、校验、缓存
│
├── utils/                  # 工具函数
│   ├── mq.go               # RabbitMQ 连接管理（自动重连）
│   ├── ipformat.go         # IP 范围解析 (192.168.1.1-10)
│   ├── string.go           # 字符串工具
│   └── digest.go           # HTTP Digest 认证
│
└── downloads/              # 固件文件本地缓存
    ├── rootfs/             # 根文件系统
    └── bits/               # 比特流文件 (按 code/algo 分目录)
```

## 核心架构

### 启动流程

```
main.go → agentMain()
  ├── 加载 config.json
  ├── 连接 RabbitMQ (amqp://hashalt:***@{mq_host}/)
  └── 启动 4 个 goroutine 消费者:
      ├── jobs.ReciveUpgradeJobs()     # 固件升级
      ├── jobs.ScanMiner()             # 矿机发现
      ├── jobs.MinerStatusTasks()      # 状态采集
      └── jobs.MinerScanTask()         # 扫描任务
```

### 消息队列消费

| 消费者 | Exchange | Queue | 消息内容 |
|--------|----------|-------|---------|
| **ReciveUpgradeJobs** | `cloudminer.miner_upgrade` | `miner_upgrade_{farm_code}` | IP、升级类型 (rootfs/bit/minerconf)、下载 URL |
| **ScanMiner** | `cloudminer.scan_miners` | `{farm_code}_scan_miner` | IP 列表，发现矿机并注册 |
| **MinerStatusTasks** | `cloudminer.miner_status` | `scan_{farm_code}_miner_status` | IP 列表，采集状态并上报 |
| **MinerScanTask** | `cloudminer.miner_scan_task` | `miner_{farm_code}_scan_task` | 扫描任务 ID、IP 列表 |

### 矿机 CGI API 调用

Farm-Agent 通过矿机内置的 HTTP CGI 接口控制硬件：

| CGI 端点 | 方法 | 说明 |
|----------|------|------|
| `/cgi-bin/get_miner_status.cgi` | GET | 算力、接受/拒绝、运行时长、矿池信息 |
| `/cgi-bin/get_miner_conf.cgi` | GET | 矿池配置、频率、电压、板级频率 |
| `/cgi-bin/get_system_info.cgi` | GET | 矿机型号、MAC、IP、固件版本 |
| `/cgi-bin/get_coin_freq.cgi` | GET | 支持的币种/算法 |
| `/cgi-bin/set_miner_conf.cgi` | POST | 设置矿池、频率、风扇等配置 |
| `/cgi-bin/upgrade.cgi` | POST | 上传固件/比特流 |
| `/cgi-bin/reboot.cgi` | GET | 重启矿机 |
| `/cgi-bin/remove_coin.cgi` | POST | 移除算法 |

认证方式：默认无认证，矿机返回 401 时自动使用 HTTP Digest Auth。

### 中心服务 API 调用

Farm-Agent 主动调用 Farm-Manage / CloudMiner 的 HTTP API 上报数据：

| 端点 | 方法 | 说明 |
|------|------|------|
| `{center_url}/miner_statuses` | POST | 上报矿机状态 |
| `{center_url}/miner_resources` | POST | 注册新发现的矿机 |
| `{center_url}/miner_resources/update_conf` | POST | 更新矿机配置 |
| `{center_url}/farm_scans/upload_scan_result` | POST | 上报扫描结果 |

认证方式：HTTP Basic Auth + TLS (InsecureSkipVerify)。

## 配置文件

```json
{
  "username": "root",
  "password": "...",
  "timeout": 80,
  "farm_code": "home",
  "max_count": 20,
  "mq_host": "127.0.0.1:5672",
  "api_schema": "https",
  "center_server": {
    "url": "https://farm.hashaltcoin.com/api",
    "username": "hashaltcoin",
    "password": "..."
  }
}
```

| 字段 | 说明 |
|------|------|
| `farm_code` | 矿场标识，用于 MQ 队列路由和 API 标识 |
| `max_count` | 并发扫描/状态采集的最大 goroutine 数 |
| `mq_host` | RabbitMQ 地址 |
| `api_schema` | 矿机 CGI 使用 http 或 https |
| `timeout` | HTTP 请求超时(秒) |
| `center_server` | 中心服务连接信息 |

## 关键业务流程

### 矿机发现 (Scan)

```
MQ 消息 (IP 列表) → ScanMiner 消费
  → 并发遍历 IP (max_count 限制)
  → CGI get_system_info → 获取型号、MAC、版本
  → HTTP POST center_server/miner_resources → 注册矿机
```

### 状态采集 (Status)

```
MQ 消息 (IP 列表) → MinerStatusTasks 消费
  → 并发遍历 IP
  → CGI get_miner_status + get_miner_conf → 算力、矿池、配置
  → HTTP POST center_server/miner_statuses → 上报状态
```

### 固件升级 (Upgrade)

```
MQ 消息 (IP, 类型, URL) → ReciveUpgradeJobs 消费
  → 下载固件到 downloads/ (SHA256 校验，失败重试3次)
  → 类型判断:
    ├── rootfs: CGI upgrade → reboot
    ├── bit: CGI remove_coin (可选) → CGI upgrade
    └── minerconf: CGI set_miner_conf
```

### 策略配置 (Set Miner Conf)

```
MQ 消息 (IP, 配置参数) → ReciveUpgradeJobs 消费 (minerconf 类型)
  → CGI set_miner_conf → 设置矿池 URL、用户名、密码、频率等
```

## 容错机制

- **MQ 自动重连**: `utils/mq.go` 实现连接断开自动重连
- **文件下载重试**: 最多重试 3 次，SHA256 校验确保完整性
- **文件缓存**: 已下载的固件缓存到本地 `downloads/` 目录
- **Digest Auth 回退**: CGI 调用返回 401 时自动使用 Digest 认证
- **并发控制**: `max_count` 限制同时操作的矿机数量

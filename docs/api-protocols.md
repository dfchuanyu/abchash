# API 与通信协议

## 通信协议总览

```
┌─────────────────────────────────────────────────────────────────────┐
│                                                                     │
│  CloudMiner ──── HTTP/REST ────► Farm-Manage                       │
│       │              (Basic Auth)      │                            │
│       │                                │                            │
│       │                                │ RabbitMQ (AMQP)            │
│       │                                │ 4 个 Exchange/Queue        │
│       │                                ▼                            │
│       │                           Farm-Agent                       │
│       │              HTTP/REST         │                            │
│       ◄──────────── (Basic Auth) ──────┘                            │
│                                        │                            │
│                                        │ HTTP/HTTPS (CGI)           │
│                                        │ (Digest Auth)              │
│                                        ▼                            │
│                                   ASIC 矿机                        │
│                                                                     │
│  CloudMiner ──── gRPC ────► 钱包节点 (BTC/DGB/ETH/TRX)             │
│                                                                     │
└─────────────────────────────────────────────────────────────────────┘
```

---

## 一、CloudMiner 用户 API

**基础路径**: `/api/v1`
**认证**: Bearer Token（Redis 存储，2小时 TTL）
**内容类型**: `application/json`

### 1.1 认证接口

#### POST `/sign_in` — 用户登录

请求:
```json
{
  "email": "user@example.com",
  "password": "password123",
  "captcha": "abc123"
}
```

响应:
```json
{
  "token": "bearer_token_string",
  "user": {
    "id": 1,
    "email": "user@example.com",
    "username": "user1",
    "state": "active"
  }
}
```

#### POST `/sign_up` — 用户注册

请求:
```json
{
  "email": "user@example.com",
  "password": "password123",
  "password_confirmation": "password123",
  "invitation_code": "INV123"
}
```

### 1.2 矿机资源接口

#### GET `/miner_resources` — 矿机列表

响应:
```json
{
  "miner_resources": [
    {
      "id": 1,
      "code": "F1-001",
      "miner_type": "Blackminer F1",
      "state": "running",
      "ip": "192.168.1.100",
      "hashrate": "1.5 GH/s",
      "pool": "stratum+tcp://pool.example.com:3333",
      "coin": "DGB",
      "started_at": "2024-01-01T00:00:00Z"
    }
  ]
}
```

#### POST `/miner_resources/set_strategy` — 设置挖矿策略

请求:
```json
{
  "miner_resource_ids": [1, 2, 3],
  "strategy_id": 5
}
```

### 1.3 订单接口

#### POST `/orders` — 创建订单

请求:
```json
{
  "sales_batch_id": 1,
  "quantity": 5,
  "payment_method": "btc"
}
```

### 1.4 充值提现接口

#### GET `/operations/currencies` — 获取支持的币种

响应:
```json
{
  "currencies": [
    { "code": "BTC", "name": "Bitcoin", "address": "1A1zP1..." },
    { "code": "DGB", "name": "DigiByte", "address": "D..." },
    { "code": "USDT", "name": "Tether (ERC20)", "address": "0x..." }
  ]
}
```

---

## 二、CloudMiner 管理后台 API

**基础路径**: `/2018_manage_api/v1`
**认证**: Bearer Token（AdminUser）

提供订单审核、用户管理、销售批次、矿机资源、公告、国家、优惠券等管理功能，接口结构与用户 API 类似。

---

## 三、Farm-Manage API

**基础路径**: `/api/v1`
**认证**: Bearer Token（管理员）/ HTTP Basic Auth（服务间）

### 3.1 矿场管理

#### GET `/farms` — 矿场列表

响应:
```json
{
  "farms": [
    {
      "id": 1,
      "name": "深圳矿场",
      "code": "sz001",
      "state": "running",
      "miner_count": 150
    }
  ]
}
```

#### POST `/ip_ranges/:id/scan` — 扫描 IP 段

触发 Farm-Agent 扫描指定 IP 段的矿机。发送 RabbitMQ 消息到 `cloudminer.scan_miners` exchange。

### 3.2 矿机资源接口 (Farm-Agent 调用)

**认证**: HTTP Basic Auth

#### POST `/miner_resources` — 注册矿机

Farm-Agent 发现新矿机后调用:
```json
{
  "ip": "192.168.1.100",
  "mac": "AA:BB:CC:DD:EE:FF",
  "code": "F1-001",
  "miner_type": "Blackminer F1",
  "version": "1.2.3",
  "farm_code": "sz001"
}
```

#### POST `/miner_statuses` — 上报矿机状态

Farm-Agent 采集状态后调用:
```json
{
  "miner_statuses": [
    {
      "code": "F1-001",
      "ghs5s": 1.52,
      "ghsav": 1.48,
      "elapsed": 86400,
      "accepted": 15000,
      "rejected": 5,
      "hw": 0,
      "pool_url": "stratum+tcp://pool.example.com:3333",
      "pool_user": "worker1",
      "farm_code": "sz001"
    }
  ]
}
```

#### POST `/farm_scans/upload_scan_result` — 上报扫描结果

```json
{
  "scan_task_id": 1,
  "results": [
    {
      "ip": "192.168.1.100",
      "status": "online",
      "miner_type": "Blackminer F1",
      "mac": "AA:BB:CC:DD:EE:FF"
    },
    {
      "ip": "192.168.1.101",
      "status": "offline",
      "error_code": "timeout"
    }
  ]
}
```

---

## 四、RabbitMQ 消息协议

### 连接信息

```
Host: 127.0.0.1:5672
User: hashalt
VHost: /
```

### 4.1 矿机升级消息

**Exchange**: `cloudminer.miner_upgrade` (fanout)
**Queue**: `miner_upgrade_{farm_code}`

消息体:
```json
{
  "ip": "192.168.1.100",
  "type": "rootfs",
  "url": "https://files.example.com/rootfs_v1.2.tar.gz",
  "checksum": "sha256:abcdef...",
  "farm_code": "sz001"
}
```

升级类型:
- `rootfs` — 根文件系统升级，升级后自动重启
- `bit` — 比特流/算法升级
- `minerconf` — 矿机配置更新（策略变更）

### 4.2 矿机扫描消息

**Exchange**: `cloudminer.scan_miners` (fanout)
**Queue**: `{farm_code}_scan_miner`

消息体:
```json
{
  "ips": "192.168.1.1-254",
  "farm_code": "sz001"
}
```

IP 格式支持:
- 范围: `192.168.1.1-254`
- 列表: `192.168.1.1;192.168.1.2;192.168.1.3`
- 单个: `192.168.1.100`

### 4.3 状态采集消息

**Exchange**: `cloudminer.miner_status` (fanout)
**Queue**: `scan_{farm_code}_miner_status`

消息体:
```json
{
  "ips": ["192.168.1.100", "192.168.1.101", "192.168.1.102"],
  "farm_code": "sz001"
}
```

### 4.4 扫描任务消息

**Exchange**: `cloudminer.miner_scan_task` (fanout)
**Queue**: `miner_{farm_code}_scan_task`

消息体:
```json
{
  "scan_task_id": 1,
  "ips": "192.168.1.1-50",
  "farm_code": "sz001"
}
```

---

## 五、矿机 CGI API

矿机内置 HTTP 服务器，通过 CGI 接口提供管理功能。

**协议**: HTTP 或 HTTPS（由 `api_schema` 配置决定）
**认证**: 无 / HTTP Digest Auth（矿机返回 401 时自动切换）
**超时**: 可配置（默认 80 秒）

### 5.1 查询接口

#### GET `/cgi-bin/get_miner_status.cgi` — 矿机状态

响应示例:
```json
{
  "STATUS": {
    "ghs5s": "1.52",
    "ghsav": "1.48",
    "elapsed": 86400,
    "accepted": 15000,
    "rejected": 5,
    "hw": 0
  },
  "POOLS": [
    {
      "url": "stratum+tcp://pool.example.com:3333",
      "user": "worker1",
      "status": "Alive"
    }
  ]
}
```

#### GET `/cgi-bin/get_miner_conf.cgi` — 矿机配置

响应示例:
```json
{
  "pools": [
    {
      "url": "stratum+tcp://pool.example.com:3333",
      "user": "worker1",
      "pass": "x"
    }
  ],
  "coin-type": "DGB",
  "freq": "600",
  "board_freqs": ["600", "600", "600"],
  "sram_volt": "0.72"
}
```

#### GET `/cgi-bin/get_system_info.cgi` — 系统信息

响应:
```json
{
  "minertype": "Blackminer F1",
  "macaddr": "AA:BB:CC:DD:EE:FF",
  "ipaddress": "192.168.1.100",
  "version": "1.2.3"
}
```

### 5.2 配置接口

#### POST `/cgi-bin/set_miner_conf.cgi` — 设置配置

支持两种格式：

Form 表单格式:
```
_ant_pool1url=stratum+tcp://pool.example.com:3333
_ant_pool1user=worker1
_ant_pool1pw=x
_ant_freq=600
_ant_coin_type=DGB
```

JSON 格式 (ASIC 矿机):
```json
{
  "pools": [
    {"url": "stratum+tcp://pool.example.com:3333", "user": "worker1", "pass": "x"}
  ],
  "coin-type": "DGB",
  "freq": "600"
}
```

### 5.3 固件接口

#### POST `/cgi-bin/upgrade.cgi` — 固件升级

Content-Type: `multipart/form-data`

表单字段:
- `datafile` — 固件文件 (rootfs tar.gz 或 bit 文件)

#### GET `/cgi-bin/reboot.cgi` — 重启矿机

#### POST `/cgi-bin/remove_coin.cgi` — 移除算法

请求:
```
coin=DGB
```

---

## 六、gRPC 钱包节点

CloudMiner 通过 gRPC 与加密货币钱包节点通信，用于生成充值地址和查询余额。

| 服务 | 端口 | Protobuf 定义 |
|------|------|--------------|
| BTC 钱包 | 51051 | `lib/bch.proto` |
| DGB 钱包 | 51053 | `lib/dgb.proto` |
| ETH 钱包 | 9099 | - |
| TRX 钱包 | 19891 | `lib/trx.proto` |
| DigiID 认证 | 51054 | `lib/digiid.proto` |

### 主要 RPC 方法

```protobuf
service WalletService {
  rpc GenerateAddress(AddressRequest) returns (AddressResponse);
  rpc GetBalance(BalanceRequest) returns (BalanceResponse);
  rpc SendTransaction(SendRequest) returns (SendResponse);
}
```

---

## 七、服务间认证汇总

| 调用链路 | 认证方式 | 凭证 |
|---------|---------|------|
| 用户 → CloudMiner | Bearer Token | Redis 存储，2小时 TTL |
| 管理员 → CloudMiner | Bearer Token | AdminUser 专用 |
| 管理员 → Farm-Manage | Bearer Token | Redis 存储 |
| Farm-Agent → Farm-Manage | HTTP Basic Auth | `hashaltcoin` / `gAFDm5G5nBvz8E7P2sBLvmU3` |
| Farm-Agent → CloudMiner | HTTP Basic Auth | `hashaltcoin` / `SZTpWKFDzeWjY25b` |
| CloudMiner → Farm-Manage | HTTP Basic Auth | 配置文件定义 |
| Farm-Agent → ASIC 矿机 | Digest Auth (按需) | `config.json` 中的 username/password |

---

## 八、错误处理约定

### HTTP API 错误响应

```json
{
  "error": {
    "code": 401,
    "message": "Unauthorized"
  }
}
```

### 矿机状态异常码

| 错误码 | 说明 | 触发条件 |
|--------|------|---------|
| `dishashrate` | 算力异常 | 实际算力低于预期 |
| `offline` | 离线 | 矿机无响应 |
| `short_time` | 运行时间过短 | 矿机频繁重启 |
| `fail` | 故障 | 矿机硬件故障 |
| `timeout` | 超时 | 扫描/状态采集超时 |

# VolcMiner Agent 部署指南

## 概述

VolcMiner Agent 是部署在矿场本地的代理程序，负责：
- 与矿机通信（配置下发、状态采集、固件升级、远程控制等）
- 通过 RabbitMQ 与中心平台双向通信
- 定期上报心跳，保持在线状态

**架构关系：**

```
┌─────────────────────────┐          ┌──────────────┐
│   ABCHash 平台 (云端)    │          │  矿场本地网络  │
│                         │          │              │
│  Backend ◄──RabbitMQ──► │ ◄──MQ──► │  Agent       │
│                         │          │    │         │
│  管理后台 (Admin UI)     │          │    ├─ 矿机1   │
│    └─ 矿场管理           │          │    ├─ 矿机2   │
│    └─ Agent 管理         │          │    └─ 矿机N   │
└─────────────────────────┘          └──────────────┘
```

**Agent 支持的功能：**
- 矿机扫描发现（IP 范围扫描）
- 矿机状态采集（算力、温度、风扇、功耗、矿池等）
- 矿池/频率/运行模式配置下发
- 固件升级（rootfs / bit）
- 远程控制（重启、停机、启动、LED、改密码、时间同步等）
- 网络配置（DHCP / 静态 IP）
- 网络诊断（ping / traceroute / nslookup）
- 配置备份与恢复
- 日志获取

## 前置条件

- Go 1.20+ 编译环境（或直接使用预编译二进制）
- Agent 所在服务器能访问平台 API（HTTPS 443）
- Agent 所在服务器能访问平台 RabbitMQ 端口（默认 5672）
- Agent 所在服务器与矿机在同一局域网内

## 第一步：在管理后台创建 Agent

1. 登录管理后台：`https://your-domain.com/admin`
2. 进入 **矿场管理 → Agent 管理**
3. 点击 **添加 Agent**：
   - **Agent ID**：给 Agent 起一个唯一标识（如 `agent-sz-01`）
   - **名称**：描述性名称（如 `深圳矿场-1号机房`）
   - **区域**：所在区域（如 `shenzhen`）
   - **关联矿场**：选择该 Agent 需要管理的矿场
4. 创建成功后，系统会显示 **Agent Token**，格式类似：
   ```
   agt_a1b2c3d4e5f6...
   ```
   > **重要：请立即复制保存此 Token，后续不再显示完整内容。**

## 第二步：编译 Agent

```bash
cd volcminer-agent

# Linux amd64（服务器常用）
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o volcminer-agent .

# Windows amd64
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -o volcminer-agent.exe .

# ARM64（树莓派等）
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o volcminer-agent .
```

## 第三步：配置 Agent

在 Agent 二进制同目录下创建 `config/config.yaml`：

### API 注册模式（推荐）

```yaml
# 只需这两项，MQ 连接和矿场信息启动时自动从平台获取
farm_api_url: "https://your-domain.com/api/v1"
agent_token: "agt_你的Token"

miner:
  username: "root"       # 矿机 CGI 登录用户名
  password: "root"       # 矿机 CGI 登录密码
  timeout: 30            # CGI 请求超时（秒）
  scheme: "http"         # 矿机 CGI 协议 http/https

max_concurrency: 20      # 最大并发任务数

log:
  level: "info"          # 日志级别 debug/info/warn/error
  file: ""               # 日志文件路径，留空输出到 stdout
```

### 手动模式（离线环境）

```yaml
agent_id: "agent-region-01"

farm_codes:
  - "farm-01"

miner:
  username: "root"
  password: "root"
  timeout: 30
  scheme: "http"

max_concurrency: 20

rabbitmq:
  host: "rabbitmq.example.com"
  port: 5672
  username: "guest"
  password: "guest"
  vhost: "/"

log:
  level: "info"
  file: ""
```

### 配置项说明

| 字段 | 模式 | 说明 |
|------|------|------|
| `farm_api_url` | API | 平台 API 地址，Agent 启动时调用注册接口 |
| `agent_token` | API | 管理后台创建 Agent 时生成的 Token |
| `agent_id` | 手动 | Agent 唯一标识 |
| `farm_codes` | 手动 | 关联矿场代码列表 |
| `rabbitmq.*` | 手动 | RabbitMQ 连接信息 |
| `miner.username` | 通用 | 矿机 CGI 登录用户名，默认 `root` |
| `miner.password` | 通用 | 矿机 CGI 登录密码，默认 `root` |
| `miner.timeout` | 通用 | CGI 请求超时时间（秒），默认 30 |
| `miner.scheme` | 通用 | 访问矿机 CGI 的协议 `http`/`https`，默认 `http` |
| `max_concurrency` | 通用 | 最大并发任务数，默认 20 |
| `log.level` | 通用 | 日志级别，默认 `info` |
| `log.file` | 通用 | 日志文件路径，留空输出到 stdout |

## 第四步：部署运行

### 方式一：直接运行

```bash
# 上传二进制和配置到目标服务器
scp volcminer-agent config/config.yaml user@farm-server:/opt/volcminer-agent/

# SSH 到服务器
ssh user@farm-server
cd /opt/volcminer-agent
mkdir -p config
mv config.yaml config/

chmod +x volcminer-agent
./volcminer-agent
```

### 方式二：Systemd 服务（推荐 Linux）

创建服务文件 `/etc/systemd/system/volcminer-agent.service`：

```ini
[Unit]
Description=VolcMiner Agent
After=network.target

[Service]
Type=simple
User=root
WorkingDirectory=/opt/volcminer-agent
ExecStart=/opt/volcminer-agent/volcminer-agent -config config/config.yaml
Restart=always
RestartSec=10
StandardOutput=journal
StandardError=journal

[Install]
WantedBy=multi-user.target
```

启动服务：

```bash
sudo systemctl daemon-reload
sudo systemctl enable volcminer-agent
sudo systemctl start volcminer-agent

# 查看日志
sudo journalctl -u volcminer-agent -f
```

### 方式三：Windows 运行

```powershell
# 将 volcminer-agent.exe 和 config 文件夹放在同一目录
# 双击运行，或在命令行执行：
.\volcminer-agent.exe -config config\config.yaml
```

若需注册为 Windows 服务，可使用 [NSSM](https://nssm.cc/) 工具：

```powershell
nssm install VolcMinerAgent "C:\volcminer-agent\volcminer-agent.exe" "-config" "config\config.yaml"
nssm set VolcMinerAgent AppDirectory "C:\volcminer-agent"
nssm start VolcMinerAgent
```

### 方式四：Docker 部署

```bash
docker run -d \
  --name volcminer-agent \
  --restart always \
  --network host \
  -v /opt/volcminer-agent/config:/app/config:ro \
  volcminer-agent
```

> 使用 `--network host` 确保 Agent 能直接访问局域网内的矿机。

## 第五步：验证部署

### 1. 检查启动日志

**API 模式正常启动：**

```
{"level":"info","msg":"API mode: registering with Farm API...","url":"https://your-domain.com/api/v1"}
{"level":"info","msg":"registered successfully","agent_id":"agent-sz-01","farm_codes":["shenzhen-dc1"],"mq_host":"rabbitmq.example.com:5672"}
{"level":"info","msg":"volcminer-agent starting","agent_id":"agent-sz-01","farm_codes":["shenzhen-dc1"],"max_concurrency":20}
{"level":"info","msg":"RabbitMQ connected","host":"rabbitmq.example.com"}
{"level":"info","msg":"consumer started","queue":"miner_status.shenzhen-dc1","farm_code":"shenzhen-dc1"}
{"level":"info","msg":"consumer started","queue":"scan_miners.shenzhen-dc1","farm_code":"shenzhen-dc1"}
...
{"level":"info","msg":"volcminer-agent started, waiting for jobs..."}
```

### 2. 在管理后台确认

进入 **矿场管理 → Agent 管理**，确认该 Agent 状态变为 **在线（Online）**。

### 3. 执行扫描测试

1. 进入 **矿场管理 → 矿场列表**
2. 选择关联的矿场，点击 **扫描**
3. 在 **扫描任务** 页面查看扫描结果
4. 如果扫描成功发现矿机，说明 Agent 已正常工作

## 优雅关机

Agent 支持优雅关机（收到 SIGINT/SIGTERM 信号后）：
1. 停止接收新消息
2. 等待正在处理的任务完成（最多 30 秒）
3. 关闭 RabbitMQ 连接
4. 退出进程

```bash
# 优雅停止
kill -SIGTERM $(pidof volcminer-agent)

# 或通过 systemd
sudo systemctl stop volcminer-agent
```

## 常见问题

### Q: Agent 启动报 `register API returned 401`
- 检查 `agent_token` 是否正确（是否有多余空格或换行）
- 确认该 Token 在管理后台 Agent 管理中存在且未被重置

### Q: Agent 启动报 `register API call failed`
- 检查 `farm_api_url` 地址是否正确且可访问
- 确认服务器能访问平台 HTTPS 端口（443）
- 检查 DNS 解析是否正常

### Q: Agent 启动报 `Failed to connect to RabbitMQ`
- 确认服务器能访问平台 RabbitMQ 端口（默认 5672）
- 检查防火墙规则是否放行
- 如果使用云服务器，确认安全组已开放 5672 端口

### Q: Agent 在线但扫描不到矿机
- 确认 Agent 服务器与矿机在同一网段
- 确认矿场配置中的 IP 段正确
- 检查矿机的 CGI 服务是否正常（默认端口 80/443）
- 检查 `config.yaml` 中 `miner.scheme` 是否与矿机一致
- 尝试手动 `curl http://矿机IP/cgi-bin/get_system_infoV1.cgi -X POST` 验证

### Q: 需要重置 Agent Token
在管理后台 Agent 管理页面，点击对应 Agent 的 **重置 Token** 按钮，获取新 Token 后更新 `config.yaml` 并重启 Agent。

### Q: 如何查看更详细的日志
修改 `config.yaml` 中 `log.level` 为 `debug`，重启 Agent。

## 网络要求

| 方向 | 源 | 目标 | 端口 | 协议 | 用途 |
|------|-----|------|------|------|------|
| 出站 | Agent | 平台 API | 443 | HTTPS | 注册、认证 |
| 出站 | Agent | 平台 RabbitMQ | 5672 | AMQP | 消息通信 |
| 出站 | Agent | 矿机 | 80/443 | HTTP(S) | CGI 控制 |
| 入站 | 矿机 | Agent | - | - | 无需入站 |

## 目录结构

```
/opt/volcminer-agent/
├── volcminer-agent          # 可执行文件
└── config/
    └── config.yaml          # 配置文件
```

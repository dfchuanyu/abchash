# CLAUDE.md

This file provides guidance to Claude Code when working in this directory.

## 工作角色
- Web 全栈工程师
- ABCHash 云算力平台开发

## 项目概述
ABCHash 是一个 GPU/ASIC 矿机托管与云挖矿平台，从旧系统 (CloudMiner/Farm-Manage/Farm-Agent) 用 Go + Next.js 重写，整体完成度约 92%。

## 技术栈
- **后端**：Go 1.24 / Gin / XORM / MySQL 8.0 / Redis / RabbitMQ
- **前端**：Next.js 14 (App Router) / Ant Design Pro / TypeScript / pnpm
- **部署**：Docker Compose / K8s / Nginx

## 项目结构
```
abchash/
├── backend/                    # Go Gin 单体 API
│   ├── cmd/                    # 入口：api, init-db, seed, fix-tables, fix-users
│   ├── configs/config.yaml     # 数据库/Redis/RabbitMQ/JWT 配置
│   ├── internal/
│   │   ├── modules/            # 22 个业务模块 (auth/user/miner/order/wallet/...)
│   │   ├── farm/               # 矿场管理模块
│   │   ├── shared/             # 基础设施 (db/redis/rabbitmq/blockchain/...)
│   │   └── transport/http/     # Gin 路由 + 中间件
│   └── migrations/             # SQL 迁移（实际使用 XORM SyncTables）
├── frontend-user/              # 用户端 (port 3000)
├── frontend-admin/             # 管理后台 (port 3001, basePath /admin)
├── frontend-farm/              # 矿场管理 (port 3002, basePath /farm)
├── volcminer-agent/            # 矿场端 Go Agent（部署在矿场本地控制 ASIC）
├── deploy/                     # Docker Compose / K8s / Nginx 配置
├── docs/                       # 架构/数据模型/API/完成度文档
├── scripts/                    # 初始化脚本
└── test-server.md              # 本地测试环境启动指南
```

## 本地开发环境
- MySQL (Docker): localhost:3306, root/root, database: cloud_platform
- Redis (Docker): localhost:6379
- RabbitMQ (Docker): localhost:5672, 管理面板:15672 (guest/guest)
- 后端 API: localhost:8080
- 前端: 3000(用户)/3001(管理)/3002(矿场)
- Go 代理: goproxy.cn
- npm 镜像: npmmirror.com

## 不完整的功能（P1/P2 优先级）
- 提现功能 — 用户余额提现到链上地址
- 审计日志 HTTP 接口 — 管理员查看操作日志
- 账单表未同步 — bills, usage_records, audit_logs 未注册 SyncTables
- 前端资产总览硬编码、市场详情页缺失、Dashboard mock 数据
- Resource/Scheduler 模块 — 孤模块需决定保留或移除

## 注意事项
- 数据库用 XORM SyncTables 自动建表，migrations/ 下的 SQL 是旧版 PostgreSQL 语法，不适用
- 外部 API (Binance/CoinGecko) 在国内被墙，汇率获取有兜底值
- 后端配置通过 configs/config.yaml 加载，Docker 部署时通过环境变量覆盖
- 前端每个目录独立 pnpm install，不是 workspace

## 生产环境部署
- **服务器**: 138.252.188.11 (腾讯云), SSH 别名 `abchash-dev`, 用户 `ubuntu`
- **SSH 配置**: `~/.ssh/config` 已配好, 密钥 `~/.ssh/id_rsa`
- **部署目录**: `/opt/abchash/src/`
- **生产配置**: `.env.production` (本地) → 上传后更名为 `.env`
- **端口映射**: 后端 8090, 用户前端 3010, 管理前端 3011, 矿场前端 3012 (内部), Nginx 80/443 对外
- **SMTP**: SMTP2GO (abchashaltcoin)
- **Docker Compose 组件**: backend, frontend-user, frontend-admin, mysql, redis, rabbitmq, nginx, certbot
  - ⚠️ frontend-farm 不在生产 compose 中
- **API 无 /health 路由**, 用 `/api/v1/coins` 验证 API 是否正常

### 部署命令
```bash
# 全量部署 (上传源码 + 构建 + 重启)
bash /Users/dayu/projects/abchash/scripts/deploy.sh

# 跳过上传，直接用服务器现有代码重建
bash /Users/dayu/projects/abchash/scripts/deploy.sh --skip-upload

# 只部署后端
bash /Users/dayu/projects/abchash/scripts/deploy.sh --components backend

# 部署后端 + 用户前端
bash /Users/dayu/projects/abchash/scripts/deploy.sh --components backend,frontend-user
```

### 部署后验证
```bash
# 从服务器本地验证 (本地无法直连 138.252.188.11)
ssh abchash-dev "curl -sk https://localhost/api/v1/coins | python3 -m json.tool | head -3"
ssh abchash-dev "curl -skL -o /dev/null -w '%{http_code}' https://localhost"
ssh abchash-dev "curl -skL -o /dev/null -w '%{http_code}' https://localhost/admin"
```

# Cloud Platform - GPU 云算力平台

一个完整的 GPU 云算力平台解决方案，采用 Monorepo 架构。

## 项目结构

```
cloud-platform/
├── backend/           # Go Gin 单体后端
├── frontend-user/     # 用户控制台 (Next.js)
├── frontend-admin/    # 管理后台 (Next.js)
├── deploy/            # Docker / K8s / Helm
├── scripts/           # 初始化 / migrate
└── README.md
```

## 技术栈

### 后端
- Go 1.21+
- Gin Web Framework
- XORM (ORM)
- Redis
- JWT Authentication

### 前端
- Next.js 14 (App Router)
- Ant Design Pro
- React Query
- TypeScript

## 快速开始

### 环境要求
- Go 1.21+
- Node.js 18+
- pnpm 8+
- Docker & Docker Compose
- PostgreSQL 15+
- Redis 7+

### 本地开发

1. 启动基础设施
```bash
docker-compose -f deploy/docker-compose.dev.yml up -d
```

2. 启动后端
```bash
cd backend
go run cmd/api/main.go
```

3. 启动用户前端
```bash
cd frontend-user
pnpm install
pnpm dev
```

4. 启动管理后台
```bash
cd frontend-admin
pnpm install
pnpm dev
```

## 模块说明

### 后端模块 (backend/internal/modules/)
- `auth` - 认证授权
- `user` - 用户管理
- `admin` - 管理员功能
- `resource` - GPU 资源管理
- `scheduler` - 任务调度器
- `billing` - 计费系统
- `wallet` - 钱包系统
- `audit` - 审计日志

### 用户前端 (frontend-user/)
- 登录/注册
- 仪表盘
- 任务管理
- 钱包充值
- 账单查询

### 管理后台 (frontend-admin/)
- 用户管理
- 资源管理
- 任务监控
- 计费管理
- 系统配置

## 部署

详见 `deploy/` 目录下的部署文档。

## License

MIT

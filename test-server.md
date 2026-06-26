# ABCHash 本地测试环境启动指南

## 环境要求

- Docker Desktop（已安装）
- Go 1.24+（已安装于 `/Users/dayu/go`）
- pnpm（已安装）
- Node.js 18+（已安装 v20.19.2）

## 一、启动基础设施（Docker 容器）

MySQL、Redis、RabbitMQ 通过 Docker 运行，数据持久化在 Docker 命名卷中，重启不丢失。

```bash
# 启动 MySQL + Redis + RabbitMQ
# -f 指定 dev compose 文件
# up -d 后台运行
docker compose -f /Users/dayu/projects/abchash/deploy/docker-compose.dev.yml up -d mysql redis rabbitmq

# 查看容器状态（三个都显示 healthy 才算就绪）
docker compose -f /Users/dayu/projects/abchash/deploy/docker-compose.dev.yml ps
```

端口映射：MySQL→3306, Redis→6379, RabbitMQ→5672 / 管理面板→15672

## 二、初始化数据库（首次或重置后执行）

```bash
# 设置 Go 环境变量并初始化数据库
export GOROOT=/Users/dayu/go
export GOPATH=/Users/dayu/gopath
export PATH=$GOROOT/bin:$GOPATH/bin:$PATH

cd /Users/dayu/projects/abchash/backend

# 创建数据库
go run cmd/init-db/main.go

# 导入种子数据（管理员账号、矿机产品、支付方式等）
go run cmd/seed/main.go
```

> 种子数据会清空旧数据重新插入。如果只需建表不需种子数据，跳过 seed 那一步，启动 API 时会自动建表。

## 三、启动后端 API

```bash
# 编译后端（只需一次，改代码后需重新编译）
export GOROOT=/Users/dayu/go
export GOPATH=/Users/dayu/gopath
export PATH=$GOROOT/bin:$GOPATH/bin:$PATH

cd /Users/dayu/projects/abchash/backend
go build -o /tmp/abchash-backend ./cmd/api/main.go

# 启动 API 服务（端口 8080）
/tmp/abchash-backend > /tmp/backend.log 2>&1 &

# 验证
curl http://localhost:8080/api/v1/miners | python3 -m json.tool | head -5
```

> 停止后端：`kill $(ps aux | grep abchash-backend | grep -v grep | awk '{print $2}')`

## 四、启动三个前端

```bash
# 用户端（端口 3000）
pnpm --dir /Users/dayu/projects/abchash/frontend-user dev --port 3000 > /tmp/frontend-user.log 2>&1 &

# 管理后台（端口 3001）
pnpm --dir /Users/dayu/projects/abchash/frontend-admin dev --port 3001 > /tmp/frontend-admin.log 2>&1 &

# 矿场管理（端口 3002）
pnpm --dir /Users/dayu/projects/abchash/frontend-farm dev --port 3002 > /tmp/frontend-farm.log 2>&1 &
```

> 停止所有前端：`killall node`
> 首次启动需要编译，Next.js 页面第一次访问会较慢，后续有缓存。

## 五、访问地址

| 服务 | 地址 |
|---|---|
| 用户端 | http://localhost:3000 |
| 管理后台 | http://localhost:3001/admin |
| 矿场管理 | http://localhost:3002/farm |
| 后端 API | http://localhost:8080 |
| RabbitMQ 管理 | http://localhost:15672 (guest/guest) |

**管理员账号**：`admin@abchash.com` / `admin123456`

## 六、停止服务

```bash
# 停止前端
killall node

# 停止后端
kill $(ps aux | grep abchash-backend | grep -v grep | awk '{print $2}')

# 停止 Docker 容器（保留数据）
docker compose -f /Users/dayu/projects/abchash/deploy/docker-compose.dev.yml down

# 停止并删除数据卷（完全重置）
docker compose -f /Users/dayu/projects/abchash/deploy/docker-compose.dev.yml down -v
```

## 七、常见问题

- **端口 3306 被占用**：检查本地是否有 MySQL 运行 `lsof -i :3306`，如有则先停止
- **端口 8080 被占用**：前一次后端未正常退出，kill 残留进程后重启
- **API 返回 404**：检查后端是否正常启动 `curl http://localhost:8080/api/v1/miners`
- **页面白屏**：检查前端是否在对应端口监听 `lsof -i :3000`
- **Go 代理超时**：确保已设置 `go env -w GOPROXY=https://goproxy.cn,direct`

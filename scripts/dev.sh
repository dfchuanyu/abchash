#!/bin/bash

# =============================================================================
# ABCHash 开发环境启动脚本
# 启动基础设施服务 (PostgreSQL, Redis, Adminer, Redis Commander)
# 应用层服务本地运行以支持热重载
# =============================================================================

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"

echo "================================================"
echo "  ABCHash 开发环境启动"
echo "================================================"
echo ""

# 启动基础设施
echo "[1/3] 启动基础设施服务..."
docker compose -f "$PROJECT_ROOT/deploy/docker-compose.dev.yml" up -d

# 等待服务就绪
echo "[2/3] 等待服务就绪..."
sleep 5

# 初始化数据库
echo "[3/3] 初始化数据库..."
"$SCRIPT_DIR/init-db.sh" dev

echo ""
echo "================================================"
echo "  基础设施已就绪！"
echo "================================================"
echo ""
echo "  服务地址:"
echo "    PostgreSQL:      localhost:5432"
echo "    Redis:           localhost:6379"
echo "    Adminer (DB):    http://localhost:8081"
echo "    Redis Commander: http://localhost:8082"
echo ""
echo "  启动应用:"
echo "    后端:   cd backend && go run cmd/api/main.go"
echo "    前台:   cd frontend-user && npm run dev"
echo "    后台:   cd frontend-admin && npm run dev"
echo ""
echo "  停止基础设施:"
echo "    docker compose -f deploy/docker-compose.dev.yml down"
echo ""

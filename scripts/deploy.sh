#!/usr/bin/env bash
# =============================================================================
# ABCHash 一键部署脚本
# 上传源码到服务器 -> 在服务器上构建 Docker 镜像 -> 启动服务
# 用法:
#   ./scripts/deploy.sh                      # 默认部署全部组件
#   ./scripts/deploy.sh --skip-upload         # 跳过上传源码，直接部署
#   ./scripts/deploy.sh --components backend,frontend-user
#   ./scripts/deploy.sh --component backend --component frontend-user
# =============================================================================
set -euo pipefail

# ---- 配置 ----
SERVER_HOST="abchash-dev"
SERVER_DIR="/opt/abchash"
PROJECT_ROOT="$(cd "$(dirname "$0")/.." && pwd)"
ALL_COMPONENTS=("backend" "frontend-user" "frontend-admin" "mysql" "redis" "rabbitmq" "nginx" "certbot")
SKIP_UPLOAD=false
TARGET_ALL_COMPONENTS=true
declare -a SELECTED_COMPONENTS=()

usage() {
  cat <<'EOF'
ABCHash 一键部署脚本
======================================
环境变量:
  SERVER_HOST: 服务器主机（默认: abchash-dev）
  SERVER_DIR:  服务端目录（默认: /opt/abchash）

参数:
  --skip-upload
      跳过源码上传，直接使用服务器现有代码部署
  --components <list>
      用逗号分隔指定组件，例: backend,frontend-user
      组件值: backend,frontend-user,frontend-admin,mysql,redis,rabbitmq,nginx,certbot
      例: ./scripts/deploy.sh --components backend,frontend-user
  --component <name>
      指定单个组件，可重复多次
      例: ./scripts/deploy.sh --component backend --component frontend-user
  -h, --help
      显示帮助

默认:
  不传 --components/--component 时，部署全部组件
EOF
}

trim_spaces() {
  local s="${1:-}"
  s="${s//[[:space:]]/}"
  echo "$s"
}

is_valid_component() {
  local c="$1"
  local item
  for item in "${ALL_COMPONENTS[@]}"; do
    if [ "$item" = "$c" ]; then
      return 0
    fi
  done
  return 1
}

contains_in_array() {
  local find="$1"
  shift
  local i
  for i in "$@"; do
    if [ "$i" = "$find" ]; then
      return 0
    fi
  done
  return 1
}

append_component() {
  local c
  c="$(trim_spaces "$1")"

  if [ -z "$c" ]; then
    return
  fi

  if [ "$c" = "all" ]; then
    TARGET_ALL_COMPONENTS=true
    SELECTED_COMPONENTS=()
    return
  fi

  if ! is_valid_component "$c"; then
    err "不支持的组件: ${c}。支持组件: ${ALL_COMPONENTS[*]}"
  fi

  if [ "${#SELECTED_COMPONENTS[@]}" -gt 0 ]; then
    contains_in_array "$c" "${SELECTED_COMPONENTS[@]}" && return
  fi
  SELECTED_COMPONENTS+=("$c")
  TARGET_ALL_COMPONENTS=false
}

append_component_list() {
  local raw="$1"
  local IFS=',' item
  read -ra components <<< "$raw"
  local c
  for c in "${components[@]}"; do
    append_component "$c"
  done
}

log() { echo -e "\033[1;36m[DEPLOY]\033[0m $*"; }
err() { echo -e "\033[1;31m[ERROR]\033[0m $*" >&2; exit 1; }

join_by_comma() {
  local IFS=','
  echo "$*"
}

parse_args() {
  while [[ $# -gt 0 ]]; do
    case "$1" in
      --skip-upload)
        SKIP_UPLOAD=true
        shift
        ;;
      --components)
        if [[ $# -lt 2 ]]; then
          err "--components 需要一个值，如: backend,frontend-user"
        fi
        append_component_list "$2"
        shift 2
        ;;
      --components=*)
        append_component_list "${1#*=}"
        shift
        ;;
      --component)
        if [[ $# -lt 2 ]]; then
          err "--component 需要一个组件名"
        fi
        append_component "$2"
        shift 2
        ;;
      --component=*)
        append_component "${1#*=}"
        shift
        ;;
      -h|--help)
        usage
        exit 0
        ;;
      *)
        err "未知参数: $1"
        ;;
    esac
  done
}

parse_args "$@"

# =============================================================================
# 阶段 1: 上传源码和配置到服务器
# =============================================================================
upload_source() {
  log "========== 阶段 1: 上传源码到服务器 =========="
  cd "$PROJECT_ROOT"

  log "创建服务器目录..."
  ssh "${SERVER_HOST}" "sudo mkdir -p ${SERVER_DIR} && sudo chown -R \$(whoami):\$(whoami) ${SERVER_DIR}"

  log "同步项目文件到服务器 (排除 node_modules, .next, .git 等)..."
  rsync -avz --progress --delete \
    --exclude='node_modules' \
    --exclude='.next' \
    --exclude='.git' \
    --exclude='*.tar.gz' \
    --exclude='.DS_Store' \
    --exclude='backend/server' \
    --exclude='backend/farm-api' \
    --exclude='backend/dist' \
    --exclude='backend/logs' \
    "$PROJECT_ROOT/" "${SERVER_HOST}:${SERVER_DIR}/src/"

  log "上传生产环境配置..."
  rsync -avz \
    .env.production \
    "${SERVER_HOST}:${SERVER_DIR}/src/.env"

  log "源码上传完成!"
}

# =============================================================================
# 阶段 2: 服务器端构建镜像并启动
# =============================================================================
remote_build_and_deploy() {
  log "========== 阶段 2: 服务器端构建和部署 =========="
  local deploy_all="$1"
  local services_csv="$2"
  local log_services_csv
  if [ "$deploy_all" = true ]; then
    log_services_csv="backend,frontend-user,frontend-admin,nginx,mysql,redis,rabbitmq,certbot"
  else
    log_services_csv="$services_csv"
  fi

  ssh -t "${SERVER_HOST}" \
    DEPLOY_ALL="$deploy_all" \
    DEPLOY_SERVICES="$services_csv" \
    LOG_SERVICES="$log_services_csv" \
    bash -s <<'REMOTE_SCRIPT'
set -euo pipefail

SERVER_DIR="/opt/abchash"
SRC_DIR="${SERVER_DIR}/src"
cd "$SRC_DIR"

echo "============================================"
echo "[REMOTE] ABCHash 服务器端构建和部署"
echo "============================================"
if [ "${DEPLOY_ALL:-true}" = "true" ]; then
  echo "[REMOTE] 部署范围: 全量组件"
else
  echo "[REMOTE] 部署范围: ${DEPLOY_SERVICES}"
fi

TARGET_ALL="${DEPLOY_ALL:-true}"
TARGET_SERVICES_STR="${DEPLOY_SERVICES:-}"
LOG_SERVICES_STR="${LOG_SERVICES:-}"
IFS=',' read -r -a TARGET_SERVICES <<< "$TARGET_SERVICES_STR"
IFS=',' read -r -a LOG_SERVICES <<< "$LOG_SERVICES_STR"

contains_value() {
  local target="$1"
  shift
  local item
  for item in "$@"; do
    if [ "$item" = "$target" ]; then
      return 0
    fi
  done
  return 1
}

# 确保 docker compose 可用
if ! docker compose version &>/dev/null; then
  echo "[REMOTE] 安装 docker compose 插件..."
  sudo apt-get update -qq && sudo apt-get install -y -qq docker-compose-plugin
fi

if [ "$TARGET_ALL" = "true" ]; then
  SERVICES_TO_BUILD=()
else
  AVAILABLE_SERVICES=()
  while IFS= read -r svc; do
    [ -n "$svc" ] || continue
    AVAILABLE_SERVICES+=("$svc")
  done < <(docker compose config --services)

  SERVICES_TO_BUILD=()
  LOG_SERVICES=()
  for svc in "${TARGET_SERVICES[@]}"; do
    if contains_value "$svc" "${AVAILABLE_SERVICES[@]}"; then
      SERVICES_TO_BUILD+=("$svc")
      LOG_SERVICES+=("$svc")
    else
      echo "[REMOTE] 提示: 组件 ${svc} 不在当前 docker-compose 配置中，已跳过"
    fi
  done

  if [ "${#SERVICES_TO_BUILD[@]}" -eq 0 ]; then
    echo "[REMOTE] 未找到可部署组件，退出本次部署"
    exit 0
  fi
fi

echo ""
if [ "$TARGET_ALL" = "true" ]; then
  echo "[REMOTE] 构建所有 Docker 镜像 (这可能需要几分钟)..."
  docker compose build --no-cache

  echo ""
  echo "[REMOTE] 停止旧服务 (如有)..."
  docker compose down --remove-orphans 2>/dev/null || true

  echo ""
  echo "[REMOTE] 启动所有服务..."
  docker compose up -d
else
  echo "[REMOTE] 构建目标服务镜像 (这可能需要几分钟)..."
  docker compose build --no-cache "${SERVICES_TO_BUILD[@]}"

  echo ""
  echo "[REMOTE] 停止目标服务 (如有)..."
  docker compose stop "${SERVICES_TO_BUILD[@]}" 2>/dev/null || true

  echo ""
  echo "[REMOTE] 重启目标服务..."
  docker compose up -d --force-recreate "${SERVICES_TO_BUILD[@]}"
fi

echo ""
echo "[REMOTE] 等待服务启动 (30秒)..."
sleep 30

echo ""
echo "[REMOTE] ============ 服务状态 ============"
docker compose ps
echo ""

echo "[REMOTE] ============ 容器日志 (最近10行) ============"
for svc in "${LOG_SERVICES[@]}"; do
  cname="abchash-$svc"
  if docker ps -a --format '{{.Names}}' | awk -v name="$cname" '$0==name{found=1} END{exit !found}'; then
    echo "--- $cname ---"
    docker logs --tail 10 "$cname" 2>&1 || true
    echo ""
  else
    echo "--- $cname ---"
    echo "not found"
    echo ""
  fi
done

echo ""
SERVER_IP=$(hostname -I | awk '{print $1}')
echo "[REMOTE] ============================================"
echo "[REMOTE]   部署完成!"
echo "[REMOTE]   用户前台: http://${SERVER_IP}"
echo "[REMOTE]   管理后台: http://${SERVER_IP}/admin/"
echo "[REMOTE]   矿场后台: http://${SERVER_IP}/farm/"
echo "[REMOTE]   API:      http://${SERVER_IP}/api/v1/health"
echo "[REMOTE]   RabbitMQ: http://${SERVER_IP}:15672"
echo "[REMOTE] ============================================"
REMOTE_SCRIPT

  log "远程部署完成!"
}

# =============================================================================
# 主流程
# =============================================================================
main() {
  log "ABCHash 部署脚本启动"
  log "目标服务器: ${SERVER_HOST}"
  log "服务器目录: ${SERVER_DIR}"
  echo ""

  if [ "$SKIP_UPLOAD" = false ]; then
    upload_source
  else
    log "跳过上传 (--skip-upload)"
  fi

  if [ "$TARGET_ALL_COMPONENTS" = true ]; then
    log "部署组件: 全量"
    remote_build_and_deploy true ""
  else
    components_csv="$(join_by_comma "${SELECTED_COMPONENTS[@]}")"
    log "部署组件: ${components_csv}"
    remote_build_and_deploy false "$components_csv"
  fi

  echo ""
  log "============================================"
  log "  ABCHash 部署完成!"
  log "  服务器: 138.252.188.11"
  log "  用户前台: http://138.252.188.11"
  log "  管理后台: http://138.252.188.11/admin/"
  log "  矿场后台: http://138.252.188.11/farm/"
  log "============================================"
}

main "$@"

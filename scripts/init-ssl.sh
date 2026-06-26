#!/usr/bin/env bash
# =============================================================================
# ABCHash SSL 证书初始化脚本
# 用法:
#   首次自签名证书 (让 Nginx 能启动):  ./scripts/init-ssl.sh
#   申请 Let's Encrypt 真证书:          ./scripts/init-ssl.sh --letsencrypt -d yourdomain.com -e admin@yourdomain.com
# =============================================================================
set -euo pipefail

SERVER_HOST="abchash-dev"
COMPOSE_DIR="/opt/abchash/src"

DOMAIN=""
EMAIL=""
USE_LETSENCRYPT=false

while [[ $# -gt 0 ]]; do
  case $1 in
    --letsencrypt) USE_LETSENCRYPT=true; shift ;;
    -d) DOMAIN="$2"; shift 2 ;;
    -e) EMAIL="$2"; shift 2 ;;
    *) shift ;;
  esac
done

log() { echo -e "\033[1;36m[SSL]\033[0m $*"; }

if [ "$USE_LETSENCRYPT" = true ]; then
  # ---- Let's Encrypt 真证书 ----
  if [ -z "$DOMAIN" ] || [ -z "$EMAIL" ]; then
    echo "用法: $0 --letsencrypt -d yourdomain.com -e admin@yourdomain.com"
    exit 1
  fi

  log "申请 Let's Encrypt 证书: $DOMAIN"

  ssh "${SERVER_HOST}" bash -s <<REMOTE
set -euo pipefail
cd ${COMPOSE_DIR}

echo "[REMOTE] 更新 Nginx server_name 为 ${DOMAIN} ..."
sed -i "s/server_name _;/server_name ${DOMAIN};/g" deploy/nginx/conf.d/default.conf

echo "[REMOTE] 确保 Nginx 运行中 (HTTP only) ..."
docker compose up -d nginx

echo "[REMOTE] 申请证书 ..."
docker compose run --rm certbot certonly \\
  --webroot \\
  --webroot-path=/var/www/certbot \\
  --email ${EMAIL} \\
  --agree-tos \\
  --no-eff-email \\
  -d ${DOMAIN}

echo "[REMOTE] 将证书链接到 Nginx SSL 目录 ..."
CERT_VOL=\$(docker volume inspect src_ssl_certs --format '{{.Mountpoint}}')
sudo ln -sf "\${CERT_VOL}/live/${DOMAIN}/fullchain.pem" "\${CERT_VOL}/fullchain.pem" 2>/dev/null || true
sudo ln -sf "\${CERT_VOL}/live/${DOMAIN}/privkey.pem" "\${CERT_VOL}/privkey.pem" 2>/dev/null || true

echo "[REMOTE] 重载 Nginx ..."
docker compose restart nginx

echo "[REMOTE] 启动 certbot 自动续签 ..."
docker compose up -d certbot

echo "[REMOTE] SSL 证书申请完成!"
echo "[REMOTE] 访问: https://${DOMAIN}"
REMOTE

  log "Let's Encrypt 证书部署完成: https://${DOMAIN}"

else
  # ---- 自签名证书 (用于启动 Nginx) ----
  log "生成自签名证书 (用于首次启动 Nginx) ..."

  ssh "${SERVER_HOST}" bash -s <<'REMOTE'
set -euo pipefail
cd /opt/abchash/src

CERT_VOL=$(docker volume inspect src_ssl_certs --format '{{.Mountpoint}}' 2>/dev/null || echo "")

if [ -z "$CERT_VOL" ]; then
  echo "[REMOTE] 创建 ssl_certs volume ..."
  docker volume create src_ssl_certs
  CERT_VOL=$(docker volume inspect src_ssl_certs --format '{{.Mountpoint}}')
fi

echo "[REMOTE] 生成自签名证书到 $CERT_VOL ..."
sudo openssl req -x509 -nodes -days 365 \
  -newkey rsa:2048 \
  -keyout "${CERT_VOL}/privkey.pem" \
  -out "${CERT_VOL}/fullchain.pem" \
  -subj "/CN=abchash/O=ABCHash/C=US" \
  2>/dev/null

echo "[REMOTE] 证书文件:"
sudo ls -la "${CERT_VOL}/"

echo "[REMOTE] 重启 Nginx ..."
docker compose restart nginx 2>/dev/null || docker compose up -d nginx

echo "[REMOTE] 自签名证书就绪!"
REMOTE

  log "自签名证书部署完成"
  log "如需申请真证书，运行: ./scripts/init-ssl.sh --letsencrypt -d yourdomain.com -e admin@yourdomain.com"
fi

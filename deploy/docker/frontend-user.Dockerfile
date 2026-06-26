# =============================================================================
# ABCHash Frontend User - Multi-stage Dockerfile
# Next.js 14 + Standalone Output
# =============================================================================

# --------------- Dependencies Stage ---------------
FROM node:18-alpine AS deps

WORKDIR /app

# 复制依赖文件
COPY package.json package-lock.json* ./

# 安装依赖（优先使用 lock 文件）
RUN if [ -f package-lock.json ]; then \
      npm ci --legacy-peer-deps; \
    else \
      npm install --legacy-peer-deps; \
    fi

# --------------- Build Stage ---------------
FROM node:18-alpine AS builder

WORKDIR /app

COPY --from=deps /app/node_modules ./node_modules
COPY . .

# 构建时注入 API 地址
ARG NEXT_PUBLIC_API_URL=/api/v1
ENV NEXT_PUBLIC_API_URL=${NEXT_PUBLIC_API_URL}

# 禁用 Next.js 遥测
ENV NEXT_TELEMETRY_DISABLED=1

RUN npm run build

# --------------- Runtime Stage ---------------
FROM node:18-alpine AS runner

WORKDIR /app

ENV NODE_ENV=production
ENV NEXT_TELEMETRY_DISABLED=1

# 创建非 root 用户
RUN addgroup --system --gid 1001 nodejs && \
    adduser --system --uid 1001 nextjs

# 复制构建产物
COPY --from=builder /app/public ./public
COPY --from=builder --chown=nextjs:nodejs /app/.next/standalone ./
COPY --from=builder --chown=nextjs:nodejs /app/.next/static ./.next/static

USER nextjs

EXPOSE 3000

ENV PORT=3000
ENV HOSTNAME="0.0.0.0"

CMD ["node", "server.js"]

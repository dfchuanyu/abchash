# =============================================================================
# ABCHash Backend - Multi-stage Dockerfile
# Go 1.21 + Alpine
# =============================================================================

# --------------- Build Stage ---------------
FROM golang:1.24-alpine AS builder

RUN apk add --no-cache git ca-certificates tzdata

WORKDIR /build

# 先复制依赖文件，利用 Docker 缓存层
COPY go.mod go.sum ./
RUN go mod download

# 复制源码并编译
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s" \
    -o server ./cmd/api

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s" \
    -o seed ./cmd/seed

# --------------- Runtime Stage ---------------
FROM alpine:3.19

RUN apk --no-cache add ca-certificates tzdata

ENV TZ=Asia/Shanghai

WORKDIR /app

COPY --from=builder /build/server .
COPY --from=builder /build/seed .
COPY --from=builder /build/configs ./configs

EXPOSE 8080

CMD ["./server"]

#!/bin/bash

# Build all services
# Usage: ./build.sh [service]

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"

SERVICE=${1:-all}

build_backend() {
    echo "Building backend..."
    cd "$PROJECT_ROOT/backend"
    go build -o bin/api cmd/api/main.go
    echo "Backend built successfully: backend/bin/api"
}

build_frontend_user() {
    echo "Building frontend-user..."
    cd "$PROJECT_ROOT/frontend-user"
    pnpm install
    pnpm build
    echo "Frontend-user built successfully"
}

build_frontend_admin() {
    echo "Building frontend-admin..."
    cd "$PROJECT_ROOT/frontend-admin"
    pnpm install
    pnpm build
    echo "Frontend-admin built successfully"
}

build_docker() {
    echo "Building Docker images..."
    cd "$PROJECT_ROOT"
    docker-compose -f deploy/docker-compose.yml build
    echo "Docker images built successfully"
}

case $SERVICE in
    backend)
        build_backend
        ;;
    frontend-user)
        build_frontend_user
        ;;
    frontend-admin)
        build_frontend_admin
        ;;
    docker)
        build_docker
        ;;
    all)
        build_backend
        build_frontend_user
        build_frontend_admin
        ;;
    *)
        echo "Unknown service: $SERVICE"
        echo "Usage: ./build.sh [backend|frontend-user|frontend-admin|docker|all]"
        exit 1
        ;;
esac

echo ""
echo "Build complete!"

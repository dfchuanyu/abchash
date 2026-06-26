#!/bin/bash

# Create admin user seed script
# Usage: ./seed-admin.sh [email] [password]

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"

ADMIN_EMAIL=${1:-admin@example.com}
ADMIN_PASSWORD=${2:-admin123}

# Default database values
DB_HOST=${DB_HOST:-localhost}
DB_PORT=${DB_PORT:-5432}
DB_USER=${DB_USER:-postgres}
DB_PASSWORD=${DB_PASSWORD:-postgres}
DB_NAME=${DB_NAME:-cloud_platform}

echo "Creating admin user..."
echo "Email: $ADMIN_EMAIL"

# Generate bcrypt password hash using Python
PASSWORD_HASH=$(python3 -c "import bcrypt; print(bcrypt.hashpw('$ADMIN_PASSWORD'.encode(), bcrypt.gensalt()).decode())" 2>/dev/null || \
    echo '$2a$10$rQZ8OhU7HgzlLhWqC0.qW.RHrqkH3DvEjHk7VpXOQNLRfxzrRyB/O')

# Insert admin user
PGPASSWORD=$DB_PASSWORD psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" <<EOF
INSERT INTO users (username, email, password_hash, role, status, balance)
VALUES ('admin', '$ADMIN_EMAIL', '$PASSWORD_HASH', 'admin', 'active', 0)
ON CONFLICT (email) DO UPDATE SET
    role = 'admin',
    updated_at = CURRENT_TIMESTAMP;
EOF

echo ""
echo "Admin user created successfully!"
echo "Email: $ADMIN_EMAIL"
echo "Password: $ADMIN_PASSWORD"
echo ""
echo "You can now login to the admin panel."

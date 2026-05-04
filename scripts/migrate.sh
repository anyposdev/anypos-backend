#!/bin/bash

set -e

echo "[anypos] Starting migration..."

# Load environment variables from .env if it exists
if [ -f ".env" ]; then
    echo "[anypos] Loading configuration from .env file..."
    set -a
    source .env
    set +a
    echo "[anypos] Configuration loaded successfully."
else
    echo "[anypos] No .env file found. Using default values or environment variables."
fi

# Build database URL from individual components
DB_URL="postgres://${DB_USER:-anypos}:${DB_PASSWORD:-anypos}@${DB_HOST:-localhost}:${DB_PORT:-5432}/${DB_NAME:-anypos}?sslmode=${DB_SSLMODE:-disable}"
echo "[anypos] Database connection: host=${DB_HOST:-localhost}, port=${DB_PORT:-5432}, db=${DB_NAME:-anypos}, user=${DB_USER:-anypos}"

# Check if migrate binary exists locally
echo "[anypos] Checking for local migrate binary..."
MIGRATE_CMD=$(which migrate 2>/dev/null || true)

if [ -z "$MIGRATE_CMD" ]; then
    echo "[anypos] Local migrate binary not found."
    echo "[anypos] Using Docker app container for migration (migrate is pre-installed in the container)."
    echo "[anypos] Container can access PostgreSQL via Docker internal network."
    
    # Use the running app container which has migrate installed
    # and can access postgres via Docker network
    # Override DB_HOST to use Docker service name instead of localhost
    DB_URL="postgres://${DB_USER:-anypos}:${DB_PASSWORD:-anypos}@postgres:${DB_PORT:-5432}/${DB_NAME:-anypos}?sslmode=${DB_SSLMODE:-disable}"
    MIGRATE_CMD="docker compose exec -T app migrate"
    DB_URL_PARAM="-database \"$DB_URL\" -path /app/migrations"
else
    echo "[anypos] Local migrate binary found: $MIGRATE_CMD"
    echo "[anypos] Using local binary for migration."
    DB_URL_PARAM="-database \"$DB_URL\" -path migrations"
fi

echo "[anypos] Executing migration command: $1"

case "$1" in
    up)
        echo "[anypos] Applying migrations (UP)..."
        eval $MIGRATE_CMD $DB_URL_PARAM up
        echo "[anypos] Migration completed successfully."
        ;;
    down)
        echo "[anypos] Rolling back migrations (DOWN: $2 steps)..."
        eval $MIGRATE_CMD $DB_URL_PARAM down "$2"
        echo "[anypos] Rollback completed successfully."
        ;;
    create)
        echo "[anypos] Creating new migration file: $2"
        migrate create -ext sql -dir migrations -seq "$2"
        echo "[anypos] Migration file created successfully."
        echo "[anypos] Files created:"
        ls -la migrations/*_$2.*.sql 2>/dev/null || echo "[anypos] (files may have different naming)"
        ;;
    *)
        echo "Usage: $0 {up|down|create} [args]"
        echo ""
        echo "Commands:"
        echo "  up              Apply all pending migrations"
        echo "  down [N]        Rollback N migrations (default: 1)"
        echo "  create [NAME]   Create new migration files"
        echo ""
        echo "Environment variables (or .env file):"
        echo "  DB_HOST, DB_PORT, DB_USER, DB_PASSWORD, DB_NAME, DB_SSLMODE"
        exit 1
        ;;
esac

echo "[anypos] Done."

#!/usr/bin/env bash

set -euo pipefail

cd "$(dirname "$0")"

echo "========================================"
echo "       AI CLASSROOM SETUP"
echo "========================================"

# 1. Check Docker
if ! command -v docker >/dev/null 2>&1; then
    echo "ERROR: Docker is not installed."
    exit 1
fi

if ! docker compose version >/dev/null 2>&1; then
    echo "ERROR: Docker Compose is unavailable."
    exit 1
fi

if ! docker info >/dev/null 2>&1; then
    echo "ERROR: Docker daemon is not running or accessible."
    exit 1
fi

echo "[PASS] Docker is available"

# 2. Prepare environment files securely
umask 077

missing_config=0

for service in backend ai-engine
do
    env_file="$service/.env"
    template="$service/.env.example"

    if [ -f "$env_file" ]; then
        echo "[PASS] Existing $env_file preserved"
    else
        if [ ! -f "$template" ]; then
            echo "ERROR: Missing $template"
            exit 1
        fi

        cp "$template" "$env_file"
        chmod 600 "$env_file"

        echo "[CREATED] $env_file"
        missing_config=1
    fi
done

if [ "$missing_config" -eq 1 ]; then
    echo ""
    echo "Configure credentials in:"
    echo "  backend/.env"
    echo "  ai-engine/.env"
    echo ""
    echo "Run ./setup.sh again after configuration."
    exit 1
fi

# Validate required credentials without exposing values
validate_env() {
    local file="$1"
    shift

    for key in "$@"; do
        if ! grep -Eq "^${key}=[[:space:]]*[^[:space:]]" "$file"; then
            echo "ERROR: Missing or empty $key in $file"
            return 1
        fi
    done

    echo "[PASS] Required variables present in $file"
}

validate_env backend/.env \
    DB_HOST DB_PORT DB_USER DB_PASSWORD DB_NAME \
    JWT_SECRET OTP_HMAC_SECRET \
    SMTP_USER SMTP_PASSWORD EMAIL_FROM

validate_env ai-engine/.env \
    GEMINI_API_KEY

# 3. Validate Docker Compose
docker compose config --quiet

echo "[PASS] Docker Compose configuration"

# 4. Start core application
# Local Avatar intentionally excluded.
if [ "${1:-}" = "--build" ]; then
    docker compose up -d --build backend ai-engine frontend
else
    docker compose up -d backend ai-engine frontend
fi

# 5. Display service status
docker compose ps

echo ""
echo "========================================"
echo "       AI CLASSROOM SERVICES STARTED"
echo "========================================"
echo "Frontend  : http://localhost:5174"
echo "Backend   : http://localhost:8081/api/health"
echo "AI Engine : http://localhost:8000/health"
echo ""
echo "Local Avatar agent was not started."
echo "Check service health before using the application."

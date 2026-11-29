#!/bin/bash
# Production deployment script for all 6 Go services
# Usage: ./deploy-prod.sh [environment]
# environment: staging | production (default: staging)

set -e

ENVIRONMENT=${1:-staging}
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"

echo "=== Deploying Bhukkad Backend to ${ENVIRONMENT} ==="

# Load environment variables
if [ -f "$ROOT_DIR/infrastructure/prod/.env" ]; then
    export $(cat "$ROOT_DIR/infrastructure/prod/.env" | grep -v '^#' | xargs)
fi

# Validate required env vars
REQUIRED_VARS=("DB_PASSWORD" "JWT_PRIVATE_KEY" "JWT_PUBLIC_KEY")
for var in "${REQUIRED_VARS[@]}"; do
    if [ -z "${!var}" ]; then
        echo "ERROR: $var is not set"
        exit 1
    fi
done

# Build images (if not using pre-built)
if [ "$BUILD_IMAGES" = "true" ]; then
    echo "Building Docker images..."
    for svc in identity catalog commerce engagement admin gateway; do
        docker build -t ghcr.io/bhukkad/$svc:${ENVIRONMENT} -f services/$svc/Dockerfile .
    done
fi

# Deploy with docker-compose
echo "Deploying services..."
cd "$ROOT_DIR/infrastructure/prod"
docker-compose -f docker-compose.yml pull
docker-compose -f docker-compose.yml up -d

# Wait for services to be healthy
echo "Waiting for services to be healthy..."
sleep 30

# Health check
FAILED=0
for port in 8000 8080 8081 8082 8083 8084; do
    if curl -sf "http://localhost:$port/health" > /dev/null; then
        echo "  Port $port: OK"
    else
        echo "  Port $port: FAILED"
        FAILED=$((FAILED+1))
    fi
done

if [ $FAILED -gt 0 ]; then
    echo "ERROR: $FAILED services failed health check"
    exit 1
fi

echo "=== Deployment to ${ENVIRONMENT} complete ==="
echo "Gateway: http://localhost:8000"
echo "Grafana: http://localhost:3000"
echo "Prometheus: http://localhost:9090"
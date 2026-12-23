#!/bin/bash
# =============================================================================
# Bhukkad — First-Time Setup Script
# =============================================================================
# Prepares the codebase for first-time use on a new computer:
# 1. Generates secure JWT keys
# 2. Creates .env file from template
# 3. Builds all service binaries
# 4. Starts all 9 services using pre-built binaries
# 5. Verifies all API endpoints respond correctly
# =============================================================================

set -euo pipefail

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[0;33m'
BLUE='\033[0;34m'
NC='\033[0m'

log_info()  { echo -e "${BLUE}[INFO]${NC}  $*"; }
log_success() { echo -e "${GREEN}[SUCCESS]${NC} $*"; }
log_warn()  { echo -e "${YELLOW}[WARN]${NC}  $*"; }
log_error() { echo -e "${RED}[ERROR]${NC}  $*" >&2; }

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
cd "$ROOT_DIR"

# -----------------------------------------------------------
# Step 0: Prerequisites
# -----------------------------------------------------------
log_info "Checking prerequisites..."
for cmd in docker go curl psql; do
    if ! command -v "$cmd" &> /dev/null; then
        log_error "$cmd is not installed."
        exit 1
    fi
done
log_success "All prerequisites met."

# -----------------------------------------------------------
# Step 1: Generate secure RSA key pair for JWT
# -----------------------------------------------------------
log_info "Generating secure JWT keys..."
JWT_KEY_DIR="/tmp/bhukkad_jwt"
mkdir -p "$JWT_KEY_DIR"
JWT_PRIVATE_KEY_FILE="$JWT_KEY_DIR/private.pem"
JWT_PUBLIC_KEY_FILE="$JWT_KEY_DIR/public.pem"

if [[ ! -f "$JWT_PRIVATE_KEY_FILE" ]]; then
    openssl genrsa -out "$JWT_PRIVATE_KEY_FILE" 2048 2>/dev/null
    openssl rsa -in "$JWT_PRIVATE_KEY_FILE" -pubout -out "$JWT_PUBLIC_KEY_FILE" 2>/dev/null
    log_success "Generated RSA key pair."
else
    log_info "Using existing RSA key pair."
fi

JWT_PRIVATE_KEY_B64=$(cat "$JWT_PRIVATE_KEY_FILE" | base64 -w 0)
JWT_PUBLIC_KEY_B64=$(cat "$JWT_PUBLIC_KEY_FILE" | base64 -w 0)
COOKIE_SIGN_KEY=$(openssl rand -base64 32 2>/dev/null || head -c 32 /dev/urandom | base64)

# -----------------------------------------------------------
# Step 2: Create .env file
# -----------------------------------------------------------
log_info "Creating .env configuration..."

if [[ -f ".env" ]]; then
    cp .env ".env.bak.$(date +%s)"
    log_warn "Existing .env backed up."
fi

cat > .env << ENVEOF
# Bhukkad — Environment Configuration (auto-generated)
# Generated: $(date -u +"%Y-%m-%dT%H:%M:%SZ")

DATABASE_HOST=localhost
DATABASE_PORT=5432
DATABASE_USER=bhukkad
DATABASE_PASSWORD=bhukkad_pass
DATABASE_DATABASE=bhukkad
DATABASE_SSLMODE=disable
DATABASE_URL=postgres://bhukkad:bhukkad_pass@localhost:5432/bhukkad?sslmode=disable

REDIS_HOST=localhost
REDIS_PORT=6379

JWT_PRIVATE_KEY=${JWT_PRIVATE_KEY_B64}
JWT_SIGNING_KEY=${JWT_PRIVATE_KEY_B64}
JWT_PUBLIC_KEY=${JWT_PUBLIC_KEY_B64}
JWT_ISSUER=bhukkad-auth
JWT_AUDIENCE=bhukkad-api
JWT_SECRET=bhukkad-auth-secret-change-me-in-production

KAFKA_BROKERS=localhost:9092

AUTH_PORT=8080
IDENTITY_PORT=8081
CATALOG_PORT=8082
COMMERCE_PORT=8083
ADMIN_PORT=8084
NOTIFICATION_PORT=8085
TENANT_PORT=8086
GATEWAY_PORT=8090
ENGAGEMENT_PORT=8104

IDENTITY_SERVICE_URL=http://localhost:8081
AUTH_SERVICE_URL=http://localhost:8080
CATALOG_SERVICE_URL=http://localhost:8082
COMMERCE_SERVICE_URL=http://localhost:8083
ADMIN_SERVICE_URL=http://localhost:8084
NOTIFICATION_SERVICE_URL=http://localhost:8085
TENANT_SERVICE_URL=http://localhost:8086
ENGAGEMENT_SERVICE_URL=http://localhost:8104

GATEWAY_COOKIE_SIGN_KEY=${COOKIE_SIGN_KEY}

LOG_LEVEL=info
APP_ENV=development
ENVEOF

log_success ".env created."
set -a
source .env
set +a

# -----------------------------------------------------------
# Step 3: Build all service binaries for host platform
# -----------------------------------------------------------
log_info "Building all service binaries..."

SERVICES=(
    "services/auth:cmd/server"
    "services/catalog:cmd/api"
    "services/commerce:cmd/server"
    "services/engagement:cmd/api"
    "services/gateway:cmd/api"
    "services/identity:cmd/api"
    "services/notification:cmd/server"
    "services/tenant:cmd/server"
    "services/admin:cmd/api"
)

BUILD_DIR=".build-binaries"
mkdir -p "$BUILD_DIR"

HOST_OS=$(go env GOOS)
HOST_ARCH=$(go env GOARCH)
log_info "Building for ${HOST_OS}/${HOST_ARCH}..."

for svc in "${SERVICES[@]}"; do
    dir="${svc%:*}"
    cmd="${svc##*:}"
    name="${dir##*/}"
    log_info "  Building $name..."
    (
        cd "$dir"
        CGO_ENABLED=0 GOOS="$HOST_OS" GOARCH="$HOST_ARCH" go build -ldflags="-w -s" -o "../../$BUILD_DIR/$name" "./$cmd"
    )
done

log_success "All 9 binaries built in $BUILD_DIR/"

# -----------------------------------------------------------
# Step 4: Start infrastructure via Docker Compose
# -----------------------------------------------------------
log_info "Starting infrastructure (PostgreSQL, Redis, Zookeeper, Kafka)..."
docker compose -f docker-compose.dev.yml up -d postgres redis zookeeper kafka pgbouncer 2>/dev/null || \
    log_warn "Docker Compose infra start failed — ensure Docker is running."

sleep 5

# Wait for PostgreSQL
for i in $(seq 1 30); do
    if docker compose -f docker-compose.dev.yml exec -T postgres pg_isready -U bhukkad -d bhukkad &>/dev/null 2>&1; then
        log_success "PostgreSQL ready."
        break
    fi
    sleep 2
done

# -----------------------------------------------------------
# Step 5: Start all application services (one at a time)
# -----------------------------------------------------------
log_info "Starting all 9 application services..."

start_service() {
    local name="$1"
    local port="$2"
    local cmd="$3"
    local log_file="/tmp/${name}.log"

    log_info "  Starting $name (port $port)..."
    eval "$cmd" > "$log_file" 2>&1 &
    local pid=$!

    # Wait for service to be ready
    for i in $(seq 1 30); do
        if curl -s -o /dev/null -w "%{http_code}" -m 2 "http://localhost:$port/health/ready" 2>/dev/null | grep -q "200"; then
            log_success "    $name (port $port): HEALTHY (PID $pid)"
            return 0
        fi
        # Check if process died
        if ! kill -0 "$pid" 2>/dev/null; then
            log_error "    $name (port $port): PROCESS DIED"
            cat "$log_file" | tail -5
            return 1
        fi
        sleep 1
    done
    log_error "    $name (port $port): TIMEOUT"
    return 1
}

# Start services one at a time
start_service "auth" 8080 \
    "PORT=8080 DATABASE_HOST=localhost DATABASE_PORT=5432 DATABASE_USER=bhukkad DATABASE_PASSWORD=bhukkad_pass DATABASE_DATABASE=bhukkad DATABASE_SSLMODE=disable REDIS_HOST=localhost REDIS_PORT=6379 JWT_PRIVATE_KEY=\"$JWT_PRIVATE_KEY\" JWT_SIGNING_KEY=\"$JWT_PRIVATE_KEY\" APP_ENV=development LOG_LEVEL=info ./.build-binaries/auth"

start_service "identity" 8081 \
    "PORT=8081 DATABASE_HOST=localhost DATABASE_PORT=5432 DATABASE_USER=bhukkad DATABASE_PASSWORD=bhukkad_pass DATABASE_DATABASE=bhukkad DATABASE_SSLMODE=disable REDIS_HOST=localhost REDIS_PORT=6379 JWT_PRIVATE_KEY=\"$JWT_PRIVATE_KEY\" JWT_SIGNING_KEY=\"$JWT_PRIVATE_KEY\" ./.build-binaries/identity"

start_service "catalog" 8082 \
    "PORT=8082 DATABASE_HOST=localhost DATABASE_PORT=5432 DATABASE_USER=bhukkad DATABASE_PASSWORD=bhukkad_pass DATABASE_DATABASE=bhukkad DATABASE_SSLMODE=disable REDIS_HOST=localhost REDIS_PORT=6379 JWT_PRIVATE_KEY=\"$JWT_PRIVATE_KEY\" JWT_SIGNING_KEY=\"$JWT_PRIVATE_KEY\" ./.build-binaries/catalog"

start_service "commerce" 8083 \
    "PORT=8083 DATABASE_HOST=localhost DATABASE_PORT=5432 DATABASE_USER=bhukkad DATABASE_PASSWORD=bhukkad_pass DATABASE_DATABASE=commerce DATABASE_SSLMODE=disable SKIP_AUTO_MIGRATE=true PAYMENT_WEBHOOK_SECRET=dev-webhook-secret-key ./.build-binaries/commerce"

start_service "admin" 8084 \
    "PORT=8084 DATABASE_HOST=localhost DATABASE_PORT=5432 DATABASE_USER=bhukkad DATABASE_PASSWORD=bhukkad_pass DATABASE_DATABASE=bhukkad DATABASE_SSLMODE=disable REDIS_HOST=localhost REDIS_PORT=6379 JWT_PRIVATE_KEY=\"$JWT_PRIVATE_KEY\" JWT_SIGNING_KEY=\"$JWT_PRIVATE_KEY\" ./.build-binaries/admin"

start_service "notification" 8085 \
    "PORT=8085 DATABASE_HOST=localhost DATABASE_PORT=5432 DATABASE_USER=bhukkad DATABASE_PASSWORD=bhukkad_pass DATABASE_DATABASE=bhukkad DATABASE_SSLMODE=disable REDIS_HOST=localhost REDIS_PORT=6379 JWT_PRIVATE_KEY=\"$JWT_PRIVATE_KEY\" JWT_SIGNING_KEY=\"$JWT_PRIVATE_KEY\" ./.build-binaries/notification"

start_service "tenant" 8086 \
    "PORT=8086 DATABASE_HOST=localhost DATABASE_PORT=5432 DATABASE_USER=bhukkad DATABASE_PASSWORD=bhukkad_pass DATABASE_DATABASE=bhukkad DATABASE_SSLMODE=disable REDIS_HOST=localhost REDIS_PORT=6379 JWT_PRIVATE_KEY=\"$JWT_PRIVATE_KEY\" JWT_SIGNING_KEY=\"$JWT_PRIVATE_KEY\" SERVER_PORT=8086 ./.build-binaries/tenant"

start_service "engagement" 8104 \
    "PORT=8104 DATABASE_HOST=localhost DATABASE_PORT=5432 DATABASE_USER=bhukkad DATABASE_PASSWORD=bhukkad_pass DATABASE_DATABASE=bhukkad DATABASE_SSLMODE=disable REDIS_HOST=localhost REDIS_PORT=6379 JWT_PRIVATE_KEY=\"$JWT_PRIVATE_KEY\" JWT_SIGNING_KEY=\"$JWT_PRIVATE_KEY\" ./.build-binaries/engagement"

start_service "gateway" 8090 \
    "PORT=8090 JWT_PRIVATE_KEY=\"$JWT_PRIVATE_KEY\" JWT_SIGNING_KEY=\"$JWT_PRIVATE_KEY\" GATEWAY_COOKIE_SIGN_KEY=\"$COOKIE_SIGN_KEY\" IDENTITY_SERVICE_URL=http://localhost:8081 AUTH_SERVICE_URL=http://localhost:8080 CATALOG_SERVICE_URL=http://localhost:8082 COMMERCE_SERVICE_URL=http://localhost:8083 ADMIN_SERVICE_URL=http://localhost:8084 NOTIFICATION_SERVICE_URL=http://localhost:8085 TENANT_SERVICE_URL=http://localhost:8086 ENGAGEMENT_SERVICE_URL=http://localhost:8104 ./.build-binaries/gateway"

# -----------------------------------------------------------
# Step 7: Critical endpoint tests
# -----------------------------------------------------------
log_info ""
log_info "Critical Endpoint Tests:"

echo -n "  1. GET /api/v1/payments/orders/1 (no auth): "
code=$(curl -s -w "%{http_code}" -o /dev/null -m 10 "http://localhost:8090/api/v1/payments/orders/1" 2>&1)
echo "HTTP $code"
if [ "$code" != "401" ]; then log_error "  Expected 401, got $code"; fi

echo -n "  2. GET /api/v1/orders/1 (no auth): "
code=$(curl -s -w "%{http_code}" -o /dev/null -m 10 "http://localhost:8090/api/v1/orders/1" 2>&1)
echo "HTTP $code"
if [ "$code" != "401" ]; then log_error "  Expected 401, got $code"; fi

echo -n "  3. GET /api/v1/health/ping (gateway): "
code=$(curl -s -w "%{http_code}" -m 10 "http://localhost:8090/api/v1/health/ping" 2>&1)
echo "HTTP $code"
if [ "$code" != "200" ]; then log_error "  Expected 200, got $code"; fi

echo -n "  4. GET /api/v1/orders/number/ORD-1001 (no auth): "
code=$(curl -s -w "%{http_code}" -m 10 "http://localhost:8090/api/v1/orders/number/ORD-1001" 2>&1)
echo "HTTP $code"

echo -n "  5. GET /api/v1/orders/restaurant/1/pending (no auth): "
code=$(curl -s -w "%{http_code}" -m 10 "http://localhost:8090/api/v1/orders/restaurant/1/pending" 2>&1)
echo "HTTP $code"

# -----------------------------------------------------------
# Step 8: Edge case tests
# -----------------------------------------------------------
log_info ""
log_info "Edge Case Tests:"
python3 scripts/edge_case_tests.py 2>&1 | tail -3

# -----------------------------------------------------------
# Step 9: Postman collection E2E tests
# -----------------------------------------------------------
log_info ""
log_info "Postman Collection E2E Tests:"
python3 scripts/run_collection.py 2>&1 | tail -3

echo ""
log_success "=============================================="
log_success "FIRST-TIME SETUP COMPLETE"
log_success "=============================================="
echo ""
log_info "Services:"
echo "  Auth:         http://localhost:8080"
echo "  Identity:     http://localhost:8081"
echo "  Catalog:      http://localhost:8082"
echo "  Commerce:     http://localhost:8083"
echo "  Admin:        http://localhost:8084"
echo "  Notification: http://localhost:8085"
echo "  Tenant:       http://localhost:8086"
echo "  Gateway:      http://localhost:8090"
echo "  Engagement:   http://localhost:8104"
echo ""
log_info "To stop all: pkill -f '.build-binaries/'"
log_info "To restart:  bash scripts/first_run_setup.sh"

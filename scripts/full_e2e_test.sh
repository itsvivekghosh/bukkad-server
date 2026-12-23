#!/bin/bash
set -e

cd /Users/vivekghosh/Documents/vivekghosh/bhukkad/backend-server

export JWT_PRIVATE_KEY="$(cat /tmp/jwt_private.pem 2>/dev/null || echo 'test-key')"
export DATABASE_HOST=localhost
export DATABASE_PORT=5432
export DATABASE_USER=bhukkad
export DATABASE_PASSWORD=bhukkad_pass
export DATABASE_DATABASE=bhukkad
export DATABASE_SSLMODE=disable
export REDIS_HOST=localhost
export REDIS_PORT=6379
export JWT_SIGNING_KEY="$JWT_PRIVATE_KEY"
export APP_ENV=development
export LOG_LEVEL=info
export PAYMENT_WEBHOOK_SECRET="dev-webhook-secret-key"
export DATABASE_URL="postgres://bhukkad:bhukkad_pass@localhost:5432/bhukkad?sslmode=disable"

echo "=== Starting all 9 services ==="

pkill -f ".build-binaries/" 2>/dev/null || true
sleep 2

PORT=8080 DATABASE_HOST=localhost DATABASE_PORT=5432 DATABASE_USER=bhukkad DATABASE_PASSWORD=bhukkad_pass DATABASE_DATABASE=bhukkad DATABASE_SSLMODE=disable REDIS_HOST=localhost REDIS_PORT=6379 JWT_PRIVATE_KEY="$JWT_PRIVATE_KEY" JWT_SIGNING_KEY="$JWT_PRIVATE_KEY" nohup ./.build-binaries/auth > /tmp/auth.log 2>&1 &
PORT=8081 DATABASE_HOST=localhost DATABASE_PORT=5432 DATABASE_USER=bhukkad DATABASE_PASSWORD=bhukkad_pass DATABASE_DATABASE=bhukkad DATABASE_SSLMODE=disable REDIS_HOST=localhost REDIS_PORT=6379 JWT_PRIVATE_KEY="$JWT_PRIVATE_KEY" JWT_SIGNING_KEY="$JWT_PRIVATE_KEY" nohup ./.build-binaries/identity > /tmp/identity.log 2>&1 &
PORT=8082 DATABASE_HOST=localhost DATABASE_PORT=5432 DATABASE_USER=bhukkad DATABASE_PASSWORD=bhukkad_pass DATABASE_DATABASE=bhukkad DATABASE_SSLMODE=disable REDIS_HOST=localhost REDIS_PORT=6379 JWT_PRIVATE_KEY="$JWT_PRIVATE_KEY" JWT_SIGNING_KEY="$JWT_PRIVATE_KEY" nohup ./.build-binaries/catalog > /tmp/catalog.log 2>&1 &
PORT=8083 DATABASE_HOST=localhost DATABASE_PORT=5432 DATABASE_USER=bhukkad DATABASE_PASSWORD=bhukkad_pass DATABASE_DATABASE=commerce DATABASE_SSLMODE=disable SKIP_AUTO_MIGRATE=true PAYMENT_WEBHOOK_SECRET=dev-webhook-secret-key nohup ./.build-binaries/commerce > /tmp/commerce.log 2>&1 &
PORT=8084 DATABASE_HOST=localhost DATABASE_PORT=5432 DATABASE_USER=bhukkad DATABASE_PASSWORD=bhukkad_pass DATABASE_DATABASE=bhukkad DATABASE_SSLMODE=disable REDIS_HOST=localhost REDIS_PORT=6379 JWT_PRIVATE_KEY="$JWT_PRIVATE_KEY" JWT_SIGNING_KEY="$JWT_PRIVATE_KEY" nohup ./.build-binaries/admin > /tmp/admin.log 2>&1 &
PORT=8085 DATABASE_HOST=localhost DATABASE_PORT=5432 DATABASE_USER=bhukkad DATABASE_PASSWORD=bhukkad_pass DATABASE_DATABASE=bhukkad DATABASE_SSLMODE=disable REDIS_HOST=localhost REDIS_PORT=6379 JWT_PRIVATE_KEY="$JWT_PRIVATE_KEY" JWT_SIGNING_KEY="$JWT_PRIVATE_KEY" nohup ./.build-binaries/notification > /tmp/notification.log 2>&1 &
PORT=8086 DATABASE_HOST=localhost DATABASE_PORT=5432 DATABASE_USER=bhukkad DATABASE_PASSWORD=bhukkad_pass DATABASE_DATABASE=bhukkad DATABASE_SSLMODE=disable REDIS_HOST=localhost REDIS_PORT=6379 JWT_PRIVATE_KEY="$JWT_PRIVATE_KEY" JWT_SIGNING_KEY="$JWT_PRIVATE_KEY" SERVER_PORT=8086 nohup ./.build-binaries/tenant > /tmp/tenant.log 2>&1 &
PORT=8104 DATABASE_HOST=localhost DATABASE_PORT=5432 DATABASE_USER=bhukkad DATABASE_PASSWORD=bhukkad_pass DATABASE_DATABASE=bhukkad DATABASE_SSLMODE=disable REDIS_HOST=localhost REDIS_PORT=6379 JWT_PRIVATE_KEY="$JWT_PRIVATE_KEY" JWT_SIGNING_KEY="$JWT_PRIVATE_KEY" nohup ./.build-binaries/engagement > /tmp/engagement.log 2>&1 &
PORT=8090 JWT_PRIVATE_KEY="$JWT_PRIVATE_KEY" JWT_SIGNING_KEY="$JWT_PRIVATE_KEY" GATEWAY_COOKIE_SIGN_KEY=dev-cookie-sign-key-do-not-use-in-production IDENTITY_SERVICE_URL=http://localhost:8081 AUTH_SERVICE_URL=http://localhost:8080 CATALOG_SERVICE_URL=http://localhost:8082 COMMERCE_SERVICE_URL=http://localhost:8083 ADMIN_SERVICE_URL=http://localhost:8084 NOTIFICATION_SERVICE_URL=http://localhost:8085 TENANT_SERVICE_URL=http://localhost:8086 ENGAGEMENT_SERVICE_URL=http://localhost:8104 nohup ./.build-binaries/gateway > /tmp/gateway.log 2>&1 &

echo "Waiting 12 seconds for services..."
sleep 12

echo ""
echo "=== Service Health ==="
all_ok=true
for port in 8080 8081 8082 8083 8084 8085 8086 8090 8104; do
  code=$(curl -s -o /dev/null -w "%{http_code}" -m 5 "http://localhost:$port/health/ready" 2>/dev/null || echo "000")
  echo "Port $port: $code"
  if [ "$code" != "200" ]; then all_ok=false; fi
done

if ! $all_ok; then
  echo "Some services not healthy!"
  exit 1
fi

echo ""
echo "=== Critical Endpoint Tests ==="

echo -n "1. GET /api/v1/payments/orders/1 (no auth): "
code=$(curl -s -w "%{http_code}" -m 10 "http://localhost:8090/api/v1/payments/orders/1" 2>&1)
echo "HTTP $code"

echo -n "2. GET /api/v1/orders/1 (no auth): "
code=$(curl -s -w "%{http_code}" -m 10 "http://localhost:8090/api/v1/orders/1" 2>&1)
echo "HTTP $code"

echo -n "3. GET /api/v1/health/ping (gateway): "
code=$(curl -s -w "%{http_code}" -m 10 "http://localhost:8090/api/v1/health/ping" 2>&1)
echo "HTTP $code"

echo -n "4. GET /api/v1/orders/number/ORD-1001 (no auth): "
code=$(curl -s -w "%{http_code}" -m 10 "http://localhost:8090/api/v1/orders/number/ORD-1001" 2>&1)
echo "HTTP $code"

echo -n "5. GET /api/v1/orders/restaurant/1/pending (no auth): "
code=$(curl -s -w "%{http_code}" -m 10 "http://localhost:8090/api/v1/orders/restaurant/1/pending" 2>&1)
echo "HTTP $code"

echo ""
echo "=== Edge Case Tests ==="
python3 scripts/edge_case_tests.py 2>&1 | grep -E "Successes|Failures"

echo ""
echo "=== Postman Collection Tests ==="
python3 scripts/run_collection.py 2>&1 | tail -3

echo ""
echo "=== ALL TESTS COMPLETE ==="

#!/usr/bin/env bash
# E2E orchestration: start all Bhukkad services, wait for health, run the
# curl harness, then tear everything down. Runs in the foreground so process
# lifetime is tied to this script (background-process managers reap children
# between tool calls on this host).
set -u
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
BIN=/tmp/bhukkad-e2e/bin
LOG=/tmp/bhukkad-e2e/logs
mkdir -p "$LOG"
PIDS=()

cleanup() {
  echo "=== tearing down ==="
  for pid in "${PIDS[@]:-}"; do
    [ -n "$pid" ] && kill "$pid" 2>/dev/null
  done
  wait 2>/dev/null
}
trap cleanup EXIT INT TERM

# Pre-clean: kill any stale listeners on service ports (orphaned prefork
# children from earlier runs otherwise serve stale code on these ports).
python3 - <<'PYEOF'
import subprocess, os, signal
for port in [8080, 8081, 8090, 8101, 8102, 8103, 8104, 8105, 8107]:
    out = subprocess.run(["lsof", "-nP", f"-iTCP:{port}", "-sTCP:LISTEN"], capture_output=True, text=True).stdout
    for line in out.splitlines()[1:]:
        parts = line.split()
        if len(parts) >= 2 and parts[1].isdigit():
            pid = int(parts[1])
            if pid == os.getpid():
                continue
            print(f"killing stale listener pid={pid} on :{port} ({parts[0]})")
            try:
                os.kill(pid, signal.SIGKILL)
            except ProcessLookupError:
                pass
PYEOF
sleep 1

start() { # name logfile cwd cmd...
  local name="$1" log="$2" dir="$3"; shift 3
  echo "starting $name"
  # exec inside subshell so $! is the real binary PID (killable on teardown;
  # plain subshell left orphans whose DB connections exhausted Postgres)
  (cd "$dir" && exec "$@") >"$LOG/$log" 2>&1 &
  PIDS+=($!)
}

export JWT_PRIVATE_KEY="$(cat /tmp/bhukkad-e2e/rsa.pem)"
export JWKS_URL=http://127.0.0.1:8107/.well-known/jwks.json
export JWT_ISSUER=bhukkad-auth JWT_AUDIENCE=bhukkad-api

start identity identity.log "$ROOT/services/identity" \
  env PORT=8107 DATABASE_URL='postgres://bhukkad:bhukkad_pass@localhost:5432/identity_e2e?sslmode=disable' \
  DB_HOST=localhost DB_PORT=5432 DB_USER=bhukkad DB_PASSWORD=bhukkad_pass DB_NAME=identity_e2e \
  IDENTITY_SERVICE_TOKEN=e2e-internal-service-token \
  REDIS_HOST=localhost REDIS_PORT=6379 RATE_LIMIT_RPS=10000 RATE_LIMIT_BURST=10000 "$BIN/identity"

# wait for identity JWKS (others validate against it at startup)
for i in $(seq 1 30); do
  curl -sf -m 3 http://127.0.0.1:8107/.well-known/jwks.json >/dev/null && break
  sleep 1
done
echo "identity JWKS up"

start catalog catalog.log "$ROOT/services/catalog" \
  env DB_HOST=localhost DB_PORT=5432 DB_USER=bhukkad DB_PASSWORD=bhukkad_pass DB_NAME=bhukkad DB_SSLMODE=disable \
  REDIS_ADDR=localhost:6379 "$BIN/catalog"

start commerce commerce.log "$ROOT/services/commerce" \
  env SERVER_PORT=8103 DATABASE_HOST=localhost DATABASE_PORT=5432 DATABASE_USER=bhukkad DATABASE_PASSWORD=bhukkad_pass \
  DATABASE_NAME=commerce DATABASE_SSLMODE=disable REDIS_HOST=localhost REDIS_PORT=6379 KAFKA_BROKERS=localhost:9092 \
  JWT_JWKS_URL=http://127.0.0.1:8107/.well-known/jwks.json RAZORPAY_KEY=test_key RAZORPAY_SECRET=test_secret RATE_LIMIT_RPS=100000 "$BIN/commerce"

start engagement engagement.log "$ROOT/services/engagement" \
  env DATABASE_URL='postgres://bhukkad:bhukkad_pass@localhost:5432/engagement?sslmode=disable' REDIS_ADDR=localhost:6379 \
  COMMERCE_SERVICE_URL=http://127.0.0.1:8103 CATALOG_SERVICE_URL=http://127.0.0.1:8101 ENGAGEMENT_SERVICE_URL=http://127.0.0.1:8104 "$BIN/engagement"

start admin admin.log "$ROOT/services/admin" \
  env DATABASE_URL='postgres://bhukkad:bhukkad_pass@localhost:5432/bhukkad?sslmode=disable' REDIS_ADDR=localhost:6379 \
  REDIS_HOST=localhost REDIS_PORT=6379 REDIS_PASSWORD= PORT=8102 IDENTITY_SERVICE_URL=http://127.0.0.1:8107 \
  IDENTITY_SERVICE_TOKEN=e2e-internal-service-token CATALOG_SERVICE_URL=http://127.0.0.1:8101 \
  ORDER_SERVICE_URL=http://127.0.0.1:8103 WALLET_SERVICE_URL=http://127.0.0.1:8103 \
  COMMERCE_SERVICE_URL=http://127.0.0.1:8103 ENGAGEMENT_SERVICE_URL=http://127.0.0.1:8104 "$BIN/admin"

start notification notification.log "$ROOT/services/notification" \
  env SERVER_PORT=8105 DATABASE_URL='postgres://bhukkad:bhukkad_pass@localhost:5432/notification_e2e?sslmode=disable' \
  DB_HOST=localhost DB_PORT=5432 DB_USER=bhukkad DB_PASSWORD=bhukkad_pass DB_NAME=notification_e2e \
  REDIS_HOST=localhost REDIS_PORT=6379 "$BIN/notification"

start tenant tenant.log /tmp/bhukkad-e2e/tenant-run "$BIN/tenant"

start auth auth.log "$ROOT/services/auth" \
  env AUTH_GRPC_PORT=9095 JWT_PRIVATE_KEY="$(cat /tmp/bhukkad-e2e/rsa.pem)" DB_HOST=localhost DB_PORT=5432 DB_USER=bhukkad DB_PASSWORD=bhukkad_pass DB_NAME=bhukkad \
  REDIS_HOST=localhost REDIS_PORT=6379 "$BIN/auth"

start gateway gateway.log "$ROOT/services/gateway" \
  env PORT=8090 DATABASE_URL='postgres://bhukkad:bhukkad_pass@localhost:5432/bhukkad?sslmode=disable' \
  REDIS_ADDR=localhost:6379 REDIS_HOST=localhost REDIS_PORT=6379 \
  IDENTITY_SERVICE_URL=http://127.0.0.1:8107 CATALOG_SERVICE_URL=http://127.0.0.1:8101 \
  COMMERCE_SERVICE_URL=http://127.0.0.1:8103 ENGAGEMENT_SERVICE_URL=http://127.0.0.1:8104 \
  ADMIN_SERVICE_URL=http://127.0.0.1:8102 TENANT_SERVICE_URL=http://127.0.0.1:8081 NOTIFICATION_SERVICE_URL=http://127.0.0.1:8105 GATEWAY_COOKIE_SIGN_KEY=e2e-dev-cookie-signing-key-change-me APP_ENV=development "$BIN/gateway"

echo "waiting for health endpoints..."
for url in \
  http://127.0.0.1:8080/health/live \
  http://127.0.0.1:8081/health/ready \
  http://127.0.0.1:8101/health/ready \
  http://127.0.0.1:8102/health \
  http://127.0.0.1:8103/health/ready \
  http://127.0.0.1:8104/health/ready \
  http://127.0.0.1:8105/health/ready \
  http://127.0.0.1:8107/health/ready \
  http://127.0.0.1:8090/health ; do
  ok=0
  for i in $(seq 1 40); do
    code=$(curl -s -m 5 -o /dev/null -w "%{http_code}" "$url" || true)
    if [ "$code" = "200" ]; then ok=1; break; fi
    sleep 1
  done
  echo "$url -> $([ $ok = 1 ] && echo OK || echo TIMEOUT)"
done

echo "=== running E2E curl harness ==="
python3 "$ROOT/scripts/e2e_curl_harness.py" --report /tmp/bhukkad-e2e/report-final.json
echo "harness exit: $?"

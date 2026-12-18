#!/usr/bin/env bash
# Local chaos smoke: freeze (SIGSTOP) the commerce process to simulate a hung
# pod, verify (a) commerce becomes unreachable, (b) catalog still serves via
# gateway, (c) after SIGCONT commerce recovers. Works against the e2e stack
# started by scripts/e2e_run_all.sh (ports 8103 commerce, 8090 gateway).
set -u
GW="${GW:-http://127.0.0.1:8090}"
COMMERCE_PORT="${COMMERCE_PORT:-8103}"
PASS=0; FAIL=0
freeze_tree() { local pid=$1; for child in $(pgrep -P "$pid" 2>/dev/null); do freeze_tree "$child"; done; kill -STOP "$pid" 2>/dev/null; }
resume_tree() { local pid=$1; kill -CONT "$pid" 2>/dev/null; for child in $(pgrep -P "$pid" 2>/dev/null); do resume_tree "$child"; done; }
trap 'kill -CONT ${REDIS_PID:-} ${KAFKA_PID:-} ${PID:-} ${CATPID:-} 2>/dev/null; [ -n "${PGPID:-}" ] && resume_tree "$PGPID" 2>/dev/null; true' EXIT
ok()  { echo "PASS: $1"; PASS=$((PASS+1)); }
bad() { echo "FAIL: $1"; FAIL=$((FAIL+1)); }

PID=$(lsof -nP -iTCP:$COMMERCE_PORT -sTCP:LISTEN 2>/dev/null | awk 'NR==2{print $2}')
if [ -z "$PID" ]; then echo "FAIL: commerce not listening on $COMMERCE_PORT"; exit 1; fi
echo "commerce pid=$PID — freezing (SIGSTOP)"
kill -STOP "$PID"
sleep 1

# Commerce health should now time out / fail
if curl -s -m 3 -o /dev/null "http://127.0.0.1:$COMMERCE_PORT/health/ready" 2>/dev/null; then
  bad "commerce health still responds while frozen"
else
  ok "commerce unreachable while frozen"
fi

# Catalog via gateway must remain available (blast radius confined)
CODE=$(curl -s -m 10 -o /dev/null -w '%{http_code}' "$GW/api/v1/restaurants?page=1&page_size=1")
if [ "$CODE" = "200" ]; then ok "catalog via gateway still 200 while commerce frozen"; else bad "catalog via gateway returned $CODE while commerce frozen"; fi

echo "resuming commerce (SIGCONT)"
kill -CONT "$PID"
sleep 3
CODE=$(curl -s -m 10 -o /dev/null -w '%{http_code}' "http://127.0.0.1:$COMMERCE_PORT/health/ready")
if [ "$CODE" = "200" ]; then ok "commerce recovered after SIGCONT"; else bad "commerce health after resume = $CODE"; fi

# Scenario 2: freeze catalog — commerce direct order path must stay healthy
CATPID=$(lsof -nP -iTCP:8101 -sTCP:LISTEN 2>/dev/null | awk 'NR==2{print $2}')
if [ -n "$CATPID" ]; then
  echo "catalog pid=$CATPID — freezing (SIGSTOP)"
  kill -STOP "$CATPID"; sleep 1
  CODE=$(curl -s -m 10 -o /dev/null -w '%{http_code}' "http://127.0.0.1:$COMMERCE_PORT/health/ready")
  if [ "$CODE" = "200" ]; then ok "commerce direct health still 200 while catalog frozen"; else bad "commerce health = $CODE while catalog frozen"; fi
  echo "resuming catalog (SIGCONT)"
  kill -CONT "$CATPID"; sleep 2
  CODE=$(curl -s -m 10 -o /dev/null -w '%{http_code}' "http://127.0.0.1:8101/health/ready")
  if [ "$CODE" = "200" ]; then ok "catalog recovered after SIGCONT"; else bad "catalog health after resume = $CODE"; fi
else
  bad "catalog pid not found on 8101"
fi

# Scenario 3: freeze Redis — warmed L1 cache must keep catalog reads serving
REDIS_PID=$(lsof -nP -iTCP:6379 -sTCP:LISTEN 2>/dev/null | awk 'NR==2{print $2}')
if [ -n "$REDIS_PID" ]; then
  echo "redis pid=$REDIS_PID — freezing (SIGSTOP)"
  kill -STOP "$REDIS_PID"; sleep 1
  DCODE=$(curl -s -m 10 -o /dev/null -w '%{http_code}' "http://127.0.0.1:8101/api/v1/restaurants?page=1&page_size=1")
  echo "direct catalog while redis frozen: $DCODE"
  CODE=$(curl -s -m 10 -o /dev/null -w '%{http_code}' "$GW/api/v1/restaurants?page=1&page_size=1")
  echo "via gateway while redis frozen: $CODE"
  if [ "$CODE" = "200" ]; then ok "catalog reads still 200 while redis frozen (L1/compute fallback)"; else bad "catalog returned $CODE while redis frozen"; fi
  kill -CONT "$REDIS_PID"; sleep 1
  ok "redis resumed"
else
  bad "redis pid not found on 6379"
fi

# Scenario 4: freeze PostgreSQL — DB-backed health must fail, cached catalog reads survive
PGPID=$(lsof -nP -iTCP:5432 -sTCP:LISTEN 2>/dev/null | awk 'NR==2{print $2}')
if [ -n "$PGPID" ]; then
  echo "postgres pid=$PGPID — freezing process tree (SIGSTOP)"
  freeze_tree "$PGPID"; sleep 1
  CODE=$(curl -s -m 5 -o /dev/null -w '%{http_code}' "http://127.0.0.1:8107/health/ready" 2>/dev/null || echo 000)
  if [ "$CODE" = "503" ] || [ "$CODE" = "000" ]; then
    ok "identity health not-ready while PG frozen (got $CODE)"
  else
    bad "identity health returned $CODE while PG frozen (ready must fail without DB)"
  fi
  CODE=$(curl -s -m 10 -o /dev/null -w '%{http_code}' "$GW/api/v1/restaurants?page=1&page_size=1")
  if [ "$CODE" = "200" ]; then ok "catalog cached reads still 200 while PG frozen"; else bad "catalog returned $CODE while PG frozen"; fi
  echo "resuming postgres tree (SIGCONT)"
  resume_tree "$PGPID"; sleep 3
  CODE=$(curl -s -m 10 -o /dev/null -w '%{http_code}' "http://127.0.0.1:8107/health/ready")
  if [ "$CODE" = "200" ]; then ok "identity healthy after PG resume"; else bad "identity health after resume = $CODE"; fi
else
  bad "postgres pid not found on 5432"
fi

# Scenario 5: freeze Kafka — order creation must still succeed (outbox buffers events)
KAFKA_PID=$(lsof -nP -iTCP:9092 -sTCP:LISTEN 2>/dev/null | awk 'NR==2{print $2}')
if [ -n "$KAFKA_PID" ]; then
  echo "kafka pid=$KAFKA_PID — freezing (SIGSTOP)"
  kill -STOP "$KAFKA_PID"; sleep 1
  ORDER_RESULT=$(python3 - <<'PYEOF'
import json, urllib.request, uuid
uid = uuid.uuid4().hex[:10]
def req(method, url, body=None, token=None):
    data = json.dumps(body).encode() if body is not None else None
    r = urllib.request.Request(url, data=data, method=method)
    r.add_header("Content-Type", "application/json")
    if token: r.add_header("Authorization", f"Bearer {token}")
    try:
        with urllib.request.urlopen(r, timeout=15) as resp:
            return resp.status, json.loads(resp.read() or b"{}")
    except urllib.error.HTTPError as e:
        return e.code, {}
email = f"chaos{uid}@example.com"
s, _ = req("POST", "http://127.0.0.1:8107/api/v1/auth/register", {"email": email, "password": "Str0ngPass!42", "first_name": "Chaos", "last_name": "Kafka"})
s, login = req("POST", "http://127.0.0.1:8107/api/v1/auth/login", {"email": email, "password": "Str0ngPass!42"})
tok = login.get("access_token", "")
if not tok:
    print("NO_TOKEN"); raise SystemExit
s, _ = req("POST", "http://127.0.0.1:8103/api/v1/orders", {
    "restaurant_id": 1,
    "items": [{"menu_item_id": 1, "name": "Chaos Item", "unit_price": 100.0, "quantity": 1}],
    "delivery_address": {"label": "Home", "address": "1 Chaos St", "city": "Bengaluru", "pincode": "560001", "is_default": True},
    "payment_method": "upi", "payment_details": {},
}, token=tok)
print(s)
PYEOF
)
  if [ "$ORDER_RESULT" = "201" ]; then ok "order creation succeeds while Kafka frozen (outbox buffering)"; else bad "order creation returned $ORDER_RESULT while Kafka frozen"; fi
  echo "resuming kafka (SIGCONT)"
  kill -CONT "$KAFKA_PID"; sleep 2
  ok "kafka resumed"
else
  bad "kafka pid not found on 9092"
fi

echo "chaos smoke: $PASS passed, $FAIL failed"
[ "$FAIL" -eq 0 ]

#!/usr/bin/env bash
# api_curl_test.sh — comprehensive curl-based API verification for the
# Bhukkad Dockerized microservices stack. See docs/API_TEST_PLAN.md.
#
# Usage:
#   ./scripts/api_curl_test.sh [all|health|happy|matrix|edge]
#
# Base URLs default to docker-compose.dev.yml host ports and can be
# overridden (e.g. for the native, non-Docker stack):
#   IDENTITY_URL=http://127.0.0.1:8081
#   AUTH_URL=http://127.0.0.1:8080
#   GATEWAY_URL=http://127.0.0.1:8090
#   CATALOG_URL=http://127.0.0.1:8082
#   COMMERCE_URL=http://127.0.0.1:8083
#   ENGAGEMENT_URL=http://127.0.0.1:8104
#   ADMIN_URL=http://127.0.0.1:8084
#   NOTIFICATION_URL=http://127.0.0.1:8085
#   TENANT_URL=http://127.0.0.1:8086
#   COMPOSE_FILE="${COMPOSE_FILE:-docker-compose.dev.yml}"
#   SVC_TOKEN="${IDENTITY_SERVICE_TOKEN:-dev-internal-service-token}"
#   FAKE_UUID="00000000-0000-0000-0000-000000000099"
#
# Exit codes: 0 = all checks passed; 1 = hard failure(s); 2 = usage error.
set -u
cd "$(dirname "$0")/.." || exit 1

PHASE="${1:-all}"
REPORT_DIR="${REPORT_DIR:-/tmp/api-curl-test}"
mkdir -p "$REPORT_DIR"
BODY_FILE="$REPORT_DIR/last-body.json"
FAIL_LOG="$REPORT_DIR/failures.log"
: > "$FAIL_LOG"

IDENTITY_URL="${IDENTITY_URL:-http://127.0.0.1:8081}"
AUTH_URL="${AUTH_URL:-http://127.0.0.1:8080}"
GATEWAY_URL="${GATEWAY_URL:-http://127.0.0.1:8090}"
CATALOG_URL="${CATALOG_URL:-http://127.0.0.1:8082}"
COMMERCE_URL="${COMMERCE_URL:-http://127.0.0.1:8083}"
ENGAGEMENT_URL="${ENGAGEMENT_URL:-http://127.0.0.1:8104}"
ADMIN_URL="${ADMIN_URL:-http://127.0.0.1:8084}"
NOTIFICATION_URL="${NOTIFICATION_URL:-http://127.0.0.1:8085}"
TENANT_URL="${TENANT_URL:-http://127.0.0.1:8086}"
COMPOSE_FILE="${COMPOSE_FILE:-docker-compose.dev.yml}"
SVC_TOKEN="${IDENTITY_SERVICE_TOKEN:-dev-internal-service-token}"
FAKE_UUID="00000000-0000-0000-0000-000000000099"

PASS=0; FAIL=0; WARN=0
declare -a FAILURES=()

pass() { PASS=$((PASS+1)); }
fail() {
  FAIL=$((FAIL+1)); FAILURES+=("$1")
  echo "FAIL: $1" | tee -a "$FAIL_LOG"
}
warn() { WARN=$((WARN+1)); echo "WARN: $1" | tee -a "$FAIL_LOG"; }

# leak check: response bodies must never expose DB/driver internals
check_no_leak() {
  local label="$1"
  if grep -qiE 'sqlstate|pgx|goroutine [0-9]+ \[|panic:|23503|23505|no rows in result set' "$BODY_FILE" 2>/dev/null; then
    fail "$label — response leaks internal error details: $(head -c 160 "$BODY_FILE")"
    return 1
  fi
  return 0
}

# matches_expected ACTUAL SPEC   (SPEC: "200", "200 201", "2xx", "4xx", "not5xx", "503", "not5xx 503")
matches_expected() {
  local actual="$1" spec="$2" tok
  for tok in $spec; do
    case "$tok" in
      "2xx") [ "$actual" -ge 200 ] && [ "$actual" -lt 300 ] && return 0 ;;
      "4xx") [ "$actual" -ge 400 ] && [ "$actual" -lt 500 ] && return 0 ;;
      "not5xx") [ "$actual" -gt 0 ] && [ "$actual" -lt 500 ] && return 0 ;;
      *) [ "$actual" = "$tok" ] && return 0 ;;
    esac
  done
  return 1
}

# req METHOD URL TOKEN BODY LABEL EXPECTED_SPEC
req() {
  local method="$1" url="$2" token="$3" body="$4" label="$5" expect="$6"
  local args=(-s -m 20 -o "$BODY_FILE" -w '%{http_code}' -X "$method")
  [ -n "$token" ] && args+=(-H "Authorization: Bearer $token")
  if [ -n "$body" ]; then args+=(-H 'Content-Type: application/json' -d "$body"); fi
  local code
  code=$(curl "${args[@]}" "$url" 2>/dev/null || echo 0)
  if matches_expected "$code" "$expect"; then
    pass
    check_no_leak "$label (HTTP $code)"
  else
    fail "$label — expected [$expect], got HTTP $code :: $(head -c 160 "$BODY_FILE" 2>/dev/null)"
  fi
  echo "$code"
}

jget() { python3 -c "import json,sys; d=json.load(open(sys.argv[1])); print(eval(sys.argv[2]))" "$1" "$2" 2>/dev/null || echo ""; }

db_exec() { # db_exec DB SQL — docker compose postgres, fallback host psql
  if docker compose -f "$COMPOSE_FILE" ps postgres >/dev/null 2>&1; then
    docker compose -f "$COMPOSE_FILE" exec -T postgres psql -U bhukkad -d "$1" -t -A -c "$2" 2>/dev/null
  else
    psql "postgres://bhukkad:bhukkad_pass@localhost:5432/$1?sslmode=disable" -t -A -c "$2" 2>/dev/null
  fi
}

login_identity() { # login_identity EMAIL -> prints token
  curl -s -m 15 -X POST "$IDENTITY_URL/api/v1/auth/login" -H 'Content-Type: application/json' \
    -d "{\"email\":\"$1\",\"password\":\"Str0ng!Pass123\"}" | python3 -c "import json,sys; print(json.load(sys.stdin).get('access_token',''))" 2>/dev/null || echo ""
}

login_with_retry() { # login_with_retry EMAIL -> token on stdout
  local em="$1" try nt=""
  for try in 1 2 3 4 5; do
    nt=$(login_identity "$em")
    [ -n "$nt" ] && { echo "$nt"; return 0; }
    sleep 3
  done
  echo ""
  return 1
}

is_public_path() { # write-endpoint no-auth allowlist
  case "$1" in
    *"/auth/register"*|*"/auth/login"*|*"/identity/login"*|*"/auth/refresh"*|*"/auth/forgot-password"*|*"/auth/reset-password"*|*"/auth/verify-email"*|*"/auth/mfa/verify"*) return 0 ;;
  esac
  return 1
}

refresh_token() { # refresh_token CUST|ADMIN
  local which="$1" em="$CUST_EMAIL"
  [ "$which" = "ADMIN" ] && em="$ADMIN_EMAIL"
  local nt; nt=$(login_identity "$em")
  [ -n "$nt" ] || return 1
  if [ "$which" = "ADMIN" ]; then ADMIN_TOKEN="$nt"; else CUST_TOKEN="$nt"; fi
  echo "$nt"
}

# ---------------------------------------------------------------- phases
phase_health() {
  echo "== Phase: health =="
  local checks=(
    "identity $IDENTITY_URL/health/ready"
    "auth $AUTH_URL/health/live"
    "gateway $GATEWAY_URL/health"
    "catalog $CATALOG_URL/health/ready"
    "commerce $COMMERCE_URL/health/ready"
    "engagement $ENGAGEMENT_URL/health/ready"
    "admin $ADMIN_URL/health"
    "notification $NOTIFICATION_URL/health/ready"
    "tenant $TENANT_URL/health/ready"
  )
  local down=0
  for entry in "${checks[@]}"; do
    local name="${entry%% *}" url="${entry#* }"
    local ok=0
    for _ in $(seq 1 30); do
      local code; code=$(curl -s -m 5 -o /dev/null -w "%{http_code}" "$url" 2>/dev/null || true)
      if [ "$code" = "200" ]; then ok=1; break; fi
      sleep 2
    done
    if [ "$ok" = 1 ]; then pass; echo "  OK   $name $url"; else down=1; fail "health: $name ($url) not 200"; fi
  done
  [ "$down" = 1 ] && echo "STACK NOT HEALTHY — continuing anyway (checks will fail individually)"
}

TS=$(date +%s)
CUST_EMAIL="apitest-$TS@example.com"
ADMIN_EMAIL="apitest-admin-$TS@example.com"
CUST_TOKEN=""; ADMIN_TOKEN=""; MYID=""; ADMIN_ID=""
RID=""; MID=""; CAT=""; OID="1"; AID=""; TID=""; TSLUG=""

phase_setup() {
  echo "== Phase: setup (real data) =="
  register_with_retry() { # register_with_retry EMAIL OUT_FILE — DB pools may still be reconnecting after restarts
    local email="$1" out="$2" try
    for try in 1 2 3 4 5; do
      curl -s -m 20 -X POST "$IDENTITY_URL/api/v1/auth/register" -H 'Content-Type: application/json' \
        -d "{\"email\":\"$email\",\"password\":\"Str0ng!Pass123\",\"first_name\":\"Api\",\"last_name\":\"Test\"}" > "$out" 2>/dev/null || true
      if [ -s "$out" ] && grep -q 'access_token' "$out"; then return 0; fi
      sleep 3
    done
    return 1
  }

  login_with_retry() { # login_with_retry EMAIL -> token on stdout
    local em="$1" try nt=""
    for try in 1 2 3 4 5; do
      nt=$(login_identity "$em")
      [ -n "$nt" ] && { echo "$nt"; return 0; }
      sleep 3
    done
    echo ""
    return 1
  }

  if register_with_retry "$CUST_EMAIL" "$REPORT_DIR/reg-customer.json"; then pass; else fail "setup: customer register"; fi
  CUST_TOKEN=$(jget "$REPORT_DIR/reg-customer.json" "d.get('access_token','')")
  MYID=$(jget "$REPORT_DIR/reg-customer.json" "d.get('user',{}).get('id','')")

  if register_with_retry "$ADMIN_EMAIL" "$REPORT_DIR/reg-admin.json"; then :; fi
  ADMIN_ID=$(jget "$REPORT_DIR/reg-admin.json" "d.get('user',{}).get('id','')")
  db_exec bhukkad "update users set roles='{customer,admin,super_admin,manager,owner}', permissions='{*}' where id_uuid='$ADMIN_ID';" >/dev/null 2>&1 || \
  db_exec identity_e2e "update users set roles='{customer,admin,super_admin,manager,owner}', permissions='{*}' where id_uuid='$ADMIN_ID';" >/dev/null 2>&1
  ADMIN_TOKEN=$(login_with_retry "$ADMIN_EMAIL")
  [ -n "$ADMIN_TOKEN" ] && pass || fail "setup: admin login"
  # Refresh customer token too (admin promotion SQL does not affect it,
  # but a fresh login guarantees a live, unrevoked token).
  local ct; ct=$(login_with_retry "$CUST_EMAIL"); [ -n "$ct" ] && CUST_TOKEN="$ct"

  RID=$(db_exec bhukkad "select id from restaurants order by created_at desc limit 1;")
  MID=$(db_exec bhukkad "select id from menu_items order by created_at desc limit 1;")
  CAT=$(db_exec bhukkad "select category_id from menu_items where id='$MID';")
  # Fresh Docker databases are empty: seed one restaurant/category/item
  # through the admin API (same bodies the Python harness uses).
  if [ -z "$RID" ]; then
    req POST "$CATALOG_URL/api/v1/admin/restaurants" "$ADMIN_TOKEN" \
      "{\"name\":\"APITest Kitchen $TS\",\"description\":\"API test restaurant\",\"address\":\"12 Test Street\",\"phone\":\"+919888888888\",\"cuisine_type\":\"Indian\",\"is_active\":true}" \
      "setup: seed restaurant" "201" >/dev/null
    RID=$(jget "$BODY_FILE" "d.get('id','')")
  fi
  if [ -n "$RID" ] && [ -z "$MID" ]; then
    req POST "$CATALOG_URL/api/v1/menu-categories" "$ADMIN_TOKEN" \
      "{\"restaurant_id\":\"$RID\",\"name\":\"Test Mains\",\"description\":\"seeded\",\"sort_order\":1,\"is_active\":true}" \
      "setup: seed menu category" "201" >/dev/null
    CAT=$(jget "$BODY_FILE" "d.get('id','')")
    if [ -n "$CAT" ]; then
      req POST "$CATALOG_URL/api/v1/menu-items" "$ADMIN_TOKEN" \
        "{\"restaurant_id\":\"$RID\",\"category_id\":\"$CAT\",\"name\":\"Test Biryani\",\"description\":\"seeded\",\"price\":249,\"is_veg\":false,\"is_available\":true}" \
        "setup: seed menu item" "201" >/dev/null
      MID=$(jget "$BODY_FILE" "d.get('id','')")
    fi
  fi
  [ -n "$RID" ] && pass || fail "setup: restaurant id resolution"

  req POST "$IDENTITY_URL/api/v1/customers/addresses" "$CUST_TOKEN" \
    '{"address_line1":"1 Main St","city":"NYC","state":"NY","postal_code":"10001","country":"US"}' \
    "setup: create address" "2xx" >/dev/null
  AID=$(jget "$BODY_FILE" "d.get('id','')")

  req POST "$COMMERCE_URL/api/v1/orders" "$CUST_TOKEN" \
    '{"customer_id":1,"restaurant_id":1,"items":[{"menu_item_id":1,"name":"Pizza","quantity":1,"unit_price":299}]}' \
    "setup: create order" "2xx" >/dev/null
  OID=$(jget "$BODY_FILE" "str(d.get('id','1'))")
  [ -n "$OID" ] && OID="$OID" || OID=1

  TSLUG="apitest-$TS"
  req POST "$TENANT_URL/api/v1/tenants" "$ADMIN_TOKEN" \
    "{\"slug\":\"$TSLUG\",\"name\":\"API Test Tenant\",\"domain\":\"$TSLUG.example.com\",\"owner_id\":\"$MYID\"}" \
    "setup: create tenant" "2xx" >/dev/null
  TID=$(jget "$BODY_FILE" "d.get('id','')")
  [ -n "$TID" ] || TID="$FAKE_UUID"
  echo "setup: customer=$MYID admin=$ADMIN_ID restaurant=$RID menu_item=$MID category=$CAT order=$OID address=$AID tenant=$TID/$TSLUG"
}

phase_happy() {
  echo "== Phase: happy paths =="
  # identity
  req GET "$IDENTITY_URL/api/v1/customers/profile" "$CUST_TOKEN" "" "identity: profile" "200"
  req PUT "$IDENTITY_URL/api/v1/customers/profile" "$CUST_TOKEN" '{"first_name":"Api2"}' "identity: update profile" "2xx"
  req GET "$IDENTITY_URL/api/v1/customers/addresses" "$CUST_TOKEN" "" "identity: list addresses" "200"
  req PUT "$IDENTITY_URL/api/v1/customers/addresses/$FAKE_UUID" "$CUST_TOKEN" '{"city":"Boston"}' "identity: update missing address -> 404" "404"
  if [ -n "$AID" ]; then
    req PUT "$IDENTITY_URL/api/v1/customers/addresses/$AID" "$CUST_TOKEN" '{"city":"Boston"}' "identity: update own address" "200"
  fi
  req POST "$IDENTITY_URL/api/v1/customers/$MYID/favorites/$RID" "$CUST_TOKEN" "" "identity: favorite own" "200"
  req POST "$IDENTITY_URL/api/v1/customers/$FAKE_UUID/favorites/$RID" "$CUST_TOKEN" "" "identity: favorite other IDOR -> 403" "403"
  req GET "$IDENTITY_URL/api/v1/customers/$FAKE_UUID/referral" "$CUST_TOKEN" "" "identity: referral alias IDOR -> 403" "403"
  req PUT "$IDENTITY_URL/api/v1/compliance/consents/marketing?user_id=$FAKE_UUID" "$CUST_TOKEN" '{"granted":true}' "identity: consent other -> 403" "403"
  req PUT "$IDENTITY_URL/api/v1/compliance/consents/marketing" "$CUST_TOKEN" '{"granted":true}' "identity: consent own" "2xx"
  req GET "$IDENTITY_URL/api/v1/internal/admin/users?limit=2" "$ADMIN_TOKEN" "" "identity: internal users (admin)" "200"
  req GET "$IDENTITY_URL/api/v1/internal/admin/users?limit=2" "$CUST_TOKEN" "" "identity: internal users (customer) -> 403" "403"
  req GET "$IDENTITY_URL/api/v1/internal/admin/users?limit=2" "" "" "identity: internal users (anon) -> 401" "401"
  req GET "$IDENTITY_URL/api/v1/tenants" "$ADMIN_TOKEN" "" "identity: tenant list (admin)" "200"
  req POST "$IDENTITY_URL/api/v1/auth/refresh-token" "" '{"refresh_token":"invalid"}' "identity: refresh-token alias -> 401" "401"
  req POST "$IDENTITY_URL/api/v1/auth/verify-email" "" '{}' "identity: verify-email POST alias (not 405)" "400"

  # auth (legacy service): register + MFA with real TOTP
  curl -s -m 20 -X POST "$AUTH_URL/api/v1/auth/register" -H 'Content-Type: application/json' \
    -d "{\"email\":\"mfa-$TS@example.com\",\"password\":\"Str0ng!Pass123\",\"first_name\":\"M\",\"last_name\":\"F\"}" > "$REPORT_DIR/reg-auth.json"
  local atok; atok=$(jget "$REPORT_DIR/reg-auth.json" "d.get('AccessToken','')")
  [ -n "$atok" ] && pass || fail "auth: register"
  req POST "$AUTH_URL/api/v1/auth/mfa/enable" "$atok" '{}' "auth: MFA enable" "200"
  local secret; secret=$(jget "$BODY_FILE" "d.get('secret','')")
  [ "$secret" = "JBSWY3DPEHPK3PXP" ] && fail "auth: MFA secret is the shared demo constant" || pass
  local code wrong
  code=$(MFA_SECRET="$secret" python3 -c "
import os,time,hmac,hashlib,base64,struct
k=base64.b32decode(os.environ['MFA_SECRET']); c=int(time.time()//30)
h=hmac.new(k,struct.pack('>Q',c),hashlib.sha1).digest(); o=h[-1]&0x0f
print('%06d'%((struct.unpack('>I',h[o:o+4])[0]&0x7fffffff)%1000000))" 2>/dev/null || echo "")
  wrong="000000"; [ "$code" = "000000" ] && wrong="111111"
  req POST "$AUTH_URL/api/v1/auth/mfa/verify" "$atok" "{\"code\":\"$wrong\"}" "auth: MFA verify wrong code -> 400" "400"
  req POST "$AUTH_URL/api/v1/auth/mfa/verify" "$atok" "{\"code\":\"$code\"}" "auth: MFA verify correct TOTP" "200"
  req POST "$AUTH_URL/api/v1/auth/login" "" "{\"email\":\"mfa-$TS@example.com\",\"password\":\"Str0ng!Pass123\"}" "auth: login gated by MFA -> 401" "401"
  req POST "$AUTH_URL/api/v1/auth/login" "" "{\"email\":\"mfa-$TS@example.com\",\"password\":\"Str0ng!Pass123\",\"mfa_code\":\"$code\"}" "auth: login with TOTP" "2xx"

  # catalog (direct + gateway)
  req GET "$CATALOG_URL/api/v1/restaurants?page=1&page_size=2" "" "" "catalog: list restaurants" "200"
  req GET "$CATALOG_URL/api/v1/restaurants/$RID/menu" "" "" "catalog: restaurant menu" "2xx"
  req GET "$GATEWAY_URL/api/v1/cuisines" "" "" "gateway: cuisines proxy" "200"
  req GET "$CATALOG_URL/api/v1/search?keyword=biryani" "" "" "catalog: search" "200"
  req GET "$CATALOG_URL/api/v1/search?keyword=%27%20OR%20%271%27%3D%271" "" "" "catalog: search SQLi payload (no 5xx)" "not5xx"
  if [ -n "$MID" ] && [ -n "$CAT" ]; then
    req PUT "$CATALOG_URL/api/v1/menu/items/$MID" "$ADMIN_TOKEN" "{\"name\":\"Chicken Biryani\",\"categoryId\":\"$CAT\",\"price\":275,\"isVeg\":false}" "catalog: menu partial update" "200"
    req PUT "$CATALOG_URL/api/v1/menu/items/$MID" "$ADMIN_TOKEN" "{\"category_id\":\"$FAKE_UUID\"}" "catalog: menu update bad category -> 400" "400"
  fi
  req PUT "$CATALOG_URL/api/v1/menu/items/$FAKE_UUID" "$ADMIN_TOKEN" '{"name":"X"}' "catalog: menu update missing item -> 404" "404"
  req POST "$CATALOG_URL/api/v1/reviews" "$CUST_TOKEN" '{"restaurant_id":"'$RID'","rating":-5,"comment":"x"}' "catalog: review negative rating -> 400" "4xx"
  req POST "$CATALOG_URL/api/v1/inventory/stock-reservation/sync/$MID" "$ADMIN_TOKEN" "" "catalog: stock-sync (admin)" "200"
  req POST "$CATALOG_URL/api/v1/inventory/stock-reservation/sync/$MID" "$CUST_TOKEN" "" "catalog: stock-sync (customer) -> 403" "403"
  req PUT "$CATALOG_URL/api/v1/admin/restaurants/$RID/commission" "$ADMIN_TOKEN" '{"commission_rate":-5}' "catalog: commission negative -> 400" "400"
  req PUT "$CATALOG_URL/api/v1/admin/restaurants/$FAKE_UUID/commission" "$ADMIN_TOKEN" '{"commission_rate":10}' "catalog: commission missing restaurant -> 404" "404"
  req GET "$GATEWAY_URL/api/v1/admin/restaurants?page=1&page_size=2" "$ADMIN_TOKEN" "" "gateway: admin restaurants list" "200"

  # commerce
  req GET "$COMMERCE_URL/api/v1/orders/$OID" "$CUST_TOKEN" "" "commerce: get order" "2xx"
  req POST "$COMMERCE_URL/api/v1/orders/$OID/cancel" "$CUST_TOKEN" "" "commerce: cancel order" "2xx"
  req POST "$COMMERCE_URL/api/v1/orders/$OID/cancel" "$CUST_TOKEN" "" "commerce: double cancel -> 409" "409"
  req POST "$COMMERCE_URL/api/v1/payments" "$CUST_TOKEN" '{"order_id":1,"amount":-100,"method":"card"}' "commerce: negative payment -> 4xx" "4xx"
  req POST "$GATEWAY_URL/api/v1/orders/$OID/cancel" "$CUST_TOKEN" "" "gateway: double cancel stays 409 (no 502 rewrite)" "409"

  # engagement
  local c1 c2
  c1=$(req POST "$ENGAGEMENT_URL/api/v1/referrals/customers/$MYID/code" "$CUST_TOKEN" '{}' "engagement: referral gen #1" "200"; cat "$BODY_FILE")
  c2=$(req POST "$ENGAGEMENT_URL/api/v1/referrals/customers/$MYID/code" "$CUST_TOKEN" '{}' "engagement: referral gen #2 (idempotent)" "200"; cat "$BODY_FILE")
  [ "$c1" = "$c2" ] && pass || fail "engagement: referral codes differ between calls ($c1 vs $c2)"

  # tenant (direct, identity-issued token)
  req GET "$TENANT_URL/api/v1/tenants/by-slug/$TSLUG" "$ADMIN_TOKEN" "" "tenant: get by slug" "200"
  req GET "$TENANT_URL/api/v1/tenants" "$ADMIN_TOKEN" "" "tenant: list" "200"
  req GET "$TENANT_URL/api/v1/tenants/$FAKE_UUID" "$ADMIN_TOKEN" "" "tenant: get missing -> 404" "404"

  # admin + gateway
  req GET "$ADMIN_URL/api/v1/admin/dashboard" "$ADMIN_TOKEN" "" "admin: dashboard (admin)" "200"
  req GET "$ADMIN_URL/api/v1/admin/dashboard" "$CUST_TOKEN" "" "admin: dashboard (customer) -> 403" "403"
  req GET "$ADMIN_URL/api/v1/admin/feature-flags" "$ADMIN_TOKEN" "" "admin: feature flags" "200"
  req GET "$GATEWAY_URL/api/v1/admin/zones" "$ADMIN_TOKEN" "" "gateway: admin zones (commerce)" "200"
  req GET "$GATEWAY_URL/api/v1/admin/promotions/campaigns" "$ADMIN_TOKEN" "" "gateway: promotion campaigns" "200"
  req POST "$GATEWAY_URL/api/v1/auth/login" "" "{\"email\":\"$CUST_EMAIL\",\"password\":\"Str0ng!Pass123\"}" "gateway: anonymous login (no CSRF false-positive)" "200"
  req DELETE "$GATEWAY_URL/api/v1/cache/clear/restaurants" "" "" "gateway: cache-clear anon blocked" "401 403"
  req DELETE "$GATEWAY_URL/api/v1/cache/clear/restaurants" "$CUST_TOKEN" "" "gateway: cache-clear customer -> 403" "403"
  req DELETE "$GATEWAY_URL/api/v1/cache/clear/restaurants" "$ADMIN_TOKEN" "" "gateway: cache-clear admin" "200"
  req GET "$GATEWAY_URL/api/v1/definitely-not-a-real-endpoint-xyz" "$CUST_TOKEN" "" "gateway: unknown route -> 404 (not 500)" "404"
}

is_public_path() { # write-endpoint no-auth allowlist
  case "$1" in
    *"/auth/register"*|*"/auth/login"*|*"/identity/login"*|*"/auth/refresh"*|*"/auth/forgot-password"*|*"/auth/reset-password"*|*"/auth/verify-email"*|*"/auth/mfa/verify"*) return 0 ;;
  esac
  return 1
}

refresh_token() { # refresh_token CUST|ADMIN
  local which="$1" em="$CUST_EMAIL"
  [ "$which" = "ADMIN" ] && em="$ADMIN_EMAIL"
  local nt; nt=$(login_identity "$em")
  [ -n "$nt" ] || return 1
  if [ "$which" = "ADMIN" ]; then ADMIN_TOKEN="$nt"; else CUST_TOKEN="$nt"; fi
  echo "$nt"
}

phase_matrix() {
  echo "== Phase: Postman matrix (via gateway) =="
  local tsv="$REPORT_DIR/postman.tsv"
  RID="$RID" MID="$MID" OID="$OID" AID="$AID" TID="$TID" TSLUG="$TSLUG" MYID="$MYID" \
  python3 - "$tsv" <<'PYEOF' > "$REPORT_DIR/matrix-gen.log" 2>&1
import json, re, sys, os, base64
env = os.environ
FAKE = '00000000-0000-0000-0000-000000000099'
NUMERIC = ('/orders','/payments','/cart','/deliver','/wallet','/subscription','/gift','/refund','/invoice')
def subst(text, path):
    def rep(m):
        v = m.group(1); lv = v.lower()
        numeric = any(h in path.lower() for h in NUMERIC)
        if 'restaurant' in lv: return '1' if numeric else (env.get('RID') or FAKE)
        if 'menuitem' in lv or 'itemid' in lv: return env.get('MID') or FAKE
        if 'order' in lv: return env.get('OID') or '1'
        if 'payment' in lv: return '1'
        if 'address' in lv: return env.get('AID') or FAKE
        if 'tenant' in lv and 'slug' not in lv: return env.get('TID')
        if 'slug' in lv: return env.get('TSLUG') or 'e2e-tenant'
        if 'domain' in lv: return 'example.com'
        if 'coupon' in lv and 'code' in lv: return 'SAVE20'
        if 'code' in lv: return 'SAVE20'
        if 'userid' in lv or 'customer' in lv or 'owner' in lv: return env.get('MYID') or FAKE
        if 'agent' in lv: return '1' if numeric else FAKE
        if 'idempotency' in lv: return 'matrix-key-1'
        if numeric: return '1'
        if 'id' in lv: return FAKE
        return '1'
    return re.sub(r'\{\{([^}]+)\}\}', rep, text)
coll = json.load(open('postman/Bhukkad-API.postman_collection.json'))
rows = []
def walk(items):
    for it in items:
        if 'item' in it: walk(it['item']); continue
        r = it.get('request', {})
        u = r.get('url'); raw = u.get('raw','') if isinstance(u,dict) else (u or '')
        p = raw
        for var in ('{{baseUrl}}','{{base_url}}','{{order_base_url}}'): p = p.replace(var,'')
        if p.startswith('http'):
            rest = p.split('://',1)[1]; i = rest.find('/'); p = rest[i:] if i>=0 else '/'
        if not p.startswith('/'): p = '/' + p
        p = subst(p, p)
        body = ''
        b = r.get('body') or {}
        if b.get('mode') == 'raw' and b.get('raw'): body = subst(b['raw'], p)
        rows.append((r.get('method','GET'), p, base64.b64encode(body.encode()).decode(), it.get('name','')))
walk(coll.get('item',[]))
with open(sys.argv[1],'w') as f:
    for m,p,b,n in rows: f.write(f"{m}\t{p}\t{b}\t{n}\n")
print('rows', len(rows))
PYEOF
  local total=0
  while IFS=$'\t' read -r method path b64 name; do
    total=$((total+1))
    local body="" token="$CUST_TOKEN" who="CUST"
    [ -n "$b64" ] && body=$(printf '%s' "$b64" | base64 -d 2>/dev/null || echo "")
    case "$path" in *"/admin/"*) token="$ADMIN_TOKEN"; who="ADMIN";; esac
    local is_stream=0
    case "$path" in *stream*|*"/live/"*|*sse*) is_stream=1;; esac
    local code
    if [ "$method" = "GET" ]; then
      code=$(req GET "$GATEWAY_URL$path" "$token" "" "matrix: $method $path" "not5xx")
    else
      [ -z "$body" ] && body='{}'
      code=$(req "$method" "$GATEWAY_URL$path" "$token" "$body" "matrix: $method $path" "not5xx")
    fi
    if grep -qE 'TOKEN_REVOKED|token is expired|token has expired' "$BODY_FILE" 2>/dev/null; then
      local nt=""
      if [ "$token" = "${CUST_TOKEN:-}" ] && [ -n "$token" ]; then nt=$(login_with_retry "$CUST_EMAIL"); [ -n "$nt" ] && CUST_TOKEN="$nt"
      elif [ "$token" = "${ADMIN_TOKEN:-}" ] && [ -n "$token" ]; then nt=$(login_with_retry "$ADMIN_EMAIL"); [ -n "$nt" ] && ADMIN_TOKEN="$nt"; fi
      if [ -n "$nt" ]; then
        local rargs=(-s -m 20 -o "$BODY_FILE" -w '%{http_code}' -X "$method" -H "Authorization: Bearer $nt")
        [ -n "$body" ] && rargs+=(-H 'Content-Type: application/json' -d "$body")
        code=$(curl "${rargs[@]}" "$GATEWAY_URL$path" 2>/dev/null || echo 0)
      fi
    fi
    if [ "$is_stream" = 0 ] && [ "$code" = "0" ]; then fail "matrix: $method $path — connection error (status 0)"; fi
    # edge variants for writes
    if [ "$method" != "GET" ] && [ "$is_stream" = 0 ]; then
      local ncode
      ncode=$(curl -s -m 15 -o "$BODY_FILE" -w '%{http_code}' -X "$method" -H 'Content-Type: application/json' -d "$body" "$GATEWAY_URL$path" 2>/dev/null | tr -d '\n' | cut -c1-3); [ -n "$ncode" ] || ncode=0
      if [ "$ncode" -ge 200 ] && [ "$ncode" -lt 300 ] && ! is_public_path "$path"; then
        fail "matrix/no-auth: $method $path returned $ncode without credentials (auth bypass?)"
      fi
      local mcode
      mcode=$(curl -s -m 15 -o "$BODY_FILE" -w '%{http_code}' -X "$method" -H "Authorization: Bearer $token" -H 'Content-Type: application/json' -d '{bad json' "$GATEWAY_URL$path" 2>/dev/null | tr -d '\n' | cut -c1-3); [ -n "$mcode" ] || mcode=0
      if [ "$mcode" -ge 500 ] || [ "$mcode" = "0" ]; then
        fail "matrix/malformed: $method $path malformed JSON -> HTTP $mcode"
      fi
    fi
  done < "$tsv"
  echo "matrix endpoints processed: $total (404/405 are warnings, tracked in $FAIL_LOG if hard-failing patterns emerge)"
}

phase_edge() {
  echo "== Phase: edge-case battery =="
  # The matrix phase includes logout endpoints that revoke the current
  # tokens (correct single-session behavior); refresh both before edge checks.
  # Also refresh at the very start since tokens may have expired during
  # the long matrix run.
  local nt; nt=$(login_with_retry "$CUST_EMAIL"); [ -n "$nt" ] && CUST_TOKEN="$nt"
  nt=$(login_with_retry "$ADMIN_EMAIL"); [ -n "$nt" ] && ADMIN_TOKEN="$nt"
  # Proactive token refresh every 30 seconds to prevent expiry
  # during the long edge phase.
  LAST_REFRESH=$(date +%s)
  refresh_tokens_if_needed() {
    local now=$(date +%s)
    if [ $((now - LAST_REFRESH)) -gt 30 ]; then
      echo "Refreshing tokens..."
      local nt; nt=$(login_with_retry "$CUST_EMAIL"); [ -n "$nt" ] && CUST_TOKEN="$nt"
      nt=$(login_with_retry "$ADMIN_EMAIL"); [ -n "$nt" ] && ADMIN_TOKEN="$nt"
      LAST_REFRESH=$(date +%s)
    fi
  }
  # Wrapper for edge requests that need auth
  edge_req() {
    refresh_tokens_if_needed
    req "$@"
  }

  edge_req POST "$IDENTITY_URL/api/v1/auth/register" "" '{bad json' "edge: malformed JSON register" "400"
  edge_req POST "$IDENTITY_URL/api/v1/auth/register" "" '{}' "edge: empty register body" "400 422"
  edge_req POST "$IDENTITY_URL/api/v1/auth/register" "" '{"email":"not-an-email","password":"x"}' "edge: invalid email + short password" "400"
  edge_req POST "$IDENTITY_URL/api/v1/auth/login" "" '{"email":"ghost-nowhere@example.com","password":"Whatever123!"}' "edge: login unknown user (generic 401)" "401"
  edge_req POST "$IDENTITY_URL/api/v1/auth/login" "" '{"email":"","password":""}' "edge: login blank fields" "400 401"
  edge_req GET "$IDENTITY_URL/api/v1/customers/profile" "garbage.token.here" "" "edge: garbage JWT" "401 403"
  edge_req GET "$IDENTITY_URL/api/v1/customers/profile" "" "" "edge: no token on protected" "401"
  edge_req POST "$IDENTITY_URL/api/v1/customers/wallet/top-up?amount=-50" "$CUST_TOKEN" "" "edge: wallet negative top-up via identity path (not 5xx)" "not5xx"
  edge_req POST "$COMMERCE_URL/api/v1/payments" "$CUST_TOKEN" '{"order_id":"NaN-string","amount":"lots"}' "edge: payment wrong types" "4xx"
  edge_req POST "$COMMERCE_URL/api/v1/orders" "$CUST_TOKEN" '{"customer_id":1,"restaurant_id":-1,"items":[{"menu_item_id":1,"name":"x","quantity":0,"unit_price":-10}]}' "edge: order negative ids/qty/price" "4xx"
  edge_req POST "$COMMERCE_URL/api/v1/orders" "$CUST_TOKEN" '{"customer_id":1,"restaurant_id":1,"items":[]}' "edge: order empty items" "4xx"
  edge_req GET "$CATALOG_URL/api/v1/search?keyword=%27%20OR%20%271%27%3D%271" "" "" "edge: SQLi search" "200 400"
  edge_req GET "$CATALOG_URL/api/v1/search?keyword=%3Cscript%3Ealert(1)%3C/script%3E" "" "" "edge: XSS search" "not5xx"
  edge_req GET "$CATALOG_URL/api/v1/search?keyword=..%2F..%2Fetc%2Fpasswd" "" "" "edge: traversal search" "not5xx"
  edge_req GET "$CATALOG_URL/api/v1/restaurants?page=-1&size=20" "" "" "edge: negative page" "not5xx"
  edge_req GET "$CATALOG_URL/api/v1/restaurants?page=999999999&page_size=999999999" "" "" "edge: huge pagination" "200"
  edge_req GET "$CATALOG_URL/api/v1/restaurants/not-a-uuid" "" "" "edge: invalid uuid path param" "400 404"
  edge_req POST "$CATALOG_URL/api/v1/reviews" "$CUST_TOKEN" '{"restaurant_id":"'$RID'","rating":6,"comment":"x"}' "edge: rating 6 -> 400" "400"
  edge_req POST "$CATALOG_URL/api/v1/reviews" "$CUST_TOKEN" '{"restaurant_id":"'$RID'","rating":0,"comment":"x"}' "edge: rating 0 -> 400" "400"
  edge_req POST "$ENGAGEMENT_URL/api/v1/social/posts" "$CUST_TOKEN" '{"content":""}' "edge: empty social post" "4xx"
  local big; big=$(printf 'x%.0s' $(seq 1 50000))
  edge_req POST "$IDENTITY_URL/api/v1/customers/addresses" "$CUST_TOKEN" "{\"address_line1\":\"$big\",\"city\":\"NYC\"}" "edge: oversized payload (50KB)" "not5xx"
  edge_req DELETE "$IDENTITY_URL/api/v1/customers/addresses/not-a-uuid" "$CUST_TOKEN" "" "edge: delete address bad uuid" "400"
  edge_req GET "$GATEWAY_URL/api/v1/restaurants" "garbage" "" "edge: garbage token via gateway public list" "not5xx"
  edge_req POST "$GATEWAY_URL/api/v1/auth/login" "" '{"email":"x@example.com"}' "edge: login missing password via gateway" "400 401 429"
  edge_req PUT "$CATALOG_URL/api/v1/menu/items/$MID" "$ADMIN_TOKEN" '{"price":"not-a-number"}' "edge: menu price wrong type" "400 404"
}

main() {
  case "$PHASE" in
    health) phase_health ;;
    happy) phase_health; phase_setup; phase_happy ;;
    matrix) phase_setup; phase_matrix ;;
    edge) phase_setup; phase_edge ;;
    all) phase_health; phase_setup; phase_happy; phase_matrix; phase_edge ;;
    *) echo "usage: $0 [all|health|happy|matrix|edge]"; exit 2 ;;
  esac
  echo "========================================"
  echo "RESULT: pass=$PASS fail=$FAIL warn=$WARN"
  if [ "$FAIL" -gt 0 ]; then
    echo "--- failures ---"; cat "$FAIL_LOG"
    exit 1
  fi
  echo "ALL CHECKS PASSED (failures: $FAIL_LOG)"
}
main
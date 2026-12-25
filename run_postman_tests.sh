#!/bin/bash
# Comprehensive postman-style curl test suite for all Bhukkad API endpoints

set -u

IDENTITY="http://localhost:8107"
AUTH="http://localhost:8080"
CATALOG="http://localhost:8101"
COMMERCE="http://localhost:8103"
TENANT="http://localhost:8086"
GATEWAY="http://localhost:8090"

REPORT="/tmp/postman_endpoint_report.md"
pass=0; fail=0; total=0

echo "# Bhukkad Postman-Style Endpoint Test Report" > "$REPORT"
echo "_Generated: $(date -u)_" >> "$REPORT"
echo "" >> "$REPORT"

BODY_FILE="/tmp/.bhukkad_resp_body"

req() {
  # $1=method $2=url $3=auth_token $4=body_json
  local method="$1" url="$2" token="$3" body="$4"
  local http_code

  if [ -n "$body" ]; then
    if [ -n "$token" ]; then
      http_code=$(curl -s -m 10 -o "$BODY_FILE" -w "%{http_code}" -X "$method" "$url" \
        -H "Content-Type: application/json" \
        -H "Authorization: Bearer $token" \
        -d "$body" 2>&1)
    else
      http_code=$(curl -s -m 10 -o "$BODY_FILE" -w "%{http_code}" -X "$method" "$url" \
        -H "Content-Type: application/json" \
        -d "$body" 2>&1)
    fi
  else
    if [ -n "$token" ]; then
      http_code=$(curl -s -m 10 -o "$BODY_FILE" -w "%{http_code}" -X "$method" "$url" \
        -H "Authorization: Bearer $token" 2>&1)
    else
      http_code=$(curl -s -m 10 -o "$BODY_FILE" -w "%{http_code}" -X "$method" "$url" 2>&1)
    fi
  fi
  echo "$http_code" "$(cat "$BODY_FILE")"
}

check() {
  local label="$1" expected="$2" method="$3" url="$4" token="$5" body="$6"
  local raw resp actual
  raw=$(req "$method" "$url" "$token" "$body")
  actual=$(echo "$raw" | awk '{print $1}')
  resp=$(echo "$raw" | sed 's/^[0-9]* //')
  total=$((total+1))
  if [ "$actual" = "$expected" ]; then pass=$((pass+1)); status="PASS"; else fail=$((fail+1)); status="FAIL"; fi
  local auth_str=""; [ -n "$token" ] && auth_str=" (Bearer: ${token:0:20}...)"
  {
    echo ""
    echo "## $label — $status"
    echo "Expected HTTP $expected, got HTTP $actual"
    echo ""
    echo '### Request'
    echo '```'
    echo "$method $url$auth_str"
    [ -n "$body" ] && echo "$body"
    echo '```'
    echo ""
    echo '### Response'
    echo '```'
    echo "$resp"
    echo '```'
  } >> "$REPORT"
}

# ============================================================
# 1. IDENTITY SERVICE (8107)
# ============================================================

TS=$(date +%s%N)
EMAIL="postman.${TS}@example.com"
PASS="PostmanPass123!"

note_body="{\"email\":\"$EMAIL\",\"password\":\"$PASS\",\"first_name\":\"Postman\",\"last_name\":\"Test\"}"
check "Register valid customer" 201 "POST" "$IDENTITY/api/v1/auth/register" "" "$note_body"
REG_RESP=$(req POST "$IDENTITY/api/v1/auth/register" "" "$note_body")
REG_BODY=$(echo "$REG_RESP" | sed 's/^[0-9]* //')
TOKEN=$(echo "$REG_BODY" | grep -o '"access_token":"[^"]*"' | head -1 | cut -d'"' -f4)
UID=$(echo "$REG_BODY" | grep -o '"id":"[^"]*"' | head -1 | cut -d'"' -f4)

check "Register duplicate email (negative)" 400 "POST" "$IDENTITY/api/v1/auth/register" "" "$note_body"
check "Register invalid email (negative)" 400 "POST" "$IDENTITY/api/v1/auth/register" "" '{"email":"bad-email","password":"Password123!","first_name":"X","last_name":"Y"}'
check "Register weak password (negative)" 400 "POST" "$IDENTITY/api/v1/auth/register" "" '{"email":"weak@x.com","password":"123","first_name":"W","last_name":"K"}'

check "Login valid credentials" 200 "POST" "$IDENTITY/api/v1/auth/login" "" "{\"email\":\"$EMAIL\",\"password\":\"$PASS\"}"
LOGIN_RESP=$(req POST "$IDENTITY/api/v1/auth/login" "" "{\"email\":\"$EMAIL\",\"password\":\"$PASS\"}")
LOGIN_BODY=$(echo "$LOGIN_RESP" | sed 's/^[0-9]* //')
LOGIN_TOKEN=$(echo "$LOGIN_BODY" | grep -o '"access_token":"[^"]*"' | head -1 | cut -d'"' -f4)

check "Login wrong password (negative)" 401 "POST" "$IDENTITY/api/v1/auth/login" "" "{\"email\":\"$EMAIL\",\"password\":\"WrongPass!\"}"
check "Login nonexistent user (negative)" 401 "POST" "$IDENTITY/api/v1/auth/login" "" '{"email":"nobody@example.com","password":"Password123!"}'

check "Get profile valid token" 200 "GET" "$IDENTITY/api/v1/customers/profile" "$LOGIN_TOKEN" ""
check "Get profile no token (negative/security)" 401 "GET" "$IDENTITY/api/v1/customers/profile" "" ""
check "Get profile tampered JWT (security)" 401 "GET" "$IDENTITY/api/v1/customers/profile" "tampered.token.value" ""

check "Create address" 201 "POST" "$IDENTITY/api/v1/customers/me/addresses" "$LOGIN_TOKEN" '{"label":"home","address_line1":"123 MG Road","city":"Bengaluru","state":"KA","postal_code":"560001","country":"IN"}'
ADDR_RESP=$(req POST "$IDENTITY/api/v1/customers/me/addresses" "$LOGIN_TOKEN" '{"label":"home","address_line1":"123 MG Road","city":"Bengaluru","state":"KA","postal_code":"560001","country":"IN"}')
ADDR_BODY=$(echo "$ADDR_RESP" | sed 's/^[0-9]* //')
ADDR_ID=$(echo "$ADDR_BODY" | grep -o '"id":"[^"]*"' | head -1 | cut -d'"' -f4)

# ============================================================
# 2. AUTH SERVICE (8080)
# ============================================================

check "Auth register" 201 "POST" "$AUTH/auth/register" "" '{"email":"auth.postman@example.com","password":"Password123!","first_name":"Auth","last_name":"Postman"}'
AUTH_REG=$(req POST "$AUTH/auth/register" "" '{"email":"auth.postman@example.com","password":"Password123!","first_name":"Auth","last_name":"Postman"}')
AUTH_TOKEN=$(echo "$AUTH_REG" | sed 's/^[0-9]* //' | grep -o '"access_token":"[^"]*"' | head -1 | cut -d'"' -f4)

check "Auth login" 200 "POST" "$AUTH/auth/login" "" '{"email":"auth.postman@example.com","password":"Password123!"}'
check "Auth encryption-key" 200 "GET" "$AUTH/auth/encryption-key" "" ""

# ============================================================
# 3. CATALOG SERVICE (8101)
# ============================================================

check "Catalog restaurants list" 200 "GET" "$CATALOG/api/v1/restaurants?limit=3" "" ""
check "Catalog search q=paneer" 200 "GET" "$CATALOG/api/v1/search?q=paneer" "" ""
check "Catalog search SQLi (security)" 200 "GET" "$CATALOG/api/v1/search?q='%20OR%20'1'='1" "" ""

REST_ID=$(curl -s "$CATALOG/api/v1/restaurants?limit=1" | grep -o '"id":"[^"]*"' | head -1 | cut -d'"' -f4)
if [ -n "$REST_ID" ]; then
  check "Catalog restaurant details" 200 "GET" "$CATALOG/api/v1/restaurants/$REST_ID" "" ""
  check "Catalog restaurant menu" 200 "GET" "$CATALOG/api/v1/restaurants/$REST_ID/menu" "" ""
fi

# ============================================================
# 4. COMMERCE SERVICE (8103)
# ============================================================

check "Commerce create order" 201 "POST" "$COMMERCE/api/v1/orders" "$LOGIN_TOKEN" "{\"restaurantId\":1,\"idempotencyKey\":\"postman-1\",\"items\":[{\"menuItemId\":1,\"name\":\"Pizza\",\"unitPrice\":10.99,\"quantity\":1}]}"
ORDER_RESP=$(req POST "$COMMERCE/api/v1/orders" "$LOGIN_TOKEN" "{\"restaurantId\":1,\"idempotencyKey\":\"postman-1\",\"items\":[{\"menuItemId\":1,\"name\":\"Pizza\",\"unitPrice\":10.99,\"quantity\":1}]}")
ORDER_BODY=$(echo "$ORDER_RESP" | sed 's/^[0-9]* //')
ORDER_ID=$(echo "$ORDER_BODY" | grep -o '"id":[0-9]*' | head -1 | cut -d: -f2)

check "Commerce empty items (negative)" 400 "POST" "$COMMERCE/api/v1/orders" "$LOGIN_TOKEN" '{"restaurantId":1,"items":[]}'
check "Commerce missing restaurantId (negative)" 400 "POST" "$COMMERCE/api/v1/orders" "$LOGIN_TOKEN" '{"items":[{"menuItemId":1,"name":"X","unitPrice":10,"quantity":1}]}'
check "Commerce no auth (security)" 401 "POST" "$COMMERCE/api/v1/orders" "" '{"restaurantId":1,"items":[]}'

if [ -n "$ORDER_ID" ]; then
  check "Commerce get order" 200 "GET" "$COMMERCE/api/v1/orders/$ORDER_ID" "$LOGIN_TOKEN" ""
fi

# ============================================================
# 5. TENANT SERVICE (8086)
# ============================================================

check "Tenant tenants list" 200 "GET" "$TENANT/api/v1/tenants" "$LOGIN_TOKEN" ""
check "Tenant no auth (security)" 401 "GET" "$TENANT/api/v1/tenants" "" ""

# ============================================================
# 6. GATEWAY SERVICE (8090)
# ============================================================

check "Gateway auth login proxy" 200 "POST" "$GATEWAY/api/v1/auth/login" "" "{\"email\":\"$EMAIL\",\"password\":\"$PASS\"}"
check "Gateway restaurants proxy" 200 "GET" "$GATEWAY/api/v1/restaurants?limit=3" "" ""
check "Gateway create order proxy" 201 "POST" "$GATEWAY/api/v1/orders" "$LOGIN_TOKEN" "{\"restaurantId\":1,\"idempotencyKey\":\"gw-postman-1\",\"items\":[{\"menuItemId\":1,\"name\":\"Pizza\",\"unitPrice\":10.99,\"quantity\":1}]}"

# ============================================================
# SUMMARY
# ============================================================

echo "" >> "$REPORT"
echo "============================================" >> "$REPORT"
echo "SUMMARY: $pass passed / $fail failed / $total total" >> "$REPORT"
echo "============================================" >> "$REPORT"

echo "DONE: $pass passed / $fail failed / $total total"
cat "$REPORT"

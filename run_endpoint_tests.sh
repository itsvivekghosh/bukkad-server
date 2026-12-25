#!/bin/bash
# Bhukkad comprehensive live endpoint test suite (identity/catalog/commerce/auth/tenant/gateway)
set -u

IDENTITY="http://localhost:8107"
AUTH="http://localhost:8080"
CATALOG="http://localhost:8101"
COMMERCE="http://localhost:8103"
TENANT="http://localhost:8086"
GATEWAY="http://localhost:8090"

RESULTS_FILE="/tmp/endpoint_test_results.md"
echo "# Bhukkad Live Endpoint Test Report" > "$RESULTS_FILE"
echo "_Generated: $(date -u)_  |  Stack: local (postgres:5432, redis:6379)" >> "$RESULTS_FILE"
echo "" >> "$RESULTS_FILE"

pass=0; fail=0; total=0
CODE_FILE="/tmp/.bhukkad_last_code"

note() { echo "$1" >> "$RESULTS_FILE"; }

req_call() {
  local method="$1" url="$2" hdr="$3" body="$4"
  local raw
  if [ -n "$body" ]; then
    raw=$(curl -s -m 6 -w "|||HTTP_CODE:%{http_code}" -X "$method" "$url" \
      -H "Content-Type: application/json" ${hdr:+-H "$hdr"} -d "$body" 2>&1)
  else
    raw=$(curl -s -m 6 -w "|||HTTP_CODE:%{http_code}" -X "$method" "$url" \
      ${hdr:+-H "$hdr"} 2>&1)
  fi
  echo "$raw" | grep -o 'HTTP_CODE:[0-9]*' | cut -d: -f2 > "$CODE_FILE"
  echo "$raw" | sed 's/|||HTTP_CODE:[0-9]*$//'
}

check() {
  local label="$1" expected="$2" req="$3" resp="$4"
  local actual; actual=$(cat "$CODE_FILE" 2>/dev/null)
  total=$((total+1))
  if [ "$actual" = "$expected" ]; then pass=$((pass+1)); status="PASS"; else fail=$((fail+1)); status="FAIL"; fi
  {
    echo ""
    echo "## $label — $status"
    echo "Expected HTTP $expected, got HTTP $actual"
    echo ""
    echo '### Request'
    echo '```'
    echo "$req"
    echo '```'
    echo ""
    echo '### Response'
    echo '```'
    echo "$resp"
    echo '```'
  } >> "$RESULTS_FILE"
}

# ---------- fresh identity credentials ----------
TS=$(date +%s%N)
EMAIL="e2e.${TS}@example.com"
PASS="Password123!"

echo "============================================" >> "$RESULTS_FILE"
echo "1. IDENTITY SERVICE (8107)" >> "$RESULTS_FILE"
echo "============================================" >> "$RESULTS_FILE"

note "### 1.1 Register valid customer (positive)"
body=$(req_call POST "$IDENTITY/api/v1/auth/register" '' "{\"email\":\"$EMAIL\",\"password\":\"$PASS\",\"first_name\":\"E2E\",\"last_name\":\"Customer\"}")
check "Register valid customer" 201 "POST $IDENTITY/api/v1/auth/register {\"email\":\"$EMAIL\"}" "$body"
TOKEN=$(echo "$body" | grep -o '"access_token":"[^"]*"' | head -1 | cut -d'"' -f4)
CUSTOMER_ID=$(echo "$body" | grep -o '"id":"[^"]*"' | head -1 | cut -d'"' -f4)

note "### 1.2 Register duplicate email (negative)"
body=$(req_call POST "$IDENTITY/api/v1/auth/register" '' "{\"email\":\"$EMAIL\",\"password\":\"$PASS\",\"first_name\":\"E2E\",\"last_name\":\"Customer\"}")
check "Register duplicate email" 400 "POST ... duplicate email" "$body"

note "### 1.3 Register invalid email format (negative)"
body=$(req_call POST "$IDENTITY/api/v1/auth/register" '' '{"email":"not-an-email","password":"Password123!","first_name":"X","last_name":"Y"}')
check "Register invalid email" 400 "POST ... invalid email" "$body"

note "### 1.4 Register weak password (negative)"
body=$(req_call POST "$IDENTITY/api/v1/auth/register" '' '{"email":"weak@example.com","password":"123","first_name":"W","last_name":"K"}')
check "Register weak password" 400 "POST ... weak password" "$body"

note "### 1.5 Login valid credentials (positive)"
body=$(req_call POST "$IDENTITY/api/v1/auth/login" '' "{\"email\":\"$EMAIL\",\"password\":\"$PASS\"}")
check "Login valid" 200 "POST $IDENTITY/api/v1/auth/login" "$body"

note "### 1.6 Login wrong password (negative)"
body=$(req_call POST "$IDENTITY/api/v1/auth/login" '' "{\"email\":\"$EMAIL\",\"password\":\"WrongPassword!\"}")
check "Login wrong password" 401 "POST ... wrong password" "$body"

note "### 1.7 Login nonexistent user (negative)"
body=$(req_call POST "$IDENTITY/api/v1/auth/login" '' '{"email":"nobody@example.com","password":"Password123!"}')
check "Login nonexistent user" 401 "POST ... unknown user" "$body"

note "### 1.8 Get profile with valid token (positive)"
body=$(req_call GET "$IDENTITY/api/v1/customers/profile" "Authorization: Bearer $TOKEN" '')
check "Get profile valid token" 200 "GET ... profile (Bearer)" "$body"

note "### 1.9 Get profile without token (negative/security)"
body=$(req_call GET "$IDENTITY/api/v1/customers/profile" '' '')
check "Get profile no token" 401 "GET ... profile (no token)" "$body"

note "### 1.10 Get profile with tampered JWT (security edge)"
body=$(req_call GET "$IDENTITY/api/v1/customers/profile" "Authorization: Bearer tampered.token.value" '')
check "Get profile tampered JWT (4xx, no 5xx)" 401 "GET ... profile (tampered token)" "$body"

echo "" >> "$RESULTS_FILE"
echo "============================================" >> "$RESULTS_FILE"
echo "2. AUTH SERVICE (8080)" >> "$RESULTS_FILE"
echo "============================================" >> "$RESULTS_FILE"

note "### 2.1 Auth register (positive)"
AUTH_EMAIL="auth.e2e.${TS}@example.com"
body=$(req_call POST "$AUTH/auth/register" '' "{\"email\":\"$AUTH_EMAIL\",\"password\":\"$PASS\",\"first_name\":\"Auth\",\"last_name\":\"User\"}")
check "Auth register" 201 "POST $AUTH/auth/register {\"email\":\"$AUTH_EMAIL\"}" "$body"

note "### 2.2 Auth login (positive)"
body=$(req_call POST "$AUTH/auth/login" '' "{\"email\":\"$AUTH_EMAIL\",\"password\":\"$PASS\"}")
check "Auth login (registered user)" 200 "POST $AUTH/auth/login {\"email\":\"$AUTH_EMAIL\"}" "$body"

note "### 2.3 Auth encryption key (positive)"
body=$(req_call GET "$AUTH/auth/encryption-key" '' '')
check "Auth encryption-key" 200 "GET $AUTH/auth/encryption-key" "$body"

echo "" >> "$RESULTS_FILE"
echo "============================================" >> "$RESULTS_FILE"
echo "3. CATALOG SERVICE (8101)" >> "$RESULTS_FILE"
echo "============================================" >> "$RESULTS_FILE"

note "### 3.1 Restaurants list (positive)"
body=$(req_call GET "$CATALOG/api/v1/restaurants?limit=3" '' '')
check "Catalog restaurants list" 200 "GET $CATALOG/api/v1/restaurants?limit=3" "$body"

note "### 3.2 Search with query (positive)"
body=$(req_call GET "$CATALOG/api/v1/search?q=paneer" '' '')
check "Catalog search q=paneer (2xx, no 5xx)" 200 "GET $CATALOG/api/v1/search?q=paneer" "$body"

note "### 3.3 Search SQLi-shaped input (security edge)"
body=$(req_call GET "$CATALOG/api/v1/search?q='%20OR%20'1'='1" '' '')
check "Catalog search SQLi (no 5xx, no data leak)" 200 "GET ... search?q=SQLi" "$body"

REST_ID=$(curl -s "$CATALOG/api/v1/restaurants?limit=1" | grep -o '"id":"[^"]*"' | head -1 | cut -d'"' -f4)

if [ -n "$REST_ID" ]; then
  note "### 3.4 Restaurant details (positive)"
  body=$(req_call GET "$CATALOG/api/v1/restaurants/$REST_ID" '' '')
  check "Catalog restaurant details" 200 "GET .../restaurants/$REST_ID" "$body"

  note "### 3.5 Restaurant menu (positive)"
  body=$(req_call GET "$CATALOG/api/v1/restaurants/$REST_ID/menu" '' '')
  check "Catalog restaurant menu" 200 "GET .../restaurants/$REST_ID/menu" "$body"
else
  note "### 3.4/3.5 SKIPPED (no restaurant seed data)"
fi

echo "" >> "$RESULTS_FILE"
echo "============================================" >> "$RESULTS_FILE"
echo "4. COMMERCE SERVICE (8103)" >> "$RESULTS_FILE"
echo "============================================" >> "$RESULTS_FILE"

note "### 4.1 Create cart with valid UUID customer (positive)"
body=$(req_call POST "$COMMERCE/api/v1/carts" "Authorization: Bearer $TOKEN" "{\"customer_id\":\"$CUSTOMER_ID\",\"restaurant_id\":1}")
check "Commerce create cart" 201 "POST .../carts {\"customer_id\":\"$CUSTOMER_ID\",\"restaurant_id\":1}" "$body"
CART_ID=$(echo "$body" | grep -o '"id":[0-9]*' | head -1 | cut -d: -f2)

note "### 4.2 Create cart missing customer_id (negative)"
body=$(req_call POST "$COMMERCE/api/v1/carts" "Authorization: Bearer $TOKEN" '{"restaurant_id":1}')
check "Commerce create cart no customer" 400 "POST .../carts {\"restaurant_id\":1}" "$body"

note "### 4.3 Create cart non-UUID customer (negative/edge)"
body=$(req_call POST "$COMMERCE/api/v1/carts" "Authorization: Bearer $TOKEN" '{"customer_id":"not-a-uuid","restaurant_id":1}')
check "Commerce create cart bad customer_id" 400 "POST .../carts {\"customer_id\":\"not-a-uuid\"}" "$body"

note "### 4.4 Create cart without auth (negative/security)"
body=$(req_call POST "$COMMERCE/api/v1/carts" '' "{\"customer_id\":\"$CUSTOMER_ID\",\"restaurant_id\":1}")
check "Commerce create cart no auth" 401 "POST .../carts (no auth header)" "$body"

if [ -n "$CART_ID" ]; then
  note "### 4.5 Get cart (positive)"
  body=$(req_call GET "$COMMERCE/api/v1/carts?customer_id=$CUSTOMER_ID" "Authorization: Bearer $TOKEN" '')
  check "Commerce get cart" 200 "GET .../carts?customer_id=$CUSTOMER_ID" "$body"
fi

echo "" >> "$RESULTS_FILE"
echo "============================================" >> "$RESULTS_FILE"
echo "5. TENANT SERVICE (8086)" >> "$RESULTS_FILE"
echo "============================================" >> "$RESULTS_FILE"

note "### 5.1 Tenants list without auth (negative/security)"
body=$(req_call GET "$TENANT/api/v1/tenants" '' '')
check "Tenant tenants list no auth" 401 "GET $TENANT/api/v1/tenants (no auth)" "$body"

echo "" >> "$RESULTS_FILE"
echo "============================================" >> "$RESULTS_FILE"
echo "6. GATEWAY SERVICE (8090)" >> "$RESULTS_FILE"
echo "============================================" >> "$RESULTS_FILE"

note "### 6.1 Gateway auth login (proxy to identity)"
body=$(req_call POST "$GATEWAY/api/v1/auth/login" '' "{\"email\":\"$EMAIL\",\"password\":\"$PASS\"}")
check "Gateway auth login proxy" 200 "POST $GATEWAY/api/v1/auth/login" "$body"

note "### 6.2 Gateway restaurants (proxy to catalog)"
body=$(req_call GET "$GATEWAY/api/v1/restaurants?limit=3" '' '')
check "Gateway restaurants proxy" 200 "GET $GATEWAY/api/v1/restaurants?limit=3" "$body"

echo "" >> "$RESULTS_FILE"
echo "============================================" >> "$RESULTS_FILE"
echo "SUMMARY: $pass passed / $fail failed / $total total" >> "$RESULTS_FILE"
echo "============================================" >> "$RESULTS_FILE"

echo "DONE: $pass passed / $fail failed / $total total"
cat "$RESULTS_FILE"

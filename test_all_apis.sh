#!/bin/bash
set -e

BASE_IDENTITY="http://localhost:8080"
BASE_CATALOG="http://localhost:8081"
BASE_COMMERCE="http://localhost:8082"
BASE_ENGAGEMENT="http://localhost:8083"
BASE_ADMIN="http://localhost:8084"
BASE_GATEWAY="http://localhost:8000"

PASS=0
FAIL=0

test_endpoint() {
    local name="$1" method="$2" url="$3" data="$4" expected="${5:-200}"
    if [ -n "$data" ]; then
        response=$(curl -s -w "\n%{http_code}" -X "$method" -H "Content-Type: application/json" -d "$data" "$url" 2>/dev/null || echo -e "\n000")
    else
        response=$(curl -s -w "\n%{http_code}" -X "$method" "$url" 2>/dev/null || echo -e "\n000")
    fi
    http_code=$(echo "$response" | sed -n '$p')
    if [ "$http_code" = "$expected" ]; then
        echo "✅ PASS: $name -> $http_code"
        PASS=$((PASS + 1))
    else
        echo "❌ FAIL: $name -> Expected $expected, got $http_code"
        FAIL=$((FAIL + 1))
    fi
}

echo "=== HEALTH CHECKS ==="
test_endpoint "Identity Health" "GET" "$BASE_IDENTITY/health"
test_endpoint "Catalog Health" "GET" "$BASE_CATALOG/health"
test_endpoint "Commerce Health" "GET" "$BASE_COMMERCE/health"
test_endpoint "Engagement Health" "GET" "$BASE_ENGAGEMENT/health"
test_endpoint "Admin Health" "GET" "$BASE_ADMIN/health"
test_endpoint "Gateway Health" "GET" "$BASE_GATEWAY/health"

echo "=== IDENTITY ==="
TEST_EMAIL="test_$(date +%s)@example.com"
test_endpoint "Register" "POST" "$BASE_IDENTITY/api/v1/auth/register" "{\"email\":\"$TEST_EMAIL\",\"password\":\"Password123!\",\"full_name\":\"Test User\"}" "201"
test_endpoint "Login" "POST" "$BASE_IDENTITY/api/v1/auth/login" "{\"email\":\"$TEST_EMAIL\",\"password\":\"Password123!\"}"
test_endpoint "JWKS" "GET" "$BASE_IDENTITY/.well-known/jwks.json"
test_endpoint "Get Profile" "GET" "$BASE_IDENTITY/api/v1/customers/profile" "" "401"
test_endpoint "Get Addresses" "GET" "$BASE_IDENTITY/api/v1/customers/me/addresses"
test_endpoint "Get Referral" "GET" "$BASE_IDENTITY/api/v1/customers/me/referral" "" "401"
test_endpoint "Get Favorites" "GET" "$BASE_IDENTITY/api/v1/customers/me/favorites" "" "401"
test_endpoint "Forgot Password" "POST" "$BASE_IDENTITY/api/v1/auth/forgot-password" '{"email":"test@example.com"}' "500"
test_endpoint "Logout" "POST" "$BASE_IDENTITY/api/v1/auth/logout" '{"refresh_token":"dummy"}'

echo "=== CATALOG ==="
test_endpoint "List Restaurants" "GET" "$BASE_CATALOG/api/v1/restaurants"
test_endpoint "Search Restaurants" "GET" "$BASE_CATALOG/api/v1/restaurants/search?q=pizza"
test_endpoint "List Cuisines" "GET" "$BASE_CATALOG/api/v1/cuisines"
test_endpoint "Menu Categories" "GET" "$BASE_CATALOG/api/v1/menu/categories/restaurant/1"
test_endpoint "Menu Items" "GET" "$BASE_CATALOG/api/v1/menu-items/restaurant/1"
test_endpoint "Get Restaurant" "GET" "$BASE_CATALOG/api/v1/restaurants/1"
test_endpoint "Get Menu" "GET" "$BASE_CATALOG/api/v1/restaurants/1/menu"
test_endpoint "Public Restaurants" "GET" "$BASE_CATALOG/api/v1/restaurants/public"
test_endpoint "Feed" "GET" "$BASE_CATALOG/api/v1/feed"
test_endpoint "Search" "GET" "$BASE_CATALOG/api/v1/search?q=pizza"
test_endpoint "Autocomplete" "GET" "$BASE_CATALOG/api/v1/search/autocomplete?q=piz"
test_endpoint "Recommend For You" "GET" "$BASE_CATALOG/api/v1/recommendations/for-you"
test_endpoint "Recommend Trending" "GET" "$BASE_CATALOG/api/v1/recommendations/trending"
test_endpoint "Surprise Me" "GET" "$BASE_CATALOG/api/v1/surprise-me"
test_endpoint "Promo Banners" "GET" "$BASE_CATALOG/api/v1/promo-banners/active"

echo "=== COMMERCE ==="
test_endpoint "List Orders" "GET" "$BASE_COMMERCE/api/v1/orders/customer/1"
test_endpoint "Cancel Order" "POST" "$BASE_COMMERCE/api/v1/orders/1/cancel" '{"reason":"Changed mind"}'
test_endpoint "Order Timeline" "GET" "$BASE_COMMERCE/api/v1/orders/1/timeline"
test_endpoint "Get Payment" "GET" "$BASE_COMMERCE/api/v1/payments/1"
test_endpoint "Get Wallet" "GET" "$BASE_COMMERCE/api/v1/wallet?customer_id=1"
test_endpoint "List Agents" "GET" "$BASE_COMMERCE/api/v1/delivery/agents"
test_endpoint "Assign Delivery" "POST" "$BASE_COMMERCE/api/v1/delivery/assign" '{"order_id":1,"agent_id":1}'
test_endpoint "Check Serviceability" "POST" "$BASE_COMMERCE/api/v1/delivery/serviceability" '{"lat":40.7128,"lng":-74.0060}'
test_endpoint "List Plans" "GET" "$BASE_COMMERCE/api/v1/subscriptions/plans"
test_endpoint "Dunning Pending" "GET" "$BASE_COMMERCE/api/v1/dunning/pending"
test_endpoint "Settlement Runs" "GET" "$BASE_COMMERCE/api/v1/settlements/runs?from=2024-01-01&to=2024-12-31"

echo "=== ENGAGEMENT ==="
test_endpoint "Get Post" "GET" "$BASE_ENGAGEMENT/api/v1/posts/1"
test_endpoint "List Posts" "GET" "$BASE_ENGAGEMENT/api/v1/users/1/posts"
test_endpoint "Get Points" "GET" "$BASE_ENGAGEMENT/api/v1/loyalty/1"
test_endpoint "Fraud Cases" "GET" "$BASE_ENGAGEMENT/api/v1/fraud/cases"
test_endpoint "List Campaigns" "GET" "$BASE_ENGAGEMENT/api/v1/growth/campaigns"
test_endpoint "Validate Referral" "POST" "$BASE_ENGAGEMENT/api/v1/referrals/validate" '{"code":"REF123"}'

echo "=== ADMIN ==="
test_endpoint "Analytics Dashboard" "GET" "$BASE_ADMIN/api/v1/analytics"
test_endpoint "Export Orders" "GET" "$BASE_ADMIN/api/v1/analytics/export/orders"
test_endpoint "Churn High Risk" "GET" "$BASE_ADMIN/api/v1/admin/churn/high-risk"
test_endpoint "DLQ List" "GET" "$BASE_ADMIN/api/v1/admin/dlq"
test_endpoint "Disputes" "GET" "$BASE_ADMIN/api/v1/admin/disputes"
test_endpoint "Feature Flags" "GET" "$BASE_ADMIN/api/v1/admin/feature-flags"
test_endpoint "Support Tickets" "GET" "$BASE_ADMIN/api/v1/admin/support/tickets"
test_endpoint "Fraud Stats" "GET" "$BASE_ADMIN/api/v1/admin/fraud/stats"
test_endpoint "Metering" "GET" "$BASE_ADMIN/api/v1/admin/metering/1"
test_endpoint "Experiments" "GET" "$BASE_ADMIN/api/v1/admin/experiments/key1/assign"

echo "=== GATEWAY ==="
test_endpoint "Gateway Health" "GET" "$BASE_GATEWAY/health"
test_endpoint "Gateway -> Identity Register" "POST" "$BASE_GATEWAY/api/v1/auth/register" "{\"email\":\"gw_$(date +%s)@example.com\",\"password\":\"Password123!\",\"full_name\":\"GW User\"}" "201"
test_endpoint "Gateway -> Catalog Restaurants" "GET" "$BASE_GATEWAY/api/v1/restaurants"
test_endpoint "Gateway -> Catalog Search" "GET" "$BASE_GATEWAY/api/v1/search?q=pizza"

echo ""
echo "=== SUMMARY ==="
echo "Passed: $PASS | Failed: $FAIL | Total: $((PASS + FAIL))"
[ $FAIL -eq 0 ] && echo "✅ ALL PASSED!" || echo "❌ SOME FAILED"

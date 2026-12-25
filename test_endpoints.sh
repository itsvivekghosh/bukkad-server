#!/bin/bash
# QA Endpoint Testing Script

IDENTITY_URL="http://localhost:8107"
AUTH_URL="http://localhost:8080"
CATALOG_URL="http://localhost:8101"
COMMERCE_URL="http://localhost:8103"
TENANT_URL="http://localhost:8086"
GATEWAY_URL="http://localhost:8090"

echo "========================================"
echo "COMPREHENSIVE API ENDPOINT TESTING"
echo "========================================"
echo ""

echo "========================================"
echo "1. IDENTITY SERVICE (port 8107)"
echo "========================================"
echo "--- Health check ==="
curl -s -w " HTTP:%{http_code}\n" http://localhost:8107/health/live 2>&1

echo "--- Register new customer ==="
REGISTER_RESP=$(curl -s -X POST http://localhost:8107/api/v1/auth/register -H "Content-Type: application/json" -d '{"email":"test.customer@example.com","password":"Password123!","first_name":"E2E","last_name":"Test"}')
echo "$REGISTER_RESP" | head -c 300
echo ""
TOKEN=$(echo "$REGISTER_RESP" | grep -o '"access_token":"[^"]*"' | head -1 | cut -d'"' -f4)
if [ -n "$TOKEN" ]; then
    echo "Token obtained: ${TOKEN:0:30}..."
fi

echo ""
echo "=== Login ==="
LOGIN_RESP=$(curl -s -w " HTTP:%{http_code}\n" -X POST http://localhost:8081/api/v1/auth/login -H "Content-Type: application/json" -d '{"email":"qa.docker@example.com","password":"Password123!"}')
echo "$LOGIN" | head -c 200 && echo ""

echo ""
echo "=== Login with invalid credentials ==="
curl -s -m 5 -w " HTTP:%{http_code}\n" -X POST http://localhost:8081/api/v1/auth/login -H "Content-Type: application/json" -d '{"email":"wrong@example.com","password":"wrong"}' | head -c 100 && echo ""

echo ""
echo "========================================"
echo "2. AUTH SERVICE (port 8080)"
echo "========================================"
echo "--- Health ==="
curl -s -w " HTTP:%{http_code}\n" http://localhost:8080/health/live 2>&1
echo ""
echo "--- Register ==="
curl -s -m 5 -w " HTTP:%{http_code}\n" -X POST http://localhost:8080/auth/register -H "Content-Type: application/json" -d '{"email":"auth.customer@example.com","password":"Password123!","first_name":"Auth","last_name":"Customer"}' | head -c 200 && echo ""
echo "=== Login ==="
curl -s -m 5 -w " HTTP:%{http_code}\n" -X POST http://localhost:8080/auth/login -H "Content-Type: application/json" -d '{"email":"qa.auth@example.com","password":"Password123!"}' | head -c 200 && echo ""
echo ""
echo "=== Encryption Key ==="
curl -s -m 5 -w " HTTP:%{http_code}\n" http://localhost:8080/auth/encryption-key | head -c 200 && echo ""

echo ""
echo "========================================"
echo "3. CATALOG SERVICE (port 8101)"
echo "========================================"
echo "--- Health ==="
curl -s -m 5 -w " HTTP:%{http_code}\n" http://localhost:8101/health/live
echo ""
echo "--- Restaurants list ==="
curl -s -m 5 -w " HTTP:%{http_code}\n" "http://localhost:8101/api/v1/restaurants?limit=3" | head -c 200 && echo ""
echo ""
echo "--- Restaurant details ==="
REST_ID=$(curl -s -m 5 "http://localhost:8101/api/v1/restaurants?limit=1" | grep -o '"id":"[^"]*"' | head -1 | cut -d'"' -f4)
echo "Restaurant ID: $RESTAURANT_ID"
if [ -n "$RESTAURANT_ID" ]; then
  curl -s -m 5 -w " HTTP:%{http_code}\n" "http://localhost:8101/api/v1/restaurants/$RESTAURANT_ID" | head -c 200 && echo ""
  echo "--- Menu for restaurant ==="
  curl -s -m 5 -w " HTTP:%{http_code}\n" "http://localhost:8101/api/v1/restaurants/$RESTAURANT_ID/menu" | head -c 200 && echo ""
else
  echo "Could not get restaurant ID"
fi

echo ""
echo "========================================"
echo "4. COMMERCE SERVICE (port 8103)"
echo "========================================"
echo "--- Health ==="
curl -s -m 5 -w " HTTP:%{http_code}\n" http://localhost:8103/health/live
echo ""
echo "=== Create cart ==="
CART_RESP=$(curl -s -m 5 -w " HTTP:%{http_code}\n" -X POST http://localhost:8103/api/v1/carts -H "Content-Type: application/json" -d "{\"customer_id\":\"$CUSTOMER_ID\"}" 2>&1)
echo "$CART_RESP" | head -c 300
echo ""
CART_ID=$(echo "$CART_RESP" | grep -o '"id":"[^"]*"' | head -1 | cut -d'"' -f4)
if [ -n "$CART_ID" ]; then
  echo "Cart ID: $CART_ID"
  echo "=== Get cart ==="
  curl -s -m 5 -w " HTTP:%{http_code}\n" -H "Authorization: Bearer $TOKEN" "http://localhost:8103/api/v1/carts/$CART_ID" | head -c 200 && echo ""
fi

echo ""
echo "========================================"
echo "5. TENANT SERVICE (port 8086)"
echo "========================================"
echo "--- Health ==="
curl -s -m 5 -w " HTTP:%{http_code}\n" http://localhost:8086/health/live
echo ""
echo "=== Tenants list ==="
curl -s -m 5 -w " HTTP:%{http_code}\n" http://localhost:8086/api/v1/tenants | head -c 200 && echo ""

echo ""
echo "========================================"
echo "6. GATEWAY SERVICE (port 8090)"
echo "========================================"
echo "--- Health ==="
curl -s -m 5 -w " HTTP:%{http_code}\n" http://localhost:8090/health/live 2>&1
echo ""
echo "=== Auth via gateway ==="
curl -s -m 5 -w " HTTP:%{http_code}\n" -X POST http://localhost:8090/api/v1/auth/login -H "Content-Type: application/json" -d "{\"email\":\"qa.docker@example.com\",\"password\":\"Password123!\"}" | head -c 200 && echo ""
echo ""
echo "=== Restaurants via gateway ==="
curl -s -m 5 -w " HTTP:%{http_code}\n" "http://localhost:8090/api/v1/restaurants?limit=3" | head -c 200 && echo ""

echo ""
echo "========================================"
echo "=== ALL TESTS COMPLETE ==="
echo "========================================"
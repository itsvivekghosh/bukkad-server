# Bhukkad Backend API — Open Issues

**Date:** 2026-12-24

---

## Open Issues

| Issue ID | Severity | Service | Title | Status |
|---|---|---|---|---|
| COMMERCE-003 | P0 | commerce | Missing carts/order database tables | Open |
| COMMERCE-001 | P2 | commerce | Cart create returns 500 with restaurant_id | Open |
| COMMERCE-002 | P2 | commerce | int64 customer_id vs UUID mismatch | Open |
| GATEWAY-001 | P2 | gateway | 502 when proxying to catalog (network topology) | Open |

---

## Issue Details

### COMMERCE-003 (P0): Missing commerce database tables
**Service:** commerce
**Description:** No `carts` or `orders` tables exist in bhukkad database. Commerce database migrations not applied.
**Impact:** Commerce cannot persist cart/order data
**Suggested fix:** Run commerce migration SQL against bhukkad database

### COMMERCE-001 (P2): Cart create returns 500 with restaurant_id
**Service:** commerce
**Endpoint:** POST /api/v1/carts/
**Description:** Creating a cart with both customer_id and restaurant_id returns 500 Internal Server Error.
**Request:** `{"customer_id":1,"restaurant_id":1}`
**Actual:** HTTP 500 INTERNAL_ERROR
**Expected:** HTTP 201 with cart data

### COMMERCE-002 (P2): int64 customer_id vs UUID mismatch
**Service:** identity ↔ commerce
**Description:** Identity service returns UUID user IDs. Commerce service expects int64 customer_id.
**Impact:** Frontend cannot directly use identity user_id with commerce endpoints
**Suggested fix:** Align ID types or implement UUID-to-int64 mapping

### GATEWAY-001 (P2): Gateway 502 when proxying to catalog
**Service:** gateway
**Endpoint:** GET /api/v1/restaurants (via gateway)
**Description:** Gateway in Docker tries to proxy to `catalog:8101` but catalog runs locally (not in Docker).
**Actual:** HTTP 502 Bad Gateway
**Suggested fix:** Run catalog in Docker on same network, or update gateway CATALOG_SERVICE_URL

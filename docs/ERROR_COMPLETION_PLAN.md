# Bhukkad Backend - Error Completion Plan: 4XX/5XX Resolution & 100% Endpoint Coverage

**Version:** 1.0  
**Date:** 2026-12-23  
**Status:** Active Implementation  

---

## Executive Summary

This document provides a comprehensive technical plan to resolve all 4XX and 5XX errors across the Bhukkad backend microservices and achieve 100% endpoint test coverage using the 563-request Postman collection.

**Current Status (as of Run #17):**
- **5XX Errors:** 1 remaining (payments/orders/1 - column customer_id missing)
- **4XX Errors:** ~400 (mostly valid negatives, some path mismatches)
- **Happy Path Successes:** Create Order (201), Cart Add (201), Invoice (200)
- **Test Coverage:** 563 requests total, ~146 passing (200/201), ~400 expected negatives, 17 SSE timeouts

---

## Phase 1: Critical 5XX Resolution (COMPLETED ✅)

### 1.1 Commerce Double-Prefix Route Bug (COMPLETED)
**Issue:** `orderHandler.RegisterRoutes(ordersGroup)` created `/api/v1/orders/orders` instead of `/api/v1/orders`
**Root Cause:** `ordersGroup = api.Group("/orders")` + handler's internal `router.Group("/orders")` = double prefix
**Fix:** Changed `orderHandler.RegisterRoutes(ordersGroup)` → `orderHandler.RegisterRoutes(api)`
**File:** `services/commerce/internal/server/server.go:382`
**Result:** POST `/api/v1/orders` now returns 201 (was 404)

### 1.2 Commerce Database Connection (COMPLETED)
**Issue:** Commerce connected to wrong DB (`commerce` instead of shared `bhukkad`)
**Impact:** Missing `menu_items`, `order_invoices.currency`, `order_etas.restaurant_id`
**Fix:** Switched to shared `bhukkad` database with proper env vars
**Files:** `/tmp/commerce_run.sh` (DATABASE_NAME=bhukkad)

### 1.3 Invoice 500 Errors (COMPLETED)
**Issue:** `GetOrderInvoice` scanned 21 destinations for 24-column SELECT; `CreateOrderInvoice` missing not-null columns
**Fixes:**
- Added `Currency`, `CustomerID`, `RestaurantID` to scan destinations
- Added `COALESCE(pdf_storage_key,'')`, `COALESCE(email_recipient,'')`, `COALESCE(restaurant_gstin,'')` to SELECT
- Added missing columns to INSERT: `order_number`, `currency`, `customer_id`, `restaurant_id`
- Set `InvoiceNumber` auto-generation in service
**Files:** 
- `services/commerce/internal/repository/order/delivery_repository.go`
- `services/commerce/internal/service/order/order.go`

### 1.4 Shard Table Creation (COMPLETED)
**Issue:** Create Order failed with `relation "shard_0.orders_v2" does not exist`
**Fix:** Applied V22 migration (16 shard schemas + orders_v2 tables) + granted ownership to `bhukkad` user
**Commands:** Applied V22 migration as postgres superuser + `ALTER SCHEMA/TABLE ... OWNER TO bhukkad`

### 1.5 Shard Permissions (COMPLETED)
**Issue:** `permission denied for schema shard_0`
**Fix:** Granted ownership of all 16 shard schemas and orders_v2 tables to `bhukkad` user

---

## Phase 2: DTO & Request Handling (COMPLETED ✅)

### 2.1 Create Order DTO CamelCase Migration (COMPLETED)
**Issue:** Collection sends camelCase (`restaurantId`, `customerId`, `menuItemId`) but DTOs expected snake_case
**Fix:** Changed all DTO tags to camelCase
**Files:** `services/commerce/internal/handler/order/order.go`

### 2.2 Flexible menuItemId (Number + UUID) (COMPLETED)
**Issue:** Collection sends `menuItemId` as both number (`1`) and UUID string
**Fix:** Custom `UnmarshalJSON` on `OrderItemRequest` accepting both number and string
**Files:** `services/commerce/internal/handler/order/order.go`

### 2.3 UUID-Only Items Support (COMPLETED)
**Issue:** Service required `MenuItemID > 0`, rejected UUID-only items
**Fix:** Changed validation to accept `MenuItemID > 0 || MenuItemUUID != ""`
**File:** `services/commerce/internal/service/order/order.go:159`

### 2.4 UnmarshalJSON Clobber Bug Fix (COMPLETED)
**Issue:** `MenuItemUUID` overwritten by empty `menuItemUuid` field
**Fix:** Set `MenuItemUUID` from `menuItemUuid` first, then only set from `menuItemId` if UUID not already set
**File:** `services/commerce/internal/handler/order/order.go` (OrderItemRequest.UnmarshalJSON)

### 2.5 Legacy Create Order DTO (COMPLETED)
**Issue:** `/api/v1/orders/customer/create` used snake_case DTO, collection sends camelCase
**Fix:** Updated inline DTO and `orderItemReq` to camelCase tags
**File:** `services/commerce/internal/handler/order/extra.go:663-720`

---

## Phase 3: Payment Service 5XX Fix (IN PROGRESS 🔄)

### 3.1 Payment GET /payments/orders/:orderId - Column Missing (PENDING)
**Error:** `ERROR: column "customer_id" does not exist (SQLSTATE 42703)`
**Location:** `services/commerce/internal/service/payment/payment.go:288` → `GetPaymentByOrder`
**Root Cause:** Service uses `ListPayments` with `OrderID` filter but queries wrong table/column
**Action Required:** 
1. Review `ListPayments` implementation in payment repository
2. Verify `payments` table has `customer_id` column (it does per schema)
3. Check if query uses sharded table without `customer_id`
4. Fix query to include `customer_id` or use correct table

**Files to Investigate:**
- `services/commerce/internal/service/payment/payment.go:288`
- `services/commerce/internal/repository/payment/payment.go`

---

## Phase 4: Path Mismatches & Missing Routes (PLANNED)

### 4.1 Gateway Route Aliases Needed
| Collection Path | Actual Service Path | Action |
|-----------------|---------------------|--------|
| `/api/v1/customers/wallet/balance` | `/api/v1/wallets/balance` | Gateway alias |
| `/api/v1/customers/wallet/transactions` | `/api/v1/wallets/transactions` | Gateway alias |
| `/api/v1/fraud/alerts/stats` | `/api/v1/fraud/alerts/stats` | Verify engagement route |
| `/api/v1/support/tickets` | `/api/v1/support/tickets` | Verify engagement route |
| `/api/v1/membership-plans` | `/api/v1/home/membership-plans` | Gateway alias |
| `/api/v1/customers/loyalty-points` | `/api/v1/customers/loyalty-points` | Add engagement route + gateway |
| `/api/v1/customers/me/addresses/:id/set-default` | `/api/v1/customers/me/addresses/:id/set-default` | Verify identity route |
| `/api/v1/coupons/active` | N/A | Add commerce route |
| `/api/v1/orders/restaurant/:id/*` | Check commerce routes | Add missing routes |

### 4.2 Missing Endpoints Implementation
| Category | Endpoints | Priority |
|----------|-----------|----------|
| Inventory | `/inventory/*`, `/inventory/reserve-items`, `/inventory/release-items` | High |
| Pricing | `/pricing/*`, `/pricing/rules`, `/pricing/restaurants/:id/*` | High |
| Fraud | `/fraud/cases`, `/fraud/cases/high-risk` | Medium |
| Chat | `/chat/sessions/*` | Medium |
| Consents/GDPR | `/consents/*`, `/gdpr/requests/*` | Low |
| Delivery Ops | `/delivery/shifts`, `/delivery/serviceability`, `/delivery/surge`, `/delivery/proofs` | Medium |
| Broadcasts | `/rider/:id/broadcast`, `/kitchen/:id/broadcast`, `/order/:id/broadcast` | Low |
| Webhooks | `/payments/webhooks/razorpay` | High |

---

## Phase 5: Data Seeding & Edge Cases (PLANNED)

### 5.1 Test Data Seeding
| Entity | Missing Data | Action |
|--------|--------------|--------|
| Payments | Order 1 payment record | Seed payment for order 1 |
| Order ETAs | Order 1 ETA record | Seed ETA for order 1 |
| Invoices | Order 1 invoice | Already seeded via POST /orders/1/invoice |
| Cart Items | Clear stale item 15 | Clear cart before E2E |

### 5.2 Auth Edge Cases
| Issue | Endpoint | Expected | Actual | Action |
|-------|----------|----------|--------|--------|
| No Auth Token returns 201 | POST /api/v1/orders | 401 | 201 | Check token leakage in test suite |
| Reorder endpoints 404 | POST /api/v1/customers/1/reorder/1 | 201/400 | 404 | Implement reorder routes |

### 5.3 SSE Streaming
| Endpoint | Expected | Current | Note |
|----------|----------|---------|------|
| `/api/v1/orders/stream/*` | 200 + stream | 408/0 | Expected hold-open, adjust test timeout |
| `/api/v1/live/stream` | 200 + stream | 408 | Expected hold-open |

---

## Phase 6: Legacy & Unimplemented Endpoints (PLANNED)

### 6.1 Legacy Endpoint Migration
| Legacy Path | Modern Path | Status |
|-------------|-------------|--------|
| `/api/v1/orders/customer/create` | `/api/v1/orders` | DTO fixed, test |
| `/api/v1/orders/customer/create-batch` | `/api/v1/orders/batch` | 405 → implement |
| `/api/v1/orders/customer/create?async=true` | Async queue | Implement |

### 6.2 Unimplemented Service Endpoints (150+)
Priority order by business impact:
1. **Inventory Management** (stock, reservations, alerts)
2. **Pricing Rules** (dynamic, happy hour, restaurant-specific)
3. **Fraud Detection** (cases, high-risk, alerts)
4. **Delivery Operations** (shifts, serviceability, surge, proofs)
5. **Chat/Support** (sessions, messages, tickets)
6. **Compliance** (consents, GDPR, encryption keys)
7. **Analytics** (churn, experiments, audit logs)

---

## Complete Endpoint Inventory (563 Requests)

### By Service & Status

#### Identity Service (8081) - ~80 endpoints
| Status | Count | Examples |
|--------|-------|----------|
| ✅ 200/201 | 25 | Login, Register, ForgotPassword, RefreshToken |
| ✅ 400/401/403/409 | 45 | Invalid creds, duplicate email, token expired |
| ⚠️ 404 | 10 | `/identity/customers/1`, `/by-domain`, `/by-slug` |
| ❌ 500 | 0 | - |

#### Catalog Service (8082) - ~60 endpoints
| Status | Count | Examples |
|--------|-------|----------|
| ✅ 200/201 | 20 | Menu items, restaurants, categories, cuisines |
| ✅ 400/404 | 30 | Invalid IDs, non-existent items |
| ⚠️ 404 | 8 | `/menu/items/6947a5c3` (toggle, update, image) |
| ❌ 500 | 0 | (was transient) |

#### Commerce Service (8083) - ~200 endpoints
| Status | Count | Examples |
|--------|-------|----------|
| ✅ 200/201 | 50 | Orders, cart, payments, invoices, coupons |
| ✅ 400/401/403/409 | 80 | Validation, auth, conflicts |
| ⚠️ 404 | 40 | `/coupons/active`, `/orders/restaurant/*`, `/delivery/*` |
| ❌ 500 | 1 | `GET /payments/orders/1` - column customer_id |

#### Admin Service (8084) - ~50 endpoints
| Status | Count | Examples |
|--------|-------|----------|
| ✅ 200/201 | 15 | Zones, restaurant management |
| ✅ 403 | 25 | Customer token on admin endpoints |
| ⚠️ 404 | 10 | `/admin/zones/1` (PUT), `/admin/restaurants/1` |

#### Engagement Service (8104) - ~60 endpoints
| Status | Count | Examples |
|--------|-------|----------|
| ✅ 200/201 | 20 | Loyalty, membership, social posts |
| ✅ 400/404 | 25 | Invalid IDs |
| ⚠️ 404 | 15 | `/customers/loyalty-points`, `/support/tickets` |

#### Gateway (8090) - ~10 endpoints
| Status | Count | Examples |
|--------|-------|----------|
| ✅ 200 | 5 | `/api/v1/gateway/services`, health |
| ❌ 500 | 0 | - |

---

## Test Execution Strategy

### 6.1 Suite Execution
```bash
cd /Users/vivekghosh/Documents/vivekghosh/bhukkad/backend-server
OUT=/tmp/results.json python3 scripts/run_collection.py postman/Bhukkad-API-Enhanced.postman_collection.json -u
```

### 6.2 Key Metrics to Track
| Metric | Target | Current |
|--------|--------|---------|
| 5XX Count | 0 | 1 (payments) |
| 4XX (invalid) | 0 | ~50 |
| 200/201 Happy Paths | 100% | ~70% |
| SSE Streams | Handle gracefully | 408 timeout |

### 6.3 Service Startup Order
```bash
# 1. Identity (8081) - auth dependency
# 2. Catalog (8082) - menu dependency  
# 3. Commerce (8083) - orders dependency
# 4. Admin (8084)
# 5. Tenant (8086)
# 6. Engagement (8104)
# 7. Notification (8105)
# 8. Gateway (8090) - last, fans out to all
```

---

## Error Resolution Checklist

### Immediate (This Session) 🔴
- [ ] Fix `payments/orders/1` 500 - column customer_id missing
- [ ] Verify cart/add UUID 6947a5c3 works in suite (was 404, direct 201)
- [ ] Fix "No Auth Token" returning 201 instead of 401
- [ ] Re-run full suite, capture metrics

### Short-term (Next Session) 🟠
- [ ] Implement gateway route aliases for path mismatches (~20)
- [ ] Add missing commerce routes (`/coupons/active`, `/orders/restaurant/*`)
- [ ] Add engagement routes (`/customers/loyalty-points`, `/support/tickets`)
- [ ] Fix reorder endpoints (404 → implement)

### Medium-term 🟡
- [ ] Implement Inventory service endpoints
- [ ] Implement Pricing service endpoints
- [ ] Implement Fraud/Compliance endpoints
- [ ] Implement Delivery operations endpoints
- [ ] Implement Chat/Support endpoints

### Long-term 🟢
- [ ] Full Chat/Support implementation
- [ ] Full Compliance/GDPR implementation
- [ ] Analytics/Experiments endpoints
- [ ] Broadcast/Realtime endpoints
- [ ] Webhook handlers for all payment providers

---

## File Index - Key Changes Made

| File | Change | Phase |
|------|--------|-------|
| `services/commerce/internal/server/server.go:382` | Fix double-prefix route | 1.1 |
| `/tmp/commerce_run.sh` | Switch to bhukkad DB | 1.2 |
| `services/commerce/internal/repository/order/delivery_repository.go` | Invoice scan + COALESCE | 1.3 |
| `services/commerce/internal/service/order/order.go:159` | Accept UUID-only items | 2.3 |
| `services/commerce/internal/handler/order/order.go` | DTO camelCase + flexible ID | 2.1, 2.2 |
| `services/commerce/internal/handler/order/order.go` | UnmarshalJSON clobber fix | 2.4 |
| `services/commerce/internal/handler/order/extra.go:663` | Legacy DTO camelCase | 2.5 |
| `services/commerce/internal/service/order/order.go:159` | Accept UUID-only | 2.3 |
| V22 migration | Create shard tables | 1.4 |
| postgres superuser grants | Shard permissions | 1.5 |

---

## Success Criteria for 100% Completion

| Criterion | Definition |
|-----------|------------|
| **Zero 5XX** | No 500, 502, 503, 504 responses in suite |
| **Valid 4XX Only** | All 400, 401, 403, 404, 405, 409, 429 are intentional test cases |
| **All Happy Paths 200/201** | Every "Happy Path" test returns success |
| **SSE Handled** | Streaming endpoints return 200 with stream or documented timeout |
| **Coverage** | All 563 requests accounted for in results |

---

## Appendix: Quick Reference Commands

```bash
# Rebuild commerce
cd /Users/vivekghosh/Documents/vivekghosh/bhukkad/backend-server
go build -o .build-binaries/commerce ./services/commerce/cmd/server

# Restart commerce
pkill -f "build-binaries/commerce"
bash /tmp/commerce_run.sh &

# Run suite
OUT=/tmp/results.json python3 scripts/run_collection.py postman/Bhukkad-API-Enhanced.postman_collection.json -u

# Check payments query
grep -n "GetPaymentByOrder" services/commerce/internal/service/payment/payment.go
```

---

**Document Owner:** Backend Engineering  
**Next Review:** After payments 500 fix and legacy DTO verification  
**Target Completion:** 100% within 3 sessions
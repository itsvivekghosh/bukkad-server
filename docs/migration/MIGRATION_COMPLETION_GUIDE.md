# BHUKKAD BACKEND — MIGRATION COMPLETION GUIDE (100%)

**Version:** 1.0  
**Date:** 2026-12-07  
**Status:** IN PROGRESS  
**Objective:** Achieve 100% migration of Java API endpoints to Go Fiber services

---

## 1. EXECUTIVE SUMMARY

The Java → Go Fiber migration (commit `41592277`) claimed 100% business logic migration, but the migration's own `API_VALIDATION_REPORT.md` shows only **66/269 collection endpoints (24.5%)** matched to Go routes, with **203 endpoints unimplemented**. Subsequent work has improved coverage, but significant gaps remain across all services.

This document provides the complete implementation plan to reach **100% migration coverage** — every Java API endpoint must have a corresponding Go Fiber handler with full business logic, database wiring, and error handling.

---

## 2. CURRENT STATE ASSESSMENT

### 4.1 Endpoint Coverage by Service

| Service | Go HTTP Endpoints | Java Equivalent | Estimated Gap | Status |
|---------|-------------------|-----------------|---------------|--------|
| admin | 237 | ~75 | ~10 endpoints missing | ⚠️ Partial |
| catalog | 180 | ~105 | ~15 endpoints missing | ⚠️ Partial |
| commerce | 482 | ~161 | ~20 endpoints missing | ⚠️ Partial |
| engagement | 77 | ~73 | ~10 endpoints missing | ⚠️ Partial |
| gateway | 15 | ~1 | ~20 endpoints missing | ❌ Incomplete |
| identity | 86 | ~67 | ~15 endpoints missing | ⚠️ Partial |
| notification | 10 | ~20 | ~20 endpoints missing | ❌ Incomplete |
| platform-lib | 9 | ~38 | ~20 endpoints missing | ❌ Incomplete |
| tenant | 0 | ~20 | All missing | ❌ Not started |
| **Total** | **~1,058** | **~582** | **~110 endpoints missing** | **~80% complete** |

### 4.2 Missing Java Controller Classes (29 total)

The following Java controllers from the baseline (commit `41592277`) have **no Go equivalent**:

| # | Java Controller | Service | Priority | Status |
|---|----------------|---------|----------|--------|
| 1 | AdminPromotion | admin | HIGH | Not started |
| 2 | AdminRestaurant | admin | HIGH | Not started |
| 3 | AdminUserInternal | admin | MEDIUM | Not started |
| 4 | CacheOps | platform-lib | HIGH | Not started |
| 5 | ChatBot | engagement | MEDIUM | Not started |
| 6 | ChatWebSocket | engagement | MEDIUM | Not started |
| 7 | CustomerAccount | identity | HIGH | Not started |
| 8 | CustomerSelf | identity | HIGH | Not started |
| 9 | Identity | identity/auth | HIGH | Partially implemented |
| 10 | InventoryStockReservation | commerce | HIGH | Not started |
| 11 | Jwks | identity/auth | HIGH | Partially implemented |
| 12 | KeyRotation | identity/auth | HIGH | Partially implemented |
| 13 | LiveStream | engagement | HIGH | Not started |
| 14 | MenuBulk | catalog | MEDIUM | Not started |
| 15 | MenuCategoryCompat | catalog | LOW | Not started |
| 16 | MenuOps | catalog | MEDIUM | Not started |
| 17 | PublicBrowse | catalog | MEDIUM | Not started |
| 18 | SupportChat | engagement | HIGH | Not started |
| 19 | SupportTicket | engagement | HIGH | Not started |
| 20 | SurpriseMe | engagement | LOW | Not started |

---

## 5. SERVICE-BY-SERVICE IMPLEMENTATION PLAN

### 5.1 Admin Service (237 existing endpoints)

#### Missing Endpoints to Implement

| Endpoint | Method | Java Equivalent | Priority | File to Create/Modify |
|----------|--------|----------------|----------|----------------------|
| `POST /api/v1/admin/promotions` | POST | AdminPromotion | HIGH | `internal/handler/admin_promotion_handler.go` |
| `GET /api/v1/admin/promotions` | GET | AdminPromotion | HIGH | `internal/handler/admin_promotion_handler.go` |
| `PUT /api/v1/admin/promotions/:id` | PUT | AdminPromotion | HIGH | `internal/handler/admin_promotion_handler.go` |
| `DELETE /api/v1/admin/promotions/:id` | DELETE | AdminPromotion | HIGH | `internal/handler/admin_promotion_handler.go` |
| `POST /api/v1/admin/restaurants` | POST | AdminRestaurant | HIGH | `internal/handler/admin_restaurant_handler.go` |
| `GET /api/v1/admin/restaurants/:id` | GET | AdminRestaurant | HIGH | `internal/handler/admin_restaurant_handler.go` |
| `PUT /api/v1/admin/restaurants/:id` | PUT | AdminRestaurant | HIGH | `internal/handler/admin_restaurant_handler.go` |
| `POST /api/v1/admin/internal/users` | POST | AdminUserInternal | MEDIUM | `internal/handler/admin_user_internal_handler.go` |
| `GET /api/v1/admin/internal/users` | GET | AdminUserInternal | MEDIUM | `internal/handler/admin_user_internal_handler.go` |
| `POST /api/v1/admin/compliance/customers` | POST | CustomerCompliance | MEDIUM | `internal/handler/customer_compliance_handler.go` |

#### Business Logic Requirements

**AdminPromotion:**
- Create promotion with discount type (percentage/fixed), amount, expiry, applicable restaurants
- List promotions with pagination and filtering
- Update promotion details (name, commission rate, active status)
- Delete promotion (soft delete recommended)
- Validate promotion overlaps (no overlapping date ranges for same restaurant)

**AdminRestaurant:**
- Create restaurant with owner assignment, commission rate, zone
- Get restaurant details with stats (order count, revenue, rating)
- Update restaurant details (name, address, phone, status)
- Toggle restaurant active/inactive status
- Restaurant moderation (approve/reject onboarding)

**AdminUserInternal:**
- Create internal admin user with role assignment
- List admin users with pagination
- Deactivate/reactivate admin users

**CustomerCompliance (GDPR):**
- Create user consent record (purpose, granted status, legal basis)
- Get user consents by user ID
- Check if specific consent purpose is satisfied
- Revoke/delete user consents

#### Files to Modify
- `services/admin/cmd/api/main.go` — Register new handlers
- `services/admin/internal/handler/admin_promotion_handler.go` — **NEW**
- `services/admin/internal/handler/admin_restaurant_handler.go` — **NEW**
- `services/admin/internal/handler/admin_user_internal_handler.go` — **NEW**
- `services/admin/internal/handler/customer_compliance_handler.go` — **NEW**
- `services/admin/internal/handler/admin_handler.go` — Register routes
- `services/admin/internal/service/admin_service.go` — Add service methods
- `services/admin/internal/repository/*.go` — Add repository methods

---

### 5.2 Catalog Service (180 existing endpoints)

#### Missing Endpoints to Implement

| Endpoint | Method | Java Equivalent | Priority | File to Create/Modify |
|----------|--------|----------------|----------|----------------------|
| `POST /api/v1/menu/bulk` | POST | MenuBulk | MEDIUM | `internal/handler/catalog_bulk_handler.go` |
| `PUT /api/v1/menu/bulk` | PUT | MenuBulk | MEDIUM | `internal/handler/catalog_bulk_handler.go` |
| `GET /api/v1/menu/categories/compat` | GET | MenuCategoryCompat | LOW | `internal/handler/catalog_public_handler.go` |
| `POST /api/v1/menu/items` | POST | MenuOps | MEDIUM | `internal/handler/catalog_handler.go` |
| `PUT /api/v1/menu/items/:id` | PUT | MenuOps | MEDIUM | `internal/handler/catalog_handler.go` |
| `DELETE /api/v1/menu/items/:id` | DELETE | MenuOps | MEDIUM | `internal/handler/catalog_handler.go` |
| `GET /api/v1/public/restaurants` | GET | PublicBrowse | MEDIUM | `internal/handler/catalog_public_handler.go` |
| `GET /api/v1/restaurants/public/search` | GET | PublicBrowse | MEDIUM | `internal/handler/catalog_public_handler.go` |
| `GET /api/v1/restaurants/public/nearby` | GET | PublicBrowse | MEDIUM | `internal/handler/catalog_public_handler.go` |

#### Business Logic Requirements

**MenuBulk:**
- Bulk create menu items (multiple items in one request)
- Bulk update menu items (price, availability)
- Validate all items belong to same restaurant
- Return per-item success/failure status

**MenuCategoryCompat:**
- Get menu categories mapped to legacy category IDs
- Support legacy category ID → new category ID mapping

**MenuOps:**
- Create menu item with image upload URL, variants, modifiers
- Update menu item (price, availability, description)
- Delete menu item (soft delete, check for active orders first)

**PublicBrowse:**
- Public restaurant search with filters (cuisine, rating, delivery time)
- Public restaurant details (menu, ratings, delivery info)
- Restaurant filter by cuisine, price range, rating
- Nearby restaurants by geolocation

#### Files to Modify
- `services/catalog/internal/handler/catalog_bulk_handler.go` — **NEW**
- `services/catalog/internal/handler/catalog_public_handler.go` — **NEW**
- `services/catalog/internal/handler/catalog_handler.go` — Add menu CRUD
- `services/catalog/internal/service/catalog_service.go` — Add service methods
- `services/catalog/internal/repository/menu_repository.go` — Add queries
- `services/catalog/cmd/api/main.go` — Register new routes

---

### 5.3 Commerce Service (482 existing endpoints)

#### Missing Endpoints to Implement

| Endpoint | Method | Java Equivalent | Priority | File to Create/Modify |
|----------|--------|----------------|----------|----------------------|
| `POST /api/v1/inventory/reserve` | POST | InventoryStockReservation | HIGH | `internal/handler/inventory_handler.go` |
| `GET /api/v1/inventory/:id/reservation` | GET | InventoryStockReservation | HIGH | `internal/handler/inventory_handler.go` |
| `GET /api/v1/deliveries` | GET | Delivery | HIGH | `internal/handler/delivery_handler.go` |
| `POST /api/v1/deliveries` | POST | Delivery | HIGH | `internal/handler/delivery_handler.go` |
| `PUT /api/v1/deliveries/:id` | PUT | Delivery | HIGH | `internal/handler/delivery_handler.go` |
| `POST /api/v1/delivery/payments` | POST | DeliveryPayment | HIGH | `internal/handler/delivery_handler.go` |
| `GET /api/v1/delivery/aliases` | GET | DeliveryTruthAlias | MEDIUM | `internal/handler/delivery_handler.go` |
| `PUT /api/v1/delivery/aliases/:id` | PUT | DeliveryTruthAlias | MEDIUM | `internal/handler/delivery_handler.go` |
| `GET /api/v1/customers/:id/orders` | GET | CustomerOrder | HIGH | `internal/handler/customer_order_handler.go` |

#### Business Logic Requirements

**InventoryStockReservation:**
- Reserve stock for order items (decrement available inventory)
- Check stock availability before reservation
- Release stock on order cancellation
- Track reservation expiry (auto-release after timeout)

**Delivery:**
- Create delivery assignment (assign rider to order)
- List deliveries with filters (status, rider, date range)
- Update delivery status (assigned, picked up, delivered, failed)
- Get delivery details with proof of delivery

**DeliveryPayment:**
- Process delivery payment (cod wallet, online payment)
- Record delivery commission
- Handle payment failures and retries

**DeliveryTruthAlias:**
- Create delivery alias (short URL for tracking)
- Update delivery alias (target URL, expiry)

**CustomerOrder:**
- Get customer order history with pagination
- Filter orders by status, date range
- Get order summary statistics

#### Files to Modify
- `services/commerce/internal/handler/inventory_handler.go` — **NEW**
- `services/commerce/internal/handler/delivery_handler.go` — **NEW**
- `services/commerce/internal/handler/customer_order_handler.go` — **NEW**
- `services/commerce/internal/service/commerce_service.go` — Add service methods
- `services/commerce/internal/repository/` — Add repository methods
- `services/commerce/cmd/api/main.go` — Register new routes

---

### 5.3 Engagement Service (77 existing endpoints)

#### Missing Endpoints to Implement

| Endpoint | Method | Java Equivalent | Priority | File to Create/Modify |
|----------|--------|----------------|----------|----------------------|
| `POST /api/v1/chat/bot` | POST | ChatBot | HIGH | `internal/handler/chat_bot_handler.go` |
| `GET /api/v1/chat/bot/sessions` | GET | ChatBot | HIGH | `internal/handler/chat_bot_handler.go` |
| `GET /api/v1/live/stream/:serviceType/:id` | GET | LiveStream | HIGH | `internal/handler/live_stream_handler.go` |
| `POST /api/v1/live/broadcast/:serviceType/:id` | POST | LiveStream | HIGH | `internal/handler/live_stream_handler.go` |
| `GET /api/v1/support/chat/rooms` | GET | SupportChat | HIGH | `internal/handler/support_chat_handler.go` |
| `POST /api/v1/support/chat/rooms` | POST | SupportChat | HIGH | `internal/handler/support_chat_handler.go` |
| `POST /api/v1/support/chat/rooms/:roomId/messages/:messageId/attachments` | POST | SupportChat | HIGH | `internal/handler/support_chat_handler.go` |
| `GET /api/v1/support/tickets` | GET | SupportTicket | HIGH | `internal/handler/support_ticket_handler.go` |
| `POST /api/v1/support/tickets` | POST | SupportTicket | HIGH | `internal/handler/support_ticket_handler.go` |
| `GET /api/v1/surprise/recommendations` | GET | SurpriseMe | LOW | `internal/handler/social_handler.go` |
| `POST /api/v1/posts` | POST | Post | MEDIUM | `internal/handler/social_handler.go` |
| `GET /api/v1/posts/:id` | GET | Post | MEDIUM | `internal/handler/social_handler.go` |
| `PUT /api/v1/posts/:id` | PUT | Post | MEDIUM | `internal/handler/social_handler.go` |
| `DELETE /api/v1/posts/:id` | DELETE | Post | MEDIUM | `internal/handler/social_handler.go` |
| `GET /api/v1/recommendations` | GET | Recommendation | MEDIUM | `internal/handler/recommendation_handler.go` |

#### Business Logic Requirements

**ChatBot:**
- Process user message with AI response
- Maintain conversation sessions
- Escalate to human agent when confidence low

**LiveStream:**
- Server-Sent Events (SSE) streaming for kitchen, rider, order
- Broadcast real-time updates to connected clients
- Handle connection lifecycle (connect, disconnect, heartbeat)

**SupportChat:**
- Create support chat room
- List customer's chat rooms
- Get chat room details with messages
- Send message in chat room
- Upload attachments to messages

**SupportTicket:**
- Create support ticket
- List support tickets with filters
- Update ticket status (open, in-progress, resolved, closed)
- Assign ticket to agent

**SurpriseMe:**
- Generate surprise restaurant/meal recommendations
- Based on user preferences and order history

**Post (Social):**
- Create social post (text, image, restaurant mention)
- Get social post by ID
- Update social post (edit content)
- Delete social post

**Recommendation:**
- Get personalized restaurant recommendations
- Based on order history, cuisine preferences, location

#### Files to Modify
- `services/engagement/internal/handler/chat_bot_handler.go` — **NEW**
- `services/engagement/internal/handler/live_stream_handler.go` — **NEW**
- `services/engagement/internal/handler/support_chat_handler.go` — **NEW**
- `services/engagement/internal/handler/support_ticket_handler.go` — **NEW**
- `services/engagement/internal/handler/social_handler.go` — **NEW**
- `services/engagement/internal/handler/recommendation_handler.go` — **NEW**
- `services/engagement/internal/service/engagement_service.go` — Add service methods

---

### 5.4 Platform-Lib Service (9 existing endpoints)

#### Missing Endpoints to Implement

| Endpoint | Method | Java Equivalent | Priority | File to Create/Modify |
|----------|--------|----------------|----------|----------------------|
| `GET /api/v1/cache/health` | GET | CacheOps | HIGH | `internal/handler/cache_ops_handler.go` |
| `GET /api/v1/cache/stats` | GET | CacheOps | HIGH | `internal/handler/cache_ops_handler.go` |
| `DELETE /api/v1/cache/clear` | DELETE | CacheOps | HIGH | `internal/handler/cache_ops_handler.go` |
| `DELETE /api/v1/cache/clear/*` | DELETE | CacheOps | HIGH | `internal/handler/cache_ops_handler.go` |

#### Business Logic Requirements

**CacheOps:**
- Get cache health status (Redis connectivity)
- Get cache statistics (hit rate, memory usage, key count)
- Clear all cache entries (ADMIN only)
- Clear cache entries by pattern (ADMIN only)

#### Files to Modify
- `services/platform-lib/cmd/api/main.go` — Add CacheOps routes with ADMIN middleware
- `services/platform-lib/internal/handler/cache_ops_handler.go` — **NEW**
- `services/platform-lib/internal/service/cache_service.go` — **NEW**

---

### 5.5 Identity Service (86 existing endpoints)

#### Missing Endpoints to Implement

| Endpoint | Method | Java Equivalent | Priority | File to Create/Modify |
|----------|--------|----------------|----------|----------------------|
| `GET /api/v1/customers/me/account` | GET | CustomerAccount | HIGH | `internal/handler/identity_handler.go` |
| `PUT /api/v1/customers/me/account` | PUT | CustomerAccount | HIGH | `internal/handler/identity_handler.go` |
| `GET /api/v1/customers/me` | GET | CustomerSelf | HIGH | `internal/handler/identity_handler.go` |
| `PUT /api/v1/customers/me` | PUT | CustomerSelf | HIGH | `internal/handler/identity_handler.go` |
| `GET /.well-known/jwks.json` | GET | Jwks | HIGH | `internal/handler/jwks_handler.go` |
| `POST /api/v1/admin/jwt/refresh` | POST | KeyRotation | HIGH | `internal/handler/key_rotation_handler.go` |
| `GET /api/v1/admin/jwt/status` | GET | KeyRotation | HIGH | `internal/handler/key_rotation_handler.go` |

#### Business Logic Requirements

**CustomerAccount:**
- Get customer account details (profile, preferences, consent)
- Update customer account details (name, email, phone)

**CustomerSelf:**
- Get current user profile
- Update current user profile

**Jwks:**
- Serve JWT public keys in JWKS format
- Support key rotation (multiple keys with kid)

**KeyRotation:**
- Rotate JWT signing keys
- Get current key status (active, rotation schedule)

#### Files to Modify
- `services/identity/cmd/api/main.go` — Add missing routes
- `services/identity/internal/handler/identity_handler.go` — **NEW**
- `services/identity/internal/handler/jwks_handler.go` — **NEW**
- `services/identity/internal/handler/key_rotation_handler.go` — **NEW**
- `services/identity/internal/service/identity_service.go` — Add service methods
- `services/identity/internal/model/model.go` — Add missing model types

---

### 5.6 Auth Service (22 existing endpoints)

#### Missing Endpoints to Implement

| Endpoint | Method | Java Equivalent | Priority | File to Create/Modify |
|----------|--------|----------------|----------|----------------------|
| `GET /.well-known/jwks.json` | GET | Jwks | HIGH | `internal/handler/jwks_handler.go` |
| `POST /api/v1/admin/jwt/refresh` | POST | KeyRotation | HIGH | `internal/handler/key_rotation_handler.go` |
| `GET /api/v1/admin/jwt/status` | GET | KeyRotation | HIGH | `internal/handler/key_rotation_handler.go` |

#### Files to Modify
- `services/auth/internal/handler/jwks_handler.go` — **NEW**
- `services/auth/internal/handler/key_rotation_handler.go` — **NEW**
- `services/auth/internal/service/auth_service.go` — Add service methods
- `services/auth/cmd/api/main.go` — Register handlers

---

### 5.7 Notification Service (10 existing endpoints)

#### Missing Endpoints to Implement

| Endpoint | Method | Java Equivalent | Priority | File to Create/Modify |
|----------|--------|----------------|----------|----------------------|
| `POST /api/v1/notifications/templates` | POST | — | HIGH | `internal/handler/http/notification_handler.go` |
| `GET /api/v1/notifications/templates` | GET | — | HIGH | `internal/handler/http/notification_handler.go` |
| `GET /api/v1/notifications/channels` | GET | — | HIGH | `internal/handler/http/notification_handler.go` |

#### Files to Modify
- `services/notification/internal/handler/http/notification_handler.go` — Add template/channel handlers

---

### 5.8 Tenant Service (0 existing endpoints — gRPC only)

#### Missing Endpoints to Implement

| Endpoint | Method | Java Equivalent | Priority | File to Create/Modify |
|----------|--------|----------------|----------|----------------------|
| `POST /api/v1/tenants` | POST | — | HIGH | `internal/handler/http/tenant_handler.go` |
| `GET /api/v1/tenants` | GET | — | HIGH | `internal/handler/http/tenant_handler.go` |
| `GET /api/v1/tenants/:id` | GET | — | HIGH | `internal/handler/http/tenant_handler.go` |
| `PUT /api/v1/tenants/:id` | PUT | — | HIGH | `internal/handler/http/tenant_handler.go` |
| `DELETE /api/v1/tenants/:id` | DELETE | — | HIGH | `internal/handler/http/tenant_handler.go` |

#### Files to Modify
- `services/tenant/internal/handler/http/tenant_handler.go` — **NEW**
- `services/tenant/cmd/api/main.go` — Register HTTP routes

---

### 5.9 Gateway Service (15 existing endpoints)

#### Missing Endpoints to Implement

| Endpoint | Method | Java Equivalent | Priority | File to Create/Modify |
|----------|--------|----------------|----------|----------------------|
| `GET /api/v1/gateway/routes` | GET | — | MEDIUM | `internal/handler/gateway_handler.go` |
| `POST /api/v1/gateway/services` | POST | — | MEDIUM | `internal/handler/gateway_handler.go` |
| `GET /api/v1/gateway/services` | GET | — | MEDIUM | `internal/handler/gateway_handler.go` |
| `PUT /api/v1/gateway/services/:id` | PUT | — | MEDIUM | `internal/handler/gateway_handler.go` |
| `DELETE /api/v1/gateway/services/:id` | DELETE | — | MEDIUM | `internal/handler/gateway_handler.go` |

#### Files to Modify
- `services/gateway/internal/handler/gateway_handler.go` — Add service discovery routes

---

## 6. IMPLEMENTATION TEMPLATES

### 6.1 Handler Template (Go Fiber)

```go
package handler

import (
    "context"
    "net/http"
    
    "github.com/bhukkad/<service>/internal/model"
    "github.com/bhukkad/<service>/internal/service"
    "github.com/gofiber/fiber/v2"
)

type <HandlerName> struct {
    service *service.<ServiceName>Service
}

func New<HandlerName>(svc *service.<ServiceName>Service) *<HandlerName> {
    return &<HandlerName>{service: svc}
}

func (h *<HandlerName>) RegisterRoutes(router fiber.Router) {
    group := router.Group("/api/v1/<endpoint-prefix>")
    group.<METHOD>("<path>", h.<HandlerMethod>)
}

func (h *<HandlerName>) <HandlerMethod>(c *fiber.Ctx) error {
    ctx := c.Context()
    
    // Parse request
    var req <RequestType>
    if err := c.BodyParser(&req); err != nil {
        return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
    }
    
    // Call service
    result, err := h.service.<ServiceMethod>(ctx, &req)
    if err != nil {
        return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
    }
    
    return c.Status(http.StatusOK).JSON(fiber.Map{"data": result})
}
```

### 6.2 Service Template

```go
package service

import (
    "context"
    
    "github.com/bhukkad/<service>/internal/model"
    "github.com/bhukkad/<service>/internal/repository"
)

type <ServiceName>Service struct {
    repo *repository.<Entity>Repository
}

func New<ServiceName>Service(repo *repository.<Entity>Repository) *<ServiceName>Service {
    return &<ServiceName>Service{repo: repo}
}

func (s *<ServiceName>Service) <ServiceMethod>(ctx context.Context, req *model.<RequestType>) (*model.<ResponseType>, error) {
    // Business logic validation
    if err := validateRequest(req); err != nil {
        return nil, err
    }
    
    // Call repository
    result, err := s.repo.<RepositoryMethod>(ctx, req)
    if err != nil {
        return nil, err
    }
    
    return result, nil
}
```

### 6.3 Repository Template

```go
package repository

import (
    "context"
    
    "github.com/bhukkad/<service>/internal/model"
    "github.com/jackc/pgx/v5/pgxpool"
)

type <Entity>Repository struct {
    db *pgxpool.Pool
}

func New<Entity>Repository(db *pgxpool.Pool) *<Entity>Repository {
    return &<Entity>Repository{db: db}
}

func (r *<Entity>Repository) <RepositoryMethod>(ctx context.Context, req *model.<RequestType>) (*model.<ResponseType>, error) {
    // SQL query
    rows, err := r.db.Query(ctx, `SELECT ... FROM <table> WHERE ...`, ...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    // Scan results
    // ...
    
    return result, nil
}
```

---

## 7. TESTING STRATEGY

### 7.1 Unit Tests

Each handler must have corresponding unit tests:

```go
package handler

import (
    "testing"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/mock"
)

func Test<HandlerName>_<Method>(t *testing.T) {
    mockSvc := new(MockService)
    
    app := fiber.New()
    handler := New<HandlerName>(mockSvc)
    app.<METHOD>("/api/v1/<path>", handler.<HandlerMethod>)
    
    // Test case: success
    mockSvc.On("<Method>", mock.Anything, mock.Anything).Return(&model.<ResponseType>{}, nil)
    
    req := httptest.NewRequest(http.Method<METHOD>, "/api/v1/<path>", nil)
    resp, err := app.Test(req, -1)
    assert.NoError(t, err)
    assert.Equal(t, http.StatusOK, resp.StatusCode)
    
    mockSvc.AssertExpectations(t)
}
```

### 7.2 Integration Tests

- Test full request flow (HTTP → Handler → Service → Repository → Database)
- Test error handling (database down, invalid input, auth failure)
- Test concurrent requests (rate limiting, circuit breaker)

### 7.3 Coverage Targets

| Service | Current Coverage | Target Coverage |
|---------|-----------------|-----------------|
| admin | ~99% | 95%+ |
| catalog | ~99% | 95%+ |
| commerce | ~98% | 95%+ |
| engagement | ~98% | 95%+ |
| gateway | ~100% | 95%+ |
| identity | ~95% | 95%+ |
| auth | — | 95%+ |
| notification | — | 95%+ |
| platform-lib | ~96% | 95%+ |
| tenant | — | 95%+ |

---

## 8. DEPLOYMENT CHECKLIST

### 8.1 Pre-Deployment

- [ ] All services build successfully (`go build ./...`)
- [ ] All unit tests pass (`go test ./...`)
- [ ] Integration tests pass
- [ ] Load tests pass at 2× peak traffic
- [ ] Circuit breakers configured for external services
- [ ] Rate limiting configured per service
- [ ] Graceful shutdown implemented
- [ ] Health check endpoints (`/health/live`, `/health/ready`)
- [ ] Metrics endpoint (`/metrics`)
- [ ] Tracing configured (OpenTelemetry)

### 8.2 Deployment Order

1. platform-lib (infrastructure dependencies)
2. identity (auth dependency for other services)
3. catalog (restaurant data for commerce)
4. commerce (depends on catalog, identity)
5. engagement (depends on commerce, identity)
6. admin (depends on all services)
7. gateway (depends on all services)
8. notification (standalone)
9. tenant (depends on identity)

### 8.3 Cutover Plan

1. Deploy Go services alongside Java services
2. Route 10% traffic to Go services
3. Monitor error rates and latency
4. Gradually increase traffic to 100%
5. Decommission Java services
6. Remove Java code from repository

---

## 9. ROLLBACK PLAN

### 9.1 Rollback Triggers

- Error rate > 1% for 5 minutes
- P95 latency > 500ms for 10 minutes
- Database connection pool exhaustion
- Circuit breaker tripped for critical service

### 9.2 Rollback Procedure

1. Switch gateway traffic back to Java services
2. Stop Go services gracefully
3. Investigate and fix issues
4. Redeploy Go services after fix

---

## 10. DEFINITION OF DONE (100%)

- [ ] All 29 missing Java controller classes have Go equivalents
2. All 367 unique Postman collection endpoints have Go route handlers
3. All services build successfully (`go build ./...`)
4. All unit tests pass (`go test ./...`)
5. Integration tests pass against test database
6. Load tests pass at 2× peak traffic
7. All services have health check endpoints
8. All services have metrics endpoints
9. Circuit breakers configured for external dependencies
10. Rate limiting configured per service
11. Graceful shutdown implemented
12. Documentation complete (this document + code comments)

---

## 11. APPENDIX: POSTMAN COLLECTION ENDPOINT MAPPING

The Postman collection contains 367 unique endpoints across 20 sections. Each endpoint must be mapped to a Go handler. See `postman/Bhukkad-API.postman_collection.json` for the complete list.

### Priority 1 (Must Implement)
- Customer self-service endpoints (addresses, favorites, wallet, membership)
- Delivery operations (active deliveries, earnings, batches)
- Admin operations (zones, promotions banners, reviews moderation)
- Live streaming (SSE endpoints)
- Support chat (attachments, full CRUD)
- Cache management (clear, health, stats)

### Priority 2 (Should Implement)
- Public restaurant browsing (search, filter, nearby)
- Menu bulk operations
- Customer order history
- Social posts (CRUD)
- Recommendations

### Priority 3 (Nice to Have)
- Churn analytics
- Experiment management
- Analytics export (CSV/JSON)
- Customer consents (GDPR)

---

## 12. CONTACT & ESCALATION

- **Tech Lead:** [Name]
- **Backend Team:** [Channel]
- **Slack:** #backend-migration
- **Emergency:** [Phone/Email]

---

**Document Version:** 1.0  
**Next Review:** Upon completion of P1 items  
**Classification:** Internal — Engineering
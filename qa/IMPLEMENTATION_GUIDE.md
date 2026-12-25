# Bhukkad Codebase — Industry Standards Implementation Guide

**Status:** Draft v1.0  
**Scope:** All 10 microservices + platform + gen/go modules  
**Purpose:** Comprehensive gap analysis and implementation roadmap to convert Bhukkad from MVP to industry-standard production food delivery platform

---

## Table of Contents

1. [Executive Summary](#executive-summary)
2. [Architecture & Layering — Gaps & Implementation](#architecture-layering)
3. [Domain Modeling — Gaps & Implementation](#domain-modeling)
4. [API Design — Gaps & Implementation](#api-design)
5. [Authentication & Authorization — Gaps & Implementation](#auth-authorization)
6. [Order Management — Gaps & Implementation](#order-management)
7. [Payment Processing — Gaps & Implementation](#payment-processing)
8. [Delivery & Logistics — Gaps & Implementation](#delivery-logistics)
9. [Catalog / Restaurant Management — Gaps & Implementation](#catalog-restaurant)
10. [Cart / Checkout — Gaps & Implementation](#cart-checkout)
11. [Error Handling — Gaps & Implementation](#error-handling)
12. [Observability — Gaps & Implementation](#observability)
13. [Security — Gaps & Implementation](#security)
14. [Database Design — Gaps & Implementation](#database-design)
15. [Event-Driven Architecture — Gaps & Implementation](#event-driven)
16. [Caching Strategy — Gaps & Implementation](#caching)
17. [Testing — Gaps & Implementation](#testing)
18. [CI/CD & Deployment — Gaps & Implementation](#cicd-deployment)
19. [Code Quality & Maintainability — Gaps & Implementation](#code-quality)
20. [Consolidated Priority Roadmap](#roadmap)
21. [Appendix: File References](#appendix)

---

<a name="executive-summary"></a>
## 1. Executive Summary

The Bhukkad codebase demonstrates solid foundational engineering with several advanced patterns already in place (circuit breakers, bulkheads, idempotency, outbox pattern, SSE event broker, dual UUID/int64 identity mapping). However, it falls short of industry-standard production readiness for a food delivery platform in multiple critical areas.

**Current State:** ~60% production-ready — functional for MVP scale, requiring significant hardening before handling production delivery-app traffic.

**Key Strengths:**
- Clean separation: `cmd/` → `internal/handler/` → `internal/service/` → `internal/domain/` → `internal/repository/`
- Repository interfaces defined
- Circuit breakers, bulkheads, idempotency keys implemented
- Outbox pattern for reliable Kafka publishing
- JWT with JWKS endpoint, refresh token rotation, MFA support
- Prometheus metrics, OpenTelemetry tracing, structured logging
- Multi-level caching (L1 local + L2 Redis)

**Critical Gaps Requiring Immediate Attention:**
1. `float64` for monetary amounts (financial precision risk)
2. No order state machine (invalid state transitions possible)
3. No tenant isolation enforcement (data leakage risk)
4. No distributed lock (cart race conditions)
5. No idempotent Kafka consumers (duplicate processing)
6. No OpenAPI/Swagger spec (frontend integration blocked)
7. No CI pipeline (manual deployment error-prone)

---

<a name="architecture-layering"></a>
## 2. Architecture & Layering — Gaps & Implementation

### Gap 2.1: God Object Service (No Bounded Context Boundaries)

**Explanation:**  
`services/commerce/internal/service/order/order.go` is 1,294 lines and handles orders, carts, coupons, gift cards, group orders, and settlements. This violates the Single Responsibility Principle and makes the codebase unmaintainable as the domain grows.

**Impact:**  
- Changes to cart logic risk breaking order logic
- Difficult to onboard new developers
- Cannot scale team ownership by domain
- High cognitive load for code reviews

**Steps to Fix:**

1. **Create bounded context packages** under `services/commerce/internal/service/`:
   ```
   order/          - Order lifecycle (create, update, cancel, reorder)
   cart/           - Cart management (add, remove, clear, merge)
   coupon/         - Coupon lifecycle (create, validate, apply)
   payment/        - Payment processing (webhook, settlement, refund)
   delivery/       - Delivery assignment, tracking, ETA
   settlement/     - Restaurant settlement calculations
   ```

2. **Extract domain services** from `order.go`:
   - Move cart methods (`AddToCart`, `GetCart`, `ClearCart`, `UpdateCartItem`, `RemoveFromCart`) → `cart/service.go`
   - Move coupon methods (`CreateCoupon`, `ListCoupons`, `GetCoupon`, `UpdateCoupon`, `DeleteCoupon`, `ApplyCoupon`) → `coupon/service.go`
   - Move gift card methods → `giftcard/service.go`
   - Move group order methods → `grouporder/service.go`

3. **Update handlers** to instantiate the correct service:
   ```go
   // Before: handler uses single god service
   type Handler struct { svc *order_service.Service }

   // After: handler uses context-specific services
   type OrderHandler struct { orderSvc *order.Service }
   type CartHandler struct { cartSvc *cart.Service }
   type CouponHandler struct { couponSvc *coupon.Service }
   ```

4. **Create a service registry** to wire dependencies:
   ```go
   type ServiceRegistry struct {
       Order   *order.Service
       Cart    *cart.Service
       Coupon  *coupon.Service
       Payment *payment.Service
   }
   ```

**Files Affected:**
- `services/commerce/internal/service/order/order.go` (split into multiple files)
- `services/commerce/internal/service/cart/service.go` (new)
- `services/commerce/internal/service/coupon/service.go` (new)
- `services/commerce/internal/handler/order/order.go` (updated)
- `services/commerce/internal/handler/cart/*.go` (new)
- `services/commerce/cmd/server/main.go` (wiring)

**Priority:** High  
**Timeline:** Week 3-4 (Phase 2)

---

### Gap 2.2: Platform Package Monolith

**Explanation:**  
The `platform/` package contains 100+ files covering AWS, Kafka, Redis, DB, auth, observability, and more. This creates tight coupling — every service imports the entire platform, increasing binary size and coupling.

**Impact:**  
- Longer compile times
- Unnecessary dependency coupling
- Cannot version platform components independently
- Difficult to replace individual platform components

**Steps to Fix:**

1. **Split platform into independently versioned Go modules:**
   ```
   platform/logger/      → github.com/bhukkad/platform/logger
   platform/metrics/     → github.com/bhukkad/platform/metrics
   platform/tracing/     → github.com/bhukkad/platform/tracing
   platform/auth/        → github.com/bhukkad/platform/auth
   platform/database/    → github.com/bhukkad/platform/database
   platform/cache/       → github.com/bhukkad/platform/cache
   platform/kafka/       → github.com/bhukkad/platform/kafka
   platform/security/    → github.com/bhukkad/platform/security
   ```

2. **Create a platform aggregator module** that re-exports commonly used packages:
   ```go
   // platform/aggregator/go.mod
   module github.com/bhukkad/platform
   require (
       github.com/bhukkad/platform/logger v0.1.0
       github.com/bhukkad/platform/metrics v0.1.0
       ...
   )
   ```

3. **Update service go.mod files** to import only needed platform packages:
   ```go
   // services/commerce/go.mod
   require (
       github.com/bhukkad/platform/logger v0.1.0
       github.com/bhukkad/platform/metrics v0.1.0
       github.com/bhukkad/platform/database v0.1.0
   )
   ```

**Files Affected:**
- `platform/` (restructure into separate modules)
- `services/*/go.mod` (update imports)
- `go.work` (update workspace modules)

**Priority:** Medium  
**Timeline:** Week 7-8 (Phase 4)

---

<a name="domain-modeling"></a>
## 3. Domain Modeling — Gaps & Implementation

### Gap 3.1: Float64 for Monetary Amounts

**Explanation:**  
All currency fields in `services/commerce/internal/domain/order/order.go` use `float64`:
- `TotalAmount`, `Subtotal`, `DeliveryFee`, `TaxAmount`, `DiscountAmount`, `TipAmount`, `WalletAmountUsed`, `UnitPrice`

**Impact:**  
- **Critical:** Floating-point rounding errors cause financial discrepancies
- Example: `19.99 + 2.99` may result in `22.980000000000004` instead of `22.98`
- Cents/paisa lost in tax, delivery fee, and discount calculations
- Financial audits will fail

**Steps to Fix:**

1. **Add shopspring/decimal dependency:**
   ```bash
   cd services/commerce && go get github.com/shopspring/decimal
   ```

2. **Change all money fields to `decimal.Decimal`:**
   ```go
   // Before (services/commerce/internal/domain/order/order.go)
   type Order struct {
       TotalAmount   float64 `json:"total_amount" db:"total_amount"`
       Subtotal      float64 `json:"subtotal" db:"subtotal"`
       DeliveryFee   float64 `json:"delivery_fee" db:"delivery_fee"`
       TaxAmount     float64 `json:"tax_amount" db:"tax_amount"`
       DiscountAmount float64 `json:"discount_amount" db:"discount_amount"`
       TipAmount     float64 `json:"tip_amount" db:"tip_amount"`
       WalletAmountUsed float64 `json:"wallet_amount_used" db:"wallet_amount_used"`
   }
   
   type OrderItem struct {
       UnitPrice      float64 `json:"unit_price" db:"unit_price"`
       AdditionalPrice float64 `json:"additional_price" db:"additional_price"`
   }

   // After
   import "github.com/shopspring/decimal"

   type Order struct {
       TotalAmount   decimal.Decimal `json:"total_amount" db:"total_amount"`
       Subtotal      decimal.Decimal `json:"subtotal" db:"subtotal"`
       DeliveryFee   decimal.Decimal `json:"delivery_fee" db:"delivery_fee"`
       TaxAmount     decimal.Decimal `json:"tax_amount" db:"tax_amount"`
       DiscountAmount decimal.Decimal `json:"discount_amount" db:"discount_amount"`
       TipAmount     decimal.Decimal `json:"tip_amount" db:"tip_amount"`
       WalletAmountUsed decimal.Decimal `json:"wallet_amount_used" db:"wallet_amount_used"`
   }

   type OrderItem struct {
       UnitPrice      decimal.Decimal `json:"unit_price" db:"unit_price"`
       AdditionalPrice decimal.Decimal `json:"additional_price" db:"additional_price"`
   }
   ```

3. **Update all money calculations to use decimal operations:**
   ```go
   // Before
   subtotal += item.UnitPrice * float64(item.Quantity)
   taxAmount := subtotal * 0.18
   totalAmount := subtotal + deliveryFee + taxAmount - discountAmount

   // After
   var subtotal decimal.Decimal
   for _, item := range req.Items {
       subtotal = subtotal.Add(item.UnitPrice.Mul(decimal.NewFromInt(int64(item.Quantity))))
   }
   taxAmount := subtotal.Mul(decimal.NewFromFloat(0.18))
   totalAmount := subtotal.Add(deliveryFee).Add(taxAmount).Sub(discountAmount).Sub(req.WalletAmountUsed).Add(req.TipAmount)
   ```

4. **Update database schema to use `NUMERIC` instead of `REAL`/`DOUBLE PRECISION`:**
   ```sql
   ALTER TABLE orders ALTER COLUMN total_amount TYPE NUMERIC(12, 2);
   ALTER TABLE orders ALTER COLUMN subtotal TYPE NUMERIC(12, 2);
   ALTER TABLE orders ALTER COLUMN delivery_fee TYPE NUMERIC(12, 2);
   ALTER TABLE orders ALTER COLUMN tax_amount TYPE NUMERIC(12, 2);
   ALTER TABLE orders ALTER COLUMN discount_amount TYPE NUMERIC(12, 2);
   ALTER TABLE order_items ALTER COLUMN unit_price TYPE NUMERIC(10, 2);
   ```

5. **Update all service methods that perform money math** (order.go, payment.go, wallet_service.go, settlement_service.go)

**Files Affected:**
- `services/commerce/internal/domain/order/order.go`
- `services/commerce/internal/service/order/order.go`
- `services/commerce/internal/service/payment/wallet_service.go`
- `services/commerce/internal/service/payment/settlement_service.go`
- `services/commerce/internal/dto/order/order.go`
- `services/commerce/internal/dto/payment/payment.go`
- Database migration files for all services

**Priority:** Critical  
**Timeline:** Week 1-2 (Phase 1)

---

### Gap 3.2: No Domain Events

**Explanation:**  
State changes mutate state directly without publishing domain events. There is no audit trail of *why* state changed, and read models cannot be rebuilt from events.

**Impact:**  
- No audit trail for compliance
- Cannot implement event sourcing for order history
- Read models must query write database directly (coupling)
- Cannot implement CQRS properly

**Steps to Fix:**

1. **Create domain event base types:**
   ```go
   // services/commerce/internal/domain/events/events.go
   package events

   import "time"

   type DomainEvent interface {
       GetEventID() string
       GetEventType() string
       GetAggregateID() string
       GetOccurredAt() time.Time
       GetPayload() interface{}
   }

   type BaseEvent struct {
       EventID     string    `json:"event_id"`
       EventType   string    `json:"event_type"`
       AggregateID string    `json:"aggregate_id"`
       OccurredAt  time.Time `json:"occurred_at"`
       Version     int       `json:"version"`
   }

   func (e BaseEvent) GetEventID() string { return e.EventID }
   func (e BaseEvent) GetEventType() string { return e.EventType }
   func (e BaseEvent) GetAggregateID() string { return e.AggregateID }
   func (e BaseEvent) GetOccurredAt() time.Time { return e.OccurredAt }
   func (e BaseEvent) GetPayload() interface{} { return nil }
   ```

2. **Define order domain events:**
   ```go
   type OrderCreatedEvent struct {
       BaseEvent
       OrderID        int64   `json:"order_id"`
       CustomerID     int64   `json:"customer_id"`
       RestaurantID   int64   `json:"restaurant_id"`
       TotalAmount    string  `json:"total_amount"` // string to preserve decimal precision
       OrderNumber    string  `json:"order_number"`
   }

   type OrderConfirmedEvent struct {
       BaseEvent
       OrderID       int64 `json:"order_id"`
       ConfirmedAt   time.Time `json:"confirmed_at"`
   }

   type OrderDispatchedEvent struct {
       BaseEvent
       OrderID      int64 `json:"order_id"`
       RiderID      int64 `json:"rider_id"`
   }

   type OrderDeliveredEvent struct {
       BaseEvent
       OrderID     int64 `json:"order_id"`
       DeliveredAt time.Time `json:"delivered_at"`
   }

   type OrderCancelledEvent struct {
       BaseEvent
       OrderID       int64  `json:"order_id"`
       Reason        string `json:"reason"`
       CancelledBy   string `json:"cancelled_by"`
       RefundAmount  string `json:"refund_amount"`
   }
   ```

3. **Modify order service to publish events on state changes:**
   ```go
   // In CreateOrder, after successful creation:
   func (s *Service) CreateOrder(ctx context.Context, req *order_domain.OrderCreateRequest) (*order_domain.OrderResponse, error) {
       // ... existing validation and creation ...
       
       createdOrder, err := s.repo.CreateOrderWithItems(ctx, o, items, ...)
       if err != nil {
           return nil, err
       }

       // Publish domain event
       event := events.OrderCreatedEvent{
           BaseEvent: events.BaseEvent{
               EventID:     uuid.New().String(),
               EventType:   "OrderCreated",
               AggregateID: fmt.Sprintf("order:%d", createdOrder.ID),
               OccurredAt:  time.Now(),
               Version:     1,
           },
           OrderID:      createdOrder.ID,
           CustomerID:   req.CustomerID,
           RestaurantID: req.RestaurantID,
           TotalAmount:  totalAmount.String(),
           OrderNumber:  orderNumber,
       }
       s.eventPublisher.Publish(ctx, event)

       // ... rest of method ...
   }
   ```

4. **Create event store table:**
   ```sql
   CREATE TABLE IF NOT EXISTS event_store (
       id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
       aggregate_type VARCHAR(50) NOT NULL,
       aggregate_id VARCHAR(100) NOT NULL,
       event_type VARCHAR(100) NOT NULL,
       event_version INT NOT NULL DEFAULT 1,
       payload JSONB NOT NULL,
       metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
       occurred_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
       created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
   );
   CREATE INDEX idx_event_store_aggregate ON event_store(aggregate_type, aggregate_id);
   CREATE INDEX idx_event_store_occurred_at ON event_store(occurred_at);
   ```

**Files Affected:**
- `services/commerce/internal/domain/events/events.go` (new)
- `services/commerce/internal/service/order/order.go` (add event publishing)
- `services/commerce/internal/outbox/outbox.go` (extend for domain events)
- Database migration for event_store table

**Priority:** Medium  
**Timeline:** Week 3-4 (Phase 2)

---

### Gap 3.3: No Aggregate Root Enforcement

**Explanation:**  
`Order` and `OrderItem` can be modified independently via repository methods like `UpdateOrder`, `UpdateOrderStatus`. There is no enforcement that all modifications go through the `Order` aggregate root.

**Impact:**  
- Inconsistent state possible (order marked DELIVERED but items not updated)
- Business invariants can be violated
- Difficult to reason about state consistency

**Steps to Fix:**

1. **Make Order the aggregate root:**
   ```go
   // services/commerce/internal/domain/order/order.go
   type Order struct {
       // ... existing fields ...
       items []*OrderItem
       version int
       events []DomainEvent
   }

   // All modifications go through Order methods
   func (o *Order) Confirm() error {
       if o.Status != OrderStatusCreated {
           return fmt.Errorf("cannot confirm order in status: %s", o.Status)
       }
       o.Status = OrderStatusConfirmed
       o.UpdatedAt = time.Now()
       o.version++
       o.events = append(o.events, events.OrderConfirmedEvent{...})
       return nil
   }

   func (o *Order) Dispatch(riderID int64) error {
       if o.Status != OrderStatusReady {
           return fmt.Errorf("cannot dispatch order in status: %s", o.Status)
       }
       o.Status = OrderStatusPickedUp
       o.UpdatedAt = time.Now()
       o.version++
       o.events = append(o.events, events.OrderDispatchedEvent{...})
       return nil
   }

   func (o *Order) AddItem(item *OrderItem) error {
       if o.Status != OrderStatusCreated {
           return fmt.Errorf("cannot add items to order in status: %s", o.Status)
       }
       o.items = append(o.items, item)
       o.recalculateTotals()
       return nil
   }
   ```

2. **Update repository to save aggregate as a unit:**
   ```go
   // Before: repository.UpdateOrder(order) updates individual fields
   // After: repository.SaveAggregate(order) saves order + all items + events in one transaction
   func (r *Repository) SaveAggregate(ctx context.Context, order *Order) error {
       return r.db.Transaction(ctx, func(ctx context.Context, tx pgx.Tx) error {
           // Save order
           // Save all items
           // Save all domain events to event_store
           // Increment version
           return nil
       })
   }
   ```

3. **Remove direct field setters** — all modifications must go through aggregate methods

**Files Affected:**
- `services/commerce/internal/domain/order/order.go`
- `services/commerce/internal/repository/order/order_repository.go`
- `services/commerce/internal/service/order/order.go`

**Priority:** Medium  
**Timeline:** Week 3-4 (Phase 2)

---

<a name="api-design"></a>
## 4. API Design — Gaps & Implementation

### Gap 4.1: Inconsistent API Naming

**Explanation:**  
Handlers use camelCase (`customerId`), domain uses snake_case (`customer_id`), DB uses snake_case. This causes confusion for frontend teams and requires constant context switching.

**Impact:**  
- Frontend developers must constantly convert between naming conventions
- API documentation is inconsistent
- Higher integration error rate

**Steps to Fix:**

1. **Adopt OpenAPI spec as single source of truth** — define all endpoints with camelCase JSON
2. **Use `oapi-codegen` to generate server stubs** — ensures consistency
3. **Standardize JSON tagging across all DTOs:**
   ```go
   // All request/response DTOs use camelCase JSON tags
   type CreateOrderRequest struct {
       CustomerID          int64              `json:"customerId" validate:"required"`
       RestaurantID        int64              `json:"restaurantId"`
       RestaurantUUID      string             `json:"restaurantUuid"`
       Items               []OrderItemRequest `json:"items" validate:"required,min=1"`
       IdempotencyKey      string             `json:"idempotencyKey"`
   }
   ```

4. **Add JSON tag linter rule** — enforce camelCase in CI

**Files Affected:**
- All DTO files across all services
- `services/*/internal/dto/` (create/update)
- `services/*/internal/handler/` (update)

**Priority:** Medium  
**Timeline:** Week 1-2 (Phase 1)

---

### Gap 4.2: No OpenAPI/Swagger Spec

**Explanation:**  
`platform/openapi/openapi.go` exists but no actual OpenAPI spec file (`openapi.yaml`/`openapi.json`).

**Impact:**  
- Frontend/mobile teams cannot generate API clients
- No contract testing possible
- API documentation is manual and outdated

**Steps to Fix:**

1. **Create OpenAPI 3.0 spec:**
   ```yaml
   # openapi.yaml
   openapi: 3.0.3
   info:
     title: Bhukkad API
     version: 1.0.0
   servers:
     - url: https://api.bhukkad.com/v1
   paths:
     /orders:
       post:
         summary: Create a new order
         operationId: createOrder
         requestBody:
           required: true
           content:
             application/json:
               schema:
                 $ref: '#/components/schemas/CreateOrderRequest'
         responses:
           '201':
             description: Order created
             content:
               application/json:
                 schema:
                   $ref: '#/components/schemas/OrderResponse'
           '400':
             $ref: '#/components/responses/ErrorResponse'
   components:
     schemas:
       CreateOrderRequest:
         type: object
         required:
           - customerId
           - items
         properties:
           customerId:
             type: integer
           items:
             type: array
             items:
               $ref: '#/components/schemas/OrderItemRequest'
   ```

2. **Generate server stubs with oapi-codegen:**
   ```bash
   oapi-codegen --config oapi-codegen.yaml openapi.yaml
   ```

3. **Add contract testing** — verify implementation matches spec

**Files Affected:**
- `openapi.yaml` (new)
- `services/*/internal/handler/` (update to match generated stubs)

**Priority:** High  
**Timeline:** Week 1-2 (Phase 1)

---

<a name="auth-authorization"></a>
## 5. Authentication & Authorization — Gaps & Implementation

### Gap 5.1: No Fine-Grained Permissions

**Explanation:**  
RBAC exists (`admin/internal/service/rbac.go`) but no resource-level permissions (e.g., `restaurant:owner:update_menu`, `orders:read:own`).

**Impact:**  
- Cannot implement least-privilege for restaurant owners, riders, admins
- All-or-nothing access control

**Steps to Fix:**

1. **Define permission model:**
   ```go
   // platform/authz/permission.go
   package authz

   type Permission string

   const (
       // Order permissions
       PermOrderRead      Permission = "orders:read"
       PermOrderReadOwn   Permission = "orders:read:own"
       PermOrderWrite     Permission = "orders:write"
       PermOrderCancel    Permission = "orders:cancel"
       
       // Restaurant permissions
       PermRestaurantRead Permission = "restaurants:read"
       PermRestaurantUpdateOwn Permission = "restaurants:update:own"
       PermMenuUpdate     Permission = "restaurants:update:menu"
       
       // Rider permissions
       PermOrderAccept    Permission = "orders:accept"
       PermOrderDeliver   Permission = "orders:deliver"
       PermRiderOnline    Permission = "riders:online"
   )

   type Role struct {
       ID          string
       Name        string
       Permissions []Permission
   }
   ```

2. **Create permission check middleware:**
   ```go
   // platform/authz/middleware.go
   func RequirePermission(permission authz.Permission) fiber.Handler {
       return func(c *fiber.Ctx) error {
           user := c.Locals("user").(*auth.User)
           if !user.HasPermission(permission) {
               return c.Status(fiber.StatusForbidden).JSON(errorResponse("insufficient permissions"))
           }
           return c.Next()
       }
   }
   ```

3. **Apply middleware to routes:**
   ```go
   router.Patch("/orders/:id/status", auth.RequireAuth(), authz.RequirePermission(authz.PermOrderUpdate), handler.UpdateOrderStatus)
   ```

**Files Affected:**
- `platform/authz/permission.go` (new)
- `platform/authz/middleware.go` (extend)
- `services/*/internal/handler/` (add permission checks)

**Priority:** High  
**Timeline:** Week 1-2 (Phase 1)

---

### Gap 5.2: No Tenant Isolation Enforcement

**Explanation:**  
Multi-tenancy exists (`tenant` service) but no middleware enforces `tenant_id` on every query. Data leakage between restaurants/customers is possible.

**Impact:**  
- **Critical:** Customer A could potentially access Customer B's data
- Restaurant A could access Restaurant B's orders
- Regulatory compliance violation (GDPR, etc.)

**Steps to Fix:**

1. **Create tenant-aware repository base:**
   ```go
   // platform/database/tenant_repository.go
   type TenantRepository struct {
       db      *pgxpool.Pool
       tenantID int64
   }

   func (r *TenantRepository) Query(ctx context.Context, query string, args ...interface{}) (pgx.Rows, error) {
       // Automatically prepend tenant_id filter
       query = r.injectTenantFilter(query)
       args = append([]interface{}{r.tenantID}, args...)
       return r.db.Query(ctx, query, args...)
   }

   func (r *TenantRepository) injectTenantFilter(query string) string {
       // For SELECT: add "AND tenant_id = $1" before WHERE or append WHERE
       // For INSERT: add tenant_id column
       // For UPDATE/DELETE: add AND tenant_id = $N
   }
   ```

2. **Create tenant context middleware:**
   ```go
   // platform/middleware/tenant.go
   func TenantContext() fiber.Handler {
       return func(c *fiber.Ctx) error {
           tenantID := c.Get("X-Tenant-ID")
           if tenantID == "" {
               // Extract from JWT claims
               claims := c.Locals("jwt_claims").(*jwt.MapClaims)
               tenantID = claims["tenant_id"].(string)
           }
           c.Locals("tenant_id", tenantID)
           return c.Next()
       }
   }
   ```

3. **Apply to all repository queries** — every service repository must accept tenantID and scope queries

**Files Affected:**
- `platform/database/tenant_repository.go` (new)
- `platform/middleware/tenant.go` (new)
- `services/*/internal/repository/*.go` (update all repositories)

**Priority:** Critical  
**Timeline:** Week 1-2 (Phase 1)

---

<a name="order-management"></a>
## 6. Order Management — Gaps & Implementation

### Gap 6.1: No Order State Machine

**Explanation:**  
Order status transitions are validated ad-hoc (`CanCancel()` only checks 2 states). Invalid transitions are possible (CREATED → DELIVERED without CONFIRMED/PREPARING).

**Impact:**  
- **High:** Business process violations
- Orders can skip required states
- Kitchen/rider coordination breaks down
- Customer confusion about order status

**Steps to Fix:**

1. **Define state machine with allowed transitions:**
   ```go
   // services/commerce/internal/domain/order/state_machine.go
   package order

   type StateMachine struct {
       transitions map[OrderStatus][]OrderStatus
   }

   func NewStateMachine() *StateMachine {
       return &StateMachine{
           transitions: map[OrderStatus][]OrderStatus{
               OrderStatusCreated:    {OrderStatusConfirmed, OrderStatusCancelled, OrderStatusScheduled},
               OrderStatusConfirmed:  {OrderStatusPreparing, OrderStatusCancelled},
               OrderStatusPreparing:  {OrderStatusReady, OrderStatusCancelled},
               OrderStatusReady:      {OrderStatusPickedUp, OrderStatusCancelled},
               OrderStatusPickedUp:   {OrderStatusDelivered, OrderStatusCancelled},
               OrderStatusDelivered:  {OrderStatusRefunded},
               OrderStatusCancelled:  {},
               OrderStatusRefunded:   {},
               OrderStatusScheduled:  {OrderStatusCreated, OrderStatusCancelled},
           },
       }
   }

   func (sm *StateMachine) CanTransition(from, to OrderStatus) error {
       allowed, exists := sm.transitions[from]
       if !exists {
           return fmt.Errorf("invalid order status: %s", from)
       }
       for _, allowedStatus := range allowed {
           if allowedStatus == to {
               return nil
           }
       }
       return fmt.Errorf("invalid transition from %s to %s", from, to)
   }

   func (sm *StateMachine) ValidateTransition(order *Order, newStatus OrderStatus) error {
       return sm.CanTransition(order.Status, newStatus)
   }
   ```

2. **Enforce transitions in all status change methods:**
   ```go
   func (s *Service) UpdateOrderStatus(ctx context.Context, id int64, status order_domain.OrderStatus) error {
       existing, err := s.repo.GetOrderByID(ctx, id)
       if err != nil {
           return err
       }
       
       // Validate state transition
       if err := s.stateMachine.ValidateTransition(existing, status); err != nil {
           return fmt.Errorf("invalid state transition: %w", err)
       }
       
       // ... existing logic ...
   }
   ```

3. **Store transition history** — record who changed status and when

**Files Affected:**
- `services/commerce/internal/domain/order/state_machine.go` (new)
- `services/commerce/internal/service/order/order.go` (add state machine validation)
- `services/commerce/internal/handler/order/order.go` (update status endpoint)

**Priority:** High  
**Timeline:** Week 1-2 (Phase 1)

---

### Gap 6.2: No Scheduled Order Processor

**Explanation:**  
`SCHEDULED` status exists but no background job to process scheduled orders at their scheduled time.

**Impact:**  
- Scheduled orders never auto-convert to active orders
- Customers cannot schedule future deliveries
- Feature is non-functional

**Steps to Fix:**

1. **Create scheduled order processor:**
   ```go
   // services/commerce/internal/service/scheduled_order/processor.go
   package scheduledorder

   type Processor struct {
       repo    order_repo.RepositoryInterface
       orderSvc *order.Service
       ticker  *time.Ticker
   }

   func NewProcessor(repo order_repo.RepositoryInterface, orderSvc *order.Service) *Processor {
       return &Processor{repo: repo, orderSvc: orderSvc}
   }

   func (p *Processor) Start(ctx context.Context) {
       p.ticker = time.NewTicker(30 * time.Second)
       go p.run(ctx)
   }

   func (p *Processor) run(ctx context.Context) {
       for {
           select {
           case <-ctx.Done():
               p.ticker.Stop()
               return
           case <-p.ticker.C:
               p.processScheduledOrders(ctx)
           }
       }
   }

   func (p *Processor) processScheduledOrders(ctx context.Context) {
       now := time.Now()
       orders, err := p.repo.GetScheduledOrdersDue(ctx, now)
       if err != nil {
           log.Error().Err(err).Msg("failed to fetch scheduled orders")
           return
       }
       
       for _, order := range orders {
           if err := p.orderSvc.ActivateScheduledOrder(ctx, order.ID); err != nil {
               log.Error().Err(err).Int64("order_id", order.ID).Msg("failed to activate scheduled order")
           }
       }
   }
   ```

2. **Register processor in service startup:**
   ```go
   // services/commerce/cmd/server/main.go
   scheduledProcessor := scheduledorder.NewProcessor(repo, orderService)
   go scheduledProcessor.Start(ctx)
   ```

**Files Affected:**
- `services/commerce/internal/service/scheduled_order/processor.go` (new)
- `services/commerce/cmd/server/main.go` (wire processor)
- Database: add `scheduled_at` index on orders table

**Priority:** High  
**Timeline:** Week 5-6 (Phase 3)

---

### Gap 6.3: No Delivery Agent Assignment Service

**Explanation:**  
`OrderDeliveryProof` has `AgentID` but no assignment service. Rider/dispatch logic cannot be implemented.

**Impact:**  
- **Critical:** Delivery operations cannot function automatically
- Manual rider assignment required
- No delivery tracking for customers

**Steps to Fix:**

1. **Create dispatch service:**
   ```go
   // services/commerce/internal/service/dispatch/dispatch.go
   package dispatch

   type Dispatcher struct {
       riderRepo    rider_repo.RepositoryInterface
       orderRepo    order_repo.RepositoryInterface
       geoService   GeoService
       kafka        kafka.ProducerInterface
   }

   func (d *Dispatcher) AssignOrder(ctx context.Context, orderID int64) error {
       order, err := d.orderRepo.GetOrderByID(ctx, orderID)
       if err != nil {
           return err
       }
       
       // Get restaurant location
       restaurant, err := d.riderRepo.GetRestaurantLocation(ctx, order.RestaurantID)
       if err != nil {
           return err
       }
       
       // Find available riders within 5km
       riders, err := d.riderRepo.GetAvailableRiders(ctx, restaurant.Location, 5*km)
       if err != nil {
           return err
       }
       
       // Score riders by proximity, rating, current load
       bestRider := d.selectBestRider(riders, order)
       
       // Assign order to rider
       if err := d.orderRepo.AssignRider(ctx, orderID, bestRider.ID); err != nil {
           return err
       }
       
       // Notify rider via Kafka/SSE
       event := events.OrderAssignedEvent{
           OrderID:  orderID,
           RiderID:  bestRider.ID,
           RestaurantLocation: restaurant.Location,
           CustomerLocation: order.DeliveryLocation,
       }
       d.kafka.Write(ctx, "order-assigned", event)
       
       return nil
   }
   ```

2. **Create rider availability tracking:**
   ```go
   type RiderStatus string
   const (
       RiderOnline    RiderStatus = "ONLINE"
       RiderOffline   RiderStatus = "OFFLINE"
       RiderBusy      RiderStatus = "BUSY"
       RiderOnBreak   RiderStatus = "ON_BREAK"
   )
   
   type Rider struct {
       ID             int64
       Status         RiderStatus
       CurrentLocation *GeoPoint
       CurrentOrders  int
       MaxConcurrent  int
       Rating         float64
       VehicleType    string
   }
   ```

**Files Affected:**
- `services/commerce/internal/service/dispatch/dispatch.go` (new)
- `services/commerce/internal/service/rider/rider.go` (new)
- `services/engagement/internal/service/live/rider_live.go` (extend)
- Database: riders table, rider_locations table

**Priority:** Critical  
**Timeline:** Week 5-6 (Phase 3)

---

### Gap 6.4: No Order Modification Window

**Explanation:**  
No logic to prevent modifications after restaurant confirms order. Customers can modify orders after kitchen started preparing.

**Impact:**  
- **High:** Kitchen waste, customer confusion, operational issues
- Orders modified after food preparation started

**Steps to Fix:**

1. **Add modification window to order:**
   ```go
   type Order struct {
       // ... existing fields ...
       ModifiableUntil *time.Time `json:"modifiable_until,omitempty" db:"modifiable_until"`
   }
   ```

2. **Set modification window at order creation:**
   ```go
   // Restaurant sets cutoff time (e.g., 5 minutes after confirmation)
   modifiableUntil := confirmedAt.Add(5 * time.Minute)
   ```

3. **Enforce modification window in update endpoints:**
   ```go
   func (h *Handler) UpdateOrder(c *fiber.Ctx) error {
       orderID := c.Params("id")
       order, err := h.svc.GetOrder(ctx, orderID)
       if err != nil {
           return err
       }
       
       if order.ModifiableUntil != nil && time.Now().After(*order.ModifiableUntil) {
           return c.Status(fiber.StatusForbidden).JSON(errorResponse("order cannot be modified after confirmation"))
       }
       
       // ... proceed with update ...
   }
   ```

**Files Affected:**
- `services/commerce/internal/domain/order/order.go`
- `services/commerce/internal/service/order/order.go`
- `services/commerce/internal/handler/order/order.go`
- Database migration

**Priority:** High  
**Timeline:** Week 5-6 (Phase 3)

---

<a name="payment-processing"></a>
## 7. Payment Processing — Gaps & Implementation

### Gap 7.1: No PCI DSS Consideration

**Explanation:**  
Card data handling not reviewed. Storing/processing card data requires PCI DSS compliance.

**Impact:**  
- **Critical:** Legal liability for data breaches
- Cannot process credit card payments legally
- Fines and penalties for non-compliance

**Steps to Fix:**

1. **Never store raw card data:**
   ```go
   // Remove all card number, CVV, expiry fields from database
   // Use payment provider tokens instead
   type Payment struct {
       ID            int64      `json:"id"`
       OrderID       int64      `json:"order_id"`
       CustomerID    int64      `json:"customer_id"`
       Amount        decimal.Decimal `json:"amount"`
       Currency      string     `json:"currency"`
       Method        string     `json:"method"` // "upi", "wallet", "card", "cod"
       Provider      string     `json:"provider"` // "razorpay", "stripe", "phonepe"
       ProviderPaymentID string   `json:"provider_payment_id"` // Provider's transaction ID
       Status        string     `json:"status"`
       Token         string     `json:"-"` // Payment provider token (never log)
       ...
   }
   ```

2. **Integrate with payment provider (Razorpay/Stripe):**
   ```go
   // services/commerce/internal/service/payment/provider.go
   type PaymentProvider interface {
       CreateOrder(amount decimal.Decimal, currency string) (*ProviderOrder, error)
       VerifyPayment(paymentID string, signature string) (*PaymentVerification, error)
       Refund(paymentID string, amount decimal.Decimal) (*RefundResult, error)
   }
   
   type RazorpayProvider struct {
       keyID     string
       keySecret string
       httpClient *http.Client
   }
   
   func (p *RazorpayProvider) CreateOrder(amount decimal.Decimal, currency string) (*ProviderOrder, error) {
       // Call Razorpay API to create order
       // Return provider order ID
   }
   ```

3. **Add PCI compliance documentation:**
   - SAQ-A eligibility (outsourced card processing)
   - Quarterly vulnerability scans
   - Annual penetration testing

**Files Affected:**
- `services/commerce/internal/domain/order/order.go` (remove card fields)
- `services/commerce/internal/service/payment/payment.go` (new provider integration)
- `services/commerce/internal/service/payment/webhook_service.go` (verify webhooks)
- Database migration (remove card columns, add provider columns)

**Priority:** Critical  
**Timeline:** Week 1-2 (Phase 1)

---

### Gap 7.2: No Idempotency on Payment Webhooks

**Explanation:**  
Webhook service exists but no idempotency key handling. Duplicate webhook processing causes double charges.

**Impact:**  
- **Critical:** Customers charged multiple times for same payment
- Revenue leakage and customer disputes

**Steps to Fix:**

1. **Create webhook idempotency table:**
   ```sql
   CREATE TABLE IF NOT EXISTS webhook_idempotency (
       id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
       provider VARCHAR(50) NOT NULL,
       event_id VARCHAR(255) NOT NULL UNIQUE,
       event_type VARCHAR(100) NOT NULL,
       processed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
       response_status INT NOT NULL,
       response_body TEXT,
       created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
   );
   CREATE INDEX idx_webhook_idempotency_provider_event ON webhook_idempotency(provider, event_id);
   ```

2. **Implement idempotency check in webhook handler:**
   ```go
   // services/commerce/internal/service/payment/webhook_service.go
   func (s *Service) HandleWebhook(ctx context.Context, provider string, eventID string, eventType string, payload []byte) error {
       // Check if already processed
       exists, err := s.repo.WebhookEventExists(ctx, provider, eventID)
       if err != nil {
           return err
       }
       if exists {
           log.Info().Str("provider", provider).Str("event_id", eventID).Msg("webhook already processed, skipping")
           return nil // Already processed, return success
       }
       
       // Process the event
       err = s.processPaymentEvent(ctx, eventType, payload)
       if err != nil {
           return err
       }
       
       // Record as processed
       return s.repo.RecordWebhookEvent(ctx, provider, eventID, eventType, 200, "ok")
   }
   ```

**Files Affected:**
- `services/commerce/internal/service/payment/webhook_service.go`
- `services/commerce/internal/repository/order/payment_repository.go`
- Database migration

**Priority:** Critical  
**Timeline:** Week 1-2 (Phase 1)

---

<a name="delivery-logistics"></a>
## 8. Delivery & Logistics — Gaps & Implementation

### Gap 8.1: No Dispatch/Assignment Algorithm

**Explanation:**  
No logic to assign orders to riders. Delivery operations cannot function automatically.

**Impact:**  
- **Critical:** Manual rider assignment required
- No delivery tracking for customers
- Cannot scale delivery operations

**Steps to Fix:**

1. **Create dispatch service:**
   ```go
   // services/commerce/internal/service/dispatch/service.go
   package dispatch
   
   type Service struct {
       riderRepo    rider_repo.RepositoryInterface
       orderRepo    order_repo.RepositoryInterface
       geoService   GeoService
       kafka        kafka.ProducerInterface
   }
   
   func (s *Service) AssignOrder(ctx context.Context, orderID int64) (*AssignmentResult, error) {
       order, err := s.orderRepo.GetOrderByID(ctx, orderID)
       if err != nil {
           return nil, err
       }
       
       // Get restaurant location
       restaurant, err := s.riderRepo.GetRestaurantLocation(ctx, order.RestaurantID)
       if err != nil {
           return nil, err
       }
       
       // Find available riders within 5km
       riders, err := s.riderRepo.GetAvailableRiders(ctx, restaurant.Location, 5*km)
       if err != nil {
           return nil, err
       }
       
       if len(riders) == 0 {
           return nil, fmt.Errorf("no available riders")
       }
       
       // Score riders by proximity, rating, current load
       bestRider := s.selectBestRider(riders, order)
       
       // Assign order to rider
       if err := s.orderRepo.AssignRider(ctx, orderID, bestRider.ID); err != nil {
           return nil, err
       }
       
       // Notify rider
       event := events.OrderAssignedEvent{...}
       s.kafka.Write(ctx, "order-assigned", event)
       
       return &AssignmentResult{
           RiderID:   bestRider.ID,
           RiderName: bestRider.Name,
           RiderPhone: bestRider.Phone,
           EstimatedArrival: s.geoService.CalculateETA(restaurant.Location, bestRider.CurrentLocation),
       }, nil
   }
   
   func (s *Service) selectBestRider(riders []Rider, order *order_domain.Order) *Rider {
       // Score: proximity (40%), rating (30%), current load (20%), acceptance rate (10%)
       var best *Rider
       var bestScore float64
       for _, rider := range riders {
           score := s.calculateRiderScore(rider, order)
           if best == nil || score > bestScore {
               best = &rider
               bestScore = score
           }
       }
       return best
   }
   ```

2. **Create rider location tracking:**
   ```go
   // services/engagement/internal/service/live/rider_live.go (extend)
   type RiderLocationUpdate struct {
       RiderID    int64     `json:"rider_id"`
       Latitude   float64   `json:"latitude"`
       Longitude  float64   `json:"longitude"`
       Accuracy   float64   `json:"accuracy"`
       Timestamp  time.Time `json:"timestamp"`
       Status     string    `json:"status"` // ONLINE, OFFLINE, BUSY, ON_BREAK
   }
   ```

**Files Affected:**
- `services/commerce/internal/service/dispatch/service.go` (new)
- `services/commerce/internal/service/rider/service.go` (new)
- `services/engagement/internal/service/live/rider_live.go` (extend)
- Database: riders table, rider_locations table

**Priority:** Critical  
**Timeline:** Week 5-6 (Phase 3)

---

### Gap 8.2: No Route Optimization / Real-time ETA

**Explanation:**  
`CalculateETA` returns hardcoded 30 minutes. No integration with mapping APIs for traffic-aware ETA.

**Impact:**  
- **Medium:** Inaccurate delivery ETAs
- Customer dissatisfaction
- Cannot optimize delivery routes

**Steps to Fix:**

1. **Create ETA service with map integration:**
   ```go
   // services/commerce/internal/service/eta/service.go
   package eta
   
   type Service struct {
       mapsClient MapsClient
       trafficCache *cache.MultiLevelCache
   }
   
   type MapsClient interface {
       CalculateRoute(origin, destination GeoPoint, waypoints []GeoPoint) (*Route, error)
   }
   
   func (s *Service) CalculateETA(ctx context.Context, restaurant GeoPoint, customer GeoPoint, rider GeoPoint) (*ETA, error) {
       // Check cache first
       cacheKey := fmt.Sprintf("eta:%f:%f:%f:%f:%f:%f", restaurant.Lat, restaurant.Lng, rider.Lat, rider.Lng, customer.Lat, customer.Lng)
       if cached, found := s.trafficCache.Get(ctx, cacheKey); found {
           return cached.(*ETA), nil
       }
       
       // Calculate restaurant → customer route
       route, err := s.mapsClient.CalculateRoute(restaurant, customer, []GeoPoint{rider})
       if err != nil {
           return nil, err
       }
       
       eta := &ETA{
           RestaurantID: 0,
           CustomerID:   0,
           ETAMinutes:   int(route.Duration.Minutes()),
           ConfidenceLow:  int(route.Duration.Minutes() * 0.8),
           ConfidenceHigh: int(route.Duration.Minutes() * 1.2),
           TrafficFactor:  route.TrafficFactor,
           Distance:       route.Distance,
           CalculatedAt:   time.Now(),
       }
       
       // Cache for 5 minutes
       s.trafficCache.Set(ctx, cacheKey, eta, 5*time.Minute)
       
       return eta, nil
   }
   ```

2. **Integrate with Google Maps/Mapbox API**

**Files Affected:**
- `services/commerce/internal/service/eta/service.go` (new)
- `services/commerce/internal/domain/order/order.go` (add ETA fields)
- Database: order_eta_snapshots table (already exists)

**Priority:** Medium  
**Timeline:** Week 5-6 (Phase 3)

---

### Gap 8.3: No Geofencing

**Explanation:**  
No delivery area validation. Orders can be accepted outside delivery range.

**Impact:**  
- **Medium:** Orders accepted that cannot be delivered
- Wasted driver time and fuel
- Customer dissatisfaction

**Steps to Fix:**

1. **Create geofence service:**
   ```go
   // services/catalog/internal/service/geofence/service.go
   package geofence
   
   type Service struct {
       repo    repo.RepositoryInterface
   }
   
   func (s *Service) IsDeliveryAddressInRange(ctx context.Context, restaurantID int64, address GeoPoint) (bool, error) {
       restaurant, err := s.repo.GetRestaurant(ctx, restaurantID)
       if err != nil {
           return false, err
       }
       
       // Check if address is within restaurant's delivery radius
       distance := haversine(restaurant.Location, address)
       return distance <= restaurant.DeliveryRadiusKm, nil
   }
   
   func haversine(a, b GeoPoint) float64 {
       // Haversine formula for great-circle distance
   }
   ```

2. **Validate delivery address at order creation:**
   ```go
   func (s *Service) CreateOrder(ctx context.Context, req *order_domain.OrderCreateRequest) (*order_domain.OrderResponse, error) {
       // ... existing validation ...
       
       // Validate delivery address is in range
       if req.DeliveryAddressID != nil {
           address, err := s.addressRepo.GetAddress(ctx, *req.DeliveryAddressID)
           if err != nil {
               return nil, err
           }
           
           inRange, err := s.geofence.IsDeliveryAddressInRange(ctx, req.RestaurantID, address.Location)
           if err != nil {
               return nil, err
           }
           if !inRange {
               return nil, fmt.Errorf("delivery address is outside restaurant's delivery area")
           }
       }
       
       // ... proceed ...
   }
   ```

**Files Affected:**
- `services/catalog/internal/service/geofence/service.go` (new)
- `services/commerce/internal/service/order/order.go` (add geofence check)
- Database: restaurants table (add delivery_radius_km, location)

**Priority:** Medium  
**Timeline:** Week 5-6 (Phase 3)

---

<a name="catalog-restaurant"></a>
## 9. Catalog / Restaurant Management — Gaps & Implementation

### Gap 9.1: No Menu Item Availability by Time

**Explanation:**  
Menu items are always available. Cannot mark items as unavailable during certain hours.

**Impact:**  
- **Medium:** Customers order items that are unavailable
- Kitchen cannot manage item availability by time

**Steps to Fix:**

1. **Add availability fields to menu items:**
   ```go
   // services/catalog/internal/entity/menu_item.go
   type MenuItem struct {
       // ... existing fields ...
       IsAvailable      bool      `json:"is_available" db:"is_available"`
       AvailableFrom    *time.Time `json:"available_from,omitempty" db:"available_from"`
       AvailableUntil   *time.Time `json:"available_until,omitempty" db:"available_until"`
       DaysOfWeek       []int     `json:"days_of_week,omitempty" db:"days_of_week"` // 1=Monday, 7=Sunday
   }
   
   func (m *MenuItem) IsAvailableNow() bool {
       if !m.IsAvailable {
           return false
       }
       now := time.Now()
       if m.AvailableFrom != nil && now.Before(*m.AvailableFrom) {
           return false
       }
       if m.AvailableUntil != nil && now.After(*m.AvailableUntil) {
           return false
       }
       if len(m.DaysOfWeek) > 0 {
           weekday := int(now.Weekday()) // 0=Sunday in Go
           if weekday == 0 {
               weekday = 7
           }
           found := false
           for _, d := range m.DaysOfWeek {
               if d == weekday {
                   found = true
                   break
               }
           }
           if !found {
               return false
           }
       }
       return true
   }
   ```

2. **Filter unavailable items in catalog search:**
   ```go
   func (s *Service) SearchItems(ctx context.Context, query string, filters ItemFilters) ([]*MenuItem, error) {
       items, err := s.repo.SearchItems(ctx, query, filters)
       if err != nil {
           return nil, err
       }
       
       // Filter by availability
       available := make([]*MenuItem, 0, len(items))
       for _, item := range items {
           if item.IsAvailableNow() {
               available = append(available, item)
           }
       }
       return available, nil
   }
   ```

**Files Affected:**
- `services/catalog/internal/entity/menu_item.go`
- `services/catalog/internal/service/catalog_service.go`
- `services/catalog/internal/handler/catalog_handler.go`
- Database migration

**Priority:** Medium  
**Timeline:** Week 5-6 (Phase 3)

---

### Gap 9.2: No Modifier Groups

**Explanation:**  
Customizations exist but no structured modifier groups (pizza toppings, burger options, etc.).

**Impact:**  
- **Medium:** Complex item customization not supported
- Cannot handle "choose 2 toppings" or "add cheese for $2"

**Steps to Fix:**

1. **Create modifier group models:**
   ```go
   // services/catalog/internal/domain/menu_item.go
   type ModifierGroup struct {
       ID                  int64     `json:"id" db:"id"`
       MenuItemID          int64     `json:"menu_item_id" db:"menu_item_id"`
       Name                string    `json:"name" db:"name"`
       SelectionType       string    `json:"selection_type" db:"selection_type"` // "single", "multiple"
       MinSelections       int       `json:"min_selections" db:"min_selections"`
       MaxSelections       int       `json:"max_selections" db:"max_selections"`
       IsRequired          bool      `json:"is_required" db:"is_required"`
   }
   
   type ModifierChoice struct {
       ID               int64       `json:"id" db:"id"`
       ModifierGroupID  int64       `json:"modifier_group_id" db:"modifier_group_id"`
       Name             string      `json:"name" db:"name"`
       AdditionalPrice  decimal.Decimal `json:"additional_price" db:"additional_price"`
       IsDefault        bool        `json:"is_default" db:"is_default"`
   }
   
   type OrderItemCustomization struct {
       ID                    int64   `json:"id" db:"id"`
       OrderItemID           int64   `json:"order_item_id" db:"order_item_id"`
       ModifierGroupID       int64   `json:"modifier_group_id" db:"modifier_group_id"`
       ModifierChoiceID      int64   `json:"modifier_choice_id" db:"modifier_choice_id"`
       AdditionalPrice       decimal.Decimal `json:"additional_price" db:"additional_price"`
   }
   ```

2. **Validate customizations against modifier groups:**
   ```go
   func (s *Service) ValidateItemCustomizations(ctx context.Context, itemID int64, customizations []CustomizationRequest) error {
       groups, err := s.repo.GetModifierGroupsByItemID(ctx, itemID)
       if err != nil {
           return err
       }
       
       for _, group := range groups {
           groupChoices := customizationsForGroup(customizations, group.ID)
           
           if group.IsRequired && len(groupChoices) < group.MinSelections {
               return fmt.Errorf("modifier group %s requires at least %d selections", group.Name, group.MinSelections)
           }
           if len(groupChoices) > group.MaxSelections {
               return fmt.Errorf("modifier group %s allows at most %d selections", group.Name, group.MaxSelections)
           }
       }
       return nil
   }
   ```

**Files Affected:**
- `services/catalog/internal/domain/menu_item.go` (new)
- `services/catalog/internal/service/catalog_service.go` (extend)
- `services/commerce/internal/domain/order/order.go` (extend customizations)
- Database migration

**Priority:** Medium  
**Timeline:** Week 5-6 (Phase 3)

---

<a name="cart-checkout"></a>
## 10. Cart / Checkout — Gaps & Implementation

### Gap 10.1: No Cart Expiration/TTL

**Explanation:**  
Carts may persist indefinitely. Abandoned carts inflate inventory reservations.

**Impact:**  
- **Medium:** Inventory locked by abandoned carts
- Database bloat from old carts

**Steps to Fix:**

1. **Add TTL to carts:**
   ```go
   // services/commerce/internal/domain/order/cart.go
   type Cart struct {
       ID           int64     `json:"id" db:"id"`
       CustomerID   int64     `json:"customer_id" db:"customer_id"`
       Status       string    `json:"status" db:"status"`
       CreatedAt    time.Time `json:"created_at" db:"created_at"`
       UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
       ExpiresAt    time.Time `json:"expires_at" db:"expires_at"` // New field
       RestaurantID *int64    `json:"restaurant_id,omitempty" db:"restaurant_id"`
       CouponCode   string    `json:"coupon_code" db:"coupon_code"`
   }
   
   func NewCart(customerID int64, ttl time.Duration) *Cart {
       now := time.Now()
       return &Cart{
           CustomerID: customerID,
           Status:     "ACTIVE",
           CreatedAt:  now,
           UpdatedAt:  now,
           ExpiresAt:  now.Add(ttl), // Default 30 minutes
       }
   }
   ```

2. **Create cart cleanup job:**
   ```go
   // services/commerce/internal/service/cart/cleanup.go
   func (s *Service) CleanupExpiredCarts(ctx context.Context) error {
       expiredCarts, err := s.repo.GetExpiredCarts(ctx, time.Now())
       if err != nil {
           return err
       }
       
       for _, cart := range expiredCarts {
           // Release inventory reservations
           if err := s.repo.ReleaseInventoryReservations(ctx, cart.ID); err != nil {
               log.Error().Err(err).Int64("cart_id", cart.ID).Msg("failed to release inventory")
           }
           
           // Mark cart as expired
           if err := s.repo.ExpireCart(ctx, cart.ID); err != nil {
               log.Error().Err(err).Int64("cart_id", cart.ID).Msg("failed to expire cart")
           }
       }
       return nil
   }
   ```

3. **Run cleanup every 5 minutes via cron**

**Files Affected:**
- `services/commerce/internal/domain/order/cart.go`
- `services/commerce/internal/service/cart/service.go` (new)
- `services/commerce/internal/service/cart/cleanup.go` (new)
- Database migration

**Priority:** Medium  
**Timeline:** Week 5-6 (Phase 3)

---

### Gap 10.2: No Cart Merge on Login

**Explanation:**  
Guest cart not merged with user cart on login. Guest loses cart when logging in.

**Impact:**  
- **Medium:** Poor UX for repeat orders
- Customers abandon carts when forced to login

**Steps to Fix:**

1. **Create cart merge logic:**
   ```go
   // services/commerce/internal/service/cart/merge.go
   func (s *Service) MergeGuestCart(ctx context.Context, guestCartID int64, userID int64) error {
       guestCart, err := s.repo.GetCartByID(ctx, guestCartID)
       if err != nil || guestCart == nil {
           return nil // No guest cart to merge
       }
       
       userCart, err := s.repo.GetCart(ctx, userID)
       if err != nil {
           return err
       }
       
       if userCart == nil {
           // No user cart, just rename guest cart
           return s.repo.TransferCartOwnership(ctx, guestCartID, userID)
       }
       
       // Merge guest cart items into user cart
       guestItems, err := s.repo.GetCartItems(ctx, guestCartID)
       if err != nil {
           return err
       }
       
       for _, item := range guestItems {
           // Check if item already exists in user cart
           existingItem, err := s.repo.GetCartItemByMenuItem(ctx, userCart.ID, item.MenuItemID)
           if err != nil && err != pgx.ErrNoRows {
               return err
           }
           
           if existingItem != nil {
               // Update quantity
               existingItem.Quantity += item.Quantity
               if err := s.repo.UpdateCartItem(ctx, existingItem); err != nil {
                   return err
               }
           } else {
               // Add new item
               item.CartID = userCart.ID
               if err := s.repo.CreateCartItem(ctx, item); err != nil {
                   return err
               }
           }
       }
       
       // Delete guest cart
       return s.repo.DeleteCart(ctx, guestCartID)
   }
   ```

2. **Call merge after successful login**

**Files Affected:**
- `services/commerce/internal/service/cart/merge.go` (new)
- `services/identity/internal/handler/auth_handler.go` (call merge after login)
- `services/auth/internal/handler/http/auth_handler.go` (call merge after login)

**Priority:** Medium  
**Timeline:** Week 5-6 (Phase 3)

---

<a name="error-handling"></a>
## 11. Error Handling — Gaps & Implementation

### Gap 11.1: No Standardized Error Response Format

**Explanation:**  
Errors vary across handlers. Frontend cannot reliably parse errors.

**Impact:**  
- **Medium:** Frontend integration complexity
- Inconsistent user experience

**Steps to Fix:**

1. **Create RFC 7807 Problem Details response:**
   ```go
   // platform/errors/problem.go
   package errors
   
   type Problem struct {
       Type     string `json:"type"`     // URI reference identifying problem type
       Title    string `json:"title"`    // Short human-readable title
       Status   int    `json:"status"`   // HTTP status code
       Detail   string `json:"detail"`   // Human-readable explanation
       Instance string `json:"instance"` // URI identifying specific occurrence
       TraceID  string `json:"trace_id,omitempty"` // Distributed trace ID
   }
   
   func NewProblem(status int, title, detail, traceID string) *Problem {
       return &Problem{
           Type:   fmt.Sprintf("https://api.bhukkad.com/problems/%s", title),
           Title:  title,
           Status: status,
           Detail: detail,
           TraceID: traceID,
       }
   }
   
   var (
       ErrProblemValidation    = NewProblem(400, "Validation Error", "Request validation failed", "")
       ErrProblemNotFound      = NewProblem(404, "Not Found", "Resource not found", "")
       ErrProblemConflict      = NewProblem(409, "Conflict", "Resource conflict", "")
       ErrProblemRateLimited   = NewProblem(429, "Rate Limited", "Too many requests", "")
       ErrProblemInternal      = NewProblem(500, "Internal Server Error", "An unexpected error occurred", "")
       ErrProblemUnavailable   = NewProblem(503, "Service Unavailable", "Service temporarily unavailable", "")
   )
   ```

2. **Create global error handler middleware:**
   ```go
   // platform/middleware/errors.go
   func ErrorHandler() fiber.Handler {
       return func(c *fiber.Ctx) error {
           err := c.Next()
           if err != nil {
               code := fiber.StatusInternalServerError
               problem := ErrProblemInternal
               
               // Map known errors
               switch {
               case errors.Is(err, pgx.ErrNoRows):
                   problem = ErrProblemNotFound
                   code = fiber.StatusNotFound
               case errors.Is(err, order_domain.ErrInvalidOrderRequest):
                   problem = ErrProblemValidation
                   code = fiber.StatusBadRequest
               case errors.Is(err, order_domain.ErrOrderNotCancellable):
                   problem = ErrProblemConflict
                   code = fiber.StatusConflict
               }
               
               problem.Status = code
               problem.TraceID = c.Locals("trace_id").(string)
               
               return c.Status(code).JSON(problem)
           }
           return nil
       }
   }
   ```

3. **Apply to all service routers**

**Files Affected:**
- `platform/errors/problem.go` (new)
- `platform/middleware/errors.go` (update)
- All service handler files (remove ad-hoc error responses)

**Priority:** Medium  
**Timeline:** Week 1-2 (Phase 1)

---

<a name="observability"></a>
## 12. Observability — Gaps & Implementation

### Gap 12.1: No Distributed Trace Propagation

**Explanation:**  
Traces may not span service boundaries. Cannot debug cross-service issues (order → payment → catalog).

**Impact:**  
- **High:** Impossible to debug distributed transactions
- Root cause analysis takes hours instead of minutes

**Steps to Fix:**

1. **Implement W3C trace context propagation:**
   ```go
   // platform/tracing/propagation.go
   package tracing
   
   import (
       "context"
       "go.opentelemetry.io/otel/propagation"
   )
   
   var TextMapPropagator = propagation.NewCompositeTextMapPropagator(
       propagation.TraceContext{},
       propagation.Baggage{},
   )
   
   // Inject trace context into HTTP request headers
   func InjectHTTP(ctx context.Context, req *http.Request) {
       TextMapPropagator.Inject(ctx, propagation.HeaderCarrier(req.Header))
   }
   
   // Extract trace context from HTTP request headers
   func ExtractHTTP(ctx context.Context, req *http.Request) context.Context {
       return TextMapPropagator.Extract(ctx, propagation.HeaderCarrier(req.Header))
   }
   
   // Fiber middleware
   func TraceMiddleware() fiber.Handler {
       return func(c *fiber.Ctx) error {
           ctx := ExtractHTTP(c.Context(), c.Request().RequestURI)
           c.SetUserContext(ctx)
           return c.Next()
       }
   }
   ```

2. **Propagate context in all service-to-service calls:**
   ```go
   // Before: direct HTTP call without context
   resp, err := http.Post(url, body)
   
   // After: propagate trace context
   ctx := tracing.ExtractHTTP(c.Context(), c.Request().RequestURI)
   req, _ := http.NewRequestWithContext(ctx, "POST", url, body)
   tracing.InjectHTTP(ctx, req)
   resp, err := http.DefaultClient.Do(req)
   ```

3. **Add trace ID to all logs:**
   ```go
   log.Info().Str("trace_id", trace.SpanFromContext(ctx).SpanContext().TraceID().String()).Msg("order created")
   ```

**Files Affected:**
- `platform/tracing/propagation.go` (new)
- `platform/middleware/trace.go` (new)
- All service-to-service HTTP calls

**Priority:** High  
**Timeline:** Week 1-2 (Phase 1)

---

### Gap 12.2: No Alerting Rules

**Explanation:**  
Metrics collected but no alerts defined. Issues detected only after customer complaints.

**Impact:**  
- **High:** Reactive instead of proactive monitoring

**Steps to Fix:**

1. **Create Prometheus alerting rules:**
   ```yaml
   # monitoring/alerts/bhukkad.yml
   groups:
   - name: bhukkad_api
     rules:
     - alert: HighErrorRate
       expr: rate(http_requests_total{status=~"5.."}[5m]) > 0.05
       for: 2m
       labels:
         severity: critical
       annotations:
         summary: "High error rate on {{ $labels.service }}"
         description: "Error rate is {{ $value | humanizePercentage }} for {{ $labels.service }}"
     
     - alert: HighLatency
       expr: histogram_quantile(0.95, rate(http_request_duration_seconds_bucket[5m])) > 0.5
       for: 5m
       labels:
         severity: warning
       annotations:
         summary: "High p95 latency on {{ $labels.service }}"
       
     - alert: CircuitBreakerOpen
       expr: circuit_breaker_state{state="open"} == 1
       for: 1m
       labels:
         severity: critical
       annotations:
         summary: "Circuit breaker open for {{ $labels.service }}:{{ $labels.dependency }}"
       
     - alert: KafkaConsumerLag
       expr: kafka_consumer_lag > 1000
       for: 5m
       labels:
         severity: warning
       annotations:
         summary: "Kafka consumer lag high on {{ $labels.consumer_group }}"
   ```

2. **Configure alert routing (Slack, PagerDuty, Email)**

3. **Create Grafana dashboards** for key SLOs

**Files Affected:**
- `monitoring/alerts/bhukkad.yml` (new)
- `monitoring/grafana/dashboards/` (new)

**Priority:** High  
**Timeline:** Week 1-2 (Phase 1)

---

<a name="security"></a>
## 13. Security — Gaps & Implementation

### Gap 13.1: No WAF Integration

**Explanation:**  
No web application firewall configuration.

**Impact:**  
- **High:** Vulnerable to SQLi, XSS, path traversal, bot attacks

**Steps to Fix:**

1. **Configure AWS WAF or Cloudflare WAF:**
   ```yaml
   # waf/rules.yaml
   rules:
     - name: SQLInjection
       priority: 1
       action: block
       statement:
         sqliMatchStatement:
           fieldToMatch:
             allQueryArguments: {}
           textTransformations:
             - type: URL_DECODE
             - type: HTML_ENTITY_DECODE
     
     - name: CrossSiteScripting
       priority: 2
       action: block
       statement:
         xssMatchStatement:
           fieldToMatch:
             allQueryArguments: {}
     
     - name: RateLimit
       priority: 3
       action: block
       statement:
         rateBasedStatement:
           limit: 100
           aggregateKeyType: IP
   ```

2. **Add input validation middleware:**
   ```go
   // platform/security/input_validation.go
   func SanitizeInput() fiber.Handler {
       return func(c *fiber.Ctx) error {
           // Strip HTML tags from string inputs
           // Reject requests with script tags
           // Validate content types
           return c.Next()
       }
   }
   ```

**Priority:** High  
**Timeline:** Week 7-8 (Phase 4)

---

### Gap 13.2: No Data Encryption at Rest

**Explanation:**  
Database encryption not configured. Sensitive data (PII, payment info) at risk.

**Impact:**  
- **High:** Data breach exposes all customer data
- Regulatory compliance violation (GDPR, PCI DSS)

**Steps to Fix:**

1. **Enable PostgreSQL Transparent Data Encryption (TDE):**
   ```sql
   -- Enable pgcrypto extension
   CREATE EXTENSION IF NOT EXISTS pgcrypto;
   
   -- Encrypt sensitive columns
   ALTER TABLE users ALTER COLUMN email TYPE TEXT ENCRYPTED WITH (KEY = 'user_email_key');
   ALTER TABLE users ALTER COLUMN phone TYPE TEXT ENCRYPTED WITH (KEY = 'user_phone_key');
   ```

2. **Application-level field-level encryption for PII:**
   ```go
   // platform/security/field_encryption.go
   type FieldEncryption struct {
       key   []byte
       block cipher.Block
   }
   
   func (e *FieldEncryption) Encrypt(plaintext string) (string, error) {
       // AES-256-GCM encryption
       ciphertext := make([]byte, gcm.NonceSize()+len(plaintext))
       nonce := ciphertext[:gcm.NonceSize()]
       if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
           return "", err
       }
       gcm.Seal(nonce, nonce, []byte(plaintext), nil)
       return base64.StdEncoding.EncodeToString(ciphertext), nil
   }
   
   func (e *FieldEncryption) Decrypt(ciphertext string) (string, error) {
       data, err := base64.StdEncoding.DecodeString(ciphertext)
       if err != nil {
           return "", err
       }
       nonce, ciphertext := data[:gcm.NonceSize()], data[gcm.NonceSize():]
       plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
       if err != nil {
           return "", err
       }
       return string(plaintext), nil
   }
   ```

3. **Encrypt phone, email, address fields in application layer**

**Priority:** High  
**Timeline:** Week 7-8 (Phase 4)

---

<a name="database-design"></a>
## 14. Database Design — Gaps & Implementation

### Gap 14.1: No Database Sharding Strategy

**Explanation:**  
Single database for all services (partially separated but no sharding).

**Impact:**  
- **High:** Cannot scale beyond single DB instance
- All services share connection pool exhaustion risk

**Steps to Fix:**

1. **Database per service (already partially done):**
   - `bhukkad` — shared
   - `auth` — auth service
   - Separate databases per service

2. **Shard by `restaurant_id` or `customer_id`:**
   ```go
   // platform/database/sharding/sharding.go
   type ShardKey string
   
   const (
       ShardByRestaurant ShardKey = "restaurant_id"
       ShardByCustomer   ShardKey = "customer_id"
   )
   
   type ShardManager struct {
       shards map[int]*pgxpool.Pool
       hashFn func(string) int
   }
   
   func (sm *ShardManager) GetShard(key string) *pgxpool.Pool {
       shardIndex := sm.hashFn(key) % len(sm.shards)
       return sm.shards[shardIndex]
   }
   ```

3. **Implement sharding key on all order tables:**
   ```sql
   -- Partition orders by restaurant_id
   CREATE TABLE orders_r1 PARTITION OF orders FOR VALUES FROM (1) TO (1000);
   CREATE TABLE orders_r2 PARTITION OF orders FOR VALUES FROM (1000) TO (2000);
   ```

**Priority:** Medium  
**Timeline:** Week 9-10 (Phase 5)

---

<a name="event-driven"></a>
## 15. Event-Driven Architecture — Gaps & Implementation

### Gap 15.1: No Event Schema Versioning

**Explanation:**  
Events lack version field. Breaking event changes break consumers.

**Impact:**  
- **High:** Event schema changes break downstream consumers silently

**Steps to Fix:**

1. **Add version to all events:**
   ```go
   type OrderCreatedEvent struct {
       BaseEvent
       EventVersion int    `json:"event_version"` // New field
       OrderID      int64  `json:"order_id"`
       // ...
   }
   
   // BaseEvent already has Version field, ensure it's populated
   ```

2. **Create consumer adapter for version migration:**
   ```go
   type EventConsumerAdapter struct {
       migrators map[int]EventMigrator // version -> migrator
   }
   
   func (a *EventConsumerAdapter) Consume(ctx context.Context, event []byte) error {
       var base events.BaseEvent
       if err := json.Unmarshal(event, &base); err != nil {
           return err
       }
       
       // Migrate to latest version if needed
       if migrator, ok := a.migrators[base.Version]; ok && base.Version < LATEST_VERSION {
           migrated, err := migrator.Migrate(event)
           if err != nil {
               return err
           }
           event = migrated
       }
       
       // Process latest version
       return a.process(ctx, event)
   }
   ```

**Files Affected:**
- `services/commerce/internal/domain/events/events.go` (add version)
- `services/commerce/internal/consumer/consumer.go` (add version migration)
- All event producers

**Priority:** Medium  
**Timeline:** Week 7-8 (Phase 4)

---

### Gap 15.2: No Dead Letter Queue Replay

**Explanation:**  
DLQ exists (`dlq_consumer.go`) but no replay mechanism for failed events.

**Impact:**  
- **Medium:** Failed events require manual reprocessing

**Steps to Fix:**

1. **Create DLQ replay API:**
   ```go
   // services/commerce/internal/outbox/dlq_replay.go
   func (s *Service) ReplayDLQEvent(ctx context.Context, eventID string) error {
       event, err := s.repo.GetDLQEvent(ctx, eventID)
       if err != nil {
           return err
       }
       
       // Republish to original topic
       if err := s.kafka.Write(ctx, event.Topic, event.Payload); err != nil {
           return err
       }
       
       // Mark as replayed
       return s.repo.MarkDLQEventReplayed(ctx, eventID)
   }
   
   // API endpoint
   router.Post("/dlq/:event_id/replay", handler.ReplayDLQEvent)
   ```

2. **Add DLQ monitoring dashboard**

**Files Affected:**
- `services/commerce/internal/outbox/dlq_replay.go` (new)
- `services/commerce/internal/handler/outbox/handler.go` (new)

**Priority:** Medium  
**Timeline:** Week 7-8 (Phase 4)

---

<a name="caching"></a>
## 16. Caching Strategy — Gaps & Implementation

### Gap 16.1: No Cache Stampede Protection

**Explanation:**  
Cache stampede protection exists in gateway but not service layer.

**Impact:**  
- **Medium:** Cache miss causes DB thundering herd

**Steps to Fix:**

1. **Implement single-flight pattern:**
   ```go
   // platform/cache/singleflight.go
   package cache
   
   import "sync"
   
   type SingleFlight struct {
       mu    sync.Mutex
       calls map[string]*call
   }
   
   type call struct {
       wg   sync.WaitGroup
       val  interface{}
       err  error
       dupe int
   }
   
   func (s *SingleFlight) Do(key string, fn func() (interface{}, error)) (interface{}, error) {
       s.mu.Lock()
       if s.calls == nil {
           s.calls = make(map[string]*call)
       }
       if c, ok := s.calls[key]; ok {
           c.dupe++
           s.mu.Unlock()
           c.wg.Wait()
           return c.val, c.err
       }
       c := new(call)
       c.wg.Add(1)
       s.calls[key] = c
       s.mu.Unlock()
       
       c.val, c.err = fn()
       c.wg.Done()
       
       s.mu.Lock()
       delete(s.calls, key)
       if len(s.calls) == 0 {
           s.calls = nil
       }
       s.mu.Unlock()
       
       return c.val, c.err
   }
   
   // Usage in GetOrder:
   func (s *Service) GetOrder(ctx context.Context, id int64) (*order_domain.OrderResponse, error) {
       cacheKey := fmt.Sprintf("order:read:%d", id)
       
       val, err := s.singleFlight.Do(cacheKey, func() (interface{}, error) {
           // Check cache first
           if cached := s.redis.Get(ctx, cacheKey); cached.Err() == nil {
               var resp order_domain.OrderResponse
               if err := json.Unmarshal([]byte(cached.Val()), &resp); err == nil {
                   return &resp, nil
               }
           }
           
           // Fetch from DB
           return s.fetchOrderFromDB(ctx, id)
       })
       // ...
   }
   ```

**Files Affected:**
- `platform/cache/singleflight.go` (new)
- `services/commerce/internal/service/order/order.go` (use single flight)

**Priority:** Medium  
**Timeline:** Week 7-8 (Phase 4)

---

<a name="testing"></a>
## 17. Testing — Gaps & Implementation

### Gap 17.1: No Contract Testing

**Explanation:**  
Service-to-service contracts not verified.

**Impact:**  
- **High:** Breaking changes deployed without detection

**Steps to Fix:**

1. **Create Pact consumer contracts:**
   ```javascript
   // tests/contracts/order-service-pact.js
   const { PactV3, Matchers } = require('@pact-foundation/pact-v3');
   const { eachLike, somethingLike, term, regex } = Matchers;
   
   const provider = new PactV3({
       consumer: 'gateway-service',
       provider: 'commerce-service',
   });
   
   describe('Commerce Service Contract', () => {
       describe('Create Order', () => {
           const interaction = provider
               .Given('a valid restaurant exists')
               .UponReceiving('a request to create an order')
               .WithRequest({
                   method: 'POST',
                   path: '/api/v1/orders',
                   body: {
                       customerId: 123,
                       restaurantId: 1,
                       items: eachLike({
                           menuItemId: 1,
                           name: 'Pizza',
                           unitPrice: 10.99,
                           quantity: 1,
                       }),
                       idempotencyKey: 'order-123',
                   },
               })
               .WillRespondWith({
                   status: 201,
                   body: {
                       id: 456,
                       orderNumber: 'ORD-123-abc123',
                       status: 'CREATED',
                       totalAmount: 10.99,
                   },
               });
           
           it('validates create order contract', async () => {
               await provider.ExecuteTest(async () => {
                   // Make actual HTTP call to commerce service
                   const response = await fetch('http://localhost:8103/api/v1/orders', {
                       method: 'POST',
                       body: JSON.stringify({...}),
                   });
                   expect(response.status).toBe(201);
               });
           });
       });
   });
   ```

2. **Add contract tests to CI pipeline**

**Files Affected:**
- `tests/contracts/` (new directory)
- CI configuration

**Priority:** High  
**Timeline:** Week 7-8 (Phase 4)

---

### Gap 17.2: No Load Testing

**Explanation:**  
No performance test suite.

**Impact:**  
- **High:** Cannot verify 100K TPS claim

**Steps to Fix:**

1. **Create k6 load tests:**
   ```javascript
   // tests/load/order_load_test.js
   import http from 'k6/http';
   import { check, sleep } from 'k6';
   
   export const options = {
       stages: [
           { duration: '2m', target: 100 },  // Ramp up
           { duration: '5m', target: 1000 }, // Peak load
           { duration: '2m', target: 100 },  // Ramp down
           { duration: '1m', target: 0 },    // Complete
       ],
       thresholds: {
           http_req_duration: ['p(95)<500'], // 95% under 500ms
           http_req_failed: ['rate<0.01'],   // Error rate under 1%
       },
   };
   
   export default function () {
       const payload = JSON.stringify({
           customerId: 123,
           restaurantId: 1,
           items: [{ menuItemId: 1, name: 'Pizza', unitPrice: 10.99, quantity: 1 }],
           idempotencyKey: __VU + '-' + __ITER,
       });
       
       const res = http.post('http://localhost:8090/api/v1/orders', payload, {
           headers: { 'Content-Type': 'application/json', 'Authorization': 'Bearer ' + getToken() },
       });
       
       check(res, {
           'order created': (r) => r.status === 201,
           'has order id': (r) => r.json('id') > 0,
       });
       
       sleep(1);
   }
   ```

2. **Run load tests in CI before deployment**

**Files Affected:**
- `tests/load/` (new directory)
- CI configuration

**Priority:** High  
**Timeline:** Week 7-8 (Phase 4)

---

<a name="cicd-deployment"></a>
## 18. CI/CD & Deployment — Gaps & Implementation

### Gap 18.1: No CI Pipeline

**Explanation:**  
No GitHub Actions/GitLab CI config.

**Impact:**  
- **High:** No automated testing/deployment

**Steps to Fix:**

1. **Create GitHub Actions workflow:**
   ```yaml
   # .github/workflows/ci.yml
   name: CI Pipeline
   
   on:
     push:
       branches: [main, deploy, deploy-integration]
     pull_request:
       branches: [main]
   
   jobs:
     lint:
       runs-on: ubuntu-latest
       steps:
         - uses: actions/checkout@v4
         - uses: actions/setup-go@v5
           with:
             go-version: '1.26'
         - name: Run golangci-lint
           uses: golangci/golangci-lint-action@v6
           with:
             version: latest
     
     test:
       runs-on: ubuntu-latest
       needs: lint
       services:
         postgres:
           image: postgres:15
           env:
             POSTGRES_PASSWORD: bhukkad_pass
           options: >-
             --health-cmd pg_isready
             --health-interval 10s
             --health-timeout 5s
             --health-retries 5
         redis:
           image: redis:7
           options: >-
             --health-cmd "redis-cli ping"
             --health-interval 10s
             --health-timeout 5s
             --health-retries 5
       steps:
         - uses: actions/checkout@v4
         - uses: actions/setup-go@v5
           with:
             go-version: '1.26'
         - name: Run unit tests
           run: |
             export JWT_PRIVATE_KEY=${{ secrets.JWT_PRIVATE_KEY }}
             go test ./services/... ./platform/... ./gen/go/...
         - name: Run e2e tests
           run: |
             export BHUKKAD_E2E_LIVE=1
             export JWT_PRIVATE_KEY=${{ secrets.JWT_PRIVATE_KEY }}
             cd tests/e2e && GOWORK=off go test -run TestLive -v ./...
     
     security:
       runs-on: ubuntu-latest
       needs: test
       steps:
         - uses: actions/checkout@v4
         - name: Run govulncheck
           run: go install golang.org/x/vuln/cmd/govulncheck@latest && govulncheck ./...
         - name: Run SAST
           uses: github/codeql-action/analyze@v3
   ```

2. **Add release pipeline for deploy branches**

**Files Affected:**
- `.github/workflows/ci.yml` (new)
- `.github/workflows/release.yml` (new)

**Priority:** High  
**Timeline:** Week 9-10 (Phase 5)

---

### Gap 18.2: No Container Security

**Explanation:**  
No resource limits, runs as root in Dockerfiles.

**Impact:**  
- **High:** Security vulnerability, OOM kills under load

**Steps to Fix:**

1. **Add non-root user and resource limits to all Dockerfiles:**
   ```dockerfile
   # services/commerce/Dockerfile
   FROM golang:1.23-alpine AS builder
   WORKDIR /app
   RUN apk add --no-cache git gcc musl-dev
   COPY go.mod go.sum ./
   RUN --mount=type=cache,target=/go/pkg/mod go mod download
   COPY . .
   RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
       go build -ldflags="-s -w" -o /app/server ./cmd/server/
   
   FROM alpine:3.19
   RUN apk add --no-cache ca-certificates tzdata && \
       addgroup -g 1000 app && \
       adduser -u 1000 -G app -s /bin/sh -D app
   WORKDIR /app
   COPY --from=builder /app/server /app/server
   USER app
   EXPOSE 8103
   HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
     CMD wget --no-verbose --tries=1 --spider http://localhost:8103/health/live || exit 1
   CMD ["/app/server"]
   ```

2. **Add resource limits to Docker Compose:**
   ```yaml
   services:
     commerce:
       deploy:
         resources:
           limits:
             cpus: '1.0'
             memory: 512M
           reservations:
             cpus: '0.5'
             memory: 256M
   ```

**Files Affected:**
- `services/*/Dockerfile` (all)
- `docker-compose.local.yml`
- `docker-compose.prod.yml` (new)

**Priority:** High  
**Timeline:** Week 9-10 (Phase 5)

---

<a name="code-quality"></a>
## 19. Code Quality & Maintainability — Gaps & Implementation

### Gap 19.1: No golangci-lint Configuration

**Explanation:**  
No linting enforced.

**Impact:**  
- **Medium:** Inconsistent code style, potential bugs

**Steps to Fix:**

1. **Create `.golangci.yml`:**
   ```yaml
   # .golangci.yml
   run:
     timeout: 10m
     go: '1.26'
   
   linters:
     enable:
       - errcheck
       - govet
       - staticcheck
       - unused
       - gosimple
       - ineffassign
       - misspell
       - gocritic
       - whitespace
       - gofmt
       - goimports
       - revive
       - depguard
       - dogsled
       - dupl
       - gochecknoglobals
       - gochecknoinits
       - gocognit
       - goconst
       - gocyclo
       - goimports
       - golint
       - gomnd
       - goprintffuncname
       - gosec
       - importas
       - lll
       - nakedret
       - nestif
       - nilerr
       - prealloc
       - prealloc
       - revive
       - rowserrcheck
       - sqlclosecheck
       - staticcheck
       - structcheck
       - stylecheck
       - unconvert
       - unparam
       - unused
       - varcheck
       - whitespace
   
   issues:
     exclude-rules:
       - linters:
           - gocyclo
         text: "gocyclo"
   
   linters-settings:
     gocyclo:
       min-complexity: 20
     lll:
       line-length: 120
     gosec:
       include:
         - G101
         - G102
         - G103
         - G104
         - G106
         - G107
         - G108
         - G109
         - G110
         - G111
         - G112
         - G113
         - G114
         - G115
         - G117
         - G118
         - G119
         - G120
         - G121
         - G122
         - G123
         - G124
         - G401
         - G402
         - G403
         - G404
   ```

2. **Add to CI pipeline**

**Files Affected:**
- `.golangci.yml` (new)
- CI configuration

**Priority:** Medium  
**Timeline:** Week 9-10 (Phase 5)

---

<a name="roadmap"></a>
## 20. Consolidated Priority Roadmap

### Phase 1: Critical Stability (Weeks 1-2)

| # | Task | Effort | Files |
|---|------|--------|-------|
| 1 | Fix float64 → decimal for money | 3 days | `services/commerce/internal/domain/order/order.go`, migrations |
| 2 | Add order state machine | 2 days | `services/commerce/internal/domain/order/state_machine.go` (new) |
| 3 | Add tenant isolation middleware | 3 days | `platform/middleware/tenant.go` (new), all repositories |
| 4 | Add OpenAPI spec | 3 days | `openapi.yaml` (new) |
| 5 | Add circuit breaker fallbacks | 2 days | `services/commerce/internal/service/order/order.go` |
| 6 | Add dependency health checks | 2 days | `platform/health/health.go` |

### Phase 2: Production Hardening (Weeks 3-4)

| # | Task | Effort | Files |
|---|------|--------|-------|
| 7 | Split order service into bounded contexts | 5 days | `services/commerce/internal/service/` (restructure) |
| 8 | Add domain events + outbox | 4 days | `services/commerce/internal/domain/events/` (new) |
| 9 | Add idempotent Kafka consumers | 3 days | `services/commerce/internal/consumer/consumer.go` |
| 10 | Add DLQ replay mechanism | 2 days | `services/commerce/internal/outbox/dlq_replay.go` (new) |
| 11 | Add consumer lag monitoring | 2 days | `monitoring/alerts/bhukkad.yml` |
| 12 | Add alerting rules | 2 days | `monitoring/alerts/bhukkad.yml` |

### Phase 3: Delivery Operations (Weeks 5-6)

| # | Task | Effort | Files |
|---|------|--------|-------|
| 13 | Dispatch/assignment service | 5 days | `services/commerce/internal/service/dispatch/` (new) |
| 14 | Rider shift management | 4 days | `services/commerce/internal/service/rider/` (new) |
| 15 | Geofencing | 3 days | `services/catalog/internal/service/geofence/` (new) |
| 16 | OTP delivery verification | 3 days | `services/commerce/internal/service/delivery/` (new) |
| 17 | Scheduled order processor | 3 days | `services/commerce/internal/service/scheduled_order/` (new) |
| 18 | Order modification window | 2 days | `services/commerce/internal/domain/order/order.go` |

### Phase 4: Observability & Security (Weeks 7-8)

| # | Task | Effort | Files |
|---|------|--------|-------|
| 19 | Distributed tracing propagation | 3 days | `platform/tracing/propagation.go` (new) |
| 20 | Prometheus alerts + Grafana dashboards | 4 days | `monitoring/` (new) |
| 21 | WAF configuration | 3 days | `waf/` (new) |
| 22 | Data encryption at rest | 4 days | `platform/security/field_encryption.go` (new) |
| 23 | SAST/DAST in CI | 2 days | `.github/workflows/ci.yml` |
| 24 | Contract testing | 3 days | `tests/contracts/` (new) |

### Phase 5: CI/CD & Scalability (Weeks 9-10)

| # | Task | Effort | Files |
|---|------|--------|-------|
| 25 | CI pipeline | 4 days | `.github/workflows/ci.yml` |
| 26 | Canary deployments | 4 days | `.github/workflows/release.yml` |
| 27 | Database per service sharding | 5 days | `platform/database/sharding/` (new) |
| 28 | Container security | 3 days | `services/*/Dockerfile` (all) |
| 29 | Load testing suite | 3 days | `tests/load/` (new) |
| 30 | golangci-lint config | 2 days | `.golangci.yml` (new) |

---

<a name="appendix"></a>
## 21. Appendix: File References

### Key Files Requiring Changes

| File | Current State | Required Change | Priority |
|------|--------------|-----------------|----------|
| `services/commerce/internal/domain/order/order.go` | float64 money fields | decimal.Decimal | Critical |
| `services/commerce/internal/service/order/order.go` | God object (1294 lines) | Split into bounded contexts | High |
| `services/commerce/internal/handler/order/order.go` | Inconsistent JSON naming | camelCase standardization | Medium |
| `services/commerce/cmd/server/config.yaml` | Docker hostnames | localhost + JWT section | Critical |
| `services/gateway/internal/routes/routes.go` | Duplicate route | Remove conflict | Critical |
| `services/commerce/internal/repository/order/customer_identity_repository.go` | UUID→int64 query | Direct conversion | Critical |
| `services/identity/login_test.go` | Pre-seeded data dependency | Self-contained fixture | Low |
| `tests/e2e/fixtures/testdata.go` | Snake_case fields | camelCase API contract | Medium |
| `docker-compose.local.yml` | Low memory limits | Increased memory | High |
| `platform/middleware/errors.go` | No standardized format | RFC 7807 Problem Details | Medium |

### New Files to Create

| File | Purpose | Priority |
|------|---------|----------|
| `openapi.yaml` | API contract specification | High |
| `.golangci.yml` | Linting configuration | Medium |
| `.github/workflows/ci.yml` | CI pipeline | High |
| `platform/tracing/propagation.go` | W3C trace context | High |
| `platform/middleware/tenant.go` | Tenant isolation | Critical |
| `platform/errors/problem.go` | Standardized error format | Medium |
| `services/commerce/internal/service/cart/service.go` | Cart bounded context | High |
| `services/commerce/internal/service/coupon/service.go` | Coupon bounded context | High |
| `services/commerce/internal/service/dispatch/service.go` | Delivery dispatch | Critical |
| `services/commerce/internal/service/eta/service.go` | Real-time ETA | Medium |
| `services/commerce/internal/service/scheduled_order/processor.go` | Scheduled orders | High |
| `platform/cache/singleflight.go` | Cache stampede protection | Medium |
| `tests/contracts/` | Contract tests | High |
| `tests/load/` | Load tests | High |
| `monitoring/alerts/bhukkad.yml` | Alerting rules | High |
| `monitoring/grafana/dashboards/` | Grafana dashboards | Medium |

---

**Document End**

*This document should be reviewed quarterly and updated as the codebase evolves.*

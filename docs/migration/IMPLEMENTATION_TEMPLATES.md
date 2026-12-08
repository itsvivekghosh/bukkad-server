# IMPLEMENTATION CODE TEMPLATES — 100% MIGRATION

**Document:** IMPLEMENTATION_TEMPLATES.md  
**Version:** 1.0  
**Purpose:** Copy-paste ready code templates for every missing endpoint

---

## TEMPLATE 1: BASIC CRUD HANDLER

Use this for simple CRUD operations (create, get, update, delete).

```go
package handler

import (
    "net/http"

    "github.com/bhukkad/<service>/internal/model"
    "github.com/bhukkad/<service>/internal/service"
    "github.com/gofiber/fiber/v2"
)

type <Entity>Handler struct {
    service *service.<Entity>Service
}

func New<Entity>Handler(svc *service.<Entity>Service) *<Entity>Handler {
    return &<Entity>Handler{service: svc}
}

func (h *<Entity>Handler) RegisterRoutes(router fiber.Router) {
    group := router.Group("/api/v1/<entity>")
    group.Post("/", h.Create)
    group.Get("/", h.List)
    group.Get("/:id", h.Get)
    group.Put("/:id", h.Update)
    group.Delete("/:id", h.Delete)
}

func (h *<Entity>Handler) Create(c *fiber.Ctx) error {
    var req model.<CreateRequest>
    if err := c.BodyParser(&req); err != nil {
        return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
    }

    result, err := h.service.Create(c.Context(), &req)
    if err != nil {
        return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
    }

    return c.Status(http.StatusCreated).JSON(fiber.Map{"data": result})
}

func (h *<Entity>Handler) List(c *fiber.Ctx) error {
    // Parse query parameters
    page := c.QueryInt("page", 1)
    pageSize := c.QueryInt("pageSize", 20)

    results, total, err := h.service.List(c.Context(), page, pageSize)
    if err != nil {
        return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
    }

    return c.Status(http.StatusOK).JSON(fiber.Map{
        "data":  results,
        "total": total,
        "page":  page,
        "size":  pageSize,
    })
}

func (h *<Entity>Handler) Get(c *fiber.Ctx) error {
    id := c.Params("id")

    result, err := h.service.Get(c.Context(), id)
    if err != nil {
        return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
    }
    if result == nil {
        return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "<entity> not found"})
    }

    return c.Status(http.StatusOK).JSON(fiber.Map{"data": result})
}

func (h *<Entity>Handler) Update(c *fiber.Ctx) error {
    id := c.Params("id")

    var req model.<UpdateRequest>
    if err := c.BodyParser(&req); err != nil {
        return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
    }

    result, err := h.service.Update(c.Context(), id, &req)
    if err != nil {
        return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
    }

    return c.Status(http.StatusOK).JSON(fiber.Map{"data": result})
}

func (h *<Entity>Handler) Delete(c *fiber.Ctx) error {
    id := c.Params("id")

    if err := h.service.Delete(c.Context(), id); err != nil {
        return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
    }

    return c.Status(http.StatusOK).JSON(fiber.Map{"message": "<entity> deleted"})
}
```

---

## TEMPLATE 2: SERVICE LAYER

```go
package service

import (
    "context"

    "github.com/bhukkad/<service>/internal/model"
    "github.com/bhukkad/<service>/internal/repository"
)

type <Entity>Service struct {
    repo *repository.<Entity>Repository
}

func New<Entity>Service(repo *repository.<Entity>Repository) *<Entity>Service {
    return &<Entity>Service{repo: repo}
}

func (s *<Entity>Service) Create(ctx context.Context, req *model.<CreateRequest>) (*model.<Entity>, error) {
    // Business validation
    if err := validateCreate(req); err != nil {
        return nil, err
    }

    // Delegate to repository
    result, err := s.repo.Create(ctx, req)
    if err != nil {
        return nil, err
    }

    return result, nil
}

func (s *<Entity>Service) List(ctx context.Context, page, pageSize int) ([]*model.<Entity>, int64, error) {
    return s.repo.List(ctx, page, pageSize)
}

func (s *<Entity>Service) Get(ctx context.Context, id string) (*model.<Entity>, error) {
    result, err := s.repo.Get(ctx, id)
    if err != nil {
        return nil, err
    }
    if result == nil {
        return nil, nil
    }
    return result, nil
}

func (s *<Entity>Service) Update(ctx context.Context, id string, req *model.<UpdateRequest>) (*model.<Entity>, error) {
    result, err := s.repo.Update(ctx, id, req)
    if err != nil {
        return nil, err
    }
    return result, nil
}

func (s *<Entity>Service) Delete(ctx context.Context, id string) error {
    return s.repo.Delete(ctx, id)
}

func validateCreate(req *model.<CreateRequest>) error {
    // Add business validation rules
    if req.<RequiredField> == "" {
        return fmt.Errorf("<required_field> is required")
    }
    return nil
}
```

---

## TEMPLATE 3: REPOSITORY LAYER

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

func (r *<Entity>Repository) Create(ctx context.Context, req *model.<CreateRequest>) (*model.<Entity>, error) {
    entity := &model.<Entity>{
        // Map request fields to entity fields
        Field1: req.Field1,
        Field2: req.Field2,
    }

    err := r.db.QueryRow(ctx,
        `INSERT INTO <table> (field1, field2, ...)
         VALUES ($1, $2, ...)
         RETURNING id, created_at, updated_at`,
        entity.Field1, entity.Field2, ...,
    ).Scan(&entity.ID, &entity.CreatedAt, &entity.UpdatedAt)

    if err != nil {
        return nil, err
    }

    return entity, nil
}

func (r *<Entity>Repository) List(ctx context.Context, page, pageSize int) ([]*model.<Entity>, int64, error) {
    offset := (page - 1) * pageSize

    rows, err := r.db.Query(ctx,
        `SELECT field1, field2, created_at, updated_at
         FROM <table>
         ORDER BY created_at DESC
         LIMIT $1 OFFSET $2`,
        pageSize, offset,
    )
    if err != nil {
        return nil, 0, err
    }
    defer rows.Close()

    entities := make([]*model.<Entity>, 0)
    for rows.Next() {
        var e model.<Entity>
        if err := rows.Scan(&e.Field1, &e.Field2, &e.CreatedAt, &e.UpdatedAt); err != nil {
            continue
        }
        entities = append(entities, &e)
    }

    var total int64
    err = r.db.QueryRow(ctx, `SELECT COUNT(*) FROM <table>`).Scan(&total)
    if err != nil {
        return nil, 0, err
    }

    return entities, total, nil
}

func (r *<Entity>Repository) Get(ctx context.Context, id string) (*model.<Entity>, error) {
    var e model.<Entity>
    err := r.db.QueryRow(ctx,
        `SELECT field1, field2, created_at, updated_at
         FROM <table>
         WHERE id = $1`,
        id,
    ).Scan(&e.Field1, &e.Field2, &e.CreatedAt, &e.UpdatedAt)

    if err != nil {
        return nil, err
    }

    return &e, nil
}

func (r *<Entity>Repository) Update(ctx context.Context, id string, req *model.<UpdateRequest>) (*model.<Entity>, error) {
    // Build dynamic UPDATE based on non-nil fields
    // ...

    var e model.<Entity>
    err := r.db.QueryRow(ctx,
        `UPDATE <table>
         SET field1 = $1, field2 = $2, updated_at = NOW()
         WHERE id = $2
         RETURNING field1, field2, created_at, updated_at`,
        req.Field1, req.Field2, id,
    ).Scan(&e.Field1, &e.Field2, &e.CreatedAt, &e.UpdatedAt)

    if err != nil {
        return nil, err
    }

    return &e, nil
}

func (r *<Entity>Repository) Delete(ctx context.Context, id string) error {
    _, err := r.db.Exec(ctx, `DELETE FROM <table> WHERE id = $1`, id)
    return err
}
```

---

## TEMPLATE 3B: REPOSITORY WITHOUT INTERFACE (Simpler Pattern)

If you don't need interface abstraction, just use the struct directly:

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

// Methods...
```

---

## TEMPLATE 4: MODEL

```go
package model

import (
    "time"

    "github.com/google/uuid"
)

type <Entity> struct {
    ID        uuid.UUID `json:"id" db:"id"`
    Field1    string    `json:"field1" db:"field1"`
    Field2    string    `json:"field2" db:"field2"`
    CreatedAt time.Time `json:"created_at" db:"created_at"`
    UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

type <CreateRequest> struct {
    Field1 string `json:"field1" validate:"required"`
    Field2 string `json:"field2" validate:"required"`
}

type <UpdateRequest> struct {
    Field1 *string `json:"field1,omitempty"`
    Field2 *string `json:"field2,omitempty"`
}

type <Response> struct {
    ID        uuid.UUID `json:"id"`
    Field1    string    `json:"field1"`
    Field2    string    `json:"field2"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}
```

---

## TEMPLATE 5: REGISTERING IN MAIN.GO

```go
package main

import (
    // ... existing imports ...
    "github.com/bhukkad/<service>/internal/handler/<entity>handler"
    "github.com/bhukkad/<service>/internal/service"
)

var (
    // ... existing vars ...
    <entity>Svc *service.<Entity>Service
    <entity>Hdl *handler.<Entity>Handler
)

func main() {
    // ... existing init code ...

    // Initialize service
    <entity>Repo := repository.New<Entity>Repository(db)
    <entity>Svc := service.New<Entity>Service(<entity>Repo)
    <entity>Hdl := handler.New<Entity>Handler(<entity>Svc)

    // Register routes
    api := app.Group("/api/v1")
    <entity>Hdl.RegisterRoutes(api)

    // ... rest of main ...
}
```

---

## SECTION 2: SERVICE-SPECIFIC IMPLEMENTATION EXAMPLES

### 2.1 Admin Promotion Handler

```go
package handler

import (
    "net/http"

    "github.com/bhukkad/admin/internal/model"
    "github.com/bhukkad/admin/internal/service"
    "github.com/gofiber/fiber/v2"
)

type AdminPromotionHandler struct {
    service *service.AdminService
}

func NewAdminPromotionHandler(svc *service.AdminService) *AdminPromotionHandler {
    return &AdminPromotionHandler{service: svc}
}

func (h *AdminPromotionHandler) RegisterRoutes(router fiber.Router) {
    promotions := router.Group("/api/v1/admin/promotions")
    promotions.Post("/", h.Create)
    promotions.Get("/", h.List)
    promotions.Put("/:id", h.Update)
    promotions.Delete("/:id", h.Delete)
}

func (h *AdminPromotionHandler) Create(c *fiber.Ctx) error {
    var req model.CreatePromotionRequest
    if err := c.BodyParser(&req); err != nil {
        return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
    }

    promotion, err := h.service.CreatePromotion(c.Context(), &req)
    if err != nil {
        return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
    }

    return c.Status(http.StatusCreated).JSON(fiber.Map{"data": promotion})
}

func (h *AdminPromotionHandler) List(c *fiber.Ctx) error {
    page := c.QueryInt("page", 1)
    pageSize := c.QueryInt("pageSize", 20)

    promotions, total, err := h.service.ListPromotions(c.Context(), page, pageSize)
    if err != nil {
        return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
    }

    return c.Status(http.StatusOK).JSON(fiber.Map{
        "data":  promotions,
        "total": total,
        "page":  page,
        "size":  pageSize,
    })
}

func (h *AdminPromotionHandler) Update(c *fiber.Ctx) error {
    id := c.Params("id")

    var req model.UpdatePromotionRequest
    if err := c.BodyParser(&req); err != nil {
        return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
    }

    promotion, err := h.service.UpdatePromotion(c.Context(), id, &req)
    if err != nil {
        return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
    }

    return c.Status(http.StatusOK).JSON(fiber.Map{"data": promotion})
}

func (h *AdminPromotionHandler) Delete(c *fiber.Ctx) error {
    id := c.Params("id")

    if err := h.service.DeletePromotion(c.Context(), id); err != nil {
        return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
    }

    return c.Status(http.StatusOK).JSON(fiber.Map{"message": "promotion deleted"})
}
```

---

## SECTION 3: DATABASE MIGRATIONS

### 3.1 New Tables for Missing Features

```sql
-- Admin Promotions
CREATE TABLE IF NOT EXISTS admin_promotions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code VARCHAR(50) UNIQUE NOT NULL,
    name VARCHAR(200) NOT NULL,
    description TEXT,
    discount_type VARCHAR(20) NOT NULL CHECK (discount_type IN ('percentage', 'fixed')),
    discount_value DECIMAL(10,2) NOT NULL CHECK (discount_value > 0),
    max_usage INT,
    usage_count INT DEFAULT 0,
    is_active BOOLEAN DEFAULT true,
    expires_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Customer Consents (GDPR)
CREATE TABLE IF NOT EXISTS user_consents (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id),
    purpose VARCHAR(100) NOT NULL,
    consented BOOLEAN NOT NULL DEFAULT false,
    consented_at TIMESTAMP DEFAULT NOW(),
    expires_at TIMESTAMP,
    legal_basis VARCHAR(100),
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Support Tickets
CREATE TABLE IF NOT EXISTS support_tickets (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id),
    subject VARCHAR(200) NOT NULL,
    description TEXT NOT NULL,
    status VARCHAR(20) DEFAULT 'open' CHECK (status IN ('open', 'in_progress', 'resolved', 'closed')),
    priority VARCHAR(20) DEFAULT 'medium' CHECK (priority IN ('low', 'medium', 'high', 'urgent')),
    assigned_to UUID REFERENCES admin_users(id),
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Social Posts
CREATE TABLE IF NOT EXISTS social_posts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id),
    content TEXT NOT NULL,
    restaurant_id UUID REFERENCES restaurants(id),
    image_urls TEXT[] DEFAULT '{}',
    likes_count INT DEFAULT 0,
    comments_count INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Live Stream Exposures
CREATE TABLE IF NOT EXISTS live_stream_exposures (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    service_type VARCHAR(50) NOT NULL,
    entity_id UUID NOT NULL,
    variant VARCHAR(50) NOT NULL,
    count INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT NOW(),
    UNIQUE(service_type, entity_id, variant)
);
```

---

## SECTION 4: MIGRATION CHECKLIST PER SERVICE

### Admin Service
- [ ] Create `internal/handler/admin_promotion_handler.go`
- [ ] Create `internal/handler/admin_restaurant_handler.go`
- [ ] Create `internal/handler/admin_user_internal_handler.go`
- [ ] Create `internal/handler/customer_compliance_handler.go`
- [ ] Register handlers in `internal/handler/admin_handler.go`
- [ ] Add service methods to `internal/service/admin_service.go`
- [ ] Add repository methods to `internal/repository/*.go`
- [ ] Register routes in `cmd/api/main.go`
- [ ] Write unit tests for each handler
- [ ] Run `go build ./...` and `go test ./...`

### Catalog Service
- [ ] Create `internal/handler/catalog_bulk_handler.go`
- [ ] Create `internal/handler/catalog_public_handler.go`
- [ ] Add methods to `internal/handler/catalog_handler.go`
- [ ] Add service methods to `internal/service/catalog_service.go`
- [ ] Add repository queries to `internal/repository/menu_repository.go`
- [ ] Register routes in `cmd/api/main.go`
- [ ] Write unit tests
- [ ] Run build and tests

### Commerce Service
- [ ] Create `internal/handler/inventory_handler.go`
- [ ] Create `internal/handler/delivery_handler.go`
- [ ] Create `internal/handler/customer_order_handler.go`
- [ ] Add service methods to `internal/service/commerce_service.go`
- [ ] Add repository methods
- [ ] Register routes in `cmd/api/main.go`
- [ ] Write unit tests
- [ ] Run build and tests

### Engagement Service
- [ ] Create `internal/handler/chat_bot_handler.go`
- [ ] Create `internal/handler/live_stream_handler.go`
- [ ] Create `internal/handler/support_chat_handler.go`
- [ ] Create `internal/handler/support_ticket_handler.go`
- [ ] Create `internal/handler/social_handler.go`
- [ ] Create `internal/handler/recommendation_handler.go`
- [ ] Add service methods to `internal/service/engagement_service.go`
- [ ] Register routes in `cmd/api/main.go`
- [ ] Write unit tests
- [ ] Run build and tests

### Platform-Lib Service
- [ ] Create `internal/handler/cache_ops_handler.go`
- [ ] Create `internal/service/cache_service.go`
- [ ] Add CacheOps routes in `cmd/api/main.go` with ADMIN middleware
- [ ] Write unit tests
- [ ] Run build and tests

### Identity Service
- [ ] Create `internal/model/model.go` (already done)
- [ ] Create `internal/handler/identity_handler.go`
- [ ] Create `internal/handler/jwks_handler.go`
- [ ] Create `internal/handler/key_rotation_handler.go`
- [ ] Add service methods to `internal/service/identity_service.go`
- [ ] Add repository methods
- [ ] Register routes in `cmd/api/main.go`
- [ ] Write unit tests
- [ ] Run build and tests

### Auth Service
- [ ] Create `internal/handler/jwks_handler.go`
- [ ] Create `internal/handler/key_rotation_handler.go`
- [ ] Add service methods to `internal/service/auth_service.go`
- [ ] Register routes in `cmd/api/main.go`
- [ ] Write unit tests
- [ ] Run build and tests

### Notification Service
- [ ] Add template handlers to `internal/handler/http/notification_handler.go`
- [ ] Add channel endpoints
- [ ] Add service methods
- [ ] Register routes
- [ ] Write unit tests
- [ ] Run build and tests

### Tenant Service
- [ ] Create `internal/handler/http/tenant_handler.go`
- [ ] Create service layer
- [ ] Create repository layer
- [ ] Register HTTP routes in `cmd/api/main.go`
- [ ] Write unit tests
- [ ] Run build and tests

### Gateway Service
- [ ] Add service discovery routes to `internal/handler/gateway_handler.go`
- [ ] Add service methods to `internal/service/gateway_service.go`
- [ ] Register routes in `cmd/api/main.go`
- [ ] Write unit tests
- [ ] Run build and tests

---

## SECTION 5: VERIFICATION CHECKLIST

### Build Verification
- [ ] `go build ./...` passes for all services
- [ ] `go vet ./...` passes for all services
- [ ] No unused imports or variables

### Test Verification
- [ ] `go test ./...` passes for all services
- [ ] Test coverage >= 95% for new code
- [ ] Integration tests pass against test database

### API Verification
- [ ] All new endpoints return correct HTTP status codes
- [ ] All new endpoints return correct JSON structure
- [ ] Error handling returns appropriate status codes (400, 404, 500)
- [ ] Authentication and authorization work correctly

### Deployment Verification
- [ ] Services start without errors
- [ ] Health check endpoints return 200
- [ ] Routes are registered correctly
- [ ] No route conflicts

---

**Document Version:** 1.0  
**Next Review:** Upon completion of all checklist items
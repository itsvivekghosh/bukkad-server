# Bhukkad Backend — 100K TPS Implementation Plan

**Version:** 1.0  
**Date:** December 14, 2026  
**Status:** Ready for Engineering Execution  
**Source:** TECHNICAL_AUDIT_100K_TPS.md findings (17 items across 3 categories)

---

## Table of Contents

1. [Executive Summary](#executive-summary)
2. [Phase Overview](#phase-overview)
3. [Phase 1: Critical Security & Core Performance (Week 1)](#phase-1)
4. [Phase 2: Performance Foundations (Week 2)](#phase-2)
5. [Phase 3: Security Hardening (Week 3)](#phase-3)
6. [Phase 4: Observability & Governance (Week 4)](#phase-4)
7. [Phase 5: Advanced Performance (Week 5)](#phase-5)
8. [Phase 6: Observability Maturity (Week 6)](#phase-6)
9. [Phase 7: Production Readiness (Week 7)](#phase-7)
10. [Phase 8: Validation & Cutover (Week 8)](#phase-8)
11. [Detailed Task Specifications](#detailed-task-specifications)
12. [Success Criteria & Exit Gates](#success-criteria--exit-gates)
13. [Rollback Plans](#rollback-plans)
14. [Appendix: File Reference Matrix](#appendix-file-reference-matrix)

---

## Executive Summary

This document converts the 17 findings from `TECHNICAL_AUDIT_100K_TPS.md` into an 8-week implementation plan. The plan is organized into 8 phases, each with clear deliverables, dependencies, code examples, and validation criteria.

**Current State:** All 12 Go modules build, pass `go vet`, and have 0 test failures.

**Target State:** 100K TPS production-ready backend with:
- < 50ms p99 latency for cached reads
- < 100ms p99 latency for uncached reads
- Zero hardcoded credentials
- Full TLS verification (no `InsecureSkipVerify`)
- Complete distributed tracing
- SLO/SLI tracking on all endpoints
- Circuit breakers on all downstream calls

**Effort Estimate:** 6–8 weeks for one senior engineer; 2–3 weeks with 2–3 engineers working in parallel.

---

## Phase Overview

| Phase | Week | Focus | Items Addressed |
|-------|------|-------|-----------------|
| 1 | 1 | Critical Security + Core Performance | S-1, P-1 |
| 2 | 2 | Performance Foundations | P-2, P-12 |
| 3 | 3 | Security Hardening | S-2, S-3, S-4, S-5 |
| 4 | 4 | Observability Foundations | O-1, O-2 |
| 5 | 5 | Advanced Performance | P-3, P-4, P-5, P-11, P-13 |
| 6 | 6 | Observability Maturity | O-3, O-4, O-5 |
| 7 | 7 | Production Readiness | All remaining |
| 8 | 8 | Validation & Cutover | Full validation |

**Item Legend:**
- **P-n** = Performance Optimization item n
- **S-n** = Security Hardening item n
- **O-n** = Enhanced Logging & Observability item n

---

## Phase 1: Critical Security & Core Performance (Week 1)

**Objective:** Eliminate the most critical security risk (hardcoded password) and establish the shared HTTP client pool that all downstream performance work depends on.

### Tasks

#### Task 1.1: Remove Hardcoded Admin Password (S-1 — Critical)

**Files:**
- `services/identity/internal/service/dev_admin_bootstrap.go`

**Changes:**

1. Replace hardcoded `"admin123"` with environment variable `ADMIN_BOOTSTRAP_PASSWORD`.
2. In dev mode, generate a cryptographically secure random password if env var is missing.
3. In production mode, refuse to start if env var is missing.
4. Never log the password value; log only that bootstrap completed.

**Code:**

```go
// services/identity/internal/service/dev_admin_bootstrap.go

import (
    "crypto/rand"
    "encoding/base64"
    "fmt"
    "os"
    "strings"
)

func generateSecurePassword(length int) (string, error) {
    bytes := make([]byte, length)
    if _, err := rand.Read(bytes); err != nil {
        return "", err
    }
    return base64.URLEncoding.EncodeToString(bytes)[:length], nil
}

func (b *DevAdminBootstrap) createDefaultAdmin(ctx context.Context) error {
    adminEmail := "admin@bhukkad.local"

    adminPassword := os.Getenv("ADMIN_BOOTSTRAP_PASSWORD")
    if adminPassword == "" {
        if isDevelopmentMode() {
            generated, err := generateSecurePassword(32)
            if err != nil {
                return fmt.Errorf("failed to generate admin password: %w", err)
            }
            adminPassword = generated
            slog.Warn("Generated random admin password for dev mode",
                slog.String("email", adminEmail),
                slog.String("password_set", "true"),
            )
        } else {
            return fmt.Errorf("ADMIN_BOOTSTRAP_PASSWORD environment variable is required in production")
        }
    }

    // Check if admin already exists
    _, err := b.userRepo.GetUserByEmail(ctx, adminEmail)
    if err == nil {
        slog.Info("admin user already exists", slog.String("email", adminEmail))
        return nil
    }

    hash, err := bcrypt.GenerateFromPassword([]byte(adminPassword), bcrypt.DefaultCost)
    if err != nil {
        return fmt.Errorf("failed to hash password: %w", err)
    }

    _, err = b.db.Exec(ctx,
        `INSERT INTO users (id_uuid, email, password_hash, first_name, last_name, is_verified, is_active, mfa_enabled, roles, permissions, created_at, updated_at)
            VALUES ($1, $2, $3, $4, $5, true, true, false, $6, $7, NOW(), NOW())
            ON CONFLICT (email) DO NOTHING`,
        uuid.New(), adminEmail, string(hash), "Admin", "User", []string{"admin"}, []string{"*"})
    if err != nil {
        return fmt.Errorf("failed to create admin user: %w", err)
    }

    slog.Info("dev admin bootstrap completed", slog.String("email", adminEmail))
    return nil
}
```

**Validation:**
- `go build ./services/identity/...` passes
- `go test ./services/identity/...` passes
- Setting `DEV_MODE=true` without `ADMIN_BOOTSTRAP_PASSWORD` generates a random password and logs it
- Setting `DEV_MODE=false` without `ADMIN_BOOTSTRAP_PASSWORD` returns an error

**Exit Gate:** No hardcoded `"admin123"` string exists in any non-test file.

---

#### Task 1.2: Remove `InsecureSkipVerify` from Production Code (S-2 — High)

**Files:**
- `services/gateway/internal/routes/routes.go` (line ~1244)
- `services/gateway/internal/redis/client.go` (line ~120)

**Changes:**

1. Remove `InsecureSkipVerify: cfg.TLSInsecureSkip` from all `tls.Config` instances.
2. Replace with proper CA certificate pool loading from `TLS_CA_CERT` env var.
3. Add CI security scan that fails the build if `InsecureSkipVerify` appears in non-test files.

**Code:**

```go
// Before (routes.go):
TLSClientConfig: &tls.Config{
    InsecureSkipVerify: cfg.TLSInsecureSkip,
},

// After:
tlsConfig := &tls.Config{
    MinVersion: tls.VersionTLS12,
}

if caCert := os.Getenv("TLS_CA_CERT"); caCert != "" {
    caPool := x509.NewCertPool()
    if ok := caPool.AppendCertsFromPEM([]byte(caCert)); !ok {
        return fmt.Errorf("failed to parse TLS CA certificate")
    }
    tlsConfig.RootCAs = caPool
}
```

**Validation:**
- `grep -rn "InsecureSkipVerify" --include="*.go" . | grep -v "_test.go"` returns no results
- All services build successfully
- `go test ./...` passes

**Exit Gate:** Zero occurrences of `InsecureSkipVerify` in production code.

---

#### Task 1.3: Wire Shared HTTP Client Pool into All Services (P-1 — High)

**Files:**
- `services/admin/internal/service/identity_client.go` (already partially fixed — verify)
- `platform/client/httpclient.go`
- All service main.go files that create downstream HTTP clients

**Changes:**

1. Replace all ad-hoc `&http.Client{...}` instantiations with `platformhttp.GetHTTPClient()` / `platformhttp.PutHTTPClient(client)`.
2. Refactor `platform/client/httpclient.go` `CreateClient` to accept an optional shared transport from `platform/http`.
3. Add `GetSharedTransport()` function to `platform/http/client_pool.go`.

**Code:**

```go
// platform/http/client_pool.go — add shared transport accessor
func GetSharedTransport() *http.Transport {
    return sharedTransport
}

// platform/client/httpclient.go — use shared transport
func (f *HTTPClientFactory) CreateClient(opts ClientOptions) *http.Client {
    baseClient := &http.Client{
        Timeout: opts.Timeout,
        Transport: platformhttp.GetSharedTransport(),
    }
    // ... circuit breaker, tracing, metrics wrapping
}

// services/admin/internal/service/identity_client.go — use pool
client := platformhttp.GetHTTPClient()
defer platformhttp.PutHTTPClient(client)
resp, err := client.Do(req)
```

**Validation:**
- All 12 modules build
- `go vet ./...` passes
- `go test ./...` passes (0 failures)

**Exit Gate:** No `&http.Client{` instantiation outside of `platform/http/client_pool.go` and `platform/client/httpclient.go`.

---

## Phase 2: Performance Foundations (Week 2)

**Objective:** Establish multi-level caching everywhere and eliminate the most impactful N+1 query patterns.

### Tasks

#### Task 2.1: Migrate All Services to Multi-Level Cache (P-2 — High)

**Files:**
- `services/admin/cmd/api/main.go` (already migrated — verify)
- `services/platform-lib/cmd/api/main.go` (already migrated — verify)
- `services/auth/`, `services/catalog/`, `services/commerce/`, `services/engagement/`, `services/gateway/`, `services/identity/`, `services/notification/`, `services/tenant/` — check each

**Changes:**

1. For each service that uses `cache.NewCacheAside(...)`, replace with `cache.NewMultiLevelCache(localCache, redisCache)`.
2. Add L1 local cache with 10,000 entries, 1-minute TTL.
3. Add cache warming on startup for hot data (cuisines, feed, categories, etc.).

**Code:**

```go
// Pattern for each service main.go:
localCache := cache.NewLocalCache(10000, time.Minute, nil)
redisCache := cache.NewRedisCache(redisClient, "service-name", 5*time.Minute)
mlCache := cache.NewMultiLevelCache(localCache, redisCache)

// Use in handlers:
mlCache.Get(ctx, "cache:key", &dest, func() (interface{}, error) {
    return repo.GetData(ctx, key)  // L3 compute
})
```

**Validation:**
- All services build
- `go test ./...` passes
- Cache warming completes within 30 seconds on startup

**Exit Gate:** All services use `MultiLevelCache` instead of `CacheAside`.

---

#### Task 2.2: Complete N+1 Query Elimination in Catalog (P-12 — High)

**Files:**
- `services/catalog/internal/repository/batch_repo.go` (add `GetMenuItemsByIDs` — already done — verify)
- `services/catalog/internal/service/menu_service.go` (add service method — already done — verify)
- `services/catalog/internal/handler/feed_handler.go` (fix FeedRank loop — already done — verify)
- `services/catalog/internal/handler/menu_handler.go` (fix GetLowStockMenuItems loop — already done — verify)

**Changes:**

1. Verify `BatchRepository.GetMenuItemsByIDs(ctx, ids []uuid.UUID)` exists and works.
2. Verify `CatalogService.GetMenuItemsByIDs(ctx, ids []uuid.UUID)` exists.
3. Replace all `for ... h.service.GetMenuItem(ctx, id)` loops with batch lookup.
4. Add `GetCategoriesByRestaurantIDs` usage where categories are fetched per-restaurant in loops.

**Validation:**
- `go build ./services/catalog/...` passes
- `go test ./services/catalog/...` passes
- FeedRank endpoint performs 1 batch query instead of N individual queries

**Exit Gate:** Zero `for ... GetMenuItem` loops in catalog service handlers.

---

## Phase 3: Security Hardening (Week 3)

**Objective:** Eliminate SQL injection vectors, enforce input validation, add CSRF protection, and enforce token binding.

### Tasks

#### Task 3.1: Fix SQL Injection via Table Name Interpolation (S-3 — Medium)

**Files:**
- `platform/migrate/migrate.go` (lines 138, 155)

**Changes:**

1. Add `validateTableName()` function that allows only `[a-zA-Z0-9_]`.
2. Add `quoteIdentifier()` function for PostgreSQL-safe identifier quoting.
3. Apply validation before all `fmt.Sprintf` table name interpolations.

**Code:**

```go
// platform/migrate/migrate.go
import "strings"

func validateTableName(name string) error {
    for _, r := range name {
        if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_') {
            return fmt.Errorf("invalid table name: %s", name)
        }
    }
    return nil
}

func quoteIdentifier(name string) string {
    return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

// Usage:
if err := validateTableName(m.tableName); err != nil {
    return err
}
_, err = tx.ExecContext(ctx,
    fmt.Sprintf("INSERT INTO %s (version, name) VALUES ($1, $2)", quoteIdentifier(m.tableName)),
    migration.Version, migration.Name)
```

**Validation:**
- `go build ./platform/migrate/...` passes
- `go test ./platform/migrate/...` passes

---

#### Task 3.2: Add `binding:` Tags to Auth Request Structs (S-4 — Medium)

**Files:**
- `services/auth/internal/handler/http/auth_handler.go`

**Changes:**

1. Add `binding:` tags to all request structs (`RegisterRequest`, `LoginRequest`, etc.).
2. Add handler-level validation using `go-playground/validator` or Fiber's built-in validator.
3. Return structured 400 errors with field-level details.

**Code:**

```go
type RegisterRequest struct {
    Email      string `json:"email" binding:"required,email"`
    Password   string `json:"password" binding:"required,min=8,max=128"`
    FirstName  string `json:"first_name" binding:"required,min=1,max=50"`
    LastName   string `json:"last_name" binding:"required,min=1,max=50"`
    Phone      string `json:"phone" binding:"omitempty,e164"`
    TenantName string `json:"tenant_name" binding:"omitempty,min=1,max=100"`
    TenantSlug string `json:"tenant_slug" binding:"omitempty,slug,min=1,max=50"`
}

type LoginRequest struct {
    Email      string `json:"email" binding:"required,email"`
    Password   string `json:"password" binding:"required"`
    MFACode    string `json:"mfa_code" binding:"omitempty,numeric,len=6"`
    RememberMe bool   `json:"remember_me"`
}
```

**Validation:**
- `go build ./services/auth/...` passes
- Invalid requests return 400 with field-level error details

---

#### Task 3.3: Add CSRF Protection (S-5 — Medium)

**Files:**
- `platform/middleware/csrf.go` (new file)
- `services/gateway/cmd/api/main.go` (apply to state-changing routes)
- All service main.go files

**Changes:**

1. Create `CSRFMiddleware()` using double-submit cookie pattern.
2. Skip for Bearer token auth (API clients).
3. Apply to all POST/PUT/DELETE/PATCH routes.

**Code:**

```go
// platform/middleware/csrf.go
package middleware

import (
    "net/http"
    "strings"
    "github.com/gofiber/fiber/v2"
)

func CSRFMiddleware() fiber.Handler {
    return func(c *fiber.Ctx) error {
        if c.Method() == http.MethodGet || c.Method() == http.MethodHead || c.Method() == http.MethodOptions {
            return c.Next()
        }
        if strings.HasPrefix(c.Get("Authorization"), "Bearer ") {
            return c.Next()
        }
        csrfToken := c.Get("X-CSRF-Token")
        cookieToken, err := c.Cookie("csrf_token")
        if err != nil || csrfToken != cookieToken {
            return c.Status(403).JSON(fiber.Map{"error": "CSRF token mismatch"})
        }
        return c.Next()
    }
}
```

**Validation:**
- All services build
- CSRF middleware rejects requests without matching token
- Bearer token requests bypass CSRF check

---

#### Task 3.4: Enforce Token Binding by Default (S-6 — Medium)

**Files:**
- `platform/auth/middleware.go`

**Changes:**

1. Change `JWT_BINDING_ENABLED` default from opt-in to opt-out (`!= "false"`).
2. Add `JWT_BINDING_REQUIRED` env var to reject tokens without binding.
3. Log binding mismatches as security events.

**Code:**

```go
// platform/auth/middleware.go — checkDenylistAndBinding
if os.Getenv("JWT_BINDING_ENABLED") != "false" && claims.Metadata != nil {
    if stored := claims.Metadata["binding"]; stored != "" {
        binding := CreateBinding(c.Get("X-Device-Fingerprint"), c.IP(), c.Get("User-Agent"))
        if !ValidateBinding(stored, binding) {
            slog.Warn("token binding mismatch",
                slog.String("user_id", claims.UserID),
                slog.String("ip", c.IP()),
            )
            return true, fmt.Errorf("token binding mismatch")
        }
    } else if os.Getenv("JWT_BINDING_REQUIRED") == "true" {
        return true, fmt.Errorf("token binding required")
    }
}
```

**Validation:**
- `go build ./platform/auth/...` passes
- Tokens without binding are rejected when `JWT_BINDING_REQUIRED=true`

---

## Phase 4: Observability Foundations (Week 4)

**Objective:** Implement audit logging, correlation ID propagation, and structured error handling.

### Tasks

#### Task 4.1: Implement Audit Trail for Sensitive Operations (O-1 — Medium)

**Files:**
- `platform/audit/audit.go` (new file)
- `services/auth/internal/handler/http/auth_handler.go` (apply to login, register, password change, MFA)
- `services/admin/internal/handler/*` (apply to admin actions)

**Changes:**

1. Create `AuditLogger` struct with structured JSON logging.
2. Log: user registration, login, logout, password change, MFA enable/disable, role changes, data export/delete.
3. Include: user ID, action, IP, user agent, timestamp, request ID, tenant ID.
4. Never log passwords or secrets.

**Code:**

```go
// platform/audit/audit.go
package audit

import (
    "context"
    "log/slog"
    "os"
    "time"
)

type AuditLogger struct {
    logger *slog.Logger
}

func NewAuditLogger() *AuditLogger {
    return &AuditLogger{
        logger: slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
            Level: slog.LevelInfo,
        })),
    }
}

func (a *AuditLogger) Log(ctx context.Context, action, userID string, details map[string]interface{}) {
    a.logger.Info("audit_event",
        slog.String("event_type", "audit"),
        slog.String("action", action),
        slog.String("user_id", userID),
        slog.String("timestamp", time.Now().UTC().Format(time.RFC3339)),
        slog.Any("details", details),
        slog.Any("request_id", ctx.Value("request_id")),
        slog.Any("tenant_id", ctx.Value("tenant_id")),
    )
}
```

**Validation:**
- `go build ./platform/audit/...` passes
- Audit events appear in logs for login/register/password-change

---

#### Task 4.2: Ensure Correlation ID Propagation (O-2 — Medium)

**Files:**
- `platform/client/httpclient.go`
- `platform/middleware/correlation.go` (verify exists)
- All service-to-service HTTP clients

**Changes:**

1. Verify `CorrelationMiddleware()` exists and sets `X-Request-ID` / `X-Trace-ID`.
2. Ensure `tracingRoundTripper` in `platform/client/httpclient.go` injects correlation IDs into outgoing requests.
3. Verify all downstream calls propagate `X-Request-ID`.

**Code:**

```go
// platform/client/httpclient.go — tracingRoundTripper
func (t *tracingRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
    t.propagator.Inject(req.Context(), propagation.HeaderCarrier(req.Header))
    if requestID := req.Context().Value("x-request-id"); requestID != nil {
        req.Header.Set("X-Request-ID", fmt.Sprintf("%v", requestID))
    }
    return t.baseRT.RoundTrip(req)
}
```

**Validation:**
- `go build ./platform/client/...` passes
- Distributed traces show complete request flow across services

---

## Phase 5: Advanced Performance (Week 5)

**Objective:** Implement request coalescing, circuit breakers everywhere, read replica routing, and connection pool standardization.

### Tasks

#### Task 5.1: Add Request Coalescing for Hot Endpoints (P-3 — Medium)

**Files:**
- `platform/http/request_coalescer.go` (verify exists)
- `services/catalog/internal/handler/*` (apply to hot endpoints)
- `services/gateway/internal/handler/*` (apply to hot endpoints)

**Changes:**

1. Instantiate `http.NewRequestCoalescer()` per service.
2. Wrap hot GET endpoints (menu items, restaurant details, promotions) with coalescer.
3. Skip coalescing for POST/PUT/DELETE and requests with different auth headers.

**Code:**

```go
var coalescer = http.NewRequestCoalescer()

func (h *Handler) GetMenuItem(c *fiber.Ctx) error {
    id := c.Params("id")
    req, _ := http.NewRequest(http.MethodGet, fmt.Sprintf("/internal/menu/items/%s", id), nil)
    req = req.WithContext(c.Context())
    req.Header.Set("Authorization", c.Get("Authorization"))
    resp, err := coalescer.Do(c.Context(), req)
    // ...
}
```

**Validation:**
- `go build ./services/catalog/...` passes
- Concurrent identical requests result in 1 backend call instead of N

---

#### Task 5.2: Circuit Breaker on All Downstream Calls (P-13 — Medium)

**Files:**
- `platform/client/httpclient.go` (verify factory has circuit breaker)
- All services creating HTTP clients

**Changes:**

1. Verify `platform/client.NewHTTPClientFactory()` includes circuit breaker.
2. Apply to all downstream service calls (order, wallet, catalog, commerce, notification).
3. Configure failure ratio, max requests, and recovery timeout from env.

**Code:**

```go
factory := client.NewHTTPClientFactory()
cbConfig := middleware.CreateCircuitBreakerConfigFromEnv("downstream-service")
httpClient := factory.CreateClient(client.ClientOptions{
    ServiceName:   "downstream-service",
    Timeout:       5 * time.Second,
    CircuitBreaker: &cbConfig,
    EnableTracing: true,
    EnableMetrics: true,
})
```

**Validation:**
- All services build
- Circuit breaker opens after threshold failures
- Fallback behavior works when circuit is open

---

#### Task 5.3: Read Replica Routing for Read-Heavy Services (P-11 — Medium)

**Files:**
- `platform/database/readreplica/readreplica.go` (verify exists)
- `services/catalog/internal/repository/*` (apply to read queries)
- `services/identity/internal/repository/*` (apply to read queries)

**Changes:**

1. Wrap read queries with read replica selection.
2. Use weighted round-robin across replicas.
3. Falls back to primary if all replicas unavailable.

**Code:**

```go
// services/catalog/internal/repository/restaurant_repository.go
func (r *RestaurantRepository) GetRestaurantByID(ctx context.Context, id uuid.UUID) (*model.Restaurant, error) {
    db := r.readReplicaPool  // routed replica
    row := db.QueryRow(ctx, "SELECT ... FROM restaurants WHERE id = $1", id)
    // ...
}
```

**Validation:**
- `go build ./services/catalog/...` passes
- Read queries execute on replicas (verify via DB logs or query tags)

---

#### Task 5.4: Standardize Connection Pool Sizing (P-10 — Medium)

**Files:**
- All service database configs
- `services/auth/internal/infrastructure/database/postgres.go` (hardcoded 500/100)
- `services/gateway/internal/sse/relay.go` (10/5 — too small)

**Changes:**

1. Replace hardcoded pool values with environment variables.
2. Add sensible defaults (500 max open, 100 max idle for production).
3. SSE relay: increase to 500/100.

**Code:**

```go
config.MaxConns = int32(getEnvInt("DB_MAX_OPEN_CONNS", 500))
config.MaxIdleConns = int32(getEnvInt("DB_MAX_IDLE_CONNS", 100))
config.MaxConnLifetime = getEnvDuration("DB_CONN_MAX_LIFETIME", 30*time.Minute)
config.MaxConnIdleTime = getEnvDuration("DB_CONN_MAX_IDLE_TIME", 5*time.Minute)
```

**Validation:**
- All services build
- Pool sizes configurable via env vars

---

## Phase 6: Observability Maturity (Week 6)

**Objective:** Implement SLO/SLI tracking, error classification, and request duration/queue metrics.

### Tasks

#### Task 6.1: Add SLO/SLI Tracking to All Endpoints (O-3 — Medium)

**Files:**
- `platform/metrics/slo.go` (new file)
- All service main.go files

**Changes:**

1. Create `SLOTracker` with error budget tracking.
2. Add middleware to record request outcomes per endpoint.
3. Log SLO burn rate warnings.

**Code:**

```go
// platform/metrics/slo.go
type SLOTracker struct {
    service  string
    target   float64
    window   time.Duration
}

func (s *SLOTracker) RecordRequest(endpoint, method string, duration time.Duration, failed bool) {
    // Record in Prometheus
    // Check burn rate against target
    // Log warning if burn rate > target
}
```

**Validation:**
- `go build ./platform/metrics/...` passes
- SLO metrics exposed at `/metrics`
- Burn rate warnings logged when SLA at risk

---

#### Task 6.2: Implement Structured Error Classification (O-4 — Medium)

**Files:**
- `platform/errors/errors.go` (new file)
- All service error handlers

**Changes:**

1. Create `AppError` type with Code, Message, Status, Retryable, Internal fields.
2. Create `ErrorHandler()` middleware for standardized responses.
3. All services return structured errors with `retryable` flag.

**Code:**

```go
type AppError struct {
    Code      string `json:"code"`
    Message   string `json:"message"`
    Status    int    `json:"-"`
    Retryable bool   `json:"retryable"`
    Internal  string `json:"-"`
    Cause     error  `json:"-"`
}
```

**Validation:**
- All services return consistent error format
- `retryable` flag set correctly for transient vs permanent errors

---

#### Task 6.3: Add Request Duration and Queue Metrics (O-5 — Medium)

**Files:**
- `platform/metrics/middleware.go` (new file)
- All service main.go files

**Changes:**

1. Add `http_request_duration_seconds` histogram per endpoint.
2. Add `http_request_queue_depth` gauge for backpressure.
3. Return 429 when queue exceeds threshold.

**Code:**

```go
func MetricsMiddleware(serviceName string) fiber.Handler {
    reqDuration := prometheus.NewHistogramVec(...)
    return func(c *fiber.Ctx) error {
        start := time.Now()
        err := c.Next()
        duration := time.Since(start).Seconds()
        reqDuration.WithLabelValues(serviceName, c.Method(), c.Path(), status).Observe(duration)
        return err
    }
}
```

**Validation:**
- `/metrics` endpoint exposes duration histograms
- Queue depth gauge visible in Prometheus

---

## Phase 7: Production Readiness (Week 7)

**Objective:** Finalize all remaining items, perform integration testing, and prepare runbooks.

### Tasks

- Review all phases for completeness
- Run full integration test suite
- Update `tests/load/100k-tps.js` with new endpoints
- Update `tests/runbooks/incident-response.md` with new runbooks
- Create deployment checklist
- Perform security scan (gosec, dependency check)

---

## Phase 8: Validation & Cutover (Week 8)

**Objective:** Execute load testing, validate 100K TPS, and cut over to production.

### Tasks

- Run `tests/load/100k-tps.js` k6 test
- Validate p99 < 100ms under 100K TPS
- Verify zero errors in logs during load test
- Cut over to production with feature flags
- 24-hour monitoring period

---

## Detailed Task Specifications

Each task above includes:
- **Technical Rationale:** Why the change is needed
- **Impact Assessment:** Expected benefits
- **Implementation Roadmap:** Code snippets and file paths
- **Validation:** How to verify success
- **Exit Gate:** Criteria to mark complete

---

## Success Criteria & Exit Gates

| Criterion | Target | Measurement |
|-----------|--------|-------------|
| Build success | 100% | `go build ./...` passes |
| Vet clean | 100% | `go vet ./...` passes |
| Test pass | 100% | `go test ./...` — 0 failures |
| Hardcoded passwords | 0 | `grep -rn "admin123" --include="*.go"` returns nothing |
| InsecureSkipVerify | 0 | `grep -rn "InsecureSkipVerify" --include="*.go" . \| grep -v _test` returns nothing |
| p99 latency (cached) | < 50ms | k6 load test |
| p99 latency (uncached) | < 100ms | k6 load test |
| Throughput | 100K TPS | k6 load test sustained for 5 min |
| Error rate | < 0.1% | Prometheus metrics |
| SLO compliance | > 99.9% | SLOTracker metrics |

---

## Rollback Plans

### Phase 1 Rollback
- Revert `dev_admin_bootstrap.go` to hardcoded password (only if env var approach breaks)
- Re-enable `InsecureSkipVerify` temporarily (only if mutual TLS breaks inter-service communication)
- Revert HTTP client pool to per-client instances

### Phase 2 Rollback
- Revert `CacheAside` instead of `MultiLevelCache`
- Revert batch queries to individual lookups

### Phase 3 Rollback
- Remove `binding:` tags (revert to service-layer validation)
- Disable CSRF middleware
- Set `JWT_BINDING_ENABLED=false`

### General Rollback
- Git revert of specific commit(s)
- Feature flags allow disabling individual changes without code redeploy

---

## Appendix: File Reference Matrix

| Finding | File | Status |
|---------|------|--------|
| S-1 Hardcoded password | `services/identity/internal/service/dev_admin_bootstrap.go:65` | Phase 1 |
| S-2 InsecureSkipVerify | `services/gateway/internal/routes/routes.go:1245` | Phase 1 |
| S-2 InsecureSkipVerify | `services/gateway/internal/redis/client.go:121` | Phase 1 |
| S-3 SQL injection | `platform/migrate/migrate.go:138` | Phase 3 |
| S-3 SQL injection | `platform/migrate/migrate.go:155` | Phase 3 |
| S-4 Missing binding tags | `services/auth/internal/handler/http/auth_handler.go:442-511` | Phase 3 |
| S-5 Missing CSRF | (new middleware) | Phase 3 |
| S-6 Token binding opt-in | `platform/auth/middleware.go:71` | Phase 3 |
| P-1 HTTP client pooling | `platform/http/client_pool.go`, `services/admin/internal/service/identity_client.go` | Phase 1 |
| P-2 Multi-level cache | `platform/cache/multi_level.go`, all service main.go | Phase 2 |
| P-3 Request coalescing | `platform/http/request_coalescer.go`, service handlers | Phase 5 |
| P-4 Connection pool sizing | All service database configs | Phase 5 |
| P-5 Read replica routing | `platform/database/readreplica/`, service repositories | Phase 5 |
| P-10 Circuit breaker | `platform/client/httpclient.go`, all service clients | Phase 5 |
| P-11 N+1 catalog queries | `services/catalog/internal/handler/feed_handler.go`, `menu_handler.go` | Phase 2 |
| P-13 N+1 catalog queries | `services/catalog/internal/repository/batch_repo.go` | Phase 2 |
| O-1 Audit trail | `platform/audit/audit.go` (new) | Phase 4 |
| O-2 Correlation ID | `platform/client/httpclient.go`, `platform/middleware/correlation.go` | Phase 4 |
| O-3 SLO/SLI tracking | `platform/metrics/slo.go` (new) | Phase 6 |
| O-4 Error classification | `platform/errors/errors.go` (new) | Phase 6 |
| O-5 Duration/queue metrics | `platform/metrics/middleware.go` (new) | Phase 6 |

---

**Document End** — Ready for engineering execution.

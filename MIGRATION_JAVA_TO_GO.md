# Bhukkad Backend: Java to Go Migration Documentation

> **Document Version:** 1.0  
> **Date:** November 2026  
> **Author:** Platform Engineering Team  
> **Scope:** All 7 services in the bhukkad backend-server repository

---

## Table of Contents

1. [Executive Summary](#executive-summary)
2. [Service Inventory & Architecture Overview](#service-inventory--architecture-overview)
3. [Migration Strategy Overview](#migration-strategy-overview)
4. [Phase 0: Foundation & Prerequisites](#phase-0-foundation--prerequisites)
5. [Phase 1: Platform Library (platform-lib)](#phase-1-platform-library-platform-lib)
6. [Phase 2: Gateway Service](#phase-2-gateway-service)
7. [Phase 3: Identity Service](#phase-3-identity-service)
8. [Phase 4: Catalog Service](#phase-4-catalog-service)
9. [Phase 5: Commerce Service](#phase-5-commerce-service)
10. [Phase 6: Engagement Service](#phase-6-engagement-service)
11. [Phase 7: Admin Service](#phase-7-admin-service)
12. [Data Migration Strategy](#data-migration-strategy)
13. [API Contract Mapping](#api-contract-mapping)
14. [Testing Strategy](#testing-strategy)
15. [Deployment & Rollout Plan](#deployment--rollout-plan)
16. [Rollback Plan](#rollback-plan)
17. [Risk Assessment & Mitigation](#risk-assessment--mitigation)
18. [Timeline Estimate](#timeline-estimate)
19. [Appendix: Go Module Structure Template](#appendix-go-module-structure-template)

---

<a name="executive-summary"></a>
## 1. Executive Summary

### Current State
- **8 Maven modules** across the backend-server repository
- **~1,719 Java files** / **~160,000 lines of code**
- **Spring Boot 3.x** framework stack
- **PostgreSQL 16** database with Flyway migrations
- **Redis** for caching and locking (ShedLock)
- **Kafka** for event streaming
- **OpenTelemetry** for distributed tracing
- **AWS SDK v2** for cloud services

### Target State
- **8 Go microservices** with shared Go module for platform functionality
- **Go 1.23+** standard library + select libraries
- **Same PostgreSQL 16** database (schema preserved, Flyway migration SQL retained)
- **Redis** for caching and locking
- **Kafka** for event streaming (Sarama/Franz-go client)
- **OpenTelemetry** for distributed tracing
- **AWS SDK v2 for Go** for cloud services

### Migration Approach: Strangler Fig Pattern
The migration follows the **Strangler Fig pattern** where:
1. New Go services are built alongside existing Java services
2. Traffic is incrementally routed via the Gateway
3. Each service is independently deployable and verifiable
4. Java services are decommissioned after their Go replacement is verified

---

<a name="service-inventory--architecture-overview"></a>
## 2. Service Inventory & Architecture Overview

### 2.1 Service Catalog

| Service | Module Name | Description | Java Files | Approx. LoC | Complexity |
|---------|------------|-------------|------------|-------------|------------|
| platform-lib | `platform-lib` | Shared platform library (JWT, async, async, web client, scan, error model) | 330 | ~12,000 | ⭐⭐⭐⭐⭐ |
| gateway | `gateway` | Edge gateway (Spring Cloud Gateway, rate limiting, hedging, cache) | 26 | ~4,000 | ⭐⭐⭐ |
| identity | `identity` | Authentication, authorization, users, addresses, MFA | 117 | ~9,000 | ⭐⭐⭐⭐ |
| catalog | `catalog` | Restaurants, menus, cuisines, search, Elasticsearch sync | 138 | ~11,000 | ⭐⭐⭐⭐ |
| commerce | `commerce` | Orders, payments, wallets, delivery, saga orchestration | 266 | ~20,000 | ⭐⭐⭐⭐⭐ |
| engagement | `engagement` | Social, loyalty, referrals, surveys, notifications, realtime | 220 | ~17,000 | ⭐⭐⭐⭐ |
| admin | `admin` | Analytics, fraud scoring, audit, experiments, support tickets | 97 | ~7,000 | ⭐⭐⭐ |

### 2.2 Dependency Graph

```
┌─────────────────┐
│   platform-lib  │  (Foundation: JWT, async, web client, error model, scan)
└────────┬────────┘
         │
    ┌────┴────┬─────────┬──────────┬─────────┬──────────┐
    │ gateway   │ identity│ catalog  │ commerce│ engagement│ admin │
    │ (Edge)    │ (AuthN) │ (Catalog)│ (Orders)| (Social)  │ (Ops) │
    └───────────┴─────────┴──────────┴─────────┴──────────┴─────────┘
```

### 2.3 Key Technologies per Service

| Service | Key Java Dependencies | Go Equivalents |
|---------|----------------------|----------------|
| platform-lib | Spring AOP, WebFlux, Resilience4j, AWS SDK (27 services), OpenTelemetry, Jackson, Lombok, MapStruct | chi/fiber, go-redis, sarama, aws-sdk-go-v2, opentelemetry-go, encoding/json |
| gateway | Spring Cloud Gateway, Reactor Netty, Resilience4j, Spring Cloud LoadBalancer | chi/fasthttp, go-redis, gobreaker, go-redis |
| identity | Spring Security OAuth2, JPA, Flyway, BCrypt, Nimbus JWT, ShedLock, WebFlux | golang-jwt, pgx, bcrypt, sqlc, Kafka sarama, Redis |
| catalog | Spring Data JPA, Elasticsearch Java, Spring Kafka, Flyway, MapStruct, Redis, Caffeine | pgx, elastic-go, sarama, Flyway Go, go-redis, caffeine-go |
| commerce | Resilience4j, Spring Kafka, WebSocket, OSRM HTTP client, Flyway, MapStruct | sarama, gorilla/websocket, osrm-go, pgx, Flyway Go |
| engagement | Caffeine, Spring Mail, Spring Kafka, WebSocket | caffeine-go, gomail, sarama, gorilla/websocket |
| admin | Spring Data JPA, Flyway | pgx, Flyway Go |

---

<a name="migration-strategy-overview"></a>
## 3. Migration Strategy Overview

### 3.1 Strangler Fig Pattern

The migration follows the **Strangler Fig pattern** to minimize risk:

1. **Parallel Run**: Go services run alongside Java services
2. **Traffic Splitting**: Gateway routes traffic between Java and Go implementations
3. **Independent Deployment**: Each service can be independently deployed and rolled back
4. **Incremental Migration**: One service at a time, starting with least complex

### 3.2 Migration Order (by complexity & dependency)

| Order | Service | Reason |
|-------|---------|--------|
| 1 | platform-lib | Foundation for all other services |
| 2 | gateway | Entry point; routes traffic between Java/Go |
| 3 | identity | No dependencies on other services; auth needed by all |
| 4 | catalog | Read-heavy; simple domain model |
| 5 | admin | Read-heavy analytics; no external service dependencies |
| 6 | commerce | Complex saga orchestration; depends on identity, catalog |
| 7 | engagement | Complex real-time features; depends on commerce, catalog |

### 3.3 Dual-Running Strategy

During migration:
1. **Java service remains running** and handling traffic
2. **Go service deployed** alongside (canary)
3. **Traffic split**: Gateway routes % of traffic to Go service
4. **Monitoring**: Compare error rates, latency between Java and Go
5. **Full cutover**: Route 100% traffic to Go service
6. **Java service decommissioned**

---

<a name="phase-0-foundation--prerequisites"></a>
## 4. Phase 0: Foundation & Prerequisites

### 4.1 Prerequisites Checklist

```
[ ] Go 1.23+ installed on all developer machines
[ ] Docker & Docker Compose installed
[ ] Kubernetes cluster accessible (for deployment)
[ ] PostgreSQL 16 instance available for testing
[ ] Redis instance available for testing
| Kafka cluster available for testing
[ ] Git repository access with branch protection
[ ] CI/CD pipeline configured for Go (GitHub Actions / GitLab CI)
[ ] SonarQube configured for Go static analysis
[ ] Artifactory/Nexus configured for Go module proxy
```

### 4.2 Go Module Structure

```
backend-server/
├── services/
│   ├── platform-lib/          # Shared Go library
│   │   ├── go.mod
│   │   ├── go.sum
│   │   ├── async/             # Async task processing
│   │   ├── async/             # Async task processing
│   │   ├── web/               # HTTP client, middleware
│   │   ├── security/          # JWT, validation, auth
│   │   ├── outbox/            # Outbox pattern
│   │   ├── saga/              # Saga orchestration
│   │   ├── scan/              # Service scanning
│   │   └── mtls/              # mTLS support
│   │
│   ├── gateway/               # API Gateway service
│   │   ├── go.mod
│   │   ├── cmd/gateway/
│   │   │   └── main.go
│   │   ├── internal/
│   │   │   ├── handler/
│   │   │   ├── middleware/
│   │   │   ├── router/
│   │   │   └── config/
│   │   └── pkg/
│   │
│   ├── identity/              # Identity Service
│   │   ├── go.mod
│   │   ├── cmd/identity/
│   │   │   └── main.go
│   │   ├── internal/
│   │   │   ├── handler/
│   │   │   ├── service/
│   │   │   ├── repository/
│   │   │   └── middleware/
│   │   └── pkg/
│   │
│   ├── catalog/               # Catalog Service
│   │   ├── go.mod
│   │   ├── cmd/catalog/
│   │   │   └── main.go
│   │   ├── internal/
│   │   │   ├── handler/
│   │   │   ├── service/
│   │   │   ├── repository/
│   │   │   └── search/
│   │   └── pkg/
│   │
│   ├── commerce/              # Commerce Service
│   │   ├── go.mod
│   │   ├── cmd/commerce/
│   │   │   └── main.go
│   │   ├── internal/
│   │   │   ├── order/
│   │   │   ├── payment/
│   │   │   ├── delivery/
│   │   │   ├── saga/
│   │   │   └── repository/
│   │   └── pkg/
│   │
│   ├── engagement/            # Engagement Service
│   │   ├── go.mod
│   │   ├── cmd/engagement/
│   │   │   └── main.go
│   │   ├── internal/
│   │   │   ├── social/
│   │   │   ├── growth/
│   │   │   ├── notification/
│   │   │   ├── referral/
│   │   │   ├── survey/
│   │   │   └── realtime/
│   │   └── pkg/
│   │
│   └── admin/                 # Admin Service
│       ├── go.mod
│       ├── cmd/admin/
│       │   └── main.go
│       ├── internal/
│       │   ├── analytics/
│   │   │   ├── fraud/
│   │   │   ├── audit/
│   │   │   └── experiment/
│   │   └── pkg/
│   │
├── docker/
│   ├── docker-compose.yml
│   └── Dockerfile.service
│
├── k8s/
│   ├── base/
│   └── overlays/
│
├── migrations/
│   └── sql/
│
└── scripts/
    ├── migrate-platform-lib.sh
    ├── migrate-gateway.sh
    └── ...
```

### 4.3 Go Module Template (platform-lib)

```go
// go.mod
module com.bhukkad/platform-lib

go 1.23

require (
    github.com/aws/aws-sdk-go-v2 v1.29.0
    github.com/redis/go-redis/v9 v9.5.0
    github.com/segmentio/kafka-go v1.4.0
    go.opentelemetry.io/otel v1.31.0
    go.opentelemetry.io/otel/exporter/otlp v1.31.0
    golang.org/x/crypto v0.21.0
    github.com/golang-jwt/jwt/v5 v5.2.0
)

require (
    github.com/sony/gobreaker v0.5.0
    github.com/patrickmn/go-cache v2.1.0
)
```

---

<a name="phase-1-platform-library-platform-lib"></a>
## 5. Phase 1: Platform Library (platform-lib)

### 5.1 Current Java Implementation

**Files:** 330 Java files (~12,000 LoC)

**Key Components:**
- `AsyncConfig` - Thread pool configuration
- `PlatformWebClientBuilderFactory` - WebClient factory with connection pooling
- `PlatformJwtAuthFilter` - JWT authentication filter
- `PlatformJwtValidator` - JWT validation
- `IdempotencyRecordRepository` - Idempotency record persistence
- `PaymentScopeIdempotencyRepository` - Payment-specific idempotency
- `OutboxClient` - Outbox pattern client
- `PaymentGateway` - Payment gateway abstraction
- `RetryFilter` / `CircuitBreakerFilter` - Resilience patterns
- `AllowFullScan` - Query scan annotation

### 5.2 Go Migration Steps

#### Step 1: Create Go Module Structure

```bash
mkdir -p services/platform-lib/{async,web,security,outbox,saga,scan,mtls,config}
cd services/platform-lib
go mod init com.bhukkad/platform-lib
```

#### Step 2: Implement Core Dependencies

**go.mod:**
```go
module com.bhukkad/platform-lib

go 1.23

require (
    github.com/aws/aws-sdk-go-v2 v1.29.0
    github.com/redis/go-redis/v9 v9.5.0
    github.com/segmentio/kafka-go v1.4.0
    go.opentelemetry.io/otel v1.31.0
    go.opentelemetry.io/otel/exporter/otlp v1.31.0
    golang.org/x/crypto v0.21.0
    github.com/golang-jwt/jwt/v5 v5.2.0
    github.com/sony/gobreaker v0.5.0
    github.com/patrickmn/go-cache v2.1.0
)
```

#### Step 3: Migrate Each Component

| Java Class | Go Equivalent | File | Status |
|------------|--------------|------|--------|
| `AsyncConfig` | `async/pool.go` | Connection pool config | Week 1 |
| `PlatformWebClientBuilderFactory` | `web/client.go` | HTTP client factory | Week 1 |
| `PlatformJwtAuthFilter` | `security/jwt_middleware.go` | JWT middleware | Week 2 |
| `PlatformJwtValidator` | `security/jwt_validator.go` | JWT validation | Week 2 |
| `IdempotencyRecordRepository` | `outbox/idempotency.go` | Idempotency store | Week 2 |
| `PaymentScopeIdempotencyRepository` | `outbox/payment_idempotency.go` | Payment idempotency | Week 2 |
| `OutboxClient` | `outbox/outbox.go` | Outbox pattern | Week 3 |
| `PaymentGateway` | `payment/gateway.go` | Payment gateway interface | Week 3 |
| `RetryFilter` / `CircuitBreakerFilter` | `retry/breaker.go` | Resilience patterns | Week 3 |
| `AllowFullScan` | `scan/allow_scan.go` | Scan annotation equivalent | Week 4 |

#### Step 3.1: Implement JWT Authentication

**security/jwt_validator.go:**
```go
package security

import (
    "context"
    "errors"
    "fmt"
    "time"

    "github.com/golang-jwt/jwt/v5"
)

type Validator struct {
    publicKey  interface{}
    issuer     string
    audience   string
    leeway     time.Duration
}

func NewValidator(publicKeyPEM string, issuer, audience string) (*Validator, error) {
    block, _ := pem.Decode([]byte(publicKeyPEM))
    if block == nil {
        return nil, errors.New("failed to parse PEM block")
    }
    pubKey, err := jwt.ParseRSAPublicKeyFromPEM(block.Bytes)
    if err != nil {
        return nil, err
    }
    return &Validator{
        publicKey: pubKey,
        issuer:    issuer,
        audience:  audience,
        leeway:    1 * time.Minute,
    }, nil
}

func (v *Validator) Validate(tokenString string) (*jwt.Token, error) {
    token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
        if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
            return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
        }
        return v.publicKey, nil
    }, jwt.WithIssuer(v.issuer), jwt.WithAudience(v.audience), jwt.WithLeeway(v.leeway))
    if err != nil {
        return nil, err
    }
    return token, nil
}

func (v *Validator) ValidateAndExtract(tokenString string) (map[string]interface{}, error) {
    token, err := v.Validate(tokenString)
    if err != nil {
        return nil, err
    }
    claims, ok := token.Claims.(jwt.MapClaims)
    if !ok || !token.Valid {
        return nil, errors.New("invalid token")
    }
    return claims, nil
}
```

#### Step 3.2: Implement Outbox Pattern

**outbox/outbox.go:**
```go
package outbox

import (
    "context"
    "database/sql"
    "encoding/json"
    "time"

    _ "github.com/lib/pq"
)

type OutboxEvent struct {
    ID            string    `json:"id"`
    AggregateID   string    `json:"aggregate_id"`
    AggregateType string    `json:"aggregate_type"`
    EventType     string    `json:"event_type"`
    Payload       string    `json:"payload"`
    CreatedAt     time.Time `json:"created_at"`
    ProcessedAt   *time.Time `json:"processed_at,omitempty"`
}

type Client struct {
    db *sql.DB
}

func NewClient(db *sql.DB) *Client {
    return &Client{db: db}
}

func (c *Client) Enqueue(ctx context.Context, aggregateID, aggregateType, eventType string, payload interface{}) error {
    payloadBytes, err := json.Marshal(payload)
    if err != nil {
        return err
    }

    _, err = c.db.ExecContext(ctx, `
        INSERT INTO outbox_events (id, aggregate_id, aggregate_type, event_type, payload, created_at)
        VALUES (gen_random_uuid(), $1, $2, $3, $4, now())
    `, aggregateID, aggregateType, eventType, string(payloadBytes))
    return err
}

func (c *Client) GetUnprocessed(ctx context.Context, limit int) ([]OutboxEvent, error) {
    rows, err := c.db.QueryContext(ctx, `
        SELECT id, aggregate_id, aggregate_type, event_type, payload, created_at
        FROM outbox_events
        WHERE processed_at IS NULL
        ORDER BY created_at
        LIMIT $1
    `, limit)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var events []OutboxEvent
    for rows.Next() {
        var e OutboxEvent
        if err := rows.Scan(&e.ID, &e.AggregateID, &e.AggregateType, &e.EventType, &e.Payload, &e.CreatedAt); err != nil {
            return nil, err
        }
        events = append(events, e)
    }
    return events, nil
}

func (c *Client) MarkProcessed(ctx context.Context, id string) error {
    _, err := c.db.ExecContext(ctx, `
        UPDATE outbox_events SET processed_at = now() WHERE id = $1
    `, id)
    return err
}
```

#### Step 3.3: Implement Circuit Breaker

**retry/breaker.go:**
```go
package retry

import (
    "time"

    "github.com/sony/gobreaker"
)

type CircuitBreaker struct {
    cb *gobreaker.CircuitBreaker
}

func NewCircuitBreaker(name string) *CircuitBreaker {
    settings := gobreaker.Settings{
        Name:          name,
        MaxRequests:   3,
        Interval:      10 * time.Second,
        Timeout:       10 * time.Second,
        ReadyToTrip:   func(counts gobreaker.Counts) bool {
            return counts.ConsecutiveFailures > 3
        },
        OnStateChange: func(name string, from, to gobreaker.State) {
            // Log state change
        },
    }
    return &CircuitBreaker{cb: gobreaker.NewCircuitBreaker(settings)}
}

func (cb *CircuitBreaker) Execute(fn func() (interface{}, error)) (interface{}, error) {
    return cb.cb.Execute(fn)
}
```

#### Step 4: Write Unit Tests

**security/jwt_validator_test.go:**
```go
package security

import (
    "testing"
    "time"
)

func TestValidator_Validate(t *testing.T) {
    validator, err := NewValidator(testPublicKey, "bhukkad-identity", "bhukkad-api")
    if err != nil {
        t.Fatalf("failed to create validator: %v", err)
    }

    // Create valid token
    token := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
        "sub": "user-123",
        "iss": "bhukkad-identity",
        "aud": "bhukkad-api",
        "exp": time.Now().Add(1 * time.Hour).Unix(),
    })
    tokenString, err := token.SignedString(testPrivateKey)
    if err != nil {
        t.Fatalf("failed to sign token: %v", err)
    }

    // Validate
    parsed, err := validator.Validate(tokenString)
    if err != nil {
        t.Fatalf("failed to validate token: %v", err)
    }
    if !parsed.Valid {
        t.Fatal("token should be valid")
    }
}
```

#### Step 5: Write Integration Tests

**outbox/outbox_test.go:**
```go
package outbox

import (
    "context"
    "database/sql"
    "testing"
    "time"

    _ "github.com/lib/pq"
)

func TestClient_EnqueueAndGetUnprocessed(t *testing.T) {
    db, err := sql.Open("postgres", testDBURL)
    if err != nil {
        t.Fatalf("failed to open db: %v", err)
    }
    defer db.Close()

    client := NewClient(db)

    ctx := context.Background()
    err = client.Enqueue(ctx, "agg-1", "order", "order_created", map[string]interface{}{"amount": 100})
    if err != nil {
        t.Fatalf("failed to enqueue: %v", err)
    }

    events, err := client.GetUnprocessed(ctx, 10)
    if err != nil {
        t.Fatalf("failed to get unprocessed: %v", err)
    }
    if len(events) != 1 {
        t.Fatalf("expected 1 event, got %d", len(events))
    }

    err = client.MarkProcessed(ctx, events[0].ID)
    if err != nil {
        t.Fatalf("failed to mark processed: %v", err)
    }

    events, err = client.GetUnprocessed(ctx, 10)
    if err != nil {
        t.Fatalf("failed to get unprocessed: %v", err)
    }
    if len(events) != 0 {
        t.Fatalf("expected 0 events after processing, got %d", len(events))
    }
}
```

### 5.3 Platform-Lib Migration Checklist

```
[ ] Create go.mod with all dependencies
[ ] Implement async/pool.go (ThreadPoolTaskExecutor equivalent)
[ ] Implement web/client.go (WebClient factory)
[ ] Implement security/jwt_validator.go
[ ] Implement security/jwt_middleware.go
[ ] Implement outbox/outbox.go
[ ] Implement outbox/idempotency.go
[ ] Implement outbox/payment_idempotency.go
[ ] Implement payment/gateway.go
[ ] Implement retry/breaker.go
[ ] Implement scan/allow_scan.go
[ ] Write unit tests for all components
[ ] Write integration tests for outbox and idempotency
[ ] Benchmark against Java implementation
[ ] Document API contracts
```

---

<a name="phase-2-gateway-service"></a>
## 6. Phase 2: Gateway Service

### 6.1 Current Java Implementation

**Files:** 26 Java files (~4,000 LoC)

**Key Features:**
- Spring Cloud Gateway (reactive, Netty)
- Route configuration (path-based routing)
- Resilience4j circuit breakers
- Spring Cloud LoadBalancer
- Reactive Redis (feature flags)
- BlockHound (blocking detection)
- OpenTelemetry tracing

### 6.2 Go Migration Steps

#### Step 1: Choose Go HTTP Framework

**Recommended:** `chi` or `fiber`

```go
// go.mod requirements
require (
    github.com/go-chi/chi/v5 v5.0.0
    github.com/go-redis/redis/v8 v8.11.0
    github.com/sony/gobreaker v0.5.0
    github.com/prometheus/client_golang v1.16.0
    go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp v0.51.0
)
```

#### Step 2: Implement Gateway Router

**internal/router/router.go:**
```go
package router

import (
    "context"
    "net/http"
    "net/url"
    "time"

    "github.com/go-chi/chi/v5"
    "github.com/bhukkad/platform-lib/security"
    "github.com/bhukkad/platform-lib/retry"
)

type Router struct {
    mux       *chi.Mux
    jwtValidator *security.Validator
    circuitBreakers map[string]*retry.CircuitBreaker
    targetURLs   map[string]string
}

func NewRouter(jwtValidator *security.Validator) *Router {
    r := chi.NewRouter()
    
    // Middleware chain
    r.Use(security.JWTMiddleware(jwtValidator))
    r.Use(retry.CircuitBreakerMiddleware)
    r.Use(loggingMiddleware)
    r.Use(tracingMiddleware)

    // Route definitions
    r.Route("/api/v1", func(r chi.Router) {
        r.Mount("/identity", proxyHandler("identity", "http://identity:8080"))
        r.Mount("/catalog", proxyHandler("catalog", "http://catalog:8080"))
        r.Mount("/commerce", proxyHandler("commerce", "http://commerce:8080"))
        r.Mount("/engagement", proxyHandler("engagement", "http://engagement:8080"))
        r.Mount("/admin", proxyHandler("admin", "http://admin:8080"))
    })

    return &Router{
        mux:           r,
        jwtValidator:  jwtValidator,
        circuitBreakers: make(map[string]*retry.CircuitBreaker),
        targetURLs: map[string]string{
            "identity":   "http://identity:8080",
            "catalog":    "http://catalog:8080",
            "commerce":   "http://commerce:8080",
            "engagement": "http://engagement:8080",
            "admin":      "http://admin:8080",
        },
    }
}

func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
    r.mux.ServeHTTP(w, req)
}

func proxyHandler(serviceName, targetURL string) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        // Implement reverse proxy with circuit breaker
        cb := getOrCreateCircuitBreaker(serviceName)
        
        result, err := cb.Execute(func() (interface{}, error) {
            return proxyRequest(w, r, targetURL)
        })
        if err != nil {
            http.Error(w, "service unavailable", http.StatusServiceUnavailable)
            return nil, err
        }
        return result, nil
    }
}
```

### 6.3 Gateway Migration Checklist

```
[ ] Create go.mod for gateway
[ ] Implement main.go with chi router
[ ] Implement route configuration (identity, catalog, commerce, engagement, admin)
[ ] Implement JWT middleware (reuse platform-lib)
[ ] Implement circuit breaker middleware
[ ] Implement rate limiting middleware
[ ] Implement health check endpoint
[ ] Implement OpenAPI documentation
[ ] Write unit tests for router
[ ] Write integration tests with Testcontainers
[ ] Benchmark against Java gateway
```

---

<a name="phase-3-identity-service"></a>
## 7. Phase 3: Identity Service

### 7.1 Current Java Implementation

**Files:** 117 Java files (~9,000 LoC)

**Key Features:**
- Spring Security OAuth2 JWT
- Spring Data JPA (PostgreSQL)
- Flyway migrations
- BCrypt password hashing
- Redis (rate limiting, lockout)
- WebFlux (reactive)
- Spring Security

### 7.2 Go Migration Steps

#### Step 1: Create Go Module Structure

```bash
mkdir -p services/identity/{cmd/identity,internal/{handler,service,repository,middleware},pkg}
cd services/identity
go mod init com.bhukkad/identity
```

#### Step 2: Implement Authentication

**internal/service/auth.go:**
```go
package service

import (
    "context"
    "errors"
    "time"

    "github.com/golang-jwt/jwt/v5"
    "golang.org/x/crypto/bcrypt"
)

type AuthService struct {
    userRepo  UserRepository
    jwtValidator *security.Validator
}

type User struct {
    ID       string    `json:"id"`
    Email    string    `json:"email"`
    PasswordHash string `json:"-"`
    Role     string    `json:"role"`
    CreatedAt time.Time `json:"created_at"`
}

func (s *AuthService) Register(ctx context.Context, email, password, role string) (*User, error) {
    // Check if user exists
    _, err := s.userRepo.GetByEmail(ctx, email)
    if err == nil {
        return nil, errors.New("user already exists")
    }

    // Hash password
    hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
    if err != nil {
        return nil, err
    }

    user := &User{
        Email:         email,
        PasswordHash:  string(hash),
        Role:          role,
        CreatedAt:     time.Now(),
    }

    if err := s.userRepo.Create(ctx, user); err != nil {
        return nil, err
    }

    return user, nil
}

func (s *AuthService) Authenticate(ctx context.Context, email, password string) (string, error) {
    user, err := s.userRepo.GetByEmail(ctx, email)
    if err != nil {
        return "", errors.New("invalid credentials")
    }

    if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
        return "", errors.New("invalid credentials")
    }

    // Generate JWT
    token := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
        "sub": user.ID,
        "email": user.Email,
        "role": user.Role,
        "exp": time.Now().Add(24 * time.Hour).Unix(),
        "iss": "bhukkad-identity",
        "aud": "bhukkad-api",
    })

    tokenString, err := token.SignedString(jwtPrivateKey)
    if err != nil {
        return "", err
    }

    return tokenString, nil
}
```

### 7.3 Identity Migration Checklist

```
[ ] Create go.mod with dependencies (pgx, bcrypt, jwt, gorilla/mux or chi)
[ ] Implement database models (User, Customer, Address)
[ ] Implement repository layer (pgx)
[ ] Implement service layer (AuthService, UserService)
[ ] Implement HTTP handlers
[ ] Implement middleware (JWT auth, CORS, logging)
[ ] Implement Flyway migrations (port SQL to Go)
[ ] Write unit tests
[ ] Write integration tests with Testcontainers PostgreSQL
[ ] Benchmark against Java implementation
```

---

<a name="phase-4-catalog-service"></a>
## 8. Phase 4: Catalog Service

### 8.1 Current Java Implementation

**Files:** 138 Java files (~11,000 LoC)

**Key Features:**
- Spring Data JPA
- Elasticsearch Java client (search)
- Spring Kafka (event consumption)
- Spring Cache (Caffeine)
- MapStruct (DTO mapping)

### 8.2 Go Migration Steps

#### Step 1: Replace Spring Data JPA with sqlc

**internal/repository/restaurant.go:**
```go
package repository

import (
    "context"
    "database/sql"
    "time"

    _ "github.com/lib/pq"
)

type Restaurant struct {
    ID          int64     `json:"id"`
    Name        string    `json:"name"`
    Description string    `json:"description"`
    CuisineID   int64     `json:"cuisine_id"`
    Address     string    `json:"address"`
    Phone       string    `json:"phone"`
    IsActive    bool      `json:"is_active"`
    IsOpen      bool      `json:"is_open"`
    AvgRating   float64   `json:"avg_rating"`
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
}

type RestaurantRepository struct {
    db *sql.DB
}

func NewRestaurantRepository(db *sql.DB) *RestaurantRepository {
    return &RestaurantRepository{db: db}
}

func (r *RestaurantRepository) GetByID(ctx context.Context, id int64) (*Restaurant, error) {
    var r Restaurant
    err := r.db.QueryRowContext(ctx, `
        SELECT id, name, description, cuisine_id, address, phone, is_active, is_open, avg_rating, created_at, updated_at
        FROM restaurants
        WHERE id = $1
    `, id).Scan(&r.ID, &r.Name, &r.Description, &r.CuisineID, &r.Address, &r.Phone, &r.IsActive, &r.IsOpen, &r.AvgRating, &r.CreatedAt, &r.UpdatedAt)
    if err != nil {
        return nil, err
    }
    return &r, nil
}

func (r *RestaurantRepository) List(ctx context.Context, offset, limit int) ([]*Restaurant, error) {
    rows, err := r.db.QueryContext(ctx, `
        SELECT id, name, description, cuisine_id, address, phone, is_active, is_open, avg_rating, created_at, updated_at
        FROM restaurants
        WHERE is_active = true
        ORDER BY created_at DESC
        LIMIT $1 OFFSET $2
    `, limit, offset)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var restaurants []*Restaurant
    for rows.Next() {
        var r Restaurant
        if err := rows.Scan(&r.ID, &r.Name, &r.Description, &r.CuisineID, &r.Address, &r.Phone, &r.IsActive, &r.IsOpen, &r.AvgRating, &r.CreatedAt, &r.UpdatedAt); err != nil {
            return nil, err
        }
        restaurants = append(restaurants, &r)
    }
    return restaurants, nil
}
```

### 8.3 Catalog Migration Checklist

```
[ ] Create go.mod
[ ] Implement database models (Restaurant, MenuItem, Cuisine)
[ ] Implement repository layer (pgx)
[ ] Implement service layer
[ ] Implement HTTP handlers
[ ] Implement Elasticsearch client (olivere/elastic or olivere/elastic/v7)
[ ] Implement search handler
[ ] Implement Kafka consumer (sarama)
[ ] Implement caching (go-redis or caffeine-go)
[ ] Write unit tests
[ ] Write integration tests
[ ] Benchmark against Java implementation
```

---

<a name="phase-5-commerce-service"></a>
## 9. Phase 5: Commerce Service

### 9.1 Current Java Implementation

**Files:** 266 Java files (~20,000 LoC)

**Key Features:**
- Saga orchestration (RESERVE_STOCK → CHARGE_PAYMENT)
- Outbox pattern
- Idempotency
- Resilience4j circuit breakers
- WebSocket (delivery tracking)
- OSRM HTTP client (delivery ETA)

### 9.2 Go Migration Steps

#### Step 1: Implement Saga Orchestrator

**internal/saga/saga.go:**
```go
package saga

import (
    "context"
    "errors"
    "fmt"
    "time"
)

type StepStatus string

const (
    StepStatusPending  StepStatus = "PENDING"
    StepStatusCompleted StepStatus = "COMPLETED"
    StepStatusFailed   StepStatus = "FAILED"
    StepStatusCompensated StepStatus = "COMPENSATED"
)

type Step struct {
    Name       string
    Execute    func(ctx context.Context) (interface{}, error)
    Compensate func(ctx context.Context, payload interface{}) error
    Timeout    time.Duration
}

type Saga struct {
    name   string
    steps  []Step
    store  SagaStore
}

func NewSaga(name string, store SagaStore) *Saga {
    return &Saga{
        name:  name,
        steps: make([]Step, 0),
        store: store,
    }
}

func (s *Saga) AddStep(name string, execute func(ctx context.Context) (interface{}, error), compensate func(ctx context.Context, payload interface{}) error, timeout time.Duration) {
    s.steps = append(s.steps, Step{
        Name:       name,
        Execute:    execute,
        Compensate: compensate,
        Timeout:    timeout,
    })
}

func (s *Saga) Execute(ctx context.Context) error {
    var compensations []func(context.Context) error
    
    for i, step := range s.steps {
        ctx, cancel := context.WithTimeout(ctx, step.Timeout)
        defer cancel()

        payload, err := step.Execute(ctx)
        if err != nil {
            // Compensate previously completed steps in reverse order
            for j := i - 1; j >= 0; j-- {
                if compensations[j] != nil {
                    if err := compensations[j](ctx); err != nil {
                        // Log compensation failure
                    }
                }
            }
            return fmt.Errorf("saga step %s failed: %w", step.Name, err)
        }
        
        compensations[i] = func(ctx context.Context) error {
            return step.Compensate(ctx, payload)
        }
    }
    
    return nil
}
```

### 9.3 Commerce Migration Checklist

```
[ ] Create go.mod
[ ] Implement database models (Order, OrderItem, Payment, Wallet, Delivery)
[ ] Implement repository layer (pgx)
[ ] Implement saga orchestrator
[ ] Implement order service
[ ] Implement payment service
[ ] Implement delivery service
[ ] Implement WebSocket handler (delivery tracking)
[ ] Implement OSRM HTTP client
[ ] Write unit tests
[ ] Write integration tests (Testcontainers PostgreSQL)
[ ] Benchmark against Java implementation
```

---

<a name="phase-6-engagement-service"></a>
## 10. Phase 6: Engagement Service

### 10.1 Current Java Implementation

**Files:** 220 Java files (~17,000 LoC)

**Key Features:**
- WebSocket (real-time notifications)
- Spring Mail (email notifications)
- Spring Kafka (event consumption)
- Caffeine (in-memory caching)

### 10.2 Go Migration Steps

#### Step 1: Implement WebSocket Handler

**internal/realtime/handler.go:**
```go
package realtime

import (
    "log"
    "net/http"
    "time"

    "github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
    ReadBufferSize:  1024,
    WriteBufferSize: 1024,
    CheckOrigin: func(r *http.Request) bool {
        return true // Configure properly in production
    },
}

type Client struct {
    conn   *websocket.Conn
    send   chan []byte
    userID string
}

type Hub struct {
    clients    map[*Client]bool
    broadcast  chan []byte
    register   chan *Client
    unregister chan *Client
}

func NewHub() *Hub {
    return &Hub{
        clients:    make(map[*Client]bool),
        broadcast:  make(chan []byte),
        register:   make(chan *Client),
        unregister: make(chan *Client),
    }
}

func (h *Hub) Run() {
    for {
        select {
        case client := <-h.register:
            h.clients[client] = true
        case client := <-h.unregister:
            if _, ok := h.clients[client]; ok {
                delete(h.clients, client)
                close(client.send)
            }
        case message := <-h.broadcast:
            for client := range h.clients {
                select {
                case client.send <- message:
                default:
                    close(client.send)
                    delete(h.clients, client)
                }
            }
        }
    }
}

func (h *Hub) ServeWS(w http.ResponseWriter, r *http.Request) {
    conn, err := upgrader.Upgrade(w, r, nil)
    if err != nil {
        log.Println(err)
        return
    }
    
    client := &Client{conn: conn, send: make(chan []byte, 256), userID: r.URL.Query().Get("userId")}
    h.register <- client
    
    go client.writePump()
    go client.readPump(h)
}

func (c *Client) writePump() {
    defer c.conn.Close()
    for {
        select {
        case message, ok := <-c.send:
            if !ok {
                c.conn.WriteMessage(websocket.CloseMessage, []byte{})
                return
            }
            c.conn.WriteMessage(websocket.TextMessage, message)
        }
    }
}

func (c *Client) readPump(h *Hub) {
    defer func() {
        c.conn.Close()
        h.unregister <- c
    }()
    for {
        _, message, err := c.conn.ReadMessage()
        if err != nil {
            if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
                return
            }
            return
        }
        h.broadcast <- message
    }
}
```

### 10.3 Engagement Migration Checklist

```
[ ] Create go.mod
[ ] Implement database models (Post, Like, Comment, Referral, Notification)
[ ] Implement repository layer (pgx)
[ ] Implement WebSocket handler (gorilla/websocket)
[ ] Implement social service (posts, likes, comments)
[ ] Implement growth service (loyalty, referrals)
[ ] Implement notification service (email, SMS, push)
[ ] Implement survey service
[ ] Implement realtime service (WebSocket hub)
[ ] Implement Kafka consumer
[ ] Write unit tests
[ ] Write integration tests
[ ] Benchmark against Java implementation
```

---

<a name="phase-7-admin-service"></a>
## 11. Phase 7: Admin Service

### 11.1 Current Java Implementation

**Files:** 97 Java files (~7,000 LoC)

**Key Features:**
- Analytics dashboards
- Fraud scoring
- Audit events
- Experiment management
- Support ticket management

### 11.2 Go Migration Steps

Similar pattern to other services. Focus on:
- Read-heavy analytics queries
- Report generation
- Admin authentication/authorization

### 11.3 Admin Migration Checklist

```
[ ] Create go.mod
[ ] Implement database models
[ ] Implement repository layer
[ ] Implement analytics service
[ ] Implement fraud scoring service
[ ] Implement audit service
[ ] Implement experiment service
[ ] Implement HTTP handlers
[ ] Write unit tests
[ ] Write integration tests
```

---

<a name="data-migration-strategy"></a>
## 12. Data Migration Strategy

### 12.1 Database Strategy

**No schema changes required** - PostgreSQL schema remains identical. Go services connect to the same PostgreSQL database using `pgx` driver.

**Migration Steps:**

```sql
-- No schema changes needed
-- Go services use same tables as Java services
```

### 12.2 Data Access Pattern

| Java Pattern | Go Equivalent |
|-------------|---------------|
| Spring Data JPA | pgx + sqlc (type-safe) |
| Hibernate | pgx (direct SQL) |
| Flyway migrations | Flyway Go (same SQL files) |
| @Transactional | Database transactions via pgx |

**Example - pgx usage:**
```go
func (r *OrderRepository) Create(ctx context.Context, order *Order) error {
    tx, err := r.db.BeginTx(ctx, nil)
    if err != nil {
        return err
    }
    defer tx.Rollback()
    
    err = tx.QueryRowContext(ctx, `
        INSERT INTO orders (customer_id, restaurant_id, amount, currency, status, created_at, updated_at)
        VALUES ($1, $2, $3, $4, $5, now(), now())
        RETURNING id
    `, order.CustomerID, order.RestaurantID, order.Amount, order.Currency, order.Status).Scan(&order.ID)
    if err != nil {
        return err
    }
    
    return tx.Commit()
}
```

---

<a name="api-contract-mapping"></a>
## 13. API Contract Mapping

### 13.1 Identity Service APIs

| Endpoint | Method | Java | Go |
|----------|--------|------|-----|
| POST /api/v1/auth/register | POST | `AuthController.register()` | `AuthHandler.Register()` |
| POST /api/v1/auth/login | POST | `AuthController.login()` | `AuthHandler.Login()` |
| GET /api/v1/users/{id} | GET | `UserController.getById()` | `UserHandler.GetByID()` |
| PUT /api/v1/users/{id} | PUT | `UserController.update()` | `UserHandler.Update()` |

### 13.2 Catalog Service APIs

| Endpoint | Method | Java | Go |
|----------|--------|------|-----|
| GET /api/v1/restaurants | GET | `RestaurantController.list()` | `RestaurantHandler.List()` |
| GET /api/v1/restaurants/{id} | GET | `RestaurantController.getById()` | `RestaurantHandler.GetByID()` |
| GET /api/v1/restaurants/{id}/menu | GET | `MenuController.list()` | `MenuHandler.List()` |
| GET /api/v1/search | GET | `SearchController.search()` | `SearchHandler.Search()` |

### 13.3 Commerce Service APIs

| Endpoint | Method | Java | Go |
|----------|--------|------|-----|
| POST /api/v1/orders | POST | `OrderController.create()` | `OrderHandler.Create()` |
| GET /api/v1/orders/{id} | GET | `OrderController.getById()` | `OrderHandler.GetByID()` |
| POST /api/v1/payments | POST | `PaymentController.create()` | `PaymentHandler.Create()` |
| GET /api/v1/wallet/balance | GET | `WalletController.balance()` | `WalletHandler.Balance()` |
| POST /api/v1/wallet/topup | POST | `WalletController.topup()` | `WalletHandler.Topup()` |

---

<a name="testing-strategy"></a>
## 14. Testing Strategy

### 14.1 Test Pyramid

```
        /\
       /  \    E2E Tests (5%)
      /____\  
     /      \   Integration Tests (20%)
    /________\ 
   /          \  Unit Tests (75%)
  /____________\
```

### 14.2 Test Categories

| Test Type | Tool | Coverage Target |
|-----------|------|-----------------|
| Unit Tests | Go testing + testify | 80%+ |
| Integration Tests | testcontainers-go | 60%+ |
| Contract Tests | Pact Go | 100% of public APIs |
| Load Tests | k6 | All critical paths |

### 14.3 Test Examples

**Unit Test:**
```go
func TestAuthService_Authenticate(t *testing.T) {
    repo := &MockUserRepository{}
    service := NewAuthService(repo, jwtValidator)
    
    repo.On("GetByEmail", "test@example.com").Return(&User{ID: "1", PasswordHash: "$2a$10$..."}, nil)
    
    token, err := service.Authenticate(ctx, "test@example.com", "password")
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if token == "" {
        t.Fatal("expected non-empty token")
    }
}
```

**Integration Test:**
```go
func TestOrderService_CreateOrder(t *testing.T) {
    db, err := sql.Open("postgres", testDBURL)
    if err != nil {
        t.Fatalf("failed to open db: %v", err)
    }
    defer db.Close()
    
    service := NewOrderService(NewOrderRepository(db))
    
    order, err := service.CreateOrder(ctx, &CreateOrderRequest{
        CustomerID:   "cust-1",
        RestaurantID: "rest-1",
        Items: []OrderItem{{MenuItemID: "item-1", Quantity: 2}},
    })
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    
    if order.ID == "" {
        t.Fatal("expected order ID")
    }
}
```

---

<a name="deployment--rollout-plan"></a>
## 15. Deployment & Rollout Plan

### 15.1 Docker Configuration

**Dockerfile (multi-stage):**
```dockerfile
# Build stage
FROM golang:1.23-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o service ./cmd/

# Runtime stage
FROM alpine:3.19
WORKDIR /app
COPY --from=builder /app/service .
EXPOSE 8080
CMD ["./service"]
```

**docker-compose.yml:**
```yaml
version: '3.8'
services:
  postgres:
    image: postgres:16
    environment:
      POSTGRES_DB: bhukkad
      POSTGRES_USER: bhukkad
      POSTGRES_PASSWORD: bhukkad_test_pw
    ports:
      - "5432:5432"
  
  redis:
    image: redis:7-alpine
    ports:
      - "6379:6379"
  
  kafka:
    image: confluentinc/cp-kafka:7.5.0
    depends_on:
      - zookeeper
    ports:
      - "9092:9092"
  
  zookeeper:
    image: confluentinc/cp-zookeeper:7.5.0
    ports:
      - "2181:2181"
  
  gateway:
    build:
      context: .
      dockerfile: services/gateway/Dockerfile
    ports:
      - "8080:8080"
    depends_on:
      - identity
      - catalog
      - commerce
    environment:
      - IDENTITY_URL=http://identity:8080
      - CATALOG_URL=http://catalog:8080
      - COMMERCE_URL=http://commerce:8080
  
  identity:
    build:
      context: .
      dockerfile: services/identity/Dockerfile
    ports:
      - "8081:8080"
    depends_on:
      - postgres
      - redis
      - kafka
    environment:
      - SPRING_DATASOURCE_URL=jdbc:postgresql://postgres:5432/identity
      - KAFKA_BOOTSTRAP_SERVERS=kafka:9092
```

### 15.2 Kubernetes Deployment

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: gateway
spec:
  replicas: 3
  selector:
    matchLabels:
      app: gateway
  template:
    metadata:
      labels:
        app: gateway
    spec:
      containers:
      - name: gateway
        image: bhukkad/gateway:latest
        ports:
        - containerPort: 8080
        env:
        - name: IDENTITY_URL
          value: "http://identity:8080"
        - name: CATALOG_URL
          value: "http://catalog:8080"
        resources:
          requests:
            memory: "128Mi"
            cpu: "100m"
          limits:
            memory: "256Mi"
            cpu: "500m"
```

### 15.3 Rollout Strategy

```
Phase 1: Deploy Java services (baseline)
Phase 2: Deploy Go gateway (canary 10% traffic)
Phase 3: Deploy Go identity (canary 10% traffic)
Phase 4: Deploy Go catalog (canary 10% traffic)
Phase 5: Deploy Go commerce (canary 10% traffic)
Phase 6: Deploy Go engagement (canary 10% traffic)
Phase 7: Deploy Go admin (canary 10% traffic)
Phase 8: Full cutover (100% traffic to Go)
Phase 9: Decommission Java services
```

---

<a name="rollback-plan"></a>
## 16. Rollback Plan

### 16.1 Rollback Triggers

| Condition | Action |
|-----------|--------|
| Error rate > 1% for 5 minutes | Rollback to Java |
| Latency P99 > 2x baseline | Rollback to Java |
| Any P0 bug in production | Immediate rollback |
| Data inconsistency detected | Immediate rollback + data repair |

### 16.2 Rollback Procedure

```bash
# 1. Stop routing traffic to Go service
kubectl patch deployment gateway -p '{"spec":{"template":{"metadata":{"annotations":{"traffic-weight":"0"}}}}'

# 2. Verify Java service is handling 100% traffic
kubectl get pods -l app=gateway

# 3. Scale down Go service
kubectl scale deployment go-gateway --replicas=0

# 4. Investigate issue
# 5. Fix and redeploy
```

---

<a name="risk-assessment--mitigation"></a>
## 17. Risk Assessment & Mitigation

| Risk | Probability | Impact | Mitigation |
|------|-------------|--------|------------|
| Platform-lib AOP → middleware rewrite | High | High | Start with platform-lib; use chi middleware chain |
| Spring Data JPA → sqlc/ent | High | Medium | Use sqlc for compile-time SQL safety |
| 27 AWS SDK services | Medium | Medium | Prioritize used services; wrap Go SDK v2 |
| Kafka consumer groups | Medium | Medium | Sarama consumer groups; test partition rebalance |
| Team Go expertise | Medium | High | 4-week ramp-up; pair programming; code reviews |
| Testcontainers parity | Medium | Medium | testcontainers-go improving; use Testcontainers for Java during transition |
| Data consistency during migration | Low | High | Dual-write during transition; verify with reconciliation jobs |

---

<a name="timeline-estimate"></a>
## 18. Timeline Estimate

### 18.1 Detailed Timeline

| Week | Phase | Service | Deliverables |
|------|-------|---------|-------------|
| 1-2 | Phase 0 | All | Go environment, CI/CD, module structure |
| 3-6 | Phase 1 | platform-lib | Core libraries, JWT, WebClient, Outbox, Saga |
| 7-8 | Phase 2 | gateway | Routing, middleware, circuit breakers |
| 9-10 | Phase 3 | identity | Auth, JWT, users, Redis |
| 11-13 | Phase 4 | catalog | Restaurants, menus, search, Elasticsearch |
| 14-16 | Phase 5 | commerce | Orders, payments, wallet, delivery, saga |
| 17-19 | Phase 6 | engagement | Social, loyalty, notifications, WebSocket |
| 20-22 | Phase 7 | admin | Analytics, fraud, experiments |
| 23-24 | Phase 5 | All | Integration testing, hardening |
| 25-26 | Phase 6 | All | Performance testing, security audit |
| 27-28 | Phase 7 | All | Production cutover, decommission Java |
| 29-30 | Phase 8 | All | Post-migration review, documentation |

**Total: 30 weeks (7.5 months)**

### 18.2 Resource Requirements

| Role | Count | Duration |
|------|-------|----------|
| Go Lead Engineer | 1 | 30 weeks |
| Backend Engineer (Go) | 2 | 30 weeks |
| Backend Engineer (Java) | 1 | 15 weeks (overlap) |
| DevOps Engineer | 1 | 20 weeks |
| QA Engineer | 1 | 20 weeks |
| Security Engineer | 0.5 | 10 weeks |

---

<a name="appendix-go-module-structure-template"></a>
## 19. Appendix: Go Module Structure Template

### Generic Service Structure

```
services/<service-name>/
├── go.mod
├── go.sum
├── Dockerfile
├── README.md
├── cmd/
│   └── <service-name>/
│       └── main.go
├── internal/
│   ├── handler/          # HTTP handlers
│   │   ├── handler.go
│   │   └── handler_test.go
│   ├── service/          # Business logic
│   │   ├── service.go
│   │   └── service_test.go
│   ├── repository/       # Data access
│   │   ├── repository.go
│   │   └── repository_test.go
│   └── middleware/       # Middleware
│       ├── middleware.go
│       └── middleware_test.go
└── pkg/
    ├── errors.go
    └── models.go
```

### Example: Complete Service File

**cmd/gateway/main.go:**
```go
package main

import (
    "context"
    "log"
    "net/http"
    "os"
    "os/signal"
    "syscall"
    "time"

    "github.com/bhukkad/platform-lib/security"
    "github.com/bhukkad/gateway/internal/router"
)

func main() {
    // Load configuration
    jwtValidator, err := security.NewValidator(
        os.Getenv("JWT_PUBLIC_KEY"),
        "bhukkad-identity",
        "bhukkad-api",
    )
    if err != nil {
        log.Fatalf("failed to create JWT validator: %v", err)
    }

    // Create router
    r := router.NewRouter(jwtValidator)

    // Create server
    srv := &http.Server{
        Addr:    ":8080",
        Handler: r,
    }

    // Start server in goroutine
    go func() {
        if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
            log.Fatalf("listen: %s\n", err)
        }
    }()

    // Wait for interrupt signal
    quit := make(chan os.Signal, 1)
    signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
    <-quit

    // Graceful shutdown
    log.Println("Shutting down server...")
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()
    if err := srv.Shutdown(ctx); err != nil {
        log.Fatalf("server shutdown failed: %v", err)
    }
    log.Println("Server exited")
}
```

---

## Migration Checklist Summary

- [ ] Phase 0: Foundation (Go module, CI/CD, Docker)
- [ ] Phase 1: platform-lib (JWT, WebClient, Outbox, Saga, Retry)
- [ ] Phase 2: Gateway (Routing, Middleware, Circuit Breaker)
- [ ] Phase 3: Identity (JWT, Users, MFA)
- [ ] Phase 4: Catalog (Restaurants, Menus, Search)
- [ ] Phase 5: Commerce (Orders, Payments, Wallet, Delivery, Saga)
- [ ] Phase 6: Engagement (Social, Loyalty, Notifications, WebSocket)
- [ ] Phase 7: Admin (Analytics, Fraud, Audit, Experiments)
- [ ] Phase 8: Full cutover & decommission Java services

---

**End of Document**
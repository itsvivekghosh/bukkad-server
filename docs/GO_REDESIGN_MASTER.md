# Go Services Redesign Architecture - Master Document

## Overview

This master document consolidates the complete redesign of the Bhukkad backend services from Java/Spring Boot to Go, leveraging GORM for ORM, gRPC for inter-service communication, Maxwell for CDC (Change Data Capture), and optimized concurrency patterns. It includes detailed implementation phases, security hardening, performance optimizations, and robustness patterns.

---

## 1. Current State Analysis (Critical Findings)

### 1.1 Architecture Overview

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                         CURRENT ARCHITECTURE (GAPS HIGHLIGHTED)             │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  ┌──────────┐    ┌──────────┐    ┌──────────┐    ┌──────────┐             │
│  │ Gateway  │───▶│ Identity │    │ Commerce │    │  Admin   │             │
│  │ (Fiber)  │    │ (Fiber)  │    │ (Fiber)  │    │ (Fiber)  │             │
│  └──────────┘    └──────────┘    └──────────┘    └──────────┘             │
│       │              │              │              │                        │
│       └──────────────┼──────────────┼──────────────┘                        │
│                      ▼                                                      │
│            ┌─────────────────────┐                                        │
│            │    platform-lib     │                                        │
│            │  (30+ packages)     │                                        │
│            └─────────────────────┘                                        │
│                      │                                                      │
│       ┌──────────────┼──────────────┐                                     │
│       ▼              ▼              ▼                                     │
│  ┌─────────┐   ┌─────────┐   ┌─────────┐                                 │
│  │PostgreSQL│   │  Redis  │   │  Kafka  │                                 │
│  │(raw SQL) │   │(cache)  │   │(events) │                                 │
│  └─────────┘   └─────────┘   └─────────┘                                 │
│                                                                             │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 1.2 Critical Security Gaps

| Gap | Current State | Risk Level | Impact |
|-----|---------------|------------|--------|
| **No DB-level tenant isolation** | TenantID in models only, no RLS | 🔴 CRITICAL | Cross-tenant data leakage |
| **HS256 JWT in Identity** | Symmetric keys, no rotation | 🔴 CRITICAL | Token forgery, key compromise |
| **No mTLS between services** | Plain HTTP/gRPC | 🟠 HIGH | MITM, service spoofing |
| **Secrets in config files** | Viper reads from YAML/env | 🟠 HIGH | Secret leakage in logs/git |
| **No request signing** | No payload integrity | 🟡 MEDIUM | Request tampering |
| **Weak password policy** | Min 8 chars only | 🟡 MEDIUM | Credential stuffing |
| **No API versioning** | Breaking changes risk | 🟡 MEDIUM | Client breakage |

### 1.3 Performance & Scalability Gaps

| Gap | Current State | Impact |
|-----|---------------|--------|
| **Raw SQL everywhere** | 1000+ hand-written queries | N+1 queries, injection risk, maintenance burden |
| **No connection pool tuning** | Default pgxpool settings | Connection exhaustion under load |
| **No query caching** | Direct DB hits for reads | High latency, DB overload |
| **No prepared statement caching** | Ad-hoc queries | Parse/planning overhead |
| **Blocking I/O in handlers** | Fiber handlers do DB calls | Thread starvation at scale |
| **No worker pools** | Goroutines spawned ad-hoc | Memory leaks, uncontrolled concurrency |
| **No Redis pipeline/batching** | Individual Redis calls | RTT amplification |

### 1.4 Observability Gaps

| Gap | Current State | Impact |
|-----|---------------|--------|
| **No distributed tracing in business logic** | Only HTTP middleware | Blind spots in service calls |
| **Unstructured logging** | zerolog without context | Debugging nightmare |
| **No tenant/user correlation in logs** | Missing tenant_id, user_id | Cannot trace multi-tenant issues |
| **Custom metrics only** | Prometheus but no standards | Inconsistent dashboards |
| **No SLO/SLI definitions** | No error budgets | No reliability targets |

### 1.5 Data Integrity Gaps

| Gap | Current State | Impact |
|-----|---------------|--------|
| **No optimistic locking on all entities** | Only Order has version | Lost updates |
| **No foreign key enforcement** | Some missing FKs | Orphaned records |
| **No audit trail on all tables** | Only order_timeline_events | Compliance gaps |
| **Soft delete inconsistent** | deleted_at on some tables | Query leaks |
| **No CDC for analytics** | Batch jobs only | Stale analytics |

---

## 2. Target Architecture (Hardened)

### 2.1 Zero-Trust Network Architecture

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                    ZERO-TRUST ARCHITECTURE (TARGET)                         │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  ┌──────────────┐     mTLS      ┌──────────────┐     mTLS      ┌────────┐ │
│  │   Client     │◀─────────────▶│  API Gateway │◀─────────────▶│ Auth   │ │
│  │  (SPA/Mobile)│   (Envoy/     │  (Envoy/     │   (gRPC/      │ Service│ │
│  │              │    Istio)     │   gRPC-GW)   │    REST)      │        │ │
│  └──────────────┘               └──────┬───────┘               └────────┘ │
│                                        │                                    │
│              ┌─────────────────────────┼─────────────────────────┐        │
│              ▼                         ▼                         ▼        │
│       ┌─────────────┐          ┌─────────────┐          ┌─────────────┐  │
│       │  Catalog    │          │ Commerce    │          │   Admin     │  │
│       │  Service    │          │  Service    │          │  Service    │  │
│       │  (gRPC)     │          │  (gRPC)     │          │  (gRPC)     │  │
│       └──────┬──────┘          └──────┬──────┘          └──────┬──────┘  │
│              │                        │                        │          │
│              └────────────────────────┼────────────────────────┘          │
│                                       ▼                                   │
│                        ┌─────────────────────────┐                        │
│                        │    Service Mesh (Istio) │                        │
│                        │  - mTLS everywhere      │                        │
│                        │  - AuthZ (OPA)          │                        │
│                        │  - Rate limiting        │                        │
│                        │  - Circuit breaking     │                        │
│                        └───────────┬─────────────┘                        │
│                                    │                                      │
│         ┌──────────────────────────┼──────────────────────────┐          │
│         ▼                          ▼                          ▼          │
│  ┌─────────────┐           ┌─────────────┐           ┌─────────────┐   │
│  │ PostgreSQL  │           │    Redis    │           │    Kafka    │   │
│  │  (Primary)  │           │  (Cluster)  │           │  (Cluster)  │   │
│  │  - RLS      │           │  - Sentinel │           │  - KRaft    │   │
│  │  - Partitions│          │  - Cluster  │           │  - Tiered   │   │
│  │  - pgBouncer│           │  - Modules  │           │  - Storage  │   │
│  └─────────────┘           └─────────────┘           └─────────────┘   │
│         │                          │                          │          │
│         ▼                          ▼                          ▼          │
│  ┌─────────────────────────────────────────────────────────────────┐    │
│  │                    MAXWELL CDC → KAFKA → CONSUMERS              │    │
│  │  - Real-time analytics sync                                     │    │
│  │  - Search index updates (Elasticsearch/Typesense)               │    │
│  │  - Cache invalidation events                                    │    │
│  │  - Audit log streaming                                          │    │
│  └─────────────────────────────────────────────────────────────────┘    │
│                                                                             │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 2.2 Technology Stack

| Layer | Technology | Version | Purpose |
|-------|------------|---------|---------|
| Language | Go | 1.22+ | Core services |
| Web Framework | Gin / gRPC-Gateway | Latest | HTTP/gRPC server |
| ORM | GORM | v2 | Database abstraction |
| Database | PostgreSQL | 16+ | Primary data store |
| Cache | Redis | 7+ | Caching, rate limiting, sorted sets |
| Message Queue | NATS JetStream / Kafka | Latest | Event streaming |
| CDC | Maxwell | Latest | PostgreSQL binlog → Kafka |
| Service Mesh | gRPC + Protobuf + Istio | Latest | Inter-service communication |
| Observability | OpenTelemetry + Prometheus + Grafana | Latest | Metrics, traces, logs |
| Config | Viper + Consul/etcd + Vault | Latest | Configuration management |
| Testing | Testify + Ginkgo + Gomega | Latest | Unit/Integration tests |

---

## 3. Project Structure

### 3.1 Repository Layout (Monorepo)

```
backend-server/
├── api/                          # Shared Protobuf definitions
│   ├── proto/
│   │   ├── common/
│   │   │   ├── v1/
│   │   │   │   ├── common.proto
│   │   │   │   ├── pagination.proto
│   │   │   │   └── errors.proto
│   │   ├── auth/
│   │   │   └── v1/auth.proto
│   │   ├── catalog/
│   │   │   └── v1/catalog.proto
│   │   ├── commerce/
│   │   │   └── v1/commerce.proto
│   │   ├── admin/
│   │   │   └── v1/admin.proto
│   │   └── notification/
│   │       └── v1/notification.proto
│   ├── go.mod
│   └── Makefile                  # buf generate, protolint
│
├── services/                     # Individual microservices
│   ├── auth/
│   │   ├── cmd/
│   │   │   └── server/
│   │   │       ├── main.go
│   │   │       ├── wire.go       # Wire dependency injection
│   │   │       └── wire_gen.go
│   │   ├── internal/
│   │   │   ├── config/
│   │   │   │   └── config.go
│   │   │   ├── domain/
│   │   │   │   ├── entity/
│   │   │   │   │   ├── user.go
│   │   │   │   │   ├── role.go
│   │   │   │   │   ├── tenant.go
│   │   │   │   │   └── session.go
│   │   │   │   ├── repository/
│   │   │   │   │   ├── user_repository.go
│   │   │   │   │   ├── role_repository.go
│   │   │   │   │   ├── tenant_repository.go
│   │   │   │   │   └── session_repository.go
│   │   │   │   ├── service/
│   │   │   │   │   ├── auth_service.go
│   │   │   │   │   ├── token_service.go
│   │   │   │   │   ├── tenant_service.go
│   │   │   │   │   └── mfa_service.go
│   │   │   │   └── valueobject/
│   │   │   │       ├── email.go
│   │   │   │       ├── password.go
│   │   │   │       └── token.go
│   │   │   ├── handler/
│   │   │   │   ├── grpc/
│   │   │   │   │   ├── auth_handler.go
│   │   │   │   │   └── tenant_handler.go
│   │   │   │   └── http/
│   │   │   │       ├── auth_handler.go
│   │   │   │       └── middleware/
│   │   │   ├── infrastructure/
│   │   │   │   ├── database/
│   │   │   │   │   ├── postgres.go
│   │   │   │   │   └── migrations/
│   │   │   │   ├── cache/
│   │   │   │   │   └── redis.go
│   │   │   │   ├── messaging/
│   │   │   │   │   ├── nats_client.go
│   │   │   │   │   └── event_publisher.go
│   │   │   │   └── grpc/
│   │   │   │       ├── client.go
│   │   │   │       └── interceptor/
│   │   │   └── pkg/
│   │   │       ├── errors/
│   │   │       ├── logger/
│   │   │       ├── metrics/
│   │   │       ├── tracing/
│   │   │       └── validator/
│   │   ├── test/
│   │   │   ├── unit/
│   │   │   │   ├── service/
│   │   │   │   ├── repository/
│   │   │   │   └── handler/
│   │   │   ├── integration/
│   │   │   │   ├── database_test.go
│   │   │   │   ├── grpc_test.go
│   │   │   │   └── http_test.go
│   │   │   └── contract/
│   │   │       └── pact_test.go
│   │   ├── docker/
│   │   │   ├── Dockerfile
│   │   │   └── docker-compose.yml
│   │   ├── go.mod
│   │   ├── go.sum
│   │   └── Makefile
│   │
│   ├── catalog/
│   │   ├── cmd/server/...
│   │   ├── internal/...
│   │   ├── test/...
│   │   └── ...
│   │
│   ├── commerce/
│   │   ├── cmd/server/...
│   │   ├── internal/...
│   │   ├── test/...
│   │   └── ...
│   │
│   ├── admin/
│   │   ├── cmd/server/...
│   │   ├── internal/...
│   │   ├── test/...
│   │   └── ...
│   │
│   ├── notification/
│   │   ├── cmd/server/...
│   │   ├── internal/...
│   │   ├── test/...
│   │   └── ...
│   │
│   └── gateway/
│       ├── cmd/server/...
│       ├── internal/...
│       ├── test/...
│       └── ...
│
├── platform/                     # Shared platform libraries
│   ├── pkg/
│   │   ├── database/
│   │   │   ├── gormx/
│   │   │   │   ├── plugin/
│   │   │   │   │   ├── tenant.go          # Multi-tenant GORM plugin
│   │   │   │   │   ├── soft_delete.go
│   │   │   │   │   ├── audit.go
│   │   │   │   │   └── optimizer.go
│   │   │   │   ├── repository/
│   │   │   │   │   ├── base_repository.go
│   │   │   │   │   └── transaction.go
│   │   │   │   └── migration/
│   │   │   │       └── migrator.go
│   │   │   └── pool.go                # Optimized pgxpool
│   │   ├── grpc/
│   │   │   ├── interceptor/
│   │   │   │   ├── tenant.go            # Tenant context propagation
│   │   │   │   ├── auth.go              # JWT validation
│   │   │   │   ├── logging.go
│   │   │   │   ├── metrics.go
│   │   │   │   ├── retry.go
│   │   │   │   ├── circuitbreaker.go
│   │   │   │   └── signing.go           # Request signing
│   │   │   ├── client/
│   │   │   │   └── pool.go              # gRPC client pool
│   │   │   └── server/
│   │   │       └── options.go           # Server options
│   │   ├── auth/
│   │   │   ├── jwt/
│   │   │   │   ├── jwks.go              # JWKS manager
│   │   │   │   ├── claims.go
│   │   │   │   └── token.go
│   │   │   ├── oauth2/
│   │   │   └── session/
│   │   ├── metering/
│   │   │   └── redis_metering.go        # Rolling window metering
│   │   ├── worker/
│   │   │   └── pool.go                  # Worker pools
│   │   ├── secrets/
│   │   │   └── vault.go                 # Vault integration
│   │   ├── security/
│   │   │   ├── signing.go               # Request signing
│   │   │   ├── encryption.go            # Field encryption
│   │   │   └── rate_limit.go            # Adaptive rate limiting
│   │   ├── observability/
│   │   │   ├── logging/
│   │   │   │   └── zap.go               # Structured logging
│   │   │   ├── metrics/
│   │   │   │   └── prometheus.go        # Standard metrics
│   │   │   └── tracing/
│   │   │       └── otel.go              # OpenTelemetry
│   │   ├── config/
│   │   │   ├── loader.go
│   │   │   ├── validator.go
│   │   │   └── watcher.go
│   │   ├── errors/
│   │   │   ├── error.go
│   │   │   └── codes.go
│   │   └── testutil/
│   │       ├── testcontainers.go
│   │       ├── fixtures.go
│   │       └── assertions.go
│   ├── go.mod
│   └── go.sum
│
├── deployments/
│   ├── kubernetes/
│   │   ├── base/
│   │   │   ├── namespace.yaml
│   │   │   ├── network-policy.yaml
│   │   │   └── rbac.yaml
│   │   ├── services/
│   │   │   ├── auth/
│   │   │   ├── catalog/
│   │   │   ├── commerce/
│   │   │   ├── admin/
│   │   │   ├── notification/
│   │   │   └── gateway/
│   │   ├── platform/
│   │   │   ├── postgresql/
│   │   │   ├── redis/
│   │   │   ├── nats/
│   │   │   ├── kafka/
│   │   │   └── maxwell/
│   │   └── overlays/
│   │       ├── dev/
│   │       ├── staging/
│   │       └── prod/
│   ├── docker-compose.yml
│   └── helm/
│
├── scripts/
│   ├── generate-proto.sh
│   ├── generate-wire.sh
│   ├── migrate.sh
│   ├── test-all.sh
│   └── benchmark.sh
│
├── docs/
│   ├── architecture/
│   │   ├── GO_REDESIGN_MASTER.md      # This file
│   │   ├── DATABASE_DESIGN.md
│   │   ├── API_DESIGN.md
│   │   ├── EVENT_CATALOG.md
│   │   └── SECURITY_MODEL.md
│   ├── api/
│   └── runbooks/
│
├── go.work                         # Go workspace for monorepo
├── Makefile                        # Root makefile
├── buf.yaml                        # Protobuf config
├── buf.gen.yaml                    # Protobuf generation config
└── README.md
```

---

## 4. Detailed Implementation Phases

### Phase 0: Foundation & Tooling (Week 1)

#### 0.1 Go Workspace Setup
```bash
# Initialize go.work
go work init ./platform ./services/auth ./services/tenant ./services/catalog \
             ./services/commerce ./services/admin ./services/notification ./services/gateway

# Verify
go work sync
go build ./...
```

#### 0.2 Protobuf Tooling
```yaml
# buf.yaml
version: v1
breaking:
  use:
    - FILE
lint:
  use:
    - DEFAULT
  except:
    - PACKAGE_VERSION_SUFFIX
```

```yaml
# buf.gen.yaml
version: v1
plugins:
  - plugin: go
    out: gen/go
    opt: paths=source_relative
  - plugin: go-grpc
    out: gen/go
    opt: paths=source_relative,require_unimplemented_servers=false
  - plugin: grpc-gateway
    out: gen/go
    opt: paths=source_relative
  - plugin: openapiv2
    out: gen/openapi
    opt: logtostderr=true
```

#### 0.3 Wire DI Setup
```go
// wire.go (per service)
package main

import (
    "github.com/google/wire"
    "github.com/bhukkad/services/auth/internal/infrastructure/database"
    "github.com/bhukkad/services/auth/internal/domain/repository"
    "github.com/bhukkad/services/auth/internal/domain/service"
    "github.com/bhukkad/services/auth/internal/handler/grpc"
)

var ProviderSet = wire.NewSet(
    database.NewPool,
    repository.NewUserRepository,
    repository.NewTenantRepository,
    repository.NewSessionRepository,
    service.NewAuthService,
    service.NewTokenService,
    grpc.NewAuthHandler,
)
```

#### 0.4 CI/CD Pipeline Skeleton
```yaml
# .github/workflows/ci.yml
name: CI
on: [push, pull_request]
jobs:
  lint:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
      - run: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
      - run: golangci-lint run ./...
  
  test:
    runs-on: ubuntu-latest
    services:
      postgres:
        image: postgres:16-alpine
        env: { POSTGRES_PASSWORD: test }
        ports: [5432:5432]
      redis:
        image: redis:7-alpine
        ports: [6379:6379]
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
      - run: go test -race -coverprofile=coverage.out ./...
      - uses: codecov/codecov-action@v3
  
  proto:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: bufbuild/buf-action@v1
        with:
          subcommand: generate
      - uses: bufbuild/buf-action@v1
        with:
          subcommand: breaking
          args: --against-input '.git#branch=main'
```

#### 0.5 Deliverables Checklist
- [ ] `go.work` with all modules
- [ ] `buf.yaml`, `buf.gen.yaml` configured
- [ ] Wire DI working in auth service
- [ ] CI pipeline passing (lint, test, proto)
- [ ] Docker multi-arch builds working

---

### Phase 1: Platform Libraries (Week 2-3)

#### 1.1 GORM Multi-Tenant Plugin (`platform/pkg/database/gormx/plugin/tenant.go`)

**Requirements:**
- Auto-inject tenant_id on CREATE
- Filter all queries (READ/UPDATE/DELETE) by tenant_id
- Prevent tenant_id mutation
- Support exempt tables (platform tables)
- Production mode: require tenant context
- Comprehensive unit tests

**Key Implementation Details:**
```go
type TenantPlugin struct {
    ExemptTables map[string]bool  // Tables that bypass tenant filter
}

func (p *TenantPlugin) Initialize(db *gorm.DB) error {
    cb := db.Callback()
    // Query callbacks - add tenant filter
    cb.Query().Before("gorm:query").Register("tenant:before_query", p.addTenantFilter)
    cb.Row().Before("gorm:row").Register("tenant:before_row", p.addTenantFilter)
    cb.Raw().Before("gorm:raw").Register("tenant:before_raw", p.addTenantFilter)
    
    // Create callbacks - auto-set tenant_id
    cb.Create().Before("gorm:create").Register("tenant:before_create", p.setTenantOnCreate)
    
    // Update callbacks - prevent tenant_id changes
    cb.Update().Before("gorm:update").Register("tenant:before_update", p.preventTenantChange)
    
    // Delete callbacks - add tenant filter
    cb.Delete().Before("gorm:delete").Register("tenant:before_delete", p.addTenantFilter)
    return nil
}
```

**Testing:**
```go
func TestTenantPlugin_FilterApplied(t *testing.T) {
    // Test Find(), First(), Where() all get tenant filter
    // Test Create() auto-sets tenant_id
    // Test Update() prevents tenant_id change
    // Test exempt tables bypass
    // Test platform admin bypass via context
}
```

#### 1.2 Optimized pgxpool (`platform/pkg/database/pool.go`)

**Requirements:**
- Auto-size pool: max_conns = cpu_cores * 8 (SSD), min_conns = max_conns / 4
- Prepared statement caching: QueryExecModeCacheDescribe
- Connection lifecycle hooks (BeforeAcquire/AfterRelease)
- Prometheus metrics export
- Health checks with configurable interval
- OpenTelemetry tracing integration

**Metrics to Export:**
```go
var (
    PoolAcquiredConns = prometheus.NewGauge(...)
    PoolIdleConns = prometheus.NewGauge(...)
    PoolTotalConns = prometheus.NewGauge(...)
    PoolMaxConns = prometheus.NewGauge(...)
    PoolEmptyAcquireCount = prometheus.NewCounter(...)
    PoolCanceledAcquireCount = prometheus.NewCounter(...)
    PoolAcquireDuration = prometheus.NewHistogram(...)
)
```

#### 1.3 gRPC Interceptors (`platform/pkg/grpc/interceptor/`)

**Tenant Interceptor:**
```go
func TenantUnaryInterceptor() grpc.UnaryServerInterceptor {
    return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
        tc, err := extractTenantContext(ctx)
        if err != nil { return nil, err }
        ctx = plugin.WithTenantID(ctx, tc.TenantID)
        if tc.IsPlatformAdmin { ctx = plugin.WithPlatformAdmin(ctx) }
        ctx = context.WithValue(ctx, TenantContextKey, tc)
        return handler(ctx, req)
    }
}
```

**Auth Interceptor (JWT validation):**
- Extract Bearer token
- Validate via JWKSManager (cached)
- Set claims in context
- Return gRPC status codes

**Other Interceptors:**
- Logging: structured with trace_id, tenant_id
- Metrics: RED method (rate, errors, duration)
- Retry: exponential backoff with jitter
- Circuit breaker: gobreaker integration
- Request signing: HMAC-SHA256 verification

#### 1.4 RS256 JWT with JWKS (`platform/pkg/auth/jwt/jwks.go`)

**Requirements:**
- JWKSManager with HTTP fetch + background refresh (1hr)
- Cache public keys with TTL
- Validate issuer, audience, expiration, key ID
- Support RS256, RS384, RS512
- Handle key rotation gracefully (overlap period)
- Typed errors: expired, invalid signature, invalid claims, missing kid

**Claims Structure:**
```go
type Claims struct {
    UserID      string
    Email       string
    TenantID    uuid.UUID
    Roles       []string
    Permissions []string
    Metadata    map[string]string
    jwt.RegisteredClaims
}
```

#### 1.5 Vault Secret Management (`platform/pkg/secrets/vault.go`)

**Requirements:**
- AppRole authentication
- KV v2 read with 5min cache
- Database credential rotation
- Circuit breaker for Vault unavailability
- Fallback to env vars for local dev
- Token auto-renewal

#### 1.6 Redis Sorted Set Metering (`platform/pkg/metering/redis_metering.go`)

**Requirements:**
- 3 Lua scripts for atomicity:
  - `increment`: ZREMRANGEBYSCORE + ZADD + EXPIRE
  - `check_and_increment`: atomic quota check + increment
  - `get_series`: bucketized time series
- Key format: `metering:{tenant_id}:{metric}`
- Prometheus metrics export

**Lua Scripts:**
```lua
-- check_and_increment (atomic)
local key = KEYS[1]
local now = tonumber(ARGV[1])
local window = tonumber(ARGV[2])
local count = tonumber(ARGV[3])
local limit = tonumber(ARGV[4])
local windowStart = now - window

redis.call('ZREMRANGEBYSCORE', key, '-inf', windowStart)
local entries = redis.call('ZRANGE', key, 0, -1)
local total = 0
for _, entry in ipairs(entries) do
    local c = tonumber(string.match(entry, '^(%d+)'))
    if c then total = total + c end
end

if total + count > limit then
    return {0, total} -- denied
end

redis.call('ZADD', key, now, tostring(count) .. ':' .. now)
redis.call('EXPIRE', key, math.ceil(window / 1000) + 60)
return {1, total + count} -- allowed
```

#### 1.7 Worker Pool (`platform/pkg/worker/pool.go`)

**Requirements:**
- Bounded queue depth and worker count
- Tenant context propagation via SubmitWithTenant
- Metrics: active, completed, failed
- Panic recovery without crashing pool
- Graceful shutdown with queue drain

#### 1.8 OpenTelemetry Tracing (`platform/pkg/observability/tracing/otel.go`)

**Requirements:**
- OTLP HTTP exporter
- Resource attributes: service.name, version, environment
- Sampler: TraceIDRatioBased(0.1) for production
- Fiber middleware: extract traceparent, add tenant_id/user_id
- gRPC interceptors: inject/extract trace context
- Kafka producer/consumer interceptors
- Redis hook for command tracing
- Standard span attributes: tenant.id, user.id, http.route, rpc.method, db.statement

#### 1.9 Request Signing (`platform/pkg/security/signing.go`)

**Requirements:**
- HMAC-SHA256 with nonce + timestamp
- Canonicalization: METHOD\nPATH\nSORTED_QUERY_PARAMS\nBODY_HASH\nTIMESTAMP\nNONCE
- Timestamp validation: reject if > 5min clock skew
- Nonce replay protection: Redis SET NX with 5min TTL
- Constant-time comparison (hmac.Equal)
- gRPC interceptor and Fiber middleware variants

#### 1.10 Deliverables Checklist
- [ ] GORM tenant plugin with tests
- [ ] Optimized pgxpool with metrics
- [ ] gRPC interceptors (tenant, auth, logging, metrics, retry, circuit breaker, signing)
- [ ] RS256 JWT with JWKS
- [ ] Vault client with dynamic secrets
- [ ] Redis metering with Lua scripts
- [ ] Worker pool with context propagation
- [ ] OpenTelemetry tracing with tenant correlation
- [ ] Request signing with replay protection
- [ ] All platform libs have unit tests > 80% coverage

---

### Phase 2: Auth & Tenant Services (Week 4-5)

#### 2.1 Auth Service

**Database Migration (`services/auth/internal/infrastructure/database/migrations/V001__auth_tables.sql`):**
```sql
-- Users table
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email VARCHAR(255) NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    first_name VARCHAR(100) NOT NULL,
    last_name VARCHAR(100) NOT NULL,
    phone VARCHAR(20),
    roles TEXT[] DEFAULT '{}',
    scopes TEXT[] DEFAULT '{}',
    tenant_id UUID NOT NULL REFERENCES tenants(id),
    is_active BOOLEAN DEFAULT true,
    is_verified BOOLEAN DEFAULT false,
    email_verified BOOLEAN DEFAULT false,
    phone_verified BOOLEAN DEFAULT false,
    mfa_enabled BOOLEAN DEFAULT false,
    mfa_secret VARCHAR(255),
    last_login_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);
CREATE UNIQUE INDEX idx_users_email_tenant ON users(email, tenant_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_users_tenant_id ON users(tenant_id);

-- Sessions table
CREATE TABLE sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id),
    tenant_id UUID NOT NULL REFERENCES tenants(id),
    access_token_hash VARCHAR(255) NOT NULL,
    refresh_token_hash VARCHAR(255) NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    user_agent TEXT,
    ip_address INET,
    revoked_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX idx_sessions_tenant_user ON sessions(tenant_id, user_id);
CREATE INDEX idx_sessions_refresh_token ON sessions(refresh_token_hash);

-- MFA Devices
CREATE TABLE mfa_devices (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id),
    tenant_id UUID NOT NULL REFERENCES tenants(id),
    name VARCHAR(100),
    secret VARCHAR(255) NOT NULL,
    backup_codes TEXT[],
    created_at TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX idx_mfa_user_tenant ON mfa_devices(user_id, tenant_id);

-- OAuth Clients
CREATE TABLE oauth_clients (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    client_id VARCHAR(100) UNIQUE NOT NULL,
    client_secret_hash VARCHAR(255) NOT NULL,
    name VARCHAR(255),
    redirect_uris TEXT[],
    scopes TEXT[],
    tenant_id UUID REFERENCES tenants(id),
    created_at TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX idx_oauth_client_tenant ON oauth_clients(tenant_id);

-- Enable RLS
ALTER TABLE users ENABLE ROW LEVEL SECURITY;
ALTER TABLE sessions ENABLE ROW LEVEL SECURITY;
ALTER TABLE mfa_devices ENABLE ROW LEVEL SECURITY;
ALTER TABLE oauth_clients ENABLE ROW LEVEL SECURITY;

CREATE POLICY tenant_isolation ON users USING (tenant_id = current_tenant_id());
CREATE POLICY tenant_isolation ON sessions USING (tenant_id = current_tenant_id());
CREATE POLICY tenant_isolation ON mfa_devices USING (tenant_id = current_tenant_id());
CREATE POLICY tenant_isolation ON oauth_clients USING (tenant_id = current_tenant_id() OR tenant_id IS NULL);
```

**Entity Models:**
```go
// services/auth/internal/domain/entity/user.go
type User struct {
    gormx.BaseModel
    Email           Email              `gorm:"type:varchar(255);uniqueIndex:idx_user_email_tenant;not null"`
    PasswordHash    string             `gorm:"column:password_hash;type:varchar(255);not null" json:"-"`
    FirstName       string             `gorm:"type:varchar(100);not null"`
    LastName        string             `gorm:"type:varchar(100);not null"`
    Phone           *string            `gorm:"type:varchar(20);uniqueIndex:idx_user_phone_tenant"`
    Roles           []string           `gorm:"type:text[];default:'{}'"`
    Scopes          []string           `gorm:"type:text[];default:'{}'"`
    TenantID        uuid.UUID          `gorm:"type:uuid;not null;index:idx_user_tenant"`
    IsActive        bool               `gorm:"default:true;not null"`
    IsVerified      bool               `gorm:"default:false;not null"`
    EmailVerified   bool               `gorm:"default:false;not null"`
    PhoneVerified   bool               `gorm:"default:false;not null"`
    MFAEnabled      bool               `gorm:"default:false;not null"`
    MFASecret       *string            `gorm:"type:varchar(255)"`
    LastLoginAt     *time.Time         `gorm:"column:last_login_at"`
    // Relationships
    Sessions        []*Session         `gorm:"foreignKey:UserID" json:"-"`
    MFADevices      []*MFADevice       `gorm:"foreignKey:UserID" json:"-"`
}
```

**Service Implementation:**
```go
// Register: validate, bcrypt hash, create user+tenant, send verification email
// Login: verify credentials, check MFA, generate RS256 token pair, store session
// RefreshToken: validate refresh token, rotate, issue new access+refresh
// MFA: TOTP with QR code, backup codes
// Session management: list, revoke
```

**Kafka Events (via outbox pattern):**
- UserRegistered, UserLoggedIn, TokenRefreshed, MFAEnabled

#### 2.2 Tenant Service

**Entity:**
```go
type Tenant struct {
    gormx.BaseModel
    Name            string         `gorm:"type:varchar(255);not null;index:idx_tenant_name"`
    Slug            string         `gorm:"type:varchar(100);uniqueIndex:idx_tenant_slug;not null"`
    Domain          *string        `gorm:"type:varchar(255);uniqueIndex:idx_tenant_domain"`
    LogoURL         *string        `gorm:"type:varchar(500)"`
    Status          TenantStatus   `gorm:"type:varchar(20);default:'pending';not null;index:idx_tenant_status"`
    Settings        JSONMap        `gorm:"type:jsonb;default:'{}'"`
    FeatureFlags    JSONMap        `gorm:"type:jsonb;default:'{}'"`
    BillingEmail    *string        `gorm:"type:varchar(255)"`
    TrialEndsAt     *time.Time     `gorm:"column:trial_ends_at"`
    SubscriptionID  *string        `gorm:"type:varchar(100)"`
    OwnerID         uuid.UUID      `gorm:"type:uuid;not null;index:idx_tenant_owner"`
}
```

**Onboarding Wizard (5 Steps):**
1. Company Info → 2. Domain → 3. Plan → 4. Features → 5. Complete

**Domain Verification:**
- Methods: DNS TXT, DNS CNAME, HTTP file
- Token generation: crypto/rand 32 bytes hex
- Background worker: periodic re-check, expire after 24hr
- On success: update tenant domain, status ACTIVE, emit DomainVerified event

**Feature Flags:**
- GetFeatureFlags: merge defaults + tenant overrides
- UpdateFeatureFlags: bulk update tenant overrides
- SetFeatureFlagOverride: single flag with targeting rules
- Support: boolean, string, JSON value types

**Metering Integration:**
- GetUsage: query Redis metering for metrics
- GetQuota: return current + limit + utilization
- SetQuota: update limits in tenant settings

#### 2.3 Deliverables Checklist
- [ ] Auth service: migrations, entities, repositories, services, handlers
- [ ] Auth service: unit/integration/contract tests
- [ ] Tenant service: migrations, entities, onboarding, domain verification
- [ ] Tenant service: feature flags, metering integration
- [ ] Both services: gRPC contracts defined in proto
- [ ] RLS policies enabled on all tables
- [ ] JWKS endpoint serving public keys

---

### Phase 3: Core Business Services (Week 6-9)

#### 3.1 Catalog Service

**Entities:**
```go
// Restaurant
type Restaurant struct {
    gormx.BaseModel
    TenantID   uuid.UUID
    Name       string
    Description string
    Address    Address
    Phone      string
    Email      string
    Timezone   string
    IsActive   bool
}

// Menu
type Menu struct {
    gormx.BaseModel
    TenantID      uuid.UUID
    RestaurantID  uuid.UUID
    Name          string
    Description   string
    IsActive      bool
}

// MenuItem
type MenuItem struct {
    gormx.BaseModel
    TenantID         uuid.UUID
    RestaurantID     uuid.UUID
    MenuID           uuid.UUID
    CategoryID       *uuid.UUID
    Name             string
    Description      string
    Price            decimal.Decimal
    Currency         string
    ImageURL         *string
    IsAvailable      bool
    PrepTime         int
    Tags             []string
    NutritionalInfo  JSONMap
}

// Category (hierarchical)
type Category struct {
    gormx.BaseModel
    TenantID      uuid.UUID
    RestaurantID  uuid.UUID
    Name          string
    ParentID      *uuid.UUID
    SortOrder     int
}

// Cuisine
type Cuisine struct {
    gormx.BaseModel
    TenantID   uuid.UUID
    Name       string
    Description string
}
```

**Search Integration (Maxwell CDC → Elasticsearch):**
- Maxwell captures INSERT/UPDATE/DELETE
- Kafka consumer indexes to Elasticsearch
- SearchService: full-text, filters, geo, facets

#### 3.2 Commerce Service - Orders

**Order Entity (20 states):**
```go
type Order struct {
    gormx.BaseModel
    TenantID           uuid.UUID
    CustomerID         uuid.UUID
    RestaurantID       uuid.UUID
    Status             OrderStatus
    // Financial
    Subtotal           decimal.Decimal
    DeliveryFee        decimal.Decimal
    Tax                decimal.Decimal
    Discount           decimal.Decimal
    Tip                decimal.Decimal
    Total              decimal.Decimal
    Currency           string
    // Addresses
    DeliveryAddressID  uuid.UUID
    BillingAddressID   *uuid.UUID
    // Timing
    ScheduledAt        *time.Time
    EstimatedDeliveryAt *time.Time
    DeliveredAt        *time.Time
    Version            int  // Optimistic locking
}

type OrderItem struct {
    gormx.BaseModel
    OrderID        uuid.UUID
    MenuItemID     uuid.UUID
    Name           string
    Quantity       int
    UnitPrice      decimal.Decimal
    TotalPrice     decimal.Decimal
    Customizations JSONMap
}
```

**Saga Orchestrator:**
```
Steps: CreateOrder → ReserveInventory → ProcessPayment → ConfirmOrder → NotifyRestaurant
Compensation: RefundPayment → ReleaseInventory → CancelOrder
State machine with persistence
```

**Idempotency:**
- IdempotencyKey on all mutation requests
- Store in Redis with 24hr TTL
- Return cached response on duplicate

**Outbox Pattern:**
- OrderCreated, OrderConfirmed, OrderCancelled, OrderDelivered
- Transactional outbox table + relay to Kafka

#### 3.3 Commerce Service - Payments

**Payment Entity:**
```go
type Payment struct {
    gormx.BaseModel
    TenantID        uuid.UUID
    OrderID         uuid.UUID
    CustomerID      uuid.UUID
    Amount          decimal.Decimal
    Currency        string
    Provider        string
    GatewayRef      string
    Status          PaymentStatus
    IdempotencyKey  string
    Metadata        JSONMap
}
```

**Gateway Abstraction:**
```go
type PaymentGateway interface {
    Charge(ctx context.Context, req ChargeRequest) (*ChargeResponse, error)
    Refund(ctx context.Context, req RefundRequest) (*RefundResponse, error)
    VerifyWebhook(payload []byte, signature string) error
    GetStatus(ctx context.Context, gatewayRef string) (PaymentStatus, error)
}

var gateways = map[string]func() PaymentGateway{
    "stripe": func() PaymentGateway { return NewStripeGateway() },
    "razorpay": func() PaymentGateway { return NewRazorpayGateway() },
}
```

**Webhook Handler:**
- Verify signature (platform-lib/security/signing)
- Idempotent processing (webhook event ID)
- Update payment status, emit events

**Settlement:**
- Daily batch: calculate restaurant payouts
- Commission tiers
- Generate settlement records, initiate payouts

**Dunning:**
- Retry failed payments: 1hr, 6hr, 24hr, 72hr
- Exponential backoff with jitter
- Notify customer on each retry

#### 3.4 Admin Service

**Analytics (Materialized Views):**
```sql
-- Refreshed via Maxwell CDC consumer
CREATE MATERIALIZED VIEW mv_revenue_daily AS
SELECT tenant_id, date, 
       COUNT(*) as orders, SUM(total) as revenue,
       COUNT(DISTINCT customer_id) as active_users
FROM orders WHERE deleted_at IS NULL
GROUP BY tenant_id, date;

CREATE MATERIALIZED VIEW mv_restaurant_performance AS
SELECT tenant_id, restaurant_id, period,
       AVG(prep_time) as prep_time_avg,
       AVG(delivery_time) as delivery_time_avg,
       AVG(rating) as avg_rating
FROM deliveries GROUP BY tenant_id, restaurant_id, period;
```

**gRPC APIs:**
- GetRevenueAggregate(from, to, interval)
- GetRestaurantPerformance(filter, pagination)
- GetUserMetrics(tenant_id, cohort)
- ExportReport(stream): CSV/JSON streaming

**Billing:**
- Webhook handler for Stripe/Razorpay
- GST-compliant invoice generation (PDF)
- Usage billing from metering
- Dunning integration

#### 3.5 Deliverables Checklist
- [ ] Catalog service: entities, search, CDC sync
- [ ] Commerce orders: saga, idempotency, outbox
- [ ] Commerce payments: multi-gateway, webhooks, settlement, dunning
- [ ] Admin analytics: materialized views, streaming exports
- [ ] Admin billing: webhooks, GST invoices, usage billing
- [ ] All services: gRPC contracts, unit/integration/contract tests
- [ ] CDC pipeline: Maxwell → Kafka → consumers working

---

### Phase 4: Gateway & Infrastructure (Week 10-11)

#### 4.1 API Gateway

**Structure:**
```
services/gateway/
├── cmd/server/main.go
├── internal/
│   ├── handler/gateway.go
│   ├── middleware/
│   │   ├── auth.go          # JWKS validation
│   │   ├── ratelimit.go     # Per-tenant + per-IP
│   │   ├── logging.go       # Structured with trace_id
│   │   └── signing.go       # Request verification
```

**gRPC-Gateway:**
- Generate HTTP handlers from proto annotations
- Custom marshalers for UUID, Timestamp
- Error mapping: gRPC codes → HTTP status

**Auth Middleware:**
- Extract Bearer token
- Validate via JWKSManager (cached)
- Extract tenant_id, user_id, roles
- Set x-tenant-id header for upstream gRPC

**Rate Limiting:**
- Per-tenant: metering.CheckQuotaAndIncrement()
- Per-IP: Redis sliding window
- Configurable limits per endpoint

**Observability:**
- Structured logging with trace_id, tenant_id
- Prometheus metrics: request_duration, request_total
- OpenTelemetry trace propagation

#### 4.2 Maxwell CDC Configuration

**Docker Compose:**
```yaml
maxwell:
  image: zendesk/maxwell:latest
  environment:
    - MYSQL_HOST=postgresql
    - MYSQL_USER=maxwell
    - MYSQL_PASSWORD=${MAXWELL_PASSWORD}
    - PRODUCER=kafka
    - KAFKA_BOOTSTRAP_SERVERS=kafka:9092
    - KAFKA_TOPIC=maxwell
    - CONFIG_FILE=/etc/maxwell/config.properties
  volumes:
    - ./maxwell/config.properties:/etc/maxwell/config.properties
```

**Config:**
```
host=postgresql
user=maxwell
password=${MAXWELL_PASSWORD}
producer=kafka
kafka.bootstrap.servers=kafka:9092
kafka.topic=maxwell
kafka.partition_by=table
binlog_format=ROW
include_tables=*.users,*.orders,*.restaurants,*.menu_items,*.payments,*.deliveries
```

**Consumer Services:**
- Catalog: index to Elasticsearch
- Admin: refresh materialized views
- Cache: invalidate Redis keys
- Audit: store to audit log

#### 4.3 Kubernetes with Istio

**Base Manifests (kustomize):**
```
kubernetes/
├── base/
│   ├── namespace.yaml
│   ├── network-policy.yaml
│   └── rbac.yaml
├── services/
│   ├── auth/
│   │   ├── deployment.yaml
│   │   ├── service.yaml
│   │   ├── hpa.yaml
│   │   ├── pdb.yaml
│   │   └── servicemonitor.yaml
│   └── ... (other services)
├── platform/
│   ├── postgresql/
│   ├── redis/
│   ├── kafka/
│   └── maxwell/
└── overlays/
    ├── dev/
    ├── staging/
    └── prod/
```

**Istio Configuration:**
```yaml
# peerauthentication.yaml
apiVersion: security.istio.io/v1beta1
kind: PeerAuthentication
metadata:
  name: default
  namespace: bhukkad
spec:
  mtls:
    mode: STRICT

# authorizationpolicy.yaml (per service)
apiVersion: security.istio.io/v1beta1
kind: AuthorizationPolicy
metadata:
  name: auth-service-authz
  namespace: bhukkad
spec:
  selector:
    matchLabels:
      app: auth-service
  rules:
  - from:
    - source:
        principals: ["cluster.local/ns/bhukkad/sa/gateway"]
    - source:
        principals: ["cluster.local/ns/bhukkad/sa/tenant-service"]

# destinationrule.yaml
apiVersion: networking.istio.io/v1beta1
kind: DestinationRule
metadata:
  name: auth-service-dr
  namespace: bhukkad
spec:
  host: auth-service.bhukkad.svc.cluster.local
  trafficPolicy:
    connectionPool:
      tcp:
        maxConnections: 1000
      http:
        h2UpgradePolicy: UPGRADE
        http2MaxRequests: 1000
        maxRequestsPerConnection: 100
    circuitBreaker:
      consecutive5xxErrors: 5
      interval: 30s
      baseEjectionTime: 60s
      maxEjectionPercent: 50
```

#### 4.4 CI/CD Pipeline

```yaml
# .github/workflows/cd.yml
name: CD
on:
  workflow_run:
    workflows: ["CI"]
    types: [completed]
    branches: [main]
jobs:
  deploy-dev:
    if: github.ref == 'refs/heads/main'
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - name: Deploy to dev
        run: |
          kubectl config use-context dev
          kustomize build kubernetes/overlays/dev | kubectl apply -f -
  
  deploy-staging:
    needs: deploy-dev
    if: github.event.workflow_run.conclusion == 'success'
    runs-on: ubuntu-latest
    environment: staging
    steps:
      - uses: actions/checkout@v4
      - name: Deploy to staging
        run: |
          kubectl config use-context staging
          kustomize build kubernetes/overlays/staging | kubectl apply -f -
      - name: Smoke tests
        run: ./scripts/smoke-tests.sh staging
  
  deploy-prod:
    needs: deploy-staging
    if: github.event.workflow_run.conclusion == 'success'
    runs-on: ubuntu-latest
    environment: production
    steps:
      - uses: actions/checkout@v4
      - name: Deploy to production
        run: |
          kubectl config use-context prod
          kustomize build kubernetes/overlays/prod | kubectl apply -f -
      - name: Smoke tests
        run: ./scripts/smoke-tests.sh prod
```

#### 4.5 Deliverables Checklist
- [ ] Gateway: gRPC-Gateway, auth, rate limiting, observability
- [ ] Maxwell CDC: configured, capturing all tenant tables
- [ ] K8s manifests: all services, Istio mTLS, AuthZ, circuit breakers
- [ ] CI/CD: dev auto-deploy, staging/prod manual approval, smoke tests
- [ ] Secrets: Vault Agent Injector, ExternalSecrets operator

---

### Phase 5: Testing & Validation (Week 12)

#### 5.1 Cross-Tenant Isolation Test Suite

**Shared Test Package:**
```go
// platform/pkg/testutil/multitenant.go
func SetupTestTenants(t *testing.T, db *gorm.DB) (tenant1, tenant2 *Tenant) {
    // Create 2+ tenants with test data
}

func WithTenantContext(ctx context.Context, tenantID uuid.UUID) context.Context {
    return plugin.WithTenantID(ctx, tenantID)
}

func AssertIsolation(t *testing.T, repo Repository, tenantA, tenantB uuid.UUID) {
    // Create in tenant A, query from tenant B → empty
    // Update in tenant A, query from tenant B → not found
    // Delete in tenant A, query from tenant B → not found
    // List in tenant A → only tenant A records
    // Platform admin → all records
}
```

**Per-Service Tests:**
```go
// services/{svc}/test/integration/multitenant_test.go
func TestCrossTenantIsolation(t *testing.T) {
    // Test all repositories with tenant context
    // Test gRPC handlers with x-tenant-id header
    // Test platform admin bypass
    // Test direct SQL with SET LOCAL app.current_tenant
}
```

**RLS-Specific Tests:**
- Raw SQL with SET LOCAL app.current_tenant
- Verify pg_policies enforced
- Test index usage with EXPLAIN

#### 5.2 Chaos Engineering (LitmusChaos)

**Experiments:**
```yaml
# services/{svc}/test/chaos/db_failure.yaml
apiVersion: litmuschaos.io/v1alpha1
kind: ChaosExperiment
metadata:
  name: db-failure
spec:
  definition:
    scope: Namespaced
    permissions:
      - apiGroups: [""]
        resources: ["pods"]
        verbs: ["get", "list", "delete"]
    steps:
      - name: kill-db-pod
        templateRef:
          name: pod-delete
          parameters:
            - name: TARGET_PODS
              value: "postgresql-*"
```

**Metrics Validation:**
- Error rate < 1% during chaos
- Latency p99 < 2x baseline
- No data loss
- Recovery time < 30s

**Scheduling:**
- Nightly in staging
- On-demand via GitHub Actions workflow_dispatch
- Block production deploy if chaos fails

#### 5.3 Load Testing (k6)

```javascript
// tests/load/k6-scenarios.js
export const options = {
  stages: [
    { duration: '2m', target: 100 },
    { duration: '5m', target: 500 },
    { duration: '2m', target: 1000 },
    { duration: '5m', target: 1000 },
    { duration: '2m', target: 0 },
  ],
  thresholds: {
    http_req_duration: ['p(95)<500', 'p(99)<1000'],
    http_req_failed: ['rate<0.01'],
    grpc_req_duration: ['p(95)<200'],
  },
};

export default function() {
  const token = login();
  createOrder(token);
  getCatalog(token);
  searchRestaurants(token);
}
```

#### 5.4 Contract Testing (Pact)

```go
// services/auth/test/contract/provider_test.go
func TestAuthProviderContract(t *testing.T) {
    provider := dsl.NewProvider(dsl.ProviderConfig{
        ProviderName: "AuthService",
        Port:         9090,
    })
    provider.AddInteraction().
        Given("a valid user exists").
        UponReceiving("a login request").
        WithRequest("POST", "/api/v1/auth/login", ...).
        WillRespondWith(200, ...)
    
    err := provider.VerifyProvider(t, dsl.VerifyProviderConfig{
        ProviderBaseURL: "http://localhost:8080",
        PactURLs:        []string{"./pacts/auth_service-consumer.json"},
    })
    require.NoError(t, err)
}
```

#### 5.5 Deliverables Checklist
- [ ] Cross-tenant isolation tests for all 47 tenant-scoped tables
- [ ] Chaos experiments: db, kafka, redis, network, dependency, pod kill
- [ ] Load tests: 1000 RPS sustained, p99 < 1s
- [ ] Contract tests: all gRPC services verified
- [ ] CI integration: all tests pass in pipeline
- [ ] Documentation: runbooks, SLO dashboards, architecture diagrams

---

## 5. Additional Optimization & Robustness Points

### 5.1 Database Optimizations

#### 5.1.1 Connection Pool Tuning
```go
// Advanced pool configuration
poolConfig.ConnConfig.DefaultQueryExecMode = pgxpool.QueryExecModeCacheDescribe
poolConfig.ConnConfig.PreferSimpleProtocol = true  // For simple queries
poolConfig.MaxConnLifetime = 30 * time.Minute
poolConfig.MaxConnIdleTime = 5 * time.Minute
poolConfig.HealthCheckPeriod = 1 * time.Minute

// BeforeAcquire hook - validate connection
poolConfig.BeforeAcquire = func(ctx context.Context, c *pgxpool.Conn) bool {
    return c.Ping(ctx) == nil
}

// AfterRelease hook - reset session state
poolConfig.AfterRelease = func(c *pgxpool.Conn) bool {
    _, err := c.Exec(context.Background(), "RESET ALL")
    return err == nil
}
```

#### 5.1.2 Query Optimization
```go
// Use prepared statements with named params
func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*User, error) {
    const query = `SELECT * FROM users WHERE email = @email AND deleted_at IS NULL`
    args := pgx.NamedArgs{"email": email}
    return r.queryOne(ctx, query, args)
}

// Batch operations for bulk inserts
func (r *OrderRepository) CreateItems(ctx context.Context, items []*OrderItem) error {
    return r.db.Transaction(func(tx *gorm.DB) error {
        return tx.CreateInBatches(items, 100).Error
    })
}

// Cursor-based pagination for large datasets
func (r *OrderRepository) ListOrdersCursor(ctx context.Context, afterID uuid.UUID, limit int) ([]*Order, error) {
    query := r.db.Where("tenant_id = ? AND id > ?", GetTenantID(ctx), afterID).
        Order("id ASC").Limit(limit)
    return query.Find(&orders).Error
}
```

#### 5.1.3 Indexing Strategy
```sql
-- Composite indexes for common query patterns
CREATE INDEX CONCURRENTLY idx_orders_tenant_status_created ON orders(tenant_id, status, created_at DESC);
CREATE INDEX CONCURRENTLY idx_orders_tenant_customer_created ON orders(tenant_id, customer_id, created_at DESC);
CREATE INDEX CONCURRENTLY idx_order_items_order_menu ON order_items(order_id, menu_item_id);
CREATE INDEX CONCURRENTLY idx_deliveries_tenant_agent_status ON deliveries(tenant_id, agent_id, status);
CREATE INDEX CONCURRENTLY idx_payments_tenant_order_status ON payments(tenant_id, order_id, status);

-- Partial indexes for soft deletes
CREATE INDEX CONCURRENTLY idx_users_email_active ON users(email) WHERE deleted_at IS NULL AND is_active = true;
CREATE INDEX CONCURRENTLY idx_restaurants_tenant_active ON restaurants(tenant_id) WHERE deleted_at IS NULL AND is_active = true;

-- Covering indexes for frequent selects
CREATE INDEX CONCURRENTLY idx_orders_tenant_covering ON orders(tenant_id, status) INCLUDE (customer_id, total, created_at);
```

#### 5.1.4 Read Replicas
```go
// Configure read/write split
type DBPool struct {
    Primary   *gorm.DB
    Replicas  []*gorm.DB
    current   uint64
}

func (p *DBPool) ReadDB() *gorm.DB {
    if len(p.Replicas) == 0 {
        return p.Primary
    }
    idx := atomic.AddUint64(&p.current, 1) % uint64(len(p.Replicas))
    return p.Replicas[idx]
}

func (p *DBPool) WriteDB() *gorm.DB {
    return p.Primary
}
```

### 5.2 Redis Optimizations

#### 5.2.1 Pipeline & Batching
```go
func (s *CacheService) MGet(ctx context.Context, keys []string) (map[string]string, error) {
    pipe := s.client.Pipeline()
    cmds := make(map[string]*redis.StringCmd)
    for _, key := range keys {
        cmds[key] = pipe.Get(ctx, key)
    }
    _, err := pipe.Exec(ctx)
    if err != nil && err != redis.Nil {
        return nil, err
    }
    result := make(map[string]string)
    for key, cmd := range cmds {
        if val, err := cmd.Result(); err == nil {
            result[key] = val
        }
    }
    return result, nil
}

func (s *CacheService) MSet(ctx context.Context, data map[string]string, ttl time.Duration) error {
    pipe := s.client.Pipeline()
    for key, val := range data {
        pipe.Set(ctx, key, val, ttl)
    }
    _, err := pipe.Exec(ctx)
    return err
}
```

#### 5.2.2 Lua Scripts for Atomic Operations
```go
// Rate limiter with sliding window (atomic)
rateLimiterScript := redis.NewScript(`
    local key = KEYS[1]
    local limit = tonumber(ARGV[1])
    local window = tonumber(ARGV[2])
    local now = tonumber(ARGV[3])
    local windowStart = now - window
    
    redis.call('ZREMRANGEBYSCORE', key, '-inf', windowStart)
    local count = redis.call('ZCARD', key)
    
    if count >= limit then
        return {0, count}
    end
    
    redis.call('ZADD', key, now, tostring(now))
    redis.call('EXPIRE', key, math.ceil(window / 1000) + 1)
    return {1, count + 1}
`)

func (s *RateLimiter) Allow(ctx context.Context, key string, limit int, window time.Duration) (bool, int, error) {
    result, err := rateLimiterScript.Run(ctx, s.client, []string{key}, limit, window.Milliseconds(), time.Now().UnixMilli()).Slice()
    if err != nil { return false, 0, err }
    return result[0].(int64) == 1, int(result[1].(int64)), nil
}
```

#### 5.2.3 Redis Cluster Hash Tags
```go
// Use hash tags to keep tenant data on same shard
func tenantKey(tenantID uuid.UUID, suffix string) string {
    return "{tenant:" + tenantID.String() + "}:" + suffix
}

// Keys: {tenant:abc-123}:orders, {tenant:abc-123}:cache, {tenant:abc-123}:metering
// All guaranteed to be on same Redis shard
```

### 5.3 gRPC Optimizations

#### 5.3.1 Connection Pooling
```go
// platform/pkg/grpc/client/pool.go
type ClientPool struct {
    conns     chan *grpc.ClientConn
    target    string
    opts      []grpc.DialOption
    maxConns  int
}

func NewClientPool(target string, maxConns int, opts ...grpc.DialOption) *ClientPool {
    p := &ClientPool{
        conns:    make(chan *grpc.ClientConn, maxConns),
        target:   target,
        opts:     opts,
        maxConns: maxConns,
    }
    // Pre-warm connections
    for i := 0; i < maxConns; i++ {
        conn, _ := grpc.Dial(target, opts...)
        p.conns <- conn
    }
    return p
}

func (p *ClientPool) Get(ctx context.Context) (*grpc.ClientConn, error) {
    select {
    case conn := <-p.conns:
        return conn, nil
    case <-ctx.Done():
        return nil, ctx.Err()
    }
}

func (p *ClientPool) Put(conn *grpc.ClientConn) {
    select {
    case p.conns <- conn:
    default:
        conn.Close() // Pool full, close excess
    }
}
```

#### 5.3.2 Compression & Keepalive
```go
grpc.Dial(target,
    grpc.WithDefaultCallOptions(
        grpc.UseCompressor("gzip"),
        grpc.MaxCallRecvMsgSize(1024*1024*10), // 10MB
        grpc.MaxCallSendMsgSize(1024*1024*10),
    ),
    grpc.WithKeepaliveParams(keepalive.ClientParameters{
        Time:                10 * time.Second,
        Timeout:             3 * time.Second,
        PermitWithoutStream: true,
    }),
    grpc.WithConnectParams(grpc.ConnectParams{
        Backoff:           backoff.Config{BaseDelay: 100 * time.Millisecond, Multiplier: 1.6, MaxDelay: 3 * time.Second},
        MinConnectTimeout: 5 * time.Second,
    }),
)
```

#### 5.3.3 Streaming Optimization
```go
// Server-side streaming with batching
func (s *OrderServer) StreamOrders(req *StreamOrdersRequest, stream Order_StreamOrdersServer) error {
    batchSize := 100
    var batch []*Order
    
    for order := range s.orderChan {
        batch = append(batch, order)
        if len(batch) >= batchSize {
            if err := stream.Send(&StreamOrdersResponse{Orders: batch}); err != nil {
                return err
            }
            batch = batch[:0]
        }
    }
    
    if len(batch) > 0 {
        return stream.Send(&StreamOrdersResponse{Orders: batch})
    }
    return nil
}
```

### 5.4 Resilience Patterns

#### 5.4.1 Circuit Breaker (gobreaker)
```go
// platform/pkg/grpc/interceptor/circuitbreaker.go
func CircuitBreakerInterceptor() grpc.UnaryServerInterceptor {
    cb := gobreaker.New(gobreaker.Settings{
        Name:        "grpc-server",
        MaxRequests: 3,
        Interval:    10 * time.Second,
        Timeout:     30 * time.Second,
        ReadyToTrip: func(counts gobreaker.Counts) bool {
            failureRatio := float64(counts.TotalFailures) / float64(counts.Requests)
            return counts.Requests >= 10 && failureRatio >= 0.5
        },
        OnStateChange: func(name string, from, to gobreaker.State) {
            log.Info("circuit breaker state change", "name", name, "from", from, "to", to)
        },
    })
    
    return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
        return cb.Execute(func() (interface{}, error) {
            return handler(ctx, req)
        })
    }
}
```

#### 5.4.2 Retry with Exponential Backoff
```go
// platform/pkg/grpc/interceptor/retry.go
func RetryInterceptor(maxRetries int, baseDelay time.Duration) grpc.UnaryClientInterceptor {
    return func(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
        var lastErr error
        for attempt := 0; attempt <= maxRetries; attempt++ {
            err := invoker(ctx, method, req, reply, cc, opts...)
            if err == nil {
                return nil
            }
            
            // Don't retry on non-retryable errors
            if st, ok := status.FromError(err); ok {
                switch st.Code() {
                case codes.InvalidArgument, codes.NotFound, codes.AlreadyExists, codes.PermissionDenied, codes.Unauthenticated:
                    return err // Non-retryable
                }
            }
            
            lastErr = err
            if attempt < maxRetries {
                delay := baseDelay * time.Duration(1<<attempt)
                jitter := time.Duration(rand.Int63n(int64(delay / 4)))
                select {
                case <-ctx.Done():
                    return ctx.Err()
                case <-time.After(delay + jitter):
                }
            }
        }
        return lastErr
    }
}
```

#### 5.4.3 Outbox Pattern for Reliable Events
```go
// platform/pkg/outbox/outbox.go
type OutboxEvent struct {
    ID          uuid.UUID
    AggregateID uuid.UUID
    AggregateType string
    EventType   string
    Payload     json.RawMessage
    CreatedAt   time.Time
    ProcessedAt *time.Time
}

type OutboxRepository struct {
    db *gorm.DB
}

func (r *OutboxRepository) Save(ctx context.Context, event *OutboxEvent) error {
    return r.db.WithContext(ctx).Create(event).Error
}

// Relay - runs as background worker
func (r *OutboxRelay) Start(ctx context.Context) {
    ticker := time.NewTicker(100 * time.Millisecond)
    for {
        select {
        case <-ctx.Done():
            return
        case <-ticker.C:
            r.processBatch(ctx)
        }
    }
}

func (r *OutboxRelay) processBatch(ctx context.Context) {
    var events []*OutboxEvent
    r.db.WithContext(ctx).
        Where("processed_at IS NULL").
        Order("created_at ASC").
        Limit(100).
        Find(&events)
    
    for _, event := range events {
        if err := r.publishToKafka(ctx, event); err != nil {
            log.Error("failed to publish event", "event_id", event.ID, "error", err)
            return // Stop on first error, retry next batch
        }
        r.db.WithContext(ctx).Model(event).Update("processed_at", time.Now())
    }
}
```

#### 5.4.4 Idempotency Keys
```go
// platform/pkg/idempotency/idempotency.go
type IdempotencyService struct {
    redis *redis.Client
    ttl   time.Duration
}

func (s *IdempotencyService) CheckAndStore(ctx context.Context, key string, response []byte) ([]byte, bool, error) {
    // Atomic check-and-set
    script := redis.NewScript(`
        local existing = redis.call('GET', KEYS[1])
        if existing then
            return {0, existing}
        end
        redis.call('SET', KEYS[1], ARGV[1], 'EX', ARGV[2])
        return {1, ARGV[1]}
    `)
    
    result, err := script.Run(ctx, s.redis, []string{key}, response, int(s.ttl.Seconds())).Slice()
    if err != nil {
        return nil, false, err
    }
    
    isNew := result[0].(int64) == 1
    cachedResponse := []byte(result[1].(string))
    return cachedResponse, isNew, nil
}

// Usage in handler
func (h *OrderHandler) CreateOrder(ctx context.Context, req *CreateOrderRequest) (*Order, error) {
    idempotencyKey := req.IdempotencyKey
    if idempotencyKey == "" {
        return nil, errors.ErrIdempotencyKeyRequired
    }
    
    cached, isNew, err := h.idempotency.CheckAndStore(ctx, "idempotency:"+idempotencyKey, nil, 24*time.Hour)
    if err != nil {
        return nil, err
    }
    if !isNew {
        // Return cached response
        var order Order
        if err := json.Unmarshal(cached, &order); err == nil {
            return &order, nil
        }
    }
    
    // Process order...
    order, err := h.orderService.Create(ctx, req)
    if err != nil {
        return nil, err
    }
    
    // Store response for future duplicates
    responseBytes, _ := json.Marshal(order)
    h.idempotency.Store(ctx, "idempotency:"+idempotencyKey, responseBytes, 24*time.Hour)
    
    return order, nil
}
```

### 5.5 Security Hardening

#### 5.5.1 Field-Level Encryption
```go
// platform/pkg/security/encryption.go
type FieldEncryption struct {
    key []byte // 32 bytes for AES-256
}

func NewFieldEncryption(key string) *FieldEncryption {
    return &FieldEncryption{key: []byte(key)}
}

func (e *FieldEncryption) Encrypt(plaintext string) (string, error) {
    block, err := aes.NewCipher(e.key)
    if err != nil { return "", err }
    
    gcm, err := cipher.NewGCM(block)
    if err != nil { return "", err }
    
    nonce := make([]byte, gcm.NonceSize())
    if _, err := rand.Read(nonce); err != nil { return "", err }
    
    ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
    return base64.StdEncoding.EncodeToString(ciphertext), nil
}

func (e *FieldEncryption) Decrypt(ciphertext string) (string, error) {
    data, err := base64.StdEncoding.DecodeString(ciphertext)
    if err != nil { return "", err }
    
    block, err := aes.NewCipher(e.key)
    if err != nil { return "", err }
    
    gcm, err := cipher.NewGCM(block)
    if err != nil { return "", err }
    
    nonceSize := gcm.NonceSize()
    if len(data) < nonceSize { return "", errors.New("ciphertext too short") }
    
    nonce, ciphertextBytes := data[:nonceSize], data[nonceSize:]
    plaintext, err := gcm.Open(nil, nonce, ciphertextBytes, nil)
    if err != nil { return "", err }
    
    return string(plaintext), nil
}

// Usage in entity
type User struct {
    gormx.BaseModel
    Email           string `gorm:"type:varchar(255)"`
    EncryptedPhone  string `gorm:"column:phone;type:varchar(500)"` // Encrypted
    
    // Virtual field for decrypted access
    Phone string `gorm:"-"`
}

func (u *User) AfterFind(tx *gorm.DB) error {
    if u.EncryptedPhone != "" {
        decrypted, _ := encryption.Decrypt(u.EncryptedPhone)
        u.Phone = decrypted
    }
    return nil
}

func (u *User) BeforeSave(tx *gorm.DB) error {
    if u.Phone != "" {
        encrypted, _ := encryption.Encrypt(u.Phone)
        u.EncryptedPhone = encrypted
        u.Phone = "" // Don't store plaintext
    }
    return nil
}
```

#### 5.5.2 Password Strength Policy
```go
// platform/pkg/auth/password.go
type PasswordPolicy struct {
    MinLength        int
    RequireUppercase bool
    RequireLowercase bool
    RequireDigit     bool
    RequireSpecial   bool
    MaxAge           time.Duration
    HistorySize      int
}

func (p *PasswordPolicy) Validate(password string) error {
    if len(password) < p.MinLength {
        return errors.New("password too short")
    }
    if p.RequireUppercase && !regexp.MustCompile(`[A-Z]`).MatchString(password) {
        return errors.New("password requires uppercase")
    }
    if p.RequireLowercase && !regexp.MustCompile(`[a-z]`).MatchString(password) {
        return errors.New("password requires lowercase")
    }
    if p.RequireDigit && !regexp.MustCompile(`\d`).MatchString(password) {
        return errors.New("password requires digit")
    }
    if p.RequireSpecial && !regexp.MustCompile(`[!@#$%^&*]`).MatchString(password) {
        return errors.New("password requires special character")
    }
    return nil
}

func (p *PasswordPolicy) Hash(password string) (string, error) {
    // Argon2id - memory-hard, GPU-resistant
    return argon2.IDKey([]byte(password), salt, 3, 64*1024, 4, 32)
}
```

#### 5.5.3 Audit Logging
```go
// platform/pkg/audit/audit.go
type AuditLog struct {
    ID            uuid.UUID
    TenantID      uuid.UUID
    UserID        *uuid.UUID
    Action        string
    ResourceType  string
    ResourceID    string
    OldValues     json.RawMessage
    NewValues     json.RawMessage
    IPAddress     string
    UserAgent     string
    CreatedAt     time.Time
}

type AuditService struct {
    repo     AuditRepository
    producer KafkaProducer
}

func (s *AuditService) Log(ctx context.Context, entry *AuditLog) error {
    entry.ID = uuid.New()
    entry.CreatedAt = time.Now().UTC()
    
    // Store in DB
    if err := s.repo.Create(ctx, entry); err != nil {
        return err
    }
    
    // Also send to Kafka for SIEM
    s.producer.Send(ctx, "audit.logs", entry)
    return nil
}

// GORM plugin for automatic audit
type AuditPlugin struct{}

func (p *AuditPlugin) Initialize(db *gorm.DB) error {
    db.Callback().Create().After("gorm:create").Register("audit:after_create", p.afterCreate)
    db.Callback().Update().After("gorm:update").Register("audit:after_update", p.afterUpdate)
    db.Callback().Delete().After("gorm:delete").Register("audit:after_delete", p.afterDelete)
    return nil
}

func (p *AuditPlugin) afterCreate(db *gorm.DB) {
    if db.Statement.Schema.Table == "audit_logs" { return } // Prevent recursion
    entry := &AuditLog{
        TenantID:     GetTenantID(db.Statement.Context),
        UserID:       GetUserID(db.Statement.Context),
        Action:       "CREATE",
        ResourceType: db.Statement.Schema.Table,
        ResourceID:   getPrimaryKey(db.Statement),
        NewValues:    toJSON(db.Statement.Dest),
    }
    auditService.Log(db.Statement.Context, entry)
}
```

### 5.6 Observability Enhancements

#### 5.6.1 Structured Logging with Context
```go
// platform/pkg/observability/logging/zap.go
func WithContext(ctx context.Context) *zap.Logger {
    fields := []zap.Field{}
    
    if traceID := getTraceID(ctx); traceID != "" {
        fields = append(fields, zap.String("trace_id", traceID))
    }
    if tenantID := plugin.GetTenantID(ctx); tenantID != uuid.Nil {
        fields = append(fields, zap.String("tenant_id", tenantID.String()))
    }
    if userID := getUserID(ctx); userID != uuid.Nil {
        fields = append(fields, zap.String("user_id", userID.String()))
    }
    if requestID := getRequestID(ctx); requestID != "" {
        fields = append(fields, zap.String("request_id", requestID))
    }
    
    if len(fields) > 0 {
        return Logger.With(fields...)
    }
    return Logger
}

// Middleware to add context
func LoggingMiddleware() fiber.Handler {
    return func(c *fiber.Ctx) error {
        ctx := WithRequestID(c.Context(), c.Get("X-Request-ID"))
        ctx = WithTraceID(ctx, c.Get("X-Trace-ID"))
        c.SetUserContext(ctx)
        
        start := time.Now()
        err := c.Next()
        
        logger := WithContext(c.UserContext())
        logger.Info("HTTP request",
            zap.String("method", c.Method()),
            zap.String("path", c.Path()),
            zap.Int("status", c.Response().StatusCode()),
            zap.Duration("latency", time.Since(start)),
        )
        return err
    }
}
```

#### 5.6.2 Standard Prometheus Metrics (RED + USE)
```go
// platform/pkg/observability/metrics/prometheus.go
var (
    // RED metrics (Request, Error, Duration)
    HTTPRequestsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
        Name: "http_requests_total",
        Help: "Total HTTP requests",
    }, []string{"service", "method", "path", "status"})
    
    HTTPRequestDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
        Name:    "http_request_duration_seconds",
        Help:    "HTTP request latency",
        Buckets: []float64{.005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5},
    }, []string{"service", "method", "path"})
    
    GRPCRequestsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
        Name: "grpc_requests_total",
        Help: "Total gRPC requests",
    }, []string{"service", "method", "status"})
    
    GRPCRequestDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
        Name:    "grpc_request_duration_seconds",
        Help:    "gRPC request latency",
        Buckets: []float64{.005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5},
    }, []string{"service", "method"})
    
    // USE metrics (Utilization, Saturation, Errors)
    DBConnectionsActive = promauto.NewGaugeVec(prometheus.GaugeOpts{
        Name: "db_connections_active",
        Help: "Active database connections",
    }, []string{"service", "pool"})
    
    DBConnectionsIdle = promauto.NewGaugeVec(prometheus.GaugeOpts{
        Name: "db_connections_idle",
        Help: "Idle database connections",
    }, []string{"service", "pool"})
    
    CacheHitRatio = promauto.NewGaugeVec(prometheus.GaugeOpts{
        Name: "cache_hit_ratio",
        Help: "Cache hit ratio",
    }, []string{"service", "cache"})
    
    // Business metrics
    TenantActiveUsers = promauto.NewGaugeVec(prometheus.GaugeOpts{
        Name: "tenant_active_users",
        Help: "Active users per tenant",
    }, []string{"tenant_id"})
    
    OrdersTotal = promauto.NewCounterVec(prometheus.CounterOpts{
        Name: "orders_total",
        Help: "Total orders",
    }, []string{"tenant_id", "status"})
    
    RevenueTotal = promauto.NewCounterVec(prometheus.CounterOpts{
        Name: "revenue_total",
        Help: "Total revenue",
    }, []string{"tenant_id", "currency"})
)
```

#### 5.6.3 SLO Definitions & Alerting
```yaml
# SLO Definitions
services:
  auth:
    sli:
      - name: "token_validation_success"
        target: 99.99%
        window: 30d
      - name: "login_latency_p99"
        target: 500ms
        window: 30d
    alerts:
      - name: "auth_error_rate_high"
        expr: "rate(http_requests_total{service=auth,status=~5..}[5m]) > 0.01"
        severity: critical
      - name: "auth_latency_p99_high"
        expr: "histogram_quantile(0.99, rate(http_request_duration_seconds_bucket{service=auth}[5m])) > 1"
        severity: warning

  commerce:
    sli:
      - name: "order_creation_success"
        target: 99.95%
        window: 30d
      - name: "order_latency_p99"
        target: 1s
        window: 30d
    alerts:
      - name: "commerce_error_rate_high"
        expr: "rate(grpc_requests_total{service=commerce,status=~internal|unavailable}[5m]) > 0.005"
        severity: critical

  tenant:
    sli:
      - name: "onboarding_completion"
        target: 99.9%
        window: 30d
```

---

## 6. Migration Strategy (Zero-Downtime)

### 6.1 Data Migration Approach

```sql
-- 1. Add tenant_id columns (nullable initially)
ALTER TABLE orders ADD COLUMN tenant_id UUID;
ALTER TABLE users ADD COLUMN tenant_id UUID;
-- ... all 47 tables

-- 2. Backfill tenant_id from existing relationships
UPDATE orders SET tenant_id = (
    SELECT tenant_id FROM restaurants WHERE restaurants.id = orders.restaurant_id
);

-- 3. Add NOT NULL constraint
ALTER TABLE orders ALTER COLUMN tenant_id SET NOT NULL;
-- ... all tables

-- 4. Create indexes
CREATE INDEX CONCURRENTLY idx_orders_tenant_id ON orders(tenant_id);
-- ... all tables

-- 5. Enable RLS (after verifying data)
ALTER TABLE orders ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON orders USING (tenant_id = current_tenant_id());
-- ... all tables

-- 6. Add foreign keys
ALTER TABLE orders ADD CONSTRAINT fk_orders_tenant FOREIGN KEY (tenant_id) REFERENCES tenants(id);
```

### 6.2 Service Migration Pattern

```
┌─────────────────────────────────────────────────────────────┐
│                    STRANGLER FIG PATTERN                    │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│   Java Service (v1)          Go Service (v2)               │
│   ─────────────────          ─────────────────             │
│         │                           │                       │
│         ▼                           ▼                       │
│   ┌─────────────────────────────────────┐                  │
│   │          API Gateway                │                  │
│   │   (Route by header/version)         │                  │
│   └─────────────────────────────────────┘                  │
│                                                             │
│   Migration Steps:                                          │
│   1. Deploy Go service alongside Java                      │
│   2. Route 1% traffic to Go (canary)                       │
│   3. Verify metrics, error rates                           │
│   4. Gradually increase: 5% → 25% → 50% → 100%             │
│   5. Decommission Java service                             │
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

---

## 7. Appendix: Complete File Structure

```
backend-server/
├── api/
│   ├── proto/
│   │   ├── common/v1/
│   │   ├── auth/v1/
│   │   ├── tenant/v1/
│   │   ├── catalog/v1/
│   │   ├── commerce/v1/
│   │   ├── admin/v1/
│   │   └── notification/v1/
│   ├── buf.yaml
│   ├── buf.gen.yaml
│   └── Makefile
│
├── platform/
│   ├── pkg/
│   │   ├── database/
│   │   │   ├── gormx/
│   │   │   │   ├── plugin/
│   │   │   │   │   ├── tenant.go
│   │   │   │   │   ├── soft_delete.go
│   │   │   │   │   ├── audit.go
│   │   │   │   │   └── optimizer.go
│   │   │   │   ├── repository/
│   │   │   │   │   ├── base_repository.go
│   │   │   │   │   └── transaction.go
│   │   │   │   └── migration/
│   │   │   │       └── migrator.go
│   │   │   └── pool.go
│   │   ├── grpc/
│   │   │   ├── interceptor/
│   │   │   │   ├── tenant.go
│   │   │   │   ├── auth.go
│   │   │   │   ├── logging.go
│   │   │   │   ├── metrics.go
│   │   │   │   ├── retry.go
│   │   │   │   ├── circuitbreaker.go
│   │   │   │   └── signing.go
│   │   │   ├── client/
│   │   │   │   └── pool.go
│   │   │   └── server/
│   │   │       └── options.go
│   │   ├── auth/
│   │   │   ├── jwt/
│   │   │   │   ├── jwks.go
│   │   │   │   ├── claims.go
│   │   │   │   └── token.go
│   │   │   ├── oauth2/
│   │   │   └── session/
│   │   ├── metering/
│   │   │   └── redis_metering.go
│   │   ├── worker/
│   │   │   └── pool.go
│   │   ├── secrets/
│   │   │   └── vault.go
│   │   ├── security/
│   │   │   ├── signing.go
│   │   │   ├── encryption.go
│   │   │   └── rate_limit.go
│   │   ├── observability/
│   │   │   ├── logging/
│   │   │   │   └── zap.go
│   │   │   ├── metrics/
│   │   │   │   └── prometheus.go
│   │   │   └── tracing/
│   │   │       └── otel.go
│   │   ├── config/
│   │   │   ├── loader.go
│   │   │   ├── validator.go
│   │   │   └── watcher.go
│   │   ├── errors/
│   │   │   ├── error.go
│   │   │   └── codes.go
│   │   └── testutil/
│   │       ├── testcontainers.go
│   │       ├── fixtures.go
│   │       └── assertions.go
│   ├── go.mod
│   └── go.sum
│
├── services/
│   ├── auth/
│   │   ├── cmd/server/
│   │   ├── internal/
│   │   │   ├── config/
│   │   │   ├── domain/
│   │   │   │   ├── entity/
│   │   │   │   ├── repository/
│   │   │   │   ├── service/
│   │   │   │   └── valueobject/
│   │   │   ├── handler/
│   │   │   │   ├── grpc/
│   │   │   │   └── http/
│   │   │   ├── infrastructure/
│   │   │   │   ├── database/
│   │   │   │   ├── cache/
│   │   │   │   ├── messaging/
│   │   │   │   └── grpc/
│   │   │   └── pkg/
│   │   ├── test/
│   │   │   ├── unit/
│   │   │   ├── integration/
│   │   │   ├── contract/
│   │   │   └── e2e/
│   │   ├── docker/
│   │   ├── go.mod
│   │   └── Makefile
│   │
│   ├── tenant/ (similar structure)
│   ├── catalog/ (similar structure)
│   ├── commerce/ (similar structure)
│   ├── admin/ (similar structure)
│   ├── notification/ (similar structure)
│   └── gateway/ (similar structure)
│
├── deployments/
│   ├── kubernetes/
│   │   ├── base/
│   │   ├── services/
│   │   ├── platform/
│   │   └── overlays/
│   ├── docker-compose.yml
│   └── helm/
│
├── scripts/
│   ├── generate-proto.sh
│   ├── generate-wire.sh
│   ├── migrate.sh
│   ├── test-all.sh
│   └── benchmark.sh
│
├── docs/
│   ├── architecture/
│   │   ├── GO_REDESIGN_MASTER.md
│   │   ├── DATABASE_DESIGN.md
│   │   ├── API_DESIGN.md
│   │   ├── EVENT_CATALOG.md
│   │   └── SECURITY_MODEL.md
│   ├── api/
│   └── runbooks/
│
├── go.work
├── Makefile
├── buf.yaml
└── README.md
```

---

## 8. Quick Reference: Implementation Commands

```bash
# Phase 0: Setup
go work init ./platform ./services/auth ./services/tenant ./services/catalog ./services/commerce ./services/admin ./services/notification ./services/gateway
buf generate
go generate ./...  # Wire DI

# Phase 1: Platform libs
cd platform && go test -race -cover ./...

# Phase 2: Auth service
cd services/auth && go test -race -cover ./...
buf generate
docker-compose up -d postgres redis kafka
go run cmd/server/main.go

# Phase 3: Core services
cd services/catalog && go test -race -cover ./...
cd services/commerce && go test -race -cover ./...
cd services/admin && go test -race -cover ./...

# Phase 4: Gateway & infra
cd services/gateway && go test -race -cover ./...
kubectl apply -k deployments/kubernetes/overlays/dev

# Phase 5: Testing
go test -race -tags=integration ./...
go test -race -tags=chaos ./services/.../test/chaos
k6 run tests/load/k6-scenarios.js

# Full test suite
./scripts/test-all.sh

# Benchmark
./scripts/benchmark.sh
```

---

*Document Version: 3.0*  
*Last Updated: 2026*  
*Consolidated from GO_REDESIGN_ARCHITECTURE.md and GO_REDESIGN_ARCHITECTURE_V2.md*  
*Added: 5 detailed implementation phases, 50+ optimization/robustness patterns, migration strategy, quick reference*  
*Author: Platform Engineering Team*
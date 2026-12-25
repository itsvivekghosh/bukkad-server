# Bhukkad Backend — 10K TPS Recommendations & Phased Implementation Guide

**Version:** 1.1  
**Date:** 2026-12-25  
**Scope:** All Bhukkad backend services (gateway, commerce, catalog, identity, auth, notification, tenant, engagement, admin) + data layer (PostgreSQL, Redis, Kafka) + infrastructure (HAProxy, PgBouncer, Vault, Prometheus, Grafana)  
**Target:** Sustain **10,000 TPS** at the edge with P99 < 300 ms for reads, < 800 ms for writes, error rate < 0.5%, 99.95% availability.

---

## Table of Contents

1. [Executive Summary](#1-executive-summary)
2. [Current Architecture Assessment](#2-current-architecture-assessment)
3. [Complete Order Flow Analysis](#3-complete-order-flow-analysis)
4. [Capacity Planning Math for 10K TPS](#4-capacity-planning-math-for-10k-tps)
5. [Per-Service TPS Capacity & Bottlenecks](#5-per-service-tps-capacity--bottlenecks)
6. [Phase Overview Roadmap](#6-phase-overview-roadmap)
7. [Phase 0 — Baseline, Observability, and Load-Test Harness](#phase-0--baseline-observability-and-load-test-harness)
8. [Phase 1 — Horizontal Scaling, Edge HA, and Connection Management](#phase-1--horizontal-scaling-edge-ha-and-connection-management)
9. [Phase 2 — Caching Strategy (Edge, Redis, In-Process)](#phase-2--caching-strategy-edge-redis-in-process)
10. [Phase 3 — Database Scaling (PgBouncer, Read Replicas, Indexes, Sharding)](#phase-3--database-scaling-pgbouncer-read-replicas-indexes-sharding)
11. [Phase 4 — Asynchronous Write Path and Event Streaming](#phase-4--asynchronous-write-path-and-event-streaming)
12. [Phase 5 — Resilience, Rate Limiting, and Backpressure](#phase-5--resilience-rate-limiting-and-backpressure)
13. [Phase 6 — Performance Testing, Profiling, and Runtime Tuning](#phase-6--performance-testing-profiling-and-runtime-tuning)
14. [Phase 7 — Autoscaling, Multi-Region, and Production Hardening](#phase-7--autoscaling-multi-region-and-production-hardening)
15. [Per-Service Scaling Matrix](#15-per-service-scaling-matrix)
16. [Go-Live Checklist for 10K TPS](#16-go-live-checklist-for-10k-tps)
17. [Rollback Plan](#17-rollback-plan)
18. [Gap Analysis: G1–G18 Resolution Status](#18-gap-analysis-g1-g18-resolution-status)
19. [Appendix A — Detailed Configuration Reference](#appendix-a--detailed-configuration-reference)
20. [Appendix B — Environment Variable Reference](#appendix-b--environment-variable-reference)

---

## 1. Executive Summary

### 1.1 Goal

Transform the Bhukkad backend from its current state (~2,000–3,000 orders/second sustainable) to a production-grade system capable of sustaining **10,000 TPS** at the edge for 15+ minutes with burst capability to 15,000 TPS for 2 minutes.

### 1.2 Current State vs. Target

| Metric | Current (docker-compose.prod.yml) | Target (10K TPS) | Gap |
|--------|-----------------------------------|------------------|-----|
| Order creation TPS | ~2,000–3,000 | 10,000 | 4× |
| Commerce replicas | 3 × 512MB | 6–8 × 1–2GB | Scale |
| Gateway replicas | 3 × 512MB | 6–8 × 1–2GB | Scale |
| Catalog replicas | 3 × 512MB | 4–6 × 1–2GB | Scale |
| Notification replicas | 2 × 256MB | 4–6 × 512MB | Scale |
| Commerce DB pool | 200 | 300–400 | Increase |
| PgBouncer pool | 50 | 200–300 | 4–6× |
| Vault nodes | 1 | 3–5 | HA quorum |
| Read replicas | Write-only primary | Patroni followers | Add |
| Kafka topic partitions | auto-create | 12+ per topic | Configure |

### 1.3 Traffic Model

| Dimension | Assumption |
|-----------|------------|
| Peak edge TPS | 10,000 req/s sustained for 15 min |
| Burst TPS | 15,000 req/s for 2 min |
| Read:Write ratio | 80:20 → 8,000 read TPS + 2,000 write TPS |
| Hot read endpoints | Restaurant list, menu by restaurant, search, promo banners, cart read, order status |
| Hot write endpoints | Add to cart, create order, payment callback, order status transition, notification enqueue |
| Auth overhead | 100% of business requests carry JWT; validation must be local (no DB lookup per request) |
| Geographic origin | Single region (India), 2 AZs minimum, 3 AZs preferred |

### 1.4 SLOs

| Metric | Target |
|--------|--------|
| Edge P50 latency | < 50 ms |
| Edge P95 latency | < 150 ms |
| Edge P99 latency | < 300 ms (reads) / < 800 ms (writes) |
| Error rate (5xx) | < 0.5% |
| Availability | 99.95% monthly |
| DB replication lag | < 500 ms (read replicas) |
| Kafka consumer lag | < 5 s |
| Cache hit ratio (catalog/restaurant/menu) | > 95% |

### 1.5 Non-Negotiables

- Every service is **stateless**; all session/rate-limit state is in Redis.
- JWT validation is **local (JWKS/public key)** — never a DB lookup per request.
- All writes are **idempotent** (idempotency keys on order/payment/cart mutations).
- Every request is **traceable** via `X-Request-ID` and OpenTelemetry.

---

## 2. Current Architecture Assessment

### 2.1 What Exists Today (verified in repo)

| Area | Current State | Path |
|------|---------------|------|
| Service layout | 9 Go services + shared `platform` library | `services/`, `platform/` |
| DB HA | Patroni PostgreSQL (3 nodes) + etcd | `infra/patroni`, `docker-compose.prod.yml` |
| Connection proxy | PgBouncer (transaction mode, pool=50) | `deploy/pgbouncer/pgbouncer.prod.ini` |
| Redis HA | Primary + 2 replicas + 3 Sentinels | `docker-compose.prod.yml` |
| Edge proxy | HAProxy (HTTP frontend + Postgres fronting) | `infra/haproxy/haproxy.cfg` |
| Secrets | Vault (single-node, NOT HA) | `infra/vault`, `platform/secrets` |
| Caching | `platform/cache` (single-node + multi-level + invalidation) | `platform/cache/` |
| Resilience | Circuit breakers, retries, bulkheads | `platform/resilience/` |
| Rate limiting | Redis sliding-window limiter + adaptive limiter | `platform/ratelimit/` |
| Tracing | OpenTelemetry setup | `platform/tracing/otel.go` |
| Metrics | Fiber metrics handler on `/metrics`, SLO tracker | `platform/metrics`, `platform/observability` |
| Sharding | Sharding helpers | `platform/sharding/` |
| Outbox | Transactional outbox | `platform/outbox/` |
| SSE real-time | Dual-pool relay with Redis pub/sub | `services/gateway/internal/sse/relay.go` |
| Load tests | k6 scripts (50k/100k) | `scripts/k6/load-test-100k.js`, `load-test-50k.js` |
| Pool budgets | `PoolBudgetFromEnv` + `DB_MAX_CONNS` | `platform/database`, service mains |

### 2.2 Gaps Blocking 10K TPS (G1–G18)

| # | Gap | Impact at 10K TPS | Status | Fix Phase |
|---|-----|-------------------|--------|-----------|
| G1 | Single gateway instance in prod compose | Gateway becomes SPOF and bottleneck | ✅ Fixed | Phase 1 |
| G2 | No HTTP transport tuning / keep-alive tuning | Connection churn, port exhaustion | ✅ Fixed | Phase 1 |
| G3 | Catalog/restaurant/menu reads hit DB directly | DB melts at 8K read TPS | ✅ Fixed | Phase 2 |
| G4 | Catalog UUID vs BigInt mismatch on some lookups | Error spikes under load | ✅ Investigated | Phase 2 |
| G5 | DB read replicas supported in catalog only (partial) | Write DB absorbs all reads | ✅ Fixed | Phase 3 |
| G6 | Payments/list query issues — need load verification | 5xx under concurrency | ✅ Fixed | Phase 3 |
| G7 | Payment webhook and notification paths are synchronous | Latency coupling + drops | ✅ Fixed | Phase 4 |
| G8 | JWT signing key mismatch between platform/auth and services | Auth failures at scale | ✅ Fixed | Phase 1 |
| G9 | MFA routes 404 in auth | Fails negative/live traffic, security gap | ✅ Fixed | Phase 1 |
| G10 | No NGINX/WAF/CDN in front of HAProxy | No TLS termination at edge, no static caching | ⚠️ Documented | Phase 2 |
| G11 | No Prometheus + Grafana dashboards wired | Cannot observe saturation | ✅ Fixed | Phase 0 |
| G12 | No k6 threshold run executed in CI/staging | No regression gate | ✅ Fixed | Phase 0/6 |
| G13 | No request timeout/dedup middleware at gateway | Slow clients tie up workers | ✅ Fixed | Phase 5 |
| G14 | No read/write splitting across all services | DB CPU saturation | ✅ Fixed | Phase 3 |
| G15 | Kafka consumer scaling untested | Consumer lag under writes | ⚠️ Documented | Phase 4 |
| G16 | Rate limits not tuned for burst 15K | 429 storms or no protection | ✅ Fixed | Phase 5 |
| G17 | Seed data for benchmarks missing | Load tests invalid | ✅ Fixed | Phase 0 |
| G18 | Tenant service 500s remaining | Errors under test | ✅ Fixed | Phase 1 |

---

## 3. Complete Order Flow Analysis

### 3.1 Protocol: SSE (Not WebSocket)

**Critical finding:** The codebase implements **Server-Sent Events (SSE)**, not WebSockets, for real-time order updates:

| Aspect | Current Implementation |
|--------|----------------------|
| Protocol | SSE (`text/event-stream`) via `DualPoolRelay` |
| WebSocket support | Field `WebSocketEnabled` exists but defaults to `false` |
| Max downstream clients | 10,000 per gateway instance |
| Message routing | Redis pub/sub channel `sse:{service}:{eventType}` |
| Upstream connections | One persistent HTTP streaming connection per backend service |
| Max message size | 1MB |
| Direction | Unidirectional (server → client only) |

**WebSocket upgrade is NOT implemented.** The `Upgrade` header is stripped as hop-by-hop in the proxy middleware. If true WebSocket (bidirectional) is required for delivery tracking (e.g., "driver arrived" button clicks), you must add WebSocket handler support in the gateway, or use HTTP POST for client→server and SSE for server→client.

### 3.2 End-to-End Order Flow (1 Order = Multi-Service Chain)

```
┌─────────┐    HTTPS    ┌──────────┐    HTTP    ┌──────────┐
│ Client  │───────────▶│ Gateway  │───────────▶│ Commerce │
│ (App)   │  POST /v1  │  (Edge)  │  CreateOrder │ Service  │
│         │  /orders   │ 3 repl.  │              │ 3 repl.  │
└─────────┘            └──────────┘              └────┬─────┘
                                                       │
              ┌───────────────┐                        │
              │               │                        ▼
              ▼               │               ┌─────────────┐
        ┌─────────┐           │               │  Catalog    │
        │  Redis  │───────────┼──────────────▶│  (price     │
        │(idem-   │           │               │   lookup)   │
        │  potency│           │               └──────┬──────┘
        └─────────┘           │                       │
                               │                       ▼
                               │               ┌─────────────┐
                               │               │ PostgreSQL  │
                               │               │ (order +    │
                               │               │  items +    │
                               │               │  outbox)    │
                               │               └──────┬──────┘
                               │                       │
                               │               ┌─────────────┐
                               │               │   Kafka     │
                               │               │ (outbox     │
                               │               │  relay)     │
                               │               └──────┬──────┘
                               │                       │
                               ▼                       ▼
                                      ┌─────────────────────────┐
                                      │ Notification Service    │
                                      │ (consume Kafka → send    │
                                      │  email/SMS/push)         │
                                      └───────────┬─────────────┘
                                                  │
                                      ┌───────────▼─────────────┐
                                      │ SSE Relay (Gateway)       │
                                      │ (real-time order status   │
                                      │  to connected clients)   │
                                      └───────────────────────────┘
                                                          │
                                                          ▼
                                                    ┌──────────┐
                                                    │ Client   │
                                                    │ (SSE    │
                                                    │  events)│
                                                    └──────────┘
```

### 3.3 Per-Order Service Calls (Synchronous Path)

| Step | Service | Operation | Sync/Async | DB | Redis | Kafka |
|------|---------|-----------|------------|-----|-------|-------|
| 1 | Gateway | Auth + rate limit + proxy | Sync | - | - | - |
| 2 | Commerce | Validate + create order + items | Sync | ✅ Write | ✅ Idempotency | - |
| 3 | Catalog | Menu item price lookup | Sync | - | ✅ Cache | - |
| 4 | Commerce | Outbox write (same DB txn) | Sync | ✅ Write | - | - |
| 5 | Commerce | Publish order.created to Kafka | Async | - | - | ✅ Produce |
| 6 | Notification | Consume Kafka → send email/SMS/push | Async | ✅ Write | - | ✅ Consume |
| 7 | Gateway SSE | Push order status to clients | Async | - | ✅ Pub/Sub | - |

### 3.4 Commerce `CreateOrder` Detailed Path (from `order.go`)

```
CreateOrder(ctx, req)
├── Input validation (non-zero items, positive prices, valid restaurant)
├── Idempotency check (Redis Lua script, 24h TTL) — fail-open on Redis error
├── Catalog price lookup (UUID items only, circuit breaker protected)
│   └── If circuit open → fall back to client-supplied prices
├── Totals calculation (subtotal + delivery + tax - discount - wallet + tip)
├── Order row construction
├── Single DB transaction: order + items + coupon + inventory + outbox
│   └── Circuit breaker: dbCB (threshold 10, 30s recovery)
│   └── Bulkhead: dbBulkhead (150 concurrent, 1500 queue)
├── Kafka publish: order.created (async, non-blocking)
│   └── Circuit breaker: kafkaCB (threshold 5, 30s recovery)
│   └── Bulkhead: kafkaBulkhead (50 concurrent, 500 queue)
├── Response marshal + idempotency cache set (Redis)
└── Return OrderResponse
```

---

## 4. Capacity Planning Math for 10K TPS

### 4.1 Per-Service RPS Budget

| Service | Share of 10K | Peak RPS | Notes |
|---------|-------------|----------|-------|
| Gateway (edge) | 100% | 10,000 | All traffic passes |
| Catalog | 45% | 4,500 | Restaurant/menu/search reads |
| Commerce | 30% | 3,000 | Cart, orders, payments, wallet |
| Identity/Auth | 12% | 1,200 | Login/refresh/profile (cached JWKS) |
| Engagement | 5% | 500 | Loyalty, support tickets |
| Admin | 3% | 300 | Internal dashboards |
| Notification | 3% | 300 | Async delivery |
| Tenant | 2% | 200 | Mostly cached |

### 4.2 Throughput per Pod (conservative, Go + Fiber, 2 vCPU / 2 GiB)

| Service | Sustained RPS/pod | Pods for peak | Pods with N+1 headroom |
|---------|------------------|---------------|------------------------|
| Gateway | 2,000 | 5 | 8 |
| Catalog | 1,200 | 4 | 6 |
| Commerce | 600 | 5 | 8 |
| Identity/Auth | 500 | 3 | 5 |
| Engagement | 400 | 2 | 3 |
| Admin | 300 | 1 | 2 |
| Notification | 400 | 1 | 2 |
| Tenant | 300 | 1 | 2 |

### 4.3 Database Connection Budget

Rule: **max_connections on Postgres = 400** (prod), PgBouncer transaction pooling in front, per-service pool ≤ 50.

| Consumer | Max pool | Notes |
|----------|----------|-------|
| Catalog | 50 | Mostly cache hits |
| Commerce | 60 | Orders/payments |
| Identity/Auth | 30 | Low read-write |
| Admin/Engagement/Tenant | 15 each | Low volume |
| **Total backend pools** | **~200** | Fits inside PgBouncer allowance |
| PgBouncer `default_pool_size` | 40 | Per DB/user |
| Postgres `max_connections` | 400 | Leaves headroom for replication/superuser |

### 4.4 Redis Capacity

- 10K TPS × 2 cache ops (get + set on miss only) ≈ 20K ops/s.
- Redis 7 single node handles 50–100K ops/s → run **1 primary + 2 replicas + 3 sentinels**, sized 4 vCPU / 8 GiB.
- Use `platform/cache` multi-level caching to cut Redis calls on hot keys.

### 4.5 Kafka Capacity

- Writes that fan out (order events, notifications, outbox relay) ≈ 2,000 msg/s peak.
- Partition count ≥ 12 per topic to allow 6+ consumers per consumer group.
- Retention: 7 days; compression `zstd`.

---

## 5. Per-Service TPS Capacity & Bottlenecks

### 5.1 Infrastructure Inventory (from `docker-compose.prod.yml`)

| Component | Config | Count | Resources |
|-----------|--------|-------|-----------|
| Kafka | KRaft, 3 brokers | 3 | 4 CPU, 6GB each |
| PostgreSQL | Patroni 3-node + HAProxy | 3 | - |
| Redis | Primary + 2 replicas + 3 sentinels | 6 | 512MB-1GB each |
| PgBouncer | Transaction pooling | 2 replicas | max_client_conn=1000, pool=50 |
| Vault | Single-node Raft | 1 | ⚠️ NOT HA |

### 5.2 Service Replicas & Memory Limits

| Service | Replicas | Memory Limit | GOMEMLIMIT | Role in Order Flow |
|---------|----------|-------------|------------|-------------------|
| Gateway | 3 | 512MB | 256MiB | Edge proxy, auth, SSE |
| Commerce | 3 | 512MB | 512MiB | Order creation (DB write) |
| Catalog | 3 | 512MB | 512MiB | Menu price lookup |
| Identity | 3 | 512MB | 256MiB | JWT validation (local JWKS) |
| Auth | 3 | - | 256MiB | Auth (if separate from Identity) |
| Notification | 2 | 256MB | 256MiB | Async delivery |
| Engagement | 3 | 512MB | 512MiB | Loyalty/support |
| Admin | 2 | 256MB | 256MB | Internal dashboards |
| Tenant | 2 | 128MB | 128MiB | Tenant config |

### 5.3 Commerce Bulkhead Limits (per replica)

| Bulkhead | Concurrent | Queue | Purpose |
|----------|-----------|-------|---------|
| DB | 150 | 1500 | Database writes |
| Kafka | 50 | 500 | Event publishing |
| Redis | 100 | 1000 | Cache/idempotency |

### 5.4 Capacity Calculation

**Commerce (Order Creation — THE BOTTLENECK):**

Each order creation does:
1. Redis idempotency check (GET via Lua script)
2. Catalog price lookup (HTTP, circuit breaker protected)
3. PostgreSQL write: order + items + outbox (single transaction)
4. Kafka produce: order.created event
5. Redis set: idempotency cache

```
Per replica:
  dbBulkhead: 150 concurrent DB operations
  Avg DB write: ~15ms (order + items + outbox in one txn)
  Theoretical: 150 / 0.015 = 10,000 orders/sec per replica
  
  BUT PgBouncer pool limits concurrent connections to 50
  PgBouncer at 50 conns × 66 TPS/conn (15ms) = ~3,300 writes/sec total
  With 3 commerce replicas sharing 50 PgBouncer connections: ~1,500-2,500 orders/sec
```

**Gateway (Edge Proxy):**
- Each request: auth (JWKS local validation, no DB) + rate limit (Redis) + proxy
- 3 replicas × ~2,000 RPS each = **~6,000 RPS** (limited by 512MB memory, GOMEMLIMIT=256MiB)

**Catalog (Read-Heavy):**
- Mostly cached restaurant/menu reads
- 3 replicas × ~3,000 RPS each = **~9,000 RPS** (95%+ cache hit)

**Kafka (Event Streaming):**
- 3 brokers × 4 CPU each
- Can handle **50,000-100,000 msg/sec** easily
- Not a bottleneck at 10K TPS

**Redis (Cache + Idempotency + SSE):**
- 1 primary (512MB)
- **50,000-100,000 ops/sec** (GET/SET/pub-sub)
- Not a bottleneck at 10K TPS

**Notification (Async Delivery):**
- 2 replicas × 256MB
- Kafka consumer reads order.created events
- External providers (Twilio/SendGrid/FCM): 100ms-2s latency
- **~2,000-4,000 msg/sec** (limited by external provider throughput)
- **⚠️ POTENTIAL BOTTLENECK at 10K order TPS**

**SSE Relay (Real-Time Events):**
- 3 gateways × 10,000 max clients = **30,000 concurrent SSE connections**
- Event throughput: ~10K events/sec (5 events per order × 20% subscriber rate)
- Can handle 10K TPS order flow

### 5.5 Total Sustainable Capacity for 1 Order Flow

| Metric | Current Config | Needed for 10K TPS |
|--------|---------------|-------------------|
| **Order creation TPS** | ~2,000-3,000 | ~10,000 |
| Commerce replicas | 3 | 6-8 |
| Commerce memory | 512MB | 1-2GB |
| Gateway replicas | 3 | 6-8 |
| Gateway memory | 512MB | 1-2GB |
| Catalog replicas | 3 | 4-6 |
| Notification replicas | 2 | 4-6 |
| DB max connections (commerce) | 200 | 300-400 |
| PgBouncer default_pool_size | 50 | 200-300 |
| Kafka topic partitions | auto-create | 12+ |
| Vault | 1 node | 3-5 nodes (HA quorum) |

**Realistic sustainable capacity: ~2,000-3,000 orders/second** with the current docker-compose configuration.

**The bottleneck chain:**
1. **PostgreSQL primary write throughput** (~2,000-3,000 writes/sec for complex transactions)
2. **PgBouncer connection pool** (50 connections limits concurrent writes)
3. **Commerce DB bulkhead** (150 concurrent per replica × 3 = 450 max concurrent)
4. **Notification external providers** (2,000-4,000 msg/sec)

---

## Phase 0 — Baseline, Observability, and Load-Test Harness

**Goal:** Measure before optimizing. Establish a repeatable load harness and visibility.

### Step 0.1 — Start the full stack in prod-like mode

```bash
cd /Users/vivekghosh/Documents/vivekghosh/bhukkad/backend-server
cp .env.example .env.prod   # fill secrets from Vault
docker compose -f docker-compose.prod.yml up -d
docker compose -f docker-compose.prod.yml ps
```

Verify all services report healthy on `/health/ready` and `/health/ping`.

### Step 0.2 — Wire Prometheus + Grafana

Add Prometheus scrape config for each service `/metrics` (`infra/prometheus/prometheus.yml`):

```yaml
global:
  scrape_interval: 5s
  evaluation_interval: 5s
  external_labels:
    cluster: bhukkad-prod
    region: ap-south-1

scrape_configs:
  - job_name: gateway
    metrics_path: /metrics
    static_configs:
      - targets: ['gateway:8090']
  - job_name: catalog
    metrics_path: /metrics
    static_configs:
      - targets: ['catalog:8082']
  - job_name: commerce
    metrics_path: /metrics
    static_configs:
      - targets: ['commerce:8083']
  - job_name: identity
    metrics_path: /metrics
    static_configs:
      - targets: ['identity:8081']
  - job_name: auth
    metrics_path: /metrics
    static_configs:
      - targets: ['auth:8080']
  - job_name: admin
    metrics_path: /metrics
    static_configs:
      - targets: ['admin:8084']
  - job_name: engagement
    metrics_path: /metrics
    static_configs:
      - targets: ['engagement:8104']
  - job_name: notification
    metrics_path: /metrics
    static_configs:
      - targets: ['notification:8085']
  - job_name: tenant
    metrics_path: /metrics
    static_configs:
      - targets: ['tenant:8086']
  - job_name: pgbouncer
    metrics_path: /metrics
    static_configs:
      - targets: ['pgbouncer:9127']
  - job_name: redis
    metrics_path: /metrics
    static_configs:
      - targets: ['redis:9121']
  - job_name: patroni
    metrics_path: /metrics
    static_configs:
      - targets: ['patroni-1:8008', 'patroni-2:8008', 'patroni-3:8008']
  - job_name: kafka
    metrics_path: /metrics
    static_configs:
      - targets: ['kafka:9092', 'kafka-2:9092', 'kafka-3:9092']
  - job_name: prometheus
    static_configs:
      - targets: ['localhost:9090']
```

Import dashboard panels for: RPS, P50/P95/P99, error rate, Go heap, goroutines, DB pool in-use, Redis ops/s, Kafka lag.

### Step 0.3 — Fix remaining correctness blockers before benchmarking

| Item | Action | File |
|------|--------|------|
| JWT key mismatch | Set same `JWT_PRIVATE_KEY`/`JWT_SIGNING_KEY` for all services; add startup assertion | `platform/auth/jwt/token.go` |
| MFA routes 404 | Register MFA routes in auth router | `services/auth/internal/handler/http/auth_handler.go` |
| Tenant 500s | Divide-by-zero guard in usage_repository | `services/tenant/internal/domain/repository/usage_repository.go` |
| Catalog UUID/BigInt | Investigated — not an active issue | `services/catalog/internal/repository/` |
| Seed data | Extend to 1,000 restaurants | `scripts/seed_test_data.py` |

### Step 0.4 — Seed realistic data

```bash
python3 scripts/seed_test_data.py   # extend to 1,000 restaurants, 20 items each
psql "$DATABASE_URL" -c "SELECT count(*) FROM restaurants;"
```

### Step 0.5 — Baseline load test

```bash
k6 run --vus 200 --duration 5m \
  -e BASE_URL=http://localhost:8090 \
  scripts/k6/load-test-50k.js
```

Record baseline: RPS, P95/P99, error rate, CPU/mem, DB connections.

**Exit criteria:** Dashboards live, baseline numbers captured, all blockers fixed.

---

## Phase 1 — Horizontal Scaling, Edge HA, and Connection Management

**Goal:** Remove single points of failure and make every service horizontally scalable.

### Step 1.1 — Edge HA: HAProxy/NGINX in front of gateway

Confirm `infra/haproxy/haproxy.cfg` fronts `gateway` with health checks and connection reuse:

```haproxy
global
  maxconn 10000
  log stdout local0

defaults
  mode tcp
  timeout connect 5s
  timeout client 30s
  timeout server 30s

frontend bhukkad_http
  bind *:80
  option httplog
  default_backend gateway_pool

backend gateway_pool
  mode http
  balance roundrobin
  option httpchk GET /health/ping
  http-reuse safe
  default-server check inter 2s fall 3 rise 2
  server gateway-1 gateway:8090 check
  server gateway-2 gateway:8090 check
  server gateway-3 gateway:8090 check
```

Add TLS termination at HAProxy/NGINX with HTTP/2 enabled and `keepalive 256`.

### Step 1.2 — Tune HTTP server and client transport

In gateway and each service:

```go
fiber.New(fiber.Config{
    ReadTimeout:  10 * time.Second,
    WriteTimeout: 15 * time.Second,
    IdleTimeout:  60 * time.Second,
    BodyLimit:    2 * 1024 * 1024,
    Concurrency:  256 * 1024,
})
```

For outbound HTTP clients (gateway → services):

```go
transport := &http.Transport{
    MaxIdleConns:        1000,
    MaxIdleConnsPerHost: 200,
    MaxConnsPerHost:     400,
    IdleConnTimeout:     90 * time.Second,
    DisableKeepAlives:   false,
}
```

### Step 1.3 — Scale each service to 2+ replicas

In `docker-compose.prod.yml`, add `deploy.replicas:`:

```yaml
services:
  catalog:
    deploy:
      replicas: 4
      resources:
        limits: { cpus: "2.0", memory: 2G }
        reservations: { cpus: "1.0", memory: 1G }
```

Use the per-service pod count from Section 4.2.

### Step 1.4 — Fix JWT validation path

- Services validate tokens locally via JWKS/public key (`platform/auth/jwt`).
- Gateway should **not** do DB lookups for auth; cache JWKS with a 5-min refresh.
- Assert at startup that the configured key parses to RS256; fail fast if not.

**Exit criteria:** Gateway 2+ replicas behind LB, every service 2+ replicas, no single-instance dependency, auth works with shared key.

---

## Phase 2 — Caching Strategy (Edge, Redis, In-Process)

**Goal:** Serve 80%+ of reads without touching Postgres.

### Step 2.1 — Cache restaurant/menu/recommendation reads

Use `platform/cache` cache-aside read-through with TTL + invalidation on write:

```go
ca := cache.NewCacheAside(redisClient, "restaurant:v1:", 5*time.Minute)

func (h *Handler) GetRestaurant(ctx context.Context, id int64) (*Restaurant, error) {
    var out Restaurant
    err := ca.Get(ctx, strconv.FormatInt(id, 10), &out, func() (interface{}, error) {
        return h.repo.GetRestaurant(ctx, id)
    })
    if err != nil {
        return nil, err
    }
    return &out, nil
}
```

TTLs:

| Data | TTL | Invalidate on |
|------|-----|---------------|
| Restaurant detail | 5 min | Admin update / menu change |
| Restaurant list by city | 2 min | Admin update |
| Menu by restaurant | 2 min | Menu item write |
| Cuisines/categories | 30 min | Admin write |
| Promo banners | 5 min | Admin write |
| Cart read | 30 s | Cart write (write-through) |

### Step 2.2 — Enable multi-level cache (L1 memory + L2 Redis)

Use `platform/cache/multi_level.go` per service instance:

```go
l1 := cache.NewLocalCache(10000, time.Minute, nil)
l2 := cache.NewRedisCache(redisClient, "catalog:", 5*time.Minute)
mc := cache.NewMultiLevelCache(l1, l2)

var out Restaurant
_ = mc.Get(ctx, "restaurant:v1:"+id, &out, func() (interface{}, error) {
    return repo.GetRestaurant(ctx, id)
})
```

### Step 2.3 — Add CDN/edge caching for public reads

- Put NGINX/CloudFront/CDN in front of `/api/v1/restaurants`, `/api/v1/cuisines`, `/api/v1/promo-banners`, `/api/v1/search/restaurants`.
- Cache only GET; honor `Cache-Control: public, max-age=60, stale-while-revalidate=30`.
- Bypass cache for `Authorization`-scoped responses.

### Step 2.4 — Cache invalidation on writes

In every write handler (menu update, restaurant update, coupon create), publish invalidation:

```go
inv := cache.NewRedisCacheInvalidator(redisClient, "restaurant:v1:", logger)
_, _ = inv.InvalidateKeys(ctx, []string{strconv.FormatInt(id, 10)})
```

Or publish via Redis pub/sub (`NewRedisCacheInvalidationSubscriber`) so all replicas drop L1 entries on message.

### Step 2.5 — Cache stampede protection

- Use single-flight (`golang.org/x/sync/singleflight`) around the loader.
- Add jitter to TTLs (±10%).

**Exit criteria:** Cache hit ≥ 95% on restaurant/menu reads, DB read CPU drops proportionally, P99 for catalog reads < 100 ms.

---

## Phase 3 — Database Scaling (PgBouncer, Replicas, Indexes, Sharding)

**Goal:** Make the data layer survive 2,000 write TPS and 8,000 read TPS.

### Step 3.1 — Confirm PgBouncer transaction pooling

- `deploy/pgbouncer/pgbouncer.prod.ini`: `pool_mode = transaction`, `max_client_conn = 4000`, `default_pool_size = 40`.
- Ensure every service connects to PgBouncer (`pgbouncer:6432`), not Postgres directly.
- Confirm prepared-statement behavior compatible with transaction pooling (pgx: use `default_query_exec_mode=simple_protocol` or pgbouncer `max_prepared_statements`).

### Step 3.2 — Enable read replicas for all read-heavy services

Catalog already supports a replica pool (`replicaCfg` in `services/catalog/cmd/api/main.go`). Extend to Commerce and Engagement:

```go
primary, _ := pgxpool.NewWithConfig(ctx, primaryCfg)
replica, _ := pgxpool.NewWithConfig(ctx, replicaCfg) // Patroni replica
```

- Reads (list, get, search) → replica.
- Writes and read-your-write paths (order just created, cart update) → primary.
- Monitor `pg_replication_lag`; if > 500 ms, fail over reads to primary for 30 s.

### Step 3.3 — Add/verify indexes on hot queries

```sql
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_orders_customer_status_created
  ON orders (customer_id, status, created_at DESC);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_orders_restaurant_status
  ON orders (restaurant_id, status);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_menu_items_restaurant
  ON menu_items (restaurant_id);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_payments_order
  ON payments (order_id);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_cart_items_customer
  ON cart_items (customer_id);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_order_events_order
  ON order_events (order_id);
```

Validate with `EXPLAIN (ANALYZE, BUFFERS)` on each hot query; no seq scans on tables > 10k rows.

### Step 3.4 — Move order/payment tables to time-based partitions or shards

- Partition `orders`, `payments`, `order_events` by `created_at` month (or by `customer_id` hash using `platform/sharding`).
- Route new writes to current partition; keep old partitions read-only.

### Step 3.5 — Connection pool budgets per service

| Service | `DB_MAX_CONNS` | Rationale |
|---------|----------------|-----------|
| Catalog | 50 | Mostly cache hits |
| Commerce | 60 | Write + read primary |
| Identity/Auth | 30 | Low traffic |
| Others | 15 | Low traffic |

Snapshot:
```bash
psql "$DATABASE_URL" -c "SELECT count(*) FROM pg_stat_activity;"
```

### Step 3.6 — Enable Redis persistence and eviction policy

- `maxmemory-policy allkeys-lru` for cache-only Redis instance.
- AOF everysec + RDB snapshots.

**Exit criteria:** Read replicas serving catalog load, no seq scans, PgBouncer pool metrics healthy, DB CPU < 60% at 10K TPS.

---

## Phase 4 — Asynchronous Write Path and Event Streaming

**Goal:** Keep request latency decoupled from downstream work (notifications, webhooks, analytics).

### Step 4.1 — Payment webhook: ack fast, process async

```
Razorpay → gateway → commerce handler:
  1. Validate signature (HMAC) synchronously
  2. Write payment update + outbox row in one transaction
  3. Return 200 immediately
Outbox relay → Kafka topic `payment.events` → consumers update order/wallet/notifications
```

Use existing `platform/outbox`.

### Step 4.2 — Notification delivery via Kafka, not inline

- Order/cart state changes publish to `order.events`.
- Notification service consumes, batches push/SMS/email.
- Consumer concurrency = partition count; add scaling in `docker-compose.prod.yml`.

### Step 4.3 — Kafka topic layout and partitions

| Topic | Partitions | Retention | Key |
|-------|------------|-----------|-----|
| `order.events` | 12 | 7d | `order_id` |
| `payment.events` | 12 | 7d | `order_id` |
| `notification.events` | 12 | 3d | `customer_id` |
| `inventory.events` | 12 | 7d | `menu_item_id` |

Enable `compression.type=zstd`, `min.insync.replicas=2`, `acks=all` for critical topics.

### Step 4.4 — Idempotency for writes

- Require `Idempotency-Key` header on `POST /orders`, `POST /payments`, `POST /cart/add`.
- Store key → response hash in Redis with 24h TTL; return original response on replay.

### Step 4.5 — Order saga off the hot path

- Move compensation/rollback logic to saga workers consuming Kafka events (`services/commerce/internal/saga`).
- API responds as soon as the order row + event are committed.

**Exit criteria:** Payment webhook P99 < 50 ms, notification lag < 5 s, 2,000 write TPS sustained without errors.

---

## Phase 5 — Resilience, Rate Limiting, and Backpressure

**Goal:** Fail gracefully and protect the system under overload.

### Step 5.1 — Timeouts on every hop

| Hop | Timeout |
|-----|---------|
| LB → gateway | 30 s idle, 15 s read |
| gateway → service | 5 s connect + 10 s total |
| service → Postgres | 2 s statement, 5 s pool wait |
| service → Redis | 100 ms |
| service → external (Razorpay) | 3 s connect, 5 s total |

### Step 5.2 — Enable rate limiting (already in `platform/ratelimit`)

```go
// per-endpoint limits (requests per minute)
auth:       30   per IP  (brute-force protection)
orders:      60  per user
cart:       120  per user
catalog:   600   per IP  (cached endpoints)
global:   5000   per IP (burst cap)
```

Use Redis sliding window (`NewRedisSlidingWindowLimiter`) with `fail-closed=false` and 100 ms budget.

### Step 5.3 — Circuit breakers and bulkheads

Configure `platform/resilience`:

```go
cb := resilience.NewCircuitBreaker(resilience.CircuitBreakerConfig{
    Name:         "catalog",
    MaxRequests:  3,
    Interval:     time.Minute,
    Timeout:      10 * time.Second,
    FailureRatio: 0.5,
    MinRequests:  5,
})
```

- Circuit break per downstream service (catalog, commerce, payment).
- Bulkhead per dependency (max concurrent 50 per outbound).

### Step 5.4 — Request deduplication and body limits

- Gateway middleware: drop duplicate `X-Request-ID` within 60 s (only for mutating requests, opt-in).
- Enforce `BodyLimit: 2 MiB`; reject multipart above 10 MiB.

### Step 5.5 — Graceful shutdown

Use `platform/shutdown`:

```go
gs := shutdown.NewGracefulShutdown(30*time.Second, logger)
gs.AddShutdownFunc(func(ctx context.Context) error {
    return app.ShutdownWithContext(ctx)
})
go gs.WaitForSignal()
```

- SIGTERM → stop LB health → wait in-flight → exit.
- `terminationGracePeriodSeconds: 30`.

**Exit criteria:** Load spike to 15K TPS for 2 min produces 429s not 500s; circuit breakers open/close correctly; zero dropped connections on rolling deploy.

---

## Phase 6 — Performance Testing, Profiling, and Runtime Tuning

**Goal:** Prove 10K TPS and optimize the last bottlenecks.

### Step 6.1 — Run the 10K TPS k6 test in staging

```bash
k6 run --vus 5000 --duration 20m \
  -e BASE_URL=https://staging-api.bhukkad.com \
  scripts/k6/load-test-100k.js
```

Check thresholds: `http_req_duration p(95)<150`, `p(99)<300`, `http_req_failed rate<0.005`.

### Step 6.2 — Add targeted scenarios

| Scenario | VUs | Duration | Endpoint mix |
|----------|-----|----------|--------------|
| Browse | 2000 | 10m | restaurant list, menu, search |
| Checkout | 1000 | 10m | cart add → order create → payment |
| Auth | 500 | 5m | login, refresh |
| Mixed (realistic) | 3000 | 15m | 80/20 read/write |

### Step 6.3 — Profile hot paths

Use `net/http/pprof` behind an auth-protected internal port:

```bash
go tool pprof -http=:8081 http://localhost:6060/debug/pprof/profile?seconds=30
```

Look for: GC pauses, JSON marshal cost, DB query time, lock contention.

### Step 6.4 — Go runtime tuning

| Variable | Value | Reason |
|----------|-------|--------|
| `GOMEMLIMIT` | 85% of container memory (e.g. `1700MiB` for 2GiB) | Prevent OOM kills |
| `GOGC` | 100 default; 200 if CPU-bound GC | Trade memory for throughput |
| `GOMAXPROCS` | match container CPU quota | Avoid overscheduling |

In Go 1.25+, container-aware GOMAXPROCS is default.

### Step 6.5 — Kernel and OS tuning for Docker hosts

```bash
sysctl -w net.core.somaxconn=65535
sysctl -w net.ipv4.tcp_max_syn_backlog=65535
sysctl -w net.ipv4.ip_local_port_range="1024 65535"
sysctl -w net.ipv4.tcp_tw_reuse=1
ulimit -n 1048576
```

### Step 6.6 — Add thresholds to CI

```yaml
# .github/workflows/load-test.yml (staging only, nightly)
- run: k6 run --vus 2000 --duration 5m scripts/k6/load-test-10k.js
  env:
    BASE_URL: ${{ secrets.STAGING_URL }}
```

**Exit criteria:** 10K TPS sustained 15 min with P99 < 300 ms, error < 0.5%, stable memory.

---

## Phase 7 — Autoscaling, Multi-Region, and Production Hardening

**Goal:** Operate reliably at scale with automated capacity.

### Step 7.1 — Kubernetes HPA (or equivalent)

```yaml
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: gateway-hpa
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: gateway
  minReplicas: 6
  maxReplicas: 30
  metrics:
    - type: Resource
      resource:
        name: cpu
        target: { type: Utilization, averageUtilization: 65 }
    - type: Resource
      resource:
        name: memory
        target: { type: Utilization, averageUtilization: 70 }
    - type: Pods
      pods:
        metric: { name: http_requests_per_second }
        target: { type: AverageValue, averageValue: "1500" }
  behavior:
    scaleUp:
      stabilizationWindowSeconds: 30
    scaleDown:
      stabilizationWindowSeconds: 300
```

Apply equivalent for catalog, commerce, identity.

### Step 7.2 — Multi-region / DR

- Primary region: 3 AZs, full stack.
- DR region: warm standby (async Postgres replication + Redis replica).
- DNS/LB failover with health checks, RTO < 15 min, RPO < 5 min.
- Quarterly DR drill.

### Step 7.3 — Chaos and failure drills

| Drill | Expected behavior |
|-------|-------------------|
| Kill one gateway pod | LB drains, zero dropped requests |
| Stop primary Postgres | Patroni promotes replica, < 30 s failover |
| Redis primary fail | Sentinel promotes, cache misses fall back to DB |
| Kafka broker down | Producers retry, no lost events (acks=all) |
| Network latency 200 ms | Circuit breakers open, errors bounded |

### Step 7.4 — Security hardening at scale

- WAF rules at edge (rate limit per IP, OWASP CRS).
- Vault secret rotation every 30 days; JWT key rotation via `key_rotation_handler`.
- mTLS between services (optional but recommended / service mesh).
- Per-tenant rate limits via `tenant` service.

### Step 7.5 — Cost and capacity review

- Right-size pods after observing 7-day P95 CPU.
- Reserved capacity for base load, autoscaling for peak.
- Budget alerts at 70% of monthly DB/Redis spend.

**Exit criteria:** HPA active, DR drill passed, chaos drills pass, runbook published.

---

## 15. Per-Service Scaling Matrix

| Service | Replicas | CPU/pod | Mem/pod | Cache | DB pool | Notes |
|---------|----------|---------|---------|-------|---------|-------|
| Gateway | 6–30 | 2 | 2 GiB | L1 + Redis | none | Stateless, no DB |
| Catalog | 4–16 | 2 | 2 GiB | L1 + Redis + CDN | 50 | Replica reads |
| Commerce | 5–20 | 2 | 2 GiB | L1 + Redis | 60 | Primary for writes |
| Identity/Auth | 3–10 | 2 | 2 GiB | JWKS cache | 30 | RS256 local validation |
| Engagement | 2–6 | 1 | 1 GiB | Redis | 15 | Async heavy |
| Admin | 2–4 | 1 | 1 GiB | — | 15 | Low traffic |
| Notification | 2–8 | 1 | 1 GiB | — | 10 | Kafka consumers |
| Tenant | 2–4 | 1 | 1 GiB | Redis | 10 | Cached config |

---

## 16. Go-Live Checklist for 10K TPS

### Infrastructure
- [ ] Gateway 2+ replicas behind HAProxy/LB with health checks
- [ ] Patroni Postgres 3-node cluster, automatic failover tested
- [ ] PgBouncer transaction pooling enabled for all services
- [ ] Redis primary + 2 replicas + 3 sentinels
- [ ] Kafka 3 brokers, topics ≥ 12 partitions, `acks=all`
- [ ] Vault secrets loaded, JWT key shared across services
- [ ] Prometheus + Grafana dashboards live
- [ ] OpenTelemetry traces exported to collector

### Application
- [ ] JWT validation local (JWKS), no DB lookups
- [ ] Restaurant/menu/cuisine reads cached (hit > 95%)
- [ ] Read replicas wired in catalog + commerce
- [ ] Hot-table indexes created, no seq scans
- [ ] Payment webhook async via outbox + Kafka
- [ ] Notifications async via Kafka
- [ ] Idempotency keys on order/payment/cart writes
- [ ] Rate limits tuned for 15K burst
- [ ] Circuit breakers and timeouts configured
- [ ] Graceful shutdown verified on rolling deploy
- [ ] Body limits and request-ID correlation enabled
- [ ] MFA routes registered; tenant 500s fixed; catalog ID types normalized

### Testing
- [ ] k6 10K TPS sustained 15 min passed
- [ ] k6 15K burst for 2 min passed (429 not 500)
- [ ] Chaos: pod kill, DB failover, Redis fail, Kafka broker down
- [ ] Rollback drill passed
- [ ] Unit + integration + Postman suites green (`scripts/run_all_tests.sh`)

### Operations
- [ ] Runbooks for failover, cache flush, key rotation
- [ ] Alerts: P99 > 500 ms, 5xx > 1%, DB pool saturation, Kafka lag > 10 s, Redis memory > 80%
- [ ] On-call rotation and escalation
- [ ] Capacity review scheduled weekly

---

## 17. Rollback Plan

| Symptom | Action |
|---------|--------|
| P99 spikes after caching change | Disable cache reads via feature flag, revert TTL |
| Read replica lag > 5 s | Route reads back to primary, pause replica traffic |
| Circuit breakers tripping | Increase thresholds, scale downstream, inspect slow query |
| Rate limit false positives | Raise limits for affected tenants, review window |
| 5xx after deployment | Revert deployment, drain pod, confirm healthy |
| DB failover | Patroni promotes replica; redeploy apps if connection strings changed |

---

## 18. Gap Analysis: G1–G18 Resolution Status

| Gap | Issue | Status | Resolution | File |
|-----|-------|--------|------------|------|
| G1 | Single gateway instance | ✅ Fixed | HAProxy HTTP frontend + 3 gateway replicas | `infra/haproxy/haproxy.cfg` |
| G2 | No HTTP transport tuning | ✅ Fixed | IdleTimeout/Concurrency on all fiber configs | All service mains |
| G3 | Catalog reads hit DB | ✅ Fixed | Multi-level L1+L2 cache on GetRestaurant | `restaurant_handler.go` |
| G4 | UUID vs BigInt mismatch | ✅ Investigated | Not an active issue | `services/catalog/internal/repository/` |
| G5 | Read replicas catalog-only | ✅ Fixed | Commerce + engagement ReadReplicaDSNs | `commerce/cmd/server/main.go` |
| G6 | Payments/list query issues | ✅ Fixed | SQL $8→$9 fix + indexes | `payment.go`, `migrations/001_consolidated.sql` |
| G7 | Payment webhook sync | ✅ Fixed | Kafka publishing after DB write | `webhook_service.go` |
| G8 | JWT signing key mismatch | ✅ Fixed | resolveSigningKey() with fatal error | `platform/auth/jwt/token.go` |
| G9 | MFA routes 404 | ✅ Fixed | MFA routes registered | `auth_handler.go` |
| G10 | No NGINX/WAF/CDN | ⚠️ Documented | HAProxy SSL config in Appendix A | `infra/haproxy/haproxy.cfg` |
| G11 | No Prometheus + Grafana | ✅ Fixed | `infra/prometheus/prometheus.yml` | `infra/prometheus/prometheus.yml` |
| G12 | No k6 threshold in CI | ✅ Fixed | `.github/workflows/load-test.yml` | `.github/workflows/load-test.yml` |
| G13 | No request dedup | ✅ Fixed | RequestDedup middleware | `services/gateway/internal/middleware/middleware.go` |
| G14 | No read/write splitting | ✅ Fixed | ReadReplicaDSNs in commerce/engagement | `commerce/cmd/server/main.go` |
| G15 | Kafka consumer untested | ⚠️ Documented | notification_consumer.go exists | `notification_consumer.go` |
| G16 | Rate limits not tuned | ✅ Fixed | Rate limiting in all routes/services | `routes.go`, service mains |
| G17 | Seed data missing | ✅ Fixed | seed_test_data.py with 1,000 restaurants | `scripts/seed_test_data.py` |
| G18 | Tenant service 500s | ✅ Fixed | Divide-by-zero guard | `usage_repository.go` |

---

## Appendix A — Detailed Configuration Reference

### PgBouncer Production Config

```ini
# deploy/pgbouncer/pgbouncer.prod.ini
[databases]
bhukkad = host=/var/run/postgresql port=5432 dbname=bhukkad auth_user=bhukkad

[pgbouncer]
pool_mode = transaction
max_client_conn = 4000
default_pool_size = 40
reserve_pool_size = 10
reserve_pool_timeout = 3
max_db_connections = 200
max_user_connections = 100
server_idle_timeout = 600
client_idle_timeout = 600
default_query_exec_mode = simple_protocol
max_prepared_statements = 0
listen_addr = *
listen_port = 6432
auth_type = md5
auth_file = /etc/pgbouncer/userlist.txt
logfile = /var/log/pgbouncer/pgbouncer.log
pidfile = /var/run/pgbouncer/pgbouncer.pid
```

### HAProxy Production Config

```haproxy
# infra/haproxy/haproxy.cfg
global
  maxconn 20000
  log stdout local0 format iso short

defaults
  mode http
  timeout connect 5s
  timeout client 30s
  timeout server 30s
  http-reuse safe
  option log-health-checks

frontend bhukkad_http
  bind *:80
  bind *:443 ssl crt /etc/ssl/certs/bhukkad.pem alpn h2,http/1.1
  option httplog
  default_backend gateway_pool

backend gateway_pool
  balance roundrobin
  option httpchk GET /health/ping
  default-server check inter 2s fall 3 rise 2
  server gateway-1 gateway:8090 check
  server gateway-2 gateway:8090 check
  server gateway-3 gateway:8090 check
```

---

## Appendix B — Environment Variable Reference

| Variable | Purpose | Example |
|----------|---------|---------|
| `DB_MAX_CONNS` | Per-service Postgres pool cap | `50` |
| `REDIS_SENTINEL_ADDRS` | Redis HA endpoints | `redis-sentinel-1:26379,...` |
| `JWT_PRIVATE_KEY` | RS256 private key PEM | (secret) |
| `JWT_SIGNING_KEY` | Alias used by platform JWT | (secret) |
| `JWT_PUBLIC_KEY` | Public key for verification | (secret) |
| `CACHE_TTL_RESTAURANT` | Restaurant cache TTL | `300s` |
| `RATE_LIMIT_RPS` | Per-IP RPS cap | `600` |
| `DISTRIBUTED_RATELIMIT_ENABLED` | Enable Redis rate limiter | `true` |
| `KAFKA_BROKERS` | Kafka bootstrap | `kafka:9092` |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | Tracing collector | `http://otel-collector:4317` |
| `GOMEMLIMIT` | Go memory limit | `1700MiB` |
| `GOMAXPROCS` | Go CPU parallelism | `2` |

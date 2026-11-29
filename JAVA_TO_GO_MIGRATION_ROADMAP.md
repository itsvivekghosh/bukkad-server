# Java → Go Fiber Migration Roadmap & Task List

> A comprehensive, phase-based checklist for migrating any Spring Boot service to Go + Fiber v2.
> Each phase has detailed sub-tasks across: **Core Business Logic · Infrastructure/Wiring · Data Access · Integration/Communication · Validation/Testing**.
> Convention: `[ ]` pending · `[x]` done. Adapt package names to the target service.

---

## Phase 0 — Foundation & Scaffolding

**Goal:** Establish the Go module, shared library, and build pipeline before porting logic.

### Core Business Logic
- [ ] Inventory Java domain model (entities, value objects, aggregates) → Go structs
- [ ] Identify bounded contexts and package boundaries
- [ ] List domain services and their public methods

### Infrastructure & Wiring
- [ ] `go mod init` + pin Go version; add Fiber v2, pgx, config, logging deps
- [ ] Create `cmd/<svc>/main.go` skeleton (Fiber app + graceful shutdown)
- [ ] Add `internal/{handler,service,repository,entity,router,middleware,config}` layout
- [ ] Shared platform library via `replace` directive (config, error, logging, security)
- [ ] Dockerfile + build target (`go build -buildvcs=false ./...`)

### Data Access
- [ ] Choose driver (pgx stdlib / database/sql) + connection pool config
- [ ] Define migration strategy (retain Flyway SQL; apply separately)

### Integration & Communication
- [ ] Identify external clients (HTTP/gRPC) and broker topics
- [ ] Stub external clients behind interfaces

### Validation & Testing
- [ ] CI: `go build`, `go vet`, `go test ./...` green baseline
- [ ] Lint/format (gofmt, golangci-lint)

**Exit:** module builds; empty health endpoint serves; CI green.

---

## Phase 1 — Domain Model & Core Business Logic

**Goal:** Port entities, value objects, and pure business rules first (no I/O).

### Core Business Logic
- [ ] Port JPA entities → Go structs with `db`/`json` tags (+ DB null types)
- [ ] Port enums → typed constants
- [ ] Port domain services (pure logic) → Go functions/methods
- [ ] Port algorithms (pricing, ETA, matching, scoring) with identical formulas
- [ ] Port validation rules (Jakarta Bean Validation → manual/`validator`)
- [ ] Port domain events / value objects

### Infrastructure & Wiring
- [ ] Constructor injection (Go: explicit `NewX(deps...)`)
- [ ] Error types (sentinel errors + wrapping with `%w`)

### Data Access
- [ ] Define repository **interfaces** (ports) — no impl yet

### Integration & Communication
- [ ] Define port interfaces for external calls

### Validation & Testing
- [ ] Unit tests for each domain service (table-driven)
- [ ] Golden tests for algorithms (parity with Java outputs)
- [ ] Boundary/edge-case tests (0, negative, empty, max)

**Exit:** domain logic unit-tested; no DB/web dependencies.

---

## Phase 2 — Data Access Layer

**Goal:** Implement repositories with real SQL.

### Core Business Logic
- [ ] Map entities ↔ SQL rows (scan helpers, null handling)
- [ ] Preserve transaction boundaries

### Infrastructure & Wiring
- [ ] `pgxpool` / `sql.DB` init in `main.go`; ping on startup
- [ ] Query timeout + context propagation

### Data Access
- [ ] Implement each repository interface (SQL)
- [ ] Parameterized queries only (no string concat)
- [ ] Avoid N+1 (batch/join); index-aware queries
- [ ] Pagination/cursor helpers
- [ ] Outbox/idempotency tables if used

### Integration & Communication
- [ ] Outbox relay/publisher (if event-driven)
- [ ] Kafka/sarama consumers/producers (idempotent)

### Validation & Testing
- [ ] Repository tests against Testcontainers Postgres
- [ ] Query-count assertions (no N+1)
- [ ] Transaction rollback tests

**Exit:** repositories SQL-backed; integration tests green.

---

## Phase 3 — HTTP Layer (Controllers → Handlers)

**Goal:** Expose domain via Fiber handlers with parity to Java controllers.

### Core Business Logic
- [ ] Map request DTOs → service calls (thin handlers)
- [ ] Preserve response shapes (DTOs, not entities)

### Infrastructure & Wiring
- [ ] Fiber app + middleware: recover, logger, CORS, request-id, tracing
- [ ] Centralized error handler (Java `@ControllerAdvice` → Fiber error middleware)
- [ ] Route registration in `internal/router` (groups, versioning)
- [ ] Config loader (env + YAML) — no hardcoded values

### Data Access
- [ ] (reuse Phase 2 repos)

### Integration & Communication
- [ ] Client integrations (HTTP/gRPC) with timeout/retry/circuit-breaker
- [ ] Webhook endpoints (signature verification, idempotency)

### Validation & Testing
- [ ] Handler tests via `app.Test` (status + JSON contract)
- [ ] Contract tests (Pact) with consumers
- [ ] Error-path tests (400/401/404/409/500)

**Exit:** every Java controller has a routed handler; contract tests green.

---

## Phase 4 — Security, Config & Cross-Cutting

**Goal:** Match Java security and operational config.

### Core Business Logic
- [ ] Authorization policies (role/ownership) ported

### Infrastructure & Wiring
- [ ] JWT validation middleware (RS256/HS256, JWKS, revocation)
- [ ] Service-to-service auth (mTLS/JWT)
- [ ] Rate limiting, account lockout (Redis)
- [ ] Feature flags + kill switch (Redis + pub/sub)
- [ ] Config externalized (env/YAML); secrets from Secrets Manager
- [ ] Graceful shutdown; health/readiness probes

### Data Access
- [ ] Read/write splitting, pool tuning (if used)

### Integration & Communication
- [ ] Redis, Kafka, object storage clients configured
- [ ] mTLS for upstream/downstream

### Validation & Testing
- [ ] Authz unit tests (allow/deny matrix)
- [ ] Config-loading tests
- [ ] Security regression tests (no secrets logged)

**Exit:** JWT authz enforced; config externalized; secrets managed.

---

## Phase 5 — Async, Events & Messaging Parity

**Goal:** Match Kafka/outbox/saga/SSE behavior.

### Core Business Logic
- [ ] Event model parity (payloads, types)
- [ ] Saga/compensation logic

### Infrastructure & Wiring
- [ ] Sarama producer/consumer (exactly-once, rebalance)
- [ ] Outbox relay + dead-letter queue + reprocess
- [ ] SSE/WebSocket streams (heartbeat, replay)

### Data Access
- [ ] Outbox/saga/idempotency persistence

### Integration & Communication
- [ ] Event bridge (external ↔ internal)
- [ ] Notification senders (SMS/email/push) with retry/CB

### Validation & Testing
- [ ] Consumer idempotency tests
- [ ] Outbox relay tests
- [ ] SSE replay/heartbeat tests

**Exit:** events published/consumed; outbox draining; SSE working.

---

## Phase 6. Hardening, Performance & Cutover

**Goal:** Production readiness and traffic migration.

### Core Business Logic
- [ ] Verify business parity (file-by-file matrix)
- [ ] Fix edge cases found in review

### Infrastructure & Wiring
- [ ] Observability: metrics (Prometheus), traces (OTel), structured logs
- [ ] Dashboards + alerts; SLO burn-rate
- [ ] Resource limits, autoscaling

### Data Access
- [ ] Query plan review; index coverage; connection pool sizing
- [ ] Load test at 2× peak (k6)

### Integration & Communication
- [ ] Contract tests with all consumers (Pact)
- [ ] Retry/timeout/circuit-breaker verification

### Validation & Testing
- [ ] Full `build`/`test`/`vet` green
- [ ] End-to-end tests (Testcontainers: Postgres+Redis+Kafka)
- [ ] Soak/load tests; failover drills
- [ ] Strangler-fig cutover: route % via gateway, monitor, 100%
- [ ] Parallel run (Java+Go) → data consistency check → decommission Java

**Exit:** all exit criteria met; Java service retired.

---

## Cross-Cutting Checklists (apply every phase)

**Code quality**
- [ ] gofmt clean; `go vet` clean; golangci-lint clean
- [ ] No `TODO`/placeholders; no `System.out`/`fmt.Println` in prod (use SLF4J-equivalent)
- [ ] No secrets/hardcoded URLs; config via env

**Testing pyramid**
- [ ] Unit (fast, many) → Integration (Testcontainers) → Contract (Pact) → E2E/load
- [ ] Coverage target ≥ 70%; critical paths ≥ 90%

**Observability**
- [ ] Metrics, traces, logs with request/entity IDs; no PII in logs

**Performance**
- [ ] No N+1; bounded queries; connection reuse; caching where Java cached

---

## Suggested Phase Exit Gates

| Phase | Gate |
|-------|------|
| 0 | module builds, health serves, CI green |
| 1 | domain logic unit-tested (no I/O) |
| 2 | SQL repos + integration tests green |
| 3 | every controller routed + contract tests |
| 4 | JWT authz + externalized config |
| 5 | events/outbox/SSE parity |
| 6 | build/test/vet green + load 2× + cutover |

---

## Mapping Cheat Sheet (Java → Go Fiber)

| Java | Go Fiber |
|------|----------|
| `@RestController` | Fiber handler struct + methods |
| `@Service` | Go service struct + `NewX(deps)` |
| `@Repository` / JPA | pgx repository + SQL |
| `@Entity` | Go struct + `db` tags |
| `@ControllerAdvice` | Fiber error middleware |
| Spring Security filter | Fiber JWT/authz middleware |
| `application.yml` | env + `platform-lib/config` |
| `@KafkaListener` | sarama consumer loop |
| `RestTemplate`/WebClient | `platform-lib/web/client` |
| Flyway | retained SQL migrations |
| `@Scheduled`+ShedLock | scheduler + Redis lock |
| Outbox (JPA) | `platform-lib/outbox` |
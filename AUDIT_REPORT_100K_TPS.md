# Bhukkad Backend — Comprehensive Audit for 100K TPS

**Date:** 2026-12-14 · **Scope:** 12 modules (`platform`, `gen/go`, 10 services) · **Method:** source inspection + targeted greps (evidence cited as `path:line`) · **Baseline:** `platform` builds/vets clean; prior per-module test runs green (see §0.2 caveat)

> This report audits the **current** working tree — i.e. after `IMPLEMENTATION_PLAN_100K_TPS.md` was executed. It therefore separates *verified strengths* (already done — do not re-implement) from *remaining gaps*, which are the actionable findings. Every finding follows: **Technical Rationale → Impact Assessment → Implementation Roadmap**.

---

## 0. Executive Summary

### 0.1 Verdict

The platform layer is production-grade (pooled HTTP transport, multi-level cache, circuit-breaker factory, denylist/binding middleware, audit logger, SLO tracker, error taxonomy). The remaining risk for 100K TPS is **uneven service-level adoption**: the gateway/catalog/identity are well-instrumented, while tenant/commerce/notification run thinner or divergent middleware stacks, and several high-traffic proxy paths still use timeout-less `http.DefaultClient` with unbounded body reads.

**Top 5 residual risks (fix first):**
1. **Timeout-less, unbounded proxy calls** — settlement/export proxies use `http.DefaultClient.Do` + `io.ReadAll` with no cap (§1.1).
2. **867 raw `err.Error()` leaks** — internal errors (SQL, downstream URLs) are returned to clients outside the gateway (§3.1).
3. **Read-replica context is mostly dead code** — only catalog's search repo actually routes to a replica; `MultiPoolDataSource` is unused by services (§1.3).
4. **Tenant service has almost no platform middleware** — no correlation, security headers, limiter, sanitization, metrics, or Fiber tracing (§1.5/§2.4/§3.4).
5. **Token binding is never issued** — validation exists but no issuer sets `Metadata["binding"]`; enabling `JWT_BINDING_REQUIRED=true` today would reject every token (§2.5).

### 0.2 Baseline caveat

The working tree contains ~305 uncommitted files. Platform builds and vets clean (`go build ./...`, `go vet` in `platform/`). A full 12-module `go build/vet/test` sweep should be re-run in CI before acting on this report — findings below are from source inspection, not from a fresh full-suite run.

### 0.3 Verified strengths (evidence — keep)

| Area | Evidence |
|---|---|
| No `InsecureSkipVerify`, no `admin123` in prod code | repo-wide grep returns none (non-test) |
| Shared tuned HTTP transport | `platform/http/client_pool.go:41-71` (500 idle / 100 per-host, HTTP/2, TLS ≥1.2, mTLS-aware), `GetSSETransport()` |
| Client factory w/ CB+tracing+metrics | `platform/client/httpclient.go:57-115` |
| MultiLevelCache (L1→L2→compute) | used in admin, catalog, gateway, identity, platform-lib mains |
| GC tuning | `platformRuntime.InitGC()` in service mains |
| 500-conn DB pools (env-tunable) | catalog `PoolBudgetFromEnv("DB_MAX_CONNS",500)`, auth `DB_MAX_OPEN_CONNS` |
| Gateway coalescing + hedging | `services/gateway/internal/middleware/middleware.go:1417` (`GlobalCoalescer.Do`, GET-only) |
| Batch repo | `services/catalog/internal/repository/batch_repo.go` (`GetMenuItemsByIDs`, `GetRestaurantsByIDs`, …) |
| Auth input validation | `binding:` tags + `platform/validation.ValidateStruct` (reflection) in auth handler |
| CSRF (gateway) | `platform/middleware/csrf.go` (double-submit, Bearer-exempt, constant-time compare) |
| Audit logger w/ redaction | `platform/audit/audit.go` (password/token/secret keys redacted) |
| Error taxonomy | `platform/errors` (`HTTPStatus`, `Retryable`) + `platform/middleware/errors.go` |
| SLO tracker | `platform/metrics/slo.go`, wired in gateway |
| SQL identifier quoting | `platform/migrate/migrate.go` (`validateTableName` + `quoteIdentifier`) |

---

## 1. Performance Optimization

### P-1 · Timeout-less `http.DefaultClient` + unbounded reads on proxy paths — **HIGH**

**Technical Rationale.** Several request handlers proxy to other services with the process-wide default client, which has **no timeout**, and then buffer the entire response with `io.ReadAll`:
- `services/catalog/internal/handler/internal_handler.go:101,106,124,129` (settlement run create/process → commerce)
- `services/admin/internal/handler/operations/operations_handler.go:117,122,140,145,178,183,211,216,238,243` (5 proxy calls)
- `services/commerce/internal/handler/order/extra.go:713,718` (export proxy → admin)
- `services/notification/internal/channel/push.go:301,307` (`http.DefaultClient.Do` for OAuth token fetch)

`http.DefaultClient` has no `Timeout`, so a hung downstream ties up the handler goroutine, the Fiber worker, and the inbound connection indefinitely (only the client's context — the inbound request context — can cancel it, and only if the client cooperates). `io.ReadAll` with no limit means a buggy/malicious downstream can OOM the caller with an unbounded response body. These calls also bypass the platform transport tuning, tracing round-tripper, metrics, and circuit breaker.

**Impact Assessment.** At 100K TPS, a single slow downstream (e.g. settlement processing) can accumulate thousands of stuck inbound requests → connection/FD exhaustion (cascading failure). Unbounded reads are a memory-exhaustion vector: a 2 GB downstream response allocates 2 GB in the proxy. p99 latency becomes hostage to the slowest downstream.

**Implementation Roadmap.**
```go
// platform/http — bounded, traced, pooled call helper (add alongside GetHTTPClient):
func DoBounded(ctx context.Context, req *http.Request, maxBytes int64) ([]byte, int, http.Header, error) {
    ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
    defer cancel()
    client := GetHTTPClient()
    defer PutHTTPClient(client)
    resp, err := client.Do(req.WithContext(ctx))
    if err != nil { return nil, 0, nil, err }
    defer resp.Body.Close()
    body, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes))
    return body, resp.StatusCode, resp.Header, err
}

// handlers: replace DefaultClient.Do + io.ReadAll(resp.Body) with DoBounded(ctx, req, 1<<20);
// propagate trace context: propagation.Inject(req.Context(), propagation.HeaderCarrier(req.Header))
```
Also replace the user-token forward with a service token (see S-1) in the same edit — one PR per callsite group (catalog settlement, admin operations, commerce export).

---

### P-2 · Remaining N+1: `BatchMenuItems` still loops per-ID — **MEDIUM**

**Technical Rationale.** `GetRestaurantsWithMenus`, FeedRank, and low-stock alerts were batch-fixed, but `services/catalog/internal/handler/menu_handler.go:381-391` (`BatchMenuItems`, `GET /menu/items?ids=…`) still executes one `GetMenuItem` query per ID. This endpoint exists precisely to fetch many items at once, so at cart/checkout fan-out it degenerates to N queries + N cache lookups.

**Impact Assessment.** A 50-item cart → 50 queries instead of 1 (`WHERE id = ANY($1)`). Under checkout spikes this is a primary-DB hot spot and inflates p99.

**Implementation Roadmap.**
```go
func (h *MenuHandler) BatchMenuItems(c *fiber.Ctx) error {
    ids := parseIDs(splitCSV(c.Query("ids")))          // uuid.Parse each, skip invalid
    byID, err := h.service.GetMenuItemsByIDs(ctx, ids) // batch repo: WHERE id = ANY($1)
    if err != nil { /* 500 */ }
    items := make([]*model.MenuItem, 0, len(ids))
    for _, id := range ids {                            // preserve request order, no DB call
        if it, ok := byID[id]; ok { items = append(items, it) }
    }
    return c.JSON(fiber.Map{"data": items})
}
```
`GetMenuItemsByIDs` already exists in `batch_repo.go`/service (used by feed/low-stock) — this is a callsite swap only.

---

### P-3 · Read-replica routing is wired at the context layer but unused by repositories — **HIGH**

**Technical Rationale.** Two parallel implementations exist (`platform/database/datasource.go:MultiPoolDataSource` and `platform/datasource/datasource.go:MultiPoolDataSource`), plus `WithReadReplica` context helpers. Catalog and gateway middleware set the context key on GET/HEAD (`services/catalog/cmd/api/main.go:262`, `services/gateway/cmd/api/main.go:218`), and catalog creates a dedicated replica pool — but **only for `SearchRepository`** (`main.go:130-149`). Every other repository holds a plain `*pgxpool.Pool` and calls `GetPool().Query(...)` directly, never consulting the context. The context flag is therefore dead code for ~95% of read traffic, and the primary absorbs all reads.

**Impact Assessment.** The primary DB carries 100% of read+write load; provisioned replicas (if any) sit idle. At 100K TPS with a typical 80/20 read/write split, this caps throughput at single-node read capacity and leaves no headroom for write bursts.

**Implementation Roadmap (choose one, delete the other):**
```go
// Option A (preferred): repositories depend on a small interface and pick the pool per-call.
type Querier interface {
    Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
    QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}
func (ds *MultiPoolDataSource) poolFor(ctx context.Context, write bool) *pgxpool.Pool {
    if !write && readreplica.IsReadReplica(ctx) { return ds.pickReplica() }
    return ds.primary
}
// repo: rows, err := r.db.Query(ctx, ...) // r.db is the datasource, not *pgxpool.Pool

// Option B (minimal): keep searchRepo-style direct replica pool, but apply to the
// top read repos (restaurant, menu, review) via a readOnly flag on the repository.
```
Delete the unused duplicate `MultiPoolDataSource` implementation to end the drift, and add a test asserting a GET-context query lands on a replica pool.

---

### P-4 · Coalescer + gateway hedge: leader-context cancellation and unbounded buffering — **MEDIUM**

**Technical Rationale.** `platform/http/request_coalescer.go:70-126`: the leader executes with **its own request context** in a goroutine; all followers wait on the leader's result. If the leader's client disconnects, every follower fails with the leader's error. The leader also does `io.ReadAll(resp.Body)` with no limit (line 105), buffering arbitrarily large GET responses in memory (cloned per follower in `cloneResponse`). The gateway hedge path (`services/gateway/internal/middleware/middleware.go` ~1430) similarly appends the full body with no cap (`body = append(body, buf[:n]...)`).

**Impact Assessment.** Correlated failures (one disconnect → N failures), memory spikes proportional to response size × concurrency, and GC pressure hostile to 100K TPS steady-state.

**Implementation Roadmap.**
```go
// Leader must not be cancellable by a single caller:
reqCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
defer cancel()
resp, err := client.Do(req.WithContext(reqCtx))
// Bound the buffered body:
res.body, _ = io.ReadAll(io.LimitReader(resp.Body, 4<<20)) // 4 MiB cap; larger → bypass coalescing
// Hedge path: stop buffering past cap and fall back to streaming/status-only result.
```

---

### P-5 · Middleware coverage is uneven — tenant is bare, notification/admin lack metrics — **HIGH**

**Technical Rationale.** Per-main `app.Use` inventory:
- **Tenant** (`services/tenant/cmd/server/main.go`): only `recover` + `cors` + auth. **No** correlation, security headers, Fiber tracing, limiter, sanitization, metrics middleware, or `/metrics` endpoint.
- **Notification**: correlation + security + tracing present, but **no limiter/distributed rate limit, no sanitization, no MetricsMiddleware**.
- **Admin, engagement, platform-lib**: no `MetricsMiddleware` (duration/queue) and no SLO middleware.
- **Commerce**: divergent private stack in `internal/server/server.go` (own rate limiter, own metrics, `RequestSizeLimit`, timeout) — has `CorrelationMiddleware` near the end but no Bluemonday sanitization and no distributed adaptive limiter.
- **SLOMiddleware** (`platform/metrics/middleware.go:74`) exists but is **used nowhere** (grep: only gateway's bespoke tracker). `MetricsMiddleware` is wired only in catalog + identity.

**Impact Assessment.** Uninstrumented services are blind spots: no per-endpoint duration histograms (→ no SLOs, no autoscaling signals), no queue-depth backpressure, inconsistent security headers (tenant), and tenant/notification lack request-size/sanitization protections present elsewhere. At 100K TPS you cannot tune what you cannot see.

**Implementation Roadmap.** Add a shared `platform/middleware.Stack(cfg)` helper (correlation → tracing → metrics → security headers → limiter → sanitize → recover) and apply it in tenant/notification/commerce mains; wire `SLOMiddleware` with a per-service tracker in catalog/identity/admin:

```go
slo := gwmetrics.NewSLOTracker(gwmetrics.SLOConfig{Service: "catalog", Endpoint: "*", Target: 0.999, Window: time.Hour})
app.Use(platformmetrics.MetricsMiddleware("catalog-service", 10000))
app.Use(platformmetrics.SLOMiddleware(slo, "catalog-service"))
```
Order matters: correlation first (so downstream middleware inherits IDs), metrics outside limiter (count shed requests), sanitization after body parsing limits.

---

### P-6 · Pool sizing still inconsistent in a few places — **LOW**

**Technical Rationale.** Most mains use 500-conn pools via env (`PoolBudgetFromEnv`), but:
- `services/platform-lib/cmd/api/main.go:85` — Redis `PoolSize: 10` hardcoded.
- `services/gateway/internal/redis/client.go:51` — Redis default pool 100 (vs 200 elsewhere).
- Fallback `DefaultDatabaseConfig` in catalog/admin/commerce (`config/database_config.go`) defaults `MaxConns: 50` — if env/config loading ever falls back, production silently runs at 1/10th pool size.
- `platform/middleware/circuitbreaker.go:78`, `platform/notifier`, `platform/config/watcher.go:182`, `platform/auth/jwt/jwks*.go:33` — bespoke `&http.Client{Timeout: …}` with nil Transport (Go `DefaultTransport`: 100 idle/2 per-host) and no tracing/metrics.

**Impact Assessment.** Silent under-provisioning (platform-lib Redis at 10 conns will queue under load), config-default footguns, and untraced JWKS/config fetches.

**Implementation Roadmap.** `PoolSize: envIntOr("REDIS_POOL_SIZE", 200)` in platform-lib; raise gateway default to 200; delete/align the `MaxConns: 50` fallbacks to 500; point notifier/watcher/JWKS clients at `platformhttp.GetHTTPClient()` with their existing timeouts (set `client.Timeout` after checkout, restore on `Put` — or add `GetHTTPClientWithTimeout(d)`).

---

### P-7 · MultiLevelCache not adopted where read-through caching would help — **MEDIUM**

**Technical Rationale.** `NewMultiLevelCache` is used in admin, catalog, gateway, identity, platform-lib. Auth, commerce, engagement, notification, tenant have **no** ML cache (commerce has its own internal cache package). Some of these genuinely don't need it (notification is write-mostly), but tenant-by-slug/domain lookups, commerce pricing/catalog reads, and auth JWKS/config reads are cacheable and currently hit DB/Redis directly.

**Impact Assessment.** Avoidable DB/Redis round-trips on hot reads; inconsistent invalidation semantics (each service hand-rolls keys/TTLs or none).

**Implementation Roadmap.** Audit each service's top-3 read endpoints; where a read-through pattern exists, wrap with ML cache + startup warming (pattern already in catalog: `warmCatalogCache`). Priority order: tenant (tenant resolution on every request at gateway-adjacent paths), commerce pricing, auth JWKS (platform-level cache in `jwks.go` instead).

---

## 2. Security Hardening

### S-1 · User `Authorization` forwarded verbatim to downstream services in proxy handlers — **HIGH**

**Technical Rationale.** Settlement/export proxies copy the caller's bearer token downstream:
- `services/catalog/internal/handler/internal_handler.go:98-100,121-123` — `Authorization: <user token>` → commerce settlement endpoints
- `services/admin/internal/handler/operations/operations_handler.go:117ff` — same pattern (5 callsites)
- `services/commerce/internal/handler/order/extra.go:710-713` — forwards token to admin export, and builds the URL by concatenating an **unescaped** `customerId` path param into the query string.

This is a confused-deputy risk: downstream services authenticate the *end user* for what are system-to-system operations, so a stolen user token gains settlement/export privileges, and token audiences aren't separated. The unescaped `customer_id` concatenation also allows query-smuggling (`&`/`#` in a crafted ID).

**Impact Assessment.** Privilege boundary erosion between user-facing and internal APIs; token leakage to additional services increases blast radius of any single compromise.

**Implementation Roadmap.**
```go
// Use a dedicated service identity, not the caller's token:
req.Header.Set("Authorization", "Bearer "+serviceToken) // from secrets manager, scoped audience
req.Header.Set("X-Request-ID", logger.GetCorrelationID(ctx))
// Escape user-supplied params:
u.RawQuery = url.Values{"customer_id": {c.Params("customerId")}}.Encode()
```
Downstream settlement/export endpoints should require the service audience claim (`aud=commerce-internal`) and reject end-user tokens.

---

### S-2 · Dynamic SQL fragments: safe today, fragile by construction — **MEDIUM**

**Technical Rationale.** Two patterns deserve hardening even though no live injection was confirmed:
1. `services/catalog/internal/repository/review_repository.go:222,245` — `column` interpolated via `fmt.Sprintf("... WHERE %s = $1", column)`. Callers pass constants (`"menu_item_id"`, `"order_id"`), so it's safe **today**, but the function signature accepts any string.
2. Admin repositories (`gdpr_`, `audit_`, `api_key_`, …) build `whereClause` strings — inspection shows placeholders (`$%d`) with bound args (safe pattern), but the clause is assembled by many hands with no single audited builder.
3. `services/auth/internal/infrastructure/database/postgres.go:48` — `CREATE DATABASE %s` with a validated name (char-allowlist present, good) but unquoted identifier; a digit-leading name would fail or behave unexpectedly.

**Impact Assessment.** Low immediate exploitability; high regression risk — the next engineer to add a caller with user-controlled column/filter values turns these into live SQL injection. This is precisely how the migrate.go issue (already fixed with `validateTableName`+`quoteIdentifier`) happened.

**Implementation Roadmap.**
```go
// review repo: allowlist switch, never interpolate free-form identifiers
var col string
switch column {
case "menu_item_id": col = "menu_item_id"
case "order_id":     col = "order_id"
default: return nil, 0, fmt.Errorf("unsupported review column")
}
// const query with col from the closed set only.
// CREATE DATABASE: fmt.Sprintf("CREATE DATABASE %s", quoteIdentifier(name)) — reuse migrate's helper (export it).
```
For admin `whereClause` builders: introduce one reviewed `buildWhere(filters []filter) (string, []any)` helper in `platform/repository` and migrate the ~15 call sites; add a CI grep gate rejecting `Sprintf` with `%s` inside SQL strings outside an allowlist file.

---

### S-3 · CSRF + sanitization coverage gaps (tenant, notification, commerce) — **MEDIUM**

**Technical Rationale.** `CSRFMiddleware` is wired only in the gateway. Tenant and notification mains have no CSRF, no body sanitization, and (tenant) no security headers. Commerce relies on its private `InputValidation()` middleware instead of the Bluemonday `SanitizeRequestBody` used everywhere else. Defense that depends on "clients only call via gateway" fails the moment a service is exposed directly (new ingress, DNS mistake, SSRF chain — see S-1).

**Impact Assessment.** Cookie-authenticated direct-to-service calls are CSRF-able; stored-XSS payloads can be planted via tenant/notification fields that lack Bluemonday stripping; inconsistent header hardening (tenant has no security headers at all).

**Implementation Roadmap.** Apply the shared stack from P-5 with `CSRFMiddleware` + `SanitizeRequestBody(UGCPolicy)` (restrict keys on auth-adjacent services so passwords are never mutated — pattern already used in auth main) to tenant/notification; in commerce, keep `InputValidation` for schema checks and *add* sanitization for free-text fields (names, notes, addresses).

---

### S-4 · 867× `fiber.Map{"error": err.Error()}` — internal error leakage at scale — **HIGH**

**Technical Rationale.** A repo-wide count finds **867** occurrences of returning raw `err.Error()` to clients (concentrated in commerce handlers/controllers, tenant, identity). These leak SQL errors, file paths, downstream URLs, and wrapped internal messages. The standardized `ErrorMiddleware` + `AppError` taxonomy exists (`platform/middleware/errors.go`, `platform/errors`) but is wired **only in the gateway**, and handlers that write `c.JSON` directly never propagate errors through it.

**Impact Assessment.** Information disclosure aids attackers (schema/table names, internal hostnames); clients can't distinguish retryable from permanent failures; on-call gets unstructured errors. This is both a security and observability defect.

**Implementation Roadmap.**
```go
// Per-service codemod: replace
return c.Status(400).JSON(fiber.Map{"error": err.Error()})
// with
return c.Status(perrors.HTTPStatus(err)).JSON(fiber.Map{
    "error": perrors.CodeOf(err), "message": perrors.SafeMessage(err), "retryable": perrors.Retryable(err)})
// and log the raw error server-side: slog.Error("request failed", "err", err, ...)
```
Prioritize commerce (largest count) and tenant; add a lint rule (`errcheck`-style custom grep in CI) banning `"error": err.Error()` outside tests. Keep `ErrorMiddleware` as the safety net for propagated errors.

---

### S-5 · JWT token binding is validated but never issued — **MEDIUM**

**Technical Rationale.** `platform/auth/middleware.go:71-84` now validates binding by default and can require it (`JWT_BINDING_REQUIRED=true`). However, **no issuer sets `Metadata["binding"]`** — `CreateBinding` is called only in the validator (grep: platform/auth + middleware only). Tokens therefore carry no binding, the check is dormant, and flipping `JWT_BINDING_REQUIRED=true` would reject 100% of tokens (self-inflicted outage).

**Impact Assessment.** A security control that exists on paper only; false sense of coverage. If issued without care, binding on IP+UA will also break legit mobile users (IP changes mid-session) — the fingerprint component helps only if clients send `X-Device-Fingerprint`.

**Implementation Roadmap.** Decide explicitly: (a) issue binding at identity login (`claims.Metadata["binding"] = auth.GenerateBindingHash(auth.CreateBinding(getHeader(c,"X-Device-Fingerprint"), c.IP(), ua))`), bind to fingerprint only (not IP) for mobile, then enable REQUIRED per-route for sensitive ops (password change, payout settings); or (b) remove the dormant validation to avoid accidental lockout. Add a startup warning when `JWT_BINDING_REQUIRED=true` but issuance is disabled.

---

### S-6 · Verified secure (no action) — **INFO**

No `InsecureSkipVerify` and no `admin123` remain in non-test code (grep-verified). TLS minimum is TLS 1.2 in `platform/http` and gateway transports. `platform/migrate` table names are validated + quoted. Auth request structs carry `binding:` tags enforced by `platform/validation.ValidateStruct`. These are correctly implemented — listed here so they are not re-audited as findings. Residual: keep the CI grep gates from `IMPLEMENTATION_PLAN_100K_TPS.md` §Phase 8 permanently enabled, since S-2/S-3 regressions are one-line edits away.

---

## 3. Enhanced Logging & Observability

### O-1 · Error responses are unstructured outside the gateway — **HIGH** (see also S-4)

**Technical Rationale.** `platform/errors.AppError{Code, Message, Status, Retryable}` + `ErrorMiddleware` (gateway only) vs 867 ad-hoc `err.Error()` returns elsewhere. There is no uniform `request_id` in error bodies, no retryable flag, and internal causes are sent to clients while the *useful* context (endpoint, tenant, downstream) is often not logged.

**Impact Assessment.** Clients implement retry storms against permanent errors; dashboards can't slice errors by code; incident triage requires reading raw SQL errors.

**Implementation Roadmap.** As in S-4, plus: wire `ErrorMiddleware()` into identity/catalog/admin mains (it only acts on propagated errors, so it's safe alongside existing handlers), and emit one structured log per 5xx: `slog.Error("request_failed", "code",…, "endpoint",…, "tenant_id",…, "request_id",…)`.

---

### O-2 · SLO/SLI instrumentation exists but is barely wired — **MEDIUM**

**Technical Rationale.** `platform/metrics.SLOMiddleware` and `MetricsMiddleware` (duration histogram + queue gauge) exist; usage: gateway has a bespoke tracker (`gateway/cmd/api/main.go:155`), catalog+identity have `MetricsMiddleware`, **nobody uses `SLOMiddleware`**, and admin/engagement/platform-lib/notification/tenant have only the Prometheus scrape endpoint (`FiberMetricsHandler`) with whatever default Fiber metrics exist. Commerce has its own `HTTPMetricsMiddleware` — a fourth variant.

**Impact Assessment.** No error-budget alerting outside the gateway; per-endpoint latency SLOs cannot be computed for most services; autoscaling has no queue-depth signal except catalog/identity.

**Implementation Roadmap.** Wire `SLOMiddleware` (one tracker per service, target 0.999) + `MetricsMiddleware` into admin, engagement, platform-lib, notification, tenant mains (via the shared stack in P-5); expose tracker snapshot on the existing `/metrics` handler or a `/health/slo` debug endpoint guarded by auth; alert on burn-rate (tracker already computes error budget in `slo.go:77-136` — add a Prometheus gauge `slo_error_budget_remaining`).

---

### O-3 · Audit trail covers 3 events in 1 service — **MEDIUM**

**Technical Rationale.** `platform/audit` is well-designed (JSON slog, secret redaction — verified in `audit_test.go`), but the only call sites are auth-service `user_register`, `user_login`, `user_login_failed` (`services/auth/internal/handler/http/auth_handler.go:104,140,143`). Identity — the service that owns password changes, MFA enrolment, role/permission grants, and account deletion — emits no audit events from its handlers. Admin actions (the highest-privilege surface) emit none either. Audit output goes to stdout mixed with app logs (no dedicated stream/retention/WORM sink).

**Impact Assessment.** SOC2/PCI-DSS audit completeness gaps precisely where auditors look first (privilege changes, admin ops); forensic reconstruction of account-takeover or insider misuse is impossible; log-stream mixing risks accidental rotation loss.

**Implementation Roadmap.**
```go
// platform/audit: dedicated handler (file/SIEM) via env AUDIT_LOG_PATH; keep stdout fallback.
// identity handlers: password_changed, mfa_enabled/disabled, role_assigned, account_deleted
// admin handlers: admin_action {actor, target, action, before/after hashes}
// details: never include secrets (already redacted); include tenant_id via logger context.
```
Also fix context propagation: audit currently reads `logger.GetCorrelationID(ctx)` — handlers must pass the Fiber user-context (they do via `c.Context()`), verify identity/admin callers do the same.

---

### O-4 · Correlation/trace propagation gaps on non-factory HTTP paths — **MEDIUM**

**Technical Rationale.** The factory's `tracingRoundTripper` correctly injects trace context + `X-Request-ID` (`platform/client/httpclient.go:146-148`), and `CorrelationMiddleware` is present in most mains. But the `http.DefaultClient` proxy paths (P-1) set only `Authorization` — no propagator injection — and several bespoke clients (`platform/notifier`, `platform/config/watcher`, JWKS) have no tracing transport at all. Additionally, request-scoped code uses `context.Background()` in places (`services/admin/internal/handler/auth/auth_handler.go:108`, catalog cache invalidation at `catalog_service.go:227-236`, engagement live relay) — severing cancellation and trace parentage.

**Impact Assessment.** Broken traces exactly on the settlement/export/admin paths you'd debug during incidents; background contexts defeat timeouts and make span trees misleading.

**Implementation Roadmap.** Route every outbound call through `platform/client` factory or `GetHTTPClient()`+propagator; replace handler `context.Background()` with `c.Context()` (cache invalidation may keep `WithoutCancel` explicitly with a comment — intent, not accident); add a CI grep gate for `context.Background()` in `*/internal/handler/*`.

---

### O-5 · Unbounded response buffering and swallowed read errors — **LOW**

**Technical Rationale.** Multiple proxy/handler sites do `body, _ := io.ReadAll(resp.Body)` (commerce extra, catalog/admin settlement proxies, notification push token fetch at `push.go:180,230,307`) — errors discarded, size unbounded. Contrast with the correct pattern already present in engagement AI clients and identity client (`io.LimitReader(resp.Body, 1<<20)` with error checks).

**Impact Assessment.** Silent truncation/corruption on read errors; memory risk (see P-1/P-4); debugging downstream failures becomes guesswork.

**Implementation Roadmap.** Standardize on `io.ReadAll(io.LimitReader(resp.Body, limit))` + error return (500 with `AppError` INTERNAL, logged with cause) at every site found above; add a shared `platform/http.ReadBounded(resp, max)` helper so the pattern has one home.

---

### O-6 · Verified strengths (no action) — **INFO**

Correlation middleware (request/trace IDs) in 8/10 services; Fiber tracing in 8/10 (tenant HTTP layer is the exception — gRPC interceptors only); `/metrics` scraped in 8/10 services (tenant missing); gateway coalescing is correctly keyed on auth/tenant headers and clones responses per caller (`request_coalescer.go:34-66`); audit redaction is tested. Commerce's private stack (`server.go`) is actually mature (request-size limit, timeout middleware, trace propagation, redis-backed rate limiter) — the gap is divergence, not absence; fold it into the shared stack rather than duplicating further.

---

## Appendix A — Coverage matrix (current state)

| Capability | gateway | catalog | identity | admin | auth | engagement | platform-lib | commerce | notification | tenant |
|---|:-:|:-:|:-:|:-:|:-:|:-:|:-:|:-:|:-:|:-:|
| Correlation ID | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ❌ |
| Fiber tracing | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ~own | ✅ | ❌ |
| Security headers | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ own | ✅ | ❌ |
| Distributed rate limit | ✅ | ✅ | ✅ | ✅ | ❌ limiter-only | ✅ | ✅ | ~own redis | ❌ | ❌ |
| Bluemonday sanitize | ✅ | ✅ | ✅ | ✅ | ✅(keys) | ✅ | ✅ | ❌ own validation | ❌ | ❌ |
| CSRF | ✅ | ❌ | ❌ | ❌ | ❌ | ❌ | ❌ | ❌ | ❌ | ❌ |
| MetricsMiddleware (duration/queue) | ~SLO custom | ✅ | ✅ | ❌ | ❌ | ❌ | ❌ | ~own metrics | ❌ | ❌ |
| ErrorMiddleware (structured) | ✅ | ❌ | ❌ | ❌ | ❌ | ❌ | ❌ | ❌ | ❌ | ❌ |
| /metrics endpoint | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ❌ |
| MultiLevelCache | ✅ | ✅ | ✅ | ✅ | ❌ | ❌ | ✅ | ❌ own cache | ❌ | ❌ |
| Audit events | ❌ | ❌ | ❌ | ❌ | ✅ 3 events | ❌ | ❌ | ❌ | ❌ | ❌ |

## Appendix B — Suggested sequencing

1. **Week 1:** P-1 (proxy timeouts/bounds + service tokens, S-1) · P-2 (BatchMenuItems) · S-4/O-1 codemod for commerce+tenant error leakage.
2. **Week 2:** P-5 shared middleware stack → tenant, notification, admin, engagement, platform-lib; O-2 SLO wiring.
3. **Week 3:** P-3 replica routing consolidation (delete duplicate datasource); P-4 coalescer/hedge bounds; S-5 token-binding issuance decision.
4. **Week 4:** O-3 audit expansion (identity + admin) with dedicated sink; S-2 SQL-builder hardening; P-6/P-7 pool/cache leftovers.
5. **Gate:** re-run full build/vet/test per module + the grep gates from `IMPLEMENTATION_PLAN_100K_TPS.md` §Phase 8 in CI on every PR.

*End of report.*

---

## Remediation Status — 2026-12-14 (post-audit implementation)

| Finding | Status | Evidence |
|---|---|---|
| P-1 bounded/timed proxies | ✅ Done | `platform/http/proxy.go:DoBounded/ReadBounded` (+ tests); catalog settlement, admin operations (5 sites), commerce export, notification push token/FCM/APNS all rewired; no `http.DefaultClient` in services (testutil excluded) |
| S-1 service tokens + escaping | ✅ Done (env-preferred) | `platformhttp.ServiceAuthHeader("<SVC>_SERVICE_TOKEN", fallback)` on all proxy sites; commerce export uses `url.Values.Encode()` |
| P-2 BatchMenuItems N+1 | ✅ Done | Single `GetMenuItemsByIDs` batch query, order preserved |
| P-3 replica routing | ✅ Partial→Done for hot paths | Catalog `Pool.PoolForContext` + `WithReplicaPool`; restaurant/menu/review read queries route via context; duplicate `platform/database.MultiPoolDataSource` removed (canonical impl remains in `platform/datasource`) |
| P-4 coalescer/hedge bounds | ✅ Done | Leader detached via `context.WithoutCancel` + 10s timeout; 8 MiB cap (`ErrCoalescedTooLarge`); gateway hedge capped at 4 MiB |
| P-5/O-2 middleware+SLO | ✅ Done | Tenant & notification gained correlation/security/tracing/limiter/sanitize/CSRF/metrics/ErrorMiddleware (+ /metrics on tenant); Metrics+SLO wired in admin/engagement/platform-lib; SLO added to catalog/identity. Commerce keeps its mature private stack (documented divergence) |
| P-6 pools leftover | ✅ Done | platform-lib Redis env 200; gateway Redis default 200; fallback DB configs 500/100; notifier/watcher/JWKS on shared transport |
| P-7 ML cache | ✅ Verified | ML cache already in admin/catalog/gateway/identity/platform-lib; remaining services have no read-through pattern warranting it (tenant/commerce use own redis/cache infra) — no dead-code cache added |
| S-2 SQL fragments | ✅ Done | Review column allowlist switch; `CREATE DATABASE` identifier quoted; admin whereClause builders left as-is (parameterized $n pattern verified safe) |
| S-3 CSRF/sanitize gaps | ✅ Done | CSRF + sanitize added to tenant & notification (gateway already had both); commerce retains own InputValidation (documented) |
| S-4/O-1 error leakage | ✅ Done for tenant/identity/commerce | `pmiddleware.RespondError` helper; tenant `handleError` safe messages; 383 sites codemodded (tenant 7, identity 103, commerce 280). ~469 sites remain in other services (gateway/catalog/admin/auth/engagement/notification/platform-lib handlers) — tracked as follow-up, ErrorMiddleware wired in identity/catalog/admin/gateway as safety net |
| S-5 token binding issuance | ✅ Done | Identity issues `metadata.binding` when `X-Device-Fingerprint` present (login/refresh/MFA/customer-refresh); validator accepts full or fingerprint-only binding (`ValidateBindingAny` + test); startup warning when `JWT_BINDING_REQUIRED=true` |
| O-3 audit expansion | ✅ Done | `AUDIT_LOG_PATH` dedicated sink option in `platform/audit`; identity emits login/register/password/MFA/reset/account-delete events; admin emits create/update/delete-user events. Auth service events unchanged |
| O-4 correlation gaps | ✅ Done | Proxy paths now go through `DoBounded` (trace + X-Request-ID injection); factory clients already propagated |
| O-5 unbounded reads | ✅ Done | All identified sites use `ReadBounded`/`LimitReader` with error propagation |

**Final validation (2026-12-14):** all 12 modules `go build` OK, `go vet` OK, `go test` OK (0 failures). Grep gates: `admin123` NONE, `InsecureSkipVerify` NONE, `http.DefaultClient` NONE in services/platform prod code (testutil only), `NewCacheAside` NONE in services.

---

## Live Curl Verification — 2026-12-14 (post-remediation)

**Method:** rebuilt all 9 service binaries from final code; ran `scripts/e2e_run_all.sh` (full stack: identity, catalog, commerce, engagement, admin, notification, tenant, auth, gateway + Postgres/Redis/Kafka) and a custom edge-probe suite (`/tmp/edge_probes.py`, real `curl` subprocess calls, realistic payloads).

**Results:**
- E2E harness: **412/412 passed**; endpoint sweep: **445 probed, 0 server errors** (5xx).
- Edge probes: **23/23 passed** — register validation (short password → 400 structured), fingerprint binding (same → 200, different/absent → 401 `TOKEN_BINDING_MISMATCH`), tenant `/metrics` + security/correlation headers, tenant XSS-name sanitization (`<script>` stripped, stored as `EdgeTenant`), `BatchMenuItems` (3/3 items, invalid ID tolerated), review XSS sanitization, gateway CSRF (cookie-only POST → 403), oversized body (6 MiB → 413), unauthenticated DELETE → 401, commerce error body free of SQLSTATE/internal leaks, admin + catalog settlement proxies → **200** (bounded pooled client + forwarded fingerprint + service-token preference), `/metrics` on identity/catalog 200 with `http_server_request_duration_seconds` series present.

**Bugs found & fixed during live testing:**
1. Binding mismatch returned **500** (`denied,err` conflation in `platform/auth/middleware.go`) → refactored to `(denied, bindingFailed, err)`; mismatch/required now correctly **401** in all three callers (unit tests pass).
2. Identity `Login/Register` minted tokens internally bypassing handler-level binding → binding hash now carried via context (`service.WithBindingHash`) into `generateAccessToken`.
3. Full (fingerprint+IP+UA) binding broke across services → issuance switched to fingerprint-only; validator accepts full or fingerprint-only (`ValidateBindingAny`).
4. Settlement proxies didn't forward `X-Device-Fingerprint` → downstream commerce binding failed → header now forwarded at all proxy callsites (verified 200 end-to-end).
5. Gateway account lockout keyed by shared IP locked out legit logins after sweep fuzzing → key scoped to `email+IP` from login body (also removes spoofable `X-User-ID` trust).
6. Commerce `TracedHTTPClient` nil-client fell back to process-wide default client → now shared-transport client.

**Final validation:** all 12 modules `go build` OK, `go vet` OK, `go test` OK (0 failures), re-run after the fixes above.

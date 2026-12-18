# Commerce Middleware — Divergence Matrix (intentional, documented)

Commerce (`services/commerce`) keeps a private middleware stack in
`internal/server/server.go` + `internal/middleware/` (security.middleware.go,
trace.middleware.go, request_id.middleware.go). It is **not** a duplicate of
the platform stack — dead code was removed (10 unused files + `TracedHTTPClient`),
and the live pieces below are commerce-specific. Unifying further would lose
features; instead the shared pieces are used where they exist:

| Concern | Commerce (live) | Platform equivalent | Decision |
|---|---|---|---|
| Correlation/tracing | `TracePropagationMiddleware` (W3C extract) + platform `CorrelationMiddleware` + `ErrorMiddleware` | `obstracing.FiberTracingMiddleware` | Keep trace-propagation (complements platform tracing); platform correlation already wired |
| Security headers | `middleware.SecurityHeaders(cfg)` (configurable CSP/HSTS) | `security.SecurityHeadersMiddleware()` (fixed policy) | Keep commerce cfg (per-service CSP); headers equivalent |
| CORS | `middleware.HardenedCORS` (origin reflection) | Fiber cors elsewhere | Keep (stricter than platform default) |
| Rate limiting | `middleware.NewRateLimiter` (per-endpoint IP+key, Redis Lua) | platform distributed limiter (single limit) | Keep per-endpoint limits; both Redis-backed, fail-open |
| Input validation | `middleware.InputValidation` (WAF patterns) + platform `SanitizeRequestBody` (key-restricted Bluemonday) | `pmiddleware.SanitizeRequestBody` | Both wired (WAF reject + sanitize) |
| Metrics | `metrics.HTTPMetricsMiddleware` (own registry) | `platformmetrics.MetricsMiddleware` (default registry, global names) | Keep own — avoids duplicate-registration conflicts (`http_request_duration_seconds` vs `http_server_request_duration_seconds` divergence noted in audit) |
| Timeout | `timeoutMiddleware(25s)` | per-service fiber config elsewhere | Keep |

Rule for future changes: new commerce middleware must justify why the platform
equivalent cannot be used; deletions of unused private middleware are welcome
(anything with zero non-test callers should be removed, as done in this pass).

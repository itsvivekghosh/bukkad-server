# Bhukkad E2E Test Suite (POM-based)

Go end-to-end tests for the Bhukkad platform, built on a **Page Object Model**:
each microservice has one page object (`pages/*.go`) that owns its routes and
payloads; tests and journeys never hand-build URLs.

See [AUDIT.md](AUDIT.md) for the gap analysis that produced this structure.

## Layout

| Package | Responsibility |
|---|---|
| `framework` | Fluent HTTP client: correlation IDs, request logging, timeouts |
| `pages` | POM per service: identity, catalog, commerce, engagement, admin, tenant, notification, gateway |
| `assertions` | Context-rich fluent assertions (status, body, JSON, latency) with detailed failures |
| `fixtures` | Wire-format payload builders + attack corpora (SQLi, XSS, traversal, XXE) |
| `journeys` | Multi-service business flows (register → order → pay → review → social) |
| `config` | Env-driven configuration (12-factor), no hardcoded environment values |
| `reporters` | Allure JSON + HTML reports |
| `utils` | Random data, JSON extraction, retry-with-backoff |

## Running

```bash
# Offline smoke tests — no services required (CI-safe)
make test            # GOWORK=off go test ./...

# Live E2E — requires the full Docker stack
make test-live       # BHUKKAD_E2E_LIVE=1 go test -run TestLive -v ./...

make vet             # static checks
make build           # compile check
```

Live tests are opt-in (`BHUKKAD_E2E_LIVE=1`) so `go test ./...` stays green in
environments without Postgres/Redis/Kafka.

## Writing a test

```go
client := framework.NewHTTPClient(cfg.GatewayURL, cfg.DefaultTimeout)
commerce := pages.NewCommercePage(client)

resp := commerce.CreateOrder(ctx, token, fixtures.OrderBody(restID, addrID, itemID, 1, 299.0))
commerce.Assert(t, resp, "POST", "/api/v1/orders").
    IsSuccess().StatusCode(201).BodyContains("id").
    DurationLessThan(2*time.Second)
```

Rules (enforced by review, detailed in AUDIT.md §4):
one route definition per endpoint inside its POM; intention-revealing names;
`pages.IDFrom(resp, ...)` for IDs (servers mix `id`/`ID`/`data.id`); poll with
`BasePage.WaitFor` instead of sleeping; unique emails/slugs/idempotency keys
from `fixtures.NewTestData()`.

## Companion JSON suite

`scripts/e2e_go/` is the data-driven suite (691 cases in `cases.json` + Postman
sweep). Use the JSON suite for breadth (every endpoint/edge), this POM suite
for typed, journey-level, security/performance scenarios.

# Bhukkad Backend — 4XX/5XX Completion Guide (Phased, with Full Endpoint Coverage)

Goal: every one of the 563 Postman requests returns a *correct* status — no 5XX, no unintended 4XX,
no non-SSE hangs — leaving only legitimate negative/edge 4xx (bad auth, validation, not-found,
conflict, method-not-allowed, rate-limit) and expected streaming (SSE) behavior.

This document is the implementation + verification playbook. It is organized as:
1. Current measured status
2. Architecture / runtime reference (ports, env, data)
3. Error taxonomy — each 4XX/5XX class: cause → detection → fix steps
4. Completion phases (what is done → what remains → steps per phase)
5. Full endpoint inventory (appendix, generated from the live suite)
6. Fixes applied in this pass (files)
7. Test runner, pass criteria, and known issues

---

## 1. Current measured status (suite run #15, after commerce fixes)

```
total=563  5xx=0  4xx=409  other=154
status dist: 200:144  201:2  400:140  401:17  403:45  404:198  405:2  409:6  429:1  0:8
```

- **5XX = 0** ✅ (was 5×502 upstream-500 before this pass)
- 200/201 (success/happy paths): 146
- 400 (140): overwhelmingly legitimate validation negatives (bad qty, missing fields, invalid ids,
  malformed JSON, zero/negative amounts, non-existent menu item on cart-add, etc.)
- 401 (17): legitimate unauthenticated / bad-token / wrong-role negatives
- 403 (45): mostly customer-token-on-admin negatives; a subset may be token-assignment (see §7)
- 404 (198): split into (a) genuinely unimplemented endpoints, (b) path mismatches (route exists on
  another service/path), (c) legitimate not-found negatives (999999/-1/0/nonexistent)
- 405 (2): `/orders/customer/create-batch` (no route) and `POST /reviews/menu-items` (catalog has
  GET only) — both are genuine missing-route negatives unless aliases are added
- 429 (1): `/identity/customers/1` — rate limit on the identity customers prefix
- 0 (8): 3× SSE streams (expected hold-open → client timeout) + 3 non-SSE requests that need
  investigation (`PUT /customers/profile`, `PUT /orders/customer/1/cancel`,
  `PUT /admin/support/tickets/1/status`) + 2 `/live/stream` hold-open

The remaining work is therefore **not 5XX hardening** — it is (a) route/path alignment, (b)
implementing the not-yet-coded endpoints, (c) seeding data so happy paths return 200, and
(d) confirming the 403/429/0 classifications are correct.

---

## 2. Runtime reference

Services / ports (gateway on 8090 fans out):
```
identity    8081      catalog     8082      commerce    8083      admin       8084
notification 8105     tenant      8086      engagement  8104      gateway     8090
auth (legacy) 8080
```
Gateway env (`/tmp/run_gateway.sh`): `IDENTITY/CATALOG/COMMERCE/ADMIN/TENANT/ENGAGEMENT/NOTIFICATION_SERVICE_URL`
→ `127.0.0.1:<port>` (notification is **8105**, not 8085), `JWKS_URL=http://127.0.0.1:8081/.well-known/jwks.json`.
Commerce env: `DATABASE_*` (host/port/user/pass/name/sslmode), `REDIS_*`, `JWT_PRIVATE_KEY`,
`PAYMENT_WEBHOOK_SECRET`, `SKIP_AUTO_MIGRATE=true`, `RATE_LIMIT_RPS=300`, `ORDER_CREATE_RATE_LIMIT=300`.
Commerce **must use the shared `bhukkad` Postgres DB** (the `commerce` database lacks `menu_items`,
`order_invoices.currency`, `order_etas.restaurant_id`).
Data: Postgres `localhost:5432` user/db `bhukkad/bhukkad`; Redis `localhost:6379`.
Binaries: `.build-binaries/<service>` (build with `go build -o .build-binaries/<svc> ./services/<svc>/cmd/server`).
JWT signing key: `/tmp/jwt_private_pkcs1_fixed.pem` (PKCS#1; PKCS#8 is rejected by Go RSA parse).
Test user: `newuser2@example.com` / `TestPass123!`.

Gateway routing model: `services/gateway/internal/routes/routes.go` → `DefaultRouteConfigs()` →
`RouteTable.LoadConfigs` → longest-prefix-first `Match` → reverse proxy (with regex rewrites).
A route is `PathPrefix` + optional `RegexRewrite`/`RewritePath`. Most prefixes forward unchanged
(`StripPrefix:false`, no rewrite) to the service's `/api/v1/...` namespace.

---

## 3. Error taxonomy — each 4XX/5XX class: cause → detection → fix steps

### 5XX (server errors) — target: ZERO
| Class | Typical cause | Detection | Fix steps |
|---|---|---|---|
| 502/504 via gateway | upstream returned 5xx / timeout | gateway log `UPSTREAM_ERROR upstream_status=` | 1) reproduce direct on the service port 2) read service log `ERROR request failed ... error="..."` 3) fix the root (SQL/route/panic) 4) rebuild+restart that service 5) re-run suite |
| 500 direct | handler panic / SQL error / scan mismatch | service log `request failed ... error="SQLSTATE ..."` or `cannot scan NULL into ...` | 1) read the exact PG error (column does not exist / null not-null / encode plan) 2) fix query or scan 3) rebuild+restart 4) re-run |
| 503 | circuit breaker open / upstream down | gateway `circuit_open` or connect refused | 1) confirm upstream health 2) check circuit breaker state `/api/v1/gateway/services` 3) wait/reset or fix upstream |

**Fixed this pass (5XX → 0):**
- `POST /api/v1/orders` was **404** (not 5xx) — see Phase 1.
- `GET /orders/1/invoice`, `/invoice/pdf`, `GET /payments/orders/1`, `GET /delivery-truth/orders/1/eta`
  were 500/502 → fixed by DB switch + invoice scan/COALESCE/create-column fixes (§6). Now 200/404-by-design.

### 400 Bad Request — target: only real validation negatives
Causes: missing required field, invalid type (string→int), qty outside 1–1000, zero/negative amount,
invalid uuid, malformed JSON, non-existent menu item (cart-add), not-cancellable state is 409 not 400.
Steps: confirm the request is genuinely invalid (compare to the collection's negative intent). If it is a
happy-path request returning 400, the bug is in validation/route (e.g. wrong field name, trailing slash,
or body not parsed). Fix the handler/validation, rebuild+restart, re-run.

### 401 Unauthorized — target: only unauthenticated/bad-token negatives
Cause: no/invalid/expired JWT, or wrong audience/issuer. Steps: verify the token used (collection may
reuse a customer token where admin is expected → that is a 403, not 401). Ensure `/auth/login`,
`/auth/refresh-token`, `/auth/register` work (login fixed to 200). Do not "fix" by weakening auth.

### 403 Forbidden — target: only role/scope negatives
Cause: valid token but insufficient role (e.g. customer token on `/admin/*`). Steps: for each 403 decide
if the test *intends* a customer-on-admin negative (accept) or uses a wrong token (fix the token/scope).
The 45 admin 403s are largely intended negatives; confirm the handful that use an admin token.

### 404 Not Found — target: only genuinely-not-found resources + explicitly-unimplemented routes
Two distinct causes — do not conflate:
1. **Legit not-found**: `/orders/999999`, `/orders/-1`, `/orders/0`, `/customers/999999`,
   non-existent menu item, delivered-order cancel (409 not 404), etc. → accept.
2. **Path mismatch**: the route exists on a service under a different prefix/path (e.g.
   `/customers/wallet/balance` vs commerce `/wallets/balance`; `/coupons/active` not routed;
   `/orders/restaurant/:id/*` vs the registered restaurant routes). → add a gateway alias
   (longest-prefix) or a service route, then re-run. See Phase 3.
3. **Genuinely unimplemented**: no route/handler/schema anywhere (inventory, pricing, chat, fraud/cases,
   consents, compliance, gdpr, churn, sessions, encryption-key, api-keys, settlements, group-orders,
   dunning, commissions, experiments, audit-logs, circuit-breakers, stream, rooms, messages, track,
   update-location, alerts, support, tickets, rider/kitchen/order broadcast, delivery shifts/
   serviceability/surge/proofs, by-domain/by-slug, platform, gateway/health, plans, membership-plans/
   status/subscribe, coupons/active+validate, cart/clear+restaurant, orders/number, identity/customers,
   catalog/menu-items/:id, menu/items/:id, home/membership-plans, etc.). → Phase 4 (schema+handler+service).

Steps for a 404: 1) check the service directly on its port (bypass gateway) 2) if direct returns 404 but
gateway returns 404 too and the route should exist → it is unimplemented (Phase 4) or a path mismatch
(Phase 3) 3) grep the service for the route/handler 4) implement or alias 5) re-run.

### 405 Method Not Allowed — target: only real method negatives
Cause: path exists with other methods only (`POST /orders/customer/create-batch` no route;
`POST /reviews/menu-items` catalog is GET-only). Steps: if the API contract requires the method,
add the route/handler (Phase 4); otherwise accept as a negative.

### 409 Conflict — target: only state/idempotency negatives
Cause: duplicate cart line (`uq_cart_item_unique`), duplicate email, cancel a non-cancellable
(delivered/cancelled) order, duplicate invoice (unique `order_invoices_order_id_key`). Steps: accept
as negatives; ensure idempotent create returns 200/201 on replay with the same key where required.

### 429 Too Many Requests — target: only genuine rate limits
Cause: per-route/per-IP rate limit (e.g. identity `/api/v1/customers` prefix, or commerce orders group).
Steps: confirm the limit is intentional; for test suites that hammer a prefix, raise the limit or
exclude the endpoint from the strict bucket (commerce `ORDER_CREATE_RATE_LIMIT`, gateway `RLRequests`).
The single 429 here is `/identity/customers/1` (identity customers prefix limit).

### 0 (connection/timeout) — target: 0 for non-SSE
Causes: SSE/stream hold-open (expected — the client waits for events), or a downstream hang/timeout.
Steps: SSE endpoints (`/orders/stream/*`, `/live/stream/*`, `/live/order/*/status`) are expected to
block; the runner should treat them as streaming (or the test should use a short timeout and accept
any 200-then-stream). Non-SSE 0s (`PUT /customers/profile`, `PUT /orders/customer/1/cancel`,
`PUT /admin/support/tickets/1/status`) → reproduce direct; if upstream hangs, fix the handler/pool and
re-run; if flaky, re-run once before flagging.

---

## 4. Completion phases

### Phase 0 — Baseline & infrastructure (DONE)
- Start all services natively (Docker daemon is flaky; prefer native binaries).
- Commerce on shared `bhukkad` DB; `SKIP_AUTO_MIGRATE=true`; `PAYMENT_WEBHOOK_SECRET` set.
- Gateway env fixed (notification → 8105). Health checks enabled (`/api/v1/gateway/services`).
- Circuit breaker tuned, rate limits raised (`RATE_LIMIT_RPS=300`, `ORDER_CREATE_RATE_LIMIT=300`).
- Test user seeded; cart cleared of stale items before E2E.

### Phase 1 — Routing & double-prefix fixes (DONE)
- **Commerce double-prefix bug**: `server.go` passed `ordersGroup` (`/api/v1/orders`) to
  `orderHandler.RegisterRoutes`, which re-grouped `/orders` → `/api/v1/orders/orders`, so
  `POST /api/v1/orders` never matched (404). Fix: register `orderHandler` on `api` (`/api/v1`); removed
  the now-unused nested ordersGroup/rate-limit/bulkhead block (the 10/min limiter was also the source
  of 429 risk; gateway + commerce global limits cover it). Rebuilt `.build-binaries/commerce`.
  Result: `POST /api/v1/orders` → 400 (validation) instead of 404; happy path create works.

### Phase 2 — Data/DB alignment (DONE for invoice; dunning pending)
- Commerce switched to `bhukkad` DB (fixes `menu_items` missing → cart/add 404, and missing
  `order_invoices.currency`/`order_etas.restaurant_id` → invoice/eta 500). `delivery/cities` now 200.
- **Invoice GET scan mismatch**: `GetOrderInvoice` scanned 21 dests for a 24-column SELECT →
  added `&i.Currency, &i.CustomerID, &i.RestaurantID`; made `pdf_storage_key` NULL-safe via
  `COALESCE(pdf_storage_key,'')`. Fixed 500 → 200.
- **Invoice create missing not-null columns**: `CreateOrderInvoice` INSERT omitted
  `order_number/currency/customer_id/restaurant_id` (not-null) → added them + values; service
  `GenerateInvoice` now sets `InvoiceNumber` when empty → POST generate 201, GET 200.
- Seeded `order_invoices` for order 1 (via the API generate, not a manual NULL row) so GET/pdf → 200.
- **Dunning (pending)**: background job logs `column "payment_id" does not exist` on `payments`
  despite ALTER — locate the dunning query, align column, verify no error in logs.

### Phase 3 — Path mismatches → gateway aliases / service routes (REMAINING ~40)
For each 404 whose route exists on another service/path, add a gateway route with a
`RegexRewrite` (longest prefix wins) or add the missing service route. Examples:
- `/api/v1/customers/wallet/*` → commerce `/api/v1/wallets/*` (balance/transactions/top-up/add-money)
- `/api/v1/customers/loyalty-points` → engagement `/api/v1/customers/loyalty-points` (needs `user_id`)
- `/api/v1/customers/support/tickets` → engagement `/api/v1/support/tickets`
- `/api/v1/coupons/active`, `/api/v1/coupons/validate` → add commerce routes (or alias)
- `/api/v1/cart/clear`, `/api/v1/cart/restaurant/:id` → add commerce cart routes
- `/api/v1/orders/number/:number`, `/api/v1/orders/restaurant/:id/{pending,kitchen-queue,cursor,accept,ready,assign-delivery}`,
  `/api/v1/orders/delivery/:id/{picked-up,delivered,proof}` → add/alias commerce routes
- `/api/v1/identity/customers/:id`, `/api/v1/catalog/menu-items/:id`, `/api/v1/menu/items/:id`
  → verify the service route exists; add alias if the service path differs
- `/api/v1/home/membership-plans`, `/api/v1/membership-plans`, `/membership/status`, `/membership/subscribe`,
  `/plans`, `/plans/1` → route to identity (`/home/membership-plans`, `/customers/me/account/membership/status`, etc.)
- `/api/v1/customers/profile/:uuid`, `/customers/addresses/:id/set-default`,
  `/customers/me/recommendations/for-you`, `/customers/orders/stats`, `/customers/account` (DELETE)
  → align to identity/commerce real paths
Method: add to `DefaultRouteConfigs()` (or the service router), rebuild gateway/service, restart,
re-run. Prefer alias over new handler when the upstream route already works.

### Phase 4 — Unimplemented endpoints → schema + handler + service (REMAINING ~150)
For each endpoint with no route anywhere, implement in the owning service: (1) ensure/migrate the
schema table/columns, (2) add the repository method + service method, (3) register the route
(`router.Get/Post/...`), (4) return correct 200/201/400/404 semantics. Groups:
- **Inventory**: `/inventory`, `/inventory/reserve-items`, `/inventory/release-items`,
  `/inventory/:menuItemId/reservations`, `/inventory/alerts[ /restaurants/:id]`
- **Pricing**: `/pricing`, `/pricing/rules`, `/pricing/restaurants/:id/{rules,happy-hour}`
- **Chat**: `/chat/sessions[/:id][(/messages[?page,size]|/close)]`
- **Fraud cases**: `/fraud/cases[ /high-risk]` (note `/fraud` config/health/stats already work)
- **Consents/Compliance/GDPR**: `/consents[/:id]`, `/compliance[ /consents]`, `/gdpr/requests`
- **Churn**: `/churn[ /high-risk]`
- **Sessions**: `/sessions[/:id][(/messages| /close| /stream)]`
- **Crypto/keys**: `/encryption-key`, `/api-keys[ /validate]`
- **Settlements**: `/settlements[ /run]`
- **Group orders**: `/group-orders[ /:id]`
- **Dunning/Commissions/Experiments/Audit-logs/Circuit-breakers**: respective roots
- **Delivery ops**: `/delivery/shifts`, `/serviceability`, `/surge`, `/proofs`,
  `/proof/:id`, `/track`, `/update-location`
- **Broadcasts**: `/rider/:id/broadcast`, `/kitchen/:id/broadcast`, `/order/:id/broadcast`
- **Alerts/Support/Tickets/Rooms/Messages/Stream**: `/alerts[ /stats|/:id| /assign| /history| /review]`,
  `/support[ /stats]`, `/tickets[ /:id|/status]`, `/rooms[ /:id]`, `/messages/1`,
  `/stream[ /:id]`
- **Platform/Gateway health**: `/platform`, `/gateway/health`, `/by-domain/:id`, `/by-slug/:slug`
- **Plans/Membership aliases**: `/plans[ /:id]`, `/membership-plans`, `/membership/status`, `/membership/subscribe`
- **Identity/Catalog/Menu aliases**: `/identity/customers[:/:id]`, `/catalog/menu-items/:id`,
  `/menu/items/:id`, `/home/membership-plans`, `/customers/wallet/*`, `/customers/loyalty-points`,
  `/customers/support/tickets`, `/customers/account` (DELETE), `/customers/me/recommendations/for-you`,
  `/customers/orders/stats`
- **Phone auth**: `/auth/register/phone`, `/auth/resend-phone-otp`, `/auth/verify-phone`,
  `/auth/send-phone-login-otp`, `/auth/verify-phone-login`
Each: schema → repo → service → route → test. Batch by service to keep builds/restarts cheap.

### Phase 5 — Edge cases, authz, SSE, rate-limit, idempotency (REMAINING)
- Confirm the 45 admin 403s are intended customer-token negatives; fix any that use an admin token.
- Confirm the 1 identity `/customers` 429 is intentional; adjust the bucket if the suite hammers it.
- Investigate the 3 non-SSE 0s (`PUT /customers/profile`, `PUT /orders/customer/1/cancel`,
  `PUT /admin/support/tickets/1/status`) — reproduce direct, fix hangs/flakiness.
- SSE endpoints: document that they hold open; ensure the runner treats them as streaming (or the
  tests use a short timeout). `/live/stream`, `/live/order/1/status` are hold-open → expected 0.
- Idempotency: replay of wallet top-up with the same key should return the original 200/201, not 409/400.
- Clear stale cart item (id 15) so cart/add E2E is clean.

### Phase 6 — Verification to 100%
- Re-run `scripts/run_collection.py ... -u` with `OUT=/tmp/resultsN.json`.
- Pass criteria: **5xx=0**, **0=0 for non-SSE**, and every non-negative request is 2xx/3xx or an
  accepted negative 4xx (400/401/403/404/405/409/429) that matches its intent.
- Iterate Phases 3→4→5, re-running after each service rebuild/restart.
- Final: 563/563 correct; record the final status distribution.

---

## 5. Full endpoint inventory (appendix — generated from the live suite)

The complete generated inventory (every unique method+path, observed status, label, plus the

Summary by outcome (388 unique method+path):
- OK (2xx/3xx): ~104
- Validation negatives (400): ~65
- Auth negatives (401): ~7
- Authz negatives (403): ~36 (mostly intended customer-on-admin)
- Conflict/method negatives (409/405): ~4
- 404 (unimplemented or path mismatch or legit not-found): ~198 unique-requests / ~109 unique paths
- SSE/timeout (0): ~7 (3 SSE streams + 2 live streams + 3 non-SSE to investigate)
- Rate-limit (429): 1

The 404 unique paths are the Phase 3 (alias) + Phase 4 (implement) backlog; the legit not-found
negatives (999999/-1/0/nonexistent) are accepted.

---

full backlog lists A/B) is appended at the end of this document.

---

## 6. Fixes applied in this pass (files)

| File | Change | Effect |
|---|---|---|
| `services/commerce/internal/server/server.go` | register `orderHandler.RegisterRoutes(api)` (was nested `ordersGroup` → `/api/v1/orders/orders`); removed the unused nested ordersGroup/rate-limit/bulkhead block | `POST /api/v1/orders` 404→400/validation; creates work; removes 10/min 429 source |
| `/tmp/commerce_run.sh` (runtime) | commerce `DATABASE_NAME=bhukkad` (shared), `DATABASE_SSLMODE=disable`, rate limits 300 | fixes missing `menu_items`/`order_invoices.currency`/`order_etas.restaurant_id` (cart/add, invoice, eta, delivery/cities) |
| `services/commerce/internal/repository/order/delivery_repository.go` | `GetOrderInvoice`: add `&i.Currency,&i.CustomerID,&i.RestaurantID` to scan (24↔24) and `COALESCE(pdf_storage_key,'')`; `CreateOrderInvoice`: add `order_number,currency,customer_id,restaurant_id` columns+values | invoice GET 500→200; POST generate 500→201 |
| `services/commerce/internal/service/order/order.go` | `GenerateInvoice` sets `InvoiceNumber` when empty | invoice generate returns a real invoice number |
| `/tmp/run_gateway.sh` (runtime) | `NOTIFICATION_SERVICE_URL=127.0.0.1:8105` (was 8085) | gateway→notification no longer 502 |
| Seed data | `order_invoices` row for order 1 via API generate (no NULLs) | GET/GET-pdf 200 |

Rebuild/restart commands:
```
go build -o .build-binaries/commerce ./services/commerce/cmd/server
# restart commerce (bgp) and gateway (bgp) after each change
```

---

## 7. Test runner, pass criteria, known issues

Runner:
```
cd backend-server
OUT=/tmp/resultsN.json python3 scripts/run_collection.py \
  postman/Bhukkad-API-Enhanced.postman_collection.json -u
# logs: /tmp/collection_runN.log ; summary: total/5xx/4xx/other
```
Pass criteria: `5xx=0`, non-SSE `0=0`, and every response matches intent (2xx for happy paths,
correct negative 4xx for edge cases). SSE requests are expected to block (streaming).

Known issues / follow-ups:
- **Dunning**: `payments.payment_id` column error in the background job despite ALTER — align query.
- **403 inventory alerts** may be a token-assignment issue (collection uses a customer token) — verify.
- **429** on `/identity/customers/1` — confirm intentional; adjust bucket if not.
- **Non-SSE 0s** — reproduce direct; likely flaky/timeout, re-run before fixing.
- **SSE 0s** — expected hold-open; treat as streaming in the runner.
- **Cart stale item id 15** — clear before E2E so `cart/add` happy path is clean.
- **Docker** daemon is intermittent/flaky and builds fail for some services — use native binaries.
- **~150 endpoints** are not yet implemented (Phase 4) — the bulk of remaining 404s.

---

*Status as of suite run #15: 5XX=0; remaining work is Phase 3 (path aliases), Phase 4 (implement
unimplemented endpoints), Phase 5 (edge/403/429/0 verification), and Phase 6 (re-run to 100%).*

---

# Appendix — Full Endpoint Inventory (388 unique method+path)

Generated from the live Postman suite run (`/tmp/results3.json`). `Observed` = status(es)

seen through the gateway (8090). `Label` classifies the outcome.

Legend: 2xx=success/happy; 4xx neg=accepted negative/edge; 404=see backlog; 0=SSE/timeout; 429=rate-limit.

## Backlog A — Unimplemented (no route/handler/schema; Phase 4)

```
chat/sessions, chat/sessions/{id}, chat/sessions/{id}/messages, chat/sessions/{id}/close,
fraud/cases, fraud/cases/high-risk, consents, consent/{id}, compliance, compliance/consents, gdpr/requests,
churn, churn/high-risk, sessions, sessions/{id}, sessions/{id}/messages, sessions/{id}/message,
sessions/{id}/close, sessions/{id}/stream, encryption-key, api-keys, api-keys/validate,
inventory, inventory/reserve-items, inventory/release-items, inventory/{item}/reservations, inventory/alerts,
inventory/alerts/restaurants/{id}, pricing, pricing/rules, pricing/restaurants/{id}/rules,
pricing/restaurants/{id}/happy-hour, delivery/shifts, delivery/serviceability, delivery/surge, delivery/proofs,
rider/{id}/broadcast, kitchen/{id}/broadcast, order/{id}/broadcast, proof/{id}, track, update-location,
alerts, alerts/stats, alerts/{id}, alerts/{id}/assign, alerts/{id}/history, alerts/{id}/review,
support, support/stats, tickets, tickets/{id}, tickets/{id}/status, rooms, rooms/{id}, messages/1,
stream, stream/1, settlements, settlements/run, group-orders, group-orders/{id}, commissions, experiments,
experiments/{id}, audit-logs, circuit-breakers, circuit-breakers/kafka, circuit-breakers/redis,
dunning, by-domain/{id}, by-slug/{slug}, platform (root), gateway/health, plans, plans/{id},
membership-plans, membership/status, membership/subscribe, coupons/active, coupons/validate,
cart/clear, cart/restaurant/{rid}, orders/number/{number}, orders/restaurant/{id}/{pending,kitchen-queue,cursor,accept,ready,assign-delivery},
orders/delivery/{id}/{picked-up,delivered,proof}, identity/customers[{/:id}], catalog/menu-items/{id},
menu/items/{id}, home/membership-plans, customers/wallet/{balance,transactions,top-up,add-money},
customers/loyalty-points, customers/support/tickets, customers/account (DELETE), customers/me/recommendations/for-you,
customers/orders/stats, customers/profile/{uuid}, customers/addresses/{id}/set-default,
customers/{id}, customers/me, customers/orders, customer/scheduled-orders,
auth/register/phone, auth/resend-phone-otp, auth/verify-phone, auth/send-phone-login-otp, auth/verify-phone-login
```

## Backlog B — Path mismatch (route exists on another service/path; Phase 3 alias)

```
customers/wallet/* -> commerce /wallets/* ; customers/loyalty-points -> engagement /customers/loyalty-points ;
customers/support/tickets -> engagement /support/tickets ; coupons/active+validate -> commerce (add routes) ;
cart/clear + cart/restaurant/{rid} -> commerce (add routes) ; orders/number/{number} -> commerce ;
orders/restaurant/{id}/{pending,kitchen-queue,cursor,accept,ready,assign-delivery} -> commerce ;
orders/delivery/{id}/{picked-up,delivered,proof} -> commerce ; identity/customers[{/:id}] -> identity ;
catalog/menu-items/{id} + menu/items/{id} -> catalog (verify route) ; home/membership-plans -> identity ;
membership-plans/status/subscribe + plans[{/id}] -> identity ; customers/profile/{uuid} + customers/addresses/{id}/set-default
-> identity ; customers/me/recommendations/for-you + customers/orders/stats -> commerce/identity ;
customers/account (DELETE) -> identity ; customers/{id} + customers/me + customers/orders -> identity ;
customer/scheduled-orders -> commerce ; delivery-truth/orders/{id}/eta -> commerce (needs eta row) ;
payments/orders/{id} -> commerce (needs payment row)
```

## Full inventory (grouped by service path prefix)

### `(root)`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/actuator/health` | 200 | 2xx |

### `.well-known/jwks.json`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/.well-known/jwks.json` | 404 | 404 |

### `admin/agents`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| PUT | `/api/v1/admin/agents/1/verify` | 403 | 403 neg? |

### `admin/analytics`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/admin/analytics` | 403 | 403 neg? |

### `admin/broadcast`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| POST | `/api/v1/admin/broadcast` | 403 | 403 neg? |

### `admin/dashboard`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/admin/dashboard` | 403 | 403 neg? |

### `admin/dlq`  (5 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| DELETE | `/api/v1/admin/dlq/skip` | 403 | 403 neg? |
| GET | `/api/v1/admin/dlq` | 403 | 403 neg? |
| GET | `/api/v1/admin/dlq/count` | 403 | 403 neg? |
| POST | `/api/v1/admin/dlq/reprocess` | 403 | 403 neg? |
| POST | `/api/v1/admin/dlq/reprocess/batch` | 403 | 403 neg? |

### `admin/notifications`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| POST | `/api/v1/admin/notifications/test` | 403 | 403 neg? |

### `admin/operations`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/admin/operations` | 403 | 403 neg? |

### `admin/operations-dashboard`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/admin/operations-dashboard` | 403 | 403 neg? |

### `admin/orders`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/admin/orders` | 403 | 403 neg? |

### `admin/owners`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| PUT | `/api/v1/admin/owners/4/verify` | 403 | 403 neg? |

### `admin/promotions`  (7 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| DELETE | `/api/v1/admin/promotions/campaigns/1` | 403 | 403 neg? |
| GET | `/api/v1/admin/promotions/banners` | 403 | 403 neg? |
| GET | `/api/v1/admin/promotions/campaigns` | 403 | 403 neg? |
| POST | `/api/v1/admin/promotions/banners` | 403 | 403 neg? |
| POST | `/api/v1/admin/promotions/campaigns` | 403 | 403 neg? |
| PUT | `/api/v1/admin/promotions/banners/1` | 403 | 403 neg? |
| PUT | `/api/v1/admin/promotions/campaigns/1` | 403 | 403 neg? |

### `admin/restaurants`  (4 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/admin/restaurants` | 403 | 403 neg? |
| PUT | `/api/v1/admin/restaurants/d24ca44e-0b1e-4033-bca5-7bc373af8d9d/approve` | 403 | 403 neg? |
| PUT | `/api/v1/admin/restaurants/d24ca44e-0b1e-4033-bca5-7bc373af8d9d/commission` | 403 | 403 neg? |
| PUT | `/api/v1/admin/restaurants/d24ca44e-0b1e-4033-bca5-7bc373af8d9d/suspend` | 403 | 403 neg? |

### `admin/revenue`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/admin/revenue` | 403 | 403 neg? |

### `admin/reviews`  (2 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/admin/reviews/moderation` | 403 | 403 neg? |
| PUT | `/api/v1/admin/reviews/1/moderate` | 403 | 403 neg? |

### `admin/send`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| POST | `/api/v1/admin/send` | 403 | 403 neg? |

### `admin/settlements`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| POST | `/api/v1/admin/settlements/run` | 403 | 403 neg? |

### `admin/support`  (2 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/admin/support/tickets` | 403 | 403 neg? |
| PUT | `/api/v1/admin/support/tickets/1/status` | 0 | 0 (SSE/timeout) |

### `admin/users`  (3 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/admin/users` | 403 | 403 neg? |
| PUT | `/api/v1/admin/users/c0eedfb4-2808-4ef5-9fd3-6718029d50fa/activate` | 403 | 403 neg? |
| PUT | `/api/v1/admin/users/c0eedfb4-2808-4ef5-9fd3-6718029d50fa/deactivate` | 403 | 403 neg? |

### `admin/zones`  (4 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| DELETE | `/api/v1/admin/zones/1` | 200 | 2xx |
| GET | `/api/v1/admin/zones` | 200 | 2xx |
| POST | `/api/v1/admin/zones` | 201 | 2xx |
| PUT | `/api/v1/admin/zones/1` | 404 | 404 |

### `affiliate/codes`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/affiliate/codes/1/stats` | 404 | 404 |

### `affiliates`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/affiliates` | 404 | 404 |

### `alerts`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/alerts` | 404 | 404 |

### `alerts/1`  (4 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/alerts/1` | 404 | 404 |
| GET | `/api/v1/alerts/1/history` | 404 | 404 |
| POST | `/api/v1/alerts/1/assign` | 404 | 404 |
| POST | `/api/v1/alerts/1/review` | 404 | 404 |

### `alerts/stats`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/alerts/stats` | 404 | 404 |

### `api-keys`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/api-keys` | 404 | 404 |

### `api-keys/validate`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| POST | `/api/v1/api-keys/validate` | 404 | 404 |

### `audit-logs`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/audit-logs` | 404 | 404 |

### `auth/change-password`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| POST | `/api/v1/auth/change-password` | 401 | 401 neg |

### `auth/forgot-password`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| POST | `/api/v1/auth/forgot-password` | 400 | 400 neg |

### `auth/login`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| POST | `/api/v1/auth/login` | 200,400,401 | 2xx |

### `auth/logout`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| POST | `/api/v1/auth/logout` | 200 | 2xx |

### `auth/mfa`  (3 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| POST | `/api/v1/auth/mfa/disable` | 401 | 401 neg |
| POST | `/api/v1/auth/mfa/enable` | 401 | 401 neg |
| POST | `/api/v1/auth/mfa/verify` | 400 | 400 neg |

### `auth/refresh-token`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| POST | `/api/v1/auth/refresh-token` | 400 | 400 neg |

### `auth/register`  (2 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| POST | `/api/v1/auth/register` | 400 | 400 neg |
| POST | `/api/v1/auth/register/phone` | 404 | 404 |

### `auth/resend-phone-otp`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| POST | `/api/v1/auth/resend-phone-otp` | 404 | 404 |

### `auth/reset-password`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| POST | `/api/v1/auth/reset-password` | 400 | 400 neg |

### `auth/send-phone-login-otp`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| POST | `/api/v1/auth/send-phone-login-otp` | 404 | 404 |

### `auth/totp`  (2 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| POST | `/api/v1/auth/totp/confirm` | 401 | 401 neg |
| POST | `/api/v1/auth/totp/enroll` | 401 | 401 neg |

### `auth/verify-email`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| POST | `/api/v1/auth/verify-email` | 400 | 400 neg |

### `auth/verify-phone`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| POST | `/api/v1/auth/verify-phone` | 404 | 404 |

### `auth/verify-phone-login`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| POST | `/api/v1/auth/verify-phone-login` | 404 | 404 |

### `by-domain/1`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/by-domain/1` | 404 | 404 |

### `by-slug/1`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/by-slug/1` | 404 | 404 |

### `cache/clear`  (2 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| DELETE | `/api/v1/cache/clear` | 200 | 2xx |
| DELETE | `/api/v1/cache/clear/restaurants*` | 200 | 2xx |

### `cache/health`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/cache/health` | 200 | 2xx |

### `cache/stats`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/cache/stats` | 200 | 2xx |

### `cart`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/cart` | 200 | 2xx |

### `cart/add`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| POST | `/api/v1/cart/add` | 400,404 | 400 neg |

### `cart/apply-coupon`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| POST | `/api/v1/cart/apply-coupon` | 200,400 | 2xx |

### `cart/clear`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| DELETE | `/api/v1/cart/clear` | 404 | 404 |

### `cart/items`  (2 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| DELETE | `/api/v1/cart/items/1` | 200 | 2xx |
| PUT | `/api/v1/cart/items/1` | 400 | 400 neg |

### `cart/restaurant`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| DELETE | `/api/v1/cart/restaurant/d24ca44e-0b1e-4033-bca5-7bc373af8d9d` | 404 | 404 |

### `catalog/menu-items`  (3 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/catalog/menu-items` | 200 | 2xx |
| GET | `/api/v1/catalog/menu-items/6947a5c3-cb3f-4243-b754-ac456303afd0` | 404 | 404 |
| GET | `/api/v1/catalog/menu-items/search` | 200 | 2xx |

### `chat/sessions`  (5 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/chat/sessions/1` | 404 | 404 |
| GET | `/api/v1/chat/sessions/1/messages` | 404 | 404 |
| POST | `/api/v1/chat/sessions` | 404 | 404 |
| POST | `/api/v1/chat/sessions/1/close` | 404 | 404 |
| POST | `/api/v1/chat/sessions/1/messages` | 404 | 404 |

### `churn`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/churn` | 404 | 404 |

### `churn/high-risk`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/churn/high-risk` | 404 | 404 |

### `circuit-breakers`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/circuit-breakers` | 404 | 404 |

### `circuit-breakers/kafka`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/circuit-breakers/kafka` | 404 | 404 |

### `circuit-breakers/redis`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/circuit-breakers/redis` | 404 | 404 |

### `commerce/orders`  (3 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| DELETE | `/api/v1/commerce/orders/1` | 409 | 409 neg |
| GET | `/api/v1/commerce/orders/1` | 200 | 2xx |
| POST | `/api/v1/commerce/orders` | 400 | 400 neg |

### `commerce/payments`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| POST | `/api/v1/commerce/payments` | 400 | 400 neg |

### `commissions`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/commissions` | 404 | 404 |

### `compliance`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/compliance` | 404 | 404 |

### `compliance/consents`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/compliance/consents` | 404 | 404 |

### `consent/c0eedfb4-2808-4ef5-9fd3-6718029d50fa`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/consent/c0eedfb4-2808-4ef5-9fd3-6718029d50fa` | 404 | 404 |

### `consents`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/consents` | 404 | 404 |

### `coupons`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| POST | `/api/v1/coupons` | 400 | 400 neg |

### `coupons/1`  (2 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| DELETE | `/api/v1/coupons/1` | 200 | 2xx |
| PUT | `/api/v1/coupons/1` | 200 | 2xx |

### `coupons/active`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/coupons/active` | 404 | 404 |

### `coupons/validate`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/coupons/validate` | 404 | 404 |

### `cuisines`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/cuisines` | 200 | 2xx |

### `cuisines/1`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/cuisines/1` | 400 | 400 neg |

### `cuisines/999999`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/cuisines/999999` | 400 | 400 neg |

### `cuisines/abc`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/cuisines/abc` | 400 | 400 neg |

### `customer/scheduled-orders`  (2 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/customer/scheduled-orders` | 404 | 404 |
| POST | `/api/v1/customer/scheduled-orders/1/cancel` | 404 | 404 |

### `customers/1`  (3 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| POST | `/api/v1/customers/1/reorder/-1` | 404 | 404 |
| POST | `/api/v1/customers/1/reorder/1` | 404 | 404 |
| POST | `/api/v1/customers/1/reorder/999999` | 404 | 404 |

### `customers/999999`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| POST | `/api/v1/customers/999999/reorder/1` | 404 | 404 |

### `customers/account`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| DELETE | `/api/v1/customers/account` | 404 | 404 |

### `customers/addresses`  (5 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| DELETE | `/api/v1/customers/addresses/1` | 400 | 400 neg |
| GET | `/api/v1/customers/addresses` | 200 | 2xx |
| POST | `/api/v1/customers/addresses` | 400 | 400 neg |
| PUT | `/api/v1/customers/addresses/1` | 400 | 400 neg |
| PUT | `/api/v1/customers/addresses/1/set-default` | 404 | 404 |

### `customers/device-tokens`  (2 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| DELETE | `/api/v1/customers/device-tokens` | 200 | 2xx |
| POST | `/api/v1/customers/device-tokens` | 201 | 2xx |

### `customers/favorites`  (4 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| DELETE | `/api/v1/customers/favorites/999999` | 400 | 400 neg |
| DELETE | `/api/v1/customers/favorites/d24ca44e-0b1e-4033-bca5-7bc373af8d9d` | 200 | 2xx |
| GET | `/api/v1/customers/favorites` | 200 | 2xx |
| POST | `/api/v1/customers/favorites/d24ca44e-0b1e-4033-bca5-7bc373af8d9d` | 200 | 2xx |

### `customers/loyalty-points`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/customers/loyalty-points` | 404 | 404 |

### `customers/me`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/customers/me/recommendations/for-you` | 404 | 404 |

### `customers/membership`  (3 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/customers/membership/plans` | 404 | 404 |
| GET | `/api/v1/customers/membership/status` | 200 | 2xx |
| POST | `/api/v1/customers/membership/subscribe` | 400 | 400 neg |

### `customers/notification-preferences`  (2 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/customers/notification-preferences` | 200 | 2xx |
| PUT | `/api/v1/customers/notification-preferences` | 200 | 2xx |

### `customers/orders`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/customers/orders/stats` | 404 | 404 |

### `customers/profile`  (3 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/customers/profile` | 200,401 | 2xx |
| GET | `/api/v1/customers/profile/c0eedfb4-2808-4ef5-9fd3-6718029d50fa` | 404 | 404 |
| PUT | `/api/v1/customers/profile` | 0,200 | 0 (SSE/timeout) |

### `customers/referral`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/customers/referral` | 200 | 2xx |

### `customers/support`  (2 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/customers/support/tickets` | 404 | 404 |
| POST | `/api/v1/customers/support/tickets` | 404 | 404 |

### `customers/wallet`  (4 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/customers/wallet/balance` | 404 | 404 |
| GET | `/api/v1/customers/wallet/transactions` | 404 | 404 |
| POST | `/api/v1/customers/wallet/add-money` | 404 | 404 |
| POST | `/api/v1/customers/wallet/top-up` | 404 | 404 |

### `definitely-not-a-real-endpoint-xyz`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/definitely-not-a-real-endpoint-xyz` | 404 | 404 |

### `deliveries/track`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/deliveries/track/1` | 200 | 2xx |

### `delivery-truth/orders`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/delivery-truth/orders/1/eta` | 404 | 404 |

### `delivery/1`  (6 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/delivery/1/proof/otp` | 404 | 404 |
| GET | `/api/v1/delivery/1/proof/photo-url` | 404 | 404 |
| GET | `/api/v1/delivery/1/proof/verify` | 404 | 404 |
| POST | `/api/v1/delivery/1/accept` | 400 | 400 neg |
| POST | `/api/v1/delivery/1/proof/photo/upload-url` | 404 | 404 |
| POST | `/api/v1/delivery/1/reject` | 404 | 404 |

### `delivery/active-deliveries`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/delivery/active-deliveries` | 400 | 400 neg |

### `delivery/available-orders`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/delivery/available-orders` | 400 | 400 neg |

### `delivery/batches`  (3 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/delivery/batches/active` | 400 | 400 neg |
| POST | `/api/v1/delivery/batches` | 400 | 400 neg |
| PUT | `/api/v1/delivery/batches/1/complete` | 200 | 2xx |

### `delivery/cities`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/delivery/cities` | 200 | 2xx |

### `delivery/delivery-history`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/delivery/delivery-history` | 400 | 400 neg |

### `delivery/earnings`  (2 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/delivery/earnings` | 400 | 400 neg |
| GET | `/api/v1/delivery/earnings/summary` | 400 | 400 neg |

### `delivery/orders`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| POST | `/api/v1/delivery/orders/1/location` | 400 | 400 neg |

### `delivery/proofs`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/delivery/proofs` | 404 | 404 |

### `delivery/serviceability`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/delivery/serviceability` | 404 | 404 |

### `delivery/shifts`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/delivery/shifts` | 404 | 404 |

### `delivery/surge`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/delivery/surge` | 404 | 404 |

### `delivery/toggle-availability`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| PUT | `/api/v1/delivery/toggle-availability` | 400 | 400 neg |

### `delivery/update-location`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| PUT | `/api/v1/delivery/update-location` | 400 | 400 neg |

### `delivery/zones`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/delivery/zones` | 200 | 2xx |

### `disputes`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/disputes` | 400 | 400 neg |

### `disputes/1`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/disputes/1` | 404 | 404 |

### `domains`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/domains` | 404 | 404 |

### `dunning`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/dunning` | 404 | 404 |

### `encryption-key`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/encryption-key` | 404 | 404 |

### `engagement/social`  (2 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| POST | `/api/v1/engagement/social/posts` | 400 | 400 neg |
| POST | `/api/v1/engagement/social/posts/6947a5c3-cb3f-4243-b754-ac456303afd0/like` | 400 | 400 neg |

### `experiments`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/experiments` | 404 | 404 |

### `experiments/1`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/experiments/1/exposures` | 404 | 404 |

### `fraud/cases`  (4 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/fraud/cases` | 200 | 2xx |
| GET | `/api/v1/fraud/cases/1` | 200 | 2xx |
| GET | `/api/v1/fraud/cases/high-risk` | 404 | 404 |
| POST | `/api/v1/fraud/cases/1/review` | 400 | 400 neg |

### `fraud/config`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/fraud/config` | 200 | 2xx |

### `fraud/health`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/fraud/health` | 200 | 2xx |

### `fraud/stats`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/fraud/stats` | 200 | 2xx |

### `gateway`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/gateway` | 404 | 404 |

### `gateway/health`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/gateway/health/test` | 404 | 404 |

### `gateway/routes`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/gateway/routes` | 200 | 2xx |

### `gateway/services`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/gateway/services` | 200 | 2xx |

### `gdpr/requests`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/gdpr/requests` | 404 | 404 |

### `gift-cards`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/gift-cards` | 200 | 2xx |

### `gift-cards/purchase`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| POST | `/api/v1/gift-cards/purchase` | 400 | 400 neg |

### `group-orders`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| POST | `/api/v1/group-orders` | 404 | 404 |

### `group-orders/1`  (2 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| POST | `/api/v1/group-orders/1/invite` | 404 | 404 |
| POST | `/api/v1/group-orders/1/place` | 404 | 404 |

### `health`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/health` | 200 | 2xx |

### `health/db`  (2 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/health/db` | 200 | 2xx |
| GET | `/api/v1/health/db/replica` | 200 | 2xx |

### `health/detailed`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/health/detailed` | 200 | 2xx |

### `health/env`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/health/env` | 200 | 2xx |

### `health/memory`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/health/memory` | 200 | 2xx |

### `health/ping`  (2 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| DELETE | `/api/v1/health/ping` | 404 | 404 |
| GET | `/api/v1/health/ping` | 200 | 2xx |

### `home/banners`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/home/banners` | 200 | 2xx |

### `home/campaigns`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/home/campaigns` | 200 | 2xx |

### `home/feed`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/home/feed` | 200 | 2xx |

### `home/membership-plans`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/home/membership-plans` | 404 | 404 |

### `home/trending`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/home/trending` | 200 | 2xx |

### `identity/customers`  (4 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/identity/customers/1` | 404,429 | 429 |
| GET | `/api/v1/identity/customers/999999` | 404 | 404 |
| GET | `/api/v1/identity/customers/me` | 404 | 404 |
| PUT | `/api/v1/identity/customers/1` | 404 | 404 |

### `identity/login`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| POST | `/api/v1/identity/login` | 200 | 2xx |

### `identity/register`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| POST | `/api/v1/identity/register` | 400 | 400 neg |

### `internal/delivery`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| POST | `/api/v1/internal/delivery/cod-wallet/99999999/credit` | 404 | 404 |

### `inventory`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/inventory` | 404 | 404 |

### `inventory/6947a5c3-cb3f-4243-b754-ac456303afd0`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/inventory/6947a5c3-cb3f-4243-b754-ac456303afd0/reservations` | 404 | 404 |

### `inventory/alerts`  (2 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/inventory/alerts` | 404 | 404 |
| GET | `/api/v1/inventory/alerts/restaurants/1` | 404 | 404 |

### `inventory/release-items`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| POST | `/api/v1/inventory/release-items` | 404 | 404 |

### `inventory/reserve-items`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| POST | `/api/v1/inventory/reserve-items` | 404 | 404 |

### `kitchen/1`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| POST | `/api/v1/kitchen/1/broadcast` | 404 | 404 |

### `live/order`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/live/order/1/status` | 0 | 0 (SSE/timeout) |

### `live/stream`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/live/stream/1/messages` | 0 | 0 (SSE/timeout) |

### `membership-plans`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/membership-plans` | 404 | 404 |

### `membership/status`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/membership/status` | 404 | 404 |

### `membership/subscribe`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| POST | `/api/v1/membership/subscribe` | 404 | 404 |

### `menu/categories`  (4 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| DELETE | `/api/v1/menu/categories/1` | 400 | 400 neg |
| GET | `/api/v1/menu/categories/restaurant/d24ca44e-0b1e-4033-bca5-7bc373af8d9d` | 200 | 2xx |
| POST | `/api/v1/menu/categories` | 400 | 400 neg |
| PUT | `/api/v1/menu/categories/1` | 400 | 400 neg |

### `menu/items`  (13 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| DELETE | `/api/v1/menu/items/6947a5c3-cb3f-4243-b754-ac456303afd0` | 200 | 2xx |
| GET | `/api/v1/menu/items/6947a5c3-cb3f-4243-b754-ac456303afd0` | 404 | 404 |
| GET | `/api/v1/menu/items/category/1` | 400 | 400 neg |
| GET | `/api/v1/menu/items/restaurant/d24ca44e-0b1e-4033-bca5-7bc373af8d9d` | 200 | 2xx |
| GET | `/api/v1/menu/items/restaurant/d24ca44e-0b1e-4033-bca5-7bc373af8d9d/bestsellers` | 200 | 2xx |
| GET | `/api/v1/menu/items/restaurant/d24ca44e-0b1e-4033-bca5-7bc373af8d9d/low-stock` | 200 | 2xx |
| GET | `/api/v1/menu/items/restaurant/d24ca44e-0b1e-4033-bca5-7bc373af8d9d/recommended` | 200 | 2xx |
| GET | `/api/v1/menu/items/search` | 200 | 2xx |
| POST | `/api/v1/menu/items` | 400 | 400 neg |
| POST | `/api/v1/menu/items/6947a5c3-cb3f-4243-b754-ac456303afd0/image/upload-url` | 404 | 404 |
| PUT | `/api/v1/menu/items/6947a5c3-cb3f-4243-b754-ac456303afd0` | 404 | 404 |
| PUT | `/api/v1/menu/items/6947a5c3-cb3f-4243-b754-ac456303afd0/toggle-availability` | 404 | 404 |
| PUT | `/api/v1/menu/items/999999/toggle-availability` | 400 | 400 neg |

### `menu/versions`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/menu/versions` | 403 | 403 neg? |

### `messages/1`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/messages/1/attachments` | 404 | 404 |

### `order/1`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| POST | `/api/v1/order/1/broadcast` | 404 | 404 |

### `orders`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| POST | `/api/v1/orders` | 400 | 400 neg |

### `orders/-1`  (3 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/orders/-1` | 404 | 404 |
| GET | `/api/v1/orders/-1/details` | 404 | 404 |
| POST | `/api/v1/orders/-1/cancel` | 404 | 404 |

### `orders/0`  (2 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/orders/0` | 404 | 404 |
| POST | `/api/v1/orders/0/cancel` | 404 | 404 |

### `orders/1`  (7 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/orders/1` | 200 | 2xx |
| GET | `/api/v1/orders/1/details` | 200 | 2xx |
| GET | `/api/v1/orders/1/invoice` | 200 | 2xx |
| GET | `/api/v1/orders/1/invoice/pdf` | 200 | 2xx |
| GET | `/api/v1/orders/1/rider-location` | 404 | 404 |
| GET | `/api/v1/orders/1/timeline` | 200 | 2xx |
| POST | `/api/v1/orders/1/cancel` | 409 | 409 neg |

### `orders/999999`  (3 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/orders/999999` | 404 | 404 |
| GET | `/api/v1/orders/999999/details` | 404 | 404 |
| POST | `/api/v1/orders/999999/cancel` | 404 | 404 |

### `orders/customer`  (13 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/orders/customer/1` | 200 | 2xx |
| GET | `/api/v1/orders/customer/99999999` | 404 | 404 |
| GET | `/api/v1/orders/customer/create/jobs/1` | 200 | 2xx |
| GET | `/api/v1/orders/customer/my-orders` | 200 | 2xx |
| GET | `/api/v1/orders/customer/my-orders/cursor` | 200 | 2xx |
| GET | `/api/v1/orders/customer/track/-1` | 400 | 400 neg |
| GET | `/api/v1/orders/customer/track/1` | 200 | 2xx |
| GET | `/api/v1/orders/customer/track/999999999` | 404 | 404 |
| POST | `/api/v1/orders/customer/1/reorder` | 404 | 404 |
| POST | `/api/v1/orders/customer/create` | 400 | 400 neg |
| POST | `/api/v1/orders/customer/create-batch` | 405 | 405 neg |
| PUT | `/api/v1/orders/customer/1/cancel` | 0,409 | 0 (SSE/timeout) |
| PUT | `/api/v1/orders/customer/999999999/cancel` | 404 | 404 |

### `orders/delivery`  (8 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/orders/delivery/1/proof` | 404 | 404 |
| GET | `/api/v1/orders/delivery/my-deliveries` | 400 | 400 neg |
| GET | `/api/v1/orders/delivery/my-deliveries/cursor` | 400 | 400 neg |
| POST | `/api/v1/orders/delivery/1/proof/otp` | 400 | 400 neg |
| POST | `/api/v1/orders/delivery/1/proof/photo-url` | 400 | 400 neg |
| POST | `/api/v1/orders/delivery/1/proof/verify` | 400 | 400 neg |
| PUT | `/api/v1/orders/delivery/1/delivered` | 404 | 404 |
| PUT | `/api/v1/orders/delivery/1/picked-up` | 404 | 404 |

### `orders/number`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/orders/number/ORD-001` | 404 | 404 |

### `orders/restaurant`  (11 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/orders/restaurant/1` | 200 | 2xx |
| GET | `/api/v1/orders/restaurant/1/cursor` | 404 | 404 |
| GET | `/api/v1/orders/restaurant/1/kitchen-queue` | 404 | 404 |
| GET | `/api/v1/orders/restaurant/1/pending` | 404 | 404 |
| GET | `/api/v1/orders/restaurant/999999` | 200 | 2xx |
| GET | `/api/v1/orders/restaurant/d24ca44e-0b1e-4033-bca5-7bc373af8d9d` | 400 | 400 neg |
| GET | `/api/v1/orders/restaurant/d24ca44e-0b1e-4033-bca5-7bc373af8d9d/kitchen-queue` | 404 | 404 |
| GET | `/api/v1/orders/restaurant/d24ca44e-0b1e-4033-bca5-7bc373af8d9d/pending` | 404 | 404 |
| PUT | `/api/v1/orders/restaurant/1/accept` | 404 | 404 |
| PUT | `/api/v1/orders/restaurant/1/assign-delivery` | 404 | 404 |
| PUT | `/api/v1/orders/restaurant/1/ready` | 404 | 404 |

### `orders/stream`  (3 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/orders/stream/customer/1` | 0 | 0 (SSE/timeout) |
| GET | `/api/v1/orders/stream/kitchen/d24ca44e-0b1e-4033-bca5-7bc373af8d9d` | 0 | 0 (SSE/timeout) |
| GET | `/api/v1/orders/stream/rider` | 0 | 0 (SSE/timeout) |

### `payments`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| POST | `/api/v1/payments` | 400 | 400 neg |

### `payments/orders`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/payments/orders/1` | 404 | 404 |

### `payments/webhooks`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| POST | `/api/v1/payments/webhooks/razorpay` | 400 | 400 neg |

### `plans`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/plans` | 404 | 404 |

### `plans/1`  (3 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| POST | `/api/v1/plans/1/cancel` | 404 | 404 |
| POST | `/api/v1/plans/1/pause` | 404 | 404 |
| POST | `/api/v1/plans/1/resume` | 404 | 404 |

### `platform`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/platform` | 404 | 404 |

### `platform/cities`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/platform/cities` | 200 | 2xx |

### `platform/status`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/platform/status` | 200 | 2xx |

### `pricing`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/pricing` | 404 | 404 |

### `pricing/restaurants`  (2 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/pricing/restaurants/1/happy-hour` | 404 | 404 |
| GET | `/api/v1/pricing/restaurants/1/rules` | 404 | 404 |

### `pricing/rules`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/pricing/rules` | 404 | 404 |

### `proof/1`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/proof/1` | 404 | 404 |

### `restaurants/owner`  (11 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| DELETE | `/api/v1/restaurants/owner/d24ca44e-0b1e-4033-bca5-7bc373af8d9d` | 200 | 2xx |
| DELETE | `/api/v1/restaurants/owner/d24ca44e-0b1e-4033-bca5-7bc373af8d9d/busy-mode` | 200 | 2xx |
| GET | `/api/v1/restaurants/owner/d24ca44e-0b1e-4033-bca5-7bc373af8d9d/analytics` | 200 | 2xx |
| GET | `/api/v1/restaurants/owner/d24ca44e-0b1e-4033-bca5-7bc373af8d9d/dashboard` | 200 | 2xx |
| GET | `/api/v1/restaurants/owner/d24ca44e-0b1e-4033-bca5-7bc373af8d9d/settlements` | 200 | 2xx |
| GET | `/api/v1/restaurants/owner/my-restaurants` | 401 | 401 neg |
| POST | `/api/v1/restaurants/owner` | 401 | 401 neg |
| POST | `/api/v1/restaurants/owner/reviews/1/response` | 400 | 400 neg |
| PUT | `/api/v1/restaurants/owner/d24ca44e-0b1e-4033-bca5-7bc373af8d9d` | 400 | 400 neg |
| PUT | `/api/v1/restaurants/owner/d24ca44e-0b1e-4033-bca5-7bc373af8d9d/busy-mode` | 200 | 2xx |
| PUT | `/api/v1/restaurants/owner/d24ca44e-0b1e-4033-bca5-7bc373af8d9d/toggle-status` | 200 | 2xx |

### `restaurants/public`  (5 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/restaurants/public` | 200 | 2xx |
| GET | `/api/v1/restaurants/public/d24ca44e-0b1e-4033-bca5-7bc373af8d9d` | 200 | 2xx |
| GET | `/api/v1/restaurants/public/filter` | 200 | 2xx |
| GET | `/api/v1/restaurants/public/nearby` | 200 | 2xx |
| GET | `/api/v1/restaurants/public/search` | 200 | 2xx |

### `reviews`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| POST | `/api/v1/reviews` | 400 | 400 neg |

### `reviews/1`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| DELETE | `/api/v1/reviews/1` | 400 | 400 neg |

### `reviews/menu-items`  (2 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/reviews/menu-items/6947a5c3-cb3f-4243-b754-ac456303afd0` | 200 | 2xx |
| POST | `/api/v1/reviews/menu-items` | 405 | 405 neg |

### `reviews/my-reviews`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/reviews/my-reviews` | 200 | 2xx |

### `reviews/order`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/reviews/order/1` | 400 | 400 neg |

### `reviews/restaurant`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/reviews/restaurant/d24ca44e-0b1e-4033-bca5-7bc373af8d9d` | 200 | 2xx |

### `rider/1`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| POST | `/api/v1/rider/1/broadcast` | 404 | 404 |

### `rooms`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/rooms` | 404 | 404 |

### `rooms/1`  (3 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/rooms/1` | 404 | 404 |
| GET | `/api/v1/rooms/1/messages` | 404 | 404 |
| POST | `/api/v1/rooms/1/messages` | 404 | 404 |

### `search`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/search` | 200 | 2xx |

### `search/suggest`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/search/suggest` | 200 | 2xx |

### `serviceability/check`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/serviceability/check` | 200 | 2xx |

### `sessions`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/sessions` | 404 | 404 |

### `sessions/1`  (5 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/sessions/1` | 404 | 404 |
| GET | `/api/v1/sessions/1/messages` | 404 | 404 |
| GET | `/api/v1/sessions/1/stream` | 404 | 404 |
| POST | `/api/v1/sessions/1/close` | 404 | 404 |
| POST | `/api/v1/sessions/1/message` | 404 | 404 |

### `settlements`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/settlements` | 404 | 404 |

### `settlements/run`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| POST | `/api/v1/settlements/run` | 404 | 404 |

### `slo/budget`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/slo/budget` | 200 | 2xx |

### `social/feed`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/social/feed/nearby` | 200 | 2xx |

### `social/posts`  (12 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| DELETE | `/api/v1/social/posts/1` | 403 | 403 neg? |
| DELETE | `/api/v1/social/posts/1/like` | 400 | 400 neg |
| GET | `/api/v1/social/posts/1` | 200 | 2xx |
| GET | `/api/v1/social/posts/1/comments` | 200 | 2xx |
| GET | `/api/v1/social/posts/999999/comments` | 200 | 2xx |
| GET | `/api/v1/social/posts/restaurant/d24ca44e-0b1e-4033-bca5-7bc373af8d9d` | 200 | 2xx |
| GET | `/api/v1/social/posts/user/1` | 200 | 2xx |
| POST | `/api/v1/social/posts` | 400 | 400 neg |
| POST | `/api/v1/social/posts/1/comments` | 400 | 400 neg |
| POST | `/api/v1/social/posts/1/like` | 400 | 400 neg |
| POST | `/api/v1/social/posts/1/order` | 200 | 2xx |
| POST | `/api/v1/social/posts/999999/comments` | 400 | 400 neg |

### `stream`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/stream` | 404 | 404 |

### `stream/1`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/stream/1/messages` | 404 | 404 |

### `subscriptions`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/subscriptions` | 200 | 2xx |

### `support`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/support` | 404 | 404 |

### `support/stats`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/support/stats` | 404 | 404 |

### `tenants`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/tenants` | 200 | 2xx |

### `tenants/1`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/tenants/1` | 400 | 400 neg |

### `tickets`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/tickets` | 404 | 404 |

### `tickets/1`  (3 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/tickets/1` | 404 | 404 |
| POST | `/api/v1/tickets/1/assign` | 404 | 404 |
| POST | `/api/v1/tickets/1/resolve` | 404 | 404 |

### `track`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/track` | 404 | 404 |

### `update-location`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/update-location` | 404 | 404 |

### `wallets/balance`  (1 unique)

| Method | Path | Observed | Label |
|---|---|---|---|
| GET | `/api/v1/wallets/balance` | 400 | 400 neg |


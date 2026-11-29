# Bhukkad Backend — 100% Migration Execution Plan (Grounded)

> **Companion to** `MIGRATION_100_PERCENT_DEFINITIVE_v2.md`.
> **Date:** 2026-11-28
> **Purpose:** Turn the phase list into an executable, verifiable plan and record the
> *actual* state of the codebase (the v2 doc's checklists are stale in several places).

---

## 0. Re-baselined actual state (verified this session)

Verification commands (all run from repo root, `-buildvcs=false` to avoid VCS stamping in this sandbox):

```
for d in platform-lib identity catalog commerce engagement admin gateway; do
  (cd services/$d && go build ./... && go vet ./... && go test ./...)
done
```

**Result: all 7 modules build, vet, and test green.**

Key corrections to the v2 doc:

| v2 claim | Actual state (verified) |
|----------|-------------------------|
| Phase 1 "JWT authz wiring remaining" for catalog/commerce/engagement/admin | **Done.** Every service `main.go` builds `middleware.NewJWTValidatorFromEnv()` + `NewAuthorizationFilter(...)` and passes `authzFilter.Middleware()` into the router (catalog `main.go:90`, commerce `:84`, engagement `:89`, admin `:69`, identity `:234`). |
| Phase 1 "Outbox publishing remaining" for catalog/engagement/admin | **Done.** Outbox client wired in catalog (`main.go:55`), commerce (`:47`), engagement (`:54`), admin (`:46`), identity (`:115`). |
| Phase 1 "zero stub repos in request path" | **Already true.** All `main.go` files construct `NewSQL*Repository(db)`; the `stub*` types in `commerce/internal/repository/{cart_stub.go,payment_delivery.go}` and `identity/internal/repository/stubs.go` are **not referenced by any non-test production path** (dead/test fixtures). |
| Phase 3 "10 identity controllers to add" | **Already present.** All 12 Java identity controllers have Go equivalents wired in `identity/internal/handler/router.go`. |
| Overall "~35% coverage" | Understated; controller-level coverage is substantially higher. The real remaining work is **endpoint-level parity inside existing controllers**, dead-code cleanup, platform-lib depth, and validation. |

**Net:** Phase 1 is effectively complete. Effort should shift to (a) endpoint-level parity
per service, (b) dead-code removal, (c) platform-lib depth, (d) Phase 9 validation.

---

## 1. Defects found & fixed this session (with regression tests)

Fiber matches routes in **registration order** (first match wins). A `/:id` param route
registered before a static single-segment route (e.g. `/search`) shadows it. Fixed:

1. `catalog/internal/handler/router.go`
   - `GET /api/v1/restaurants/{search,active-open}` were shadowed by `/:id` → reordered.
   - `GET /api/v1/promotion-campaigns/active` shadowed by `/:id` → reordered.
   - `GET /api/v1/inventory-alerts/active` shadowed by `/:id` → reordered.
   - Menu-category routes were registered twice (duplicate `GET/PUT/DELETE /:id`) → removed.
2. `engagement/internal/handler/router.go`
   - `GET /api/v1/loyalty/reconcile` shadowed by `/:customerID` → reordered.

**Tests added:** `catalog/internal/handler/router_test.go`,
`engagement/internal/handler/router_test.go` — assert static-before-param ordering and
no duplicate `(method,path)` registrations.

**These tests are the template for the per-phase test strategy below.**

---

## 2. How to execute each phase

For every phase, the loop is:

1. **Diff** Java surface vs Go surface (controllers → routes, domain services → exported methods).
2. **Implement** the smallest missing slice; register routes in `router.go`; wire in `main.go`.
3. **Test** with the three-layer strategy (see §3).
4. **Verify** `go build && go vet && go test ./...` for the module (and dependents).
5. **Record** the delta in this file's phase section.

---

## 3. Standard testing strategy (applies to every phase)

**Layer 1 — Route/registration tests (no DB).** Build the router with nil-backed handlers
(constructors only store service pointers) and assert: expected paths/methods exist, static
routes precede param routes, no duplicates. Template: `*/internal/handler/router_test.go`.

**Layer 2 — Service unit tests (no DB).** Table-driven tests over domain services with
in-memory fakes for repositories (the existing `stub*` types are useful here). Cover happy
path, boundary, and error mapping. Template: `catalog/internal/service/*_test.go`.

**Layer 3 — Repository/HTTP integration tests (DB-gated).** Guard with an env flag
(e.g. `TEST_DATABASE_URL`) and `t.Skip` when absent, so `go test ./...` stays green without
Postgres. Assert SQL behavior and error translation. Template: `*/integration_test.go`.

**Exit gate per phase:** `go build ./... && go vet ./... && go test ./...` green for the
module; every Java controller has a routed Go equivalent; no `stub*` repo reachable from
`main.go`.

---

## 4. Phase-by-phase plan

### Phase 1 — Cross-cutting — ✅ effectively DONE
- **Status:** JWT authz, outbox, SQL repos all wired (see §0). No production stub repos.
- **Residual (low):**
  - Delete or clearly quarantine dead `stub*` repos (`commerce/.../cart_stub.go`,
    `commerce/.../payment_delivery.go` stub section, `identity/.../stubs.go`) after
    confirming test-only usage; keep them if unit tests depend on them.
  - Verify config loaders per service (`config.yaml` + env) match Java `application.yml`.
- **Test:** Layer 1 route tests already added; add a `main`-wiring smoke test that asserts
  the router is constructed with a non-nil authz middleware.
- **Exit:** build/test/vet green (met).

### Phase 2 — platform-lib depth
- **Status:** ~30 typed AWS clients + config/cache/scheduling/secrets/outbox/saga present.
- **Done this session:** `authz.ResourceOwnershipPolicy` + `authz.DenialListener`
  (`platform-lib/authz/ownership.go` + `ownership_test.go`) — composable ownership check
  with override role and denial hook.
- **Remaining:** the ~26 AWS typed clients listed in v2 (IAM, KMS, Cognito, … DynamoDbTable);
  storage image-resize/cache-control; authz `AuthorizationService`/`ResourceOwnershipPolicy`;
  cache invalidation aspects; scheduling DistributedLock in `executeTasks`; secrets
  Vault/SecretsManager backend; datasource shard routing; kafka exactly-once; notifier/webhook
  real senders.
- **Code approach:** one package per AWS service under `platform-lib/aws/<service>` using
  `service/<svc>/types` import paths; add deps to `platform-lib/go.mod` first. Keep the
  existing client-construction pattern (env-driven, no hardcoded creds).
- **Test:** Layer 2 unit tests with mocked AWS endpoints (httptest) per client; contract test
  for request/response shape. `go test ./...` in platform-lib.
- **Exit:** every package at parity; platform-lib tests green.

### Phase 3 — Identity
- **Status:** all 12 controllers routed; 17 SQL repos; JWT/JWKS/consent/favorites/outbox done.
- **Done this session:** `CustomerSelfController` address CRUD + referral parity —
  `AddressService.{GetAddress,UpdateAddress,SetDefaultAddress,DeleteAddress}` (ownership
  enforced, default-flag clearing, outbox event) + `CustomerSelfHandler.{GetMyAddresses,
  AddMyAddress,UpdateMyAddress,SetDefaultMyAddress,DeleteMyAddress,GetMyReferral}` wired at
  `/api/v1/customers/me/...`; tests in `service/address_service_test.go` and
  `handler/router_parity_test.go`.
- **Remaining (endpoint-level):** confirm each Java endpoint has a Go route+handler
  (profile GET/PUT, referral info, address CRUD, GDPR export/delete, notif-prefs,
  membership/status, compliance signed export, tenant by-domain/verify-domain/features,
  affiliate PUT code/stats/track, key rotation /status,/refresh, platform cities/tenants,
  JWKS rotation); `IdentityService.Register` full side-effects; `RefreshTokenService.revokeAccessEpoch`;
  `TotpService` admin path; `RsaSigningKeys` load; `DevAdminBootstrap`.
- **Test:** Layer 1 route parity test (list every Java `@*Mapping` and assert a Go route);
  Layer 2 service tests for Register/refresh/TOTP; Layer 3 DB-gated repo tests.
- **Exit:** every identity endpoint routed; build/test/vet green.

### Phase 4 — Catalog
- **Status:** 6 handler files, search/reco/promo/stock/menuops/publicbrowse/admin/outbox done;
  routing defects fixed this session.
- **Remaining:** the 19 Java controllers' sub-endpoints (MenuOps 16, PublicBrowse 14, Feed 4,
  Recommendation collab/time-aware/feed-rank, MenuVersion preview, Review menu-item/my,
  DynamicPricing /pricing, InventoryAlert /inventory/alerts, InventoryStockReservation,
  ExperimentAdmin exposures, PromotionEvaluate, SurpriseMe, InternalMenu/InternalRestaurant/Tenant);
  services MenuSearch, SearchSyncProjection, RestaurantAdmin/Dashboard/Busy, Tenant, Location,
  ExperimentAssignment, PromotionAdmin, PromoBannerAdmin, MenuVersion snapshot/preview,
  Review.Moderate persist, RestaurantQuery preWarm, Trie Autocomplete; entities Tenant/search
  projections; mappers/events (RestaurantMapper, ImageUrlResolver, SearchSyncEventConsumer, ES).
- **Test:** extend `router_test.go` to cover every new static route; service unit tests;
  DB-gated repo tests.
- **Exit:** every catalog endpoint routed; green.

### Phase 5 — Commerce
- **Status:** SQL repos for order/payment/wallet/delivery/cart/sub/giftcard/grouporder/dunning/
  settlement; saga/outbox/amounts/eta/matching/coupon/lifecycle/invoice done.
- **Remaining:** controllers (Order cancel/details/cursor, CustomerOrder, LegacyOrderCompat,
  OrderGrowth, OrderAdjunct/Assist/Ops, OrderStream SSE, Dispute, Internal*, AdminOrderInternal,
  DeliveryTruthAlias, SocialSelfCompat, Payment GET/Wallet/Internal/Operations/Webhook/
  DeliveryPayment, Delivery AdminZone/CityInternal/RiderSelf/RiderWallet/Serviceability*,
  Cart/Coupon/GiftCard/GroupOrder/Subscription handlers); services (Order Archive/Assist/
  CreateIdempotency/CreateJob/Reorder/SagaCompensation/Timeline/Scheduled*/Social/StuckOrderSweep/
  SubscriptionScheduler/PaymentSagaEventConsumer/SagaOutcome/AsyncOrderCreate, Payment
  Internal/SettlementAutomation/Wallet, Delivery Ops/RiderOps/RiderLocationRetention/distance);
  mappers (Order/Cart/Payment); events (Payment/Delivery publishers, Kafka consumers, idempotency).
- **Test:** Layer 1 route parity; Layer 2 saga/idempotency unit tests; Layer 3 DB + outbox
  integration.
- **Exit:** every commerce endpoint routed; green.

### Phase 6 — Engagement
- **Status:** social/growth/referral/chat/loyalty/affiliate/live + intent/PII/realtime/trending/
  vector/knowledge/supportbot/outbox done; loyalty routing defect fixed.
- **Remaining:** controllers (Post DELETE/comments/nearby, OrderFromPost, ChatBot SSE, Fraud
  cases/stats, Growth loyalty/referral, LoyaltySelf, LiveStream SSE, Referral 13, FraudAlert,
  Survey ratings/trending, ChatWebSocket); AI tools (PgVectorStore, EmbeddingProvider,
  OrderLookup/Tracking/DevOrder*, Refund/DevRefund, SupportTicketTool, KnowledgeIngestion,
  EvaluationHarness); Social (LikeCounterManager, LikeSync, PostOrderConversion, idempotency);
  Realtime (RedisOrderLiveRelay, replay store, SSE bridge, heartbeat, consumer); Fraud
  (ScoringEngine, AttachmentValidator); notification real senders.
- **Test:** Layer 1 route parity; Layer 2 AI/social unit tests with fakes; Layer 3 DB-gated.
- **Exit:** every engagement endpoint routed; green.

### Phase 7 — Admin
- **Status:** query/analytics/audit/fraud/experiment/support + export/churn/feature-flags/
  fraud-scoring/DLQ/dispute/data-retention/consent/metering/assignment/outbox done.
- **Remaining:** controllers (AdminController route, AdminGrowth, ExperimentAdmin exposures,
  ChurnAdmin, Compliance signed export, CustomerCompliance, AnalyticsExport CSV, AdminUserOps,
  AdminPromotion, AdminOperations, SupportTicket admin, DlqManagement); services ApiKey,
  TenantBillingWebhook, complete AdminQuery/Audit/SupportTicket; events (domain events, DLQ
  consumer, AdminAwsService, DeploymentCoordinator, CQRS consumer, feature-flag Redis);
  ADMIN gating config.
- **Test:** Layer 1 route parity; Layer 2 service tests; Layer 3 DB-gated.
- **Exit:** every admin endpoint routed; ADMIN gating active; green.

### Phase 8 — Gateway
- **Status:** JWT/config/proxy/rate-limit/cache/kill-switch/size-limit/account-lockout/
  feature-flags/hedging/mtls present.
- **Remaining:** config-driven route table (~60 routes, rewrites, retry, metrics, per-route
  kill-switch/SSE); Redis account lockout (Lua); feature flags pub/sub + rollout; CORS dedupe;
  SecureCookie rewrite; request hedging register+race; RequestValidation streaming +
  STRICT_DUPLICATE; UpstreamUnavailable mapping; ApiVersioning unknown→v1 + Deprecation/Sunset;
  mtls TLS/x509; dual-pool SSE relay.
- **Test:** Layer 1 route-table tests; Layer 2 filter unit tests (httptest upstream); gateway
  `load_smoke_test.go`.
- **Exit:** route table matches Java; filters tested; green.

### Phase 9 — Validation & cutover
- **Status:** not started.
- **Tasks:** `go build/test/vet` green all modules (met continuously); Pact contract tests
  (`tests/contract`); k6 load test at 2× peak (`tests/load/k6_script.js`); observability
  (metrics/traces/logs/alerts); strangler-fig cutover via gateway with parallel run.
- **Test:** CI workflow `.github/workflows/go-ci.yml` runs build/vet/test; contract + load
  gates before cutover.
- **Exit:** contract + load pass; Java decommissioned.

---

## 5. Recommended execution order (unchanged, with Phase 1 marked done)

```
1 Cross-cutting ✅ → 2 platform-lib → 3 identity → 4 catalog → 5 commerce
→ 6 engagement → 7 admin → 8 gateway → 9 validation
```

## 6. Definition of done (100%)
- [ ] All 1,194 Java main files have a Go behavioral equivalent (endpoint-level).
- [ ] Zero dead/unwired code; zero stub repos reachable from `main`.
- [ ] Outbox/event/saga/messaging functional and consumed.
- [ ] Config externalized + JWT authz on every route.
- [ ] Contract + load tests pass; Java decommissioned.
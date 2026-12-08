# Bhukkad Backend — Java → Go Fiber Migration Completion Plan

**Status:** DRAFT — to be executed  
**Target:** 100% behavioral parity with the Java/SpringBoot baseline across all 7 services + platform-lib  
**Baseline (Java):** 1,194 main files, 103 controllers, ~102 domain services, ~104 entities  
**Current Go state:** ~30–35% business-logic coverage (per deleted `UNIMPLEMENTED_BUSINESS_LOGIC.md` / `REMAINING_WORK_100_PERCENT_FINAL.md`, recoverable via `git show 95cc01eb^:<file>`)

---

## 1. Executive Summary — current state is NOT 100%

Commit `95cc01eb` ("Complete Java to Go Fiber migration - 100% business logic migrated") removed all 1,716 Java files, but the claim is inaccurate. The project's own deleted tracking docs state:

- Overall business-logic coverage ≈ **30–35%**
- **~60% of controllers** and **~70% of domain-service logic** remain unported
- File coverage ≈ 16% (188/1,194 Go files)

Evidence in the current tree:

| Evidence | Detail |
|----------|--------|
| `services/catalog/cmd/api/missing_endpoints.go` | 1,372 lines, ~50 endpoints; wired in `main.go:141`; many handlers are stubs/no-ops with comments like "This would need a service method" |
| `services/identity/cmd/api/missing_endpoints.go` | 524 lines; wired in `main.go:234`; mix of real DB-backed ops and stubs |
| `services/admin/cmd/api/missing_endpoints.go` | 88 lines, 38 endpoints; **NOT wired** anywhere; every handler returns `501 NotImplemented` (dead code) |
| Route count vs Postman | Postman collection documents **445 endpoints**; current Go registrations ≈ **385** (incl. stubs), and many services have near-zero surface: tenant 0, gateway 7 (proxy only), notification 7 |
| Build | `services/admin` fails to compile (`go-redis.v9` legacy import vs `go-redis/v9` in `go.mod`) |
| `feat/*-missing-controllers` branches | All at `a054904c` (behind main); contain no missing controllers — older snapshots only |

This document enumerates every remaining migration point, organized by phase and service, with concrete, ordered steps to reach 100%.

---

## 2. Migration standards & conventions (apply to every step)

Follow the patterns already established in the Go codebase so new code is consistent, reviewable, and testable.

### 2.1 Layering (clean architecture, per service)
```
cmd/api/main.go               — wire repos, services, handlers, register routes
internal/handler/*.go         — Fiber handlers (HTTP contract), no business logic
internal/service/*.go         — domain service (business logic, transactions)
internal/repository/*.go      — SQL access (pgx), no business logic
internal/entity/*.go          — DB row structs
internal/model/*.go           — API request/response DTOs
internal/domain/*             — value objects, domain repos/services (platform style)
internal/infrastructure/*     — cache, messaging, grpc, external clients
```

### 2.2 Handler pattern (from `catalog_handler.go`)
```go
type CatalogHandler struct {
    service *service.CatalogService
    tracer  trace.Tracer
}
func (h *CatalogHandler) startSpan(ctx, name) (context.Context, trace.Span) {
    return tracing.StartSpan(ctx, name)
}
func (h *CatalogHandler) Xxx(c *fiber.Ctx) error {
    ctx, span := h.startSpan(c.Context(), "Xxx")
    defer span.End()
    // parse input, call service, return JSON
}
```

### 2.3 Service pattern
- Constructor takes all repository dependencies (constructor injection).
- Methods take `ctx context.Context` first.
- Return `(result, error)`; never swallow errors.
- Use `tracing.StartSpan` for observability.

### 2.4 Repository pattern
- pgx-based (`database.Pool` / `pgxpool.Pool`).
- Methods return domain entities or `(*Entity, error)` / slices.
- No business logic; SQL only.

### 2.5 Route registration
- All routes under `/api/v1`.
- Group by domain: `/admin/...`, `/public/...`, `/owner/...`, `/internal/...`.
- Protect with auth middleware (currently stubbed in most services — wire real JWT validation via `platform/auth`).

### 2.6 Logging & observability
- Use `log/slog` + `zap` where existing; parameterized logging: `slog.Error("op failed", "error", err, "id", id)`.
- Start a trace span in every handler (`tracing.StartSpan`).
- Never log secrets/tokens/PII.

### 2.7 Testing
- Every new handler/service gets a `_test.go` using existing `testutil` + `testify`.
- Run `go test ./...` per module before marking a phase complete.

---

## 3. Buildability gate (prerequisite)

Before writing migration code, the whole workspace must compile.

### 3.1 Fix `services/admin` build breakage
**File:** `services/admin/cmd/api/main.go:32`  
**Problem:** imports `github.com/redis/go-redis.v9` (legacy dot path); `go.mod` requires `github.com/redis/go-redis/v9`.

**Steps:**
1. Change import in `main.go` from `github.com/redis/go-redis.v9` → `github.com/redis/go-redis/v9`.
2. Verify `redis.NewClient(&redis.Options{...})` API matches v9 (it does — same package name `redis`).
3. Run `cd services/admin && go build ./...` — must exit 0.
4. Run `go build ./...` from repo root using `go.work` — all 11 modules must compile.

**Definition of done:** `go build ./...` passes for `gen/go`, `platform`, and all `services/*` modules.

---

## 4. Phase 0 — platform-lib (foundation; blocks all services)

platform-lib provides cross-cutting concerns used by every service. The deleted docs list these gaps.

### 4.1 AWS typed clients (replace `Client interface{}` placeholders)
**Location:** `platform/aws/` — 39 response structs are `Client interface{}` placeholders.

**Services to implement (per deleted doc A1):**
IAM, KMS, Cognito, CloudFront, CloudTrail, GuardDuty, SecurityHub, WAFv2, Athena, Glue, Comprehend, Rekognition, Translate, StepFunctions, CloudFormation, ServiceCatalog, Config, ApplicationAutoScaling, EC2, ECS, EKS, ElastiCache, DAX, RDS, OpenSearchServerless, Firehose, Pipes, Route53, X-Ray, Backup, CloudWatchLogs, CloudWatch, SQS Extended, SSM, DynamoDB, EventBridge, Kinesis, Lambda, SecretsManager.

**Migration steps:**
1. For each AWS service `X`, create `platform/aws/x_service.go` defining a `Client` interface with the methods listed in the deleted doc (e.g. `ListUsers/CreateUser/DeleteUser` for IAM).
2. Add a concrete implementation using the official AWS SDK v2 (`github.com/aws/aws-sdk-v2`), wired via `platform/aws/aws_client.go` factory that reads region/credentials from env or `platform/secrets`.
3. Replace every `Client interface{}` placeholder in the 39 response structs with the typed client interface.
4. Add unit tests using `aws-sdk-v2` mocks or `testify/mock`.
5. Do **not** hardcode credentials — use `platform/secrets` (Env/File backend now, Secrets Manager later, see 4.7).

### 4.2 Storage — S3 backend
**Current:** `platform/storage` has Local/Memory/CloudFront only.  
**Missing:** S3-backed storage.

**Steps:**
1. Add `platform/storage/s3_storage.go` implementing the existing `Storage` interface using AWS SDK v2 S3.
2. Register it in the storage factory behind an env flag (`STORAGE_BACKEND=s3`).
3. Add `CloudFrontSignedUrlProvider` invalidation support (referenced in deleted doc).

### 4.3 Cache invalidation aspects
**Current:** `platform/cache` has markers only; `CacheInvalidationListenerStarter.Start` is a stub.  
**Missing:** `InvalidatePattern` for RedisCache (SCAN-capable), `CacheInvalidationSubscriber` (Redis pub/sub).

**Steps:**
1. Implement `InvalidatePattern(pattern string)` in `platform/cache/redis_cache.go` using `SCAN` + `DEL` (or `UNLINK`).
2. Implement `CacheInvalidationListenerStarter.Start()` that subscribes to a Redis invalidation channel and evicts matching local/Redis keys.
3. Wire the invalidation aspect into service cache writes (see per-service cache sections).

### 4.4 Scheduling — distributed lock + Cron
**Current:** `DistributedLock` exists but `Scheduler.executeTasks` doesn't skip when lock not acquired; Cron expressions not honored (interval-only).

**Steps:**
1. Wire `DistributedLock` into `Scheduler.executeTasks`: acquire lock before running a task; skip if not acquired; release on completion.
2. Add cron-expression parsing (e.g. `github.com/robfig/cron/v3`) and honor `Cron` fields alongside interval schedules.
3. Add unit tests for lock skip and cron scheduling.

### 4.5 Datasource read/write + shard routing
**Current:** `ReadReplicaRoutingDataSource.GetClient` doesn't honor `UseReadReplica` context; `ShardRouter` absent; `DynamicHikariPoolConfig` inert.

**Steps:**
1. Implement read-replica selection: when ctx has `UseReadReplica=true`, route to replica pool.
2. Implement `ShardRouter` sharding by tenant ID (consistent hash or range).
3. Implement `DynamicHikariPoolConfig` live pool tuning (adjust max idle/open based on metrics).
4. Add tests for routing decisions.

### 4.6 Kafka — exactly-once + rebalance + lag logger
**Current:** Kafka producer/consumer exists; no exactly-once/transactional offsets, no rebalance lifecycle hooks, no `KafkaLagLogger`.

**Steps:**
1. Enable sarama `Idempotent` + `Transactions` on the producer; commit offsets transactionally after processing.
2. Add rebalance lifecycle hooks (`OnPartitionsAssigned`/`OnPartitionsRevoked`/`OnLost`).
3. Implement `KafkaLagLogger` (consumer-group lag per topic/partition, logged periodically).
4. Add integration tests against a local Kafka (docker-compose).

### 4.7 Notifier / Webhook real senders + Secrets Manager backend
**Current:** `TwilioSmsSender`, `ResilientNotificationChannel` are no-op; `platform/secrets` is Env/File only.

**Steps:**
1. Implement `TwilioSmsSender` (Twilio REST client) and wire into `ResilientNotificationChannel` with circuit breaker + retry (use `platform/resilience`).
2. Implement `AWSSecretsManagerBackend` + `VaultBackend` in `platform/secrets`, behind env `SECRETS_BACKEND`.
3. Migrate existing Env/File secret reads to the new abstraction.

---

## 5. Phase A — Identity

**Coverage:** ~55% (per deleted doc). Java: 12 controllers, 11 domain services. Go: ~10 handlers wired (17 svcs), 1 stub repo.

### 5.1 Controllers to add/complete

| Controller | Endpoints | Status |
|------------|-----------|--------|
| `CustomerController` | favorites add/remove/list, consent record/withdraw | MISSING |
| `CustomerSelfController` | GET/PUT profile, referral info, self favorites, address CRUD, GDPR export/delete | PARTIAL (main.go lines 200-210) |
| `CustomerAccountController` | notification-prefs, membership status, compliance export, data-export | MISSING |
| `AdminUserInternalController` | list/verify/activate/deactivate/erase | PARTIAL (missing_endpoints internal/admin) |
| `ComplianceController` | consent list/set/withdraw/satisfied + export | PARTIAL |
| `TenantController` | by-domain, verify-domain, features GET/PUT | MISSING |
| `AffiliateController` | PUT code, stats, track-signup | MISSING |
| `JwksController` | serve real RSA public JWKS | PARTIAL (platform/auth/jwks.go exists) |
| `KeyRotationController` | /status, /refresh | MISSING (currently static) |
| `PlatformController` | cities, tenants/{domain} | PARTIAL (missing_endpoints) |

**Migration steps per controller:**
1. Create entity + repository (SQL-backed) if missing: `RefreshToken`, `ApiKey`, `ConsentRecord`, `Tenant`, `AffiliateCode`, `CustomerAddress`, `CustomerFavorite`.
2. Implement domain service methods (see 5.2).
3. Add Fiber handler in `services/identity/internal/handler/` following `catalog_handler.go` pattern.
4. Register routes in `services/identity/cmd/api/main.go` under `/api/v1`.
5. Replace stub implementations in `missing_endpoints.go` with real service calls; then absorb `missing_endpoints.go` routes into the main handler and delete the file.

### 5.2 Services to complete

| Service | Method | Gap |
|---------|--------|-----|
| `IdentityService.Register` | create users row + owner/agent profile + publish event + referralService.initializeNewCustomer | PARTIAL |
| `RefreshTokenService.revokeAccessEpoch` | Redis JWT epoch | NO-OP |
| `TotpService` | admin secret path | MISSING |
| `AffiliateService.getStats` | — | MISSING |
| `IdentityEventPublisher.enqueue` | real outbox | NO-OP |
| `RsaSigningKeys` | load from config | MISSING |
| `CustomUserDetailsService.LoadUserByUsername` | — | MISSING |
| `DevAdminBootstrap` | — | MISSING |

**Steps:**
1. Implement `Register` end-to-end in `services/identity/internal/service/`: insert `users`, create owner/agent profile, publish `CustomerRegistered` event via outbox, call `ReferralService.InitializeNewCustomer`.
2. Implement `revokeAccessEpoch` using Redis (`platform/redis`) to maintain a JWT revocation epoch per user.
3. Implement TOTP admin path (generate/validate admin recovery codes).
4. Implement `AffiliateService.getStats` aggregating affiliate code usage from DB.
5. Wire `IdentityEventPublisher.enqueue` to platform-lib outbox (SQL outbox + Kafka relay).
6. Load RSA signing keys from config/`platform/secrets` instead of static.

### 5.3 Repos & config/security
- `RefreshTokenRepository`: add cleanup of expired tokens.
- `ApiKeyRepository`: add scopes validation.
- `SecurityConfig` (JWT filter chain), `JwtProperties`, `RsaKeyProperties` — port from Java Spring Security config to Fiber middleware using `platform/auth`.

---

## 6. Phase B — Catalog

**Coverage:** ~20%. Java: 25 controllers, 29 domain services. Go: ~6 handlers wired (15 svcs).

`services/catalog/cmd/api/missing_endpoints.go` already registers ~50 endpoints but many handlers are stubs. The plan: replace stubs with real implementations, then consolidate into `catalog_handler.go` and delete `missing_endpoints.go`.

### 6.1 Controllers to complete (19 remaining per deleted doc)

| Controller | Endpoints |
|------------|-----------|
| `AdminRestaurantController` | create/update/deactivate/list/metrics (8 eps) |
| `RestaurantOwnerController` | claim/menu/metrics (8 eps) |
| `InternalRestaurantController` | internal lookup |
| `TenantController` | tenant CRUD |
| `MenuCategoryController` | POST/PUT/DELETE |
| `MenuCategoryCompatController` | pricing rules, happy-hour |
| `MenuOpsController` | 16 eps |
| `MenuBulkController` | — |
| `InternalMenuController` | — |
| `MenuVersionController` | `/{id}/preview` |
| `ReviewController` | menu-item reviews, my-reviews, restaurant alias |
| `DynamicPricingController` | /pricing + happy-hour |
| `InventoryAlertController` | /inventory/alerts |
| `InventoryStockReservationController` | enabled/reserve/sync/release |
| `ExperimentAdminController` | /admin/experiments/{key}/exposures |
| `PromotionEvaluateController` | core engine |
| `FeedController` | /feed, /home/feed, /mobile/feed, /feed/banners |
| `SurpriseMeController` | — |
| `PublicBrowseController` | 14 eps |
| `RecommendationController` | reorder/collab/time-aware/feed-rank |

### 6.2 Domain services to complete (25 remaining)

| Service | Key methods |
|---------|-------------|
| `PromotionEngineService` | best-discount, buy-X-get-Y, eligibility, usage limits |
| `PromotionAdminService` | — |
| `StockReservationService` | atomic decrement/restore, compensation, Redis mirror |
| `ExperimentAssignmentService` | bucketing/variant/exposure counts |
| `RestaurantAdminService` / `RestaurantDashboardService` / `RestaurantBusyService` | — |
| `TenantService` / `LocationService` | — |
| `MenuSearchService` / `OptimizedSearchService` (4-tier) | — |
| `SearchSyncProjectionService` | Elasticsearch sync |
| `RecommendationQueryService` | reorder/collaborative/time-aware/feed-rank |
| `MenuVersionService` | snapshot JSON/preview/latestVersion/race-retry |
| `ReviewService.Moderate` | persist (currently no-op) |
| `RestaurantQueryService` | menuSnapshot/preWarmMenuCache/preWarmFeedCache |

### 6.3 Entities & repos to complete
**Entities missing:** `Tenant`, `MenuItemSearchEntity`, `RestaurantSearchEntity`, `RestaurantDocument`; complete `MenuItem`/`Review`/`Restaurant`/`PromoBanner` fields.  
**Repos missing:** `CustomizationChoiceRepository`, `CustomizationOptionRepository`, `TenantRepository`, `RestaurantSearchRepository`, `MenuItemSearchRepository`. Complete partial methods: stock atomic, active filters, counts.

### 6.4 Migration steps for catalog
1. **Entities/models:** Add missing entities under `services/catalog/internal/entity/` and DTOs under `internal/model/`.
2. **Repositories:** Implement missing repos under `internal/repository/` using `database.Pool` (pgx). Add missing methods to existing repos.
3. **Services:** Implement the service methods above in `services/catalog/internal/service/catalog_service.go` (or split into domain service files). Use transactions for stock reservation/decrement.
4. **Handlers:** Replace every stub in `missing_endpoints.go` with a real call to `catalogService`. Implement missing handlers in `catalog_handler.go` / `catalog_extended.go` / `catalog_extra.go`.
5. **Routes:** Move routes from `missing_endpoints.go` into `CatalogHandler.RegisterRoutes` (or dedicated handler `RegisterRoutes`), then delete `missing_endpoints.go`.
6. **Wire:** Register new handlers/repos in `cmd/api/main.go` and pass to handlers.
7. **Tests:** Add handler + service unit tests; integration tests for stock reservation atomicity.

---

## 7. Phase C — Commerce

**Coverage:** ~25%. Java: 33 controllers, 38 domain services. Go: ~10 handlers wired (10 svcs). `services/commerce/cmd/api/` has **no** `missing_endpoints.go` — gaps were never acknowledged in code.

### 7.1 Controllers to add (23 remaining)

| Controller | Endpoints |
|------------|-----------|
| `OrderController` | cancel/details/cursor |
| `CustomerOrderController` | — |
| `LegacyOrderCompatController` | async/jobs/cursor/track/scheduled/batch/export/stats |
| `OrderGrowthController` | timeline |
| `CouponController` | — |
| `OrderAdjunctController` | — |
| `OrderAssistController` | — |
| `OrderOpsController` | — |
| `OrderStreamController` | SSE |
| `DisputeController` | — |
| `InternalOrderController` | — |
| `InternalRecommendationController` | — |
| `AdminOrderInternalController` | — |
| `DeliveryTruthAliasController` | — |
| `SocialSelfCompatController` | — |
| `PaymentController` | GET by id/order |
| `WalletController` | balance/txns/credit/debit |
| `InternalPaymentController` | — |
| `PaymentOperationsController` | — |
| `PaymentWebhookController` | — |
| `DeliveryPaymentController` | — |
| `AdminZoneController` | — |
| `CityInternalController` | — |
| `RiderSelfController` / `RiderWalletController` | — |
| `ServiceabilityController` / `ServiceabilityCheckController` | — |

### 7.2 Domain services to add (30 remaining)

| Service | Key methods |
|---------|-------------|
| `CouponService` | — |
| `OrderInvoiceService` | — |
| `OrderReorderService` | — |
| `OrderArchiveService` | — |
| `AsyncOrderCreateService` | — |
| `OrderCreateIdempotencyService` | — |
| `OrderCreateJobService` | — |
| `StuckOrderSweep` | — |
| `SubscriptionScheduler` | — |
| `PaymentSagaEventConsumer` / `SagaOutcome` | — |
| `SocialOrderService` | — |
| `ScheduledOrderProcessor/Validator` | — |
| `AutoRefundService` / `CodWalletService` | — |
| `InternalPaymentService` / `OrderAmountResolver` | — |
| `RiderEarningService` / `SettlementAutomationService` | — |
| `EtaService` / `RiderProximityMatcher` / `RiderOpsService` | — |
| `DeliveryOpsService` / `RiderLocationRetentionService` | — |
| distance calculators | — |

### 7.3 Entities missing (19)

`Coupon`, `CouponUsage`, `GiftOrder`, `GroupOrderMember`, `OrderDeliveryProof`, `OrderEtaSnapshot`, `OrderInvoice`, `AgentCodWallet`, `CodWalletLedger`, `CommissionTier`, `RiderEarning`, `AgentActiveLoad`, `AgentShift`, `CityConfig`, `DeliveryZone`, `RiderDeliveryBatch`, `RiderDeliveryBatchOrder`, `RiderLocationUpdate`, `ZoneSurgeRule`.

### 7.4 Migration steps for commerce
1. Create missing entities + repos under `services/commerce/internal/entity/` and `internal/repository/{order,payment,fulfillment,delivery}/`.
2. Implement domain services under `internal/service/{order,payment,fulfillment,delivery,batch,eta,pricing}/` (some exist as stubs — complete them).
3. Implement the outbox/saga wiring already started: `services/commerce/internal/outbox/`, `internal/saga/`, `internal/consumer/`.
4. Add Fiber handlers under `internal/handler/{order,payment,wallet,delivery,fulfillment}/`; register routes in `cmd/api/main.go`.
5. Implement `PaymentWebhookController` (Razorpay-like PSP webhook with idempotency, fail-closed preflight).
6. Implement SSE `OrderStreamController`.
7. Create `services/commerce/cmd/api/missing_endpoints.go` temporarily if needed, then consolidate into handlers and delete.
8. Tests: order saga, payment idempotency, wallet credit/debit atomicity.

---

## 8. Phase D — Engagement

**Coverage:** ~20%. Java: 14 controllers, 25 domain services. Go: ~6 handlers wired (14 svcs).

### 8.1 Controllers to add (8 remaining)

| Controller | Endpoints |
|------------|-----------|
| `PostController` | DELETE/comments/nearby |
| `OrderFromPostController` | — |
| `ChatBotController` | SSE AI |
| `FraudController` | cases/stats/review |
| `GrowthController` | loyalty credit/redeem/referral stats |
| `LoyaltySelfController` | — |
| `LiveStreamController` | SSE kitchen/rider/order |
| `ReferralController` | 13 eps |
| `FraudAlertController` | — |
| `SurveyController` | ratings/trending |
| `ChatWebSocketController` | STOMP |

### 8.2 Domain services to add

AI tools (16): `SupportBotService`, `IntentClassifier`/`KeywordIntentClassifier`, `VectorStore`/`InMemoryVectorStore`/`PgVectorStore`, `EmbeddingProvider`/`SimpleEmbeddingProvider`, `OrderLookupTool`/`OrderTrackingTool`/`DevOrder*`, `RefundTool`/`DevRefundTool`, `SupportTicketTool(Impl)`/`DevSupportTicketTool`, `PiiRedactor`, `KnowledgeIngestionService`, `KnowledgeSourceProvider`/`StaticKnowledgeSourceProvider`, `EvaluationHarness`.

Others: `LikeCounterManager`, `LikeSyncService`, `PostOrderConversionService`, `OrderFromPostIdempotencyService`, `LoyaltyReconciliationService`, `ReferralTrackingService`, `OrderLiveRelay`/`RedisOrderLiveRelay`, `OrderLiveReplayStore`/`Redis`, `OrderLiveSseBridge`, `SseHeartbeatScheduler`, `OrderLiveEventConsumer`, `TrendingDishService`, `FraudScoringEngine`, `AttachmentValidator`, real Notification senders (Twilio/Resilient with CB/retry), `AttachmentService`.

### 8.3 Migration steps for engagement
1. Social core (post/like/comment) exists — complete `PostController` DELETE/comments/nearby.
2. Implement AI support-bot stack: intent classifier, vector store (pgvector), embedding provider, tools (order lookup, refund, ticket), PII redactor, knowledge ingestion.
3. Implement loyalty & referral services + controllers.
4. Implement live order updates: SSE bridge, heartbeat scheduler, Redis replay store, event consumer.
5. Implement fraud scoring engine + alert controller; real notification senders with circuit breaker/retry.
6. Implement WebSocket/STOMP chat controller.
7. Tests: SSE broadcast, vector search, fraud scoring.

---

## 9. Phase E — Admin

**Coverage:** ~25%. Java: 16 controllers, 15 domain services. Go: ~6 handlers wired (6 svcs). `services/admin/cmd/api/missing_endpoints.go` has 38 endpoints but returns `501 NotImplemented` for all and is **not wired**.

### 9.1 Controllers to add (13 remaining)

| Controller | Endpoints |
|------------|-----------|
| `AdminController` | route |
| `AdminGrowthController` | — |
| `ExperimentAdminController` | exposures |
| `FeatureFlagController` | — |
| `ChurnAdminController` | — |
| `ComplianceController` | audit-logs + signed export |
| `CustomerComplianceController` | — |
| `AnalyticsExportController` | streaming CSV |
| `AdminOpsController` | 12 eps |
| `AdminUserOpsController` | — |
| `AdminPromotionController` | — |
| `AdminOperationsController` | — |
| `FraudScoringController` | rule-based |
| `SupportTicketController` | admin list/status |
| `DisputeController` | — |
| `DlqManagementController` | — |

### 9.2 Domain services to add (11 remaining)

`AnalyticsExportService` (CSV + formula-injection guard), `ChurnService`, `ConsentService`, `DataExportService`, `DataRetentionService`, `FeatureFlagService` (Redis + pub/sub + rollout), `ExperimentAssignmentService` (bucketing/exposure), `FraudRiskScoringService`, `FraudAnalyticsService`, `ApiKeyService`, `TenantMeteringService`, `DisputeResolutionServiceImpl`.

### 9.3 Entities missing (9)

`ChurnScore`, `AnalyticsExportTask`, `ExperimentExposure`, `ApiKey`, `FeatureFlag`, `FraudReviewAction`, `DataExportRequest`, `ConsentRecord`, `Dispute`.

### 9.4 Migration steps for admin
1. **Fix build first** (Section 3.1).
2. Implement missing entities + repos under `internal/entity/`, `internal/repository/`.
3. Implement services under `internal/service/`. For `AnalyticsExportService`, stream CSV with formula-injection guard (prepend `'`/`=`/`@`/`+` to cells starting with those chars).
4. Implement handlers under `internal/handler/{auth,fraud,user,operations,growth,dashboard,review}/`. Replace every `stub` in `missing_endpoints.go` with a real implementation.
5. **Wire** `registerAdminMissingEndpoints` in `cmd/api/main.go` (currently not called), or better: absorb those routes into the proper handlers and delete `missing_endpoints.go`.
6. Add feature-flag Redis pub/sub + rollout; DLQ consumer/reprocess; compliance signed export.
7. Tests: fraud scoring, analytics export CSV, feature-flag rollout, DLQ reprocess.

---

## 10. Phase F — Gateway

**Coverage:** ~40%. Java: 1 controller (proxy). Go: JWT validator, config loader, proxy, health, basic middleware.

### 10.1 Filters/middleware to add

| Filter | Detail |
|--------|--------|
| Redis rate-limit (429) | — |
| Account lockout (Redis Lua) | — |
| Cache (Redis + write-on-miss) | — |
| Feature flags (Redis + pub/sub) | — |
| Kill switch | — |
| SSE URI rewrite | — |
| Secure cookie rewrite | — |
| Response size 413 | — |
| Response CORS dedupe | — |
| Hedging register+race | — |
| Streaming validation | — |
| Upstream error mapping | — |
| API-version deprecation | — |
| mTLS | — |
| Full route table with rewrites/retry/metrics | — |
| Wire dead `internal/redis/client.go` + dual-pool SSE relay | — |

### 10.2 Migration steps for gateway
1. Wire `services/gateway/internal/redis/client.go` (currently dead) into the gateway.
2. Implement Redis rate-limit middleware (token bucket or fixed window, return 429).
3. Implement cache middleware (Redis + write-on-miss).
4. Implement feature-flag middleware (Redis pub/sub).
5. Implement kill switch, secure cookie rewrite, response size 413, CORS dedupe.
6. Implement hedging (register + race) and upstream error mapping.
7. Build full route table with rewrites/retry/metrics; wire to downstream services (identity/catalog/commerce/engagement/admin/gateway).
8. Tests: rate limiting, routing, hedging, error mapping.

---

## 11. Phase G — Gap / near-zero services

These services have almost no HTTP surface and were not covered by the phase docs.

| Service | Current routes | Gap |
|---------|---------------|-----|
| `tenant` | 0 | gRPC handlers exist (`gen/go/tenant`); need HTTP controllers for tenant CRUD, by-domain, verify-domain, features |
| `notification` | 7 | Real senders (Twilio/Resilient), notification consumer, preferences, templates |
| `auth` | 43 | Reasonably covered (register/login/refresh/logout/MFA/sessions); verify against Java baseline |
| `platform-lib` | ~8 | Phase 0 (Section 4) |

### 11.1 Tenant migration steps
1. Implement HTTP handlers in `services/tenant/internal/handler/http/` for tenant CRUD, by-domain, verify-domain, features GET/PUT.
2. Register routes under `/api/v1/tenants/...`.
3. Wire repos (`TenantRepository`) already partially present.

### 11.2 Notification migration steps
1. Implement real SMS/email/push senders (Twilio, Resilient) with circuit breaker + retry (`platform/resilience`).
2. Implement notification consumer (Kafka/outbox) and preference store.
3. Add templates engine and delivery-status tracking.

---

## 12. Cross-cutting wiring & integration

Apply to all services after per-service controllers/services are implemented:

### 12.1 Dependency injection (main.go)
Each `cmd/api/main.go` must:
- Initialize `database.Pool` / `pgxpool`.
- Initialize all repositories.
- Initialize all services (constructor injection).
- Initialize handlers with services + tracer.
- Register routes under `/api/v1`.
- Register middleware (recover, CORS, limiter, auth, tracing).
- Start server with graceful shutdown.

### 12.2 Auth middleware wiring
Most services stub auth (`stubAuthService.AuthMiddleware()` returns `c.Next()`). Replace with real JWT validation:
- Use `platform/auth` JWKS manager (already wired in admin).
- Extract `Authorization: Bearer <token>`, validate against JWKS, set `user_id`/`role`/`tenant_id` in `c.Locals`.
- Protect admin/owner/internal routes with role checks.

### 12.3 Kafka / outbox wiring
- Every service that publishes domain events must use platform-lib outbox (SQL outbox + Kafka relay), not direct Kafka calls.
- Implement outbox consumers for each service's event types.

### 12.4 Observability
- Tracing span in every handler (`tracing.StartSpan`).
- Metrics endpoint (`/metrics`) already present in most services.
- Health endpoints (`/health/live`, `/health/ready`) present.

### 12.5 Configuration
- All env vars via `getEnv`/`getEnvInt` pattern or `config` package; no hardcoded URLs/credentials.
- Use `platform/secrets` for secrets.

---

## 13. Definition of Done (per service & overall)

A service is 100% migrated when:
- [ ] All Java controllers ported to Go Fiber handlers (matching Postman collection endpoints).
- [ ] All Java domain services ported to Go service layer.
- [ ] All Java entities ported to Go entities + SQL repositories.
- [ ] All handlers backed by real service calls (no `501 NotImplemented` stubs, no hardcoded dummy responses).
- [ ] `missing_endpoints.go` removed (routes absorbed into main handler).
- [ ] Auth middleware wired (not stubbed).
- [ ] Outbox/Kafka event publishing wired where the Java version published events.
- [ ] Module compiles (`go build ./...` exits 0).
- [ ] Handler + service unit tests pass (`go test ./...`).
- [ ] Routes registered under `/api/v1` and match the Postman collection.

Overall migration is 100% when:
- [ ] `go build ./...` passes for all 11 modules (gen/go, platform, all services).
- [ ] All `missing_endpoints.go` files deleted.
- [ ] All Phase 0–G items checked off.
- [ ] Route coverage ≥ Postman's 445 endpoints (real, non-stub implementations).
- [ ] Full test suite green.

---

## 14. Suggested execution order

1. **Fix build** — Section 3.1 (admin `go-redis` import).
2. **Phase 0 platform-lib** — AWS typed clients, storage S3, cache invalidation, scheduling, datasource, Kafka, notifier/secrets (blocks everything).
3. **Phase A Identity** — controllers + services + repos.
4. **Phase B Catalog** — replace `missing_endpoints.go` stubs, complete 19 controllers + 25 services.
5. **Phase C Commerce** — 23 controllers + 30 services + 19 entities.
6. **Phase D Engagement** — 11 controllers + AI tools + live updates + notifications.
7. **Phase E Admin** — wire + implement `missing_endpoints.go`, 13 controllers + 11 services.
8. **Phase F Gateway** — all middleware filters + route table.
9. **Phase G** — tenant HTTP, notification real senders.
10. **Cross-cutting** — auth wiring, outbox, observability, config.
11. **Verify** — build, tests, route-count vs Postman (445), delete all `missing_endpoints.go`.

---

**Appendix — recovered deleted docs (source of truth for gaps):**
- `git show 95cc01eb^:UNIMPLEMENTED_BUSINESS_LOGIC.md` — per-phase unimplemented controllers/services/entities.
- `git show 95cc01eb^:REMAINING_WORK_100_PERCENT_FINAL.md` — checkbox-level remaining work (Phase A–B listed above; phases C–F truncated in recovery but enumerated in this plan from the identity/catalog/commerce sections).

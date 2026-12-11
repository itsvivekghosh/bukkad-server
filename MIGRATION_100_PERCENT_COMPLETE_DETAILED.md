# Bhukkad Backend — Java → Go Fiber Migration: Complete Implementation Guide

> **Status:** Authoritative reference for 100% migration completion  
> **Baseline (Java):** 1,194 main files, 103 controllers, ~102 domain services, ~104 entities  
> **Current Go State:** ~30–35% business-logic coverage; all 11 modules compile; 385 routes registered (incl. stubs) vs 445 Postman endpoints  
> **Target:** 100% behavioral parity across all 7 services + platform-lib  

---

## Executive Summary

**The migration is NOT 100% complete.** Commits `95cc01eb` and `41592277` claiming "100% business logic migrated" are inaccurate. The project's own deleted tracking documents (`UNIMPLEMENTED_BUSINESS_LOGIC.md`, `REMAINING_WORK_100_PERCENT_FINAL.md`) confirm:

- **~60% of controllers** and **~70% of domain-service logic** remain unported
- **File coverage ≈ 16%** (188/1,194 Go files)
- **Overall business-logic coverage ≈ 30–35%**

This document provides the complete, actionable roadmap to reach 100%.

---

## Migration Standards & Conventions (Mandatory for All Work)

### Layering (Clean Architecture per Service)
```
cmd/api/main.go               — wire repos, services, handlers, register routes
internal/handler/*.go         — Fiber handlers (HTTP contract only, no business logic)
internal/service/*.go         — domain service (business logic, transactions)
internal/repository/*.go      — SQL access (pgx), no business logic
internal/entity/*.go          — DB row structs
internal/model/*.go           — API request/response DTOs
internal/domain/*             — value objects, domain repos/services (platform style)
internal/infrastructure/*     — cache, messaging, grpc, external clients
```

### Handler Pattern (from `catalog_handler.go`)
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

### Service Pattern
- Constructor takes all repository dependencies (constructor injection)
- Methods take `ctx context.Context` first
- Return `(result, error)`; never swallow errors
- Use `tracing.StartSpan` for observability

### Repository Pattern
- pgx-based (`database.Pool` / `pgxpool.Pool`)
- Methods return domain entities or `(*Entity, error)` / slices
- No business logic; SQL only

### Route Registration
- All routes under `/api/v1`
- Group by domain: `/admin/...`, `/public/...`, `/owner/...`, `/internal/...`
- Protect with auth middleware (wire real JWT validation via `platform/auth`)

### Logging & Observability
- Use `log/slog` + `zap` where existing; parameterized logging: `slog.Error("op failed", "error", err, "id", id)`
- Start a trace span in every handler (`tracing.StartSpan`)
- Never log secrets/tokens/PII

### Testing
- Every new handler/service gets a `_test.go` using existing `testutil` + `testify`
- Run `go test ./...` per module before marking a phase complete

---

## Phase 0 — Platform-Lib (Foundation; Blocks All Services)

*Platform-lib provides cross-cutting concerns used by every service. Must complete first.*

### 0.1 AWS Typed Clients (Replace `Client interface{}` Placeholders)

**Location:** `platform/aws/` — 39 response structs are `Client interface{}` placeholders.

**Services to Implement:**
IAM, KMS, Cognito, CloudFront, CloudTrail, GuardDuty, SecurityHub, WAFv2, Athena, Glue, Comprehend, Rekognition, Translate, StepFunctions, CloudFormation, ServiceCatalog, Config, ApplicationAutoScaling, EC2, ECS, EKS, ElastiCache, DAX, RDS, OpenSearchServerless, Firehose, Pipes, Route53, X-Ray, Backup, CloudWatchLogs, CloudWatch, SQS Extended, SSM, DynamoDB, EventBridge, Kinesis, Lambda, SecretsManager.

**Migration Steps:**
1. For each AWS service `X`, create `platform/aws/x_service.go` defining a `Client` interface with required methods (e.g., `ListUsers/CreateUser/DeleteUser` for IAM).
2. Add concrete implementation using AWS SDK v2 (`github.com/aws/aws-sdk-go-v2`) in `platform/aws/x_service_impl.go`.
3. Wire via `platform/aws/aws_client.go` factory that reads region/credentials from env or `platform/secrets`.
4. Replace every `Client interface{}` placeholder in the 39 response structs with the typed client interface.
5. Add unit tests using `aws-sdk-go-v2` mocks or `testify/mock`.
6. **Do not hardcode credentials** — use `platform/secrets` (Env/File backend now, Secrets Manager later).

### 0.2 Storage — S3 Backend

**Current:** `platform/storage` has Local/Memory/CloudFront only.  
**Missing:** S3-backed storage.

**Steps:**
1. Add `platform/storage/s3_storage.go` implementing the existing `Storage` interface using AWS SDK v2 S3.
2. Register it in the storage factory behind an env flag (`STORAGE_BACKEND=s3`).
3. Add `CloudFrontSignedUrlProvider` invalidation support.

### 0.3 Cache Invalidation Aspects

**Current:** `platform/cache` has markers only; `CacheInvalidationListenerStarter.Start` is a stub.  
**Missing:** `InvalidatePattern` for RedisCache (SCAN-capable), `CacheInvalidationSubscriber` (Redis pub/sub).

**Steps:**
1. Implement `InvalidatePattern(pattern string)` in `platform/cache/redis_cache.go` using `SCAN` + `DEL` (or `UNLINK`).
2. Implement `CacheInvalidationListenerStarter.Start()` that subscribes to a Redis invalidation channel and evicts matching local/Redis keys.
3. Wire the invalidation aspect into service cache writes (see per-service cache sections).

### 0.4 Scheduling — Distributed Lock + Cron

**Current:** `DistributedLock` exists but `Scheduler.executeTasks` doesn't skip when lock not acquired; Cron expressions not honored (interval-only).

**Steps:**
1. Wire `DistributedLock` into `Scheduler.executeTasks`: acquire lock before running a task; skip if not acquired; release on completion.
2. Add cron-expression parsing (e.g., `github.com/robfig/cron/v3`) and honor `Cron` fields alongside interval schedules.
3. Add unit tests for lock skip and cron scheduling.

### 0.5 Datasource Read/Write + Shard Routing

**Current:** `ReadReplicaRoutingDataSource.GetClient` doesn't honor `UseReadReplica` context; `ShardRouter` absent; `DynamicHikariPoolConfig` inert.

**Steps:**
1. Implement read-replica selection: when ctx has `UseReadReplica=true`, route to replica pool.
2. Implement `ShardRouter` sharding by tenant ID (consistent hash or range).
3. Implement `DynamicHikariPoolConfig` live pool tuning (adjust max idle/open based on metrics).
4. Add tests for routing decisions.

### 0.6 Kafka — Exactly-Once + Rebalance + Lag Logger

**Current:** Kafka producer/consumer exists; no exactly-once/transactional offsets, no rebalance lifecycle hooks, no `KafkaLagLogger`.

**Steps:**
1. Enable sarama `Idempotent` + `Transactions` on the producer; commit offsets transactionally after processing.
2. Add rebalance lifecycle hooks (`OnPartitionsAssigned`/`OnPartitionsRevoked`/`OnLost`).
3. Implement `KafkaLagLogger` (consumer-group lag per topic/partition, logged periodically).
4. Add integration tests against a local Kafka (docker-compose).

### 0.7 Notifier / Webhook Real Senders + Secrets Manager Backend

**Current:** `TwilioSmsSender`, `ResilientNotificationChannel` are no-op; `platform/secrets` is Env/File only.

**Steps:**
1. Implement `TwilioSmsSender` (Twilio REST client) and wire into `ResilientNotificationChannel` with circuit breaker + retry (use `platform/resilience`).
2. Implement `AWSSecretsManagerBackend` + `VaultBackend` in `platform/secrets`, behind env `SECRETS_BACKEND`.
3. Migrate existing Env/File secret reads to the new abstraction.

---

## Phase A — Identity Service (Target: 100%)

**Current Coverage:** ~55% | Java: 12 controllers, 11 domain services | Go: ~10 handlers wired (17 services), 1 stub repo

### A.1 Controllers to Add/Complete

| Controller | Endpoints | Java Source Reference |
|------------|-----------|----------------------|
| `CustomerController` | favorites add/remove/list, consent record/withdraw | `CustomerController.java:37-74` |
| `CustomerSelfController` | GET/PUT profile, referral info, self favorites, address CRUD, GDPR export/delete | `:72-216` |
| `CustomerAccountController` | notification-prefs, membership status, compliance export, data-export | `:71-221` |
| `AdminUserInternalController` | list/verify/activate/deactivate/erase | `:37-134` |
| `ComplianceController` | consent list/set/withdraw/satisfied + export | `:53-114` |
| `TenantController` | by-domain, verify-domain, features GET/PUT | `:66-99` |
| `AffiliateController` | PUT code, stats, track-signup | `:47-70` |
| `JwksController` | serve real RSA public JWKS | `JwksController.java` |
| `KeyRotationController` | /status, /refresh | `KeyRotationController.java` |
| `PlatformController` | cities, tenants/{domain} | `PlatformController.java` |

**Migration Steps per Controller:**
1. Create entity + repository (SQL-backed) if missing: `RefreshToken`, `ApiKey`, `ConsentRecord`, `Tenant`, `AffiliateCode`, `CustomerAddress`, `CustomerFavorite`.
2. Implement domain service methods (see A.2).
3. Add Fiber handler in `services/identity/internal/handler/` following `catalog_handler.go` pattern.
4. Register routes in `services/identity/cmd/api/main.go` under `/api/v1`.
5. **Replace all 30+ stub functions in `main.go:267-398`** (register, login, refresh, logout, MFA, forgot/reset password, profile, addresses, favorites, referral, GDPR, device tokens — all returning 501) with real handler calls.
6. Absorb routes into proper handlers; delete stub functions.

### A.2 Services to Complete

| Service | Method | Gap | Implementation |
|---------|--------|-----|----------------|
| `IdentityService` | `Register` | create users row + owner/agent profile + publish event + referralService.initializeNewCustomer | Complete in `internal/service/identity_service.go` |
| `RefreshTokenService` | `revokeAccessEpoch` | Redis JWT epoch | Use `platform/redis` to maintain JWT revocation epoch per user |
| `TotpService` | admin secret path | generate/validate admin recovery codes | Add admin TOTP methods |
| `AffiliateService` | `getStats` | aggregate affiliate code usage from DB | SQL aggregation query |
| `IdentityEventPublisher` | `enqueue` | real outbox | Wire to platform-lib outbox (SQL outbox + Kafka relay) |
| `RsaSigningKeys` | load from config | currently static | Load from `platform/secrets` / config |
| `CustomUserDetailsService` | `LoadUserByUsername` | missing | Implement user lookup by username |
| `DevAdminBootstrap` | — | missing | Dev-only admin user creation |

### A.3 Repositories & Config/Security
- `RefreshTokenRepository`: add cleanup of expired tokens
- `ApiKeyRepository`: add scopes validation
- `SecurityConfig` (JWT filter chain), `JwtProperties`, `RsaKeyProperties` — port from Java Spring Security config to Fiber middleware using `platform/auth`

### A.4 Files to Create/Modify
```
services/identity/internal/entity/
  ├── refresh_token.go
  ├── api_key.go
  ├── consent_record.go
  ├── tenant.go
  ├── affiliate_code.go
  ├── customer_address.go
  └── customer_favorite.go

services/identity/internal/repository/
  ├── refresh_token_repository.go
  ├── api_key_repository.go
  ├── consent_repository.go
  ├── tenant_repository.go
  ├── affiliate_repository.go
  ├── address_repository.go
  └── favorite_repository.go

services/identity/internal/service/
  ├── identity_service.go          (complete Register)
  ├── refresh_token_service.go     (complete revokeAccessEpoch)
  ├── totp_service.go              (add admin path)
  ├── affiliate_service.go         (add getStats)
  ├── event_publisher.go           (wire outbox)
  ├── rsa_signing_keys.go          (load from config)
  ├── custom_user_details.go       (LoadUserByUsername)
  └── dev_admin_bootstrap.go

services/identity/internal/handler/
  ├── customer_handler.go
  ├── customer_self_handler.go
  ├── customer_account_handler.go
  ├── admin_user_internal_handler.go
  ├── compliance_handler.go
  ├── tenant_handler.go
  ├── affiliate_handler.go
  ├── jwks_handler.go
  ├── key_rotation_handler.go
  └── platform_handler.go

services/identity/cmd/api/main.go  (replace all 501 stubs, wire real handlers)
```

### A.5 Acceptance Criteria
- [ ] All 12 Java controllers ported to Go handlers
- [ ] All 11 domain services fully implemented
- [ ] All 7 entities created with SQL repositories
- [ ] Zero `501 NotImplemented` responses in identity service
- [ ] Auth middleware wired (not stubbed)
- [ ] Outbox event publishing for `CustomerRegistered` etc.
- [ ] `go build ./...` and `go test ./...` pass

---

## Phase B — Catalog Service (Target: 100%)

**Current Coverage:** ~20% | Java: 25 controllers, 29 domain services | Go: ~6 handlers wired (15 services), `missing_endpoints.go` has ~50 endpoints but many handlers are stubs

### B.1 Controllers to Complete (19 Remaining)

| Controller | Endpoints | Priority |
|------------|-----------|----------|
| `AdminRestaurantController` | create/update/deactivate/list/metrics (8) | HIGH |
| `RestaurantOwnerController` | claim/menu/metrics (8) | HIGH |
| `InternalRestaurantController` | internal lookup | MEDIUM |
| `TenantController` | tenant CRUD | HIGH |
| `MenuCategoryController` | POST/PUT/DELETE | HIGH |
| `MenuCategoryCompatController` | pricing rules, happy-hour | MEDIUM |
| `MenuOpsController` | 16 endpoints | HIGH |
| `MenuBulkController` | bulk create/update | HIGH |
| `InternalMenuController` | internal menu lookup | MEDIUM |
| `MenuVersionController` | `/{id}/preview` | HIGH |
| `ReviewController` | menu-item reviews, my-reviews, restaurant alias | HIGH |
| `DynamicPricingController` | `/pricing` + happy-hour | HIGH |
| `InventoryAlertController` | `/inventory/alerts` | HIGH |
| `InventoryStockReservationController` | enabled/reserve/sync/release | HIGH |
| `ExperimentAdminController` | `/admin/experiments/{key}/exposures` | MEDIUM |
| `PromotionEvaluateController` | core engine | HIGH |
| `FeedController` | `/feed`, `/home/feed`, `/mobile/feed`, `/feed/banners` | HIGH |
| `SurpriseMeController` | surprise me | MEDIUM |
| `PublicBrowseController` | 14 endpoints | HIGH |
| `RecommendationController` | reorder/collab/time-aware/feed-rank | HIGH |

### B.2 Domain Services to Complete (25 Remaining)

| Service | Key Methods |
|---------|-------------|
| `PromotionEngineService` | best-discount, buy-X-get-Y, eligibility, usage limits |
| `PromotionAdminService` | campaign CRUD |
| `StockReservationService` | atomic decrement/restore, compensation, Redis mirror |
| `ExperimentAssignmentService` | bucketing/variant/exposure counts |
| `RestaurantAdminService` / `RestaurantDashboardService` / `RestaurantBusyService` | admin CRUD, metrics, busy-mode |
| `TenantService` / `LocationService` | tenant CRUD, geo |
| `MenuSearchService` / `OptimizedSearchService` (4-tier) | search |
| `SearchSyncProjectionService` | Elasticsearch sync |
| `RecommendationQueryService` | reorder/collaborative/time-aware/feed-rank |
| `MenuVersionService` | snapshot JSON/preview/latestVersion/race-retry |
| `ReviewService.Moderate` | persist (currently no-op) |
| `RestaurantQueryService` | menuSnapshot/preWarmMenuCache/preWarmFeedCache |

### B.3 Entities & Repositories to Complete

**Entities Missing:** `Tenant`, `MenuItemSearchEntity`, `RestaurantSearchEntity`, `RestaurantDocument`; complete `MenuItem`/`Review`/`Restaurant`/`PromoBanner` fields.

**Repositories Missing:** `CustomizationChoiceRepository`, `CustomizationOptionRepository`, `TenantRepository`, `RestaurantSearchRepository`, `MenuItemSearchRepository`. Complete partial methods: stock atomic, active filters, counts.

### B.4 Migration Steps for Catalog

1. **Entities/Models:** Add missing entities under `services/catalog/internal/entity/` and DTOs under `internal/model/`.
2. **Repositories:** Implement missing repos under `internal/repository/` using `database.Pool` (pgx). Add missing methods to existing repos.
3. **Services:** Implement service methods in `services/catalog/internal/service/catalog_service.go` (or split into domain service files). Use transactions for stock reservation/decrement.
4. **Handlers:** Replace every stub in `catalog_extra.go` and `catalog_extended.go` with real service calls. **Fix all dummy responses** (e.g., `RespondToReview`, `GetOwnerAnalytics`, `GetOwnerSettlements`, `SetBusyMode`, `ClearBusyMode`, `GetOwnerDashboard`, `GetMenuItemReviews` — all currently return hardcoded empty data).
5. **Routes:** Move routes from `catalog_extended.go`/`catalog_extra.go` into `CatalogHandler.RegisterRoutes`, consolidate, and delete the extra handler files.
6. **Wire:** Register new handlers/repos in `cmd/api/main.go` and pass to handlers.
7. **Tests:** Add handler + service unit tests; integration tests for stock reservation atomicity.

### B.5 Files to Create/Modify
```
services/catalog/internal/entity/
  ├── tenant.go
  ├── menu_item_search_entity.go
  ├── restaurant_search_entity.go
  └── restaurant_document.go

services/catalog/internal/repository/
  ├── customization_choice_repository.go
  ├── customization_option_repository.go
  ├── tenant_repository.go
  ├── restaurant_search_repository.go
  └── menu_item_search_repository.go

services/catalog/internal/service/
  ├── promotion_engine_service.go
  ├── promotion_admin_service.go
  ├── stock_reservation_service.go
  ├── experiment_assignment_service.go
  ├── restaurant_admin_service.go
  ├── restaurant_dashboard_service.go
  ├── restaurant_busy_service.go
  ├── tenant_service.go
  ├── location_service.go
  ├── menu_search_service.go
  ├── optimized_search_service.go
  ├── search_sync_projection_service.go
  ├── recommendation_query_service.go
  ├── menu_version_service.go
  ├── review_service.go        (complete Moderate)
  └── restaurant_query_service.go

services/catalog/internal/handler/
  ├── catalog_handler.go        (consolidate all routes here)
  └── [DELETE catalog_extra.go, catalog_extended.go]

services/catalog/cmd/api/main.go  (wire all new repos/services)
```

### B.6 Acceptance Criteria
- [ ] All 25 Java controllers ported to Go handlers
- [ ] All 29 domain services fully implemented
- [ ] All 4 missing entities + search entities created with SQL repositories
- [ ] Zero stub/no-op handlers (no hardcoded dummy responses)
- [ ] `catalog_extra.go` and `catalog_extended.go` deleted; routes consolidated
- [ ] Stock reservation atomicity tested
- [ ] `go build ./...` and `go test ./...` pass

---

## Phase C — Commerce Service (Target: 100%)

**Current Coverage:** ~25% | Java: 33 controllers, 38 domain services | Go: ~10 handlers wired (10 services), **no `missing_endpoints.go`** — gaps never acknowledged in code

### C.1 Controllers to Add (23 Remaining)

| Controller | Endpoints | Domain |
|------------|-----------|--------|
| `OrderController` | cancel/details/cursor | Order |
| `CustomerOrderController` | customer order endpoints | Order |
| `LegacyOrderCompatController` | async/jobs/cursor/track/scheduled/batch/export/stats | Order |
| `OrderGrowthController` | timeline | Order |
| `OrderAdjunctController` | — | Order |
| `OrderAssistController` | — | Order |
| `OrderOpsController` | — | Order |
| `OrderStreamController` | SSE | Order |
| `DisputeController` | — | Order |
| `InternalOrderController` | — | Order |
| `InternalRecommendationController` | — | Order |
| `AdminOrderInternalController` | — | Order |
| `DeliveryTruthAliasController` | — | Delivery |
| `SocialSelfCompatController` | — | Social |
| `PaymentController` | GET by id/order | Payment |
| `WalletController` | balance/txns/credit/debit | Payment |
| `InternalPaymentController` | — | Payment |
| `PaymentOperationsController` | — | Payment |
| `PaymentWebhookController` | PSP webhook (idempotent, fail-closed) | Payment |
| `DeliveryPaymentController` | — | Payment |
| `AdminZoneController` | — | Delivery |
| `CityInternalController` | — | Delivery |
| `RiderSelfController` / `RiderWalletController` | — | Delivery |
| `ServiceabilityController` / `ServiceabilityCheckController` | — | Delivery |

### C.2 Domain Services to Add (30 Remaining)

| Service | Key Methods |
|---------|-------------|
| `CouponService` | coupon CRUD, validation, redemption |
| `OrderInvoiceService` | invoice generation |
| `OrderReorderService` | reorder logic |
| `OrderArchiveService` | archive old orders |
| `AsyncOrderCreateService` | async order creation |
| `OrderCreateIdempotencyService` | idempotency keys |
| `OrderCreateJobService` | job-based creation |
| `StuckOrderSweep` | sweep stuck orders |
| `SubscriptionScheduler` | scheduled orders |
| `PaymentSagaEventConsumer` / `SagaOutcome` | saga handling |
| `SocialOrderService` | social orders |
| `ScheduledOrderProcessor/Validator` | scheduled order processing |
| `AutoRefundService` / `CodWalletService` | auto refunds, COD wallet |
| `InternalPaymentService` / `OrderAmountResolver` | internal payments |
| `RiderEarningService` / `SettlementAutomationService` | rider earnings |
| `EtaService` / `RiderProximityMatcher` / `RiderOpsService` | delivery ETA/matching |
| `DeliveryOpsService` / `RiderLocationRetentionService` | delivery ops |
| distance calculators | geo distance |

### C.3 Entities Missing (19)

`Coupon`, `CouponUsage`, `GiftOrder`, `GroupOrderMember`, `OrderDeliveryProof`, `OrderEtaSnapshot`, `OrderInvoice`, `AgentCodWallet`, `CodWalletLedger`, `CommissionTier`, `RiderEarning`, `AgentActiveLoad`, `AgentShift`, `CityConfig`, `DeliveryZone`, `RiderDeliveryBatch`, `RiderDeliveryBatchOrder`, `RiderLocationUpdate`, `ZoneSurgeRule`.

### C.4 Migration Steps for Commerce

1. **Create missing entities + repos** under `services/commerce/internal/entity/` and `internal/repository/{order,payment,fulfillment,delivery}/`.
2. **Implement domain services** under `internal/service/{order,payment,fulfillment,delivery,batch,eta,pricing}/` (some exist as stubs — complete them).
3. **Implement outbox/saga wiring** already started: `services/commerce/internal/outbox/`, `internal/saga/`, `internal/consumer/`.
4. **Add Fiber handlers** under `internal/handler/{order,payment,wallet,delivery,fulfillment}/`; register routes in `cmd/api/main.go`.
5. **Implement `PaymentWebhookController`** (Razorpay-like PSP webhook with idempotency, fail-closed preflight).
6. **Implement SSE `OrderStreamController`** for real-time order updates.
7. **Create `services/commerce/cmd/api/missing_endpoints.go` temporarily** if needed, then consolidate into handlers and delete.
8. **Tests:** order saga, payment idempotency, wallet credit/debit atomicity.

### C.5 Files to Create
```
services/commerce/internal/entity/
  ├── coupon.go, coupon_usage.go, gift_order.go, group_order_member.go
  ├── order_delivery_proof.go, order_eta_snapshot.go, order_invoice.go
  ├── agent_cod_wallet.go, cod_wallet_ledger.go, commission_tier.go
  ├── rider_earning.go, agent_active_load.go, agent_shift.go
  ├── city_config.go, delivery_zone.go, rider_delivery_batch.go
  ├── rider_delivery_batch_order.go, rider_location_update.go
  └── zone_surge_rule.go

services/commerce/internal/repository/
  ├── order/
  │   ├── coupon_repository.go
  │   ├── order_invoice_repository.go
  │   └── ...
  ├── payment/
  │   ├── cod_wallet_repository.go
  │   └── ...
  ├── fulfillment/
  │   ├── delivery_zone_repository.go
  │   ├── rider_earning_repository.go
  │   └── ...
  └── delivery/
      ├── city_config_repository.go
      └── ...

services/commerce/internal/service/
  ├── order/
  │   ├── coupon_service.go
  │   ├── order_invoice_service.go
  │   ├── order_reorder_service.go
  │   ├── order_archive_service.go
  │   ├── async_order_create_service.go
  │   ├── order_create_idempotency_service.go
  │   ├── order_create_job_service.go
  │   ├── stuck_order_sweep.go
  │   ├── subscription_scheduler.go
  │   ├── payment_saga_event_consumer.go
  │   ├── saga_outcome.go
  │   ├── social_order_service.go
  │   ├── scheduled_order_processor.go
  │   ├── scheduled_order_validator.go
  │   └── auto_refund_service.go
  ├── payment/
  │   ├── cod_wallet_service.go
  │   ├── internal_payment_service.go
  │   ├── order_amount_resolver.go
  │   ├── rider_earning_service.go
  │   └── settlement_automation_service.go
  └── delivery/
      ├── eta_service.go
      ├── rider_proximity_matcher.go
      ├── rider_ops_service.go
      ├── delivery_ops_service.go
      ├── rider_location_retention_service.go
      └── distance_calculator.go

services/commerce/internal/handler/
  ├── order_handler.go
  ├── customer_order_handler.go
  ├── legacy_order_compat_handler.go
  ├── order_growth_handler.go
  ├── order_adjunct_handler.go
  ├── order_assist_handler.go
  ├── order_ops_handler.go
  ├── order_stream_handler.go
  ├── dispute_handler.go
  ├── internal_order_handler.go
  ├── payment_handler.go
  ├── wallet_handler.go
  ├── internal_payment_handler.go
  ├── payment_operations_handler.go
  ├── payment_webhook_handler.go
  ├── delivery_payment_handler.go
  ├── admin_zone_handler.go
  ├── city_internal_handler.go
  ├── rider_self_handler.go
  ├── rider_wallet_handler.go
  ├── serviceability_handler.go
  └── serviceability_check_handler.go
```

### C.6 Acceptance Criteria
- [ ] All 33 Java controllers ported to Go handlers
- [ ] All 38 domain services fully implemented
- [ ] All 19 missing entities created with SQL repositories
- [ ] Payment webhook with idempotency and fail-closed preflight
- [ ] SSE order stream controller working
- [ ] Saga/outbox wiring complete for all domain events
- [ ] `go build ./...` and `go test ./...` pass

---

## Phase D — Engagement Service (Target: 100%)

**Current Coverage:** ~20% | Java: 14 controllers, 25 domain services | Go: ~6 handlers wired (14 services)

### D.1 Controllers to Add (8 Remaining)

| Controller | Endpoints | Domain |
|------------|-----------|--------|
| `PostController` | DELETE/comments/nearby | Social |
| `OrderFromPostController` | order from post | Social |
| `ChatBotController` | SSE AI | AI/Chat |
| `FraudController` | cases/stats/review | Fraud |
| `GrowthController` | loyalty credit/redeem/referral stats | Growth |
| `LoyaltySelfController` | self loyalty | Growth |
| `LiveStreamController` | SSE kitchen/rider/order | Live |
| `ReferralController` | 13 endpoints | Referral |
| `FraudAlertController` | fraud alerts | Fraud |
| `SurveyController` | ratings/trending | Survey |
| `ChatWebSocketController` | STOMP | Chat |

### D.2 Domain Services to Add

**AI Tools (16):**
- `SupportBotService`
- `IntentClassifier`/`KeywordIntentClassifier`
- `VectorStore`/`InMemoryVectorStore`/`PgVectorStore`
- `EmbeddingProvider`/`SimpleEmbeddingProvider`
- `OrderLookupTool`/`OrderTrackingTool`/`DevOrder*`
- `RefundTool`/`DevRefundTool`
- `SupportTicketTool(Impl)`/`DevSupportTicketTool`
- `PiiRedactor`
- `KnowledgeIngestionService`
- `KnowledgeSourceProvider`/`StaticKnowledgeSourceProvider`
- `EvaluationHarness`

**Others:**
- `LikeCounterManager`, `LikeSyncService`
- `PostOrderConversionService`
- `OrderFromPostIdempotencyService`
- `LoyaltyReconciliationService`
- `ReferralTrackingService`
- `OrderLiveRelay`/`RedisOrderLiveRelay`
- `OrderLiveReplayStore`/`Redis`
- `OrderLiveSseBridge`
- `SseHeartbeatScheduler`
- `OrderLiveEventConsumer`
- `TrendingDishService`
- `FraudScoringEngine`
- `AttachmentValidator`
- Real Notification senders (Twilio/Resilient with CB/retry)
- `AttachmentService`

### D.3 Migration Steps for Engagement

1. **Social core** (post/like/comment) exists — complete `PostController` DELETE/comments/nearby.
2. **Implement AI support-bot stack:** intent classifier, vector store (pgvector), embedding provider, tools (order lookup, refund, ticket), PII redactor, knowledge ingestion.
3. **Implement loyalty & referral services + controllers.**
4. **Implement live order updates:** SSE bridge, heartbeat scheduler, Redis replay store, event consumer.
5. **Implement fraud scoring engine + alert controller; real notification senders with circuit breaker/retry.**
6. **Implement WebSocket/STOMP chat controller.**
7. **Tests:** SSE broadcast, vector search, fraud scoring.

### D.4 Files to Create
```
services/engagement/internal/entity/
  ├── post_order_conversion.go
  └── trending_dish.go

services/engagement/internal/service/ai/
  ├── support_bot_service.go
  ├── intent_classifier.go
  ├── keyword_intent_classifier.go
  ├── vector_store.go
  ├── in_memory_vector_store.go
  ├── pg_vector_store.go
  ├── embedding_provider.go
  ├── simple_embedding_provider.go
  ├── order_lookup_tool.go
  ├── order_tracking_tool.go
  ├── dev_order_tool.go
  ├── refund_tool.go
  ├── dev_refund_tool.go
  ├── support_ticket_tool.go
  ├── dev_support_ticket_tool.go
  ├── pii_redactor.go
  ├── knowledge_ingestion_service.go
  ├── knowledge_source_provider.go
  ├── static_knowledge_source_provider.go
  └── evaluation_harness.go

services/engagement/internal/service/
  ├── like_counter_manager.go
  ├── like_sync_service.go
  ├── post_order_conversion_service.go
  ├── order_from_post_idempotency_service.go
  ├── loyalty_reconciliation_service.go
  ├── referral_tracking_service.go
  ├── order_live_relay.go
  ├── redis_order_live_relay.go
  ├── order_live_replay_store.go
  ├── redis_order_live_replay_store.go
  ├── order_live_sse_bridge.go
  ├── sse_heartbeat_scheduler.go
  ├── order_live_event_consumer.go
  ├── trending_dish_service.go
  ├── fraud_scoring_engine.go
  ├── attachment_validator.go
  └── attachment_service.go

services/engagement/internal/handler/
  ├── post_controller.go          (complete DELETE/comments/nearby)
  ├── order_from_post_controller.go
  ├── chatbot_controller.go
  ├── fraud_controller.go
  ├── growth_controller.go
  ├── loyalty_self_controller.go
  ├── live_stream_controller.go
  ├── referral_controller.go
  ├── fraud_alert_controller.go
  ├── survey_controller.go
  └── chat_websocket_controller.go
```

### D.5 Acceptance Criteria
- [ ] All 14 Java controllers ported to Go handlers
- [ ] All 25 domain services fully implemented (including 16 AI tools)
- [ ] AI support bot stack functional (intent classification, vector search, tools)
- [ ] Live order updates via SSE working
- [ ] Real notification senders with circuit breaker/retry
- [ ] WebSocket/STOMP chat functional
- [ ] `go build ./...` and `go test ./...` pass

---

## Phase E — Admin Service (Target: 100%)

**Current Coverage:** ~25% | Java: 16 controllers, 15 domain services | Go: ~6 handlers wired (6 services), `missing_endpoints.go` has 38 endpoints but returns `501 NotImplemented` for all and is **not wired** in main.go (or partially wired but handlers are stubs)

### E.1 Controllers to Add (13 Remaining)

| Controller | Endpoints | Domain |
|------------|-----------|--------|
| `AdminController` | route | Admin |
| `AdminGrowthController` | — | Growth |
| `ExperimentAdminController` | exposures | Experiment |
| `FeatureFlagController` | — | Feature Flags |
| `ChurnAdminController` | — | Churn |
| `ComplianceController` | audit-logs + signed export | Compliance |
| `CustomerComplianceController` | — | Compliance |
| `AnalyticsExportController` | streaming CSV | Analytics |
| `AdminOpsController` | 12 endpoints | Operations |
| `AdminUserOpsController` | — | User Ops |
| `AdminPromotionController` | — | Promotions |
| `AdminOperationsController` | — | Operations |
| `FraudScoringController` | rule-based | Fraud |
| `SupportTicketController` | admin list/status | Support |
| `DisputeController` | — | Disputes |
| `DlqManagementController` | — | DLQ |

### E.2 Domain Services to Add (11 Remaining)

- `AnalyticsExportService` (CSV + formula-injection guard)
- `ChurnService`
- `ConsentService`
- `DataExportService`
- `DataRetentionService`
- `FeatureFlagService` (Redis + pub/sub + rollout)
- `ExperimentAssignmentService` (bucketing/exposure)
- `FraudRiskScoringService`
- `FraudAnalyticsService`
- `ApiKeyService`
- `TenantMeteringService`
- `DisputeResolutionServiceImpl`

### E.3 Entities Missing (9)

`ChurnScore`, `AnalyticsExportTask`, `ExperimentExposure`, `ApiKey`, `FeatureFlag`, `FraudReviewAction`, `DataExportRequest`, `ConsentRecord`, `Dispute`.

### E.4 Migration Steps for Admin

1. **Fix build first** — already builds, but 20+ services commented out in `main.go:142-214`.
2. **Implement missing entities + repos** under `internal/entity/`, `internal/repository/`.
3. **Implement services** under `internal/service/`. For `AnalyticsExportService`, stream CSV with formula-injection guard (prepend `'`/`=`/`@`/`+` to cells starting with those chars).
4. **Implement handlers** under `internal/handler/{auth,fraud,user,operations,growth,dashboard,review}/`. Replace every `501 NotImplemented` stub in `admin_missing_handler.go` with real implementation.
5. **Wire** all commented-out services in `cmd/api/main.go` (lines 142-214): uncomment and instantiate `analyticsExportSvc`, `churnSvc`, `featureFlagSvc`, `experimentAssignmentSvc`, `fraudRiskScoringSvc`, `fraudAnalyticsSvc`, `apiKeySvc`, `tenantMeteringSvc`, `consentSvc`, `dataExportSvc`, `dataRetentionSvc`.
6. **Absorb** `admin_missing_handler.go` routes into proper handlers and delete the file.
7. **Add** feature-flag Redis pub/sub + rollout; DLQ consumer/reprocess; compliance signed export.
8. **Tests:** fraud scoring, analytics export CSV, feature-flag rollout, DLQ reprocess.

### E.5 Files to Create/Modify
```
services/admin/internal/entity/
  ├── churn_score.go
  ├── analytics_export_task.go
  ├── experiment_exposure.go
  ├── api_key.go
  ├── feature_flag.go
  ├── fraud_review_action.go
  ├── data_export_request.go
  ├── consent_record.go
  └── dispute.go

services/admin/internal/repository/
  ├── churn_score_repository.go
  ├── analytics_export_repository.go
  ├── experiment_exposure_repository.go
  ├── api_key_repository.go
  ├── feature_flag_repository.go
  ├── fraud_review_repository.go
  ├── data_export_repository.go
  ├── consent_repository.go
  └── dispute_repository.go

services/admin/internal/service/
  ├── analytics_export_service.go     (CSV + formula-injection guard)
  ├── churn_service.go
  ├── consent_service.go
  ├── data_export_service.go
  ├── data_retention_service.go
  ├── feature_flag_service.go         (Redis + pub/sub + rollout)
  ├── experiment_assignment_service.go (bucketing/exposure)
  ├── fraud_risk_scoring_service.go
  ├── fraud_analytics_service.go
  ├── api_key_service.go
  ├── tenant_metering_service.go
  └── dispute_resolution_service.go

services/admin/internal/handler/
  ├── admin_handler.go              (consolidate from admin_missing_handler.go)
  ├── admin_growth_handler.go
  ├── experiment_admin_handler.go
  ├── feature_flag_handler.go
  ├── churn_admin_handler.go
  ├── compliance_handler.go         (complete signed export)
  ├── customer_compliance_handler.go
  ├── analytics_export_handler.go
  ├── admin_ops_handler.go
  ├── admin_user_ops_handler.go
  ├── admin_promotion_handler.go
  ├── admin_operations_handler.go
  ├── fraud_scoring_handler.go
  ├── support_ticket_handler.go
  ├── dispute_handler.go
  └── dlq_management_handler.go

services/admin/cmd/api/main.go      (uncomment all 20+ commented services, wire handlers)
```

### E.6 Acceptance Criteria
- [ ] All 16 Java controllers ported to Go handlers
- [ ] All 15 domain services fully implemented
- [ ] All 9 missing entities created with SQL repositories
- [ ] Zero `501 NotImplemented` responses; `admin_missing_handler.go` deleted
- [ ] All 20+ commented services in main.go uncommented and wired
- [ ] Feature-flag Redis pub/sub + rollout working
- [ ] DLQ consumer/reprocess functional
- [ ] Compliance signed CSV export with formula-injection guard
- [ ] `go build ./...` and `go test ./...` pass

---

## Phase F — Gateway Service (Target: 100%)

**Current Coverage:** ~40% | Java: 1 controller (proxy) | Go: JWT validator, config loader, proxy, health, basic middleware

### F.1 Filters/Middleware to Add

| Filter | Detail | Priority |
|--------|--------|----------|
| Redis rate-limit (429) | Token bucket or fixed window | HIGH |
| Account lockout (Redis Lua) | Counter/lock with Lua script | HIGH |
| Cache (Redis + write-on-miss) | Response caching | HIGH |
| Feature flags (Redis + pub/sub) | Flag evaluation at edge | HIGH |
| Kill switch | Emergency route disable | HIGH |
| SSE URI rewrite | Rewrite SSE paths | MEDIUM |
| Secure cookie rewrite | Rewrite Set-Cookie headers | MEDIUM |
| Response size 413 | Response-side body limit | MEDIUM |
| Response CORS dedupe | Deduplicate CORS headers | MEDIUM |
| Hedging register+race | Request hedging | MEDIUM |
| Streaming validation | Streaming parser + strict duplicate detection | HIGH |
| Upstream error mapping | DNS/connect/timeout → standard errors | HIGH |
| API-version deprecation | Unknown-version → v1 + Deprecation/Sunset headers | MEDIUM |
| mTLS | TLS/x509 for service-to-service | MEDIUM |
| Full route table with rewrites/retry/metrics | Per-route config | HIGH |
| Wire dead `internal/redis/client.go` + dual-pool SSE relay | Connect existing Redis client | HIGH |

### F.2 Migration Steps for Gateway

1. **Wire** `services/gateway/internal/redis/client.go` (currently dead) into the gateway.
2. **Implement Redis rate-limit middleware** (token bucket or fixed window, return 429).
3. **Implement cache middleware** (Redis + write-on-miss).
4. **Implement feature-flag middleware** (Redis pub/sub).
5. **Implement** kill switch, secure cookie rewrite, response size 413, CORS dedupe.
6. **Implement hedging** (register + race) and upstream error mapping.
7. **Build full route table** with rewrites/retry/metrics; wire to downstream services (identity/catalog/commerce/engagement/admin/gateway).
8. **Implement streaming validation** with strict duplicate detection.
9. **Implement API versioning** with deprecation/sunset headers.
10. **Implement mTLS** for service-to-service.
11. **Tests:** rate limiting, routing, hedging, error mapping.

### F.3 Files to Create/Modify
```
services/gateway/internal/middleware/
  ├── rate_limit_middleware.go
  ├── account_lockout_middleware.go
  ├── cache_middleware.go
  ├── feature_flag_middleware.go
  ├── kill_switch_middleware.go
  ├── sse_uri_rewrite_middleware.go
  ├── secure_cookie_middleware.go
  ├── response_size_limit_middleware.go
  ├── cors_dedupe_middleware.go
  ├── hedging_middleware.go
  ├── streaming_validation_middleware.go
  ├── upstream_error_mapping_middleware.go
  ├── api_versioning_middleware.go
  └── mtls_middleware.go

services/gateway/internal/routes/
  ├── route_table.go              (complete with all downstream routes)
  └── route_configs.go

services/gateway/internal/redis/
  └── client.go                   (wire into gateway)

services/gateway/cmd/api/main.go  (apply all middleware, register route table)
```

### F.4 Acceptance Criteria
- [ ] All 15 filters/middleware implemented and tested
- [ ] Full route table with rewrites/retry/metrics for all downstream services
- [ ] Redis client wired and used
- [ ] Dual-pool SSE relay functional
- [ ] mTLS enforced for service-to-service
- [ ] `go build ./...` and `go test ./...` pass

---

## Phase G — Gap / Near-Zero Services (Target: 100%)

### G.1 Tenant Service — HTTP Controllers

**Current:** 0 HTTP routes (gRPC only at `:9091`)

**Steps:**
1. Implement HTTP handlers in `services/tenant/internal/handler/http/` for tenant CRUD, by-domain, verify-domain, features GET/PUT.
2. Register routes under `/api/v1/tenants/...`.
3. Wire repos (`TenantRepository`) already partially present.
4. Add to `services/tenant/cmd/server/main.go` HTTP server.

### G.2 Notification Service — Real Senders

**Current:** 7 endpoints, channels registered conditionally but senders not fully implemented

**Steps:**
1. Implement real SMS/email/push senders (Twilio, Resilient) with circuit breaker + retry (`platform/resilience`).
2. Implement notification consumer (Kafka/outbox) and preference store.
3. Add templates engine and delivery-status tracking.
4. Wire in `services/notification/cmd/server/main.go`.

### G.3 Auth Service — Verify Against Java Baseline

**Current:** 43 endpoints, reasonably covered

**Steps:**
1. Cross-reference with Java `AuthController` endpoints.
2. Ensure all register/login/refresh/logout/MFA/sessions endpoints match.
3. Verify JWT issuance/validation parity.

---

## Cross-Cutting Wiring & Integration (Apply to All Services)

### 12.1 Dependency Injection (main.go)
Each `cmd/api/main.go` must:
- Initialize `database.Pool` / `pgxpool`
- Initialize all repositories
- Initialize all services (constructor injection)
- Initialize handlers with services + tracer
- Register routes under `/api/v1`
- Register middleware (recover, CORS, limiter, auth, tracing)
- Start server with graceful shutdown

### 12.2 Auth Middleware Wiring
**Most services stub auth** (`stubAuthService.AuthMiddleware()` returns `c.Next()`). Replace with real JWT validation:
- Use `platform/auth` JWKS manager (already wired in admin)
- Extract `Authorization: Bearer <token>`, validate against JWKS, set `user_id`/`role`/`tenant_id` in `c.Locals`
- Protect admin/owner/internal routes with role checks

**Services needing real auth middleware:** catalog, commerce, engagement, gateway, notification, tenant

### 12.3 Kafka / Outbox Wiring
- Every service that publishes domain events must use platform-lib outbox (SQL outbox + Kafka relay), not direct Kafka calls
- Implement outbox consumers for each service's event types

**Services needing outbox wiring:** identity (CustomerRegistered), catalog (RestaurantCreated, MenuUpdated), commerce (OrderCreated, PaymentCompleted), engagement (PostCreated, OrderFromPost), admin (AuditEvent)

### 12.4 Observability
- Tracing span in every handler (`tracing.StartSpan`)
- Metrics endpoint (`/metrics`) already present in most services
- Health endpoints (`/health/live`, `/health/ready`) present

### 12.5 Configuration
- All env vars via `getEnv`/`getEnvInt` pattern or `config` package; no hardcoded URLs/credentials
- Use `platform/secrets` for secrets

---

## Execution Order (Respect Dependencies)

```
1. Fix build           → Section 3.1 (admin go-redis import) — DONE
2. Phase 0 platform-lib → AWS clients, S3 storage, cache invalidation, scheduling, datasource, Kafka, notifier/secrets
3. Phase A Identity    → controllers + services + repos + real auth
4. Phase B Catalog     → replace stubs, complete 19 controllers + 25 services
5. Phase C Commerce    → 23 controllers + 30 services + 19 entities
6. Phase D Engagement  → 11 controllers + AI tools + live updates + notifications
7. Phase E Admin       → wire + implement missing_endpoints.go, 13 controllers + 11 services
8. Phase F Gateway     → all middleware filters + route table
9. Phase G Gap services → tenant HTTP, notification real senders
10. Cross-cutting      → auth wiring, outbox, observability, config
11. Verify             → build, tests, route-count vs Postman (445), delete all missing_endpoints.go
```

---

## Definition of Done (Per Service & Overall)

### Per Service 100% Migrated When:
- [ ] All Java controllers ported to Go Fiber handlers (matching Postman collection endpoints)
- [ ] All Java domain services ported to Go service layer
- [ ] All Java entities ported to Go entities + SQL repositories
- [ ] All handlers backed by real service calls (no `501 NotImplemented` stubs, no hardcoded dummy responses)
- [ ] `missing_endpoints.go` removed (routes absorbed into main handler)
- [ ] Auth middleware wired (not stubbed)
- [ ] Outbox/Kafka event publishing wired where Java version published events
- [ ] Module compiles (`go build ./...` exits 0)
- [ ] Handler + service unit tests pass (`go test ./...`)
- [ ] Routes registered under `/api/v1` and match the Postman collection

### Overall Migration 100% When:
- [ ] `go build ./...` passes for all 11 modules (gen/go, platform, all services)
- [ ] All `missing_endpoints.go` files deleted (catalog, identity, admin)
- [ ] All Phase 0–G items checked off
- [ ] Route coverage ≥ Postman's 445 endpoints (real, non-stub implementations)
- [ ] Full test suite green
- [ ] Zero hardcoded dummy responses in any handler
- [ ] Zero commented-out service instantiations in any main.go
- [ ] Real JWT auth middleware on all protected routes across all services
- [ ] Outbox event publishing functional in all services that published events in Java

---

## File Inventory: What Must Be Created

### Phase 0 — Platform-Lib (~80 files)
```
platform/aws/                    # 39 service interfaces + implementations
platform/storage/s3_storage.go
platform/cache/redis_cache.go    # InvalidatePattern
platform/cache/invalidation_listener.go
platform/scheduler/              # DistributedLock + Cron
platform/datasource/             # ReadReplicaRouting + ShardRouter + DynamicPool
platform/kafka/                  # ExactlyOnce + Rebalance + LagLogger
platform/secrets/                # AWSSecretsManagerBackend + VaultBackend
platform/notifier/               # TwilioSmsSender + ResilientNotificationChannel
```

### Phase A — Identity (~40 files)
```
identity/internal/entity/        # 7 entities
identity/internal/repository/    # 7 repositories
identity/internal/service/       # 8 service completions
identity/internal/handler/       # 10 handlers
identity/cmd/api/main.go         # Replace 30+ stubs
```

### Phase B — Catalog (~90 files)
```
catalog/internal/entity/         # 4 entities + search entities
catalog/internal/repository/     # 5 repositories + completions
catalog/internal/service/        # 13 services
catalog/internal/handler/        # Consolidate to catalog_handler.go (delete extra)
catalog/cmd/api/main.go          # Wire all
```

### Phase C — Commerce (~150 files)
```
commerce/internal/entity/        # 19 entities
commerce/internal/repository/    # 19+ repositories across 4 domains
commerce/internal/service/       # 30 services across 4 domains
commerce/internal/handler/       # 23 handlers
commerce/internal/outbox/        # Complete wiring
commerce/internal/saga/          # Complete wiring
commerce/internal/consumer/      # Complete wiring
commerce/cmd/api/main.go         # Wire all
```

### Phase D — Engagement (~110 files)
```
engagement/internal/entity/      # 2 entities
engagement/internal/service/ai/  # 16 AI tools
engagement/internal/service/     # 10+ other services
engagement/internal/handler/     # 11 handlers
engagement/cmd/api/main.go       # Wire all
```

### Phase E — Admin (~70 files)
```
admin/internal/entity/           # 9 entities
admin/internal/repository/       # 9 repositories
admin/internal/service/          # 11 services
admin/internal/handler/          # 13 handlers (consolidate, delete missing)
admin/cmd/api/main.go            # Uncomment 20+ services, wire all
```

### Phase F — Gateway (~20 files)
```
gateway/internal/middleware/     # 15 middleware
gateway/internal/routes/         # Complete route table
gateway/internal/redis/          # Wire client
gateway/cmd/api/main.go          # Apply all
```

### Phase G — Gap Services (~20 files)
```
tenant/internal/handler/http/    # HTTP handlers
tenant/cmd/server/main.go        # Register HTTP routes
notification/internal/channel/   # Real senders
notification/internal/consumer/  # Kafka consumer
notification/cmd/server/main.go  # Wire all
```

---

## Validation Checklist (Run Before Marking Complete)

```bash
# 1. All modules compile
cd services/admin && go build ./...
cd services/auth && go build ./...
cd services/catalog && go build ./...
cd services/commerce && go build ./...
cd services/engagement && go build ./...
cd services/gateway && go build ./...
cd services/identity && go build ./...
cd services/notification && go build ./...
cd services/tenant && go build ./...
cd services/platform-lib && go build ./...
cd platform && go build ./...
cd gen/go && go build ./...

# 2. All tests pass
go test ./...  # in each module

# 3. No missing_endpoints.go files remain
find services -name "missing_endpoints.go"  # should return nothing

# 4. No 501 responses in handlers
grep -r "501" services/*/internal/handler/  # should return nothing

# 5. No hardcoded dummy responses
grep -r "would need a service method\|Note: This would need" services/*/internal/handler/  # should return nothing

# 6. No commented-out service instantiations
grep -r "//.*service.New" services/*/cmd/api/main.go  # should return nothing

# 7. Route count ≥ 445 (Postman)
# Run each service and count registered routes, or use Postman collection diff

# 8. Auth middleware real (not stubbed) on all protected routes
grep -r "stubAuthService" services/*/cmd/api/main.go  # should return nothing
```

---

## Appendix — Source of Truth (Recovered Deleted Docs)

```bash
# Per-phase unimplemented controllers/services/entities
git show 95cc01eb^:UNIMPLEMENTED_BUSINESS_LOGIC.md

# Checkbox-level remaining work (Phase A–B listed; C–F truncated but enumerated in this plan)
git show 95cc01eb^:REMAINING_WORK_100_PERCENT_FINAL.md

# Migration plan (this document's predecessor)
git show HEAD:MIGRATION_COMPLETION_PLAN.md
```

---

**End of Document** — This is the authoritative reference for completing the Java → Go Fiber migration to 100% behavioral parity. Every item above must be checked off before claiming migration complete.
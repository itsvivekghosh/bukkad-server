# Bhukkad Backend — Remaining Migration Work to 100% (Java → Go Fiber)

> **Version:** 2.0 (evidence-based, post-build-green)
> **Date:** 2026-11-25
> **Basis:** Deep file-by-file comparison of all 7 Java services (1,194 main files) vs the Go Fiber ports under `services/*`.
> **Current build state:** All 7 Go modules build + vet + test green, but **coverage is ~20% of file count and materially less of the business logic** — most ported code is either a thin MVP or **dead/unwired code**.

---

## 0. Executive Summary — True Coverage

| Service | Java files | Go files | Build/Test | Real (wired) coverage | Dead/unwired code | Stub repos |
|---------|-----------|----------|-----------|----------------------|-------------------|-----------|
| platform-lib | 330 | ~48 pkgs | ✅ | ~30% (no pkg FULL) | — | outbox/saga/aws/storage stubs |
| identity | 117 | ~40 | ✅ | ~25% | most services unwired | all 17 repos in-mem |
| catalog | 138 | ~10 | ✅ | ~10% | search/personalization unwired | most repos partial |
| commerce | 266 | ~10 | ✅ | ~8% | entire advanced_service.go unwired | most repos in-mem |
| engagement | 220 | ~13 | ✅ | ~8% | entire advanced_service.go unwired | ~20 in-mem stubs |
| admin | 97 | ~16 | ✅ | ~10% | subpackages + admin_controller unwired | most repos partial |
| gateway | 26 | ~21 | ✅ | ~35% | redis client dead; many stubs | N/A |

**The single biggest blocker:** In identity, catalog, commerce, engagement, and admin, large bodies of ported Go code (`advanced_service.go`, `internal/{analytics,audit,experiment,fraud,social,notification}`, search/personalization services, `admin_controller.go`) are **never instantiated in `main.go` and never routed**. Porting more code without wiring it yields no reachable functionality.

---

## 1. Cross-Cutting Blockers (must fix first, apply to every service)

### 1.1 Wiring — instantiate + route all existing code
- [ ] **commerce**: `cmd/commerce/main.go` wires only 5 services / 8 routes (`main.go:35-45`, `router.go:34-46`). Wire Cart, Subscription, GiftCard, GroupOrder, Dunning, Settlement, SagaCompensation, Timeline, Webhook, PaymentRefund, Authz, ScheduledOrderProcessor/Validator from `advanced_service.go`.
- [ ] **engagement**: `cmd/engagement/main.go:47-54` wires 8 basic services. Wire ChatSession, FraudDetection, Loyalty, SupportChat, AffiliateReferral, OrderLiveUpdate from `advanced_service.go`; wire `internal/social` + `internal/notification`.
- [ ] **catalog**: `main.go` never instantiates `search_service.go` / `personalization_service.go`. Wire them + routes.
- [ ] **admin**: `main.go:13-16,34-57` never constructs `internal/{analytics,audit,experiment,fraud}` nor `admin_controller.go`. Wire them + routes.
- [ ] **identity**: `main.go:249-250` builds `loginLockoutMiddleware` but discards it (`_ =`). Attach it; wire consent/compliance/favorites handlers.

### 1.2 Persistence — replace in-memory stubs with DB-backed repos
- [ ] **identity**: all 17 repos are in-memory (`internal/repository/stubs.go`) though `sql.DB` is opened (`main.go:31-39`). Implement SQL repos.
- [ ] **commerce**: `OrderItemRepository` and all "advanced" repos are in-memory stubs. Implement SQL.
- [ ] **engagement**: only Post/Like are SQL; ~20 repos are in-memory (`engagement_repositories.go:10-11`). Implement SQL.
- [ ] **catalog/admin**: complete partial repos (missing methods noted per service).

### 1.3 Config & Security — absent in every service
- [ ] Add env/config loader (replace hardcoded `DATABASE_URL`/`PORT`).
- [ ] Add JWT auth middleware + route authorization (Java `SecurityConfig` per service) — currently only CORS/logger/recover.
- [ ] Add per-service `@Configuration`/properties equivalents.

### 1.4 Outbox / Events / Messaging — stubs
- [ ] platform-lib `outbox` is interface+memory only (`outbox/outbox.go`, 79 LOC) — implement relay/DB/retention/DLQ.
- [ ] platform-lib `event` package (10 Java files) has **no Go equivalent** — port domain event model.
- [ ] Wire `OutboxClient.Publish` (currently no-op) in all services.

---

## 2. Phase 0 — platform-lib (finish to parity)

- [ ] **outbox**: port `OutboxEventService`, `OutboxPollPublisher`, `OutboxRelayBootstrap`, `OutboxWakePublisher`/`RedisOutboxWakePublisher`/`OutboxWakeDrainListener`, `OutboxRetentionService`, `DeadLetterEvent*`, `OutboxMetrics`, `OutboxEventRepositoryCustom/Impl`, mapper (Java 19 files → Go 1 stub).
- [ ] **saga**: port `SagaCoordinator`, `SagaStepDefinition`, `SagaStepRepository`/`SagaInstanceRepository` impls, `SagaStepExecutionException`, retry/persistence (Java 8 files → Go 1).
- [ ] **event** (NEW package): `PlatformEvent`, `PlatformEventPublisher`, `OrderEvents`, `PaymentEvents`, `RestaurantEvents`, `DisputeEvents`, `ExternalEventBridge`, `NoOpEventPublisher`, `PlatformEventMessage`, `EventPlatformConfig`.
- [ ] **aws**: implement ~30 empty-struct services (IAM, KMS, Cognito, CloudFront, CloudTrail, GuardDuty, SecurityHub, WAFv2, Athena, Glue, Comprehend, Rekognition, Translate, StepFunctions, CloudFormation, ServiceCatalog, Config, ApplicationAutoScaling, EC2, ECS, EKS, ElastiCache, DAX, RDS, OpenSearch Serverless, Firehose, Pipes, Route53, X-Ray, Backup, CloudWatch Logs/EMF).
- [ ] **storage**: port `CloudFrontConfig/Properties`, `CloudFrontSignedUrlProvider`, `ImageStorageConfig/Properties`, `CacheControlProperties`; add S3-backed storage.
- [ ] **security/authz**: port `AuthorizationService`, `AuthorizationPolicy`, `AuthorizationExpressionHelper`, `ResourceOwnershipPolicy`, `AuthorizationRequest/Decision`, `AuthorizationDenialListener` (Java `security/authz` 7 files).
- [ ] **cache**: implement invalidation aspects (currently markers), `CacheInvalidationListenerStarter.Start`, `InvalidatePattern`.
- [ ] **scheduling**: honor `Cron`; wire `SchedulerLockConfig` (distributed lock).
- [ ] **secrets**: add AWS Secrets Manager / Vault backend (currently in-memory).
- [ ] **datasource**: implement read/write routing + shard routing + live pool tuning (aspects are inert).
- [ ] **kafka**: exactly-once/transactional offsets, rebalance lifecycle, lag-logger.
- [ ] **notifier/webhook**: replace no-op senders/publisher with real HTTP/SMS/email.
- [ ] **logging/metrics/web/config/ratelimit**: expand single-file reductions toward Java parity (31/12/27/19/9 files).

**Exit:** every platform-lib package at behavioral parity; `go test ./...` green.

---

## 3. Phase 1 — Identity (finish to parity)

**Wiring/config:** attach login-lockout middleware; add SecurityConfig (JWT filter chain); config loader.

**Controllers to complete/add** (`internal/handler/`):
- [ ] `CustomerController` (favorites + consent) — MISSING (Java `CustomerController.java:37-74`).
- [ ] `CustomerSelfController` — add profile GET/PUT, referral info, self favorites, address update/set-default/delete, account deletion/GDPR (Java :72-216).
- [ ] `CustomerAccountController` — add notification-preferences, membership/status, compliance/export, data-export (Java :71-221).
- [ ] `AdminUserInternalController` — add list/verify/activate/deactivate/erase (Java :37-134).
- [ ] `ComplianceController` — consent list/set/withdraw/satisfied + export (Java :53-114).
- [ ] `TenantController` — add by-domain, verify-domain, features GET/PUT (Java :66-99).
- [ ] `AffiliateController` — add PUT code, stats, track (Java :47-70); implement `ListAffiliateCodes`.
- [ ] `JwksController` — serve real `rsaKeys.publicJwks()` (currently empty).
- [ ] `KeyRotationController` — add `/status`, `/refresh`; implement (currently static).
- [ ] `PlatformController` — add cities, tenants/{domain}.
- [ ] `IdentityController` — add `/auth/mfa/verify`, `/internal/verify`.

**Services to complete** (`internal/service/`):
- [ ] `IdentityService.Register` — create `users` row, re-arm sequences, create owner/agent profile, publish event, call `referralService.initializeNewCustomer` (currently empty stubs `identity_service.go:102-110`).
- [ ] `RefreshTokenService.revokeAccessEpoch` — implement Redis JWT epoch (currently no-op `:185-189`).
- [ ] `TotpService` — admin secret path (`:143-160`).
- [ ] `ReferralService` — wallet referral bonus delegation; `GetReferralStats` via wallet port; code gen parity.
- [ ] `AffiliateService.getStats` (Java :132-160).
- [ ] `IdentityEventPublisher.enqueue` — real outbox (currently no-op `:503-507`).
- [ ] Config: `RsaSigningKeys` load (`rsa_signing_keys.go:49-60`), `CustomUserDetailsService.LoadUserByUsername`, `DevAdminBootstrap`, `PlatformConfig.OutboxClient`.

**Entities:** all 17 present (no gap).
**Repos:** implement SQL for all 17 (currently stubs).

**Exit:** all controllers routed; register/login/consent/compliance/favorites/JWKS/key-rotation reachable; SQL repos.

---

## 4. Phase 2 — Catalog (finish to parity)

**Wiring:** instantiate `SearchService`, `PersonalizationService`; add SecurityConfig/PlatformConfig/ExperimentProperties/StockReservationProperties; config loader.

**Controllers to add/complete** (`internal/handler/`):
- [ ] `InternalRestaurantController`, `AdminRestaurantController` (8 eps), `RestaurantOwnerController` (8 eps), `TenantController` — MISSING.
- [ ] `MenuCategoryController` — add POST/PUT/DELETE.
- [ ] `MenuCategoryCompatController` (pricing rules, happy-hour) — MISSING.
- [ ] `MenuOpsController` (16 eps) — MISSING.
- [ ] `MenuBulkController`, `InternalMenuController` — MISSING.
- [ ] `MenuVersionController` — add `/{versionId}/preview`.
- [ ] `ReviewController` — add menu-item reviews, my-reviews, restaurant alias.
- [ ] `DynamicPricingController` — align path `/api/v1/pricing`; add happy-hour.
- [ ] `InventoryAlertController` — align path `/inventory/alerts`.
- [ ] `InventoryStockReservationController` (enabled/reserve/sync/release) — MISSING.
- [ ] `ExperimentAdminController` — align path `/admin/experiments/{key}/exposures`.
- [ ] `PromotionEvaluateController` — MISSING (core engine endpoint).
- [ ] `PromoBanner` admin endpoints + wire `PromoBannerService`.
- [ ] `FeedController` (`/feed`, `/home/feed`, `/mobile/feed`, `/feed/banners`) — MISSING.
- [ ] `SurpriseMeController`, `AutocompleteController` — MISSING.
- [ ] `SearchController` (search `/api/v1/search`, `/suggest`) — MISSING (service unwired).
- [ ] `PublicBrowseController` (14 eps) — MISSING.
- [ ] `RecommendationController` (`/reorder`, `/for-you`, `/time-aware`, `/feed-rank`) — MISSING.
- [ ] `RestaurantController` — add `/{id}/menu`, busy-mode PUT/DELETE, dashboard.

**Services to add/complete** (`internal/service/`):
- [ ] `PromotionEngineService` (best-discount, buy-X-get-Y, eligibility, usage limits) — MISSING.
- [ ] `PromotionAdminService` — MISSING.
- [ ] `StockReservationService` (atomic decrement/restore, compensation, Redis mirror) — MISSING.
- [ ] `ExperimentAssignmentService` (bucketing/variant/exposureCounts) — MISSING.
- [ ] `RestaurantAdminService`, `RestaurantDashboardService`, `RestaurantBusyService`, `TenantService`, `LocationService` — MISSING.
- [ ] `MenuSearchService`, `OptimizedSearchService` (4-tier), `SearchSyncProjectionService`, `SearchReconciliationSweep`, `MenuItemProjectionReader` — MISSING.
- [ ] `RecommendationQueryService`, reorder/collaborative/time-aware/feed-rank — MISSING.
- [ ] `AutocompleteService` (Trie) — replace naive prefix.
- [ ] `MenuVersionService` — snapshot JSON, preview, latestVersion, race-retry.
- [ ] `ReviewService.Moderate` — persist (currently no-op `:104-109`).
- [ ] `MenuCategoryService` — create/get/update/delete.
- [ ] `RestaurantQueryService` — menuSnapshot, preWarmMenuCache, preWarmFeedCache.

**Entities to add** (`internal/entity/`): `Tenant`, `RestaurantSearchEntity`, `MenuItemSearchEntity`, `RestaurantDocument`; complete `MenuItem`/`Review`/`Restaurant`/`PromoBanner` fields.
**Repos to add/complete:** `CustomizationChoiceRepository`, `CustomizationOptionRepository`, `TenantRepository`, `RestaurantSearchRepository`, `MenuItemSearchRepository`; complete partial methods (stock atomic, active filters, counts).
**Mappers/Events:** `RestaurantMapper`, `ImageUrlResolver`, `RestaurantEventPublisher`, `MenuEventsPublisher`, `SearchSyncEventConsumer`, search ES clients — MISSING.

**Exit:** search/autocomplete/promotions/stock-reservation/feed/recommendations/public-browse reachable; mappers+events wired.

---

## 5. Phase 3 — Commerce (finish to parity)

**Wiring:** wire all `advanced_service.go` services + routes; add config (PlatformConfig/outbox/saga, GatewayConfig, delivery configs); add infra clients; SecurityConfig.

**Controllers to add/complete** (`internal/handler/`):
- [ ] Order: `OrderController` cancel/details/cursor; `CustomerOrderController`; `LegacyOrderCompatController` (async/jobs/cursor/track/scheduled/batch/export/stats); `OrderGrowthController` timeline; `CartController`; `LegacyCartCompatController`; `CouponController`; `GiftCardController`; `GroupOrderController`; `SubscriptionController`; `SocialSelfCompatController`; `OrderAdjunctController`; `OrderAssistController`; `OrderOpsController`; `OrderStreamController` (SSE); `DisputeController`; `InternalOrderController`; `InternalRecommendationController`; `AdminOrderInternalController`; `DeliveryTruthAliasController` — MISSING/PARTIAL.
- [ ] Payment: `PaymentController` GET by id/order; `WalletController` balance/txns/credit/debit; `InternalPaymentController`; `PaymentOperationsController`; `PaymentWebhookController`; `DeliveryPaymentController` — MISSING/PARTIAL.
- [ ] Delivery: `DeliveryController` delivered; `AdminZoneController`; `CityInternalController`; `RiderSelfController`; `RiderWalletController`; `ServiceabilityController`; `ServiceabilityCheckController` — MISSING.

**Services to add** (`internal/service/`):
- [ ] Order: `AccountLookupServiceImpl`, `AsyncOrderCreateService`, `CartRecoveryService`, `CouponService`, `OrderApiAdapter`, `OrderArchiveService`, `OrderAssistService`, `OrderCreateIdempotencyService`, `OrderCreateJobService`, `OrderInvoiceService`, `OrderReorderService`, `PaymentSagaEventConsumer`, `SagaOutcome`, `SocialOrderService`, `StuckOrderSweep`, `SubscriptionScheduler` — MISSING.
- [ ] Payment: `AutoRefundService`, `CodWalletService`, `InternalPaymentService`, `OrderAmountResolver`, `RiderEarningService`, `SettlementAutomationService` — MISSING.
- [ ] Delivery: `DefaultEtaPort`, `DeliveryEventPublisher`, `DeliveryOpsService`, `EtaService`, `HaversineDistanceCalculator`, `RiderLocationRetentionScheduler/Service`, `RiderOpsService`, `RiderProximityMatcher`, `RoadNetworkDistanceCalculator`, distance/ETA interfaces — MISSING.
- [ ] Complete: `OrderEtaService` (stub), `PaymentService` (real gateway), `WebhookService`, `DeliveryService`.

**Entities to add** (`internal/entity/`): `Coupon`, `CouponUsage`, `GiftOrder`, `GroupOrderMember`, `OrderDeliveryProof`, `OrderEtaSnapshot`, `OrderInvoice`, `AgentCodWallet`, `CodWalletLedger`, `CommissionTier`, `RiderEarning`, `AgentActiveLoad`, `AgentShift`, `CityConfig`, `DeliveryZone`, `RiderDeliveryBatch`, `RiderDeliveryBatchOrder`, `RiderLocationUpdate`, `ZoneSurgeRule`.
**Repos to add:** all missing repos listed in §3/§4 of the commerce report; implement SQL for stubs.
**Mappers/Events/Saga:** `OrderMapper`, `CartMapper`, `PaymentMapper`, `PaymentEventPublisher`, `DeliveryEventPublisher`, `SagaCoordinator` wiring, Kafka consumers, outbox, idempotency — MISSING.

**Exit:** cart/coupon/group-order/gift-card/subscription/scheduled-order/payment-gateway/COD-wallet/settlement/dunning/delivery-matching/ETA/zones/surge/SSE/disputes reachable.

---

## 6. Phase 4 — Engagement (finish to parity)

**Wiring:** wire `advanced_service.go` (ChatSession, FraudDetection, Loyalty, SupportChat, AffiliateReferral, OrderLiveUpdate) + `internal/social` + `internal/notification`; add SecurityConfig + domain configs.

**Controllers to add/complete** (`internal/handler/`):
- [ ] `PostController` — DELETE post, posts-by-restaurant, comments add/list, feed/nearby.
- [ ] `OrderFromPostController` — MISSING.
- [ ] `ChatController` — sessions get/close, messages, attachments.
- [ ] `ChatBotController` (SSE) — MISSING.
- [ ] `FraudController` — cases list/get/stats/config/review/health.
- [ ] `GrowthController` — loyalty get/credit/redeem/calculate; referral stats/code/apply.
- [ ] `LoyaltySelfController` — MISSING.
- [ ] `NotificationController` — `/test` dispatch.
- [ ] `LiveStreamController` (SSE kitchen/rider/order, broadcasts, stats) — MISSING.
- [ ] `ReferralController` — 13 endpoints (affiliate signup/validate/rewards/CRUD/stats).
- [ ] `SupportChatController` — rooms/messages/attachments/fraud-alerts (replace non-Java "SupportTicket").
- [ ] `FraudAlertController` — MISSING.
- [ ] `SurveyController` — survey-ratings, home/trending.
- [ ] `ChatWebSocketController` (STOMP) — MISSING.

**Services to add** (`internal/service/`):
- [ ] AI tools (16 classes): `SupportBotService`, `IntentClassifier`, `KeywordIntentClassifier`, `VectorStore`/`InMemoryVectorStore`/`PgVectorStore`/`VectorStoreConfig`, `EmbeddingProvider`/`SimpleEmbeddingProvider`, `OrderLookupTool`, `OrderTrackingTool`, `DevOrder*`, `RefundTool`/`DevRefundTool`, `SupportTicketTool(Impl)`/`DevSupportTicketTool`, `PiiRedactor`, `KnowledgeIngestionService`, `KnowledgeSourceProvider`/`StaticKnowledgeSourceProvider`, `EvaluationHarness` — MISSING.
- [ ] Social: `LikeCounterManager`, `LikeSyncService`, `PostOrderConversionService`, `OrderFromPostIdempotencyService`; complete `SocialFeedService` (ranking/segmentation).
- [ ] Growth: `LoyaltyReconciliationService`, `ReferralTrackingService`; daily-cap/idempotency for loyalty.
- [ ] Realtime: `OrderLiveRelay`/`RedisOrderLiveRelay`, `OrderLiveReplayStore`/`Redis`, `OrderLiveSseBridge`, `SseHeartbeatScheduler`, `OrderLiveEventConsumer`.
- [ ] Survey: `TrendingDishService`.
- [ ] Fraud: `FraudScoringEngine`, `AttachmentValidator`; complete `FraudDetectionEngine`.
- [ ] Notification: real senders (Twilio/Resilient) with CB/retry/cache.
- [ ] Support-chat: `AttachmentService`, fraud engine.

**Entities to add/complete:** `PostOrderConversion`, `TrendingDish`; complete `SocialPost` (restaurantId/authorId/media/counts/status/geo/soft-delete), `DeliverySurvey`, `ReferralRecord`.
**Repos:** implement SQL for ~20 in-memory stubs; add `PostOrderConversionRepository`, `TrendingDishRepository`, `LoyaltyCreditIdempotencyRepository`.
**Events/Feed/Cache:** `PostCreated/Deleted`, `LikeToggled`, `OrderFromPostEventPublisher`, `FeedSegmentBuilder`, `FeedInvalidationHandler`, `FeedCacheService`, `BloomFilter`, `MessageSentEvent`+processor, `NotificationEventConsumer`, `OrderItemsSnapshotConsumer`, `LoyaltyReconciliationScheduler`, HTTP clients — MISSING.

**Exit:** social feed/comments, chat + AI bot, loyalty, referrals/affiliate, notifications dispatch, realtime SSE, surveys/trending, fraud, support-chat reachable.

---

## 7. Phase 5 — Admin (finish to parity)

**Wiring:** construct `internal/{analytics,audit,experiment,fraud}` + `admin_controller.go`; add SecurityConfig (JWT + service-token, ADMIN gating) + SupportSecurityConfig; config loader.

**Controllers to add/complete** (`internal/handler/`):
- [ ] `AdminController` — route (currently dead).
- [ ] `AdminGrowthController`, `ExperimentAdminController` (exposures), `FeatureFlagController`, `ChurnAdminController`, `ComplianceController` (audit-logs + signed export), `CustomerComplianceController`, `AnalyticsExportController` (streaming CSV), `AdminOpsController` (12 eps), `AdminUserOpsController`, `AdminPromotionController`, `AdminOperationsController` — MISSING.
- [ ] `FraudScoringController` — rule-based scoring (boolean flags → score+severity).
- [ ] `SupportTicketController` — ticket-number/priority/category/orderId, admin list/status.
- [ ] `DisputeController` — file/my/admin/get/resolve/auto-resolve — MISSING.
- [ ] `DlqManagementController` — list/count/reprocess/batch/skip — MISSING.

**Services to add** (`internal/service/`):
- [ ] `AnalyticsExportService` (CSV + formula-injection guard), `ChurnService`, `ConsentService`, `DataExportService`, `DataRetentionService`, `FeatureFlagService` (Redis + pub/sub + rollout), `ExperimentAssignmentService` (bucketing/exposure), `FraudRiskScoringService`, `FraudAnalyticsService`, `ApiKeyService`, `TenantMeteringService`, `TenantBillingWebhookHandler`, `DisputeResolutionServiceImpl` — MISSING.
- [ ] Complete `AdminQueryService` (page cap, parallel dashboard, status `REVIEW`, materialized stats), `AuditService` (full fields), `SupportTicketServiceImpl`.

**Entities to add:** `ChurnScore`, `AnalyticsExportTask`, `ExperimentExposure`, `ApiKey`, `FeatureFlag`, `FraudReviewAction`, `DataExportRequest`, `ConsentRecord`, `Dispute`; complete `AuditEvent`, `RestaurantOrderStat`, `SupportTicket`, `FraudEvent`.
**Repos to add:** `ChurnScoreRepository`, `ApiKeyRepository`, `ConsentRecordRepository`, `FeatureFlagRepository`, `DataExportRequestRepository`, `FraudReviewActionRepository`, `AnalyticsExportTaskRepository`, `ExperimentExposureRepository`, `DisputeRepository`; complete partials.
**Events/Mapper/Kafka-DLQ/AWS/DB:** `analytics/domain/event/*`, `DeadLetterEventResponseMapper`, `kafka/dlq/*`, `AdminAwsService`, `DeploymentCoordinator`/`MigrationCallbacks`, `AdminCqrsEventConsumer`, `FeatureFlagRedisConfig`/`ListenerStarter` — MISSING.
**Infra clients:** `OrderServiceClient`, `WalletCreditClient(Impl)`, `ServiceMeshClient` — MISSING.

**Exit:** analytics export, churn, consent/compliance, data export/retention, feature flags, experiment assignment, fraud scoring, tenant metering, disputes, support tickets, DLQ reachable.

---

## 8. Phase 6 — Gateway (finish to parity)

**Config loader (critical):** `config.NewGatewayConfig()` returns hardcoded defaults (`config.go:34-60`); `mapstructure` tags dead; only `PORT` read. Implement YAML/env binding for routes/CORS/validation/rate-limit/lockout/cache/hedging/kill-switch/redis-pools/mTLS/SSE/feature-flags.

**Filters to complete** (`internal/middleware/`):
- [ ] `AuthorizationFilter` — real JWT validator + `AuthorizationService` policy (currently `mockValidator` always succeeds, decision discarded).
- [ ] `EdgeRateLimitFilter` — Redis INCR/PEXPIRE + 429/Retry-After (currently stub).
- [ ] `EdgeAccountLockoutFilter` — Redis Lua counter/lock (currently stub).
- [ ] `EdgeCacheFilter` — Redis + write-on-miss + jitter + encoding guard (currently read-only in-mem).
- [ ] `EdgeFeatureFlags` — Redis hash + pub/sub + TTL + rollout.
- [ ] `EdgeKillSwitchFilter` — set `edge-flag` local; cached/[] fallback; subject bucketing (currently dead).
- [ ] `ConsistentHashSseFilter` — rewrite upstream URI/host/port (currently no-op).
- [ ] `SecureCookieFilter` — rewrite Set-Cookie (currently pass-through).
- [ ] `EdgeSizeLimitFilter` — response-side 413 (currently stub).
- [ ] `TransportHeaderHygieneFilter` — response-side CORS dedupe.
- [ ] `EdgeRequestHedgingFilter` — register + race/commit winning response.
- [ ] `RequestValidationFilter` — streaming parser + STRICT_DUPLICATE_DETECTION + excluded paths.
- [ ] `UpstreamUnavailableHandler` — distinguish DNS/connect/timeout + Retry-After.
- [ ] `ApiVersioningFilter` — unknown-version → v1 + Deprecation/Sunset.
- [ ] `GatewayConfig` route table — ~60 routes with rewrites, internal-guard 403, actuator, retry, unmatched metric, per-route kill-switch/SSE metadata.
- [ ] `GatewayMtlsConfig` — TLS/x509/SslContext.
- [ ] `GatewayCorsConfig` — credentials + wildcard fail-fast.
- [ ] `GatewaySecurityHeadersConfig` — add CSP.
- [ ] Wire `internal/redis/client.go` (currently dead) + dual-pool SSE relay isolation.
- [ ] Fix filter ordering to match Java `Ordered` scheme.

**Exit:** all filters functional; config-driven; full route table with rewrites/retry/metrics; mTLS.

---

## 9. Execution Order & Exit Criteria

```
Phase 0  platform-lib parity (outbox/saga/event/aws/storage/authz)   ← blocks all
   ↓
Phase 1  identity (wiring + SQL repos + controllers + security)
   ↓
Phase 2  catalog (wiring + search/promotions/stock/feed + mappers/events)
   ↓
Phase 3  commerce (wiring + full order/payment/delivery + saga/outbox)
   ↓
Phase 4  engagement (wiring + AI chat + loyalty/referral + realtime SSE)
   ↓
Phase 5  admin (wiring + analytics/fraud/compliance/DLQ)
   ↓
Phase 6  gateway (config loader + real filters + full routes + mTLS)
   ↓
Phase 7  validation: build/test/vet all, contract tests, load test, cutover
```

**Per-phase exit criteria (all must hold):**
1. `go build -buildvcs=false ./...` green.
2. `go test -buildvcs=false ./...` green (unit + integration).
3. `go vet ./...` clean.
4. Every Java controller has a routed Fiber handler (verified against the controller tables above).
5. Every Java domain service has a wired Go service (not dead code).
6. No in-memory stub repos remain in the request path (SQL-backed).
7. SecurityConfig/JWT + config loader active.

---

## 10. Definition of Done (100%)

- [ ] All 1,194 Java main files have a Go behavioral equivalent (excluding `package-info.java`).
- [ ] Zero dead/unwired Go code in any service `main.go`/`router.go`.
- [ ] Zero in-memory stub repositories in the request path.
- [ ] Outbox/event/saga/messaging fully functional in platform-lib and consumed by services.
- [ ] Config externalized (no hardcoded env) + JWT authz on every route.
- [ ] Contract tests (Pact) with all consumers; load test at 2× peak.
- [ ] Java services decommissioned after parallel-run cutover.
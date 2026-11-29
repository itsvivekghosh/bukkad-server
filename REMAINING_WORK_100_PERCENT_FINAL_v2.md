# Bhukkad Backend — 100% Business Logic: Remaining Work (v2, Definitive)

> **Date:** 2026-11-26
> **State:** 70 Go packages green (0 failures). ~35–40% business-logic coverage.
> **Legend:** ✅ done · `[ ]` remaining. Each item = Java source → Go target.

---

## PHASE A — platform-lib (blocks all)

### A1. Storage ✅ / remaining
- ✅ `S3Storage` (Put/Get/Delete/Exists/List) · ✅ `CloudFrontSigner` (signed URLs)
- [ ] `CloudFrontInvalidation` (CreateInvalidation via typed client)
- [ ] Image variants/resize (`ImageStorageProperties`)

### A2. Secrets ✅ / remaining
- ✅ `EnvStore`, `FileStore`, `SecretsManagerStore` (TTL cache)
- [ ] `SecretRotationRefresher` (periodic rotation)
- [ ] `SecretFileEnvironmentPostProcessor`

### A3. AWS typed clients — ✅ SQS/SNS/DynamoDB/Lambda; remaining 26
- [ ] IAM, KMS, Cognito, CloudFront, CloudTrail, GuardDuty, SecurityHub, WAFv2, Athena, Glue, Comprehend, Rekognition, Translate, StepFunctions, CloudFormation, ServiceCatalog, Config, AppAutoScaling, EC2, ECS, EKS, ElastiCache, DAX, RDS, OpenSearchServerless, Firehose, Pipes, Route53, XRay, Backup, CloudWatchLogs, CloudWatchAdvanced, SSM, EventBridge, Kinesis, DynamoDbTable
- Each: typed client wrapper + 2–4 methods (see v1 doc for method lists)

### A4. Cache ✅ invalidation (Memory) / remaining
- [ ] Redis `InvalidatePattern` (Scan-capable client)
- [ ] `CacheInvalidationListenerStarter.Start` + `CacheInvalidationSubscriber` (pub/sub)

### A5. Scheduling ✅ DistributedLock / remaining
- [ ] Wire lock into `Scheduler.executeTasks` (skip if not acquired)
- [ ] Honor `Cron` expressions

### A6. Datasource ✅ routing / remaining
- [ ] `ShardRouter` (shard by tenant) + `ShardAspect`
- [ ] Live pool tuning (`DynamicHikariPoolConfig`)

### A7. Kafka — [ ] exactly-once
- [ ] Transactional/idempotent producer, rebalance lifecycle, `KafkaLagLogger`

### A8. Notifier/Webhook — [ ] real senders
- [ ] `TwilioSmsSender`, `ResilientNotificationChannel` (no-op now)

### A9. Security/authz — ✅ expression evaluator / remaining
- [ ] `AuthorizationService` wiring, `ResourceOwnershipPolicy`, `AuthorizationDenialListener`

---

## PHASE B — Identity (finish)

### Controllers
- ✅ JWKS real keys, Consent set/has/withdraw, Favorites add/remove
- [ ] `CustomerController` — consent record/list, favorites list
- [ ] `CustomerSelfController` — GET/PUT profile, referral info, address CRUD, GDPR export/delete
- [ ] `CustomerAccountController` — notif-prefs, membership/status, compliance/export, data-export
- [ ] `AdminUserInternalController` — list/verify/activate/deactivate/erase
- [ ] `ComplianceController` — consent list + signed export
- [ ] `TenantController` — by-domain, verify-domain, features GET/PUT
- [ ] `AffiliateController` — PUT code, stats, track-signup
- [ ] `KeyRotationController` — `/status`, `/refresh`
- [ ] `PlatformController` — cities, tenants/{domain}

### Services
- [ ] `IdentityService.Register` full (users row + owner/agent profile + event + referral init)
- [ ] `RefreshTokenService.revokeAccessEpoch` (Redis)
- [ ] `TotpService` admin path
- [ ] `AffiliateService.getStats`
- [ ] `IdentityEventPublisher.enqueue` (outbox)
- [ ] `RsaSigningKeys` load, `CustomUserDetailsService`, `DevAdminBootstrap`

### Config/Security
- [ ] `SecurityConfig` (JWT chain), `JwtProperties`, `RsaKeyProperties`

---

## PHASE C — Catalog (finish)

### Controllers (19)
- [ ] `AdminRestaurantController` (8), `RestaurantOwnerController` (8), `InternalRestaurantController`, `TenantController`
- [ ] `MenuCategoryController` POST/PUT/DELETE, `MenuCategoryCompatController`, `MenuOpsController` (16), `MenuBulkController`, `InternalMenuController`, `MenuVersionController` preview
- [ ] `ReviewController` menu-item/my, `DynamicPricingController` /pricing, `InventoryAlertController` /inventory/alerts, `InventoryStockReservationController`
- [ ] `ExperimentAdminController` exposures, `PromotionEvaluateController`, `FeedController` (4), `SurpriseMeController`, `PublicBrowseController` (14), `RecommendationController` collab/time-aware/feed-rank

### Services (49; PromotionEngine/StockReservation/OptimizedSearch/RecommendationQuery ✅)
- [ ] `MenuCategoryService` CRUD, `MenuSearchService`, `SearchSyncProjectionService`
- [ ] `RestaurantAdminService`, `RestaurantDashboardService`, `RestaurantBusyService`, `TenantService`, `LocationService`
- [ ] `ExperimentAssignmentService`, `PromotionAdminService`, `PromoBannerAdminService`
- [ ] `MenuVersionService` snapshot/preview, `ReviewService.Moderate` persist, `RestaurantQueryService` preWarm, Trie `AutocompleteService`

### Entities/Repos/Mappers/Events
- [ ] Entities: `Tenant`, search projections; complete MenuItem/Review/Restaurant/PromoBanner
- [ ] Repos: CustomizationChoice/Option, Tenant, search repos
- [ ] Mappers/Events: RestaurantMapper, ImageUrlResolver, publishers, SearchSyncEventConsumer, ES clients
- [ ] Config/Security

---

## PHASE D — Commerce (finish)

### Controllers (29)
- [ ] Order: `OrderController` cancel/details/cursor, `CustomerOrderController`, `LegacyOrderCompatController`, `OrderGrowthController`, `OrderAdjunct/Assist/Ops`, `OrderStreamController` SSE, `DisputeController`, `InternalOrderController`, `InternalRecommendationController`, `AdminOrderInternalController`, `DeliveryTruthAliasController`, `SocialSelfCompatController`
- [ ] Payment: `PaymentController` GET, `WalletController` balance/txns, `InternalPaymentController`, `PaymentOperationsController`, `PaymentWebhookController`, `DeliveryPaymentController`
- [ ] Delivery: `AdminZoneController`, `CityInternalController`, `RiderSelfController`, `RiderWalletController`, `ServiceabilityController`, `ServiceabilityCheckController`
- [ ] Cart/Coupon/GiftCard/GroupOrder/Subscription controllers (services done, handlers partial)

### Services (80; AmountResolver/Eta/RiderMatching/Coupon/Lifecycle/Outbox ✅)
- [ ] Order: `OrderArchiveService`, `OrderAssistService`, `OrderCreateIdempotencyService`, `OrderCreateJobService`, `OrderInvoiceService`, `OrderReorderService`, `OrderSagaCompensationService`, `OrderTimelineService`, `ScheduledOrderProcessor/Validator`, `SocialOrderService`, `StuckOrderSweep`, `SubscriptionScheduler`, `PaymentSagaEventConsumer`, `SagaOutcome`, `AsyncOrderCreateService`
- [ ] Payment: `AutoRefundService`, `CodWalletService`, `InternalPaymentService`, `RiderEarningService`, `SettlementAutomationService`, `WalletService` (partial)
- [ ] Delivery: `DeliveryOpsService`, `RiderOpsService`, `RiderLocationRetentionService`, distance calculators

### Entities/Repos/Mappers/Events
- [ ] 19 entities: Coupon, CouponUsage, GiftOrder, GroupOrderMember, OrderDeliveryProof, OrderEtaSnapshot, OrderInvoice, AgentCodWallet, CodWalletLedger, CommissionTier, RiderEarning, AgentActiveLoad, AgentShift, CityConfig, DeliveryZone, RiderDeliveryBatch, RiderDeliveryBatchOrder, RiderLocationUpdate, ZoneSurgeRule
- [ ] SQL for 2 stub repos; OrderMapper/CartMapper/PaymentMapper; Payment/DeliveryEventPublisher; saga/outbox; Kafka consumers; idempotency
- [ ] Config/Security + infra clients

---

## PHASE E — Engagement (finish)

### Controllers (8)
- [ ] `PostController` DELETE/comments/nearby, `OrderFromPostController`, `ChatBotController` SSE, `FraudController` cases/stats, `GrowthController` loyalty/referral, `LoyaltySelfController`, `LiveStreamController` SSE, `ReferralController` (13), `FraudAlertController`, `SurveyController` ratings/trending, `ChatWebSocketController`

### Services (61; IntentClassifier/PiiRedactor/OrderLiveRelay/TrendingDish/VectorStore ✅)
- [ ] AI tools (14): `SupportBotService`, `PgVectorStore`, `EmbeddingProvider`/`SimpleEmbeddingProvider`, `OrderLookupTool`/`OrderTrackingTool`/`DevOrder*`, `RefundTool`/`DevRefundTool`, `SupportTicketTool(Impl)`/`DevSupportTicketTool`, `KnowledgeIngestionService`, `KnowledgeSourceProvider`/`StaticKnowledgeSourceProvider`, `EvaluationHarness`
- [ ] Social: `LikeCounterManager`, `LikeSyncService`, `PostOrderConversionService`, `OrderFromPostIdempotencyService`
- [ ] Growth: `LoyaltyReconciliationService`, `ReferralTrackingService`
- [ ] Realtime: `RedisOrderLiveRelay`, `OrderLiveReplayStore`/`Redis`, `OrderLiveSseBridge`, `SseHeartbeatScheduler`, `OrderLiveEventConsumer`
- [ ] Fraud: `FraudScoringEngine`, `AttachmentValidator`; Notification real senders; `AttachmentService`

### Entities/Repos/Events
- [ ] Entities: `PostOrderConversion`, `TrendingDish`; complete SocialPost/DeliverySurvey/ReferralRecord
- [ ] SQL for 1 stub repo; conversion/trending/idempotency repos
- [ ] post/like events, feed segmentation/cache/Bloom, message events, consumers, HTTP clients
- [ ] Config/Security

---

## PHASE F — Admin (finish)

### Controllers (13; AnalyticsExport/Churn/FeatureFlag/FraudScoring/DLQ/Dispute services ✅)
- [ ] `AdminController` route, `AdminGrowthController`, `ExperimentAdminController` exposures, `FeatureFlagController`, `ChurnAdminController`, `ComplianceController` signed export, `CustomerComplianceController`, `AnalyticsExportController` CSV, `AdminOpsController` (12), `AdminUserOpsController`, `AdminPromotionController`, `AdminOperationsController`, `SupportTicketController` admin, `DlqManagementController`

### Services (22; AnalyticsExport/Churn/FeatureFlag/FraudScoring/DLQ/Dispute ✅)
- [ ] `ConsentService`, `DataExportService`, `DataRetentionService`, `ExperimentAssignmentService`, `FraudAnalyticsService`, `ApiKeyService`, `TenantMeteringService`, `TenantBillingWebhookHandler`; complete AdminQuery/Audit/SupportTicket

### Entities/Repos/Events
- [ ] 9 entities: ChurnScore, AnalyticsExportTask, ExperimentExposure, ApiKey, FeatureFlag, FraudReviewAction, DataExportRequest, ConsentRecord, Dispute; complete AuditEvent/RestaurantOrderStat/SupportTicket
- [ ] Repos for 9 entities; domain events, DLQ consumer wiring, AdminAwsService, DeploymentCoordinator, CQRS consumer, feature-flag Redis
- [ ] Config/Security (ADMIN gating) + infra clients

---

## PHASE G — Gateway (finish)

### Filters (8; rate-limit/cache/kill-switch/JWT/config ✅)
- [ ] `EdgeAccountLockoutFilter` Redis Lua
- [ ] `EdgeFeatureFlags` Redis hash + pub/sub + rollout
- [ ] `SecureCookieFilter` (fasthttp limitation — handlers set attrs)
- [ ] `EdgeSizeLimitFilter` response 413
- [ ] `TransportHeaderHygieneFilter` response CORS dedupe
- [ ] `EdgeRequestHedgingFilter` register + race
- [ ] `RequestValidationFilter` streaming + STRICT_DUPLICATE
- [ ] `UpstreamUnavailableHandler` DNS/connect/timeout mapping
- [ ] `ApiVersioningFilter` unknown→v1 + Deprecation/Sunset
- [ ] `GatewayMtlsConfig` TLS/x509
- [ ] Full route table (rewrites/retry/metrics/per-route kill-switch/SSE)
- [ ] Wire dead `internal/redis/client.go` + dual-pool SSE relay

---

## PHASE H — Cross-cutting

- [ ] Outbox/event publishing in identity/catalog/engagement/admin (commerce ✅)
- [ ] Mappers/DTOs (replace entity returns)
- [ ] JWT authz wired into catalog/commerce/engagement/admin routers (middleware exists)
- [ ] Contract tests (Pact), load tests (k6 2× peak), observability (metrics/traces/alerts)
- [ ] Java decommission after parallel-run cutover

---

## Execution Order
```
A → B → C → D → E → F → G → H
```

## Exit Criteria per Phase
1. build/test/vet green 2. every Java controller routed 3. every domain service wired 4. zero stub repos in request path 5. JWT authz + config active.

## Definition of Done (100%)
- [ ] All 1,194 Java main files have Go behavioral equivalent
- [ ] Zero dead/unwired code; zero stub repos
- [ ] Outbox/event/saga/messaging functional + consumed
- [ ] Config externalized + JWT authz on every route
- [ ] Contract + load tests pass; Java decommissioned
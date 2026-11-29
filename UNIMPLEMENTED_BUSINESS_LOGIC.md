# Unimplemented Business Logic — Java → Go Fiber (Phase-wise, Detailed)

> **Date:** 2026-11-26
> **Verified state:** 70 Go packages green (0 failures). 62 services wired, ~194 routes.
> **Java baseline:** 1,194 main files, 103 controllers, ~102 domain services, ~104 entities.
> **Answer:** **No — not all business logic is implemented.** ~60% of controllers and ~70% of domain-service logic remain unported. Details below.

---

## Coverage Snapshot (verified)

| Service | Java Controllers | Go Handlers (wired) | Java Domain Svcs | Go Service Files | Stub Repos | Logic Coverage |
|---------|-----------------|---------------------|------------------|------------------|-----------|----------------|
| identity | 12 | ~10 (17 svcs) | 11 | 16 | 1 (stubs.go) | ~55% |
| catalog | 25 | ~6 (15 svcs) | 29 | 4 | 0 | ~20% |
| commerce | 33 | ~10 (10 svcs) | 38 | 4 | 2 | ~25% |
| engagement | 14 | ~6 (14 svcs) | 25 | 2 | 1 | ~20% |
| admin | 16 | ~6 (6 svcs) | 15 | 2 | 0 | ~25% |
| gateway | 1 | 1 (proxy) | 0 | 0 | 0 | ~40% |
| platform-lib | 2 | — | ~15 | ~53 pkgs | — | ~50% |

**Overall business-logic coverage ≈ 30–35%.** File coverage ~16% (188/1,194 Go files), but logic coverage higher due to Go conciseness.

---

## PHASE 1 — IDENTITY (~55% done)

### Implemented
- Auth (register/login/refresh/logout), TOTP, Membership, Referral, Tenant, Consent, DeviceToken, ApiKey, Address, Fraud, AccountProfile services wired.
- 17/17 repositories SQL-backed.
- JWT authz middleware + config loader.

### Unimplemented
- **Controllers:** `CustomerController` (favorites add/remove/list, consent record/withdraw), `CustomerSelfController` (GET/PUT profile, referral info, self favorites, address CRUD, GDPR export/delete), `CustomerAccountController` (notification-prefs, membership status, compliance export, data-export), `AdminUserInternalController` (list/verify/activate/deactivate/erase), `ComplianceController` (consent list/set/withdraw/satisfied + export), `TenantController` (by-domain, verify-domain, features GET/PUT), `AffiliateController` (PUT code, stats, track-signup), `JwksController` (serve real RSA public JWKS — currently empty), `KeyRotationController` (`/status`, `/refresh` — currently static), `PlatformController` (cities, tenants/{domain}).
- **Services:** `IdentityService.Register` full flow (create `users` row + owner/agent profile + publish event + `referralService.initializeNewCustomer` — currently partial), `RefreshTokenService.revokeAccessEpoch` (Redis JWT epoch — no-op), `TotpService` admin secret path, `AffiliateService.getStats`, `IdentityEventPublisher.enqueue` (real outbox — no-op), `RsaSigningKeys` load from config, `CustomUserDetailsService.LoadUserByUsername`, `DevAdminBootstrap`.
- **Config/Security:** `SecurityConfig` (JWT filter chain), `JwtProperties`, `RsaKeyProperties`.
- **Infra:** `LoginLockoutService` (Redis), `WebhookIdempotencyService`, `CustomerWalletSyncAdapter`, `DeferredWalletCreditAdapter`, `ReferralServiceClient`.

---

## PHASE 2 — CATALOG (~20% done)

### Implemented
- Browse (restaurants, cuisines, menu items), Search/Autocomplete/Recommend/Trending, PromoBanner, basic Review/MenuCategory/MenuItem/MenuVersion/PromotionCampaign/InventoryAlert/DynamicPricing/ExperimentExposure/CampaignUsage/MenuItemRating services.

### Unimplemented
- **Controllers (19 of 25):** `AdminRestaurantController` (8 eps), `RestaurantOwnerController` (8 eps), `InternalRestaurantController`, `TenantController`, `MenuCategoryController` (POST/PUT/DELETE), `MenuCategoryCompatController` (pricing rules, happy-hour), `MenuOpsController` (16 eps), `MenuBulkController`, `InternalMenuController`, `MenuVersionController` (`/{id}/preview`), `ReviewController` (menu-item reviews, my-reviews, restaurant alias), `DynamicPricingController` (`/pricing` + happy-hour), `InventoryAlertController` (`/inventory/alerts`), `InventoryStockReservationController` (enabled/reserve/sync/release), `ExperimentAdminController` (`/admin/experiments/{key}/exposures`), `PromotionEvaluateController` (core engine), `FeedController` (`/feed`, `/home/feed`, `/mobile/feed`, `/feed/banners`), `SurpriseMeController`, `PublicBrowseController` (14 eps), `RecommendationController` (reorder/collab/time-aware/feed-rank).
- **Domain services (25 of 29):** `PromotionEngineService` (best-discount, buy-X-get-Y, eligibility, usage limits), `PromotionAdminService`, `StockReservationService` (atomic decrement/restore, compensation, Redis mirror), `ExperimentAssignmentService` (bucketing/variant/exposure counts), `RestaurantAdminService`, `RestaurantDashboardService`, `RestaurantBusyService`, `TenantService`, `LocationService`, `MenuSearchService`, `OptimizedSearchService` (4-tier), `SearchSyncProjectionService`, `RecommendationQueryService` (reorder/collaborative/time-aware/feed-rank); complete `MenuVersionService` (snapshot JSON/preview/latestVersion/race-retry), `ReviewService.Moderate` (persist — no-op), `RestaurantQueryService` (menuSnapshot/preWarmMenuCache/preWarmFeedCache).
- **Entities:** `Tenant`, `MenuItemSearchEntity`, `RestaurantSearchEntity`, `RestaurantDocument`; complete `MenuItem`/`Review`/`Restaurant`/`PromoBanner` fields.
- **Repos:** `CustomizationChoiceRepository`, `CustomizationOptionRepository`, `TenantRepository`, `RestaurantSearchRepository`, `MenuItemSearchRepository`; complete partial methods (stock atomic, active filters, counts).
- **Mappers/Events:** `RestaurantMapper`, `ImageUrlResolver`, `RestaurantEventPublisher`, `MenuEventsPublisher`, `SearchSyncEventConsumer`, Elasticsearch clients.

---

## PHASE 3 — COMMERCE (~25% done)

### Implemented
- Order create/get/list/status, Payment, Wallet, Delivery assign, Cart, Subscription, GiftCard, GroupOrder, Dunning, Settlement services + SQL repos (Order, OrderItem, Cart, CartItem, GiftCard, GroupOrder, Dunning, Settlement, RestaurantSettlement, SubscriptionPlan, SubscriptionDelivery, Payment, Wallet, Delivery).

### Unimplemented
- **Controllers (23 of 33):** `OrderController` (cancel/details/cursor), `CustomerOrderController`, `LegacyOrderCompatController` (async/jobs/cursor/track/scheduled/batch/export/stats), `OrderGrowthController` (timeline), `CouponController`, `OrderAdjunctController`, `OrderAssistController`, `OrderOpsController`, `OrderStreamController` (SSE), `DisputeController`, `InternalOrderController`, `InternalRecommendationController`, `AdminOrderInternalController`, `DeliveryTruthAliasController`, `SocialSelfCompatController`; `PaymentController` (GET by id/order), `WalletController` (balance/txns/credit/debit), `InternalPaymentController`, `PaymentOperationsController`, `PaymentWebhookController`, `DeliveryPaymentController`; `AdminZoneController`, `CityInternalController`, `RiderSelfController`, `RiderWalletController`, `ServiceabilityController`, `ServiceabilityCheckController`.
- **Domain services (30 of 38):** `CouponService`, `OrderInvoiceService`, `OrderReorderService`, `OrderAssistService`, `OrderArchiveService`, `AsyncOrderCreateService`, `OrderCreateIdempotencyService`, `OrderCreateJobService`, `StuckOrderSweep`, `SubscriptionScheduler`, `PaymentSagaEventConsumer`, `SagaOutcome`, `SocialOrderService`, `ScheduledOrderProcessor/Validator`; `AutoRefundService`, `CodWalletService`, `InternalPaymentService`, `OrderAmountResolver`, `RiderEarningService`, `SettlementAutomationService`; `EtaService`, `RiderProximityMatcher`, `RiderOpsService`, `DeliveryOpsService`, `RiderLocationRetentionService`, distance calculators.
- **Entities (19 missing):** `Coupon`, `CouponUsage`, `GiftOrder`, `GroupOrderMember`, `OrderDeliveryProof`, `OrderEtaSnapshot`, `OrderInvoice`, `AgentCodWallet`, `CodWalletLedger`, `CommissionTier`, `RiderEarning`, `AgentActiveLoad`, `AgentShift`, `CityConfig`, `DeliveryZone`, `RiderDeliveryBatch`, `RiderDeliveryBatchOrder`, `RiderLocationUpdate`, `ZoneSurgeRule`.
- **Mappers/Events/Saga:** `OrderMapper`, `CartMapper`, `PaymentMapper`, `PaymentEventPublisher`, `DeliveryEventPublisher`, saga/outbox wiring, Kafka consumers, idempotency.

---

## PHASE 4 — ENGAGEMENT (~20% done)

### Implemented
- Social (post/like/comment), Notification, Growth (campaign/loyalty), Referral, Survey, Fraud scoring, Chat session, Support chat, Affiliate, OrderLiveUpdate services + ~20 SQL repos.

### Unimplemented
- **Controllers (8 of 14):** `PostController` (DELETE/comments/nearby), `OrderFromPostController`, `ChatBotController` (SSE AI), `FraudController` (cases/stats/review), `GrowthController` (loyalty credit/redeem/referral stats), `LoyaltySelfController`, `LiveStreamController` (SSE kitchen/rider/order), `ReferralController` (13 eps), `FraudAlertController`, `SurveyController` (ratings/trending), `ChatWebSocketController` (STOMP).
- **Domain services (AI tools 16 + others):** `SupportBotService`, `IntentClassifier`/`KeywordIntentClassifier`, `VectorStore`/`InMemoryVectorStore`/`PgVectorStore`, `EmbeddingProvider`/`SimpleEmbeddingProvider`, `OrderLookupTool`/`OrderTrackingTool`/`DevOrder*`, `RefundTool`/`DevRefundTool`, `SupportTicketTool(Impl)`/`DevSupportTicketTool`, `PiiRedactor`, `KnowledgeIngestionService`, `KnowledgeSourceProvider`/`StaticKnowledgeSourceProvider`, `EvaluationHarness`; `LikeCounterManager`, `LikeSyncService`, `PostOrderConversionService`, `OrderFromPostIdempotencyService`; `LoyaltyReconciliationService`, `ReferralTrackingService`; `OrderLiveRelay`/`RedisOrderLiveRelay`, `OrderLiveReplayStore`/`Redis`, `OrderLiveSseBridge`, `SseHeartbeatScheduler`, `OrderLiveEventConsumer`; `TrendingDishService`; `FraudScoringEngine`, `AttachmentValidator`; real Notification senders (Twilio/Resilient with CB/retry); `AttachmentService`.
- **Entities:** `PostOrderConversion`, `TrendingDish`; complete `SocialPost`/`DeliverySurvey`/`ReferralRecord` fields.
- **Events/Feed/Cache:** post/like events, feed segmentation/cache/Bloom filter, message events, notification consumer, trending consumer, HTTP clients.

---

## PHASE 5 — ADMIN (~25% done)

### Implemented
- AdminQuery (audit-trail/fraud-alerts/flag-fraud/restaurant-stats), Analytics, Audit, Fraud, Experiment, Support services + SQL repos.

### Unimplemented
- **Controllers (13 of 16):** `AdminController` (route), `AdminGrowthController`, `ExperimentAdminController` (exposures), `FeatureFlagController`, `ChurnAdminController`, `ComplianceController` (audit-logs + signed export), `CustomerComplianceController`, `AnalyticsExportController` (streaming CSV), `AdminOpsController` (12 eps), `AdminUserOpsController`, `AdminPromotionController`, `AdminOperationsController`, `FraudScoringController` (rule-based), `SupportTicketController` (admin list/status), `DisputeController`, `DlqManagementController`.
- **Domain services (11 of 15):** `AnalyticsExportService` (CSV + formula-injection guard), `ChurnService`, `ConsentService`, `DataExportService`, `DataRetentionService`, `FeatureFlagService` (Redis + pub/sub + rollout), `ExperimentAssignmentService` (bucketing/exposure), `FraudRiskScoringService`, `FraudAnalyticsService`, `ApiKeyService`, `TenantMeteringService`, `DisputeResolutionServiceImpl`; complete `AdminQueryService`/`AuditService`/`SupportTicketServiceImpl`.
- **Entities (9 missing):** `ChurnScore`, `AnalyticsExportTask`, `ExperimentExposure`, `ApiKey`, `FeatureFlag`, `FraudReviewAction`, `DataExportRequest`, `ConsentRecord`, `Dispute`.
- **Events/Kafka-DLQ/AWS/DB:** domain events, DLQ consumer/reprocess, `AdminAwsService`, `DeploymentCoordinator`, CQRS consumer, feature-flag Redis.

---

## PHASE 6 — GATEWAY (~40% done)

### Implemented
- JWT validator, config loader, proxy, health, basic middleware (recover/logger/cors).

### Unimplemented
- **Filters:** Redis rate-limit (429), account lockout (Redis Lua), cache (Redis + write-on-miss), feature flags (Redis + pub/sub), kill switch, SSE URI rewrite, secure cookie rewrite, response size 413, response CORS dedupe, hedging register+race, streaming validation, upstream error mapping, api-version deprecation, mTLS, full route table with rewrites/retry/metrics; wire dead `internal/redis/client.go` + dual-pool SSE relay.

---

## PHASE 0 — PLATFORM-LIB (~50% done)

### Implemented
- outbox (SQL/Relay/Retention), saga (Coordinator), event pkg, config loader, aws (real clients + 39 typed structs), storage (Local/Memory/CloudFront), authz (RBAC + expression evaluator), cache, ratelimit, redis, validation, web, etc. (45 packages).

### Unimplemented
- **aws:** 39 response structs are `Client interface{}` placeholders (need typed SDK clients + methods).
- **storage:** S3-backed storage (only Local/Memory/CloudFront done).
- **cache:** invalidation aspects (markers only), `CacheInvalidationListenerStarter`, pattern delete.
- **scheduling:** distributed lock (ShedLock equivalent), honor Cron.
- **secrets:** AWS Secrets Manager / Vault backend (in-memory only).
- **datasource:** read/write + shard routing + live pool tuning (aspects inert).
- **kafka:** exactly-once/transactional offsets, rebalance lifecycle, lag logger.
- **notifier/webhook:** real senders (no-op).
- **security/authz:** `AuthorizationService`/`AuthorizationPolicy`/`ResourceOwnershipPolicy`/`DenialListener` (expression evaluator done, service wiring partial).

---

## Summary of Unimplemented by Phase (priority order)

| Phase | Unimplemented Controllers | Unimplemented Services | Missing Entities | Est. Files |
|-------|--------------------------|------------------------|------------------|-----------|
| 1 identity | 10 | 8 | 0 | ~40 |
| 2 catalog | 19 | 25 | 4 + repos/mappers | ~90 |
| 3 commerce | 23 | 30 | 19 + mappers/saga | ~150 |
| 4 engagement | 8 | 16 AI + 10 others | 2 + events/feed | ~110 |
| 5 admin | 13 | 11 | 9 + kafka/aws | ~70 |
| 6 gateway | — | 15 filters | 0 | ~20 |
| 0 platform-lib | — | aws/storage/cache/scheduling/secrets/datasource/kafka | — | ~80 |
| **Total** | **~73** | **~105** | **~34** | **~560** |

**Conclusion:** ~60% of controllers and ~70% of domain-service business logic remain unimplemented. The core auth/order/payment/social flows are wired, but the long tail (promotions engine, stock reservation, AI chat, loyalty reconciliation, analytics export, fraud scoring, DLQ, gateway edge filters, platform aws/storage depth) is not.
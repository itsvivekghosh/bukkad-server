# Bhukkad Backend — 100% Migration TODO (v3, current-state accurate)

> **Date:** 2026-11-25
> **Basis:** Fresh comparison of all 7 Java services (1,194 main files) vs Go Fiber ports, reflecting the latest wiring changes.
> **Build state:** All 7 Go modules build + vet + test green (0 failures).

---

## A. Current Wired State (what is now reachable)

| Service | Services wired in main.go | Newly wired this round |
|---------|---------------------------|------------------------|
| platform-lib | 45 pkgs green | outbox SQL/Relay/Retention, saga Coordinator, **event** package |
| identity | 17 services (Identity, AccountProfile, Address, ApiKey, Consent, CustomerMembership, DeviceToken, Fraud, IdentityEventPublisher, Jwt, MembershipPlan, Membership, Password, Referral, RefreshToken, Tenant, Totp) | login-lockout middleware attached to auth routes |
| catalog | 15 services (incl. **Search, Personalization**, PromoBanner) | search/autocomplete/recommend/trending routes |
| commerce | 6 services (Order, Payment, Wallet, Delivery, **Cart, Subscription**) | cart + subscription routes (9) |
| engagement | 10 services (incl. **Loyalty, ChatSession**) | loyalty + chat-session routes |
| admin | 6 services (incl. **AdminQuery**) | admin audit-trail/fraud-alerts/flag-fraud/restaurant-stats routes |
| gateway | filters + proxy (green) | — (config loader/Redis filters remain) |

**Still the dominant gap:** most Go repositories are **in-memory stubs** (not SQL), and **config/JWT-authz is absent** in every service. These are the top cross-cutting blockers.

---

## B. Cross-Cutting Blockers (apply to all services)

- [ ] **Persistence:** replace in-memory stub repos with SQL-backed repos.
  - identity: `internal/repository/stubs.go` (17 repos) → SQL.
  - commerce: `OrderItemRepository` + all advanced repos are stubs → SQL.
  - engagement: ~20 repos in `engagement_repositories.go` are in-memory → SQL (only Post/Like are SQL).
  - catalog/admin: complete partial repos.
- [ ] **Config loader:** replace hardcoded `DATABASE_URL`/`PORT` with env/config binding per service.
- [ ] **Security:** add JWT auth middleware + route authorization (Java `SecurityConfig` per service). Currently only CORS/logger/recover.
- [ ] **Outbox/events:** wire `platform-lib/outbox.Client.Publish` (no-op) + `event.PlatformEventPublisher` into services.
- [ ] **Mappers/DTOs:** add mappers (Java MapStruct) where handlers return entities directly.

---

## C. Per-Service Remaining Work

### C1. platform-lib (finish to parity)
- [ ] `aws`: implement ~30 empty-struct services (IAM, KMS, Cognito, CloudFront, CloudTrail, GuardDuty, SecurityHub, WAFv2, Athena, Glue, Comprehend, Rekognition, Translate, StepFunctions, CloudFormation, ServiceCatalog, Config, ApplicationAutoScaling, EC2, ECS, EKS, ElastiCache, DAX, RDS, OpenSearch, Firehose, Pipes, Route53, X-Ray, Backup, CloudWatch Logs/EMF).
- [ ] `storage`: CloudFront signed URLs, S3-backed storage, image variants, cache-control.
- [ ] `security/authz`: AuthorizationService/Policy/ExpressionHelper/ResourceOwnershipPolicy/DenialListener.
- [ ] `cache`: real invalidation aspects + listener + pattern delete.
- [ ] `scheduling`: honor Cron + distributed lock (SchedulerLockConfig).
- [ ] `secrets`: AWS Secrets Manager / Vault backend.
- [ ] `datasource`: real read/write + shard routing + live pool tuning.
- [ ] `kafka`: exactly-once/transactional offsets, rebalance lifecycle.
- [ ] `notifier`/`webhook`: real senders/publisher (currently no-op).
- [ ] `logging`/`metrics`/`web`/`config`/`ratelimit`: expand single-file reductions.

### C2. identity
- [ ] **Controllers:** complete `CustomerController` (favorites/consent), `CustomerSelfController` (profile/referral/favorites/address/GDPR), `CustomerAccountController` (notif-prefs/membership/export), `AdminUserInternalController` (list/verify/activate/erase), `ComplianceController` (consent set/withdraw/export), `TenantController` (by-domain/verify/features), `AffiliateController` (PUT/stats/track), `JwksController` (real keys), `KeyRotationController` (/status,/refresh), `PlatformController` (cities/tenants).
- [ ] **Services:** `IdentityService.Register` (create users row + owner/agent profile + event + referral init), `RefreshTokenService.revokeAccessEpoch` (Redis), `TotpService` admin path, `AffiliateService.getStats`, `IdentityEventPublisher.enqueue` (real outbox), `RsaSigningKeys` load, `CustomUserDetailsService`, `DevAdminBootstrap`.
- [ ] **Repos:** SQL for all 17.
- [ ] **Config/Security:** SecurityConfig (JWT chain), config loader.

### C3. catalog
- [ ] **Controllers:** `InternalRestaurantController`, `AdminRestaurantController`, `RestaurantOwnerController`, `TenantController`, `MenuCategoryController` (POST/PUT/DELETE), `MenuCategoryCompatController`, `MenuOpsController` (16 eps), `MenuBulkController`, `InternalMenuController`, `MenuVersionController` preview, `ReviewController` (menu-item reviews/my-reviews), `DynamicPricingController` (/pricing + happy-hour), `InventoryAlertController` (/inventory/alerts), `InventoryStockReservationController`, `ExperimentAdminController` (/admin/experiments), `PromotionEvaluateController`, PromoBanner admin, `FeedController`, `SurpriseMeController`, `PublicBrowseController` (14 eps), `RecommendationController` (reorder/collab/time-aware/feed-rank).
- [ ] **Services:** `PromotionEngineService`, `PromotionAdminService`, `StockReservationService`, `ExperimentAssignmentService`, `RestaurantAdminService`, `RestaurantDashboardService`, `RestaurantBusyService`, `TenantService`, `LocationService`, `MenuSearchService`, `OptimizedSearchService`, `SearchSyncProjectionService`, `RecommendationQueryService`, Trie `AutocompleteService`; complete `MenuVersionService` (snapshot/preview/latest), `ReviewService.Moderate` (persist), `RestaurantQueryService` (menuSnapshot/preWarm).
- [ ] **Entities:** `Tenant`, search projection entities; complete `MenuItem`/`Review`/`Restaurant`/`PromoBanner` fields.
- [ ] **Repos:** `CustomizationChoice/Option`, `Tenant`, search repos; complete partial methods.
- [ ] **Mappers/Events:** `RestaurantMapper`, `ImageUrlResolver`, `RestaurantEventPublisher`, `MenuEventsPublisher`, `SearchSyncEventConsumer`, ES clients.
- [ ] **Config/Security:** SecurityConfig, ExperimentProperties, StockReservationProperties, search/personalization configs.

### C4. commerce
- [ ] **Controllers:** Order (cancel/details/cursor), `CustomerOrderController`, `LegacyOrderCompatController`, `OrderGrowthController` timeline, `CouponController`, `GiftCardController`, `GroupOrderController`, `SocialSelfCompatController`, `OrderAdjunctController`, `OrderAssistController`, `OrderOpsController`, `OrderStreamController` (SSE), `DisputeController`, `InternalOrderController`, `AdminOrderInternalController`, `DeliveryTruthAliasController`; Payment (GET by id/order, Wallet balance/txns, `InternalPaymentController`, `PaymentOperationsController`, `PaymentWebhookController`, `DeliveryPaymentController`); Delivery (`AdminZoneController`, `CityInternalController`, `RiderSelfController`, `RiderWalletController`, `ServiceabilityController`, `ServiceabilityCheckController`).
- [ ] **Services:** Order (`CouponService`, `OrderInvoiceService`, `OrderReorderService`, `OrderAssistService`, `OrderArchiveService`, `AsyncOrderCreateService`, `OrderCreateIdempotencyService`, `StuckOrderSweep`, `SubscriptionScheduler`, `PaymentSagaEventConsumer`, `SagaOutcome`, `SocialOrderService`); Payment (`AutoRefundService`, `CodWalletService`, `InternalPaymentService`, `OrderAmountResolver`, `RiderEarningService`, `SettlementAutomationService`); Delivery (`EtaService`, `RiderProximityMatcher`, `RiderOpsService`, `DeliveryOpsService`, distance calculators, retention).
- [ ] **Entities:** `Coupon`, `CouponUsage`, `GiftOrder`, `GroupOrderMember`, `OrderDeliveryProof`, `OrderEtaSnapshot`, `OrderInvoice`, `AgentCodWallet`, `CodWalletLedger`, `CommissionTier`, `RiderEarning`, `AgentActiveLoad`, `AgentShift`, `CityConfig`, `DeliveryZone`, `RiderDeliveryBatch`, `RiderDeliveryBatchOrder`, `RiderLocationUpdate`, `ZoneSurgeRule`.
- [ ] **Repos:** all missing (coupon/gift-order/group-member/proof/eta/invoice/COD/commission/rider/zone/batch/surge) + SQL for stubs.
- [ ] **Mappers/Events/Saga:** `OrderMapper`, `CartMapper`, `PaymentMapper`, `PaymentEventPublisher`, `DeliveryEventPublisher`, saga/outbox wiring, Kafka consumers, idempotency.
- [ ] **Config/Security:** PlatformConfig (outbox/saga), GatewayConfig, delivery configs, infra clients, SecurityConfig.

### C5. engagement
- [ ] **Controllers:** `PostController` (DELETE/comments/nearby), `OrderFromPostController`, `ChatController` (sessions/attachments), `ChatBotController` (SSE), `FraudController` (cases/stats/review), `GrowthController` (loyalty/referral), `LoyaltySelfController`, `NotificationController` (/test), `LiveStreamController` (SSE), `ReferralController` (13 eps), `SupportChatController` (rooms/messages/alerts), `FraudAlertController`, `SurveyController` (ratings/trending), `ChatWebSocketController`.
- [ ] **Services:** AI tools (16: SupportBot, IntentClassifier, VectorStore/PgVectorStore, EmbeddingProvider, OrderLookup/Tracking, Refund, SupportTicket, PiiRedactor, KnowledgeIngestion, EvaluationHarness); Social (LikeCounterManager, LikeSync, PostOrderConversion, OrderFromPostIdempotency); Growth (LoyaltyReconciliation, ReferralTracking, daily-cap/idempotency); Realtime (Redis relay/replay, SSE bridge, heartbeat, consumer); Survey (TrendingDish); Fraud (FraudScoringEngine, AttachmentValidator); Notification (real senders + CB/retry); SupportChat (AttachmentService).
- [ ] **Entities:** `PostOrderConversion`, `TrendingDish`; complete `SocialPost`/`DeliverySurvey`/`ReferralRecord`.
- [ ] **Repos:** SQL for ~20 stubs; add conversion/trending/idempotency repos.
- [ ] **Events/Feed/Cache:** post/like events, feed segmentation/cache/Bloom, message events, notification consumer, trending consumer, HTTP clients.
- [ ] **Config/Security:** SecurityConfig + domain configs.

### C6. admin
- [ ] **Controllers:** `AdminController` (route), `AdminGrowthController`, `ExperimentAdminController` (exposures), `FeatureFlagController`, `ChurnAdminController`, `ComplianceController` (signed export), `CustomerComplianceController`, `AnalyticsExportController` (CSV), `AdminOpsController` (12 eps), `AdminUserOpsController`, `AdminPromotionController`, `AdminOperationsController`, `FraudScoringController` (rule-based), `SupportTicketController` (admin), `DisputeController`, `DlqManagementController`.
- [ ] **Services:** `AnalyticsExportService`, `ChurnService`, `ConsentService`, `DataExportService`, `DataRetentionService`, `FeatureFlagService`, `ExperimentAssignmentService`, `FraudRiskScoringService`, `FraudAnalyticsService`, `ApiKeyService`, `TenantMeteringService`, `DisputeResolutionServiceImpl`; complete `AdminQueryService`/`AuditService`/`SupportTicketServiceImpl`.
- [ ] **Entities:** `ChurnScore`, `AnalyticsExportTask`, `ExperimentExposure`, `ApiKey`, `FeatureFlag`, `FraudReviewAction`, `DataExportRequest`, `ConsentRecord`, `Dispute`; complete `AuditEvent`/`RestaurantOrderStat`/`SupportTicket`.
- [ ] **Repos:** add missing + complete partials.
- [ ] **Events/Kafka-DLQ/AWS/DB:** domain events, DLQ consumer/reprocess, AdminAwsService, DeploymentCoordinator, CQRS consumer, feature-flag Redis.
- [ ] **Config/Security:** SecurityConfig (ADMIN gating), SupportSecurityConfig, infra clients, config loader.

### C7. gateway
- [ ] **Config loader:** bind routes/CORS/validation/rate-limit/lockout/cache/hedging/kill-switch/redis-pools/mTLS/SSE/feature-flags (currently hardcoded defaults).
- [ ] **Filters:** real JWT authorization (remove mockValidator), Redis rate-limit (429), account lockout (Redis Lua), cache (Redis + write-on-miss), feature flags (Redis + pub/sub), kill switch (set local + fallback), SSE URI rewrite, secure cookie rewrite, response size 413, response CORS dedupe, hedging register+race, streaming validation, upstream error mapping, api-version deprecation, mTLS, full route table with rewrites/retry/metrics.
- [ ] Wire `internal/redis/client.go` (dead) + dual-pool SSE relay.

---

## D. Execution Order & Exit Criteria

```
Cross-cutting: SQL repos + config loader + JWT authz  (do first, per service)
   ↓
platform-lib depth (aws/storage/authz/cache/scheduling/secrets/datasource/kafka)
   ↓
identity → catalog → commerce → engagement → admin → gateway  (controllers/services/entities/repos)
   ↓
validation: build/test/vet, contract tests, load test, cutover
```

**Per-service exit criteria (all must hold):**
1. `go build ./...`, `go test ./...`, `go vet ./...` green.
2. Every Java controller has a routed Fiber handler.
3. Every Java domain service is wired (not dead code).
4. No in-memory stub repos in the request path (SQL-backed).
5. JWT authz + config loader active.

---

## E. Definition of Done (100%)
- [ ] All 1,194 Java main files have a Go behavioral equivalent (excluding `package-info.java`).
- [ ] Zero dead/unwired Go code; zero stub repos in request path.
- [ ] Outbox/event/saga/messaging functional and consumed.
- [ ] Config externalized + JWT authz on every route.
- [ ] Contract + load tests pass; Java decommissioned after cutover.
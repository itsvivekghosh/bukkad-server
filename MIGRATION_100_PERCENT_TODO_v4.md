# Bhukkad Backend — 100% Migration TODO (v4, current-state accurate)

> **Date:** 2026-11-25
> **Basis:** Fresh comparison of all 7 Java services (1,194 main files) vs Go Fiber ports, reflecting the latest wiring.
> **Build state:** All 7 Go modules build + vet + test green (0 failures).

---

## A. Current Wired State (reachable now)

| Service | Wired services (main.go) | Routes | Build/Test |
|---------|--------------------------|--------|-----------|
| platform-lib | 45 pkgs | — | ✅ 0 fail |
| identity | 17 (Identity, AccountProfile, Address, ApiKey, Consent, CustomerMembership, DeviceToken, Fraud, IdentityEventPublisher, Jwt, MembershipPlan, Membership, Password, Referral, RefreshToken, Tenant, Totp) | 55 | ✅ |
| catalog | 15 (incl. Search, Personalization, PromoBanner) | 59 | ✅ |
| commerce | 10 (Order, Payment, Wallet, Delivery, Cart, Subscription, GiftCard, GroupOrder, Dunning, Settlement) | 24 | ✅ |
| engagement | 14 (Social, Notification, Growth, Referral, Survey, Fraud, Chat, Support, Loyalty, ChatSession, AffiliateReferral, FraudDetection, SupportChat, OrderLiveUpdate) | 38 | ✅ |
| admin | 6 (Analytics, Audit, Fraud, Experiment, Support, AdminQuery) | 15 | ✅ |
| gateway | filters + proxy | 3 (prefix) | ✅ |

**Newly wired across rounds:** outbox/saga/event (platform-lib), login-lockout (identity), search/autocomplete/recommend/trending + promo-banners (catalog), cart/subscription/giftcard/grouporder/dunning/settlement (commerce), loyalty/chat-session/affiliate/fraud-detection/support-chat/order-live (engagement), admin-query (admin).

**Dominant remaining gap:** most Go repos are **in-memory stubs** (not SQL); **no JWT authz / config loader** in any service; outbox/event publishers still no-op.

---

## B. Cross-Cutting Blockers (do first, per service)

- [ ] **SQL repos:** replace in-memory stubs.
  - identity `internal/repository/stubs.go` (17) → SQL.
  - commerce: `OrderItemRepository` + advanced repos (cart/sub/giftcard/grouporder/dunning/settlement stubs) → SQL.
  - engagement: ~20 repos in `engagement_repositories.go` → SQL (only Post/Like SQL).
  - catalog/admin: complete partial repos.
- [ ] **Config loader:** env/config binding (replace hardcoded `DATABASE_URL`/`PORT`).
- [ ] **Security:** JWT auth middleware + route authorization (Java `SecurityConfig`). Currently only CORS/logger/recover.
- [ ] **Outbox/events:** wire `outbox.Client` + `event.PlatformEventPublisher` (currently no-op).
- [ ] **Mappers/DTOs:** add mappers where handlers return entities.

---

## C. Per-Service Remaining Work

### C1. platform-lib
- [ ] `aws`: ~30 empty-struct services (IAM, KMS, Cognito, CloudFront, CloudTrail, GuardDuty, SecurityHub, WAFv2, Athena, Glue, Comprehend, Rekognition, Translate, StepFunctions, CloudFormation, ServiceCatalog, Config, AppAutoScaling, EC2, ECS, EKS, ElastiCache, DAX, RDS, OpenSearch, Firehose, Pipes, Route53, X-Ray, Backup, CloudWatch Logs/EMF).
- [ ] `storage`: CloudFront signed URLs, S3-backed, image variants, cache-control.
- [ ] `security/authz`: AuthorizationService/Policy/ExpressionHelper/ResourceOwnershipPolicy/DenialListener.
- [ ] `cache` invalidation aspects; `scheduling` Cron+lock; `secrets` AWS/Vault; `datasource` routing/pool; `kafka` exactly-once; `notifier`/`webhook` real senders; expand `logging`/`metrics`/`web`/`config`/`ratelimit`.

### C2. identity
- [ ] Controllers: complete Customer (favorites/consent), CustomerSelf (profile/referral/favorites/address/GDPR), CustomerAccount (notif-prefs/membership/export), AdminUserInternal (list/verify/activate/erase), Compliance (consent set/withdraw/export), Tenant (by-domain/verify/features), Affiliate (PUT/stats/track), Jwks (real keys), KeyRotation (/status,/refresh), Platform (cities/tenants).
- [ ] Services: IdentityService.Register (users row + profile + event + referral init), RefreshTokenService.revokeAccessEpoch (Redis), TotpService admin path, AffiliateService.getStats, IdentityEventPublisher.enqueue (outbox), RsaSigningKeys load, CustomUserDetailsService, DevAdminBootstrap.
- [ ] Repos: SQL for all 17. Config/Security: SecurityConfig + loader.

### C3. catalog
- [ ] Controllers: InternalRestaurant, AdminRestaurant, RestaurantOwner, Tenant, MenuCategory (POST/PUT/DELETE), MenuCategoryCompat, MenuOps (16), MenuBulk, InternalMenu, MenuVersion preview, Review (menu-item/my), DynamicPricing (/pricing+happy-hour), InventoryAlert (/inventory/alerts), InventoryStockReservation, ExperimentAdmin (/admin/experiments), PromotionEvaluate, Feed, SurpriseMe, PublicBrowse (14), Recommendation (reorder/collab/time-aware/feed-rank).
- [ ] Services: PromotionEngine, PromotionAdmin, StockReservation, ExperimentAssignment, RestaurantAdmin/Dashboard/Busy, Tenant, Location, MenuSearch, OptimizedSearch, SearchSyncProjection, RecommendationQuery, Trie Autocomplete; complete MenuVersion (snapshot/preview/latest), Review.Moderate (persist), RestaurantQuery (menuSnapshot/preWarm).
- [ ] Entities: Tenant, search projections; complete MenuItem/Review/Restaurant/PromoBanner.
- [ ] Repos: CustomizationChoice/Option, Tenant, search; complete partials.
- [ ] Mappers/Events: RestaurantMapper, ImageUrlResolver, RestaurantEventPublisher, MenuEventsPublisher, SearchSyncEventConsumer, ES clients. Config/Security.

### C4. commerce
- [ ] Controllers: Order (cancel/details/cursor), CustomerOrder, LegacyOrderCompat, OrderGrowth timeline, Coupon, OrderAdjunct, OrderAssist, OrderOps, OrderStream (SSE), Dispute, InternalOrder, AdminOrderInternal, DeliveryTruthAlias; Payment (GET by id/order, Wallet balance/txns, InternalPayment, PaymentOperations, PaymentWebhook, DeliveryPayment); Delivery (AdminZone, CityInternal, RiderSelf, RiderWallet, Serviceability, ServiceabilityCheck).
- [ ] Services: Order (Coupon, OrderInvoice, OrderReorder, OrderAssist, OrderArchive, AsyncOrderCreate, OrderCreateIdempotency, StuckOrderSweep, SubscriptionScheduler, PaymentSagaEventConsumer, SagaOutcome, SocialOrder); Payment (AutoRefund, CodWallet, InternalPayment, OrderAmountResolver, RiderEarning, SettlementAutomation); Delivery (Eta, RiderProximityMatcher, RiderOps, DeliveryOps, distance calculators, retention).
- [ ] Entities: Coupon, CouponUsage, GiftOrder, GroupOrderMember, OrderDeliveryProof, OrderEtaSnapshot, OrderInvoice, AgentCodWallet, CodWalletLedger, CommissionTier, RiderEarning, AgentActiveLoad, AgentShift, CityConfig, DeliveryZone, RiderDeliveryBatch, RiderDeliveryBatchOrder, RiderLocationUpdate, ZoneSurgeRule.
- [ ] Repos: all missing + SQL for stubs. Mappers/Events/Saga: OrderMapper, CartMapper, PaymentMapper, Payment/DeliveryEventPublisher, saga/outbox, Kafka consumers, idempotency. Config/Security + infra clients.

### C5. engagement
- [ ] Controllers: Post (DELETE/comments/nearby), OrderFromPost, Chat (sessions/attachments), ChatBot (SSE), Fraud (cases/stats/review), Growth (loyalty/referral), LoyaltySelf, Notification (/test), LiveStream (SSE), Referral (13), SupportChat (rooms/messages/alerts — partial), FraudAlert, Survey (ratings/trending), ChatWebSocket.
- [ ] Services: AI tools (16: SupportBot, IntentClassifier, VectorStore/PgVectorStore, EmbeddingProvider, OrderLookup/Tracking, Refund, SupportTicket, PiiRedactor, KnowledgeIngestion, EvaluationHarness); Social (LikeCounterManager, LikeSync, PostOrderConversion, OrderFromPostIdempotency); Growth (LoyaltyReconciliation, ReferralTracking, daily-cap/idempotency); Realtime (Redis relay/replay, SSE bridge, heartbeat, consumer); Survey (TrendingDish); Fraud (FraudScoringEngine, AttachmentValidator); Notification (real senders + CB/retry); SupportChat (AttachmentService).
- [ ] Entities: PostOrderConversion, TrendingDish; complete SocialPost/DeliverySurvey/ReferralRecord.
- [ ] Repos: SQL for ~20 stubs; add conversion/trending/idempotency. Events/Feed/Cache: post/like events, feed segmentation/cache/Bloom, message events, consumers, HTTP clients. Config/Security.

### C6. admin
- [ ] Controllers: AdminController (route), AdminGrowth, ExperimentAdmin (exposures), FeatureFlag, ChurnAdmin, Compliance (signed export), CustomerCompliance, AnalyticsExport (CSV), AdminOps (12), AdminUserOps, AdminPromotion, AdminOperations, FraudScoring (rule-based), SupportTicket (admin), Dispute, DlqManagement.
- [ ] Services: AnalyticsExport, Churn, Consent, DataExport, DataRetention, FeatureFlag, ExperimentAssignment, FraudRiskScoring, FraudAnalytics, ApiKey, TenantMetering, DisputeResolution; complete AdminQuery/Audit/SupportTicket.
- [ ] Entities: ChurnScore, AnalyticsExportTask, ExperimentExposure, ApiKey, FeatureFlag, FraudReviewAction, DataExportRequest, ConsentRecord, Dispute; complete AuditEvent/RestaurantOrderStat/SupportTicket.
- [ ] Repos: add missing + complete partials. Events/Kafka-DLQ/AWS/DB: domain events, DLQ consumer/reprocess, AdminAwsService, DeploymentCoordinator, CQRS consumer, feature-flag Redis. Config/Security (ADMIN gating) + infra clients.

### C7. gateway
- [ ] Config loader (routes/CORS/validation/rate-limit/lockout/cache/hedging/kill-switch/redis-pools/mTLS/SSE/feature-flags).
- [ ] Filters: real JWT authorization (remove mockValidator), Redis rate-limit (429), account lockout (Redis Lua), cache (Redis + write-on-miss), feature flags (Redis + pub/sub), kill switch (set local + fallback), SSE URI rewrite, secure cookie rewrite, response size 413, response CORS dedupe, hedging register+race, streaming validation, upstream error mapping, api-version deprecation, mTLS, full route table with rewrites/retry/metrics. Wire dead `internal/redis/client.go` + dual-pool SSE relay.

---

## D. Execution Order & Exit Criteria

```
Cross-cutting: SQL repos + config loader + JWT authz (per service)
   ↓
platform-lib depth (aws/storage/authz/cache/scheduling/secrets/datasource/kafka)
   ↓
identity → catalog → commerce → engagement → admin → gateway (controllers/services/entities/repos)
   ↓
validation: build/test/vet, contract tests, load test, cutover
```

**Per-service exit criteria:** build/test/vet green; every Java controller routed; every domain service wired; zero stub repos in request path; JWT authz + config loader active.

---

## E. Definition of Done (100%)
- [ ] All 1,194 Java main files have a Go behavioral equivalent (excl. `package-info.java`).
- [ ] Zero dead/unwired code; zero stub repos in request path.
- [ ] Outbox/event/saga/messaging functional and consumed.
- [ ] Config externalized + JWT authz on every route.
- [ ] Contract + load tests pass; Java decommissioned after cutover.
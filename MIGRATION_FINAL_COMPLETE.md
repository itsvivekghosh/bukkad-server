# Bhukkad Backend — FINAL Java→Go Fiber Migration (Complete Reference)

> **Date:** 2026-11-25
> **Status:** All 7 Go modules `go build` + `go vet` + `go test` green (0 failures, 70 packages).
> **Scope:** 1,194 Java main files → Go Fiber v2. This is the authoritative, consolidated list of **all remaining work**.

---

## 1. Current Verified State

| Service | Wired Services | SQL Repos | Config Loader | JWT Authz | Status |
|---------|---------------|-----------|---------------|-----------|--------|
| platform-lib | 45 pkgs (outbox SQL/Relay/Retention, saga Coordinator, event, config) | — | ✅ | (lib) | ✅ |
| identity | 17 | 3 (Customer/User/Address) | ✅ | middleware built | ✅ |
| catalog | 15 (Search, Personalization, PromoBanner) | partial | ✅ | ❌ | ✅ |
| commerce | 10 (Cart, Subscription, GiftCard, GroupOrder, Dunning, Settlement + 4) | stubs | ✅ | ❌ | ✅ |
| engagement | 14 (Loyalty, ChatSession, Affiliate, FraudDetection, SupportChat, OrderLive + 6) | stubs | ✅ | ❌ | ✅ |
| admin | 6 (AdminQuery + 5) | partial | ✅ | ❌ | ✅ |
| gateway | filters + proxy (real JWT + config) | N/A | ✅ | ✅ | ✅ |

**Totals:** 62 services wired, ~179 routes, 3 SQL repos, 5 config loaders, 1 JWT middleware. **All green.**

---

## 2. Cross-Cutting Remaining (apply per service)

- [ ] **JWT authz wiring:** apply `middleware.AuthorizationFilter` (built in identity) to protected router groups in identity/catalog/commerce/engagement/admin.
- [ ] **SQL repos:** replace in-memory stubs (identity 14, commerce ~10, engagement ~20, catalog/admin partial).
- [ ] **Outbox/events:** services publish via `platform-lib/outbox.Client` + `event.PlatformEventPublisher` (currently no-op).
- [ ] **Mappers/DTOs:** add mappers where handlers return entities.

---

## 3. Per-Service File-by-File Remaining

### 3.1 platform-lib (Java `common/*` → Go)
- [ ] `aws/*` (30 files): IAM, KMS, Cognito, CloudFront, CloudTrail, GuardDuty, SecurityHub, WAFv2, Athena, Glue, Comprehend, Rekognition, Translate, StepFunctions, CloudFormation, ServiceCatalog, Config, ApplicationAutoScaling, EC2, ECS, EKS, ElastiCache, DAX, RDS, OpenSearchServerless, Firehose, Pipes, Route53, XRay, Backup, CloudWatchLogs, EMF.
- [ ] `storage/*`: CloudFrontConfig/Properties, CloudFrontSignedUrlProvider, ImageStorageConfig/Properties, CacheControlProperties (S3-backed).
- [ ] `security/authz/*`: AuthorizationService, AuthorizationPolicy, AuthorizationExpressionHelper, ResourceOwnershipPolicy, AuthorizationRequest/Decision, AuthorizationDenialListener.
- [ ] `cache/*`: invalidation aspects, CacheInvalidationListenerStarter, pattern delete.
- [ ] `scheduling/*`: Cron + SchedulerLockConfig (distributed lock).
- [ ] `secrets/*`: AWS Secrets Manager / Vault backend.
- [ ] `datasource/*`: read/write + shard routing + live pool tuning.
- [ ] `kafka/*`: exactly-once/transactional offsets, rebalance lifecycle.
- [ ] `notifier/*`, `webhook/*`: real senders/publisher.
- [ ] `logging/*`, `metrics/*`, `web/*`, `config/*`, `ratelimit/*`: expand to Java parity.

### 3.2 identity (Java `com.bhukkad.identity.*`)
- [ ] **Controllers** (`api/controller/*` → `internal/handler/*`): CustomerController (favorites/consent), CustomerSelfController (profile/referral/favorites/address/GDPR), CustomerAccountController (notif-prefs/membership/export), AdminUserInternalController (list/verify/activate/erase), ComplianceController (consent set/withdraw/export), TenantController (by-domain/verify/features), AffiliateController (PUT/stats/track), JwksController (real keys), KeyRotationController (/status,/refresh), PlatformController (cities/tenants).
- [ ] **Services** (`domain/service/impl/*`): IdentityService.Register (users row + profile + event + referral init), RefreshTokenService.revokeAccessEpoch (Redis), TotpService admin path, AffiliateService.getStats, IdentityEventPublisher (outbox), RsaSigningKeys load, CustomUserDetailsService, DevAdminBootstrap.
- [ ] **Entities:** all 17 present ✅.
- [ ] **Repos:** 14 remaining → SQL (Admin, RefreshToken, PasswordResetToken, DeviceToken, ApiKey, Tenant, MembershipPlan, CustomerMembership, AffiliateCode, AffiliateReferral, ConsentRecord, FavoriteRestaurant, RestaurantOwner, DeliveryAgent, CustomerNotificationPreference, AuditEvent, FraudEvent).
- [ ] **Config/Security:** SecurityConfig (JWT chain) + wire AuthorizationFilter.

### 3.3 catalog (Java `com.bhukkad.catalog.*`)
- [ ] **Controllers** (`restaurant|search|personalization/api/controller/*`): InternalRestaurant, AdminRestaurant, RestaurantOwner, Tenant, MenuCategory (POST/PUT/DELETE), MenuCategoryCompat, MenuOps (16), MenuBulk, InternalMenu, MenuVersion preview, Review (menu-item/my), DynamicPricing (/pricing+happy-hour), InventoryAlert (/inventory/alerts), InventoryStockReservation, ExperimentAdmin (/admin/experiments), PromotionEvaluate, Feed, SurpriseMe, PublicBrowse (14), Recommendation (reorder/collab/time-aware/feed-rank).
- [ ] **Services:** PromotionEngine, PromotionAdmin, StockReservation, ExperimentAssignment, RestaurantAdmin/Dashboard/Busy, Tenant, Location, MenuSearch, OptimizedSearch, SearchSyncProjection, RecommendationQuery, Trie Autocomplete; complete MenuVersion (snapshot/preview/latest), Review.Moderate (persist), RestaurantQuery (menuSnapshot/preWarm).
- [ ] **Entities:** Tenant, MenuItemSearchEntity, RestaurantSearchEntity, RestaurantDocument; complete MenuItem/Review/Restaurant/PromoBanner.
- [ ] **Repos:** CustomizationChoice/Option, Tenant, search repos; complete partial methods.
- [ ] **Mappers/Events:** RestaurantMapper, ImageUrlResolver, RestaurantEventPublisher, MenuEventsPublisher, SearchSyncEventConsumer, ES clients.
- [ ] **Config/Security:** SecurityConfig, ExperimentProperties, StockReservationProperties, search/personalization configs; wire AuthorizationFilter.

### 3.4 commerce (Java `com.bhukkad.commerce.*`)
- [ ] **Controllers** (order/payment/delivery `api/controller/*`): Order (cancel/details/cursor), CustomerOrder, LegacyOrderCompat, OrderGrowth timeline, Coupon, OrderAdjunct, OrderAssist, OrderOps, OrderStream (SSE), Dispute, InternalOrder, AdminOrderInternal, DeliveryTruthAlias; Payment (GET by id/order, Wallet balance/txns, InternalPayment, PaymentOperations, PaymentWebhook, DeliveryPayment); Delivery (AdminZone, CityInternal, RiderSelf, RiderWallet, Serviceability, ServiceabilityCheck).
- [ ] **Services:** Order (Coupon, OrderInvoice, OrderReorder, OrderAssist, OrderArchive, AsyncOrderCreate, OrderCreateIdempotency, StuckOrderSweep, SubscriptionScheduler, PaymentSagaEventConsumer, SagaOutcome, SocialOrder); Payment (AutoRefund, CodWallet, InternalPayment, OrderAmountResolver, RiderEarning, SettlementAutomation); Delivery (Eta, RiderProximityMatcher, RiderOps, DeliveryOps, distance calculators, retention).
- [ ] **Entities:** Coupon, CouponUsage, GiftOrder, GroupOrderMember, OrderDeliveryProof, OrderEtaSnapshot, OrderInvoice, AgentCodWallet, CodWalletLedger, CommissionTier, RiderEarning, AgentActiveLoad, AgentShift, CityConfig, DeliveryZone, RiderDeliveryBatch, RiderDeliveryBatchOrder, RiderLocationUpdate, ZoneSurgeRule.
- [ ] **Repos:** all missing + SQL for stubs.
- [ ] **Mappers/Events/Saga:** OrderMapper, CartMapper, PaymentMapper, Payment/DeliveryEventPublisher, saga/outbox, Kafka consumers, idempotency.
- [ ] **Config/Security:** PlatformConfig (outbox/saga), GatewayConfig, delivery configs, infra clients; wire AuthorizationFilter.

### 3.5 engagement (Java `com.bhukkad.engagement.*`)
- [ ] **Controllers:** Post (DELETE/comments/nearby), OrderFromPost, Chat (sessions/attachments), ChatBot (SSE), Fraud (cases/stats/review), Growth (loyalty/referral), LoyaltySelf, Notification (/test), LiveStream (SSE), Referral (13), SupportChat (rooms/messages/alerts), FraudAlert, Survey (ratings/trending), ChatWebSocket.
- [ ] **Services:** AI tools (16: SupportBot, IntentClassifier, VectorStore/PgVectorStore, EmbeddingProvider, OrderLookup/Tracking, Refund, SupportTicket, PiiRedactor, KnowledgeIngestion, EvaluationHarness); Social (LikeCounterManager, LikeSync, PostOrderConversion, OrderFromPostIdempotency); Growth (LoyaltyReconciliation, ReferralTracking, daily-cap); Realtime (Redis relay/replay, SSE bridge, heartbeat, consumer); Survey (TrendingDish); Fraud (FraudScoringEngine, AttachmentValidator); Notification (real senders + CB/retry); SupportChat (AttachmentService).
- [ ] **Entities:** PostOrderConversion, TrendingDish; complete SocialPost/DeliverySurvey/ReferralRecord.
- [ ] **Repos:** SQL for ~20 stubs; add conversion/trending/idempotency.
- [ ] **Events/Feed/Cache:** post/like events, feed segmentation/cache/Bloom, message events, consumers, HTTP clients.
- [ ] **Config/Security:** SecurityConfig + domain configs; wire AuthorizationFilter.

### 3.6 admin (Java `com.bhukkad.admin.*`)
- [ ] **Controllers:** AdminController (route), AdminGrowth, ExperimentAdmin (exposures), FeatureFlag, ChurnAdmin, Compliance (signed export), CustomerCompliance, AnalyticsExport (CSV), AdminOps (12), AdminUserOps, AdminPromotion, AdminOperations, FraudScoring (rule-based), SupportTicket (admin), Dispute, DlqManagement.
- [ ] **Services:** AnalyticsExport, Churn, Consent, DataExport, DataRetention, FeatureFlag, ExperimentAssignment, FraudRiskScoring, FraudAnalytics, ApiKey, TenantMetering, DisputeResolution; complete AdminQuery/Audit/SupportTicket.
- [ ] **Entities:** ChurnScore, AnalyticsExportTask, ExperimentExposure, ApiKey, FeatureFlag, FraudReviewAction, DataExportRequest, ConsentRecord, Dispute; complete AuditEvent/RestaurantOrderStat/SupportTicket.
- [ ] **Repos:** add missing + complete partials.
- [ ] **Events/Kafka-DLQ/AWS/DB:** domain events, DLQ consumer/reprocess, AdminAwsService, DeploymentCoordinator, CQRS consumer, feature-flag Redis.
- [ ] **Config/Security:** SecurityConfig (ADMIN gating), SupportSecurityConfig, infra clients; wire AuthorizationFilter.

### 3.7 gateway (Java `com.bhukkad.gateway.*`)
- [ ] Config loader ✅, JWT ✅.
- [ ] **Filters:** Redis rate-limit (429), account lockout (Redis Lua), cache (Redis + write-on-miss), feature flags (Redis + pub/sub), kill switch, SSE URI rewrite, secure cookie, response size 413, response CORS dedupe, hedging register+race, streaming validation, upstream error mapping, api-version deprecation, mTLS, full route table with rewrites/retry/metrics.
- [ ] Wire dead `internal/redis/client.go` + dual-pool SSE relay.

---

## 4. Execution Order

```
1. Wire JWT AuthorizationFilter into protected groups (5 services)   ← next
2. Remaining identity SQL repos (14)
3. platform-lib depth (aws/storage/authz/cache/scheduling/secrets/datasource/kafka)
4. identity → catalog → commerce → engagement → admin → gateway (controllers/services/entities/repos)
5. Validation: build/test/vet, contract (Pact), load (k6 2x peak), cutover
```

**Per-service exit criteria (all must hold):**
1. `go build ./...`, `go test ./...`, `go vet ./...` green.
2. Every Java controller has a routed Fiber handler.
3. Every Java domain service is wired (not dead code).
4. Zero in-memory stub repos in the request path (SQL-backed).
5. JWT authz + config loader active.

---

## 5. Definition of Done (100%)

- [ ] All 1,194 Java main files have a Go behavioral equivalent (excl. `package-info.java`).
- [ ] Zero dead/unwired Go code; zero stub repos in request path.
- [ ] Outbox/event/saga/messaging functional and consumed by services.
- [ ] Config externalized + JWT authz on every route.
- [ ] Contract + load tests pass; Java decommissioned after parallel-run cutover.

---

## 6. Change Log (this migration effort)

| Round | Change | Verified |
|-------|--------|----------|
| 0 | platform-lib outbox (SQL/Relay/Retention), saga Coordinator, event pkg | ✅ 45 pkgs |
| 1 | identity login-lockout wired | ✅ |
| 2 | catalog search/autocomplete/recommend/trending + promo-banners | ✅ |
| 3 | commerce cart/subscription/giftcard/grouporder/dunning/settlement | ✅ |
| 4 | engagement loyalty/chat-session/affiliate/fraud/support-chat/order-live | ✅ |
| 5 | admin AdminController (audit-trail/fraud/fraud-flag/stats) | ✅ |
| 6 | gateway real JWT validator + config loader; platform-lib config loader | ✅ |
| 7 | identity SQL repos (Customer/User/Address) | ✅ |
| 8 | config loaders (5 services) + identity JWT authz middleware | ✅ 70 pkgs |

**Next:** wire JWT authz into routers → remaining identity SQL repos → platform-lib depth → per-service controllers/services.
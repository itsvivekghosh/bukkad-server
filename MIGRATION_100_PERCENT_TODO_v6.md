# Bhukkad Backend — 100% Migration TODO (v6, FINAL)

> **Date:** 2026-11-25
> **Status:** All 7 Go modules `go build` + `go vet` + `go test` green (0 failures, 69 packages).
> **Basis:** Fresh comparison of 1,194 Java files vs Go Fiber ports.

---

## A. Current Verified State

| Service | Wired Services | SQL Repos | Routes | Status |
|---------|---------------|-----------|--------|--------|
| platform-lib | 45 pkgs (outbox SQL/Relay/Retention, saga Coordinator, event, config loader) | — | — | ✅ |
| identity | 17 | **3** (Customer, User, Address) | 55 | ✅ |
| catalog | 15 (incl. Search, Personalization, PromoBanner) | partial | 59 | ✅ |
| commerce | 10 (Order, Payment, Wallet, Delivery, Cart, Subscription, GiftCard, GroupOrder, Dunning, Settlement) | stubs | 24 | ✅ |
| engagement | 14 (Social, Notification, Growth, Referral, Survey, Fraud, Chat, Support, Loyalty, ChatSession, Affiliate, FraudDetection, SupportChat, OrderLive) | stubs | 38 | ✅ |
| admin | 6 (Analytics, Audit, Fraud, Experiment, Support, AdminQuery) | partial | 15 | ✅ |
| gateway | filters + proxy (real JWT + config loader) | N/A | 3 | ✅ |

**Total: 62 services wired, 179 routes, 3 SQL repos. All green.**

---

## B. Remaining Work to 100%

### B1. Cross-Cutting (do first, per service)
- [ ] **SQL repos:** identity 14 remaining (Admin, RefreshToken, PasswordResetToken, DeviceToken, ApiKey, Tenant, MembershipPlan, CustomerMembership, AffiliateCode, AffiliateReferral, ConsentRecord, FavoriteRestaurant, RestaurantOwner, DeliveryAgent, CustomerNotificationPreference, AuditEvent, FraudEvent); commerce ~10; engagement ~20; catalog/admin partial.
- [ ] **Config loader:** only gateway has it. Add to identity/catalog/commerce/engagement/admin (copy `config.Load` pattern).
- [ ] **JWT authz:** only gateway has real validator. Add middleware to the 5 services.
- [ ] **Outbox/events:** platform-lib ready; services not publishing.

### B2. Per-Service Remaining

**identity** — controllers (Customer favorites/consent, CustomerSelf, CustomerAccount, AdminUserInternal, Compliance, Tenant, Affiliate, Jwks real keys, KeyRotation, Platform); services (Register full, revokeAccessEpoch Redis, Totp admin, Affiliate.getStats, EventPublisher outbox, RsaSigningKeys load); 14 SQL repos; SecurityConfig + config loader.

**catalog** — controllers (InternalRestaurant, AdminRestaurant, RestaurantOwner, Tenant, MenuCategory CRUD, MenuCategoryCompat, MenuOps, MenuBulk, InternalMenu, MenuVersion preview, Review menu-item, DynamicPricing /pricing, InventoryAlert, InventoryStockReservation, ExperimentAdmin, PromotionEvaluate, Feed, SurpriseMe, PublicBrowse, Recommendation); services (PromotionEngine, PromotionAdmin, StockReservation, ExperimentAssignment, RestaurantAdmin/Dashboard/Busy, Tenant, Location, MenuSearch, OptimizedSearch, SearchSyncProjection, RecommendationQuery, Trie Autocomplete; complete MenuVersion/Review.Moderate/RestaurantQuery); entities (Tenant, search projections); repos (CustomizationChoice/Option, Tenant, search); mappers/events (RestaurantMapper, ImageUrlResolver, publishers, ES clients); SecurityConfig + config loader.

**commerce** — controllers (Order cancel/details/cursor, CustomerOrder, LegacyOrderCompat, OrderGrowth, Coupon, OrderAdjunct/Assist/Ops, OrderStream SSE, Dispute, InternalOrder, AdminOrderInternal, DeliveryTruthAlias; Payment GET/Wallet/Internal/Operations/Webhook/DeliveryPayment; Delivery AdminZone/CityInternal/RiderSelf/RiderWallet/Serviceability); services (Coupon, OrderInvoice, OrderReorder, OrderAssist, OrderArchive, AsyncOrderCreate, OrderCreateIdempotency, StuckOrderSweep, SubscriptionScheduler, PaymentSagaEventConsumer, SagaOutcome, SocialOrder; AutoRefund, CodWallet, InternalPayment, OrderAmountResolver, RiderEarning, SettlementAutomation; Eta, RiderProximityMatcher, RiderOps, DeliveryOps, distance calculators); entities (Coupon, CouponUsage, GiftOrder, GroupOrderMember, OrderDeliveryProof, OrderEtaSnapshot, OrderInvoice, AgentCodWallet, CodWalletLedger, CommissionTier, RiderEarning, AgentActiveLoad, AgentShift, CityConfig, DeliveryZone, RiderDeliveryBatch, RiderDeliveryBatchOrder, RiderLocationUpdate, ZoneSurgeRule); repos SQL; mappers/events/saga; config/security.

**engagement** — controllers (Post DELETE/comments, OrderFromPost, Chat sessions/attachments, ChatBot SSE, Fraud cases/stats, Growth loyalty/referral, LoyaltySelf, Notification /test, LiveStream SSE, Referral 13, SupportChat, FraudAlert, Survey ratings/trending, ChatWebSocket); services (AI tools 16; Social LikeCounter/LikeSync/PostOrderConversion/OrderFromPostIdempotency; Growth LoyaltyReconciliation/ReferralTracking; Realtime Redis relay/replay/SSE bridge/heartbeat; Survey TrendingDish; Fraud ScoringEngine/AttachmentValidator; Notification real senders; SupportChat AttachmentService); entities (PostOrderConversion, TrendingDish; complete SocialPost/DeliverySurvey/ReferralRecord); ~20 SQL repos; events/feed/cache; config/security.

**admin** — controllers (AdminController route, AdminGrowth, ExperimentAdmin exposures, FeatureFlag, ChurnAdmin, Compliance signed export, CustomerCompliance, AnalyticsExport CSV, AdminOps, AdminUserOps, AdminPromotion, AdminOperations, FraudScoring rule-based, SupportTicket admin, Dispute, DlqManagement); services (AnalyticsExport, Churn, Consent, DataExport, DataRetention, FeatureFlag, ExperimentAssignment, FraudRiskScoring, FraudAnalytics, ApiKey, TenantMetering, DisputeResolution; complete AdminQuery/Audit/SupportTicket); entities (ChurnScore, AnalyticsExportTask, ExperimentExposure, ApiKey, FeatureFlag, FraudReviewAction, DataExportRequest, ConsentRecord, Dispute; complete AuditEvent/RestaurantOrderStat); repos; events/Kafka-DLQ/AWS/DB; config/security (ADMIN gating).

**gateway** — config loader done ✅; JWT done ✅; filters (Redis rate-limit, account lockout Lua, cache write-on-miss, feature flags pub/sub, kill switch, SSE URI rewrite, secure cookie, response 413, CORS dedupe, hedging, streaming validation, upstream error mapping, api-version deprecation, mTLS, full route table); wire dead redis client + dual-pool SSE.

**platform-lib** — aws (~30 services), storage (CloudFront/S3), security/authz, cache invalidation, scheduling Cron+lock, secrets AWS/Vault, datasource routing, kafka exactly-once, notifier/webhook real senders.

---

## C. Execution Order
```
1. Per-service config loader + JWT authz (copy gateway pattern)  ← next
2. Remaining identity SQL repos
3. platform-lib depth (aws/storage/authz/cache/scheduling/secrets/datasource/kafka)
4. identity → catalog → commerce → engagement → admin → gateway (controllers/services/entities/repos)
5. Validation: build/test/vet, contract, load, cutover
```

**Per-service exit:** build/test/vet green; every Java controller routed; every domain service wired; zero stub repos in request path; JWT authz + config loader active.

---

## D. Definition of Done (100%)
- [ ] All 1,194 Java main files have a Go behavioral equivalent.
- [ ] Zero dead/unwired code; zero stub repos in request path.
- [ ] Outbox/event/saga/messaging functional and consumed.
- [ ] Config externalized + JWT authz on every route.
- [ ] Contract + load tests pass; Java decommissioned after cutover.

---

## E. Next 3 Immediate Actions
1. Add `config.Load` (YAML+env) to identity/catalog/commerce/engagement/admin `cmd/*/main.go`.
2. Add gateway-style JWT `AuthorizationFilter` middleware to the 5 services' routers.
3. Migrate the remaining 14 identity repositories to SQL.
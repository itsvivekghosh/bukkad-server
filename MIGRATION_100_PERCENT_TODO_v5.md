# Bhukkad Backend — 100% Migration TODO (v5, FINAL)

> **Date:** 2026-11-25  
> **Status:** All 7 modules `go build` + `go vet` + `go test` green (0 failures).  
> **Basis:** Fresh comparison of 1,194 Java files vs Go Fiber ports.

---

## A. Current Wired State (Reachable Now)

| Service | Wired Services | Routes | Status |
|---------|---------------|--------|--------|
| platform-lib | 45 pkgs (outbox SQL/Relay/Retention, saga Coordinator, event pkg, config loader) | — | ✅ 0 fail |
| identity | 17 services (Identity, AccountProfile, Address, ApiKey, Consent, CustomerMembership, DeviceToken, Fraud, IdentityEventPublisher, Jwt, MembershipPlan, Membership, Password, Referral, RefreshToken, Tenant, Totp) | 55 | ✅ |
| catalog | 15 services (Search, Personalization, PromoBanner, Cuisine, MenuCategory, MenuItem, MenuVersion, PromotionCampaign, InventoryAlert, DynamicPricing, ExperimentExposure, CampaignUsage, MenuItemRating, Restaurant, Review) | 59 | ✅ |
| commerce | 10 services (Order, Payment, Wallet, Delivery, Cart, Subscription, GiftCard, GroupOrder, Dunning, Settlement) | 24 | ✅ |
| engagement | 14 services (Social, Notification, Growth, Referral, Survey, Fraud, Chat, Support, Loyalty, ChatSession, AffiliateReferral, FraudDetection, SupportChat, OrderLiveUpdate) | 38 | ✅ |
| admin | 6 services (Analytics, Audit, Fraud, Experiment, Support, AdminQuery) | 15 | ✅ |
| gateway | filters + proxy (real JWT validator, config loader) | 3 (prefix) | ✅ |

**Total:** 62 services wired, 179 routes reachable. All 7 modules green.

---

## B. Remaining Work to 100%

### 1. Cross-Cutting (Must do first, per service)

| Blocker | Status | Detail |
|---------|--------|--------|
| **SQL repos** | 🔴 Blocking | Identity: 1 stub file; Commerce: 2 stub files; Engagement: 1 stub file. All stubs use in-memory maps. |
| **JWT authz + config loader** | 🔴 Blocking | Only gateway has both. Identity/catalog/commerce/engagement/admin: no JWT middleware, no config loader. |
| **Outbox/events** | 🟡 Partial | platform-lib has outbox relay + event pkg; services not publishing. |
| **Mappers/DTOs** | 🟡 Partial | Handlers return entities directly; no MapStruct equivalents. |

### 2. Per-Service Remaining (Priority Order)

#### identity (17/17 services wired, 55 routes)
- **Controllers to complete:** Customer (favorites/consent), CustomerSelf (profile/GDPR), CustomerAccount (notif-prefs/membership/export), AdminUserInternal (list/verify/erase), Compliance (consent set/withdraw/export), Tenant (by-domain/verify/features), Affiliate (PUT/stats), Jwks (real keys), KeyRotation, Platform.
- **Services:** IdentityService.Register (users row + profile + event + referral), RefreshTokenService.revokeAccessEpoch (Redis), TotpService admin, AffiliateService.getStats, IdentityEventPublisher (outbox), RsaSigningKeys load, CustomUserDetailsService.
- **Repos:** 17 → SQL (currently 1 stub file `stubs.go`).
- **Config/Security:** SecurityConfig (JWT chain), config loader.

#### catalog (15/15 services wired, 59 routes)
- **Controllers:** InternalRestaurant, AdminRestaurant, RestaurantOwner, Tenant, MenuCategory (POST/PUT/DELETE), MenuCategoryCompat, MenuOps (16), MenuBulk, InternalMenu, MenuVersion preview, Review (menu-item/my), DynamicPricing (/pricing+happy-hour), InventoryAlert (/inventory/alerts), InventoryStockReservation, ExperimentAdmin, PromotionEvaluate, Feed, SurpriseMe, PublicBrowse (14), Recommendation (reorder/collab/time-aware/feed-rank).
- **Services:** PromotionEngine, PromotionAdmin, StockReservation, ExperimentAssignment, RestaurantAdmin/Dashboard/Busy, Tenant, Location, MenuSearch, OptimizedSearch, SearchSyncProjection, RecommendationQuery, Trie Autocomplete; complete MenuVersion (snapshot/preview/latest), Review.Moderate (persist), RestaurantQuery (menuSnapshot/preWarm).
- **Entities:** Tenant, search projections; complete MenuItem/Review/Restaurant/PromoBanner.
- **Repos:** CustomizationChoice/Option, Tenant, search; complete partials.
- **Mappers/Events:** RestaurantMapper, ImageUrlResolver, RestaurantEventPublisher, MenuEventsPublisher, SearchSyncEventConsumer, ES clients. Config/Security.

#### commerce (10/10 services wired, 24 routes)
- **Controllers:** Order (cancel/details/cursor), CustomerOrder, LegacyOrderCompat, OrderGrowth timeline, Coupon, OrderAdjunct, OrderAssist, OrderOps, OrderStream (SSE), Dispute, InternalOrder, AdminOrderInternal, DeliveryTruthAlias; Payment (GET by id/order, Wallet balance/txns, InternalPayment, PaymentOperations, PaymentWebhook, DeliveryPayment); Delivery (AdminZone, CityInternal, RiderSelf, RiderWallet, Serviceability, ServiceabilityCheck).
- **Services:** Order (Coupon, OrderInvoice, OrderReorder, OrderAssist, OrderArchive, AsyncOrderCreate, OrderCreateIdempotency, StuckOrderSweep, SubscriptionScheduler, PaymentSagaEventConsumer, SagaOutcome, SocialOrder); Payment (AutoRefund, CodWallet, InternalPayment, OrderAmountResolver, RiderEarning, SettlementAutomation); Delivery (Eta, RiderProximityMatcher, RiderOps, DeliveryOps, distance calculators, retention).
- **Entities:** Coupon, CouponUsage, GiftOrder, GroupOrderMember, OrderDeliveryProof, OrderEtaSnapshot, OrderInvoice, AgentCodWallet, CodWalletLedger, CommissionTier, RiderEarning, AgentActiveLoad, AgentShift, CityConfig, DeliveryZone, RiderDeliveryBatch, RiderDeliveryBatchOrder, RiderLocationUpdate, ZoneSurgeRule.
- **Repos:** All missing + SQL for stubs. Mappers/Events/Saga: OrderMapper, CartMapper, PaymentMapper, Payment/DeliveryEventPublisher, saga/outbox, Kafka consumers, idempotency. Config/Security + infra clients.

#### engagement (14/14 services wired, 38 routes)
- **Controllers:** Post (DELETE/comments/nearby), OrderFromPost, Chat (sessions/attachments), ChatBot (SSE), Fraud (cases/stats/review), Growth (loyalty/referral), LoyaltySelf, Notification (/test), LiveStream (SSE), Referral (13), SupportChat (rooms/messages/alerts — partial), FraudAlert, Survey (ratings/trending), ChatWebSocket.
- **Services:** AI tools (16: SupportBot, IntentClassifier, VectorStore/PgVectorStore, EmbeddingProvider, OrderLookup/Tracking, Refund, SupportTicket, PiiRedactor, KnowledgeIngestion, EvaluationHarness); Social (LikeCounterManager, LikeSync, PostOrderConversion, OrderFromPostIdempotency); Growth (LoyaltyReconciliation, ReferralTracking, daily-cap/idempotency); Realtime (Redis relay/replay, SSE bridge, heartbeat, consumer); Survey (TrendingDish); Fraud (FraudScoringEngine, AttachmentValidator); Notification (real senders + CB/retry); SupportChat (AttachmentService).
- **Entities:** PostOrderConversion, TrendingDish; complete SocialPost/DeliverySurvey/ReferralRecord.
- **Repos:** SQL for ~20 stubs; add conversion/trending/idempotency. Events/Feed/Cache: post/like events, feed segmentation/cache/Bloom, message events, consumers, HTTP clients. Config/Security.

#### admin (6/6 services wired, 15 routes)
- **Controllers:** AdminController (route), AdminGrowth, ExperimentAdmin (exposures), FeatureFlag, ChurnAdmin, Compliance (signed export), CustomerCompliance, AnalyticsExport (CSV), AdminOps (12), AdminUserOps, AdminPromotion, AdminOperations, FraudScoring (rule-based), SupportTicket (admin), Dispute, DlqManagement.
- **Services:** AnalyticsExport, Churn, Consent, DataExport, DataRetention, FeatureFlag, ExperimentAssignment, FraudRiskScoring, FraudAnalytics, ApiKey, TenantMetering, DisputeResolution; complete AdminQuery/Audit/SupportTicket.
- **Entities:** ChurnScore, AnalyticsExportTask, ExperimentExposure, ApiKey, FeatureFlag, FraudReviewAction, DataExportRequest, ConsentRecord, Dispute; complete AuditEvent/RestaurantOrderStat/SupportTicket.
- **Repos:** Add missing + complete partials. Events/Kafka-DLQ/AWS/DB: domain events, DLQ consumer/reprocess, AdminAwsService, DeploymentCoordinator, CQRS consumer, feature-flag Redis. Config/Security (ADMIN gating) + infra clients.

#### gateway (filters+proxy, 3 prefix routes)
- **Config loader:** done ✅ (env binding + YAML via platform-lib config)
- **JWT auth:** done ✅ (real validator with mock fallback)
- **Filters:** rate-limit (Redis), account lockout (Redis Lua), cache (Redis + write-on-miss), feature flags (Redis + pub/sub), kill switch, SSE URI rewrite, secure cookie, response size 413, response CORS dedupe, hedging register+race, streaming validation, upstream error mapping, api-version deprecation, mTLS, full route table with rewrites/retry/metrics.
- **Wire:** `internal/redis/client.go` + dual-pool SSE relay.

### platform-lib (45 pkgs green)
- `aws`: ~30 empty-struct services (IAM, KMS, Cognito, CloudFront, CloudTrail, GuardDuty, SecurityHub, WAFv2, Athena, Glue, Comprehend, Rekognition, Translate, StepFunctions, CloudFormation, ServiceCatalog, Config, AppAutoScaling, EC2, ECS, EKS, ElastiCache, DAX, RDS, OpenSearch, Firehose, Pipes, Route53, X-Ray, Backup, CloudWatch Logs/EMF).
- `storage`: CloudFront signed URLs, S3-backed, image variants, cache-control.
- `security/authz`: AuthorizationService/Policy/ExpressionHelper/ResourceOwnershipPolicy/DenialListener.
- `cache` invalidation aspects; `scheduling` Cron+lock; `secrets` AWS/Vault; `datasource` routing/pool; `kafka` exactly-once; `notifier`/`webhook` real senders; expand `logging`/`metrics`/`web`/`config`/`ratelimit`.

---

## C. Execution Order & Exit Criteria

```
1. Cross-cutting: SQL repos + config loader + JWT authz (per service, one at a time)
2. platform-lib depth (aws/storage/authz/cache/scheduling/secrets/datasource/kafka)
3. identity → catalog → commerce → engagement → admin → gateway
4. Validation: build/test/vet, contract tests, load test, cutover
```

**Per-service exit:** `go build/test/vet` green; every Java controller routed; every domain service wired; zero stub repos in request path; JWT authz + config loader active.

---

## D. Definition of Done (100%)

- [ ] All 1,194 Java main files have a Go behavioral equivalent (excl. `package-info.java`).
- [ ] Zero dead/unwired code; zero stub repos in request path.
- [ ] Outbox/event/saga/messaging functional and consumed.
- [ ] Config externalized + JWT authz on every route.
- [ ] Contract + load tests pass; Java decommissioned after cutover.

---

## E. Next 3 Immediate Actions (Start Here)

1. **Identity SQL repos** — replace `stubs.go` with pgx-backed `UserRepository`, `CustomerRepository`, `AddressRepository` (core auth path).
2. **Per-service config loader** — copy gateway's `config.Load` pattern to identity/catalog/commerce/engagement/admin `cmd/*/main.go`.
3. **Per-service JWT middleware** — copy gateway's `newJWTValidator` + `AuthorizationFilter` wiring to each service router.
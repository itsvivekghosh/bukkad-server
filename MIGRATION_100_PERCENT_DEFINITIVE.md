# Bhukkad Backend — DEFINITIVE 100% Migration (Java → Go Fiber)

> **Date:** 2026-11-28
> **State:** All 7 Go modules green (build + vet + test, **0 failures**, 70 packages).
> **Goal:** 100% behavioral parity with 1,194 Java files.
> **This single doc supersedes all prior migration docs (v1–v6, MASTER, FINAL, REMAINING).**
> **Legend:** ✅ done · `[ ]` remaining. Each item = Java source → Go target.

---

## Current Verified State

| Service | Java Files | Go Files | Java Controllers | Go Handler Methods | Java Domain Svcs | Go Svc Files | SQL Repos | Coverage |
|---------|-----------|----------|-----------------|-------------------|------------------|--------------|-----------|----------|
| platform-lib | 330 | 53 pkgs | 2 | — | ~15 | 53 pkgs | — | ~55% |
| identity | 117 | 45 | 12 | 62 | 13 | 16 | **17/17** | ~60% |
| catalog | 138 | 14 | 25 | 59 | 54 | 5 | partial | ~25% |
| commerce | 266 | 18 | 33 | 24 | 85 | 5 | 12/14 | ~30% |
| engagement | 220 | 22 | 14 | 38 | 64 | 3 | ~20/21 | ~25% |
| admin | 97 | 19 | 16 | 11 | 25 | 3 | partial | ~30% |
| gateway | 26 | 23 | 1 | proxy | 0 | 0 | N/A | ~50% |
| **Total** | **1,194** | **~194** | **103** | **~194** | **~241** | **~32** | — | **~35%** |

**Already wired & green:** platform-lib (outbox SQL/Relay/Retention, saga Coordinator, event pkg, config loader, cache, scheduling, secrets, ~30 typed AWS clients, S3, CloudFront), identity (17 SQL repos, JWT, JWKS real keys, consent, favorites, login-lockout, outbox), catalog (search/autocomplete/recommend/trending, promotions engine, stock reservation, menu-ops, public-browse, promo-banners, menu-category CRUD, outbox), commerce (order/payment/wallet/delivery/cart/subscription/giftcard/grouporder/dunning/settlement + outbox/amounts/eta/matching/coupon/lifecycle/invoice, 12 SQL repos), engagement (social/notification/growth/referral/survey/fraud/chat/loyalty/affiliate/live + intent/PII/realtime/trending/vector/knowledge/support-bot, ~20 SQL repos, outbox), admin (query/analytics/audit/fraud/experiment/support + export/churn/feature-flags/fraud-scoring/DLQ/dispute/data-retention/consent/metering/assignment, outbox), gateway (JWT validator, config loader, proxy, rate-limit, cache, kill-switch, size-limit, account-lockout, feature-flags, hedging, mTLS, contract/load tests).

---

## PHASE 1 — Cross-Cutting (do first, per service)

- [ ] **JWT authz wiring** into catalog/commerce/engagement/admin routers (middleware exists; identity/gateway done).
- [ ] **Outbox/event publishing** in catalog/engagement/admin (identity/commerce done; platform-lib ready).
- [ ] **SQL repos** for remaining stubs: commerce (OrderItem done; Cart/Subscription/GiftCard/GroupOrder/Dunning/Settlement stubs), engagement (~20 stubs), catalog/admin partial.
- [ ] **Mappers/DTOs** (replace entity returns with DTOs where Java used MapStruct).
- [ ] **Config loader** in all services (gateway/identity done; catalog/commerce/engagement/admin partial).

**Exit:** build/test/vet green; JWT authz + config active; zero stub repos in request path.

---

## PHASE 2 — platform-lib depth

- [ ] **AWS typed clients** (~30 remaining): IAM, KMS, Cognito, CloudFront, CloudTrail, GuardDuty, SecurityHub, WAFv2, Athena, Glue, Comprehend, Rekognition, Translate, StepFunctions, CloudFormation, ServiceCatalog, Config, AppAutoScaling, EC2, ECS, EKS, ElastiCache, DAX, RDS, OpenSearchServerless, Firehose, Pipes, Route53, XRay, Backup, CloudWatchLogs, CloudWatch, SSM, EventBridge, Kinesis, DynamoDbTable. *(Note: earlier attempt broke build due to missing deps — add deps to go.mod first, use correct `service/X/types` import paths.)*
- [ ] **Storage:** S3-backed (Local/Memory/CloudFront done), image resize, cache-control.
- [ ] **Security/authz:** AuthorizationService/Policy/ResourceOwnershipPolicy/DenialListener wiring.
- [ ] **Cache:** invalidation aspects (markers only), listener/subscriber, pattern delete for Redis.
- [ ] **Scheduling:** distributed lock wired into executeTasks, honor Cron.
- [ ] **Secrets:** AWS Secrets Manager / Vault backend (Env/File done).
- [ ] **Datasource:** read/write + shard routing + live pool tuning.
- [ ] **Kafka:** exactly-once (transactional offsets, rebalance, lag logger).
- [ ] **Notifier/Webhook:** real senders (Twilio/Resilient).

---

## PHASE 3 — Identity (finish)

**Controllers:**
- [ ] `CustomerController` — consent list, favorites list.
- [ ] `CustomerSelfController` — GET/PUT profile, referral info, address CRUD, GDPR export/delete.
- [ ] `CustomerAccountController` — notif-prefs, membership/status, compliance/export.
- [ ] `AdminUserInternalController` — list/verify/activate/deactivate/erase.
- [ ] `ComplianceController` — consent list + signed export.
- [ ] `TenantController` — by-domain/verify-domain/features.
- [ ] `AffiliateController` — PUT code/stats/track.
- [ ] `KeyRotationController` — /status,/refresh.
- [ ] `PlatformController` — cities/tenants.

**Services/Config:**
- [ ] `IdentityService.Register` full (users row + profile + event + referral init).
- [ ] `RefreshTokenService.revokeAccessEpoch` (Redis).
- [ ] `TotpService` admin path, `AffiliateService.getStats`.
- [ ] `IdentityEventPublisher` (outbox), `RsaSigningKeys` load, `CustomUserDetailsService`, `DevAdminBootstrap`.
- [ ] `SecurityConfig` (JWT chain), `JwtProperties`, `RsaKeyProperties`.

---

## PHASE 4 — Catalog (finish)

**Controllers (19):**
- [ ] AdminRestaurant(8), RestaurantOwner(8), InternalRestaurant, Tenant.
- [ ] MenuCategoryCompat, MenuOps(16), MenuBulk, InternalMenu, MenuVersion preview.
- [ ] Review menu-item/my, DynamicPricing /pricing, InventoryAlert /inventory/alerts, InventoryStockReservation.
- [ ] ExperimentAdmin exposures, PromotionEvaluate, Feed(4), SurpriseMe, PublicBrowse(14 extended), Recommendation collab/time-aware/feed-rank.

**Services (49; PromotionEngine/StockReservation/OptimizedSearch/RecommendationQuery/MenuCategory ✅):**
- [ ] MenuSearch, SearchSyncProjection, RestaurantAdmin/Dashboard/Busy, Tenant, Location.
- [ ] ExperimentAssignment (catalog), PromotionAdmin, PromoBannerAdmin.
- [ ] MenuVersion snapshot/preview, Review.Moderate persist, RestaurantQuery preWarm, Trie Autocomplete.

**Entities/Repos/Mappers/Events/Config:**
- [ ] Entities: Tenant, search projections; complete MenuItem/Review/Restaurant/PromoBanner.
- [ ] Repos: CustomizationChoice/Option, Tenant, search; complete partials.
- [ ] Mappers/Events: RestaurantMapper, ImageUrlResolver, publishers, SearchSyncEventConsumer, ES.
- [ ] Config/Security.

---

## PHASE 5 — Commerce (finish)

**Controllers (29):**
- [ ] Order: cancel/details/cursor, CustomerOrder, LegacyOrderCompat, OrderGrowth, OrderAdjunct/Assist/Ops, OrderStream SSE, Dispute, InternalOrder, InternalRecommendation, AdminOrderInternal, DeliveryTruthAlias, SocialSelfCompat.
- [ ] Payment: GET by id/order, Wallet balance/txns, InternalPayment, PaymentOperations, PaymentWebhook, DeliveryPayment.
- [ ] Delivery: AdminZone, CityInternal, RiderSelf, RiderWallet, Serviceability, ServiceabilityCheck.

**Services (80; AmountResolver/Eta/RiderMatching/Coupon/Lifecycle/Outbox/Invoice ✅):**
- [ ] Order: Archive, Assist, CreateIdempotency, CreateJob, Reorder, SagaCompensation, Timeline, ScheduledProcessor/Validator, Social, StuckOrderSweep, SubscriptionScheduler, PaymentSagaEventConsumer, SagaOutcome, AsyncOrderCreate.
- [ ] Payment: AutoRefund, CodWallet, InternalPayment, RiderEarning, SettlementAutomation, Wallet(partial).
- [ ] Delivery: DeliveryOps, RiderOps, RiderLocationRetention, distance calculators.

**Entities/Repos/Mappers/Events/Config:**
- [ ] 19 entities: Coupon, CouponUsage, GiftOrder, GroupOrderMember, OrderDeliveryProof, OrderEtaSnapshot, OrderInvoice, AgentCodWallet, CodWalletLedger, CommissionTier, RiderEarning, AgentActiveLoad, AgentShift, CityConfig, DeliveryZone, RiderDeliveryBatch, RiderDeliveryBatchOrder, RiderLocationUpdate, ZoneSurgeRule *(entities added; repos pending)*.
- [ ] SQL for 2 stub repos; OrderMapper/CartMapper/PaymentMapper; Payment/DeliveryEventPublisher; saga/outbox; Kafka consumers; idempotency.
- [ ] Config/Security + infra clients.

---

## PHASE 6 — Engagement (finish)

**Controllers (8):**
- [ ] Post DELETE/comments/nearby, OrderFromPost, ChatBot SSE, Fraud cases/stats, Growth loyalty/referral, LoyaltySelf, LiveStream SSE, Referral(13), FraudAlert, Survey ratings/trending, ChatWebSocket.

**Services (61; IntentClassifier/PiiRedactor/OrderLiveRelay/TrendingDish/VectorStore/SupportBot/Knowledge/LoyaltyReconciliation ✅):**
- [ ] AI tools (14): PgVectorStore, EmbeddingProvider/Simple, OrderLookup/Tracking/DevOrder*, Refund/DevRefund, SupportTicketTool(Impl)/Dev, KnowledgeIngestion, EvaluationHarness.
- [ ] Social: LikeCounterManager, LikeSync, PostOrderConversion, OrderFromPostIdempotency.
- [ ] Growth: ReferralTracking.
- [ ] Realtime: RedisOrderLiveRelay, OrderLiveReplayStore/Redis, OrderLiveSseBridge, SseHeartbeatScheduler, OrderLiveEventConsumer.
- [ ] Fraud: FraudScoringEngine, AttachmentValidator; Notification real senders; AttachmentService.

**Entities/Repos/Events/Config:**
- [ ] Entities: PostOrderConversion, TrendingDish (added); complete SocialPost/DeliverySurvey/ReferralRecord.
- [ ] SQL for ~20 stubs; conversion/trending/idempotency repos.
- [ ] post/like events, feed segmentation/cache/Bloom, message events, consumers, HTTP clients.
- [ ] Config/Security.

---

## PHASE 7 — Admin (finish)

**Controllers (13; AnalyticsExport/Churn/FeatureFlag/FraudScoring/DLQ/Dispute/AdminOps services ✅):**
- [ ] AdminController route, AdminGrowth, ExperimentAdmin exposures, ChurnAdmin, Compliance signed export, CustomerCompliance, AnalyticsExport CSV, AdminUserOps, AdminPromotion, AdminOperations, SupportTicket admin, DlqManagement.

**Services (22; AnalyticsExport/Churn/FeatureFlag/FraudScoring/DLQ/Dispute/Consent/Metering/Assignment/DataExport/Retention ✅):**
- [ ] ApiKey, TenantBillingWebhook; complete AdminQuery/Audit/SupportTicket.

**Entities/Repos/Events/Config:**
- [ ] 9 entities (added); complete AuditEvent/RestaurantOrderStat/SupportTicket.
- [ ] Repos for 9 entities; domain events, DLQ consumer wiring, AdminAwsService, DeploymentCoordinator, CQRS consumer, feature-flag Redis.
- [ ] Config/Security (ADMIN gating) + infra clients.

---

## PHASE 8 — Gateway (finish)

- [ ] Config-driven route table (~60 routes, rewrites, retry, metrics, per-route kill-switch/SSE).
- [ ] Redis-backed: rate-limit (429), account lockout (Lua), cache (write-on-miss), feature flags (pub/sub + rollout).
- [ ] EdgeSizeLimit response 413, TransportHeaderHygiene response CORS dedupe, SecureCookie rewrite.
- [ ] EdgeRequestHedging register + race, RequestValidation streaming + STRICT_DUPLICATE.
- [ ] UpstreamUnavailable DNS/connect/timeout mapping, ApiVersioning unknown→v1 + Deprecation/Sunset.
- [ ] GatewayMtls TLS/x509, wire dead redis client + dual-pool SSE relay.

---

## PHASE 9 — Validation & Cutover

- [ ] `go build/test/vet` green all modules.
- [ ] Contract tests (Pact) with all consumers.
- [ ] Load test (k6) at 2× peak.
- [ ] Observability: metrics/traces/logs/alerts.
- [ ] Strangler-fig cutover: route % via gateway, parallel run, decommission Java.

---

## Execution Order
```
1 (cross-cutting) → 2 (platform-lib) → 3 (identity) → 4 (catalog) → 5 (commerce) → 6 (engagement) → 7 (admin) → 8 (gateway) → 9 (validation)
```

## Exit Criteria per Phase
1. build/test/vet green 2. every Java controller routed 3. every domain service wired 4. zero stub repos in request path 5. JWT authz + config active.

## Definition of Done (100%)
- [ ] All 1,194 Java main files have Go behavioral equivalent.
- [ ] Zero dead/unwired code; zero stub repos.
- [ ] Outbox/event/saga/messaging functional + consumed.
- [ ] Config externalized + JWT authz on every route.
- [ ] Contract + load tests pass; Java decommissioned.

---

## File Count Summary (remaining)
| Phase | Controllers | Services | Entities | Est. Files |
|-------|------------|----------|----------|-----------|
| 1 cross-cutting | — | — | — | ~20 |
| 2 platform-lib | — | ~40 aws + 10 | — | ~60 |
| 3 identity | 9 | 6 | 0 | ~30 |
| 4 catalog | 19 | 49 | 4 | ~120 |
| 5 commerce | 29 | 80 | 0 (entities done) | ~150 |
| 6 engagement | 8 | 61 | 2 | ~130 |
| 7 admin | 13 | 2 | 0 (entities done) | ~40 |
| 8 gateway | — | 8 filters | 0 | ~20 |
| 9 validation | — | — | — | ~20 |
| **Total** | **~78** | **~256** | **~6** | **~590** |
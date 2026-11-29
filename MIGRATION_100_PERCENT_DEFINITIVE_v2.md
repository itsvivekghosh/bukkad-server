# Bhukkad Backend — 100% Migration: THE Definitive Document

> **Date:** 2026-11-26
> **State:** All 7 Go modules green — `go build` + `go vet` + `go test` = **72 packages, 0 failures**.
> **Goal:** 100% behavioral parity with 1,194 Java files.
> **This ONE doc supersedes ALL prior migration docs (v1–v6, MASTER, FINAL, REMAINING, COMPLETE, ROADMAP).**
> **Legend:** ✅ done · `[ ]` remaining. Each line = Java source → Go target.

---

## VERIFIED CURRENT STATE

| Service | Java | Go | Controllers (Java→Go) | Domain Svcs (Java→Go) | SQL Repos | Coverage |
|---------|------|----|----|----|----|----|----------|
| platform-lib | 330 | 60 | 2→— | ~15→60 pkgs | — | ~55% |
| identity | 117 | 45 | 12→12 | 13→16 | **17/17** | ~60% |
| catalog | 138 | 14 | 25→6 | 54→5 | partial | ~20% |
| commerce | 266 | 18 | 33→10 | 85→5 | 13/14 | ~30% |
| engagement | 220 | 22 | 14→6 | 64→3 | ~20/21 | ~25% |
| admin | 97 | 19 | 16→6 | 25→3 | partial | ~30% |
| gateway | 26 | 23 | 1→proxy | 0 | N/A | ~45% |
| **Total** | **1,194** | **201** | **103→~40** | **~241→~92** | — | **~35%** |

**Already wired & green:** platform-lib (outbox/saga/event/config/S3/SecretsManager/~30 typed AWS/cache/scheduling/secrets), identity (17 SQL, JWT, JWKS, consent, favorites, outbox), catalog (search/reco/promo/stock/menuops/publicbrowse/menu-category/admin/outbox), commerce (order/payment/wallet/delivery/cart/sub/giftcard/grouporder/dunning/settlement + outbox/amounts/eta/matching/coupon/lifecycle/invoice, 13 SQL), engagement (social/growth/referral/chat/loyalty/affiliate/live + intent/PII/realtime/trending/vector/knowledge/supportbot/outbox, ~20 SQL), admin (query/analytics/audit/fraud/experiment/support + export/churn/feature-flags/fraud-scoring/DLQ/dispute/data-retention/consent/metering/assignment/outbox), gateway (JWT/config/proxy/rate-limit/cache/kill-switch/size-limit/account-lockout/feature-flags/hedging/mtls).

---

## PHASE 1 — CROSS-CUTTING (do first, per service)

- [ ] JWT authz wiring into catalog/commerce/engagement/admin routers (middleware exists; identity/gateway done).
- [ ] Outbox publishing in catalog/engagement/admin (identity/commerce done; platform-lib ready).
- [ ] SQL repos: catalog (4 missing), commerce (1 stub), engagement (~1 stub), admin (partial).
- [ ] Mappers/DTOs (replace entity returns).
- [ ] Config loaders (done 5 services; verify).

**Exit:** build/test/vet green; JWT authz + config active; zero stub repos in request path.

---

## PHASE 2 — platform-lib depth

- [ ] **AWS typed clients** (~26 remaining): IAM, KMS, Cognito, CloudFront, CloudTrail, GuardDuty, SecurityHub, WAFv2, Athena, Glue, Comprehend, Rekognition, Translate, StepFunctions, CloudFormation, ServiceCatalog, Config, AppAutoScaling, EC2, ECS, EKS, ElastiCache, DAX, RDS, OpenSearchServerless, Firehose, Pipes, Route53, XRay, Backup, CloudWatchLogs, CloudWatch, SSM, EventBridge, Kinesis, DynamoDbTable. *(Add deps to go.mod first; use `service/X/types` import paths.)*
- [ ] `storage`: S3-backed (Local/Memory/CloudFront done), image resize, cache-control.
- [ ] `security/authz`: AuthorizationService/Policy/ResourceOwnershipPolicy/DenialListener wiring.
- [ ] `cache`: invalidation aspects, listener/subscriber, Redis pattern delete.
- [ ] `scheduling`: wire DistributedLock into executeTasks + honor Cron.
- [ ] `secrets`: AWS Secrets Manager / Vault backend.
- [ ] `datasource`: read/write + shard routing + live pool tuning.
- [ ] `kafka`: exactly-once (transactional offsets, rebalance, lag logger).
- [ ] `notifier`/`webhook`: real senders (Twilio/Resilient).

**Exit:** every package at behavioral parity; `go test ./...` green.

---

## PHASE 3 — Identity (finish)

**Controllers (10):**
- [ ] `CustomerController` consent list, favorites list.
- [ ] `CustomerSelfController` GET/PUT profile, referral info, address CRUD, GDPR export/delete.
- [ ] `CustomerAccountController` notif-prefs, membership/status, compliance/export.
- [ ] `AdminUserInternalController` list/verify/activate/deactivate/erase.
- [ ] `ComplianceController` consent list + signed export.
- [ ] `TenantController` by-domain/verify-domain/features.
- [ ] `AffiliateController` PUT code/stats/track.
- [ ] `KeyRotationController` /status,/refresh.
- [ ] `PlatformController` cities/tenants.
- [ ] `JwksController` rotation.

**Services/Config:**
- [ ] `IdentityService.Register` full (users row + owner/agent profile + event + referral init).
- [ ] `RefreshTokenService.revokeAccessEpoch` (Redis).
- [ ] `TotpService` admin path, `AffiliateService.getStats`.
- [ ] `IdentityEventPublisher` (outbox — done), `RsaSigningKeys` load, `CustomUserDetailsService`, `DevAdminBootstrap`.
- [ ] `SecurityConfig` (JWT chain), `JwtProperties`, `RsaKeyProperties`.

---

## PHASE 4 — Catalog (finish)

**Controllers (19):**
- [ ] AdminRestaurant(8), RestaurantOwner(8), InternalRestaurant, Tenant
- [ ] MenuCategory POST/PUT/DELETE, MenuCategoryCompat, MenuOps(16), MenuBulk, InternalMenu, MenuVersion preview
- [ ] Review menu-item/my, DynamicPricing /pricing, InventoryAlert /inventory/alerts, InventoryStockReservation
- [ ] ExperimentAdmin exposures, PromotionEvaluate, Feed(4), SurpriseMe, PublicBrowse(14), Recommendation collab/time-aware/feed-rank

**Services (49; PromotionEngine/StockReservation/OptimizedSearch/RecommendationQuery/MenuCategory/RestaurantOps ✅):**
- [ ] MenuSearch, SearchSyncProjection, RestaurantAdmin/Dashboard/Busy, Tenant, Location
- [ ] ExperimentAssignment, PromotionAdmin, PromoBannerAdmin
- [ ] MenuVersion snapshot/preview, Review.Moderate persist, RestaurantQuery preWarm, Trie Autocomplete

**Entities/Repos/Mappers/Events/Config:**
- [ ] Entities: Tenant, search projections; complete MenuItem/Review/Restaurant/PromoBanner.
- [ ] Repos: CustomizationChoice/Option, Tenant, search; complete partials.
- [ ] Mappers/Events: RestaurantMapper, ImageUrlResolver, publishers, SearchSyncEventConsumer, ES.
- [ ] Config/Security.

---

## PHASE 5 — Commerce (finish)

**Controllers (29):**
- [ ] Order cancel/details/cursor, CustomerOrder, LegacyOrderCompat, OrderGrowth, OrderAdjunct/Assist/Ops, OrderStream SSE, Dispute, InternalOrder, InternalRecommendation, AdminOrderInternal, DeliveryTruthAlias, SocialSelfCompat
- [ ] Payment GET/Wallet/Internal/Operations/Webhook/DeliveryPayment
- [ ] Delivery AdminZone/CityInternal/RiderSelf/RiderWallet/Serviceability/ServiceabilityCheck
- [ ] Cart/Coupon/GiftCard/GroupOrder/Subscription handlers (services done)

**Services (80; AmountResolver/Eta/RiderMatching/Coupon/Lifecycle/Outbox/Invoice/CodWallet/Settlement/AutoRefund ✅):**
- [ ] Order: Archive, Assist, CreateIdempotency, CreateJob, Reorder, SagaCompensation, Timeline, ScheduledProcessor/Validator, Social, StuckOrderSweep, SubscriptionScheduler, PaymentSagaEventConsumer, SagaOutcome, AsyncOrderCreate
- [ ] Payment: InternalPayment, SettlementAutomation, Wallet(partial)
- [ ] Delivery: DeliveryOps, RiderOps, RiderLocationRetention, distance calculators

**Entities/Repos/Mappers/Events/Config:**
- [ ] 19 entities (added ✅) → SQL repos.
- [ ] Mappers: OrderMapper, CartMapper, PaymentMapper.
- [ ] Events: Payment/DeliveryEventPublisher; saga/outbox; Kafka consumers; idempotency.
- [ ] Config/Security + infra clients.

---

## PHASE 6 — Engagement (finish)

**Controllers (8):**
- [ ] Post DELETE/comments/nearby, OrderFromPost, ChatBot SSE, Fraud cases/stats, Growth loyalty/referral, LoyaltySelf, LiveStream SSE, Referral(13), FraudAlert, Survey ratings/trending, ChatWebSocket

**Services (61; IntentClassifier/PiiRedactor/OrderLiveRelay/TrendingDish/VectorStore/SupportBot/Knowledge/LoyaltyReconciliation ✅):**
- [ ] AI tools (14): PgVectorStore, EmbeddingProvider/Simple, OrderLookup/Tracking/DevOrder*, Refund/DevRefund, SupportTicketTool(Impl)/Dev, KnowledgeIngestion, EvaluationHarness
- [ ] Social: LikeCounterManager, LikeSync, PostOrderConversion, OrderFromPostIdempotency
- [ ] Growth: ReferralTracking
- [ ] Realtime: RedisOrderLiveRelay, OrderLiveReplayStore/Redis, OrderLiveSseBridge, SseHeartbeatScheduler, OrderLiveEventConsumer
- [ ] Fraud: FraudScoringEngine, AttachmentValidator; Notification real senders; AttachmentService

**Entities/Repos/Events/Feed/Cache:**
- [ ] Entities: PostOrderConversion, TrendingDish (added ✅); complete SocialPost/DeliverySurvey/ReferralRecord.
- [ ] SQL for ~1 stub; conversion/trending/idempotency repos.
- [ ] post/like events, feed segmentation/cache/Bloom, message events, consumers, HTTP clients.
- [ ] Config/Security.

---

## PHASE 7 — Admin (finish)

**Controllers (13; AnalyticsExport/Churn/FeatureFlag/FraudScoring/DLQ/Dispute/AdminOps ✅):**
- [ ] AdminController route, AdminGrowth, ExperimentAdmin exposures, ChurnAdmin, Compliance signed export, CustomerCompliance, AnalyticsExport CSV, AdminUserOps, AdminPromotion, AdminOperations, SupportTicket admin, DlqManagement

**Services (22; AnalyticsExport/Churn/FeatureFlag/FraudScoring/DLQ/Dispute/Consent/Metering/Assignment/DataExport/Retention/ExperimentAssignment ✅):**
- [ ] ApiKey, TenantBillingWebhook; complete AdminQuery/Audit/SupportTicket

**Entities/Repos/Events/Config:**
- [ ] 9 entities (added ✅) → SQL repos.
- [ ] Events: domain events, DLQ consumer wiring, AdminAwsService, DeploymentCoordinator, CQRS consumer, feature-flag Redis.
- [ ] Config/Security (ADMIN gating) + infra clients.

---

## PHASE 8 — Gateway (finish)

- [ ] Config-driven route table (~60 routes, rewrites, retry, metrics, per-route kill-switch/SSE).
- [ ] Redis-backed: rate-limit (done), account lockout (Lua), cache write-on-miss (done), feature flags (pub/sub + rollout).
- [ ] EdgeSizeLimit response 413 (done), TransportHeaderHygiene response CORS dedupe, SecureCookie rewrite.
- [ ] EdgeRequestHedging register+race, RequestValidation streaming + STRICT_DUPLICATE.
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

## EXECUTION ORDER
```
1 Cross-cutting → 2 platform-lib → 3 identity → 4 catalog → 5 commerce → 6 engagement → 7 admin → 8 gateway → 9 validation
```

## EXIT CRITERIA PER PHASE
1. build/test/vet green 2. every Java controller routed 3. every domain service wired 4. zero stub repos in request path 6. JWT authz + config active.

## DEFINITION OF DONE (100%)
- [ ] All 1,194 Java main files have Go behavioral equivalent.
- [ ] Zero dead/unwired code; zero stub repos.
- [ ] Outbox/event/saga/messaging functional + consumed.
- [ ] Config externalized + JWT authz on every route.
- [ ] Contract + load tests pass; Java decommissioned.

---

## FILE COUNT SUMMARY (remaining)
| Phase | Controllers | Services | Entities | Est. Files |
|-------|------------|----------|----------|-----------|
| 1 cross-cutting | — | — | — | ~20 |
| 2 platform-lib | — | ~26 aws + 10 | — | ~60 |
| 3 identity | 9 | 6 | 0 | ~30 |
| 4 catalog | 19 | 49 | 4 | ~120 |
| 5 commerce | 29 | 60 | 0 (done) | ~150 |
| 6 engagement | 8 | 47 | 2 (done) | ~130 |
| 7 admin | 13 | 2 | 0 (done) | ~40 |
| 8 gateway | — | 8 filters | 0 | ~20 |
| 9 validation | — | — | — | ~20 |
| **Total** | **~78** | **~198** | **~6** | **~590** |

**NEXT:** Phase 1 (JWT wiring + outbox) → Phase 2 (AWS typed clients) → Phase 3 (identity controllers).
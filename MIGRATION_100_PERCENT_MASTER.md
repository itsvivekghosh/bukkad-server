# Bhukkad Backend — MASTER 100% Migration (Java → Go Fiber)

> **Date:** 2026-11-26
> **State:** 70 Go packages green (0 failures). ~35–40% business-logic coverage.
> **Goal:** 100% behavioral parity with 1,194 Java files.
> **Legend:** ✅ done · `[ ]` remaining. Each item = Java source → Go target.
> **This is the single authoritative document. Supersedes all prior migration docs.**

---

## Current Verified State

| Service | Java Files | Go Files | Java Controllers | Go Handler Methods | Java Domain Svcs | Go Svc Files | Coverage |
|---------|-----------|----------|-----------------|-------------------|------------------|--------------|----------|
| identity | 117 | 45 | 12 | 62 | 13 | 16 | ~55% |
| catalog | 138 | 14 | 25 | 59 | 54 | 5 | ~20% |
| commerce | 266 | 18 | 33 | 24 | 85 | 5 | ~25% |
| engagement | 220 | 22 | 14 | 38 | 64 | 3 | ~20% |
| admin | 97 | 19 | 16 | 11 | 25 | 3 | ~25% |
| gateway | 26 | 23 | 1 | proxy | 0 | 0 | ~45% |
| platform-lib | 330 | 60 | 2 | — | ~15 | 60 pkgs | ~55% |
| **Total** | **1,194** | **201** | **103** | **194** | **~241** | **32** | **~35%** |

**Already wired (all green):** platform-lib (outbox/saga/event/config/S3/SecretsManager/typed-AWS/cache/scheduling), identity (17 SQL repos, JWT, JWKS, consent, favorites, login-lockout), catalog (search/personalization/promo/promotions/stock), commerce (order/payment/wallet/delivery/cart/subscription/giftcard/grouporder/dunning/settlement + outbox/amounts/eta/matching/coupon/lifecycle, SQL repos), engagement (social/notification/growth/referral/survey/fraud/chat/loyalty/affiliate/live + intent/PII/realtime/trending/vector, SQL repos), admin (query/analytics/audit/fraud/experiment/support + export/churn/feature-flags/fraud-scoring/DLQ/dispute, SQL repos), gateway (JWT/config/proxy/rate-limit/cache/kill-switch).

---

## PHASE A — platform-lib (foundation, blocks all)

### A1. AWS typed clients (26 remaining; SQS/SNS/DynamoDB/Lambda ✅)
- [ ] IAM → `*iam.Client` (ListUsers/CreateUser/DeleteUser)
- [ ] KMS → `*kms.Client` (Encrypt/Decrypt/GenerateDataKey)
- [ ] Cognito → `*cognitoidentityprovider.Client` (SignUp/AdminGetUser/ForgotPassword)
- [ ] CloudFront → `*cloudfront.Client` (CreateInvalidation/GetDistribution)
- [ ] CloudTrail → `*cloudtrail.Client` (LookupEvents)
- [ ] GuardDuty → `*guardduty.Client` (ListDetectors/CreateDetector)
- [ ] SecurityHub → `*securityhub.Client` (BatchImportFindings)
- [ ] WAFv2 → `*wafv2.Client` (GetWebACL/UpdateWebACL)
- [ ] Athena → `*athena.Client` (StartQueryExecution/GetQueryResults)
- [ ] Glue → `*glue.Client` (GetDatabase/GetTable)
- [ ] Comprehend → `*comprehend.Client` (DetectSentiment/DetectEntities)
- [ ] Rekognition → `*rekognition.Client` (DetectLabels/DetectText)
- [ ] Translate → `*translate.Client` (TranslateText)
- [ ] StepFunctions → `*sfn.Client` (StartExecution/DescribeExecution)
- [ ] CloudFormation → `*cloudformation.Client` (DescribeStacks)
- [ ] ServiceCatalog → `*servicecatalog.Client` (ListLaunchPaths/ProvisionProduct)
- [ ] Config → `*configservice.Client` (DescribeConfigurationRecorders)
- [ ] AppAutoScaling → `*applicationautoscaling.Client` (DescribeScalableTargets)
- [ ] EC2 → `*ec2.Client` (DescribeInstances/DescribeVpcs)
- [ ] ECS → `*ecs.Client` (ListClusters/ListTasks)
- [ ] EKS → `*eks.Client` (ListClusters/DescribeCluster)
- [ ] ElastiCache → `*elasticache.Client` (DescribeCacheClusters)
- [ ] DAX → `*dax.Client` (DescribeClusters)
- [ ] RDS → `*rds.Client` (DescribeDBInstances)
- [ ] OpenSearchServerless → `*opensearchserverless.Client` (ListCollections)
- [ ] Firehose → `*firehose.Client` (PutRecord)
- [ ] Pipes → `*pipes.Client` (ListPipes)
- [ ] Route53 → `*route53.Client` (ListHostedZones/ChangeResourceRecordSets)
- [ ] XRay → `*xray.Client` (PutTraceSegments)
- [ ] Backup → `*backup.Client` (ListBackupPlans)
- [ ] CloudWatchLogs → `*cloudwatchlogs.Client` (PutLogEvents)
- [ ] CloudWatch → `*cloudwatch.Client` (PutMetricData)
- [ ] SSM → `*ssm.Client` (GetParameter/PutParameter)
- [ ] EventBridge → `*eventbridge.Client` (PutEvents)
- [ ] Kinesis → `*kinesis.Client` (PutRecord)
- [ ] DynamoDbTable → `*dynamodb.Client` (Query/DeleteItem)

### A2. Storage / Secrets / Cache / Scheduling / Datasource / Kafka / Notifier
- [ ] CloudFront invalidation, image resize
- [ ] Secret rotation refresher
- [ ] Redis cache invalidation (Scan), listener/subscriber
- [ ] Wire DistributedLock into Scheduler + Cron
- [ ] ShardRouter + live pool tuning
- [ ] Kafka exactly-once (transactional offsets, rebalance, lag logger)
- [ ] Real notifier senders (Twilio/Resilient)
- [ ] AuthorizationService/ResourceOwnershipPolicy wiring

---

## PHASE B — Identity

### Controllers
- ✅ JWKS, Consent set/has/withdraw, Favorites add/remove
- [ ] `CustomerController` consent list, favorites list
- [ ] `CustomerSelfController` GET/PUT profile, referral info, address CRUD, GDPR export/delete
- [ ] `CustomerAccountController` notif-prefs, membership/status, compliance/export
- [ ] `AdminUserInternalController` list/verify/activate/deactivate/erase
- [ ] `ComplianceController` consent list + signed export
- [ ] `TenantController` by-domain/verify-domain/features
- [ ] `AffiliateController` PUT code/stats/track
- [ ] `KeyRotationController` /status,/refresh
- [ ] `PlatformController` cities/tenants

### Services / Config
- [ ] `IdentityService.Register` full (users row + profile + event + referral init)
- [ ] `RefreshTokenService.revokeAccessEpoch` (Redis)
- [ ] `TotpService` admin path, `AffiliateService.getStats`
- [ ] `IdentityEventPublisher` (outbox), `RsaSigningKeys` load, `CustomUserDetailsService`, `DevAdminBootstrap`
- [ ] `SecurityConfig` (JWT chain), `JwtProperties`, `RsaKeyProperties`

---

## PHASE C — Catalog

### Controllers (19)
- [ ] AdminRestaurant(8), RestaurantOwner(8), InternalRestaurant, Tenant
- [ ] MenuCategory POST/PUT/DELETE, MenuCategoryCompat, MenuOps(16), MenuBulk, InternalMenu, MenuVersion preview
- [ ] Review menu-item/my, DynamicPricing /pricing, InventoryAlert /inventory/alerts, InventoryStockReservation
- [ ] ExperimentAdmin exposures, PromotionEvaluate, Feed(4), SurpriseMe, PublicBrowse(14), Recommendation collab/time-aware/feed-rank

### Services (49; PromotionEngine/StockReservation/OptimizedSearch/RecommendationQuery ✅)
- [ ] MenuCategory CRUD, MenuSearch, SearchSyncProjection
- [ ] RestaurantAdmin/Dashboard/Busy, Tenant, Location
- [ ] ExperimentAssignment, PromotionAdmin, PromoBannerAdmin
- [ ] MenuVersion snapshot/preview, Review.Moderate persist, RestaurantQuery preWarm, Trie Autocomplete

### Entities/Repos/Mappers/Events/Config
- [ ] Entities: Tenant, search projections; complete MenuItem/Review/Restaurant/PromoBanner
- [ ] Repos: CustomizationChoice/Option, Tenant, search
- [ ] Mappers/Events: RestaurantMapper, ImageUrlResolver, publishers, SearchSyncEventConsumer, ES
- [ ] Config/Security

---

## PHASE D — Commerce

### Controllers (29)
- [ ] Order: OrderController cancel/details/cursor, CustomerOrder, LegacyOrderCompat, OrderGrowth, OrderAdjunct/Assist/Ops, OrderStream SSE, Dispute, InternalOrder, InternalRecommendation, AdminOrderInternal, DeliveryTruthAlias, SocialSelfCompat
- [ ] Payment: PaymentController GET, WalletController balance/txns, InternalPayment, PaymentOperations, PaymentWebhook, DeliveryPayment
- [ ] Delivery: AdminZone, CityInternal, RiderSelf, RiderWallet, Serviceability, ServiceabilityCheck
- [ ] Cart/Coupon/GiftCard/GroupOrder/Subscription handlers (services done)

### Services (80; AmountResolver/Eta/RiderMatching/Coupon/Lifecycle/Outbox ✅)
- [ ] Order: Archive, Assist, CreateIdempotency, CreateJob, Invoice, Reorder, SagaCompensation, Timeline, ScheduledProcessor/Validator, Social, StuckOrderSweep, SubscriptionScheduler, PaymentSagaEventConsumer, SagaOutcome, AsyncOrderCreate
- [ ] Payment: AutoRefund, CodWallet, InternalPayment, RiderEarning, SettlementAutomation, Wallet(partial)
- [ ] Delivery: DeliveryOps, RiderOps, RiderLocationRetention, distance calculators

### Entities/Repos/Mappers/Events/Config
- [ ] 19 entities: Coupon, CouponUsage, GiftOrder, GroupOrderMember, OrderDeliveryProof, OrderEtaSnapshot, OrderInvoice, AgentCodWallet, CodWalletLedger, CommissionTier, RiderEarning, AgentActiveLoad, AgentShift, CityConfig, DeliveryZone, RiderDeliveryBatch, RiderDeliveryBatchOrder, RiderLocationUpdate, ZoneSurgeRule
- [ ] SQL for 2 stub repos; OrderMapper/CartMapper/PaymentMapper; Payment/DeliveryEventPublisher; saga/outbox; Kafka consumers; idempotency
- [ ] Config/Security + infra clients

---

## PHASE E — Engagement

### Controllers (8)
- [ ] Post DELETE/comments/nearby, OrderFromPost, ChatBot SSE, Fraud cases/stats, Growth loyalty/referral, LoyaltySelf, LiveStream SSE, Referral(13), FraudAlert, Survey ratings/trending, ChatWebSocket

### Services (61; IntentClassifier/PiiRedactor/OrderLiveRelay/TrendingDish/VectorStore ✅)
- [ ] AI tools (14): SupportBot, PgVectorStore, EmbeddingProvider/Simple, OrderLookup/Tracking/DevOrder*, Refund/DevRefund, SupportTicketTool(Impl)/Dev, KnowledgeIngestion, KnowledgeSourceProvider/Static, EvaluationHarness
- [ ] Social: LikeCounterManager, LikeSync, PostOrderConversion, OrderFromPostIdempotency
- [ ] Growth: LoyaltyReconciliation, ReferralTracking
- [ ] Realtime: RedisOrderLiveRelay, OrderLiveReplayStore/Redis, OrderLiveSseBridge, SseHeartbeatScheduler, OrderLiveEventConsumer
- [ ] Fraud: FraudScoringEngine, AttachmentValidator; Notification real senders; AttachmentService

### Entities/Repos/Events/Config
- [ ] Entities: PostOrderConversion, TrendingDish; complete SocialPost/DeliverySurvey/ReferralRecord
- [ ] SQL for 1 stub repo; conversion/trending/idempotency repos
- [ ] post/like events, feed segmentation/cache/Bloom, message events, consumers, HTTP clients
- [ ] Config/Security

---

## PHASE F — Admin

### Controllers (13; AnalyticsExport/Churn/FeatureFlag/FraudScoring/DLQ/Dispute services ✅)
- [ ] AdminController route, AdminGrowth, ExperimentAdmin exposures, FeatureFlag, ChurnAdmin, Compliance signed export, CustomerCompliance, AnalyticsExport CSV, AdminOps(12), AdminUserOps, AdminPromotion, AdminOperations, SupportTicket admin, DlqManagement

### Services (22; AnalyticsExport/Churn/FeatureFlag/FraudScoring/DLQ/Dispute ✅)
- [ ] Consent, DataExport, DataRetention, ExperimentAssignment, FraudAnalytics, ApiKey, TenantMetering, TenantBillingWebhook; complete AdminQuery/Audit/SupportTicket

### Entities/Repos/Events/Config
- [ ] 9 entities: ChurnScore, AnalyticsExportTask, ExperimentExposure, ApiKey, FeatureFlag, FraudReviewAction, DataExportRequest, ConsentRecord, Dispute; complete AuditEvent/RestaurantOrderStat/SupportTicket
- [ ] Repos for 9 entities; domain events, DLQ consumer wiring, AdminAwsService, DeploymentCoordinator, CQRS consumer, feature-flag Redis
- [ ] Config/Security (ADMIN gating) + infra clients

---

## PHASE G — Gateway

### Filters (8; rate-limit/cache/kill-switch/JWT/config ✅)
- [ ] EdgeAccountLockout Redis Lua
- [ ] EdgeFeatureFlags Redis hash + pub/sub + rollout
- [ ] SecureCookie (fasthttp limitation — handlers set attrs)
- [ ] EdgeSizeLimit response 413
- [ ] TransportHeaderHygiene response CORS dedupe
- [ ] EdgeRequestHedging register + race
- [ ] RequestValidation streaming + STRICT_DUPLICATE
- [ ] UpstreamUnavailable DNS/connect/timeout mapping
- [ ] ApiVersioning unknown→v1 + Deprecation/Sunset
- [ ] GatewayMtls TLS/x509
- [ ] Full route table (rewrites/retry/metrics/per-route kill-switch/SSE)
- [ ] Wire dead internal/redis/client.go + dual-pool SSE relay

---

## PHASE H — Cross-cutting

- [ ] Outbox/event publishing in identity/catalog/engagement/admin (commerce ✅)
- [ ] Mappers/DTOs (replace entity returns)
- [ ] JWT authz wired into catalog/commerce/engagement/admin routers
- [ ] Contract tests (Pact), load tests (k6 2× peak), observability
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

---

## File Count Summary (remaining)
| Phase | Controllers | Services | Entities | Est. Files |
|-------|------------|----------|----------|-----------|
| A platform-lib | — | ~40 (aws) + 10 | — | ~60 |
| B identity | 10 | 6 | 0 | ~30 |
| C catalog | 19 | 49 | 4 | ~120 |
| D commerce | 29 | 80 | 19 | ~180 |
| E engagement | 8 | 61 | 2 | ~140 |
| F admin | 13 | 22 | 9 | ~70 |
| G gateway | — | 8 filters | 0 | ~20 |
| H cross-cutting | — | — | — | ~30 |
| **Total** | **~79** | **~266** | **~34** | **~650** |
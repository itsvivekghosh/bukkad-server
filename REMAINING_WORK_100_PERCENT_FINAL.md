# Bhukkad Backend — Remaining Work to 100% Business Logic (Definitive, Phase-Divided)

> **Date:** 2026-11-26
> **Current state:** 70 Go packages green (0 failures). ~30–35% business-logic coverage.
> **Goal:** 100% behavioral parity with 1,194 Java files.
> **Convention:** Each item = Java source → Go target. `[ ]` = not done.

---

## PHASE A — platform-lib depth (blocks all services)

### A1. AWS typed clients (replace `Client interface{}` placeholders)
- [ ] `IamService` → real `*iam.Client` + `ListUsers/CreateUser/DeleteUser`
- [ ] `KmsService` → `*kms.Client` + `Encrypt/Decrypt/GenerateDataKey`
- [ ] `CognitoService` → `*cognito-identity-provider.Client` + `SignUp/AdminGetUser/ForgotPassword`
- [ ] `CloudFrontService` → `*cloudfront.Client` + `CreateInvalidation/GetDistribution`
- [ ] `CloudTrailService` → `*cloudtrail.Client` + `LookupEvents`
- [ ] `GuardDutyService` → `*guardduty.Client` + `ListDetectors/CreateDetector`
- [ ] `SecurityHubService` → `*securityhub.Client` + `BatchImportFindings`
- [ ] `WafV2Service` → `*wafv2.Client` + `GetWebACL/UpdateWebACL`
- [ ] `AthenaService` → `*athena.Client` + `StartQueryExecution/GetQueryResults`
- [ ] `GlueService` → `*glue.Client` + `GetDatabase/GetTable`
- [ ] `ComprehendService` → `*comprehend.Client` + `DetectSentiment/DetectEntities`
- [ ] `RekognitionService` → `*rekognition.Client` + `DetectLabels/DetectText`
- [ ] `TranslateService` → `*translate.Client` + `TranslateText`
- [ ] `StepFunctionsService` → `*sfn.Client` + `StartExecution/DescribeExecution`
- [ ] `CloudFormationService` → `*cloudformation.Client` + `DescribeStacks/DescribeStackResources`
- [ ] `ServiceCatalogService` → `*servicecatalog.Client` + `ListLaunchPaths/ProvisionProduct`
- [ ] `ConfigService` → `*configservice.Client` + `DescribeConfigurationRecorders`
- [ ] `ApplicationAutoScalingService` → `*applicationautoscaling.Client` + `DescribeScalableTargets`
- [ ] `Ec2Service` → `*ec2.Client` + `DescribeInstances/DescribeVpcs`
- [ ] `EcsService` → `*ecs.Client` + `ListClusters/ListTasks`
- [ ] `EksService` → `*eks.Client` + `ListClusters/DescribeCluster`
- [ ] `ElastiCacheService` → `*elasticache.Client` + `DescribeCacheClusters`
- [ ] `DaxCacheService` → `*dax.Client` + `DescribeClusters`
- [ ] `RdsService` → `*rds.Client` + `DescribeDBInstances`
- [ ] `OpenSearchServerlessService` → `*opensearchserverless.Client` + `ListCollections`
- [ ] `FirehoseService` → `*firehose.Client` + `PutRecord/DescribeDeliveryStream`
- [ ] `PipesService` → `*pipes.Client` + `ListPipes/DescribePipe`
- [ ] `Route53Service` → `*route53.Client` + `ListHostedZones/ChangeResourceRecordSets`
- [ ] `XRayService` → `*xray.Client` + `PutTraceSegments/GetTraceSummaries`
- [ ] `BackupService` → `*backup.Client` + `ListBackupPlans/StartBackupJob`
- [ ] `CloudWatchLogsService` → `*cloudwatchlogs.Client` + `CreateLogGroup/PutLogEvents`
- [ ] `CloudWatchAdvancedService` → `*cloudwatch.Client` + `PutMetricData/GetMetricStatistics`
- [ ] `SqsExtendedClientService` → `*sqs.Client` + `SendMessage/ReceiveMessage/DeleteMessage`
- [ ] `SsmService` → `*ssm.Client` + `GetParameter/PutParameter`
- [ ] `DynamoDbTableService` → `*dynamodb.Client` + `PutItem/GetItem/Query/DeleteItem`
- [ ] `EventBridgeService` → `*eventbridge.Client` + `PutEvents`
- [ ] `KinesisService` → `*kinesis.Client` + `PutRecord/GetShardIterator`
- [ ] `LambdaService` → `*lambda.Client` + `Invoke/ListFunctions`
- [ ] `SecretsManager` backend in `secrets` (currently Env/File only)
- [ ] `S3` storage backend in `storage` (currently Local/Memory/CloudFront)
- [ ] `CloudFrontSignedUrlProvider` (done) + `Invalidation` (above)

### A2. Cache invalidation aspects
- [ ] `CacheInvalidationListenerStarter.Start` (currently stub)
- [ ] `InvalidatePattern` for RedisCache (needs Scan-capable client)
- [ ] `CacheInvalidationSubscriber` (Redis pub/sub)

### A3. Scheduling distributed lock
- [ ] Wire `DistributedLock` (done) into `Scheduler.executeTasks` (skip if lock not acquired)
- [ ] Honor `Cron` expressions (currently interval-only)

### A4. Datasource read/write routing
- [ ] `ReadReplicaRoutingDataSource.GetClient` honor `UseReadReplica` context (verify wired)
- [ ] `ShardRouter` (shard by tenant)
- [ ] Live pool tuning (`DynamicHikariPoolConfig`)

### A5. Kafka exactly-once
- [ ] Transactional offsets (sarama `Idempotent` + `Transactions`)
- [ ] Rebalance lifecycle hooks
- [ ] `KafkaLagLogger`

### A6. Notifier/Webhook real senders
- [ ] `TwilioSmsSender`, `ResilientNotificationChannel` (currently no-op)

---

## PHASE B — Identity (finish to 100%)

### B1. Controllers (add/complete)
- [ ] `CustomerController` — favorites add/remove/list, consent record/withdraw (Java `CustomerController.java:37-74`)
- [ ] `CustomerSelfController` — GET/PUT profile, referral info, self favorites, address CRUD, GDPR export/delete (`:72-216`)
- [ ] `CustomerAccountController` — notification-prefs, membership/status, compliance/export, data-export (`:71-221`)
- [ ] `AdminUserInternalController` — list/verify/activate/deactivate/erase (`:37-134`)
- [ ] `ComplianceController` — consent list/set/withdraw/satisfied + export (`:53-114`) [set/has/withdraw done; list/export pending]
- [ ] `TenantController` — by-domain, verify-domain, features GET/PUT (`:66-99`)
- [ ] `AffiliateController` — PUT code, stats, track-signup (`:47-70`)
- [ ] `JwksController` — real keys (done) + rotation
- [ ] `KeyRotationController` — `/status`, `/refresh` (currently static)
- [ ] `PlatformController` — cities, tenants/{domain}

### B2. Services
- [ ] `IdentityService.Register` — create `users` row + owner/agent profile + publish event + `referralService.initializeNewCustomer`
- [ ] `RefreshTokenService.revokeAccessEpoch` — Redis JWT epoch (currently no-op)
- [ ] `TotpService` admin secret path
- [ ] `AffiliateService.getStats`
- [ ] `IdentityEventPublisher.enqueue` — outbox (currently no-op)
- [ ] `RsaSigningKeys` load from config
- [ ] `CustomUserDetailsService.LoadUserByUsername`
- [ ] `DevAdminBootstrap`

### B3. Repos (SQL done 17/17) — complete methods
- [ ] `RefreshTokenRepository` cleanup of expired
- [ ] `ApiKeyRepository` scopes validation

### B4. Config/Security
- [ ] `SecurityConfig` (JWT filter chain) + `JwtProperties` + `RsaKeyProperties`

---

## PHASE C — Catalog (finish to 100%)

### C1. Controllers (19 remaining)
- [ ] `AdminRestaurantController` (8 eps) — create/update/deactivate/list/metrics
- [ ] `RestaurantOwnerController` (8 eps) — claim/menu/metrics
- [ ] `InternalRestaurantController` — internal lookup
- [ ] `TenantController` — tenant CRUD
- [ ] `MenuCategoryController` — POST/PUT/DELETE
- [ ] `MenuCategoryCompatController` — pricing rules, happy-hour
- [ ] `MenuOpsController` (16 eps) — bulk ops, availability
- [ ] `MenuBulkController` — bulk create/update
- [ ] `InternalMenuController` — internal menu lookup
- [ ] `MenuVersionController` — `/{id}/preview`
- [ ] `ReviewController` — menu-item reviews, my-reviews, restaurant alias
- [ ] `DynamicPricingController` — `/pricing` + happy-hour
- [ ] `InventoryAlertController` — `/inventory/alerts`
- [ ] `InventoryStockReservationController` — enabled/reserve/sync/release
- [ ] `ExperimentAdminController` — `/admin/experiments/{key}/exposures`
- [ ] `PromotionEvaluateController` — core engine endpoint
- [ ] `FeedController` — `/feed`, `/home/feed`, `/mobile/feed`, `/feed/banners`
- [ ] `SurpriseMeController`
- [ ] `PublicBrowseController` (14 eps)
- [ ] `RecommendationController` — reorder (done)/collab/time-aware/feed-rank

### C2. Services (49 remaining; PromotionEngine/StockReservation/OptimizedSearch/RecommendationQuery done)
- [ ] `MenuCategoryService` — create/get/update/delete
- [ ] `MenuSearchService` — menu-level search
- [ ] `SearchSyncProjectionService` — ES projection sync
- [ ] `RestaurantAdminService` — admin CRUD
- [ ] `RestaurantDashboardService` — metrics
- [ ] `RestaurantBusyService` — busy-mode
- [ ] `TenantService` — tenant CRUD
- [ ] `LocationService` — geo
- [ ] `ExperimentAssignmentService` — bucketing/variant/exposure
- [ ] `PromotionAdminService` — campaign CRUD
- [ ] `PromoBannerAdminService` — banner CRUD
- [ ] `MenuVersionService` — snapshot/preview/latest (partial)
- [ ] `ReviewService.Moderate` — persist (no-op)
- [ ] `RestaurantQueryService` — menuSnapshot/preWarm
- [ ] `AutocompleteService` — Trie (naive prefix now)

### C3. Entities (4 + search)
- [ ] `Tenant`, `MenuItemSearchEntity`, `RestaurantSearchEntity`, `RestaurantDocument`
- [ ] Complete `MenuItem`/`Review`/`Restaurant`/`PromoBanner` fields

### C4. Repos
- [ ] `CustomizationChoiceRepository`, `CustomizationOptionRepository`, `TenantRepository`, `RestaurantSearchRepository`, `MenuItemSearchRepository`
- [ ] Complete partial methods (stock atomic, active filters, counts)

### C5. Mappers/Events
- [ ] `RestaurantMapper`, `ImageUrlResolver`, `RestaurantEventPublisher`, `MenuEventsPublisher`, `SearchSyncEventConsumer`, ES clients

### C6. Config/Security
- [ ] `SecurityConfig`, `ExperimentProperties`, `StockReservationProperties`, search/personalization configs

---

## PHASE D — Commerce (finish to 100%)

### D1. Controllers (29 remaining)
- [ ] Order: `OrderController` cancel/details/cursor, `CustomerOrderController`, `LegacyOrderCompatController`, `OrderGrowthController`, `OrderAdjunctController`, `OrderAssistController`, `OrderOpsController`, `OrderStreamController` (SSE), `DisputeController`, `InternalOrderController`, `InternalRecommendationController`, `AdminOrderInternalController`, `DeliveryTruthAliasController`, `SocialSelfCompatController`
- [ ] Payment: `PaymentController` GET, `WalletController` balance/txns, `InternalPaymentController`, `PaymentOperationsController`, `PaymentWebhookController`, `DeliveryPaymentController`
- [ ] Delivery: `AdminZoneController`, `CityInternalController`, `RiderSelfController`, `RiderWalletController`, `ServiceabilityController`, `ServiceabilityCheckController`
- [ ] Cart/Coupon/GiftCard/GroupOrder/Subscription controllers (services done, handlers partial)

### D2. Services (80 remaining; AmountResolver/Eta/RiderMatching/Coupon/Lifecycle/Outbox done)
- [ ] Order: `OrderArchiveService`, `OrderAssistService`, `OrderCreateIdempotencyService`, `OrderCreateJobService`, `OrderInvoiceService`, `OrderReorderService`, `OrderSagaCompensationService` (partial), `OrderTimelineService`, `ScheduledOrderProcessor`, `ScheduledOrderValidator`, `SocialOrderService`, `StuckOrderSweep`, `SubscriptionScheduler`, `PaymentSagaEventConsumer`, `SagaOutcome`, `AsyncOrderCreateService`
- [ ] Payment: `AutoRefundService`, `CodWalletService`, `InternalPaymentService`, `OrderAmountResolver` (done), `RiderEarningService`, `SettlementAutomationService`, `WalletService` (partial)
- [ ] Delivery: `DeliveryOpsService`, `RiderOpsService`, `RiderLocationRetentionService`, distance calculators

### D3. Entities (19 missing)
- [ ] `Coupon`, `CouponUsage`, `GiftOrder`, `GroupOrderMember`, `OrderDeliveryProof`, `OrderEtaSnapshot`, `OrderInvoice`, `AgentCodWallet`, `CodWalletLedger`, `CommissionTier`, `RiderEarning`, `AgentActiveLoad`, `AgentShift`, `CityConfig`, `DeliveryZone`, `RiderDeliveryBatch`, `RiderDeliveryBatchOrder`, `RiderLocationUpdate`, `ZoneSurgeRule`

### D4. Repos (2 stub files) + Mappers/Events/Saga
- [ ] SQL for `OrderItemRepository` (done) + remaining stubs
- [ ] `OrderMapper`, `CartMapper`, `PaymentMapper`, `PaymentEventPublisher`, `DeliveryEventPublisher`, saga/outbox wiring, Kafka consumers, idempotency

### D5. Config/Security
- [ ] `PlatformConfig` (outbox/saga), `GatewayConfig`, delivery configs, infra clients, `SecurityConfig`

---

## PHASE E — Engagement (finish to 100%)

### E1. Controllers (8 remaining)
- [ ] `PostController` DELETE/comments/nearby, `OrderFromPostController`, `ChatBotController` (SSE), `FraudController` cases/stats, `GrowthController` loyalty/referral, `LoyaltySelfController`, `LiveStreamController` (SSE), `ReferralController` (13), `FraudAlertController`, `SurveyController` ratings/trending, `ChatWebSocketController`

### E2. Services (61 remaining; IntentClassifier/PiiRedactor/OrderLiveRelay/TrendingDish done)
- [ ] AI tools (14 more): `SupportBotService`, `VectorStore`/`InMemoryVectorStore`/`PgVectorStore`, `EmbeddingProvider`/`SimpleEmbeddingProvider`, `OrderLookupTool`/`OrderTrackingTool`/`DevOrder*`, `RefundTool`/`DevRefundTool`, `SupportTicketTool(Impl)`/`DevSupportTicketTool`, `KnowledgeIngestionService`, `KnowledgeSourceProvider`/`StaticKnowledgeSourceProvider`, `EvaluationHarness`
- [ ] Social: `LikeCounterManager`, `LikeSyncService`, `PostOrderConversionService`, `OrderFromPostIdempotencyService`
- [ ] Growth: `LoyaltyReconciliationService`, `ReferralTrackingService`
- [ ] Realtime: `RedisOrderLiveRelay`, `OrderLiveReplayStore`/`Redis`, `OrderLiveSseBridge`, `SseHeartbeatScheduler`, `OrderLiveEventConsumer`
- [ ] Fraud: `FraudScoringEngine`, `AttachmentValidator`
- [ ] Notification: real senders (Twilio/Resilient + CB/retry)
- [ ] SupportChat: `AttachmentService`

### E3. Entities (2 + complete)
- [ ] `PostOrderConversion`, `TrendingDish`; complete `SocialPost`/`DeliverySurvey`/`ReferralRecord`

### E4. Repos (1 stub file) + Events/Feed/Cache
- [ ] SQL for remaining stub; `PostOrderConversionRepository`, `TrendingDishRepository`, `LoyaltyCreditIdempotencyRepository`
- [ ] post/like events, feed segmentation/cache/Bloom, message events, notification consumer, trending consumer, HTTP clients

### E5. Config/Security
- [ ] `SecurityConfig` + domain configs (notification/growth/referral/realtime/fraud/chat/social/survey)

---

## PHASE F — Admin (finish to 100%)

### F1. Controllers (13 remaining; AnalyticsExport/Churn/FeatureFlag/FraudScoring/DLQ services done, handlers partial)
- [ ] `AdminController` (route), `AdminGrowthController`, `ExperimentAdminController` (exposures), `FeatureFlagController`, `ChurnAdminController`, `ComplianceController` (signed export), `CustomerComplianceController`, `AnalyticsExportController` (CSV), `AdminOpsController` (12), `AdminUserOpsController`, `AdminPromotionController`, `AdminOperationsController`, `SupportTicketController` (admin), `DisputeController`, `DlqManagementController`

### F2. Services (22 remaining; AnalyticsExport/Churn/FeatureFlag/FraudScoring/DLQ done)
- [ ] `ConsentService`, `DataExportService`, `DataRetentionService`, `ExperimentAssignmentService` (bucketing/exposure), `FraudAnalyticsService`, `ApiKeyService`, `TenantMeteringService`, `DisputeResolutionServiceImpl`, `TenantBillingWebhookHandler`; complete `AdminQueryService`/`AuditService`/`SupportTicketServiceImpl`

### F3. Entities (9 missing)
- [ ] `ChurnScore`, `AnalyticsExportTask`, `ExperimentExposure`, `ApiKey`, `FeatureFlag`, `FraudReviewAction`, `DataExportRequest`, `ConsentRecord`, `Dispute`; complete `AuditEvent`/`RestaurantOrderStat`/`SupportTicket`

### F4. Repos + Events/Kafka-DLQ/AWS/DB
- [ ] Repos for the 9 entities; domain events, DLQ consumer (service done), `AdminAwsService`, `DeploymentCoordinator`, CQRS consumer, feature-flag Redis

### F5. Config/Security
- [ ] `SecurityConfig` (ADMIN gating), `SupportSecurityConfig`, infra clients (OrderServiceClient, WalletCreditClient)

---

## PHASE G — Gateway (finish to 100%)

### G1. Filters (8 remaining; rate-limit/cache/kill-switch/JWT/config done)
- [ ] `EdgeAccountLockoutFilter` — Redis Lua counter/lock
- [ ] `EdgeFeatureFlags` — Redis hash + pub/sub + TTL + rollout
- [ ] `SecureCookieFilter` — rewrite Set-Cookie
- [ ] `EdgeSizeLimitFilter` — response-side 413
- [ ] `TransportHeaderHygieneFilter` — response-side CORS dedupe
- [ ] `EdgeRequestHedgingFilter` — register + race/commit
- [ ] `RequestValidationFilter` — streaming parser + STRICT_DUPLICATE_DETECTION
- [ ] `UpstreamUnavailableHandler` — DNS/connect/timeout mapping
- [ ] `ApiVersioningFilter` — unknown-version → v1 + Deprecation/Sunset
- [ ] `GatewayMtlsConfig` — TLS/x509
- [ ] Full route table with rewrites/retry/metrics/per-route kill-switch/SSE
- [ ] Wire `internal/redis/client.go` (dead) + dual-pool SSE relay

---

## PHASE H — Cross-cutting (per service)

- [ ] **Outbox/event publishing** in all services (commerce done; identity/catalog/engagement/admin pending)
- [ ] **Mappers/DTOs** (replace entity returns)
- [ ] **JWT authz** wired into catalog/commerce/engagement/admin routers (middleware exists)
- [ ] **Config loader** (done all 5 services)
- [ ] **Contract tests (Pact)**, **load tests (k6 2× peak)**, **observability (metrics/traces/alerts)**

---

## Execution Order (respect dependencies)

```
A (platform-lib) → B (identity) → C (catalog) → D (commerce) → E (engagement) → F (admin) → G (gateway) → H (cross-cutting)
```

## Exit Criteria per Phase
1. `go build/test/vet` green.
2. Every Java controller routed.
3. Every domain service wired (no dead code).
4. Zero stub repos in request path.
5. JWT authz + config loader active.

## Definition of Done (100%)
- [ ] All 1,194 Java main files have a Go behavioral equivalent.
- [ ] Zero dead/unwired code; zero stub repos.
- [ ] Outbox/event/saga/messaging functional and consumed.
- [ ] Config externalized + JWT authz on every route.
- [ ] Contract + load tests pass; Java decommissioned after cutover.
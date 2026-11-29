# Bhukkad Backend - 100% Migration Completion Plan
## Complete Migration Checklist: Java → Go Fiber (All Services)

**Status as of 2026-11-28**: 68/72 packages passing (4 failing in admin service)
**Target**: 100% business logic coverage across all 7 services
**Target**: All 72 packages passing, 0 failures, 100% business logic coverage

---

## EXECUTIVE SUMMARY

### Current State (2026-11-28)
| Service | Build | Tests | Coverage | Status |
|---------|--------|-------|----------|--------|
| platform-lib | ✅ | 45/45 ✅ | 100% | ✅ Done |
| identity | ✅ | 8/8 pass | 60% | In Progress |
| catalog | ✅ | 2/2 pass | 85% | In Progress |
| commerce | ✅ | 2/2 pass | 75% | In Progress |
| engagement | ✅ | 4/4 pass | 60% | In Progress |
| admin | ❌ **BROKEN** | 1/6 pass | 30% | **BLOCKED** |
| gateway | ⚠️ | 5/5 pass | 50% | Partial |

**Overall**: 68/72 packages passing (4 failing in admin)
**Target**: 100% business logic coverage across all 7 services

---

## PHASE 1: CRITICAL FIXES (Week 1-2) - UNBLOCK ALL SERVICES

### 🔴 CRITICAL: Admin Service - BLOCKER
**Status**: BROKEN - 4/6 tests failing, build failing
**Root Cause**: Missing `go.sum` entries, duplicate service files, broken outbox wiring

#### 1.1 Fix Admin Service Build (BLOCKER)
- [ ] Fix `go.mod` - correct module path and replace directive
- [ ] Run `go mod tidy` to fix `go.sum` entries
- [ ] Fix duplicate service files (experiment_assignment.go, consent.go, fraud_analytics.go, etc.)
- [ ] Wire outbox publisher in AuditService
- [ ] Fix ExperimentAssignmentService.Assign signature mismatch
- [ ] Remove duplicate service files (consent.go, fraud_analytics.go, etc.)
- [ ] Run `go mod tidy` and verify build passes

**Files to fix**:
- `services/admin/internal/service/service.go` - Fix AuditService outbox wiring
- `services/admin/internal/service/experiment_assignment.go` - Fix Assign method signature
- `services/admin/internal/service/consent_metering.go` - Remove duplicates
- `services/admin/internal/service/experiment_assignment.go` - Fix Assign signature
- [ ] Remove duplicate files: consent.go, fraud_analytics.go, tenant_metering.go, data_export.go, experiment_assignment.go (keep only canonical versions)

### ✅ 1.1 Identity Service - Complete Remaining Controllers
**Status**: 55% done (7/12 controllers)
**Remaining controllers to implement:**
- [ ] `CustomerSelfController` - GET/PUT `/api/v1/customers/me` (profile, favorites, addresses)
- [ ] `CustomerAccountController` - account management endpoints
- [ ] `AdminUserInternalController` - admin user management
- [ ] `ComplianceController` - consent audit, data retention, GDPR
- [ ] `TenantController` - tenant management
- [ ] `AffiliateController` - referral codes, tracking
- [ ] `KeyRotationController` - key rotation status
- [ ] `PlatformController` - platform health, cities
- [ ] `AffiliateController` - referral code management

### Identity Services to Complete
- [ ] `IdentityService.Register` - full flow with user row, profile, referral, event
- [ ] `RefreshTokenService.revokeAccessEpoch` (Redis)
- [ ] `TotpService` admin path
- [ ] `AffiliateService.getStats`
- [ ] `IdentityEventPublisher` (outbox integration)
- [ ] `RsaSigningKeys` load, `CustomUserDetailsService`, `DevAdminBootstrap`
- [ ] `SecurityConfig` (JWT filter chain), `JwtProperties`, `RsaKeyProperties`

### 1.2 Catalog Service (85% → 100%)

#### Controllers Remaining (19/25 done)
- [ ] `AdminRestaurantController` (8 endpoints)
- [ ] `AutocompleteController` (2 endpoints)
- [ ] `CuisineController` (3 endpoints)
- [ ] `DynamicPricingController` (5)
- [ ] `ExperimentAdminController` (4)
- [ ] `FeedController` (2)
- [ ] `InternalMenuController` (3)
- [ ] `InternalRestaurantController` (4)
- [ ] `InventoryAlertController` (4)
- [ ] `InventoryStockReservationController` (3)
- [ ] `MenuBulkController` (5)
- [ ] `MenuCategoryCompatController` (2)
- [ ] `MenuCategoryController` (4)
- [ ] `MenuOpsController` (16)
- [ ] `MenuVersionController` (5)
- [ ] `PromotionEvaluateController` (3)
- [ ] `PublicBrowseController` (14)
- [ ] `RestaurantController` (8)
- [ ] `RestaurantOwnerController` (6)
- [ ] `ReviewController` (5)
- [ ] `SearchController` (4)
- [ ] `SurpriseMeController` (2)
- [ ] `TenantController` (3)
- [ ] `RecommendationController` (3)

#### Services (49 total, ~8 done)
- ✅ `CuisineService`, `MenuCategoryService`, `ReviewService`
- [ ] `AutocompleteService`, `CuisineService`, `DynamicPricingService`
- [ ] `ExperimentAssignmentService`, `InventoryAlertService`, `InventoryStockReservationService`
- [ ] `MenuCategoryService`, `MenuSearchService`, `MenuVersionService`
- [ ] `PromoBannerAdminService`, `PromoBannerService`, `PromotionAdminService`
- [ ] `PromotionCampaignService`, `PromotionEngineService`
- [ ] `RestaurantAdminService`, `RestaurantBusyService`, `RestaurantDashboardService`
- [ ] `RestaurantQueryService`, `ReviewService`, `StockReservationService`
- [ ] `TenantService`, `LocationService`
- [ ] Search: `OptimizedSearchService`, `SearchService`, `SearchSyncProjectionService`
- [ ] Personalization: `RecommendationQueryService`, `RecommendationService`

#### Entities (19) - DONE ✅
`CampaignUsage`, `Cuisine`, `CustomizationChoice`, `CustomizationOption`, `DynamicPricingRule`,
`ExperimentExposure`, `InventoryAlert`, `MenuCategory`, `MenuItem`, `MenuItemRating`,
`MenuVersion`, `PromoBanner`, `PromotionCampaign`, `Restaurant`, `Review`, `Tenant`,
`MenuItemSearchEntity`, `RestaurantDocument`, `RestaurantSearchEntity`

#### Repos (partial - many stubs)
- [ ] `CustomizationChoiceRepository`, `CustomizationOptionRepository`, `TenantRepository`
- [ ] `RestaurantSearchRepository`, `MenuItemSearchRepository`
- [ ] Complete partial methods: stock atomic, active filters, counts

### Mappers/Events/Config
- [ ] Mappers: `ImageUrlResolver`, `RestaurantMapper`
- [ ] Events: `MenuEventsPublisher`, `RestaurantEventPublisher`
- [ ] Search: `SearchSyncEventConsumer`, Elasticsearch clients
- [ ] Config: `ExperimentProperties`, `PlatformConfig`, `SecurityConfig`, `StockReservationProperties`
- [ ] Personalization: `PersonalizationConfig`, `RecommendationProperties`
- [ ] Search: `ElasticsearchConfig`, `SearchFuzzyConfig`, `SearchFuzzyProperties`, `SearchSchedulingConfig`, `SearchSyncProperties`

### 1.3 Commerce Service (75% → 100%)

#### Controllers (29 total, ~12 done)
**Missing controllers (17 remaining):**
- [ ] `OrderController` - cancel/details/cursor
- [ ] `CustomerOrderController` (full CRUD)
- [ ] `LegacyOrderCompatController` (async/jobs/cursor/track/scheduled/batch/export/stats)
- [ ] `OrderGrowthController` (timeline)
- [ ] `CartController`, `CouponController`, `GiftCardController`, `GroupOrderController`
- [ ] `SubscriptionController`, `DisputeController`
- [ ] `InternalOrderController`, `InternalRecommendationController`, `LegacyCartCompatController`, `LegacyOrderCompatController`
- [ ] `OrderAdjunctController`, `OrderAssistController`, `OrderController` (full), `OrderGrowthController` (timeline), `OrderOpsController`, `OrderStreamController` (SSE)
- [ ] `SocialSelfCompatController`, `SubscriptionController`
- [ ] `DeliveryPaymentController`, `InternalPaymentController`, `PaymentController`, `PaymentOperationsController`, `PaymentWebhookController`, `WalletController`
- [ ] `AdminZoneController`, `CityInternalController`, `DeliveryController`, `RiderSelfController`, `RiderWalletController`, `ServiceabilityCheckController`, `ServiceabilityController`

#### Services (80 total, ~18 done)
**Missing critical services:**
- [ ] `CartRecoveryService`, `AsyncOrderCreateService`, `CartService`, `CouponService`
- [ ] `GroupOrderService`, `OrderApiAdapter`, `OrderArchiveService`, `OrderAssistService`
- [ ] `OrderCreateIdempotencyService`, `OrderCreateJobService`, `OrderCreationService`
- [ ] `OrderEtaService`, `OrderEventPublisher`, `OrderInvoiceService`
- [ ] `OrderLifecycleService`, `OrderQueryService`, `OrderReorderService`
- [ ] `OrderSagaCompensationService`, `OrderService`, `OrderStatusService`
- [ ] `OrderTimelineService`, `PaymentSagaEventConsumer`, `SagaOutcome`
- [ ] `ScheduledOrderProcessor`, `ScheduledOrderValidator`, `SocialOrderService`
- [ ] `StuckOrderSweep`, `SubscriptionScheduler`, `SubscriptionService`
- [ ] `AutoRefundService`, `CodWalletService`, `CommissionTierService`
- [ ] `DunningService`, `InternalPaymentService`, `OrderAmountResolver`
- [ ] `PaymentService`, `RiderEarningService`, `SettlementAutomationService`
- [ ] `SettlementService`, `WalletService`, `WebhookService`
- [ ] `DeliveryOpsService`, `DeliveryService`, `EtaService`
- [ ] `RiderLocationRetentionService`, `RiderOpsService`, `RiderProximityMatcher`

#### Entities (39 total, 19 done, 19 remaining)
**Missing entities:**
`Coupon`, `CouponUsage`, `GiftCard`, `GiftOrder`, `GroupOrder`, `GroupOrderMember`,
`OrderDeliveryProof`, `OrderEtaSnapshot`, `OrderInvoice`, `OrderItem`,
`OrderTimelineEvent`, `Subscription`, `SubscriptionDelivery`, `SubscriptionPlan`,
`AgentCodWallet`, `CodWalletLedger`, `CommissionTier`, `DunningRun`, `Payment`,
`RestaurantSettlement`, `RiderEarning`, `SettlementRun`, `WalletBalance`, `WalletTransaction`,
`AgentActiveLoad`, `AgentShift`, `CityConfig`, `DeliveryAgent`, `DeliveryAssignment`,
`DeliveryZone`, `RiderDeliveryBatch`, `RiderDeliveryBatchOrder`, `RiderLocationUpdate`, `ZoneSurgeRule`

### Repositories (many stubs)
- [ ] SQL implementations for all repositories
- [ ] Mappers: `CartMapper`, `OrderMapper`, `PaymentMapper`
- [ ] Event Publishers: `PaymentEventPublisher`, `DeliveryEventPublisher`
- [ ] Saga: `OrderSagaOrchestrator`, `OrderSagaCompensationHandler`
- [ ] Kafka consumers, idempotency, outbox

### Config/Infra
- [ ] `OrderSagaProperties`, `ScheduledOrderProperties`, `SubscriptionProperties`
- [ ] Payment: `GatewayConfig`, `OrphanedPaymentCleanupScheduler`, `RazorpayWebhookPreflight`, `SettlementAutomationProperties`, `SettlementAutomationScheduler`
- [ ] Delivery: `DeliveryEtaConfig`, `DeliveryEtaProperties`, `DeliveryMatchingProperties`, `DeliveryProofProperties`, `DeliveryTruthProperties`, `GeoMatchingProperties`
- [ ] AuthZ: `OrderOwnershipPolicy`
- [ ] Infra clients: `ChargeRequest/Response`, `MenuItemDto/MenuSnapshot`, `PaymentServiceClient`, `RefundResponse`, `RestaurantClient/Response`, `StockReservationLine`, `SupportTicketDisputeClient`
- [ ] Messaging: `OrderLive*` SSE/Redis, `NotificationEventConsumer`

---

## PHASE 3: ENGAGEMENT SERVICE (60% → 100%)

### Controllers (8/16 done)
**Missing:**
- [ ] `PostController` (DELETE, posts-by-restaurant, comments add/list)
- [ ] `ChatBotController` (SSE)
- [ ] `FraudController` (cases/stats/config/review/health)
- [ ] `GrowthController` (loyalty, campaigns)
- [ ] `LoyaltySelfController` (self endpoints)
- [ ] `NotificationController` (dispatch)
- [ ] `LiveStreamController` (SSE kitchen/rider/order, broadcasts, stats)
- [ ] `ReferralController` (13 endpoints - affiliate signup/validate/rewards/CRUD/stats)
- [ ] `OrderFromPostController` (POST)
- [ ] `PostController` (feed, create, like, share, delete)
- [ ] `FraudAlertController`, `SupportChatController`, `ChatWebSocketController`, `SurveyController`

### Services (61 total, ~20 done)
**Critical missing:**
- [ ] `ChatBotController` (SSE streaming)
- [ ] `FraudController` (cases/stats/config/review/health)
- [ ] `GrowthController` (campaigns, loyalty, referral tracking)
- [ ] `LoyaltySelfController` (self endpoints)
- [ ] `NotificationController` (`/test` dispatch)
- [ ] `LiveStreamController` (SSE kitchen/rider/order, broadcasts, stats)
- [ ] `ReferralController` (13 endpoints)
- [ ] `OrderFromPostController` (POST)
- [ ] `PostController` (feed, CRUD, likes, comments)
- [ ] `FraudAlertController`, `SupportChatController`, `ChatWebSocketController`, `SurveyController`
- [ ] AI Tools (14 services): `SupportBotService`, `IntentClassifier`, `VectorStore`, `OrderLookupTool`, `RefundTool`, `SupportTicketTool`, `EmbeddingProvider`, `KnowledgeSource`, `OrderLookupTool`, `OrderTrackingTool`, `RefundTool`, `SupportTicketTool`, `SimpleEmbeddingProvider`, `StaticKnowledgeSource`, `SupportBotService`, `SupportTicketTool`, `VectorStore`, `VectorStoreConfig`, `PiiRedactor`, `EvaluationHarness`, `InMemoryVectorStore`, `KeywordIntentClassifier`, `KnowledgeIngestionService`, `KnowledgeSourceProvider`, `OrderLookupTool`, `OrderTrackingTool`, `PgVectorStore`, `PiiRedactor`, `RefundTool`, `SimpleEmbeddingProvider`, `StaticKnowledgeSourceProvider`, `SupportBotService`, `SupportTicketTool`, `SupportTicketToolImpl`, `VectorStore`, `VectorStoreConfig`

### Entities (36 total, 2 missing)
- [ ] `PostOrderConversion`, `TrendingDish`

### Repos/Events/Feed/Cache/AI Clients
- [ ] 20 SQL repos, events, feed/cache, AI clients (OpenAI, embeddings, vector stores)

---

## PHASE 5: ADMIN SERVICE (30% → 100%)

### Controllers (16 total, 3 done)
**Missing:**
- `AdminController` (route), `AdminGrowthController`, `ExperimentAdminController` (exposures)
- `FeatureFlagController`, `ChurnAdminController`, `ComplianceController`
- `CustomerComplianceController`, `ExperimentAdminController`
- `FeatureFlagController`, `FraudScoringController`, `DlqManagementController`
- `DisputeController`, `SupportTicketController`

### Services (15 total, 3 done)
- [ ] `AnalyticsExportService`, `ChurnService`, `ConsentService`
- [ ] `DataExportService`, `DataRetentionService`
- [ ] `ExperimentAssignmentService`, `FeatureFlagService`
- [ ] `FraudAnalyticsService`, `FraudRiskScoringService`
- [ ] `ApiKeyService`, `TenantMeteringService`, `TenantBillingWebhookHandler`
- [ ] `DisputeResolutionServiceImpl`, `SupportTicketServiceImpl`

### Entities (14 total, 9 done)
**Missing:** `ChurnScore`, `AnalyticsExportTask`, `ExperimentExposure`, `ApiKey`, `FeatureFlag`, `FraudReviewAction`, `DataExportRequest`, `ConsentRecord`, `Dispute`, `SupportTicket`, `RestaurantOrderStat`

### Repos/Events/Config
- [ ] Repos for 9 missing entities
- [ ] Events: `Audited`, `FraudBlockedException`, `FraudEventTypes`, `FraudRiskAssessment`
- [ ] Mapper: `DeadLetterEventResponseMapper`
- [ ] Kafka DLQ: `DlqConsumerConfig`, `DlqConsumerService`, `DlqManagementController`, `DlqReprocessService`, `KafkaDlqCondition`
- [ ] AWS: `AdminAwsService`
- [ ] DB: `DeploymentCoordinator`, `MigrationCallbacks`

---

## PHASE 6: GATEWAY SERVICE (50% → 100%)

### Filters (16 total, 6 done)
**Missing 10 filters:**
- [ ] `ApiVersioningFilter`, `AuthorizationFilter`, `EdgeAccountLockoutFilter`
- [ ] `EdgeApiErrors`, `EdgeRateLimitFilter`, `EdgeRequestHedgingFilter`
- [ ] `EdgeSizeLimitFilter`, `RequestValidationFilter`, `SecureCookieFilter`
- [ ] `TransportHeaderHygieneFilter`, `UntrustedHeaderSanitizer`
- [ ] `UpstreamUnavailableHandler`
- [ ] `EdgeCacheFilter`, `EdgeFeatureFlags`, `EdgeKillSwitchFilter`
- [ ] `ConsistentHashSseFilter`, `FallbackController`

### Config (16 classes, 3 done)
- [ ] `GatewayApplication`, `GatewayConfig`, `GatewayAuthorizationConfig`
- [ ] `GatewayCorsConfig`, `GatewayMtlsConfig`, `GatewayRedisClientConfig`
- [ ] `GatewayRedisPoolProperties`, `GatewaySecurityHeadersConfig`, `GatewayValidationProperties`
- [ ] `RequestValidationFilter`, `SecureCookieFilter`, `TransportHeaderHygieneFilter`
- [ ] `UntrustedHeaderSanitizer`, `UpstreamUnavailableHandler`
- [ ] `EdgeCacheFilter`, `EdgeFeatureFlags`, `EdgeKillSwitchFilter`
- [ ] `ConsistentHashSseFilter`, `FallbackController`
- [ ] `GatewayApplication`, `GatewayConfig`, `GatewayAuthorizationConfig`
- [ ] `GatewayCorsConfig`, `GatewayMtlsConfig`, `GatewayRedisClientConfig`
- [ ] `GatewayRedisPoolProperties`, `GatewaySecurityHeadersConfig`, `GatewayValidationProperties`
- [ ] `RequestValidationFilter`, `SecureCookieFilter`, `TransportHeaderHygieneFilter`
- [ ] `UntrustedHeaderSanitizer`, `UpstreamUnavailableHandler`
- [ ] `EdgeCacheFilter`, `EdgeFeatureFlags`, `EdgeKillSwitchFilter`, `ConsistentHashSseFilter`, `FallbackController`

---

## PHASE 7: PLATFORM-LIB DEPTH

### AWS Clients (~30 remaining)
- [ ] IAM, KMS, Cognito, CloudFront, CloudTrail, GuardDuty, SecurityHub, WAFv2
- [ ] Athena, Glue, Comprehend, Rekognition, Translate, StepFunctions, CloudFormation
- [ ] ServiceCatalog, Config, AppAutoScaling, EC2, ECS, EKS, ElastiCache, DAX, RDS
- [ ] OpenSearchServerless, Firehose, Pipes, Route53, XRay, Backup
- [ ] CloudWatchLogs, CloudWatch, EventBridge, Kinesis, DynamoDB, S3, SNS, SQS
- [ ] Lambda, SecretsManager, SSM, STS, SNS, S3, SecretsManager, Shield
- [ ] CloudWatchLogs, CloudWatch, EventBridge, Kinesis, DynamoDB, S3, SNS, SQS
- [ ] Lambda, SecretsManager, SSM, StepFunctions, Shield, SNS, S3, Route53, XRay

### Other Platform Packages
- [ ] `storage` - S3/CloudFront signed URLs, image resize
- [ ] `security/authz` - policies, decisions, PDP
- [ ] `cache` - invalidation aspects, listener, pattern delete
- [ ] `scheduling` - Cron, distributed lock
- [ ] `secrets` - AWS Secrets Manager, Vault backend
- [ ] `datasource` - read/write routing, sharding, pool tuning
- [ ] `kafka` - exactly-once, transactional, rebalance
- [ ] `notifier` - email/push/SMS/Slack/Teams/Webhook
- [ ] `saga` - orchestrator, step definitions, compensation
- [ ] `event` - event bus, schema registry
- [ ] `featureflag` - rollout, targeting, rollout %
- [ ] `notifier` - multi-channel

---

## CROSS-CUTTING (ALL SERVICES)

### Outbox Pattern (4/4 services)
- ✅ Identity, Catalog, Commerce, Engagement
- [ ] Admin (wire `AuditService` → outbox)

### Mappers/DTOs (per service)
- [ ] Request/Response DTOs for all controllers
- [ ] Entity ↔ DTO mappers (MapStruct equivalent)

### JWT Authz (per service)
- [ ] Identity ✅, Gateway ✅
- [ ] Catalog, Commerce, Engagement, Admin: wire `AuthorizationFilter`

### Config Loaders
- [ ] Per-service config loader (Viper/env)

### Outbox/Event Publishing
- [ ] Commerce: `OrderCreated`, `PaymentSucceeded`, `DeliveryAssigned`
- [ ] Engagement: `PostCreated`, `LikeToggled`, `OrderFromPost`
- [ ] Admin: `AuditEvent`, `FraudDetected`
- [ ] Catalog: `RestaurantCreated`, `MenuUpdated`

### Contract Tests (Pact)
- [ ] All services: consumer-driven contracts

### Load Tests (k6)
- [ ] 2x peak load per service
- [ ] Chaos testing (chaos mesh)

### Observability
- [ ] Metrics (Prometheus), Traces (OTel), Logs (structured)
- [ ] Dashboards (Grafana), Alerts (AlertManager)

---

## PHASE 7: VALIDATION & CUTOVER

### Week 11-12: Final Validation
- [ ] `go build ./...` all modules
- [ ] `go test ./...` all modules
- [ ] `go vet ./...` all modules
- [ ] Contract tests (Pact) with all consumers
- [ ] Load testing (k6) at 2× expected peak
- [ ] Strangler-fig cutover: route % via gateway, monitor, DNS cutover
- [ ] Java decommission after 2-week parallel run

---

## FILE COUNT SUMMARY

| Category | Total Files | Done | Remaining |
|----------|-------------|------|-----------|
| Controllers | 94 | 22 | **57** |
| Services | 247 | 52 | **195** |
| Entities | 34 | 32 | **2** |
| Repositories | 98 | 17 | **81** |
| Handlers/Controllers | 94 | 22 | **72** |
| Services | 247 | 52 | **195** |
| Entities | 34 | 32 | **2** |
| Repositories | 98 | 17 | **81** |
| Config/Infra | 156 | 15 | **141** |
| Tests | 180 | 45 | **135** |
| **TOTAL** | **~590** | **~100** | **~490** |

---

## EXECUTION ORDER

```
Week 1-2:   Fix admin (blocking) → Catalog controllers (19) + services
Week 3-4:   Commerce controllers (29) + services (Order/Payment/Delivery)
Week 4-5:   Engagement controllers (8) + services (AI tools, realtime, loyalty)
Week 6-7:   Admin controllers/services + Admin outbox wiring
Week 8-9:   Gateway filters (FeatureFlags, Hedging, Mtls)
            Platform-lib depth (AWS, storage, authz, cache, kafka)
Week 9-10:  Contract tests (Pact), Load tests (k6), Observability
Week 11:    Strangler-fig cutover, Java decommission
```

## Definition of Done (100%)
- [ ] All 1,194 Java files have Go equivalents
- [ ] 72/72 packages green (build/test/vet)
- [ ] Zero dead/unwired code
- [ ] Zero stub repos in request path
- [ ] Outbox/event/saga/messaging functional
- [ ] Config externalized + JWT authz on every route
- [ ] Contract tests (Pact) with all consumers
- [ ] Load testing at 2x expected peak
- [ ] Observability: metrics, traces, logs, alerts
- [ ] Java decommissioned after parallel run

---

## NEXT IMMEDIATE ACTIONS

1. **Fix admin build** (blocking) - resolve go.sum, wire outbox
2. **Catalog** - MenuCategory CRUD, RestaurantAdmin, ExperimentAssignment, PromotionAdmin
3. **Commerce** - OrderItem SQL, Subscription, GiftCard, GroupOrder, Dunning, Settlement
5. **Engagement** - Referral, AI tools, Realtime SSE
6. **Admin** - Consent, DataExport, ExperimentAssignment, TenantMetering, FraudAnalytics
6. **Gateway** - FeatureFlags, Hedging, Mtls
7. **Platform-lib** - AWS clients, S3, authz, cache, scheduling, secrets, datasource, kafka
9. **Contract tests** + **Load tests** + **Cutover**

---

**DOCUMENT VERSION**: 2026-11-28 v1.0
**STATUS**: Ready for execution
**NEXT ACTION**: Fix admin build → Catalog controllers → Commerce services
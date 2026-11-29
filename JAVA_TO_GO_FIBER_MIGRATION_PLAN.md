# Bhukkad Backend: Java → Go Fiber Migration Plan (All Files)

> **Scope:** All `services/*/src/main/java/**/*.java` files (1,194 main Java files across 7 services) migrated to Go Fiber microservices.
> **Target Stack:** Go 1.23+, Fiber v2, PostgreSQL 16, Redis, Kafka (sarama/frans-go), OpenTelemetry, AWS SDK v2 Go.
> **Approach:** Strangler Fig — parallel batch porting per service/domain with per-batch `go build` / `go test` validation.

---

## Inventory Summary

| Service | Main Java Files | Go Files (current) | Complexity | Priority |
|---------|----------------|-------------------|------------|----------|
| platform-lib | 330 | ~55 | Foundation | Phase 0 |
| gateway | 26 | 3 | Edge / routing | Phase 6 |
| identity | 117 | 7 | AuthN/AuthZ | Phase 1 |
| catalog | 138 | 10 | Read-heavy | Phase 2 |
| admin | 97 | 22 | Analytics/ops | Phase 5 |
| commerce | 266 | 9 | Saga/payments | Phase 3 |
| engagement | 220 | 13 | Realtime/social | Phase 4 |
| **Total** | **1,194** | **~119** | | |

**Java main files by domain** (used for batch sizing): platform-lib `common/*` (~330), commerce `order/payment/delivery` (~266), engagement `social/chat/growth/notification/referral/realtime/survey` (~220), catalog `restaurant/search/personalization` (~138), identity `domain/api/config/infrastructure/util` (~117), admin `analytics/support/kafka/db/aws` (~97), gateway `filters/config/sse/flags/cache` (~26).

---

## Go Module Template (per service)

```
services/<service>/
├── go.mod                  # module com.bhukkad/<service>, go 1.23
├── go.sum
├── Dockerfile
├── cmd/<service>/
│   └── main.go             # Fiber app bootstrap + graceful shutdown
├── internal/
│   ├── handler/            # Fiber handlers (controllers)
│   ├── service/            # business logic
│   ├── repository/         # pgx/sql.DB data access
│   ├── entity/             # domain structs + DB null types
│   ├── router/             # Fiber route registration + middleware
│   └── middleware/         # JWT, tracing, error, logging
├── pkg/                    # exported DTOs / errors (optional)
└── test/                   # unit + integration tests
```

**platform-lib** is a shared library module imported via `replace com.bhukkad/platform-lib => ../platform-lib`.

---

## Phase 0 — Platform Library Foundation (330 Java files)

Foundation shared library. All service modules depend on it. Port in parallel batches by `common/*` subpackage. Batch A must be green before service batches.

### Batch 0-A — Error + Web Client + Util (shared primitives)
Java files ported:
- `common/error/*` — ErrorInfo, BusinessException, ResourceNotFoundException, UnauthorizedException, DuplicateRequestException, FraudBlockedException, PageSizeExceededException, PaymentGatewayException, UpstreamUnavailableException, SseCapacityExceededException
- `common/web/*` — ClientConfig, DefaultClientConfig, NewClient, HTTPClient (NewHTTPClient/Do/Get/Post), DefaultClient
- `common/util/*` — GenerateOTP, GenerateToken, HashPassword, CheckPassword, ConstantTimeCompare, GenerateID, randomString, IsValidEmail, IsValidPhone, MaskPhone, MaskEmail, ParseFloat64/Int64/Bool, RoundFloat, IsValidLatitude/Longitude, HaversineDistance, IsValidIP, GetLocalIP, IsValidURL, TruncateString, SanitizeFilename, FormatDuration, ParseDuration, RandomInt/RandomString, Slugify, ContainsAny/ContainsAll, SplitAndTrim, MapKeys/MapValues, Contains, Unique

Go targets: `services/platform-lib/error/`, `services/platform-lib/web/`, `services/platform-lib/util/`.

### Batch 0-B — Security + JWT + Validation + Config + Pagination + Audit + DTO
Java files ported:
- `common/security/*` — TokenPrincipal, Validator (RSA/HMAC), Validate, ValidateAndExtract, Subject, Scope, ExtractPrincipal, JWTMiddleware (FiberHandler/Handler), RequireSelfOrAdmin
- `common/validation/*` — RequiredString, Email (helpers)
- `common/config/*` — GetEnv helper
- `common/pagination/*` — Normalize, Offset
- `common/audit/*` — Event, Logger, NoopLogger
- `common/dto/*` — PageRequest, PageResponse[T], APIResponse[T]

Go targets: `services/platform-lib/security/`, `services/platform-lib/validation/`, `services/platform-lib/config/`, `services/platform-lib/pagination/`, `services/platform-lib/audit/`, `services/platform-lib/dto/`.

### Batch 0-C — Outbox + Idempotency + Saga + Circuit Breaker + Async + Retry
Java files ported:
- `common/outbox/*` — OutboxEvent, OutboxRepository (Save/FindUnprocessed/MarkProcessed), IdempotencyService (CheckAndMark/MarkProcessed/GetResponse)
- `common/idempotency/*` — Idempotency key persistence helpers
- `common/saga/*` — SagaStatus, SagaStep, SagaInstance, SagaRepository, SagaOrchestrator (Execute/Status)
- `common/retry/*` — CircuitBreaker (NewCircuitBreaker/Execute/State) wrapping gobreaker
- `common/async/*` — AsyncConfig, Task, Pool, NewPool, Submit/Worker

Go targets: `services/platform-lib/outbox/`, `services/platform-lib/idempotency/`, `services/platform-lib/saga/`, `services/platform-lib/retry/`, `services/platform-lib/async/`.

### Batch 0-D — Cache + Redis + Rate Limit + Event + Queue
Java files ported:
- `common/cache/*` — CacheAspect, CacheConstants, CacheInvalidatedEvent, CacheInvalidationListenerStarter, CacheInvalidationService, CacheKeyGenerator, CacheProperties
- `common/redis/*` — Redis config/pool helpers
- `common/ratelimit/*` — rate limiting primitives
- `common/event/*` — event bus primitives
- `common/queue/*` — queue abstractions

Go targets: `services/platform-lib/cache/`, `services/platform-lib/redis/`, `services/platform-lib/ratelimit/`, `services/platform-lib/eventbus/`, `services/platform-lib/queue/`.

### Batch 0-E — Kafka + OTel + Tracing + Logging + Metrics + Feature Flag
Java files ported:
- `common/kafka/*` — Kafka producer/consumer abstractions
- `common/otel/*` — OpenTelemetry tracer/provider setup
- `common/tracing/*` — trace helpers
- `common/logging/*` — structured logging
- `common/metrics/*` — metrics helpers
- `common/featureflag/*` — feature flag store/config

Go targets: `services/platform-lib/kafka/`, `services/platform-lib/otel/`, `services/platform-lib/tracing/`, `services/platform-lib/logging/`, `services/platform-lib/metrics/`, `services/platform-lib/featureflag/`.

### Batch 0-F — Datasource + Storage + Secrets + MTLS + Tenant + Encryption + AWS + Chaos + Scheduling + Scan + Pool
Java files ported:
- `common/datasource/*` — DataSource factory
- `common/storage/*` — storage abstraction
- `common/secrets/*` — secrets manager wrapper
- `common/mtls/*` — MTLS config/properties
- `common/tenant/*` — tenant context
- `common/encryption/*` — encryption utilities
- `common/aws/*` — all AWS service wrappers (S3, DynamoDB, SQS, SNS, Lambda, etc.)
- `common/chaos/*` — chaos engineering
- `common/scheduling/*` — scheduler
- `common/scan/*` — service scanning
- `common/pool/*` — connection pool helpers

Go targets: `services/platform-lib/datasource/`, `services/platform-lib/storage/`, `services/platform-lib/secrets/`, `services/platform-lib/mtls/`, `services/platform-lib/tenant/`, `services/platform-lib/encryption/`, `services/platform-lib/aws/`, `services/platform-lib/chaos/`, `services/platform-lib/scheduling/`, `services/platform-lib/scan/`, `services/platform-lib/pool/`.

**Exit criteria Phase 0:** `go build -buildvcs=false ./...` and `go test -buildvcs=false ./...` green for all platform-lib packages that have complete dependencies (external-dep packages such as aws-sdk-go-v2 / go-redis / otel / kafka-go may be stubbed or gated behind build tags until modules are added).

---

## Phase 1 — Identity Service (117 Java files)

AuthN/AuthZ service. Depends on platform-lib. Fiber handlers + pgx repositories.

### Batch 1-A — Domain Entities
Java files ported:
- `domain/entity/User.java`, `Admin.java`, `Customer.java`, `Address.java`, `AffiliateCode.java`, `AffiliateReferral.java`, `ApiKey.java`, `ConsentRecord.java`, `CustomerMembership.java`, `CustomerNotificationPreference.java`, `DeliveryAgent.java`, `DeviceToken.java`, `FavoriteRestaurant.java`, `MembershipPlan.java`, `RefreshToken.java`, `RestaurantOwner.java`, `Tenant.java`

Go target: `services/identity/internal/entity/`.

### Batch 1-B — DTOs + Requests/Responses
Java files ported:
- `api/dto/request/*` (AddressRequest, AffiliateCodeRequest, ChangePasswordRequest, CompleteProfileRequest, DeviceTokenRequest, ForgotPasswordRequest, LoginRequest, OtpResendRequest, OtpVerifyRequest, PhoneRegisterRequest, PhoneSendOtpRequest, ReferralCodeValidationRequest, RefreshTokenRequest, RegisterRequest, ResetPasswordRequest, SubscribeMembershipRequest, TenantRequest, UpdateProfileRequest)
- `api/dto/response/*` (AddressResponse, AffiliateCodeResponse, AffiliateStatsResponse, AuthResponse, CustomerProfileResponse, CustomerResponse, DeviceTokenResponse, FavoriteRestaurantResponse, MembershipPlanResponse, MembershipStatusResponse, PhoneRegisterResponse, PhoneSendOtpResponse, ReferralInfoResponse, TenantResponse)

Go target: `services/identity/internal/dto/` (or handler-local types).

### Batch 1-C — Repositories
Java files ported:
- `domain/repository/*` (AddressRepository, AdminRepository, AffiliateCodeRepository, AffiliateReferralRepository, ApiKeyRepository, ConsentRecordRepository, CustomerMembershipRepository, CustomerNotificationPreferenceRepository, CustomerRepository, DeliveryAgentRepository, DeviceTokenRepository, FavoriteRestaurantRepository, MembershipPlanRepository, RefreshTokenRepository, RestaurantOwnerRepository, TenantRepository, UserRepository)

Go target: `services/identity/internal/repository/`.

### Batch 1-D — Domain Services (impl) + Config + Security
Java files ported:
- `domain/service/impl/*` (AccountProfileService, AddressService, AffiliateService, ConsentService, IdentityEventPublisher, IdentityService, MembershipService, ReferralProperties, ReferralService, RefreshTokenService, TenantService, TotpService)
- `config/*` (AccountFields, CustomUserDetailsService, DevAdminBootstrap, JwtProperties, JwtService, JwtSigningKeyConfig, PasswordService, PlatformConfig, RsaKeyProperties, RsaSigningKeys, SecurityConfig)
- `util/SecurityUtils.java`

Go target: `services/identity/internal/service/`, `services/identity/internal/config/`, `services/identity/internal/middleware/`.

### Batch 1-E — API Controllers + Infrastructure + Redis + Webhook
Java files ported:
- `api/controller/*` (AdminUserInternalController, AffiliateController, ComplianceController, CustomerAccountController, CustomerController, CustomerSelfController, IdentityController, JwksController, KeyRotationController, MembershipController, PlatformController, TenantController)
- `infrastructure/*` (WebhookIdempotencyService)
- `infrastructure/client/*` (CustomerWalletSyncAdapter, DeferredWalletCreditAdapter, ReferralServiceClient)
- `infrastructure/ratelimit/*` (LoginLockoutProperties, LoginLockoutService, UserTierResolver)
- `redis/*` (RedisHealthConfig, ThresholdedRedisHealthIndicator)
- `IdentityServiceApplication.java`

Go target: `services/identity/internal/handler/`, `services/identity/internal/router/`, `services/identity/cmd/identity/main.go`.

**Exit criteria Phase 1:** Identity `go build` and `go test` green; register/login/health endpoints serving on Fiber.

---

## Phase 2 — Catalog Service (138 Java files)

Read-heavy restaurant/menu/search service. Depends on platform-lib. Fiber + pgx + Elasticsearch client stubs.

### Batch 2-A — Restaurant Domain (entities + repos + services)
Java files ported:
- `restaurant/domain/entity/*` (CampaignUsage, Cuisine, CustomizationChoice, CustomizationOption, DynamicPricingRule, ExperimentExposure, InventoryAlert, MenuCategory, MenuItem, MenuItemRating, MenuVersion, PromoBanner, PromotionCampaign, Restaurant, Review, Tenant)
- `restaurant/domain/repository/*` (all 12 repository interfaces)
- `restaurant/domain/service/impl/*` (AutocompleteService, CuisineService, DynamicPricingService, ExperimentAssignmentService, InventoryAlertService, MenuCategoryService, MenuSearchService, MenuVersionService, PromoBannerAdminService, PromoBannerService, PromotionAdminService, PromotionCampaignService, PromotionEngineService, RestaurantAdminService, RestaurantBusyService, RestaurantDashboardService, RestaurantQueryService, ReviewService, StockReservationService, TenantService)
- `restaurant/domain/mapper/*` (ImageUrlResolver, RestaurantMapper)
- `restaurant/domain/event/*` (MenuEventsPublisher, RestaurantEventPublisher)

Go target: `services/catalog/internal/restaurant/{entity,repository,service,mapper,event}/`.

### Batch 2-B — Search Domain + Personalization
Java files ported:
- `search/domain/entity/*` (MenuItemSearchEntity, RestaurantDocument, RestaurantSearchEntity)
- `search/domain/repository/*` (MenuItemSearchRepository, RestaurantSearchRepository)
- `search/domain/service/impl/*` (MenuItemProjectionReader, SearchReconciliationSweep, SearchServiceImpl, SearchSyncProjectionService)
- `search/domain/service/*` (OptimizedSearchService, SearchService)
- `personalization/domain/service/*` + `impl/*` (RecommendationQueryService, RecommendationService, impls)
- `personalization/api/dto/response/*` (FeedRankResponse, RecommendationResponse)

Go target: `services/catalog/internal/search/{entity,repository,service}/`, `services/catalog/internal/personalization/`.

### Batch 2-C — API Controllers + Config + Infrastructure + Cache + Util
Java files ported:
- `restaurant/api/controller/*` (22 controllers: AdminRestaurantController, AutocompleteController, CuisineController, DynamicPricingController, ExperimentAdminController, FeedController, InternalMenuController, InternalRestaurantController, InventoryAlertController, InventoryStockReservationController, MenuBulkController, MenuCategoryCompatController, MenuCategoryController, MenuOpsController, MenuVersionController, PromotionEvaluateController, PublicBrowseController, RestaurantController, RestaurantOwnerController, ReviewController, SearchController, SurpriseMeController, TenantController)
- `search/api/controller/SearchController.java`
- `restaurant/api/dto/request/*` + `restaurant/api/dto/response/*` (13 DTOs)
- `search/api/dto/response/*` (AutocompleteSuggestion, MenuItemSearchResult, RestaurantSearchResult, UnifiedSearchResponse)
- `restaurant/config/*` (ExperimentProperties, PlatformConfig, SecurityConfig, StockReservationProperties)
- `personalization/config/*` (PersonalizationConfig, RecommendationProperties)
- `search/config/*` (ElasticsearchConfig, SearchFuzzyConfig, SearchFuzzyProperties, SearchSchedulingConfig, SearchSyncProperties)
- `restaurant/infrastructure/cache/*` (MenuCacheInvalidator, RestaurantCacheKeys)
- `restaurant/util/TrieIndex.java`
- `CatalogServiceApplication.java`

Go target: `services/catalog/internal/handler/`, `services/catalog/internal/router/`, `services/catalog/internal/config/`, `services/catalog/cmd/catalog/main.go`.

**Exit criteria Phase 2:** Catalog build/test green; browse/search endpoints on Fiber.

---

## Phase 3 — Commerce Service (266 Java files)

Most complex service: orders, payments, wallets, delivery, saga orchestration. Depends on platform-lib + identity/catalog clients.

### Batch 3-A — Order Domain (entities + repos + services + mappers)
Java files ported:
- `order/domain/entity/*` (Cart, CartItem, Coupon, CouponUsage, GiftCard, GiftOrder, GroupOrder, GroupOrderMember, Order, OrderDeliveryProof, OrderEtaSnapshot, OrderInvoice, OrderItem, OrderTimelineEvent, Subscription, SubscriptionDelivery, SubscriptionPlan)
- `order/domain/repository/*` (CartItemRepository, CartRepository, CouponRepository, CouponUsageRepository, GiftCardRepository, GiftOrderRepository, GroupOrderMemberRepository, GroupOrderRepository, OrderDeliveryProofRepository, OrderEtaSnapshotRepository, OrderInvoiceRepository, OrderItemRepository, OrderRepository, OrderTimelineEventRepository, SubscriptionDeliveryRepository, SubscriptionPlanRepository, SubscriptionRepository)
- `order/domain/mapper/*` (CartMapper, OrderMapper)
- `order/domain/service/impl/*` (AccountLookupServiceImpl, AsyncOrderCreateService, CartRecoveryService, CartService, CouponService, GroupOrderService, OrderApiAdapter, OrderArchiveService, OrderAssistService, OrderCreateIdempotencyService, OrderCreateJobService, OrderCreationService, OrderEtaService, OrderEventPublisher, OrderInvoiceService, OrderLifecycleService, OrderQueryService, OrderReorderService, OrderSagaCompensationService, OrderService, OrderStatusService, OrderTimelineService, PaymentSagaEventConsumer, SagaOutcome, ScheduledOrderProcessor, ScheduledOrderValidator, SocialOrderService, StuckOrderSweep, SubscriptionScheduler, SubscriptionService)

Go target: `services/commerce/internal/order/{entity,repository,mapper,service}/`.

### Batch 3-B — Payment Domain
Java files ported:
- `payment/domain/entity/*` (AgentCodWallet, CodWalletLedger, CommissionTier, DunningRun, Payment, RestaurantSettlement, RiderEarning, SettlementRun, WalletBalance, WalletTransaction)
- `payment/domain/repository/*` (AgentCodWalletRepository, CodWalletLedgerRepository, CommissionTierRepository, DunningRunRepository, PaymentRepository, RestaurantSettlementRepository, RiderEarningRepository, SettlementRunRepository, WalletBalanceRepository, WalletTransactionRepository)
- `payment/domain/service/*` + `impl` equivalents (AutoRefundService, CodWalletService, CommissionTierService, DunningService, InternalPaymentService, OrderAmountResolver, PaymentService, RiderEarningService, SettlementAutomationService, SettlementService, WalletService, WebhookService)
- `payment/domain/event/PaymentEventPublisher.java`
- `payment/domain/mapper/PaymentMapper.java`

Go target: `services/commerce/internal/payment/{entity,repository,service,event,mapper}/`.

### Batch 3-C — Delivery Domain
Java files ported:
- `delivery/domain/entity/*` (AgentActiveLoad, AgentShift, CityConfig, DeliveryAgent, DeliveryAssignment, DeliveryZone, RiderDeliveryBatch, RiderDeliveryBatchOrder, RiderLocationUpdate, ZoneSurgeRule)
- `delivery/domain/repository/*` (8 repositories)
- `delivery/domain/service/*` + `impl/*` (DistanceCalculator, EtaDestinationResolver, EtaPort, DefaultEtaPort, DeliveryEventPublisher, DeliveryOpsService, DeliveryService, EtaService, HaversineDistanceCalculator, RiderLocationRetentionScheduler, RiderLocationRetentionService, RiderOpsService, RiderProximityMatcher, RoadNetworkDistanceCalculator)
- `delivery/util/*` (DistanceCalculator, OTPGenerator, PriceCalculator)

Go target: `services/commerce/internal/delivery/{entity,repository,service,util}/`.

### Batch 3-D — API Controllers + Config + Infrastructure + Messaging + Clients
Java files ported:
- `order/api/controller/*` (17 controllers: AdminOrderInternalController, CartController, CouponController, CustomerOrderController, DeliveryTruthAliasController, DisputeController, GiftCardController, GroupOrderController, InternalOrderController, InternalRecommendationController, LegacyCartCompatController, LegacyOrderCompatController, OrderAdjunctController, OrderAssistController, OrderController, OrderGrowthController, OrderOpsController, OrderStreamController, SocialSelfCompatController, SubscriptionController)
- `order/api/dto/request/*` + `order/api/dto/response/*` (~20 DTOs)
- `order/api/*` (OrderApiConstants, OrderOwnershipPort, OrderQueryPort, OrderSseRegistry, RestaurantOwnerResolver, RestaurantPricedItemResolver)
- `order/config/*` (OrderSagaProperties, ScheduledOrderProperties, SubscriptionProperties)
- `order/domain/authz/OrderOwnershipPolicy.java`
- `payment/api/controller/*` (6 controllers: DeliveryPaymentController, InternalPaymentController, PaymentController, PaymentOperationsController, PaymentWebhookController, WalletController)
- `payment/api/dto/request/*` + `response/*` (~7 DTOs)
- `payment/config/*` (GatewayConfig, OrphanedPaymentCleanupScheduler, RazorpayWebhookPreflight, SettlementAutomationProperties, SettlementAutomationScheduler)
- `delivery/api/controller/*` (7 controllers)
- `delivery/config/*` (12 configs)
- `delivery/infrastructure/messaging/*` (OrderLive* SSE/Redis topics)
- `order/infrastructure/client/*` (ChargeRequest/Response, MenuItemDto/MenuSnapshot, PaymentServiceClient, RefundResponse, RestaurantClient/RestaurantResponse, StockReservationLine, SupportTicketDisputeClient)
- `payment/infrastructure/client/*` + `messaging/*` + `persistence/*`
- `CommerceServiceApplication.java`

Go target: `services/commerce/internal/handler/`, `services/commerce/internal/router/`, `services/commerce/internal/config/`, `services/commerce/internal/messaging/`, `services/commerce/cmd/commerce/main.go`.

**Exit criteria Phase 3:** Commerce build/test green; order/create/payment endpoints on Fiber.

---

## Phase 4 — Engagement Service (220 Java files)

Social/chat/growth/notification/referral/realtime/survey. Depends on platform-lib + commerce/catalog clients.

### Batch 4-A — Social Domain
Java files ported:
- `social/domain/entity/*` (PostComment, PostLike, PostOrderConversion, SocialPost)
- `social/domain/repository/*` (4 repositories)
- `social/domain/service/*` + `impl/*` (LikeCounterManager, LikeSyncService, PostOrderConversionService, SocialFeedService, SocialLikeService, SocialPostService, OrderFromPostIdempotencyService)
- `social/domain/service/PostOrderConversionService.java`
- `social/event/*` (LikeToggledEvent, PostCreatedEvent, PostDeletedEvent)
- `social/feed/*` (FeedInvalidationHandler, FeedSegmentBuilder)
- `social/cache/FeedCacheService.java`

Go target: `services/engagement/internal/social/{entity,repository,service,event,feed,cache}/`.

### Batch 4-B — Chat Domain (+ AI support tools)
Java files ported:
- `chat/domain/entity/*` (Attachment, ChatMessage, ChatSession)
- `chat/domain/repository/*` (AttachmentRepository, ChatMessageRepository, ChatSessionRepository)
- `chat/domain/event/MessageSentEvent.java`
- `chat/domain/listener/MessageEventProcessor.java`
- `chat/ai/*` (DevOrderLookupTool, DevOrderTrackingTool, DevRefundTool, DevSupportTicketTool, EmbeddingProvider, EvaluationHarness, InMemoryVectorStore, IntentClassifier, KeywordIntentClassifier, KnowledgeIngestionService, KnowledgeSourceProvider, OrderLookupTool, OrderTrackingTool, PgVectorStore, PiiRedactor, RefundTool, SimpleEmbeddingProvider, StaticKnowledgeSourceProvider, SupportBotService, SupportTicketTool, SupportTicketToolImpl, VectorStore, VectorStoreConfig)

Go target: `services/engagement/internal/chat/{entity,repository,event,listener,ai}/`.

### Batch 4-C — Growth + Referral + Notification
Java files ported:
- `growth/domain/entity/*` (LoyaltyPointBalance, LoyaltyPointsLedger, PromotionCampaign, ReferralRecord)
- `growth/domain/repository/*` (4 repositories)
- `growth/domain/service/*` + `impl/*` (CampaignService, LoyaltyCreditService, LoyaltyReconciliationService, LoyaltyService, ReferralTrackingService, impls)
- `growth/domain/event/LoyaltyReconciliationScheduler.java`
- `referral/domain/entity/*` (AffiliateCode, AffiliateReferral, ReferralRewardLedger, UserReferralCode)
- `referral/domain/repository/*` (4 repositories)
- `referral/domain/service/*` + `impl/*` (AffiliateService, ReferralService, impls)
- `notification/domain/entity/Notification.java`
- `notification/domain/repository/NotificationRepository.java`
- `notification/domain/service/*` + `impl/*` (NotificationChannel, PushNotificationSender, SmsSender, WhatsAppSender, LoggingNotificationChannel, NotificationDispatchService)
- `notification/infrastructure/client/*` (LogPushNotificationSender, LogSmsSender, LogWhatsAppSender, ResilientEmailSender, TwilioSmsSender, TwilioWhatsAppSender)
- `notification/infrastructure/messaging/NotificationEventConsumer.java`
- `notification/util/HtmlEmailBuilder.java`

Go target: `services/engagement/internal/{growth,referral,notification}/{entity,repository,service,messaging,client}/`.

### Batch 4-D — Realtime + Survey + Fraud + Observability + Config + Util
Java files ported:
- `realtime/domain/event/*` (LiveUpdateEvent, OrderLiveUpdate)
- `realtime/domain/service/*` + `impl/*` (OrderLiveRelay, OrderLiveReplayStore, OrderSseStreamService, OrderLiveEventConsumer, OrderLiveSseBridge, OrderSseStreamServiceImpl, RedisOrderLiveRelay, RedisOrderLiveReplayStore, SseHeartbeatScheduler)
- `realtime/exception/SseCapacityExceededException.java`
- `survey/domain/entity/*` (DeliverySurvey, TrendingDish)
- `survey/domain/repository/*` (2 repositories)
- `survey/domain/service/*` + `impl/*` (SurveyService, TrendingDishService, impls)
- `fraud/domain/entity/*` (FraudCase, FraudFlag)
- `fraud/domain/repository/*` (FraudCaseRepository)
- `fraud/domain/service/*` (AttachmentValidator, FraudDetectionEngine, FraudScoringEngine)
- `observability/ObservabilityConfig.java`
- `social/util/BloomFilter.java`
- `notification/config/*` + `growth/config/*` + `referral/config/*` + `realtime/config/*` + `fraud/config/*` + `chat/api/*` + `social/api/*` + `survey/api/*` + `realtime/api/*` controllers + DTOs
- `EngagementServiceApplication.java`

Go target: `services/engagement/internal/{realtime,survey,fraud,observability}/`, `services/engagement/internal/handler/`, `services/engagement/internal/router/`, `services/engagement/cmd/engagement/main.go`.

**Exit criteria Phase 4:** Engagement build/test green; social/post/chat/realtime endpoints on Fiber.

---

## Phase 5 — Admin Service (97 Java files)

Analytics/support/audit/experiments/fraud. Depends on platform-lib + commerce clients.

### Batch 5-A — Analytics Domain
Java files ported:
- `analytics/domain/entity/*` (AnalyticsExportTask, ApiKey, AuditEvent, ChurnScore, ConsentRecord, DataExportRequest, ExperimentExposure, FeatureFlag, FraudEvent, FraudReviewAction, RestaurantOrderStat)
- `analytics/domain/repository/*` (AnalyticsExportTaskRepository, ApiKeyRepository, AuditEventRepository, ChurnScoreRepository, ConsentRecordRepository, DataExportRequestRepository, ExperimentExposureRepository, FeatureFlagRepository, FraudEventRepository, FraudReviewActionRepository, RestaurantOrderStatRepository)
- `analytics/domain/service/*` (AdminQueryService, AnalyticsExportService, ApiKeyService, AuditService, ChurnService, ConsentService, DataExportService, DataRetentionService, ExperimentAssignmentService, FeatureFlagService, FraudAnalyticsService, FraudRiskScoringService, TenantBillingWebhookHandler, TenantMeteringService)
- `analytics/domain/event/*` (Audited, FraudBlockedException, FraudEventTypes, FraudRiskAssessment)
- `analytics/domain/mapper/DeadLetterEventResponseMapper.java`

Go target: `services/admin/internal/analytics/{entity,repository,service,event,mapper}/`.

### Batch 5-B — Support Domain + Config + Kafka DLQ + AWS + DB
Java files ported:
- `support/domain/entity/*` (Dispute, SupportTicket)
- `support/domain/repository/*` (DisputeRepository, SupportTicketRepository)
- `support/domain/service/impl/*` (DisputeResolutionServiceImpl, SupportTicketServiceImpl)
- `support/dto/*` + `request/*` + `response/*`
- `support/infrastructure/client/*` (OrderServiceClient, WalletCreditClient, WalletCreditClientImpl)
- `kafka/dlq/*` (DlqConsumerConfig, DlqConsumerService, DlqManagementController, DlqReprocessService, KafkaDlqCondition)
- `aws/AdminAwsService.java`
- `db/*` (DeploymentCoordinator, MigrationCallbacks)
- `AdminServiceApplication.java`

Go target: `services/admin/internal/{support,kafka/dlq,aws,db}/`, `services/admin/internal/handler/`, `services/admin/internal/router/`, `services/admin/cmd/admin/main.go`.

**Exit criteria Phase 5:** Admin build/test green; analytics/support endpoints on Fiber.

---

## Phase 6 — Gateway Service (26 Java files)

Edge gateway on top of repaired Fiber router. Depends on platform-lib security/retry.

### Batch 6-A — Core Router + Filters + Config
Java files ported (onto existing `services/gateway/internal/router/router.go`):
- `GatewayApplication.java`, `GatewayConfig.java`, `GatewayAuthorizationConfig.java`, `GatewayCorsConfig.java`, `GatewayMtlsConfig.java`, `GatewayRedisClientConfig.java`, `GatewayRedisPoolProperties.java`, `GatewaySecurityHeadersConfig.java`, `GatewayValidationProperties.java`
- `RequestValidationFilter.java`, `AuthorizationFilter.java`, `ApiVersioningFilter.java`, `EdgeRateLimitFilter.java`, `EdgeAccountLockoutFilter.java`, `EdgeSizeLimitFilter.java`, `EdgeRequestHedgingFilter.java`
- `UntrustedHeaderSanitizer.java`, `SecureCookieFilter.java`, `TransportHeaderHygieneFilter.java`, `UpstreamUnavailableHandler.java`, `EdgeApiErrors.java`, `FallbackController.java`
- `cache/EdgeCacheFilter.java`, `flags/EdgeFeatureFlags.java`, `flags/EdgeKillSwitchFilter.java`, `sse/ConsistentHashSseFilter.java`

Go target: `services/gateway/internal/{router,middleware,filter,config}/`, `services/gateway/cmd/gateway/main.go`.

**Exit criteria Phase 6:** Gateway build/test green; `/health` + `/api/v1/{service}/*` proxying on Fiber.

---

## Phase 7 — Validation & Reporting

- Run `go build -buildvcs=false ./...` and `go test -buildvcs=false ./...` for every service module.
- Generate Java→Go port coverage matrix (file-by-file) by phase/batch.
- Document remaining gaps: platform-lib external-dep packages (aws-sdk-go-v2, go-redis, otel, kafka-go, elastic, grpc), infra-dependent integration tests, any Java files intentionally not ported (e.g., `package-info.java`, build-only config).
- Produce cutover/rollout notes per service (strangler fig traffic split via Gateway).

---

## Java → Go Fiber Mapping Cheat Sheet

| Java construct | Go Fiber equivalent |
|----------------|---------------------|
| `@RestController` class | `internal/handler/*.go` Fiber handlers + `internal/router/*.go` route registration |
| `@Service` / `@Component` | `internal/service/*.go` structs + constructors |
| `@Repository` / JPA | `internal/repository/*.go` pgx/sql.DB queries |
| Entity (`@Entity`) | `internal/entity/*.go` structs + DB null types |
| `@ControllerAdvice` exception handler | `internal/middleware/error.go` Fiber error middleware |
| Spring Security filter | `internal/middleware/jwt.go` Fiber middleware using `platform-lib/security` |
| `application.yml` config | env vars + `platform-lib/config` GetEnv |
| `@KafkaListener` | `internal/messaging/*.go` sarama consumer loops |
| `RestTemplate` / WebClient | `platform-lib/web` HTTPClient |
| ShedLock | Redis-based lock in `platform-lib/ratelimit` |
| Flyway migrations | retained SQL files; applied separately (not ported to Go) |

---

## Parallel Batch Execution Notes

- Batches within a phase are independent by domain package and can be ported in parallel.
- Phase N must build/test green before Phase N+1 service batches begin (dependency ordering).
- Use clean heredoc rewrites for generated Go files; avoid the Write tool append/duplicate issue observed earlier — `rm -f` then `cat > file <<'EOF'`.
- `package-info.java` and build-only markers are skipped (no Go equivalent).
- Do not modify unrelated Java files; Java sources remain in place during migration.

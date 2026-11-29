# BHUKKAD BACKEND — 100% BUSINESS LOGIC MIGRATION (MASTER COMPLETE PLAN)

**Date:** 2026-11-29  
**Status:** Platform-lib has 10 failing tests; 6/7 services green  
**Goal:** 100% business logic coverage across all 7 Go Fiber services (platform-lib, identity, catalog, commerce, engagement, admin, gateway)  
**Approach:** Strangler Fig — Java sources untouched; Go ports built alongside; traffic shifted via Gateway

---

## 1. CURRENT VERIFIED STATE (as of 2026-11-29)

### 1.1 Build/Test Status

```
SERVICE       GO FILES  JAVA FILES  TEST STATUS
platform-lib     45        455       37 ok, 10 FAIL
identity         78        149       8 ok, 0 FAIL
catalog          34        205       3 ok, 0 FAIL
commerce         34        400       3 ok, 0 FAIL
engagement       55        304       5 ok, 0 FAIL
admin            42        155       8 ok, 0 FAIL
gateway          29        51        6 ok, 0 FAIL
TOTAL           407       1719
```

### 1.2 What's Working (Green Services)

| Service | Routes Wired | Key Business Logic Covered |
|---------|-------------|---------------------------|
| **Identity** | 55 | Auth, JWT+RSA, JWKS, customers, addresses, favorites, device tokens, push, login-lockout |
| **Catalog** | 59 | Restaurants, menus, categories, search, autocomplete, recommendations, promos, public browse, menu ops |
| **Commerce** | 24 | Orders, payments, wallet, delivery, cart, subscriptions, gift cards, group orders, dunning, settlements, saga, idempotency |
| **Engagement** | 38 | Social, loyalty, referrals, fraud, chat/SSE, AI tools (embedding/vector/knowledge), realtime relay/replay, support bot |
| **Admin** | 15 | Analytics/export, audit, fraud, experiments, DLQ, disputes, feature flags, churn, support, CQRS, deployment |
| **Gateway** | 3 | Config routes, JWT, rate-limit, lockout, kill-switch, hedging, SSE relay, size limit, API versioning, mTLS config |

### 1.3 Platform-Lib Failures (10 packages)

```
authz       - NewAuthorizer signature mismatch, missing ResourceAdmin/ResourceAnalytics/RoleSupport, duplicate test names
cache       - Get returns bool not error, Exists method missing
datasource  - Build failures
kafka       - Build failures  
notifier    - Build failures
scheduling  - Build failures
secrets     - Build failures
storage     - Test import cycle (storage_test_external.go), missing constructors
```

---

## 2. PHASE-BY-PHASE 100% MIGRATION PLAN

### PHASE 0: PLATFORM-LIB STABILIZATION (Week 1)
**Goal:** Fix all 10 failing packages; achieve green build across platform-lib

#### 0.1 authz Package
- [ ] Fix `NewAuthorizer` signature to match test expectations
- [ ] Add missing constants: `ResourceAdmin`, `ResourceAnalytics`, `RoleSupport`
- [ ] Resolve duplicate test names in `authz_test.go`
- [ ] Ensure all authorization policies compile and test

#### 0.2 cache Package
- [ ] Fix `Get` method: return `(value, bool)` not `(value, error)` — align with test expectations
- [ ] Add `Exists(key string) bool` method to `Cache` interface
- [ ] Update `invalidation.go` and tests to match new API

#### 0.3 datasource Package
- [ ] Fix build errors in `datasource.go` and `datasource_test.go`
- [ ] Implement proper connection pooling with pgx
- [ ] Add read/write split support

#### 0.4 kafka Package
- [ ] Fix build errors; implement producer/consumer with sarama
- [ ] Add exactly-once semantics support
- [ ] Implement consumer group management

#### 0.5 notifier Package
- [ ] Fix build errors; implement notification senders (email, SMS, push)
- [ ] Add template rendering
- [ ] Implement retry/backoff

#### 0.6 scheduling Package
- [ ] Fix build errors; implement Cron scheduler with distributed lock
- [ ] Add job registration, execution, monitoring
- [ ] Integrate with platform-lib lock package

#### 0.7 secrets Package
- [ ] Fix build errors in `env_store.go`, `secretsmanager.go`
- [ ] Complete AWS Secrets Manager backend
- [ ] Add Vault backend stub
- [ ] Implement secret rotation hooks

#### 0.8 storage Package
- [ ] Fix import cycle in `storage_test_external.go` (move to internal test or rename)
- [ ] Add missing constructors for S3/CloudFront clients in test
- [ ] Implement `CloudFrontInvalidator` and `S3Uploader` interfaces

#### 0.9 Cross-Cutting Platform-Lib
- [ ] `aws/`: Implement ~26 typed AWS service clients (S3, CloudFront, DynamoDB, SQS, SNS, SES, KMS, etc.)
- [ ] `config/`: Ensure `Load`/`MustLoad` works with YAML + env overrides across all services
- [ ] `event/`: Complete `PlatformEventPublisher`, domain events, outbox publisher wiring
- [ ] `outbox/`: Verify `SQLRepository`, `Relay`, `RetentionService`, `PublisherFunc` all compile
- [ ] `saga/`: Verify `Coordinator`, `MemoryRepository`, `StepDefinition` complete
- [ ] `security/`: Complete JWT middleware, validator, password hasher

**Exit Criteria:** `cd services/platform-lib && GOWORK=off go build -buildvcs=false ./... && GOWORK=off go vet -buildvcs=false ./... && GOWORK=off go test -buildvcs=false ./...` → all green

---

### PHASE 1: PER-SERVICE FOUNDATION (Week 2)
**Goal:** Add config loader + JWT authz to all 5 services (copy gateway pattern)

#### 1.1 Config Loader (All Services)
- [ ] **Identity**: Add `internal/config/config_loader.go` using platform-lib `config.Load`
- [ ] **Catalog**: Add `internal/config/config_loader.go`
- [ ] **Commerce**: Add `internal/config/config_loader.go`
- [ ] **Engagement**: Add `internal/config/config_loader.go`
- [ ] **Admin**: Add `internal/config/config_loader.go`
- [ ] Each service: wire in `cmd/*/main.go` → `cfg := config.MustLoad()`

#### 1.2 JWT Authorization Middleware (All Services)
- [ ] **Identity**: Add `internal/middleware/authorization.go` using platform-lib `security.JWTMiddleware`
- [ ] **Catalog**: Add JWT middleware + role-based route protection
- [ ] **Commerce**: Add JWT middleware + ownership checks (order/restaurant)
- [ ] **Engagement**: Add JWT middleware + social/resource ownership
- [ ] **Admin**: Add JWT middleware + ADMIN role gating

#### 1.3 Environment Configuration
- [ ] Create `.env.example` per service with all required variables
- [ ] Document: `DATABASE_URL`, `JWT_PRIVATE_KEY`, `JWT_PUBLIC_KEY`, `REDIS_URL`, `KAFKA_BROKERS`, `ELASTICSEARCH_URL`, `AWS_REGION`, `PUSH_FCM_ENDPOINT`, `PUSH_APNS_ENDPOINT`, `EMBEDDING_MODEL`

**Exit Criteria:** All 5 services build with config + JWT; no compile errors

---

### PHASE 2: IDENTITY SERVICE — COMPLETE (Weeks 3-4)
**Goal:** 100% Java parity — 67 Java files → 131 Go routes

#### 2.1 Controllers (Add Missing)
- [ ] `CustomerFavoritesController` — Get/Add/Remove favorites
- [ ] `CustomerConsentController` — GDPR consent management
- [ ] `CustomerSelfController` — Self-service profile, delete account
- [ ] `CustomerAccountController` — Account management (email/phone/password)
- [ ] `AdminUserInternalController` — Internal admin user ops
- [ ] `ComplianceController` — GDPR export/delete cascade
- [ ] `TenantController` — Tenant CRUD, membership plans
- [ ] `AffiliateController` — Affiliate codes, referrals, stats
- [ ] `JwksController` — Real RSA key rotation + JWKS endpoint
- [ ] `KeyRotationController` — Automated key rotation scheduler
- [ ] `PlatformController` — Platform-level health/version

#### 2.2 Services (Complete Implementation)
- [ ] `RegisterService` — Full registration flow (email verify, password policy)
- [ ] `RevokeAccessEpochService` — Redis-backed epoch revocation
- [ ] `TotpAdminService` — TOTP MFA admin operations
- [ ] `AffiliateService.GetStats` — Referral analytics
- [ ] `EventPublisher` — Outbox-backed domain events (user.created, password.changed, etc.)
- [ ] `RsaSigningKeys` — Load/rotate/persist RSA keys from config/secrets

#### 2.3 SQL Repositories (14 Remaining — Zero Stubs)
- [ ] `AdminRepository` — Admin user queries
- [ ] `RefreshTokenRepository` — Token storage + revocation
- [ ] `PasswordResetTokenRepository` — Reset token lifecycle
- [ ] `DeviceTokenRepository` — Push device tokens
- [ ] `ApiKeyRepository` — API key management
- [ ] `TenantRepository` — Tenant CRUD
- [ ] `MembershipPlanRepository` — Plan definitions
- [ ] `CustomerMembershipRepository` — User subscriptions
- [ ] `AffiliateCodeRepository` — Affiliate codes
- [ ] `AffiliateReferralRepository` — Referral tracking
- [ ] `ConsentRecordRepository` — GDPR consent audit
- [ ] `FavoriteRestaurantRepository` — User favorites
- [ ] `RestaurantOwnerRepository` — Ownership mapping
- [ ] `DeliveryAgentRepository` — Agent profiles
- [ ] `CustomerNotificationPreferenceRepository` — Notification prefs
- [ ] `AuditEventRepository` — Audit trail
- [ ] `FraudEventRepository` — Fraud signals

#### 2.4 Security & Config
- [ ] `SecurityConfig` — Spring Security equivalent (CORS, CSRF, headers)
- [ ] Wire config loader in `main.go`
- [ ] Wire JWT middleware in router

**Exit Criteria:** Identity builds/tests green; all 131 routes wired; 0 stub repos in request path

---

### PHASE 3: CATALOG SERVICE — COMPLETE (Weeks 5-7)
**Goal:** 100% Java parity — 205 Java files → 183 Go routes

#### 3.1 Controllers (19 Missing)
- [ ] `InternalRestaurantController` — Internal service-to-service
- [ ] `AdminRestaurantController` — Admin restaurant management
- [ ] `RestaurantOwnerController` — Owner self-service
- [ ] `TenantController` — Tenant management
- [ ] `MenuCategoryController` — Full CRUD (create/read/update/delete/list)
- [ ] `MenuCategoryCompatController` — Legacy compatibility
- [ ] `MenuOpsController` — Availability toggle, bulk ops
- [ ] `MenuBulkController` — Bulk import/export
- [ ] `InternalMenuController` — Internal menu queries
- [ ] `MenuVersionPreviewController` — Version preview/publish
- [ ] `ReviewMenuItemController` — Menu item reviews
- [ ] `DynamicPricingController` — `/pricing` endpoint
- [ ] `InventoryAlertController` — Low stock alerts
- [ ] `InventoryStockReservationController` — Stock reservations
- [ ] `ExperimentAdminController` — A/B experiment management
- [ ] `PromotionEvaluateController` — Promotion evaluation
- [ ] `FeedController` — Restaurant feed
- [ ] `SurpriseMeController` — Discovery endpoint
- [ ] `PublicBrowseController` — Public catalog browse
- [ ] `RecommendationController` — Personalized recommendations

#### 3.2 Services (25 Missing/Complete)
- [ ] `PromotionEngine` — Rule evaluation, stacking, eligibility
- [ ] `PromotionAdmin` — Admin promo CRUD
- [ ] `StockReservationService` — Reservation lifecycle (hold/confirm/release)
- [ ] `ExperimentAssignmentService` — Bucket assignment, exposure tracking
- [ ] `RestaurantAdminService` — Admin restaurant ops
- [ ] `RestaurantDashboardService` — Owner dashboard metrics
- [ ] `RestaurantBusyService` — Real-time busy status
- [ ] `TenantService` — Tenant isolation, config
- [ ] `LocationService` — Geo queries, haversine, delivery zones
- [ ] `MenuSearchService` — Full-text + faceted search
- [ ] `OptimizedSearchService` — Cached/trie-accelerated search
- [ ] `SearchSyncProjection` — ES sync projection (in-memory + ES backend)
- [ ] `RecommendationQueryService` — Collaborative/time-aware/feed-rank
- [ ] `TrieAutocompleteService` — Prefix autocomplete
- [ ] `MenuVersionService` — Version create/preview/publish/rollback
- [ ] `ReviewModerationService` — Moderate, approve, reject
- [ ] `RestaurantQueryService` — Complex queries (geo, cuisine, rating, hours)
- [ ] `CatalogAwsService` — S3 image upload, CloudFront invalidation
- [ ] `PersonalizationService` — User preference learning
- [ ] `PromoBannerAdminService` — Banner CRUD, scheduling

#### 3.3 Entities
- [ ] `Tenant` — Multi-tenant isolation
- [ ] Search projection entities (ES documents)

#### 3.4 Repositories (SQL + Search)
- [ ] `CustomizationChoiceRepository` / `CustomizationOptionRepository`
- [ ] `TenantRepository`
- [ ] `SearchRepository` — ES-backed

#### 3.5 Mappers, Events, ES Clients
- [ ] `RestaurantMapper` — Domain ↔ DTO
- [ ] `ImageUrlResolver` — CloudFront URL signing
- [ ] Domain event publishers (restaurant.created, menu.updated, etc.)
- [ ] Elasticsearch typed clients (index, search, bulk)

#### 3.6 Config & Security
- [ ] Wire config loader + JWT middleware

**Exit Criteria:** Catalog builds/tests green; all 183 routes wired; 0 stub repos

---

### PHASE 4: COMMERCE SERVICE — COMPLETE (Weeks 8-11)
**Goal:** 100% Java parity — 400 Java files → 228 Go routes

#### 4.1 Controllers (29 Missing)
- [ ] `OrderCancelController` — Cancel with compensation
- [ ] `OrderDetailsController` — Full order view
- [ ] `OrderCursorController` — Cursor-based pagination
- [ ] `CustomerOrderController` — Customer-facing order API
- [ ] `LegacyOrderCompatController` — Batch checkout, idempotent create, cart checkout
- [ ] `OrderGrowthController` — Growth metrics
- [ ] `CouponController` — Coupon CRUD, validate, apply
- [ ] `OrderAdjunctController` — Adjunct items
- [ ] `OrderAssistController` — Customer assist
- [ ] `OrderOpsController` — Restaurant operations
- [ ] `OrderStreamController` — SSE order updates
- [ ] `DisputeController` — Dispute management
- [ ] `InternalOrderController` — Internal service API
- [ ] `AdminOrderInternalController` — Admin order ops
- [ ] `DeliveryTruthAliasController` — Delivery truth
- [ ] `PaymentGetController` — Payment lookup
- [ ] `PaymentWalletController` — Wallet balance, topup, withdraw
- [ ] `PaymentInternalController` — Internal payment API
- [ ] `PaymentOperationsController` — Refund, capture, void
- [ ] `PaymentWebhookController` — Gateway webhooks
- [ ] `DeliveryPaymentController` — COD, wallet payments
- [ ] `DeliveryAdminZoneController` — Zone management
- [ ] `DeliveryCityInternalController` — City config
- [ ] `DeliveryRiderSelfController` — Rider app API
- [ ] `DeliveryRiderWalletController` — Rider earnings
- [ ] `DeliveryServiceabilityController` — Zone serviceability check

#### 4.2 Services (60 Missing/Complete)
- [ ] `CouponService` — Lifecycle, validation, usage tracking
- [ ] `OrderInvoiceService` — PDF generation, delivery
- [ ] `OrderReorderService` — One-click reorder
- [ ] `OrderAssistService` — Customer support actions
- [ ] `OrderArchiveService` — Archive/restore
- [ ] `AsyncOrderCreateService` — Async order creation
- [ ] `OrderCreateIdempotencyService` — Idempotency keys
- [ ] `StuckOrderSweepService` — Recovery of stuck orders
- [ ] `SubscriptionSchedulerService` — Recurring orders
- [ ] `PaymentSagaEventConsumer` — Saga event handling
- [ ] `SagaOutcomeService` — Saga result processing
- [ ] `SocialOrderService` — Social features on orders
- [ ] `AutoRefundService` — Automatic refund rules
- [ ] `CodWalletService` — Cash on delivery wallet
- [ ] `InternalPaymentService` — Internal payment ops
- [ ] `OrderAmountResolver` — Dynamic pricing resolution
- [ ] `RiderEarningService` — Earnings calculation
- [ ] `SettlementAutomationService` — Batch settlements
- [ ] `EtaService` — ETA calculation (OSRM integration)
- [ ] `RiderProximityMatcher` — Rider assignment
- [ ] `RiderOpsService` — Rider management
- [ ] `DeliveryOpsService` — Delivery orchestration
- [ ] Distance calculators (Haversine, OSRM, Google Maps)

#### 4.3 Entities (19 Missing)
- [ ] `Coupon`, `CouponUsage`
- [ ] `GiftOrder`, `GroupOrderMember`
- [ ] `OrderDeliveryProof`, `OrderEtaSnapshot`, `OrderInvoice`
- [ ] `AgentCodWallet`, `CodWalletLedger`
- [ ] `CommissionTier`, `RiderEarning`
- [ ] `AgentActiveLoad`, `AgentShift`
- [ ] `CityConfig`, `DeliveryZone`
- [ ] `RiderDeliveryBatch`, `RiderDeliveryBatchOrder`
- [ ] `RiderLocationUpdate`, `ZoneSurgeRule`

#### 4.4 SQL Repositories (Zero Stubs)
- [ ] All entity repositories with proper pgx/sqlc queries
- [ ] Transaction management for saga steps

#### 4.5 Mappers, Events, Saga
- [ ] Domain mappers (OrderMapper, PaymentMapper, etc.)
- [ ] Event publishers (order.created, payment.completed, etc.)
- [ ] Saga step executors (reserve_stock, charge_payment, assign_rider, etc.)
- [ ] Outbox relay wired in `main.go`

#### 4.6 Config & Security
- [ ] Wire config loader + JWT middleware + ownership checks

**Exit Criteria:** Commerce builds/tests green; all 228 routes wired; 0 stub repos; saga/outbox functional

---

### PHASE 5: ENGAGEMENT SERVICE — COMPLETE (Weeks 12-14)
**Goal:** 100% Java parity — 304 Java files → 108 Go routes

#### 5.1 Controllers (8 Missing)
- [ ] `PostDeleteController` — Delete posts + comments
- [ ] `OrderFromPostController` — Convert post to order
- [ ] `ChatSessionsController` — Session CRUD, attachments
- [ ] `ChatBotSSEController` — Bot streaming responses
- [ ] `FraudCasesController` — Fraud case management
- [ ] `GrowthLoyaltyReferralController` — Loyalty/referral endpoints
- [ ] `LoyaltySelfController` — Customer loyalty dashboard
- [ ] `NotificationTestController` — Test notification sends
- [ ] `LiveStreamSSEController` — Live streaming
- [ ] `ReferralController` — 13 referral endpoints
- [ ] `SupportChatController` — Support chat sessions
- [ ] `FraudAlertController` — Fraud alerts
- [ ] `SurveyRatingsController` — Ratings/trending
- [ ] `ChatWebSocketController` — Real-time chat

#### 5.2 Services (47 Missing/Complete)
- [ ] **AI Tools (16)**: Embedding generation, vector search, knowledge retrieval, order lookup, refund tracking, support bot, trending dishes, post conversion, like counter, realtime consumer, realtime relay, realtime replay, SSE bridge
- [ ] `SocialService.LikeCounter` / `LikeSync` — Distributed like counting
- [ ] `SocialService.PostOrderConversion` — Post-to-order with idempotency
- [ ] `GrowthService.LoyaltyReconciliation` — Points reconciliation
- [ ] `GrowthService.ReferralTracking` — 13 referral flows
- [ ] `RealtimeService.RedisRelay` — Redis pub/sub fanout
- [ ] `RealtimeService.ReplayStore` — Message replay
- [ ] `RealtimeService.SSEBridge` — HTTP→SSE bridge
- [ ] `RealtimeService.Heartbeat` — Connection health
- [ ] `SurveyService.TrendingDish` — Trending computation
- [ ] `FraudService.ScoringEngine` — Rule-based scoring
- [ ] `FraudService.AttachmentValidator` — Content validation
- [ ] `NotificationService.RealSenders` — Email/SMS/Push
- [ ] `SupportChatService.AttachmentService` — File uploads

#### 5.3 Entities
- [ ] `PostOrderConversion`, `TrendingDish`
- [ ] Complete `SocialPost`, `DeliverySurvey`, `ReferralRecord`

#### 5.4 SQL Repositories (~20)
- [ ] All social, growth, notification, fraud, chat, survey repositories

#### 5.5 Events, Feed, Cache
- [ ] Domain events (post.created, like.added, referral.completed, etc.)
- [ ] Feed aggregation
- [ ] Cache invalidation (platform-lib)

#### 5.6 Config & Security
- [ ] Wire config loader + JWT middleware

**Exit Criteria:** Engagement builds/tests green; all 108 routes wired; 0 stub repos; AI/realtime functional

---

### PHASE 6: ADMIN SERVICE — COMPLETE (Weeks 15-16)
**Goal:** 100% Java parity — 155 Java files → 103 Go routes

#### 6.1 Controllers (13 Missing)
- [ ] `AdminController` — Route wiring (audit-trail, fraud-alerts, flag-fraud, restaurant-stats)
- [ ] `AdminGrowthController` — Growth metrics
- [ ] `ExperimentAdminController` — Experiment exposures
- [ ] `FeatureFlagController` — Flag CRUD, rollout
- [ ] `ChurnAdminController` — Churn analytics
- [ ] `ComplianceSignedExportController` — Signed GDPR exports
- [ ] `CustomerComplianceController` — Customer compliance
- [ ] `AnalyticsExportCSVController` — CSV exports
- [ ] `AdminOpsController` — Consent, metering, fraud stats, experiment assignment
- [ ] `AdminUserOpsController` — Admin user management
- [ ] `AdminPromotionController` — Promo admin
- [ ] `AdminOperationsController` — Operational endpoints
- [ ] `FraudScoringController` — Rule-based scoring
- [ ] `SupportTicketAdminController` — Ticket management
- [ ] `DisputeAdminController` — Dispute resolution
- [ ] `DlqManagementController` — DLQ reprocessing

#### 6.2 Services (22 Missing/Complete)
- [ ] `AnalyticsExportService` — Report generation
- [ ] `ChurnService` — Churn prediction
- [ ] `ConsentService` — Consent management
- [ ] `DataExportService` — GDPR exports
- [ ] `DataRetentionService` — Retention policies
- [ ] `FeatureFlagService` — Flag evaluation, bucket rollout
- [ ] `ExperimentAssignmentService` — Exposure tracking
- [ ] `FraudRiskScoringService` — Scoring engine
- [ ] `FraudAnalyticsService` — Fraud dashboards
- [ ] `ApiKeyService` — API key lifecycle
- [ ] `TenantMeteringService` — Usage metering
- [ ] `DisputeResolutionService` — Dispute workflow
- [ ] Complete: `AdminQueryService`, `AuditService`, `SupportTicketService`

#### 6.3 Entities
- [ ] `ChurnScore`, `AnalyticsExportTask`, `ExperimentExposure`
- [ ] `ApiKey`, `FeatureFlag`, `FraudReviewAction`
- [ ] `DataExportRequest`, `ConsentRecord`, `Dispute`
- [ ] Complete: `AuditEvent`, `RestaurantOrderStat`

#### 6.4 Repositories, Events, Kafka-DLQ, AWS, DB
- [ ] All repositories
- [ ] Kafka DLQ consumers
- [ ] AWS integrations (AdminAwsService)
- [ ] Event publishers

#### 6.5 Config & Security
- [ ] Wire config loader + JWT middleware + ADMIN role gating

**Exit Criteria:** Admin builds/tests green; all 103 routes wired; 0 stub repos; DLQ/CQRS functional

---

### PHASE 7: GATEWAY SERVICE — COMPLETE (Week 17)
**Goal:** 100% filter coverage — 51 Java files → full route table

#### 7.1 Filters (8 Missing)
- [ ] `RedisRateLimitFilter` — Distributed rate limiting (Lua script)
- [ ] `AccountLockoutFilter` — Lua-based lockout (login-lockout)
- [ ] `CacheWriteOnMissFilter` — Cache-aside write on miss
- [ ] `FeatureFlagsPubSubFilter` — Real-time flag updates via Redis pub/sub
- [ ] `KillSwitchFilter` — Emergency route disable
- [ ] `SSEUriRewriteFilter` — SSE path normalization
- [ ] `SecureCookieRewriteFilter` — Cookie security attributes
- [ ] `ResponseSizeLimitFilter` — 413 on oversized responses (done)
- [ ] `CorsDedupeFilter` — CORS header deduplication
- [ ] `HedgingFilter` — Request hedging (probabilistic secondary)
- [ ] `StreamingValidationFilter` — SSE/WS frame validation
- [ ] `UpstreamErrorMappingFilter` — Error code normalization
- [ ] `ApiVersionDeprecationFilter` — Version sunset headers
- [ ] `MTLSFilter` — mTLS client cert validation

#### 7.2 Infrastructure
- [ ] Wire dead Redis client (dual-pool for SSE)
- [ ] Complete route table (all 5 services + versions)
- [ ] Health/readiness endpoints

#### 7.3 Config & Security
- [ ] Config loader (done) + JWT validator (done)

**Exit Criteria:** Gateway builds/tests green; all filters functional; full route table active

---

### PHASE 8: PLATFORM-LIB DEPTH — COMPLETE (Weeks 18-20)
**Goal:** Production-ready platform-lib — all 45 packages green

#### 8.1 AWS Clients (~26 Services)
- [ ] S3, CloudFront, DynamoDB, SQS, SNS, SES, KMS, Secrets Manager
- [ ] EventBridge, Step Functions, Lambda, ECS, CloudWatch, X-Ray
- [ ] STS, IAM, Cognito, API Gateway, AppSync, Amplify
- [ ] Bedrock, Rekognition, Textract, Comprehend, Translate
- [ ] Typed clients with retry, circuit breaker, metrics

#### 8.2 Storage
- [ ] `CloudFrontInvalidator` — Path/cache invalidation
- [ ] `S3Uploader` — Multipart upload, presigned URLs
- [ ] CDN cache control headers

#### 8.3 Security/Authz
- [ ] Complete `Authorizer` with expression language
- [ ] Resource-based policies (Admin, Analytics, Support roles)
- [ ] Policy evaluation cache

#### 8.4 Cache Invalidation
- [ ] `Invalidate` / `InvalidatePrefix` / `InvalidateAll` — wired to Redis
- [ ] `CacheInvalidationAspect` — AOP-style invalidation

#### 8.5 Scheduling
- [ ] `CronScheduler` — Distributed cron with leader election
- [ ] `DistributedLock` — Redis-based lock (Redlock)

#### 8.6 Secrets
- [ ] `EnvStore`, `FileStore` — done
- [ ] `AWSSecretsManagerStore` — complete
- [ ] `VaultStore` — stub interface
- [ ] Secret rotation callbacks

#### 8.7 Datasource
- [ ] Read/write split
- [ ] Connection pool tuning
- [ ] Migration runner (Flyway equivalent)

#### 8.8 Kafka
- [ ] Exactly-once producer
- [ ] Consumer group management
- [ ] Schema registry integration (Avro/Protobuf)
- [ ] Dead letter handling

#### 8.9 Notifier
- [ ] Email (SMTP/SES), SMS (Twilio/SNS), Push (FCM/APNs)
- [ ] Template engine (Go templates)
- [ ] Retry with exponential backoff

**Exit Criteria:** All 45 platform-lib packages build/test/vet green

---

### PHASE 9: CROSS-CUTTING INTEGRATION (Weeks 21-22)

#### 9.1 Outbox Consumers (All Services)
- [ ] Identity: Wire `outbox.NewRelay` + consumers (user events)
- [ ] Catalog: Wire relay + consumers (restaurant/menu events)
- [ ] Commerce: Wire relay + consumers (order/payment events) — partially done
- [ ] Engagement: Wire relay + consumers (social/growth events)
- [ ] Admin: Wire relay + consumers (audit/fraud events)

#### 9.2 Observability
- [ ] Prometheus `/metrics` on all 6 services (identity, catalog, commerce, engagement, admin, gateway)
- [ ] Zap structured logging (request_id, trace_id, user_id)
- [ ] Health/readiness endpoints
- [ ] Distributed tracing (OpenTelemetry)

#### 9.3 Config Externalization
- [ ] All env-specific config via `config.yaml` + env overrides
- [ ] Config validation at startup
- [ ] Secrets via platform-lib secrets backends

**Exit Criteria:** Outbox relay running in all services; metrics exposed; config fully externalized

---

### PHASE 10: VALIDATION & CUTOVER (Weeks 23-24)

#### 10.1 Contract Tests (Pact)
- [ ] Run `tests/contract/` (4 consumer contract files) against real Go providers
- [ ] Block merge on contract failure
- [ ] Verify provider states

#### 10.2 Load Tests (k6)
- [ ] Run `k6 run tests/load/k6_script.js` at 2× peak (200 VUs)
- [ ] Thresholds: p95 < 500ms, p99 < 1s, error rate < 1%
- [ ] Run `k6 run tests/load/k6-scenarios.js` for specific flows

#### 10.3 Strangler-Fig Cutover
- [ ] Gateway route % shift: 0% → 10% → 50% → 100% Go
- [ ] Parallel run with shadow traffic
- [ ] Monitor error rates, latency, business metrics
- [ ] Decommission Java services

**Exit Criteria:** Contract tests pass; load tests pass; 100% traffic on Go; Java decommissioned

---

## 3. DEFINITION OF DONE (100% BUSINESS LOGIC)

| Criterion | Target |
|-----------|--------|
| Route parity (Java ↔ Go) | 0 gaps |
| Stub repositories in request path | 0 |
| Build (`go build`) | Green (7/7 modules) |
| Vet (`go vet`) | Clean (7/7 modules) |
| Tests (`go test`) | Green (7/7 modules, ~150 test files) |
| JWT authz on every route | Yes |
| Config externalized (YAML + env) | Yes |
| Outbox/event/saga functional | Yes |
| Metrics endpoints (`/metrics`) | 6/6 services |
| Contract tests (Pact) | Pass |
| Load tests (k6) | Pass thresholds |
| Java decommissioned | Yes |

---

## 4. FILE COUNT TRACKING

| Service | Java Files | Go Files (Current) | Go Files (Target) | Coverage |
|---------|-----------|-------------------|------------------|----------|
| platform-lib | 455 | 45 | ~120 | 38% |
| identity | 149 | 78 | ~131 | 52% |
| catalog | 205 | 34 | ~183 | 17% |
| commerce | 400 | 34 | ~228 | 9% |
| engagement | 304 | 55 | ~108 | 18% |
| admin | 155 | 42 | ~103 | 27% |
| gateway | 51 | 29 | ~50 | 57% |
| **TOTAL** | **1,719** | **407** | **~923** | **24%** |

> Note: Go is ~3-5x more concise than Java. File ratio understates coverage. Target Go files represent behavioral equivalence, not 1:1 mapping.

---

## 5. EXECUTION COMMANDS

```bash
# Verify all modules green
for d in platform-lib identity catalog commerce engagement admin gateway; do
  (cd services/$d && GOWORK=off go build -buildvcs=false ./... && GOWORK=off go vet -buildvcs=false ./... && GOWORK=off go test -buildvcs=false ./...) 2>&1 | tail -3
done

# Parity audit (route gaps)
./scripts/parity_audit.sh

# Contract tests
go test ./tests/contract/...

# Load test
k6 run tests/load/k6_script.js

# Full build verification
./scripts/verify_all_green.sh
```

---

## 6. TIMELINE SUMMARY

| Week | Phase | Focus |
|------|-------|-------|
| 1 | 0 | Platform-lib stabilization (10 failing packages) |
| 2 | 1 | Config loader + JWT authz (5 services) |
| 3-4 | 2 | Identity complete (14 repos, 11 controllers, 6 services) |
| 5-7 | 3 | Catalog complete (19 controllers, 25 services, entities, ES) |
| 8-11 | 4 | Commerce complete (29 controllers, 60 services, 19 entities, saga) |
| 12-14 | 5 | Engagement complete (8 controllers, 47 services, AI/realtime) |
| 15-16 | 6 | Admin complete (13 controllers, 22 services, DLQ/CQRS) |
| 17 | 7 | Gateway complete (14 filters, full route table) |
| 18-20 | 8 | Platform-lib depth (AWS, storage, authz, scheduling, secrets, datasource, kafka, notifier) |
| 21-22 | 9 | Cross-cutting (outbox consumers, observability, config) |
| 23-24 | 10 | Validation & cutover (contract, load, strangler-fig) |

**Total: ~24 weeks (6 months) to 100% business logic + production cutover**

---

## 7. KEY ARCHITECTURAL DECISIONS

1. **Framework**: Go Fiber v2 (fast, Express-like, middleware chain)
2. **Database**: pgx + sqlc (type-safe SQL, no ORM)
3. **Messaging**: Sarama (Kafka), Redis pub/sub (realtime)
4. **Search**: Elasticsearch Go client (catalog)
5. **Config**: platform-lib `config.Load` (YAML + env overrides)
6. **Auth**: platform-lib `security.JWTMiddleware` (RSA + HMAC)
7. **Observability**: Prometheus + Zap + OpenTelemetry
8. **Testing**: testify (unit), testcontainers-go (integration), Pact (contract), k6 (load)
9. **Deployment**: Docker multi-stage, Kubernetes, strangler-fig via Gateway

---

## 8. RISK MITIGATION

| Risk | Mitigation |
|------|------------|
| Platform-lib API churn | Stabilize Phase 0 first; version interfaces |
| Java/Go parity gaps | Automated parity audit script; contract tests |
| Team Go expertise | Pair programming; code reviews; 4-week ramp |
| Data consistency | Dual-write during transition; reconciliation jobs |
| External backend availability | In-memory stubs for dev; Testcontainers for CI |
| Migration timeline | Incremental per-service; independent deployability |

---

**This master plan consolidates all migration documents (MIGRATION_100_PERCENT_TODO_v6, MIGRATION_JAVA_TO_GO, MIGRATION_100_PERCENT_BUSINESS_LOGIC_REMAINING, etc.) into a single authoritative source for driving 100% business logic coverage across all 7 Go Fiber services.**

**Next immediate action:** Start Phase 0 — fix platform-lib 10 failing packages.
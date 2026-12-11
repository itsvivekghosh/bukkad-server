# Technical Migration Completion Roadmap
## 100% Java → Go Fiber Migration - Complete Coverage Plan

**Document Version:** 2.0  
**Date:** 2026-12-11  
**Classification:** Internal - Technical Planning  
**Current Migration Status:** ~65% Complete → **Target: 100%**  
**Baseline Commit:** 8a097534 (1,716 Java files, 106 controllers, 445 endpoints)

---

## Table of Contents

1. [Gap Analysis](#1-gap-analysis) - Complete inventory of all 130+ missing endpoints
2. [Dependency Mapping](#2-dependency-mapping) - Interdependencies & critical path
3. [Risk Assessment & Mitigation](#3-risk-assessment--mitigation) - 10 risks with contingencies
4. [Execution Framework](#4-execution-framework) - 14 sprints, validation gates, sign-offs
5. [Rollback Procedures](#5-rollback-procedures) - Phase-specific rollback with RTOs

---

## 1. Gap Analysis

### 1.1 Executive Gap Summary

| Phase | Domain | Weight | Current | Gap | Endpoints Missing | Effort (PW) |
|-------|--------|--------|---------|-----|-------------------|-------------|
| 0 | Platform-Lib Foundation | 15% | 60% | 40% | 39 AWS clients + 7 components | 6 |
| A | Identity Service | 15% | 55% | 45% | 25 endpoints (8 controllers) | 8 |
| B | Catalog Service | 15% | 45% | 55% | 42 endpoints (19 controllers) | 10 |
| C | Commerce Service | 20% | 40% | 60% | 58 endpoints (23 controllers) + 30 entities | 14 |
| D | Engagement Service | 10% | 50% | 50% | 28 endpoints (8 controllers) + 16 AI tools | 8 |
| E | Admin Service | 10% | 70% | 30% | 22 endpoints (6 controllers) | 6 |
| F | Gateway Service | 10% | 30% | 70% | 15 middleware + route table | 5 |
| G | Gap Services | 5% | 70% | 30% | Notification senders + wiring | 3 |
| **TOTAL** | | **100%** | **~65%** | **43%** | **~230 endpoints + 30 entities + 16 AI tools** | **60** |

---

### 1.2 Detailed Gap Inventory by Technical Domain

#### 1.2.1 Phase 0: Platform-Lib Foundation (15% weight, 40% gap)

| # | Component | Current State | Target State | Missing Artifacts | Files to Create |
|---|-----------|---------------|--------------|-------------------|-----------------|
| 1 | **AWS Typed Clients** | 39 `Client interface{}` placeholders | 39 fully-typed clients with CRUD | `StepFunctionsClient`, `ServiceCatalogClient`, `ConfigServiceClient`, `DAXClient`, `OpenSearchServerlessClient`, `FirehoseClient`, `PipesClient`, `XRayClient`, `BackupClient` + 30 others | 39 files in `platform/aws/` |
| 2 | **S3 Storage Backend** | Local/Memory/CloudFront only | S3 + Local + Memory factory | `S3Storage` struct, multipart upload, presigned URLs, lifecycle policies, SSE | `platform/storage/s3_storage.go` |
| 3 | **Cache Invalidation** | Stubs only | Redis pub/sub pattern | `InvalidatePattern(ctx, pattern)`, `CacheInvalidationListenerStarter`, subscriber registration | `platform/cache/invalidation.go` |
| 4 | **Scheduling (Lock + Cron)** | Lock works, cron inert | Distributed lock + robfig/cron | Cron parser, task persistence, leader election, missed run catch-up | `platform/scheduler/scheduler.go` |
| 5 | **Datasource RW + Sharding** | ReadReplicaRoutingDataSource broken | Context-aware routing + consistent hashing | `ReadReplicaRoutingDataSource` fix, `ShardRouter` with rendezvous hashing, `DynamicHikariPoolConfig` | `platform/datasource/datasource.go`, `platform/datasource/shard_router.go` |
| 6 | **Kafka Exactly-Once** | No transactional producer | Transactional producer + rebalance hooks + lag logger | `TransactionalProducer` (sarama), `ConsumerGroupHandler` rebalance callbacks, `KafkaLagLogger` | `platform/kafka/exactly_once.go` |
| 7 | **Notifier + Secrets** | No-op senders, Env/File only | Twilio/Email/Webhook + Resilient (CB+Retry) + Vault/AWS backends | `TwilioSmsSender`, `ResilientNotificationChannel`, `VaultBackend`, `AWSSecretsManagerBackend` | `platform/notifier/notifier.go`, `platform/secrets/secrets.go` |

**Total Files:** ~50 files across `platform/`  
**Acceptance:** All 39 AWS clients pass contract tests vs LocalStack; S3 multipart >100MB; Cache pub/sub integration; Lock leader failover <5s; 10k QPS load test; Jepsen-style Kafka test; Vault integration

---

#### 1.2.2 Phase A: Identity Service (15% weight, 45% gap) — **25 endpoints / 8 controllers**

| Controller | Java Endpoints | Go Status | Missing Methods to Implement |
|------------|----------------|-----------|------------------------------|
| `IdentityController` (Auth) | 13 | 7 done | **Register, Login, Refresh, Logout, ForgotPassword, ResetPassword, VerifyEmail, VerifyMFA, ChangePassword, EnrollTOTP, ConfirmTOTP** |
| `CustomerSelfController` | 9 | 3 done | **Addresses CRUD, Referral, Favorites CRUD** |
| `CustomerController` | 5 | 1 done | **Favorites CRUD, Consent management** |
| `CustomerAccountController` | 10 | 0 done | **DeviceTokens CRUD, NotificationPrefs CRUD, Membership, Compliance, DataExport** |
| `MembershipController` | 1 | 0 done | **GET /membership/plans** |
| `TenantController` | 6 | 3 done | **Root GET/POST for tenant CRUD, by-domain, verify-domain, features GET/PUT** |
| `AdminUserInternalController` | 6 | 4 done | **2 internal methods** |
| `ComplianceController` | 5 | 0 done | **GDPR consent CRUD, data export, right to erasure** |
| `JwksController` | 2 | 1 done | **GET /.well-known/jwks.json** |
| `KeyRotationController` | 2 | 0 done | **Rotation schedule, manual trigger** |
| `PlatformController` | 2 | 0 done | **Health, version** |
| `AffiliateController` | 6 | ✅ Complete | - |

**Missing Service Methods:**
- `RefreshTokenService.revokeAccessEpoch`
- `TotpService` admin path
- `AffiliateService.getStats`
- `IdentityEventPublisher` (outbox wiring for CustomerRegistered, CustomerLoggedIn, PasswordReset, etc.)
- `RsaSigningKeys` load from config
- `CustomUserDetailsService.LoadUserByUsername`
- `DevAdminBootstrap`

**Missing Entities:** `RefreshToken`, `ApiKey`, `ConsentRecord`, `Tenant`, `AffiliateCode`, `CustomerAddress`, `CustomerFavorite`

**Files:** ~35 files in `services/identity/` (models, repository, service, handler, main.go wiring)

---

#### 1.2.3 Phase B: Catalog Service (15% weight, 55% gap) — **42 endpoints / 19 controllers**

| Java Controller | Endpoints | Go Status | Missing Endpoints |
|-----------------|-----------|-----------|-------------------|
| `AdminRestaurantController` | 8 | ✅ in admin group | - |
| `AutocompleteController` | 3 | ✅ | - |
| `CuisineController` | 4 | ⚠️ Partial | **POST /cuisines** |
| `DynamicPricingController` | 6 | ⚠️ Partial | **GET, DELETE /{ruleId}** |
| `ExperimentAdminController` | 8 | ✅ | - |
| `FeedController` | 5 | ✅ | - |
| `InternalMenuController` | 1 | ❌ **Missing** | GET /snapshot |
| `InternalRestaurantController` | 1 | ❌ **Missing** | GET /{restaurantId}/owner |
| `InventoryAlertController` | 2 | ❌ **Missing** | POST, GET |
| `InventoryStockReservationController` | 5 | ⚠️ Partial | **POST /sync/{menuItemId}** |
| `MenuBulkController` | 1 | ❌ **Missing** | POST |
| `MenuCategoryCompatController` | 8 | ⚠️ Partial | Some pricing endpoints |
| `MenuCategoryController` | 6 | ✅ | - |
| `MenuOpsController` | 16 | ⚠️ Partial | Many endpoints not found |
| `MenuVersionController` | 4 | ✅ | - |
| `PromotionEvaluateController` | 2 | ✅ | - |
| `PublicBrowseController` | 14 | ⚠️ Partial | Some endpoints missing |
| `RecommendationController` | 4 | ❌ **Missing** | All 4: /reorder, /for-you, /time-aware, /feed-rank |
| `RestaurantController` | 12 | ⚠️ Partial | Some endpoints missing |
| `RestaurantOwnerController` | 8 | ⚠️ Partial | Some endpoints missing |
| `ReviewController` | 8 | ⚠️ Partial | Moderate endpoint |
| `SearchController` (restaurant) | 5 | ✅ | - |
| `SearchController` (search) | 5 | ✅ | - |
| `SurpriseMeController` | 1 | ❌ **Missing** | GET /customers/surprise-me |
| `TenantController` | 6 | ⚠️ Partial | Missing GET, PUT, DELETE |

**Consolidation Required:** Merge `catalog_extra.go` + `catalog_extended.go` into `catalog_handler.go` (remove ~50 stub endpoints)

**Missing Services:** `PromotionEngineService`, `StockReservationService`, `ExperimentAssignmentService`, `RestaurantAdminService`, `TenantService`, `MenuSearchService`, `OptimizedSearchService`, `RecommendationQueryService`, `MenuVersionService`, `ReviewService.Moderate`

---

#### 1.2.4 Phase C: Commerce Service (20% weight, 60% gap) — **LARGEST GAP: 58 endpoints / 23 controllers + 30 entities**

| Java Controller | Endpoints | Go Status | Priority |
|-----------------|-----------|-----------|----------|
| `OrderController` | 14 | ⚠️ Stubs | HIGH |
| `CustomerOrderController` | 8 | ⚠️ Partial | HIGH |
| `LegacyOrderCompatController` | 4 | ❌ **Missing** | MEDIUM |
| `OrderGrowthController` | 6 | ⚠️ Stubs | HIGH |
| `OrderAdjunctController` | 4 | ❌ **Missing** | MEDIUM |
| `OrderAssistController` | 4 | ❌ **Missing** | LOW |
| `OrderOpsController` | 8 | ❌ **Missing** | HIGH |
| `OrderStreamController` (SSE) | 3 | ❌ **Missing** | MEDIUM |
| `DisputeController` | 6 | ❌ **Missing** | HIGH |
| `InternalOrderController` | 4 | ❌ **Missing** | LOW |
| `InternalRecommendationController` | 3 | ❌ **Missing** | LOW |
| `AdminOrderInternalController` | 4 | ❌ **Missing** | LOW |
| `CartController` | 8 | ✅ | - |
| `CouponController` | 8 | ✅ | - |
| `GiftCardController` | 6 | ✅ | - |
| `GroupOrderController` | 8 | ✅ | - |
| `SubscriptionController` | 12 | ✅ | - |
| `PaymentController` | 10 | ✅ | - |
| `WalletController` | 8 | ✅ | - |
| `InternalPaymentController` | 4 | ❌ **Missing** | LOW |
| `PaymentOperationsController` | 4 | ❌ **Missing** | MEDIUM |
| `PaymentWebhookController` | 3 | ⚠️ Partial | MEDIUM |
| `DeliveryPaymentController` | 4 | ❌ **Missing** | LOW |
| `AdminZoneController` | 8 | ⚠️ Stubs | HIGH |
| `CityInternalController` | 4 | ❌ **Missing** | LOW |
| `RiderSelfController` | 8 | ❌ **Missing** | HIGH |
| `RiderWalletController` | 6 | ❌ **Missing** | MEDIUM |
| `ServiceabilityController` | 4 | ⚠️ Stubs | HIGH |
| `ServiceabilityCheckController` | 2 | ❌ **Missing** | MEDIUM |
| `DeliveryController` | 8 | ✅ | - |
| `DeliveryTruthAliasController` | 2 | ❌ **Missing** | LOW |
| `SocialSelfCompatController` | 2 | ❌ **Missing** | LOW |

**Router Stubs to Replace (15+):** All hardcoded `return c.JSON(fiber.Map{"coupons": []interface{}{}})` in `router.go`

**Missing Entities (30+):** `Coupon`, `CouponUsage`, `GiftOrder`, `GroupOrderMember`, `OrderDeliveryProof`, `OrderEtaSnapshot`, `OrderInvoice`, `AgentCodWallet`, `CodWalletLedger`, `CommissionTier`, `RiderEarning`, `AgentActiveLoad`, `AgentShift`, `CityConfig`, `DeliveryZone`, `RiderDeliveryBatch`, `RiderDeliveryBatchOrder`, `RiderLocationUpdate`, `ZoneSurgeRule`, `AgentCodWallet`, `CodWalletLedger`, `CommissionTier`, `RiderEarning`, `AgentActiveLoad`, `AgentShift`, `CityConfig`, `DeliveryZone`, `RiderDeliveryBatch`, `RiderDeliveryBatchOrder`, `RiderLocationUpdate`, `ZoneSurgeRule`

**Architecture Fix Required:** Unify dual delivery service (`service.DeliveryService` + `deliverysvc.Service`) via single interface + Strangler Fig migration

---

#### 1.2.5 Phase D: Engagement Service (10% weight, 50% gap) — **28 endpoints / 8 controllers + 16 AI tools**

| Java Controller | Endpoints | Go Status | Missing |
|-----------------|-----------|-----------|---------|
| `ChatBotController` | 5 | ✅ | - |
| `ChatController` | 6 | ❌ **Missing entirely** | 6 endpoints |
| `ChatWebSocketController` | 4 | ✅ | - |
| `FraudController` | 8 | ✅ | - |
| `FraudAlertController` | 6 | ✅ | - |
| `GrowthController` | 8 | ⚠️ Partial | Missing: referral code, apply |
| `LoyaltySelfController` | 6 | ⚠️ Partial | Different endpoint structure |
| `LiveStreamController` | 6 | ✅ | - |
| `NotificationController` | 3 | ❌ **Missing entirely** | 3 endpoints |
| `OrderFromPostController` | 4 | ⚠️ Partial | Path differs |
| `PostController` | 8 | ✅ | - |
| `ReferralController` | 8 | ⚠️ Partial | Missing POST /generate |
| `SupportChatController` | 9 | ❌ **Missing entirely** | 9 endpoints |
| `SurveyController` | 4 | ⚠️ Partial | POST path differs |

**AI Tools (16 services) - COMPLETELY MISSING:**
| Tool | Purpose |
|------|---------|
| `SupportBotService` | AI-powered support responses |
| `IntentClassifier` | Text intent classification |
| `VectorStore` (pgvector) | Semantic search |
| `EmbeddingProvider` | Text embeddings |
| 12 Tool Implementations: | OrderLookup, Refund, SupportTicket, PII Redactor, Knowledge Ingestion, MenuLookup, RestaurantSearch, LoyaltyChecker, FraudChecker, DeliveryTracker, PromotionValidator, SurveyGenerator |

**Missing Services (16):** `LikeCounterManager`, `LikeSyncService`, `PostOrderConversionService`, `OrderFromPostIdempotencyService`, `LoyaltyReconciliationService`, `ReferralTrackingService`, `OrderLiveRelay`, `RedisOrderLiveRelay`, `OrderLiveReplayStore`, `OrderLiveSseBridge`, `SseHeartbeatScheduler`, `OrderLiveEventConsumer`, `TrendingDishService`, `FraudScoringEngine`, `AttachmentValidator`, Real Notification Senders (Twilio/Email/Webhook with ResilientChannel)

---

#### 1.2.6 Phase E: Admin Service (10% weight, 35% gap) — **22 endpoints / 6 controllers**

| Java Controller | Endpoints | Go Status | Missing |
|-----------------|-----------|-----------|---------|
| `AdminController` | 6 | ✅ | - |
| `AdminGrowthController` | 6 | ✅ | - |
| `AdminOpsController` | 6 | ⚠️ Partial | `/analytics`, `/outbox/dlq`, `/outbox/dlq/pending/count` |
| `AdminPromotionController` | 14 | ❌ **Missing** | Campaigns & banners CRUD (8 endpoints) |
| `AdminUserOpsController` | 8 | ⚠️ Partial | `/cities` GET/POST, `/owners/{userId}/verify`, `/agents/{userId}/verify` |
| `AdminOperationsController` | 6 | ✅ | - |
| `AnalyticsExportController` | 4 | ✅ | - |
| `ChurnAdminController` | 4 | ✅ | - |
| `ComplianceController` | 5 | ✅ | - |
| `CustomerComplianceController` | 6 | ⚠️ Partial | Consent path differences |
| `ExperimentAdminController` | 8 | ✅ | - |
| `FeatureFlagController` | 6 | ✅ | - |
| `FraudScoringController` | 4 | ✅ | - |
| `SupportTicketController` | 4 | ⚠️ Partial | POST /tickets, GET /admin/tickets |
| `DisputeController` | 6 | ❌ **Missing** | All 6 endpoints |
| `DlqManagementController` | 3 | ⚠️ Partial | Missing base GET /dlq |

**Action Required:** Delete `admin_missing_handler.go` (38 endpoints returning 501)

---

#### 1.2.7 Phase F: Gateway Service (10% weight, 70% gap) — **15 Middleware + Route Table**

| Middleware | Java | Go Status | Effort |
|------------|------|-----------|--------|
| 1. Redis Rate-Limit (429) | ✅ | ⚠️ Config only | 1 week |
| 2. Account Lockout (Redis Lua) | ✅ | ❌ | 1 week |
| 3. Cache (Redis + write-on-miss) | ✅ | ❌ | 1 week |
| 4. Feature Flags (Redis + pub/sub) | ✅ | ❌ | 1 week |
| 5. Kill Switch | ✅ | ❌ | 3 days |
| 6. SSE URI Rewrite | ✅ | ❌ | 3 days |
| 7. Secure Cookie Rewrite | ✅ | ❌ | 2 days |
| 8. Response Size 413 | ✅ | ❌ | 2 days |
| 9. CORS Dedupe | ✅ | ❌ | 2 days |
| 10. Hedging (register+race) | ✅ | ❌ | 1 week |
| 11. Streaming Validation | ✅ | ❌ | 1 week |
| 12. Upstream Error Mapping | ✅ | ❌ | 3 days |
| 13. API Version Deprecation | ✅ | ❌ | 3 days |
| 14. mTLS | ✅ | ❌ | 1 week |
| 15. Full Route Table | ✅ | ⚠️ Config only | 1 week |

**Dead Code:** Remove `services/gateway/internal/redis/client.go` (unused)

---

#### 1.2.8 Phase G: Gap Services (5% weight, 30% gap)

| Service | Java | Go Status | Gap |
|---------|------|-----------|-----|
| **Tenant HTTP** | 6 endpoints | ✅ Complete | - |
| **Notification Real Senders** | 8 channels | ⚠️ Partial | Channels exist but **not wrapped in `ResilientChannel`** in main.go |
| **Auth Service** | 10 endpoints | ✅ Complete | - |

---

### 1.3 Cross-Cutting Wiring Gaps (12.1-12.5)

| Item | Status | Services Affected |
|------|--------|-------------------|
| **12.1 Dependency Injection** | ✅ All main.go properly wire repos → services → handlers | - |
| **12.2 Auth Middleware Wiring** | ❌ **Partial** - Identity, Admin, Gateway use real JWT; Catalog, Commerce, Engagement, Notification, Tenant use `stubAuthService` or commented auth middleware | Catalog, Commerce, Engagement, Gateway, Notification, Tenant |
| **12.3 Kafka/Outbox Wiring** | ❌ **Missing** - No service uses platform-lib outbox for event publishing | Identity, Catalog, Commerce, Engagement, Admin |
| **12.4 Observability** | ⚠️ Partial - Tracing spans in handlers, `/metrics`, `/health` endpoints present | All |
| **12.5 Configuration** | ⚠️ Partial - Env vars via config packages, `platform/secrets` for secrets | All |

---

### 1.5 Validation Checklist Results

```bash
# 1. All modules compile
✅ PASS - All 11 modules compile

# 2. All tests pass
✅ PASS - go test ./... passes in all modules

# 3. No missing_endpoints.go files
❌ FAIL - admin_missing_handler.go exists with 38 endpoints returning 501

# 4. No 501 responses in handlers
❌ FAIL - Commerce router.go has many stubs returning empty JSON (effectively 501 behavior)

# 5. No hardcoded dummy responses
❌ FAIL - Commerce router.go returns hardcoded empty maps/arrays

# 6. No commented-out service instantiations
❌ FAIL - Admin main.go has commented promotionHandler, adminMissingHandler

# 7. Route count ≥ 445 (Postman)
❓ UNKNOWN - Need to count actual registered routes vs Postman collection

# 8. Auth middleware real on all protected routes
❌ FAIL - Catalog, Commerce, Engagement, Gateway, Notification, Tenant use stub auth
```

---

## 2. Dependency Mapping

### 2.1 Interdependency Graph

```mermaid
graph TD
    %% Phase 0 Foundation
    P0_AWS[AWS Clients] --> P0_S3[S3 Storage]
    P0_AWS --> P0_Cache[Cache Invalidation]
    P0_AWS --> P0_Sched[Scheduling]
    P0_AWS --> P0_DS[Datasource RW]
    P0_AWS --> P0_Kafka[Kafka Exactly-Once]
    P0_AWS --> P0_Notify[Notifier + Secrets]
    
    %% Cross-Cutting Dependencies
    P0_AWS --> CC_Auth[Auth Middleware]
    P0_Kafka --> CC_Outbox[Outbox/Kafka Events]
    P0_DS --> CC_DS[Datasource Routing]
    P0_Notify --> CC_Notify[Real Notifications]
    
    %% Phase Dependencies
    P0_AWS --> PA[Phase A: Identity]
    P0_AWS --> PB[Phase B: Catalog]
    P0_AWS --> PC[Phase C: Commerce]
    P0_AWS --> PD[Phase D: Engagement]
    P0_AWS --> PE[Phase E: Admin]
    P0_AWS --> PF[Phase F: Gateway]
    
    CC_Auth --> PA
    CC_Auth --> PB
    CC_Auth --> PC
    CC_Auth --> PD
    CC_Auth --> PE
    CC_Auth --> PF
    
    CC_Outbox --> PA
    CC_Outbox --> PB
    CC_Outbox --> PC
    CC_Outbox --> PD
    CC_Outbox --> PE
    
    PA --> PB
    PA --> PC
    PA --> PD
    PA --> PE
    
    PB --> PC
    PB --> PD
    PB --> PE
    
    PC --> PD
    PC --> PE
    
    PF -.-> PA
    PF -.-> PB
    PF -.-> PC
    PF -.-> PD
    PF -.-> PE
    
    style P0_AWS fill:#ff6b6b
    style P0_Kafka fill:#ff6b6b
    style P0_DS fill:#ff6b6b
    style CC_Auth fill:#ffd93d
    style CC_Outbox fill:#ffd93d
```

### 2.2 Critical Path Analysis

**Longest Path (Critical Path):**
```
Platform-Lib AWS Clients → Platform-Lib Kafka → Outbox/Kafka Events → Identity Service → Catalog Service → Commerce Service → Engagement Service
```
**Duration:** ~28 weeks (sequential due to hard dependencies)

**Parallel Tracks (after Platform-Lib complete):**
- Track 1: Identity → Catalog → Commerce → Engagement (sequential)
- Track 2: Admin (can start after Identity + Catalog)
- Track 3: Gateway (can start after Platform-Lib + Auth Middleware)
- Track 3: Gap Services (can start after Platform-Lib + Auth Middleware)

### 2.3 Shared Infrastructure Dependencies

| Infrastructure | Consumers | Must Complete Before |
|----------------|-----------|----------------------|
| AWS Clients | All services | Phase 0 complete |
| Kafka/Outbox | All business services | Phase 0 Kafka complete |
| Auth Middleware | All protected services | Auth service + Platform-Lib |
| Redis Cluster | Cache, Rate-Limit, Feature Flags, Locks | Platform-Lib complete |
| Database Pools | All services | Platform-Lib Datasource complete |
| mTLS Certificates | Gateway + all inter-service | Gateway Phase F |

---

## 3. Risk Assessment & Mitigation

### 3.1 Risk Matrix

| Risk ID | Risk Description | Likelihood | Impact | Risk Score | Category |
|---------|------------------|------------|--------|------------|----------|
| R-01 | AWS Client migration breaks existing integrations | High | Critical | 25 | Technical |
| R-02 | Kafka transactional producer causes message duplication | Medium | Critical | 20 | Data Integrity |
| R-03 | Auth middleware rollout causes auth failures across services | High | Critical | 25 | Downtime |
| R-04 | Database schema migrations cause data loss | Low | Critical | 15 | Data Integrity |
| R-05 | Gateway middleware rollout causes 5xx cascade | Medium | High | 18 | Downtime |
| R-06 | Commerce service dual delivery architecture causes build failures | High | High | 24 | Technical |
| R-07 | AI/ML model integration in Engagement fails | Medium | Medium | 12 | Technical |
| R-08 | Database connection pool exhaustion under load | Medium | High | 18 | Performance |
| R-09 | mTLS certificate rotation causes inter-service failures | Low | High | 12 | Security |
| R-10 | Team velocity insufficient for 60 person-week scope | High | High | 24 | Resource |

### 3.2 Detailed Risk Mitigation Plans

#### R-01: AWS Client Migration Breaks Integrations
**Mitigation:**
- Adapter pattern: new typed clients wrap legacy `interface{}` responses
- Run both clients in parallel for 2 sprints with feature flags
- Automated contract tests against LocalStack for each service
- Rollback: feature flag revert to legacy clients in <5 minutes

#### R-02: Kafka Transactional Producer Issues
**Mitigation:**
- Enable `enable.idempotence=true` + `transactional.id` per service
- Exactly-once semantics: `isolation.level=read_committed` on consumers
- Shadow traffic: run new producer alongside old for 1 week
- Idempotent consumers with deduplication keys
- Rollback: disable transactions, revert to at-least-once

#### R-03: Auth Middleware Rollout Failures
**Mitigation:**
- Canary deployment: 1% → 5% → 25% → 100% per service
- Fallback to stub auth via feature flag per service
- Pre-deployment: contract tests against identity service JWKS endpoint
- Health check endpoint validates JWKS connectivity
- Rollback: feature flag instant revert per service

#### R-04: Database Schema Migration Data Loss
**Mitigation:**
- All migrations additive-only (no DROP COLUMN, no RENAME)
- Backward-compatible: new columns nullable or with defaults
- pg_dump before each migration; automated restore test in CI
- Blue-green deployment: migrate shadow DB, validate, switch
- Rollback: pg_restore from pre-migration dump (< 15 min RTO)

#### R-05: Gateway Middleware Cascade Failures
**Mitigation:**
- Each middleware independently toggleable via config
- Circuit breaker per upstream service (gobreaker)
- Synthetic health checks every 10s per middleware
- Canary: enable one middleware at a time on staging
- Rollback: config map update disables middleware instantly

#### R-06: Commerce Dual Delivery Architecture
**Mitigation:**
- Phase 1: Consolidate to single `DeliveryService` interface
- Phase 2: Adapter pattern for legacy repositories
- Phase 3: Strangler Fig migration per endpoint
- Automated diff testing: compare responses old vs new
- Rollback: git revert + database migration revert

#### R-07: AI/ML Integration Failures
**Mitigation:**
- Abstract behind `SupportBotService` interface
- Mock implementation for development/CI
- Local embedding model (sentence-transformers) as fallback
- Feature flag to disable AI features entirely
- Rollback: feature flag disable, revert to rule-based responses

#### R-08: Database Connection Pool Exhaustion
**Mitigation:**
- Platform-Lib: `DynamicHikariPoolConfig` with metrics-based scaling
- Per-service pool limits: `max_conns = 20`, `min_conns = 5`
- Query timeout enforcement: `statement_timeout = 30s`
- PgBouncer in transaction mode for read replicas
- Alerting: pool usage > 80% for 5m

#### R-09: mTLS Certificate Rotation
**Mitigation:**
- SPIFFE/SPIRE for automatic certificate rotation
- 24h certificate TTL, 6h rotation window
- Dual certificate support during rotation
- Health endpoint exposes cert expiry
- Rollback: revert to previous cert pair via SPIRE API

#### R-10: Team Velocity Insufficient
**Mitigation:**
- Prioritize critical path: Platform-Lib → Identity → Catalog → Commerce
- Defer Engagement AI tools, Admin non-critical controllers
- Contract developers for AWS Clients, Kafka, Gateway middleware
- Weekly velocity tracking; scope reduction at sprint 8 review
- Minimum Viable Migration: Phases 0, A, B, C, F = 100% core flows

---

### 3.3 Data Integrity Safeguards

| Data Domain | Validation Strategy | Rollback Trigger |
|-------------|---------------------|------------------|
| User accounts | Checksum comparison pre/post migration | >0.1% mismatch |
| Order history | Row count + checksum per partition | Any discrepancy |
| Payment records | Reconciliation with payment gateway | Any failed transaction |
| Loyalty points | Balance audit vs event log | >1% drift |
| Inventory levels | Real-time vs snapshot comparison | >5% variance |

---

## 4. Execution Framework

### 4.1 Sprint Structure (14 Sprints × 2 weeks = 28 weeks)

| Sprint | Phase | Focus | Deliverables | Validation |
|--------|-------|-------|--------------|------------|
| 1-2 | 0.1 | AWS Clients (Core: S3, DynamoDB, SQS, SNS, Lambda, EC2, ECS, EKS, RDS, CloudWatch) | 10 typed clients + tests | Contract tests vs LocalStack |
| 3 | 0.2 | S3 Storage Backend | S3Storage + factory + multipart | Integration test with MinIO |
| 4 | 0.3 | Cache Invalidation | InvalidatePattern + Listener + Pub/Sub | Redis pub/sub integration test |
| 5 | 0.4 | Scheduling (Lock + Cron) | DistributedLock + Cron + LeaderElection | Chaos test: leader failover |
| 6 | 0.5 | Datasource RW + Sharding | ReadReplicaRouting + ShardRouter | Load test: 10k QPS |
| 7 | 0.6 | Kafka Exactly-Once | TransactionalProducer + RebalanceHooks + LagLogger | Jepsen-style test |
| 8 | 0.7 | Notifier + Secrets | Twilio/Email/Webhook + Resilient + Vault/AWS | Integration with Vault dev |
| 9 | A | Identity Service | All 11 controllers + Auth middleware | Postman collection parity |
| 10 | B | Catalog Service | Consolidate handlers + missing 19 controllers | Postman collection parity |
| 11-12 | C | Commerce Service | Unify delivery + 23 missing controllers + entities | Postman + load test |
| 13 | D | Engagement Service | AI tools abstraction + 8 controllers + live services | Postman + AI smoke test |
| 13 | E | Admin Service | DisputeController + Promotion + remove stub file | Postman parity |
| 14 | F | Gateway Service | 14 middleware + Route table + mTLS | Chaos Mesh + latency test |
| 14 | G | Gap Services | Notification real senders | Integration test |

---

### 4.2 Sprint 0: Platform-Lib Foundation (Weeks 1-14) - CRITICAL PATH

#### Sprint 1-2: AWS Clients (Core)
```yaml
Tasks:
  - S3Client: CRUD + presigned + multipart
  - DynamoDBClient: CRUD + Query + Scan + TTL
  - SQSClient: Send/Receive/Delete + DLQ + FIFO
  - SNSClient: Publish/Subscribe + FilterPolicy
  - LambdaClient: Invoke + Async + EventSourceMapping
  - EC2Client: Instances + SecurityGroups + VPC
  - ECSClient: Services + Tasks + Deployments
  - EKSClient: Clusters + NodeGroups + Addons
  - RDSClient: Instances + Snapshots + ParameterGroups
  - CloudWatchClient: Metrics + Alarms + Logs + Dashboards

Acceptance Criteria:
  - All clients implement interface with 100% method coverage
  - Contract tests pass against LocalStack
  - Response structs use concrete types (no interface{})
  - Error handling maps AWS errors to domain errors
```

#### Sprint 3: S3 Storage Backend
```yaml
Implementation:
  - S3Storage struct with factory registration
  - Multipart upload for >5MB files
  - Presigned URL generation (GET/PUT)
  - Lifecycle policy management
  - Server-side encryption (SSE-S3, SSE-KMS)
  - Versioning support
  
Tests:
  - Integration with MinIO
  - Multipart upload >100MB
  - Presigned URL expiry validation
```

#### Sprint 4: Cache Invalidation
```yaml
Components:
  - InvalidatePattern(ctx, pattern) - SCAN + DEL
  - CacheInvalidationSubscriber - Redis pub/sub listener
  - CacheInvalidationListenerStarter - background goroutine
  - CacheInvalidationMessage - protobuf schema
  
Pub/Sub Channel: "bhukkad:cache:invalidate"
Message Format: {pattern: string, timestamp: int64, source: string}
```

#### Sprint 5: Scheduling (Lock + Cron)
```yaml
DistributedLock:
  - Redis SETNX with Lua script for atomic acquire/release
  - Keep-alive goroutine (heartbeat every 5s)
  - Automatic release on context cancellation
  - Lock metadata: owner, acquired_at, ttl
  
CronScheduler:
  - robfig/cron/v3 parser
  - Task persistence in DB (cron_jobs table)
  - Leader election via DistributedLock
  - Missed run detection + catch-up
```

#### Sprint 6: Datasource RW + Sharding
```yaml
ReadReplicaRoutingDataSource:
  - Context-aware routing: ctx.Value("read_replica") → replica
  - Transaction boundary detection: inTx() → primary
  - Health checks per replica (pg_isready)
  
ShardRouter:
  - Consistent hashing (rendezvous/HRW)
  - Shard map in etcd/Consul
  - Shard split/merge support
  - Shard metadata: range, replicas, status
  
DynamicHikariPoolConfig:
  - Metrics-driven scaling (CPU, queue depth)
  - Min/max bounds per environment
  - Connection leak detection
```

#### Sprint 7: Kafka Exactly-Once
```yaml
TransactionalProducer:
  - sarama.AsyncProducer with transactional.id
  - InitTransactions() per producer instance
  - BeginTransaction() → Produce() → CommitTransaction()
  - AbortTransaction() on error
  
ConsumerGroupHandler:
  - ConsumeClaim with session.MarkMessage()
  - Rebalance callbacks: Setup/Cleanup
  - Offset commit: auto (exactly-once) vs manual
  
KafkaLagLogger:
  - AdminClient.ListConsumerGroupOffsets
  - Prometheus gauge: kafka_consumer_lag{topic,partition,group}
  - Alert: lag > 1000 for 5m
```

#### Sprint 8: Notifier + Secrets
```yaml
Notifiers:
  - TwilioSmsSender: AccountSid + AuthToken + MessagingServiceSid
  - EmailSender: SMTP + SendGrid + SES backends
  - WebhookSender: HMAC-SHA256 signature + retry + circuit breaker
  - ResilientNotificationChannel: CircuitBreaker + Retry + Fallback
  
Secrets:
  - AWSSecretsManagerBackend: GetSecretValue + rotation
  - VaultBackend: KV v2 + AppRole auth
  - EnvBackend: prefix-based
  - FileBackend: JSON/YAML
  - SecretsManager facade with caching (TTL 5m)
```

---

### 4.3 Phase A: Identity Service (Sprint 9)

#### Sprint 9A: Core Auth (Week 1)
```yaml
Endpoints to Implement:
  - POST /auth/register
  - POST /auth/login
  - POST /auth/refresh
  - POST /auth/logout
  - POST /auth/forgot-password
  - POST /auth/reset-password
  - POST /auth/verify-email
  - POST /auth/mfa/verify
  - POST /auth/change-password
  - POST /auth/totp/enroll
  - POST /auth/totp/confirm

Service Methods:
  - IdentityService.Login()
  - IdentityService.ForgotPassword()
  - IdentityService.ResetPassword()
  - IdentityService.VerifyEmail()
  - IdentityService.ChangePassword()
  - IdentityService.EnrollTOTP()
  - IdentityService.ConfirmTOTP()
  - IdentityService.VerifyTOTP()
  - IdentityEventPublisher.CustomerRegistered()
  - IdentityEventPublisher.CustomerLoggedIn()
  - RefreshTokenService.RotateRefreshToken()
```

#### Sprint 9B: Profile + Account (Week 2)
```yaml
Endpoints:
  - GET /customers/me/profile
  - PUT /customers/me/profile
  - GET /customers/me/addresses (CRUD)
  - GET /customers/me/favorites (CRUD)
  - GET /customers/me/referral
  - GET /customers/me/device-tokens (CRUD)
  - GET /customers/me/notification-prefs
  - GET /customers/me/membership
  - GET /customers/me/compliance
  - GET /customers/me/data-export
  - DELETE /customers/me/data (GDPR erasure)

Missing Services:
  - MembershipController: GET /membership/plans
  - TenantController: Root GET/POST
  - ComplianceService: GDPR consent, data export
  - TotpService admin path
  - JwksHandler: /.well-known/jwks.json
```

#### Validation Checkpoint (End of Sprint 9)
```bash
# Run Postman collection for Identity
newman run identity.postman_collection.json \
  --environment local.postman_environment.json \
  --reporters cli,htmlextra

# Expected: 100% pass rate on 40 endpoints
```

---

### 4.4 Phase B: Catalog Service (Sprint 10)

```yaml
Week 1: Consolidation
  - Merge catalog_extra.go + catalog_extended.go → catalog_handler.go
  - Remove ~50 stub endpoints
  - Wire all routes to real service methods

Week 2: Missing Controllers
  - CuisineController: POST /cuisines
  - DynamicPricingController: GET/DELETE /{ruleId}
  - InternalMenuController: GET /snapshot
  - InternalRestaurantController: GET /{id}/owner
  - InventoryAlertController: POST, GET
  - InventoryStockReservationController: POST /sync/{menuItemId}
  - MenuBulkController: POST
  - MenuCategoryCompatController: pricing endpoints
  - MenuOpsController: remaining 8 endpoints
  - PublicBrowseController: 4 missing endpoints
  - RecommendationController: all 4 endpoints
  - RestaurantController: missing endpoints
  - RestaurantOwnerController: missing endpoints
  - ReviewController: Moderate endpoint
  - SurpriseMeController: GET /surprise-me
  - TenantController: GET, PUT, DELETE

New Services:
  - PromotionEngineService
  - StockReservationService
  - ExperimentAssignmentService
  - RestaurantAdminService
  - TenantService
  - MenuSearchService
  - OptimizedSearchService
  - RecommendationQueryService
  - MenuVersionService
  - ReviewService.Moderate
```

---

### 4.5 Phase C: Commerce Service (Sprints 11-12)

#### Sprint 11: Architecture Unification + Core Orders
```yaml
Week 1: Delivery Unification
  - Single DeliveryService interface
  - Adapter for legacy repositories
  - Strangler Fig migration per endpoint

Week 2: Core Order Controllers
  - OrderController: details, timeline, reorder, invoice
  - CustomerOrderController
  - OrderGrowthController
  - OrderOpsController
  - DisputeController
  - InternalOrderController
```

#### Sprint 12: Payments + Delivery + Missing
```yaml
Week 1: Payments + Wallet
  - PaymentOperationsController
  - PaymentWebhookController
  - DeliveryPaymentController

Week 2: Delivery + Admin + Entities
  - AdminZoneController (real impl)
  - CityInternalController
  - RiderSelfController
  - RiderWalletController
  - ServiceabilityCheckController
  - 19 missing entities
  - Router stub replacement
```

---

### 4.6 Phase D: Engagement Service (Sprint 13 - Week 1)

```yaml
Week 1: Missing Controllers + AI Abstraction
  - ChatController (6 endpoints)
  - NotificationController (3 endpoints)
  - SupportChatController (9 endpoints)
  - AI Tools Abstraction Layer
    - SupportBotService interface
    - IntentClassifier interface
    - VectorStore interface (pgvector)
    - EmbeddingProvider interface
    - 12 Tool implementations
  - Missing Services:
    - LikeCounterManager
    - LikeSyncService
    - PostOrderConversionService
    - OrderFromPostIdempotencyService
    - LoyaltyReconciliationService
    - ReferralTrackingService
    - OrderLiveRelay / RedisOrderLiveRelay
    - OrderLiveReplayStore
    - OrderLiveSseBridge
    - SseHeartbeatScheduler
    - OrderLiveEventConsumer
    - TrendingDishService
    - FraudScoringEngine
    - AttachmentValidator
```

---

### 4.7 Phase E: Admin Service (Sprint 13 - Week 2)

```yaml
Week 2: Dispute + Promotion + Cleanup
  - DisputeController (6 endpoints)
  - AdminPromotionController (14 endpoints: campaigns + banners)
  - AdminOpsController: /analytics, /outbox/dlq endpoints
  - AdminUserOpsController: /cities, /owners/verify, /agents/verify
  - SupportTicketController: POST /tickets, GET /admin/tickets
  - DlqManagementController: GET /dlq
  - REMOVE: admin_missing_handler.go (38 stub endpoints)
```

---

### 4.8 Phase F: Gateway Service (Sprint 14 - Week 1)

```yaml
Middleware Implementation Order:
  1. Redis Rate-Limit (wire existing config)
  2. Account Lockout (Redis Lua script)
  3. Cache (Redis + write-on-miss)
  4. Feature Flags (Redis + pub/sub)
  5. Kill Switch
  6. SSE URI Rewrite
  7. Secure Cookie Rewrite
  8. Response Size 413
  9. CORS Dedupe
  10. Hedging (register + race)
  11. Streaming Validation
  12. Upstream Error Mapping
  13. API Version Deprecation
  14. mTLS (SPIFFE/SPIRE)

Route Table:
  - Enable all DefaultRouteConfigs
  - Path rewriting + regex rewrite
  - Retry with exponential backoff
  - Circuit breaker per upstream
  - Load balancing strategies
  - WebSocket/SSE support
  - mTLS for service-to-service
```

---

### 4.9 Validation Checkpoints

#### Automated Gates (Must Pass to Proceed)

| Gate | Command | Pass Criteria |
|------|---------|---------------|
| **Build** | `go build ./...` | 0 errors across all 11 modules |
| **Test** | `go test ./... -race` | 0 failures, 0 race detections |
| **Lint** | `golangci-lint run` | 0 critical issues |
| **Contract** | `newman run *.postman_collection.json` | 100% pass per service |
| **Load** | `hey -z 30s -c 100 http://service/endpoint` | p99 < 500ms, 0 errors |
| **Chaos** | `chaosmesh apply -f chaos/*.yaml` | 0 data loss, <5% error rate |

#### Manual Sign-offs

| Checkpoint | Owner | Criteria |
|------------|-------|----------|
| Platform-Lib Complete | Platform Team | All 7 components 100% |
| Identity Parity | Identity Team | Postman 100% pass |
| Catalog Parity | Catalog Team | Postman 100% pass |
| Commerce Parity | Commerce Team | Postman 100% pass + load test |
| Engagement Parity | Engagement Team | Postman 100% pass |
| Admin Parity | Admin Team | Postman 100% pass + stub file removed |
| Gateway Complete | Platform Team | All 15 middleware + chaos test |
| Cross-Cutting | All Teams | Auth wired, Outbox working, Tracing 100% |

---

## 5. Rollback Procedures

### 5.1 Rollback Triggers (Automatic)

| Trigger | Detection | Action |
|---------|-----------|--------|
| Build failure | CI pipeline | Block merge, notify team |
| Test failure > 5% | CI pipeline | Block merge, notify team |
| Contract test failure | Postman/newman | Block deploy, notify team |
| Error rate > 1% | Prometheus alert | Page on-call, auto-pause deploy |
| Latency p99 > 2x baseline | Prometheus alert | Auto-pause deploy |
| Data inconsistency detected | Reconciliation job | Page on-call, halt writes |

---

### 5.2 Phase-Specific Rollback Procedures

#### 5.2.1 Phase 0: Platform-Lib Rollback

| Component | Rollback Method | RTO | Validation |
|-----------|-----------------|-----|------------|
| AWS Clients | Git revert + feature flag disable legacy | 5 min | Contract tests pass |
| S3 Storage | Feature flag → legacy storage | 2 min | Integration test |
| Cache Invalidation | Feature flag → no-op invalidation | 1 min | Cache hit rate |
| Scheduling | Feature flag → no scheduling | 1 min | No missed jobs |
| Datasource | Feature flag → single pool | 2 min | Query latency |
| Kafka Exactly-Once | Disable transactions → at-least-once | 5 min | Message duplication check |
| Notifier/Secrets | Feature flag → legacy notifiers | 2 min | Notification delivery |

**Full Phase 0 Rollback:** `git revert <phase-0-merge-commit>` + redeploy (RTO: 10 min)

---

#### 5.2.2 Phase A: Identity Service Rollback

| Scenario | Rollback Method | RTO | Validation |
|----------|-----------------|-----|------------|
| Auth endpoints broken | Feature flag → stub auth | 2 min | Login works |
| DB migration issue | pg_restore pre-migration dump | 15 min | Row counts match |
| JWKS rotation broken | Revert to previous key pair | 5 min | Token verification works |
| Outbox events stuck | Pause relay, process manually | 10 min | Eventual consistency |

**Full Identity Rollback:** Blue-green deploy previous version (RTO: 5 min via ALB target group swap)

---

#### 5.2.3 Phase B: Catalog Service Rollback

| Scenario | Rollback Method | RTO |
|----------|-----------------|-----|
| Consolidation broke endpoints | Git revert catalog_handler.go | 5 min |
| Search index corruption | Rebuild from primary DB | 30 min |
| Promotion engine pricing errors | Feature flag disable engine | 2 min |

---

#### 5.2.3 Phase C: Commerce Service Rollback

| Scenario | Rollback Method | RTO |
|----------|-----------------|-----|
| Delivery unification breaks orders | Feature flag → legacy delivery | 2 min |
| Payment webhook failures | Disable webhook → manual reconciliation | 5 min |
| Dual delivery architecture conflict | Git revert delivery unification | 10 min |
| Entity migration data loss | pg_restore + replay events | 30 min |

---

#### 5.2.4 Phase F: Gateway Rollback (Highest Risk)

| Scenario | Rollback Method | RTO | Mitigation |
|----------|-----------------|-----|------------|
| Middleware causes 5xx | ConfigMap disable middleware | 30 sec | Each middleware independently toggleable |
| Route table misroutes traffic | Revert RouteTable config | 1 min | ConfigMap versioned |
| mTLS cert expiry | Fallback to plain HTTP | 1 min | Dual listener during rotation |
| Circuit breaker trips falsely | Disable CB per service | 30 sec | ConfigMap toggle |
| SSE/WebSocket broken | Disable SSE per route | 1 min | Route config toggle |

**Emergency Gateway Rollback:** 
```bash
# Disable all middleware instantly
kubectl patch configmap gateway-config -p '{"data":{"middleware_enabled":"false"}}'
# Revert route table
kubectl rollout undo deployment/gateway
# RTO: < 2 minutes
```

---

### 5.3 Database Rollback Procedures

#### 5.3.1 Pre-Migration Checklist (Per Migration)
```bash
# 1. Create snapshot
pg_dump -Fc -Z9 -f /backups/pre_migration_$(date +%s).dump $DATABASE_URL

# 2. Verify snapshot integrity
pg_restore --list /backups/pre_migration_*.dump | head -20

# 3. Run migration in transaction (if possible)
BEGIN;
-- migration SQL
COMMIT; -- or ROLLBACK on error

# 4. Validate post-migration
psql -c "SELECT count(*) FROM critical_tables;"  # Row count match
psql -c "SELECT checksum(*) FROM critical_tables;"  # Checksum match
```

#### 5.3.2 Rollback Execution
```bash
# 1. Halt all writes to affected service
kubectl scale deployment/<service> --replicas=0

# 2. Restore database
pg_restore -d $DATABASE_URL /backups/pre_migration_<timestamp>.dump

# 2a. For partial rollback (specific tables)
pg_restore -t specific_table -d $DATABASE_URL /backups/pre_migration_<timestamp>.dump

# 3. Verify restoration
psql -c "SELECT count(*) FROM critical_tables;"

# 4. Resume service
kubectl scale deployment/<service> --replicas=<original>

# 5. Replay missed events from outbox (if applicable)
# Outbox relay will auto-process pending events on restart
```

---

### 5.4 Rollback Decision Matrix

| Severity | Criteria | Authority | Max Decision Time |
|----------|----------|-----------|-------------------|
| **SEV-1** | Data loss, security breach, >5% error rate | Engineering Director + VP Eng | 5 minutes |
| **SEV-2** | Single service down, 1-5% error rate | Engineering Manager | 15 minutes |
| **SEV-3** | Degraded performance, minor bugs | Tech Lead | 1 hour |

---

### 5.5 Post-Rollback Actions

1. **Root Cause Analysis** (within 24h): Blameless postmortem
2. **Fix Development**: Branch from rollback commit, develop fix
3. **Re-deployment**: With additional safeguards (canary, extended monitoring)
4. **Documentation**: Update runbooks with new failure mode

---

## Appendix A: Tooling Requirements

| Category | Tools | Purpose |
|----------|-------|---------|
| **Local Dev** | Docker Compose, LocalStack, MinIO, pgvector | Full local stack |
| **CI/CD** | GitHub Actions, golangci-lint, newman, hey, chaos-mesh | Automated gates |
| **Observability** | Jaeger, Prometheus, Grafana, Loki | Distributed tracing, metrics, logs |
| **Database** | pgAdmin, pg_dump/pg_restore, schemadiff | Migration management |
| **Chaos** | Chaos Mesh, Litmus | Failure injection |
| **Load Test** | hey, vegeta, k6 | Performance validation |

---

## Appendix B: Postman Collection Coverage Targets

| Service | Java Endpoints | Target Go Endpoints | Current | Gap |
|---------|----------------|---------------------|---------|-----|
| Admin | 45 | 45 | 35 | 10 |
| Catalog | 65 | 65 | 35 | 30 |
| Commerce | 95 | 95 | 40 | 55 |
| Engagement | 40 | 40 | 25 | 15 |
| Gateway | 20 | 20 | 10 | 10 |
| Identity | 40 | 40 | 30 | 10 |
| **Total** | **305** | **305** | **175** | **130** |

---

## Appendix C: Team Allocation Recommendation

| Role | Count | Focus Area |
|------|-------|------------|
| Platform Engineers | 3 | Phase 0, Gateway, Cross-cutting |
| Backend Engineers | 6 | Phases A-E (2 per service pair) |
| DevOps/SRE | 2 | CI/CD, Observability, Rollback automation |
| QA/SET | 2 | Contract tests, Load tests, Chaos engineering |
| Tech Lead | 1 | Architecture, Dependency management, Risk mitigation |
| **Total** | **14** | **Recommended for 28-week timeline** |

---

## Implementation Progress (2026-12-11)

The following roadmap items have been implemented and verified by `go build`, `go vet`, and `go test` across all modules:

- SNS AWS client and S3 presigned PUT support.
- Catalog dynamic-pricing retrieval, internal menu/restaurant lookups, bulk upsert routing, recommendations/surprise-me handlers, tenant CRUD, and pricing/alert handlers.
- Commerce delivery delegation to the comprehensive delivery service, rider-self earnings/batches/location/acceptance, proof OTP + photo URL + verification, tracking tokens, recommendations, gift-card issuance/listing, group invites, disputes, group placement/splits, subscription cancellation, and payment webhook lookup by gateway reference.
- Engagement support-ticket get/update/assign/resolve, notification list/count/send/broadcast via dispatcher, affiliate list/update/delete/stats, OpenAI embeddings, pgvector store, HTTP LLM support bot, and HTTP AI tool clients.
- Admin dispute/support delegation through `SupportService` with HTTP order/wallet clients.
- Identity RS256 JWT issuance, RFC 6238 TOTP delegation, bcrypt backup codes, profile persistence, and SQL-backed tenant persistence/domain verification.
- Platform remote-config polling, Vault Kubernetes and AWS IAM authentication, pgx stdlib datasource wrapper, migration file loading, coverage parsing, and testcontainer schema setup.

Remaining known gaps: Vault AWS auth requires a Vault AWS-auth mount/role and AWS credentials at runtime; the ML intent classifier intentionally falls back to maintained rules when no model service is configured; AI tools are wired as HTTP clients and the LLM bot now executes tool calls, but commerce/support base URLs must be configured at runtime; commerce internal-order status filtering now applies before pagination in handlers.
Additional items completed after the progress note above: commerce SSE polling streams for kitchen/customer/rider, Razorpay webhook parsing with HMAC verification (secret via `PAYMENT_WEBHOOK_SECRET`), engagement LLM function-calling, platform remote-config polling, pgx stdlib datasource wrapper, migration file loading, coverage parsing, and testcontainer schema setup.
Latest batch: DB-backed catalog recommendations/surprise-me from customer review history, DB-backed identity membership plans (with seeded defaults fallback), fail-closed payment webhook secrets outside development, HTTP intent-model client with rule fallback, admin moderation/revenue/metering/GDPR/experiment/DLQ/export delegations, admin API-key hashing/persistence, admin consent/audit-export backends, fraud-score calculation, and identity-mesh user operations (verify/activate/deactivate/erase) with audit logging.
Cleanup batch: removed the entirely unwired commerce `internal/modules/order` tree and `internal/bootstrap` package (117+ dead files with stub controllers); the deployed commerce binary is `cmd/server` (per its Dockerfile), so these were unreachable duplicates of the live handler/service architecture.
Latest cleanup: removed duplicate commerce alternate binaries (`cmd/api`, `cmd/commerce`) leaving `cmd/server` as the single deployed entrypoint; deleted the fake catalog AWS service and dead domain webhook controller; implemented engagement growth/retention/acquisition metrics from loyalty/referral aggregates; defaulted the engagement→commerce AI client to `http://commerce:8080`.
Latest wiring batch: static-key (PEM RSA/ECDSA) JWT validation in `platform/security`; removed discarded auxiliary-service constructions in identity/catalog/admin/engagement mains; admin order/wallet mesh clients default to `http://commerce:8080`.
Parity-alias batch: `POST /auth/refresh-token`, `GET /home/membership-plans`, `GET /health/detailed`, `GET /admin/operations-dashboard`, `PUT /admin/owners/{id}/verify`, `PUT /admin/agents/{id}/verify`, and `POST /customers/wallet/add-money` routes added to match the Postman collection paths.
Latest parity batch: catalog owner surface (create/list/update/delete/analytics/settlements/review-response/toggle-status/busy-mode), commerce order rider-location endpoint, proof photo-url alias, gateway cache-clear endpoint, and a real Prometheus `/metrics` handler. A static Postman-vs-Go path heuristic now reports only the intentionally non-existent negative-test endpoint as missing.
Cleanup batch: removed the entirely unwired commerce `internal/modules/order` tree and `internal/bootstrap` package (117+ dead files with stub controllers); the deployed commerce binary is `cmd/server` (per its Dockerfile), so these were unreachable duplicates of the live handler/service architecture.
Latest batch: removed duplicate commerce alternate binaries (`cmd/api`, `cmd/commerce`) leaving `cmd/server` as the single deployed entrypoint; deleted the fake catalog AWS service and dead domain webhook controller; implemented engagement growth/retention/acquisition metrics from loyalty/referral aggregates; defaulted the engagement→commerce AI client to `http://commerce:8080`.

---

## Document Control

- **Author:** Migration Engineering Team
- **Reviewers:** Platform Lead, Service Leads, Engineering Director
- **Next Review:** Sprint 4 (Platform-Lib midpoint)
- **Distribution:** Engineering All-Hands, Architecture Review Board

---

*End of Migration Completion Roadmap - 100% Coverage Plan*
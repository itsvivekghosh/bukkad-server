# BHUKKAD BACKEND — 100% BUSINESS LOGIC MIGRATION PLAN (COMPREHENSIVE)

**Date:** 2026-11-29
**Status:** IN PROGRESS — Phase 0 complete (services running), Phase 1+ remaining
**Scope:** All 7 Go modules under `services/` (platform-lib, identity, catalog, commerce, engagement, admin, gateway)
**Source of Truth:** Java Spring Boot services (1,194 files) in `.kilo/worktrees/observability-immutable-audit-logging-2-bced063b47aa4cf8/services/`

---

## CURRENT STATE (VERIFIED 2026-11-29)

| Module | Build | Vet | Tests | Routes | Running | Port |
|--------|-------|-----|-------|--------|---------|------|
| platform-lib | ✅ | ✅ | ✅ | N/A | N/A | N/A |
| identity | ✅ | ✅ | ✅ | 55 | ✅ | 8080 |
| catalog | ✅ | ✅ | ✅ | 59 | ✅ | 8081 |
| commerce | ✅ | ✅ | ✅ | 24 | ✅ | 8082 |
| engagement | ✅ | ✅ | ✅ | 38 | ✅ | 8083 |
| admin | ✅ | ✅ | ✅ | 15 | ✅ | 8084 |
| gateway | ✅ | ✅ | ✅ | 3 | ✅ | 8000 |

**Parity audit:** TOTAL 0 route gaps (Go has MORE routes than Java in some cases due to legacy compat endpoints).

**Issues fixed this session:**
- catalog: added `_ "github.com/lib/pq"` blank import (PostgreSQL driver)
- identity: added `HMACSecret: os.Getenv("JWT_SECRET")` to `JwtConfig`
- All 5 service DBs: created `outbox_events` table + indexes + grants
- All 6 services started on distinct ports, all returning HTTP 200 on `/health`

---

## DEFINITION OF DONE (100%)

Every Java main source file (controller, service impl, entity, repository, config, security) must have a Go behavioral equivalent. Zero stub repos in request path. Zero unwired controllers. Outbox/event/saga/messaging functional. Config externalized + JWT authz on every route. Contract + load tests pass.

---

## PHASE 1 — CROSS-CUTTING FOUNDATION (Do First, All Services)

### 1.1 Config Loader (YAML + env) — All 5 Non-Gateway Services

**Files to create/modify:**
- `services/identity/internal/config/config_loader.go` — `Load(path string) (*Config, error)` using `mapstructure` + `viper`-style env override
- `services/catalog/internal/config/config_loader.go`
- `services/commerce/internal/config/config_loader.go`
- `services/engagement/internal/config/config_loader.go`
- `services/admin/internal/config/config_loader.go`
- `services/*/cmd/*/main.go` — call `config.Load(os.Getenv("CONFIG_FILE"))` instead of hardcoded defaults

**Pattern to copy from:** `services/gateway/internal/config/` (already has `GatewayConfig` with `mapstructure` tags and `env` tags, `Load()` function)

**Business logic covered:** All environment-specific configuration (DB URLs, Redis URLs, Kafka brokers, JWT secrets, port, timeouts, rate limits, CORS origins, feature flags) externalized from code.

### 1.2 JWT Authorization Middleware — All 5 Non-Gateway Services

**Files to create/modify:**
- `services/identity/internal/middleware/jwt_auth.go` — `JWTAuthMiddleware()` validating JWT from `Authorization: Bearer` header
- `services/catalog/internal/middleware/jwt_auth.go`
- `services/commerce/internal/middleware/jwt_auth.go`
- `services/engagement/internal/middleware/jwt_auth.go`
- `services/admin/internal/middleware/jwt_auth.go`
- Wire into each service's `router.go` via `app.Use(jwtAuth)` on protected route groups

**Pattern to copy from:** `services/gateway/internal/middleware/authorization.go`

**Business logic covered:** JWT signature verification (HMAC secret or RSA public key), token expiry check, issuer/audience validation, role/scope extraction, 401 on invalid/missing token.

### 1.3 Outbox Event Publishing — All Services Using Outbox

**Files to modify:**
- `services/identity/internal/service/*.go` — wrap mutating operations in outbox `Create()` calls via `platform-lib/outbox`
- `services/catalog/internal/service/*.go` — same
- `services/commerce/internal/service/*.go` — same (already partially done)
- `services/engagement/internal/service/*.go` — same
- `services/admin/internal/service/*.go` — same
- `services/platform-lib/outbox/relay.go` — ensure relay drain loop polls `GetUnprocessed()` → publishes to Kafka → `MarkProcessed()`/`MarkFailed()`

**Business logic covered:** Every state-changing DB write produces an outbox event; relay guarantees at-least-once delivery to Kafka consumers; retry with backoff; dead-letter after max retries.

### 1.4 Platform-Lib Depth — Cross-Cutting Infrastructure

**Files to create in `services/platform-lib/`:**

| Subsystem | Files | Business Logic |
|-----------|-------|----------------|
| AWS SDK | `aws/s3.go`, `aws/secrets.go`, `aws/kms.go`, `aws/sns.go`, `aws/sqs.go` | S3 object upload/download, Secrets Manager secret retrieval, KMS encrypt/decrypt, SNS publish, SQS send/receive |
| Storage | `storage/cloudfront.go`, `storage/s3_store.go` | Presigned URL generation, CloudFront invalidation, multipart upload |
| AuthZ | `authz/resource_ownership.go`, `authz/denial_listener.go`, `authz/abac.go` | Resource ownership checks, ABAC policy evaluation, denial event emission |
| Cache | `cache/invalidation.go`, `cache/redis_pool.go` | Cache invalidation patterns, dual Redis pool (read/write), TTL management |
| Scheduling | `scheduling/cron.go`, `scheduling/distributed_lock.go` | Cron job registration, distributed locking via Redis/Postgres advisory locks |
| Secrets | `secrets/aws_secrets.go`, `secrets/vault.go` | Secret rotation, caching with TTL, fallback chain |
| Datasource | `datasource/routing.go`, `datasource/read_replica.go` | Read/write splitting, tenant-based DB routing, connection pooling |
| Kafka | `kafka/exactly_once.go`, `kafka/consumer_group.go`, `kafka/producer.go` | Exactly-once semantics, consumer group rebalancing, idempotent producer |
| Notifier | `notifier/webhook_sender.go`, `notifier/email_sender.go`, `notifier/sms_sender.go` | HTTP webhook delivery with retry, email via SMTP/SES, SMS via Twilio |

---

## PHASE 2 — IDENTITY SERVICE (100% Business Logic)

**Target:** All Java identity controllers + services + entities + repos implemented in Go.

### 2.1 Controllers to Implement (from Java)

| Java Controller | Endpoints | Go File | Status |
|-----------------|-----------|---------|--------|
| `IdentityController` | `/auth/register`, `/auth/login`, `/auth/refresh`, `/auth/logout`, `/auth/verify-email`, `/auth/change-password`, `/auth/forgot-password`, `/auth/reset-password` | `internal/handler/handler.go` | ✅ Partial |
| `CustomerSelfController` | `/customers/profile` (GET/PUT), `/customers/addresses` (GET/POST), `/customers/referral` (GET), `/customers/favorites/{restaurantId}` (POST), `/customers/favorites` (GET), `/addresses/{addressId}` (PUT) | `internal/handler/handler.go` | ❌ Missing |
| `CustomerAccountController` | `/customers/{customerId}/addresses` (GET), `/customers/{customerId}/info` (GET), `/customers/{customerId}/notification-preferences` (GET/PUT) | `internal/handler/handler.go` | ❌ Missing |
| `CustomerController` | `/customers/{userId}/erase` (POST GDPR), `/users/{userId}/activate/deactivate/verify` (PUT), `/users` (GET), `/users/{userId}` (GET) | `internal/handler/handler.go` | ❌ Missing |
| `AdminUserInternalController` | `/admin/users/owner` (POST), `/admin/users/agent` (POST) | `internal/handler/handler.go` | ✅ Partial |
| `ComplianceController` | `/consent` (POST), `/consents` (GET/DELETE), `/consents/{purpose}` (PUT/DELETE), `/consent/{purpose}/satisfied` (GET), `/compliance/export` (POST) | `internal/handler/handler.go` | ❌ Missing |
| `TenantController` | `/platform/tenants/{domain}` (GET), `/platform/cities` (GET), `/platform/status` (GET) | `internal/handler/handler.go` | ❌ Missing |
| `AffiliateController` | `/affiliates` (GET/POST), `/affiliates/{affiliateId}` (PUT/DELETE), `/affiliates/{affiliateId}/stats` (GET) | `internal/handler/handler.go` | ❌ Missing |
| `MembershipController` | `/membership/plans` (GET), `/membership/status` (GET) | `internal/handler/handler.go` | ❌ Missing |
| `JwksController` | `/.well-known/jwks.json` (GET) | `internal/handler/jwks.go` | ✅ Partial |
| `KeyRotationController` | `/rotate` (POST) | `internal/handler/handler.go` | ❌ Missing |
| `PlatformController` | `/api/v1/admin/restaurants/{restaurantId}/approve/suspend/onboarding/commission/settle-payouts` (PUT) | `internal/handler/handler.go` | ❌ Missing |

### 2.2 Services to Implement

| Java Service | Go File | Business Logic |
|--------------|---------|----------------|
| `IdentityService` | `internal/service/identity_service.go` | Register (with role validation, referral code), login (password verify + TOTP), refresh (token rotation), logout (revoke all or specific), password change, forgot/reset password, email verification |
| `AddressService` | `internal/service/address_service.go` | CRUD addresses, set default, validate address ownership |
| `AccountProfileService` | `internal/service/account_profile_service.go` | Get/update customer profile, GDPR data erase (cascade delete across services) |
| `RefreshTokenService` | `internal/service/refresh_token_service.go` | Issue, rotate, revoke refresh tokens, Redis-backed token blacklist |
| `TotpService` | `internal/service/totp_service.go` | Enroll TOTP, confirm enrollment, verify TOTP code, status check |
| `MembershipService` | `internal/service/membership_service.go` | Plan enrollment, status check, upgrade/downgrade |
| `ReferralService` | `internal/service/referral_service.go` | Generate referral code, validate referral, stats, reward ledger |
| `ConsentService` | `internal/service/consent_service.go` | Record consent, check consent satisfied, withdraw consent, export consent records |
| `TenantService` | `internal/service/tenant_service.go` | Tenant CRUD, domain lookup, city management, platform status |
| `AffiliateService` | `internal/service/affiliate_service.go` | Affiliate onboarding, code management, stats aggregation |
| `IdentityEventPublisher` | `internal/service/event_publisher.go` | Publish identity events to outbox/Kafka (user registered, profile updated, consent changed, GDPR erase) |

### 2.3 SQL Repositories to Implement (14 remaining)

| Entity | Go File | Business Logic |
|--------|---------|----------------|
| `Admin` | `internal/repository/sql_admin_repo.go` | CRUD admin users, role-based access |
| `RefreshToken` | `internal/repository/sql_refresh_token_repo.go` | Store/revoke/list refresh tokens, TTL cleanup |
| `PasswordResetToken` | `internal/repository/sql_password_reset_repo.go` | Token issuance, validation, expiration, single-use |
| `DeviceToken` | `internal/repository/sql_device_token_repo.go` | Register/delete device tokens, FCM/APNs push targets |
| `ApiKey` | `internal/repository/sql_api_key_repo.go` | Create/revoke/list API keys, scope validation |
| `Tenant` | `internal/repository/sql_tenant_repo.go` | Tenant CRUD, domain-based lookup, compliance flags |
| `MembershipPlan` | `internal/repository/sql_membership_plan_repo.go` | Plan catalog, pricing, features |
| `CustomerMembership` | `internal/repository/sql_customer_membership_repo.go` | User-plan assignment, expiry, renewal |
| `AffiliateCode` | `internal/repository/sql_affiliate_code_repo.go` | Code generation, validation, usage tracking |
| `AffiliateReferral` | `internal/repository/sql_affiliate_referral_repo.go` | Referral attribution, reward calculation |
| `ConsentRecord` | `internal/repository/sql_consent_repo.go` | Consent storage, withdrawal, audit trail |
| `FavoriteRestaurant` | `internal/repository/sql_favorite_repo.go` | Add/remove/list favorite restaurants |
| `RestaurantOwner` | `internal/repository/sql_restaurant_owner_repo.go` | Owner verification, restaurant assignment |
| `DeliveryAgent` | `internal/repository/sql_delivery_agent_repo.go` | Agent onboarding, verification, availability |
| `CustomerNotificationPreference` | `internal/repository/sql_notification_pref_repo.go` | Push/email/SMS opt-in per purpose |
| `AuditEvent` | `internal/repository/sql_audit_repo.go` | Immutable audit log, tamper-evident chain |
| `FraudEvent` | `internal/repository/sql_fraud_event_repo.go` | Fraud event storage, risk scoring linkage |

### 2.4 Entities to Create

| Entity | Go File | Fields |
|--------|---------|--------|
| `Admin` | `internal/entity/admin.go` | id, email, password_hash, role, created_at |
| `RefreshToken` | `internal/entity/refresh_token.go` | id, user_id, token_hash, expires_at, revoked_at |
| `DeviceToken` | `internal/entity/device_token.go` | id, user_id, token, platform (fcm/apns), active |
| `ApiKey` | `internal/entity/api_key.go` | id, key_hash, name, scopes, expires_at, revoked_at |
| `Tenant` | `internal/entity/tenant.go` | id, domain, name, compliance_mode, created_at |
| `MembershipPlan` | `internal/entity/membership_plan.go` | id, name, price, features, limits |
| `CustomerMembership` | `internal/entity/customer_membership.go` | id, customer_id, plan_id, starts_at, expires_at |
| `AffiliateCode` | `internal/entity/affiliate_code.go` | id, code, affiliate_id, created_at, uses |
| `AffiliateReferral` | `internal/entity/affiliate_referral.go` | id, referrer_id, referee_id, code, reward_paid |
| `ConsentRecord` | `internal/entity/consent_record.go` | id, customer_id, purpose, granted, granted_at, withdrawn_at |
| `FavoriteRestaurant` | `internal/entity/favorite.go` | id, customer_id, restaurant_id, created_at |
| `RestaurantOwner` | `internal/entity/restaurant_owner.go` | id, user_id, restaurant_id, verified_at |
| `DeliveryAgent` | `internal/entity/delivery_agent.go` | id, user_id, phone, vehicle_type, verified, online |
| `CustomerNotificationPreference` | `internal/entity/notification_pref.go` | id, customer_id, purpose, channel, enabled |
| `AuditEvent` | `internal/entity/audit_event.go` | id, actor_id, action, resource, metadata, created_at, signature |
| `FraudEvent` | `internal/entity/fraud_event.go` | id, customer_id, event_type, risk_score, action_taken, created_at |

---

## PHASE 3 — CATALOG SERVICE (100% Business Logic)

### 3.1 Controllers to Implement

| Java Controller | Endpoints | Go File | Status |
|-----------------|-----------|---------|--------|
| `RestaurantController` | `/restaurants` (GET), `/restaurants/{id}` (GET), `/restaurants/{restaurantId}/menu` (GET), `/restaurants/{restaurantId}/owner` (GET), `/restaurants/stats` (GET), `/restaurants/top` (GET) | `internal/handler/catalog_handler.go` | ❌ Missing |
| `RestaurantOwnerController` | `/api/v1/admin/restaurants/{restaurantId}/approve` (PUT), `/suspend` (PUT), `/onboarding` (PUT), `/commission` (PUT), `/settle-payouts` (PUT) | `internal/handler/admin_restaurant_handler.go` | ✅ Partial |
| `AdminRestaurantController` | `/api/v1/admin/restaurants` (GET), `/api/v1/admin/reviews/moderation` (GET) | `internal/handler/admin_restaurant_handler.go` | ✅ Partial |
| `CuisineController` | `/api/v1/cuisines/{id}` (GET) | `internal/handler/catalog_handler.go` | ❌ Missing |
| `MenuCategoryController` | `/api/v1/menu/categories` (POST), `/api/v1/menu/categories/{categoryId}` (PUT/DELETE), `/api/v1/menu/categories/restaurant/{restaurantId}` (GET) | `internal/handler/catalog_handler.go` | ✅ Partial |
| `MenuCategoryCompatController` | `/{categoryId}` (DELETE/PUT) | `internal/handler/catalog_handler.go` | ❌ Missing |
| `MenuOpsController` | `/api/v1/menu/items` (GET/POST), `/api/v1/menu/items/{id}` (PUT/DELETE), `/api/v1/menu/items/restaurant/{restaurantId}` (GET), `/api/v1/menu/items/{id}/toggle-availability` (PUT), `/api/v1/menu/ops/:id/availability` (PUT) | `internal/handler/menu_ops_handler.go` | ✅ Partial |
| `MenuBulkController` | `/api/v1/menu/items/{id}/image/upload-url` (POST) | `internal/handler/catalog_handler.go` | ❌ Missing |
| `InternalMenuController` | `/internal/menu/snapshot` (GET) | `internal/handler/catalog_handler.go` | ✅ Partial |
| `MenuVersionController` | `/{versionId}` (GET), `/{versionId}/preview` (GET), `/{versionId}/publish` (POST) | `internal/handler/catalog_handler.go` | ❌ Missing |
| `ReviewController` | `/reviews` (POST), `/reviews/menu-items/{menuItemId}` (GET), `/reviews/restaurant/{restaurantId}` (GET), `/reviews/my-reviews` (GET), `/reviews/{reviewId}` (DELETE), `/reviews/{reviewId}/response` (POST), `/api/v1/admin/reviews/{reviewId}/approve` (PUT), `/api/v1/admin/reviews/{reviewId}/moderate` (POST) | `internal/handler/catalog_handler.go` | ❌ Missing |
| `SearchController` (catalog) | `/search`, `/search/autocomplete`, `/search/suggest`, `/search/restaurants`, `/search/menu-items` | `internal/handler/search_handler.go` | ✅ Partial |
| `SearchController` (search) | `/search/ranked` | `internal/handler/search_reco_handler.go` | ✅ Partial |
| `RecommendationController` | `/recommendations/for-you`, `/recommendations/trending`, `/recommendations/reorder`, `/recommendations/collaborative`, `/recommendations/time-aware`, `/recommendations/feed-rank` | `internal/handler/search_reco_handler.go` | ✅ Partial |
| `PromotionEvaluateController` | `/promotions/evaluate` (POST) | `internal/handler/promo_banner_handler.go` | ✅ Partial |
| `PublicBrowseController` | `/restaurants/public` (GET), `/restaurants/public/{id}` (GET), `/restaurants/public/cuisines/{cuisineID}` (GET), `/restaurants/public/search` (GET), `/restaurants/public/nearby` (GET), `/restaurants/public/filter` (GET), `/feed` (GET), `/feed/banners` (GET) | `internal/handler/public_browse_handler.go` | ✅ Partial |
| `AutocompleteController` | `/search/autocomplete` | `internal/handler/search_handler.go` | ✅ Partial |
| `DynamicPricingController` | `/api/v1/pricing/restaurants/{restaurantId}/rules` (GET/POST), `/api/v1/pricing/rules/{ruleId}` (PUT/DELETE), `/api/v1/pricing/restaurants/{restaurantId}/happy-hour` (GET) | `internal/handler/catalog_handler.go` | ❌ Missing |
| `InventoryAlertController` | `/api/v1/inventory/alerts/restaurants/{restaurantId}` (GET), `/api/v1/inventory/alerts/{alertId}/acknowledge` (PUT) | `internal/handler/catalog_handler.go` | ❌ Missing |
| `InventoryStockReservationController` | `/reserve` (POST) | `internal/handler/catalog_handler.go` | ❌ Missing |
| `ExperimentAdminController` | `/experiments` (GET/POST), `/experiments/{key}` (PUT) | `internal/handler/catalog_handler.go` | ❌ Missing |
| `FeedController` | `/feed-rank` (GET), `/for-you` (GET), `/time-aware` (GET) | `internal/handler/search_reco_handler.go` | ✅ Partial |
| `SurpriseMeController` | `/customers/surprise-me` (GET), `/surprise-me` (GET) | `internal/handler/search_handler.go` | ✅ Partial |
| `TenantController` | `/api/v1/platform/tenants/{domain}` (GET), `/api/v1/platform/cities` (GET) | `internal/handler/catalog_handler.go` | ❌ Missing |

### 3.2 Services to Implement

| Java Service | Go File | Business Logic |
|--------------|---------|----------------|
| `RestaurantService` | `internal/service/restaurant_service.go` | CRUD restaurants, onboarding workflow, approval/suspend, stats, owner assignment |
| `RestaurantQueryService` | `internal/service/restaurant_query.go` | Search/filter restaurants, nearby search, cuisine filter, public browse |
| `RestaurantAdminService` | `internal/service/restaurant_ops.go` | Admin restaurant list, commission management, payout settlement, onboarding status |
| `RestaurantDashboardService` | `internal/service/restaurant_ops.go` | Owner dashboard stats, revenue, order volume, ratings |
| `RestaurantBusyService` | `internal/service/busy_store.go` | Busy mode toggle, capacity management |
| `CuisineService` | `internal/service/catalog_service.go` | CRUD cuisines, cuisine-based restaurant filter |
| `MenuCategoryService` | `internal/service/catalog_service.go` | Menu category CRUD, hierarchy, restaurant association |
| `MenuSearchService` | `internal/service/search_service.go` | Menu item search, autocomplete, suggestions |
| `MenuVersionService` | `internal/service/catalog_service.go` | Version creation, preview, publish, rollback |
| `PromotionEngineService` | `internal/service/promotion_engine.go` | Promotion eligibility, discount calculation, stack rules |
| `PromotionAdminService` | `internal/service/promo_banner_admin.go` | Promotion CRUD, campaign management, best-discount selection |
| `PromotionCampaignService` | `internal/service/promo_banner_admin.go` | Campaign lifecycle, usage tracking, budget enforcement |
| `PromoBannerService` | `internal/service/promo_banner_admin.go` | Banner CRUD, targeting rules, impression tracking |
| `PromoBannerAdminService` | `internal/service/promo_banner_admin.go` | Admin banner management, approval workflow |
| `StockReservationService` | `internal/service/catalog_service.go` | Stock reservation, release, low-stock alerts |
| `InventoryAlertService` | `internal/service/catalog_service.go` | Alert creation, acknowledgment, restaurant alert list |
| `DynamicPricingService` | `internal/service/catalog_service.go` | Pricing rule CRUD, happy-hour calculation, surge pricing |
| `ReviewService` | `internal/service/catalog_service.go` | Review CRUD, moderation, owner response, rating aggregation |
| `SearchService` | `internal/service/search_service.go` | Elasticsearch indexing, search query execution, faceted search |
| `OptimizedSearchService` | `internal/service/search_es_backend.go` | Optimized ES queries, projection reading, search reconciliation |
| `RecommendationService` | `internal/service/personalization_service.go` | For-you, trending, collaborative, time-aware, feed-rank recommendations |
| `RecommendationQueryService` | `internal/service/search_reco.go` | Personalized recommendation queries, customer affinity |
| `AutocompleteService` | `internal/service/search_service.go` | Trie-based autocomplete, suggest |
| `TenantService` | `internal/service/catalog_service.go` | Tenant management, domain routing |
| `LocationService` | `internal/service/catalog_service.go` | Geo search, nearby restaurants, distance calculation |

### 3.3 Entities to Create

| Entity | Go File |
|--------|---------|
| `Restaurant` | `internal/entity/entity.go` |
| `MenuItem` | `internal/entity/entity.go` |
| `MenuCategory` | `internal/entity/entity.go` |
| `MenuVersion` | `internal/entity/entity.go` |
| `Review` | `internal/entity/entity.go` |
| `Cuisine` | `internal/entity/entity.go` |
| `CustomizationChoice` | `internal/entity/entity.go` |
| `CustomizationOption` | `internal/entity/entity.go` |
| `DynamicPricingRule` | `internal/entity/entity.go` |
| `InventoryAlert` | `internal/entity/entity.go` |
| `PromoBanner` | `internal/entity/entity.go` |
| `PromotionCampaign` | `internal/entity/entity.go` |
| `MenuItemSearchEntity` | `internal/entity/entity.go` |
| `RestaurantSearchEntity` | `internal/entity/entity.go` |
| `RestaurantDocument` | `internal/entity/entity.go` |
| `Tenant` | `internal/entity/entity.go` |

### 3.4 Repositories to Create

| Repo | Go File | Business Logic |
|------|---------|----------------|
| `CuisineRepository` | `internal/repository/catalog_repository.go` | ✅ Exists |
| `MenuCategoryRepository` | `internal/repository/catalog_repository.go` | ✅ Exists |
| `RestaurantRepository` | `internal/repository/catalog_repository.go` | ❌ Missing |
| `MenuItemRepository` | `internal/repository/catalog_repository.go` | ❌ Missing |
| `ReviewRepository` | `internal/repository/catalog_repository.go` | ❌ Missing |
| `CustomizationChoiceRepository` | `internal/repository/catalog_repository.go` | ❌ Missing |
| `CustomizationOptionRepository` | `internal/repository/catalog_repository.go` | ❌ Missing |
| `TenantRepository` | `internal/repository/catalog_repository.go` | ❌ Missing |
| `SearchProjectionRepository` | `internal/repository/catalog_repository.go` | ❌ Missing (ES-backed) |
| `DynamicPricingRepository` | `internal/repository/catalog_repository.go` | ❌ Missing |
| `InventoryAlertRepository` | `internal/repository/catalog_repository.go` | ❌ Missing |
| `PromoBannerRepository` | `internal/repository/catalog_repository.go` | ❌ Missing |
| `PromotionCampaignRepository` | `internal/repository/catalog_repository.go` | ❌ Missing |
| `MenuVersionRepository` | `internal/repository/catalog_repository.go` | ❌ Missing |
| `StockReservationRepository` | `internal/repository/catalog_repository.go` | ❌ Missing |

---

## PHASE 4 — COMMERCE SERVICE (100% Business Logic)

### 4.1 Controllers to Implement

| Java Controller | Endpoints | Go File | Status |
|-----------------|-----------|---------|--------|
| `OrderController` | `/orders` (POST), `/orders/{orderId}` (GET), `/orders/{orderId}/cancel` (POST), `/orders/{orderId}/details` (GET), `/orders` (GET list) | `internal/handler/handler.go` | ✅ Partial |
| `CustomerOrderController` | `/customers/{customerId}/orders` (POST/GET) | `internal/handler/handler.go` | ❌ Missing |
| `OrderOpsController` | `/api/v1/orders/restaurant/{restaurantId}` (GET), `/kitchen-queue` (GET), `/pending` (GET), `/cursor` (GET), `/accept/ready/assign-delivery` (PUT), `/delivery/my-deliveries` (GET), `/picked-up/delivered` (PUT) | `internal/handler/advanced_handler.go` | ❌ Missing |
| `OrderAssistController` | `/customers/{customerId}/reorder/{pastOrderId}` (POST) | `internal/handler/advanced_handler.go` | ❌ Missing |
| `OrderStreamController` | `/orders/stream/kitchen/{restaurantId}` (SSE), `/orders/stream/customer/{orderId}` (SSE), `/orders/stream/rider` (SSE), `/orders/stream/customer-token/{orderId}` (SSE), `/orders/{orderId}/tracking-token` (POST) | `internal/handler/advanced_handler2.go` | ✅ Partial |
| `OrderGrowthController` | `/orders/{orderId}/timeline` (GET), `/orders/{orderId}/status/{status}` (POST) | `internal/handler/advanced_handler.go` | ❌ Missing |
| `CouponController` | `/coupons/active` (GET), `/coupons/validate` (GET), `/coupons` (POST/PUT/DELETE) | `internal/handler/coupon_order_handler.go` | ✅ Partial |
| `GroupOrderController` | `/customers/{customerId}/group-orders` (POST), `/{groupOrderId}/join` (POST), `/{groupOrderId}/members` (GET) | `internal/handler/coupon_order_handler.go` | ❌ Missing |
| `CartController` | `/customers/{customerId}/cart/items` (POST), `/customers/{customerId}/cart` (GET), `/customers/{customerId}/cart/subtotal` (GET), `/customers/{customerId}/cart` (DELETE) | `internal/handler/coupon_order_handler.go` | ❌ Missing |
| `SubscriptionController` | `/subscriptions` (POST), `/customers/{customerId}/subscriptions` (GET), `/customers/{customerId}/subscriptions/{planId}/cancel` (POST) | `internal/handler/coupon_order_handler.go` | ❌ Missing |
| `GiftCardController` | `/gift-cards/issue` (POST), `/gift-cards/redeem` (POST), `/gift-cards/{code}` (GET) | `internal/handler/coupon_order_handler.go` | ❌ Missing |
| `DisputeController` (commerce) | `/customers/orders/{orderId}/disputes` (POST), `/customers/disputes` (GET), `/admin/disputes` (GET), `/admin/disputes/{disputeId}` (GET), `/admin/disputes/{disputeId}/resolve` (POST), `/admin/disputes/auto-resolve` (POST) | `internal/handler/handler.go` | ❌ Missing |
| `InternalOrderController` | `/internal/orders/{orderId}/customer` (GET) | `internal/handler/advanced_handler.go` | ❌ Missing |
| `AdminOrderInternalController` | `/internal/admin/orders` (GET) | `internal/handler/advanced_handler.go` | ❌ Missing |
| `DeliveryTruthAliasController` | `/delivery-truth/orders/{orderId}/eta` (GET) | `internal/handler/advanced_handler.go` | ❌ Missing |
| `InternalRecommendationController` | `/internal/recommendations/customers/{customerId}/item-frequencies` (GET), `/restaurant-affinities` (GET), `/co-ordered` (POST) | `internal/handler/advanced_handler.go` | ❌ Missing |
| `LegacyOrderCompatController` | `/orders/customer/create` (POST), `/orders/customer/create/jobs/{jobId}` (GET), `/orders/customer/my-orders` (GET), `/orders/customer/my-orders/cursor` (GET), `/orders/customer/{orderId}` (GET), `/orders/customer/{orderId}/cancel` (POST), `/orders/customer/track/{orderId}` (GET), `/orders/customer/scheduled-orders` (GET), `/orders/customer/scheduled-orders/cursor` (GET), `/orders/customer/batch` (GET), `/orders/customer/export/orders` (GET), `/orders/customer/create-batch` (POST), `/orders/customer/scheduled-orders/{orderId}/cancel` (PUT), `/orders/customer/stats` (GET) | `internal/handler/advanced_handler.go` | ❌ Missing |
| `LegacyCartCompatController` | `/cart/add` (POST), `/cart` (GET), `/cart/clear` (POST), `/cart/apply-coupon` (POST) | `internal/handler/advanced_handler.go` | ❌ Missing |
| `SocialSelfCompatController` | `/customers/group-orders` (POST), `/customers/group-orders/{groupOrderId}` (GET), `/customers/group-orders/{groupOrderId}/invite` (POST), `/customers/group-orders/{groupOrderId}/place` (POST), `/customers/group-orders/{groupOrderId}/split` (POST), `/customers/subscriptions` (POST/GET), `/customers/subscriptions/{planId}/cancel` (POST), `/gift-cards/purchase` (POST), `/gift-cards/my-cards` (GET), `/gift-cards/received` (GET) | `internal/handler/advanced_handler.go` | ❌ Missing |
| `OrderAdjunctController` | `/orders/{orderId}/invoice` (GET), `/orders/{orderId}/invoice/pdf` (GET), `/orders/customer/{orderId}/track` (GET), `/orders/delivery-truth/{orderId}/eta` (GET), `/orders/delivery/{orderId}/proof/otp` (POST), `/orders/delivery/{orderId}/proof/photo/upload-url` (POST), `/orders/delivery/{orderId}/proof/verify` (POST), `/orders/delivery/{orderId}/proof` (GET) | `internal/handler/advanced_handler.go` | ❌ Missing |
| `PaymentController` | `/payments` (POST), `/payments/{paymentId}` (GET), `/payments/orders/{orderId}` (GET) | `internal/handler/handler.go` | ✅ Partial |
| `PaymentOperationsController` | `/payments/{paymentId}/refund` (POST), `/payments/{paymentId}/dunning` (POST), `/dunning/pending` (GET), `/commission/tiers` (GET/POST), `/settlement` (POST), `/webhook/payment` (POST) | `internal/handler/advanced_handler.go` | ❌ Missing |
| `PaymentWebhookController` | `/payments/webhooks/razorpay` (POST) | `internal/handler/handler.go` | ✅ Partial |
| `WalletController` | `/customers/{customerId}/wallet` (GET), `/customers/{customerId}/wallet/top-up` (POST), `/wallet/transactions` (GET), `/wallet/transactions/cursor` (GET), `/internal/wallet/credit` (POST), `/internal/wallet/debit` (POST), `/customers/wallet/balance` (GET), `/customers/wallet/add-money` (POST), `/customers/wallet/top-up` (POST) | `internal/handler/handler.go` | ✅ Partial |
| `InternalPaymentController` | `/internal/payments/charge` (POST), `/internal/payments/{paymentId}/refund` (POST) | `internal/handler/handler.go` | ❌ Missing |
| `DeliveryPaymentController` | `/internal/delivery/cod-wallet/{agentId}` (GET), `/internal/delivery/cod-wallet/{agentId}/credit` (POST), `/internal/delivery/cod-wallet/{agentId}/debit` (POST), `/internal/delivery/earnings/record` (POST), `/internal/delivery/earnings/{agentId}` (GET), `/internal/delivery/earnings/{earningId}/mark-paid` (POST) | `internal/handler/advanced_handler.go` | ❌ Missing |
| `DeliveryController` | `/deliveries/orders/{orderId}/assign` (POST), `/deliveries/orders/{orderId}/delivered` (POST) | `internal/handler/advanced_handler.go` | ✅ Partial |
| `RiderSelfController` | `/delivery/profile` (GET/PUT), `/delivery/toggle-availability` (PUT), `/delivery/update-location` (PUT), `/delivery/earnings/summary` (GET), `/delivery/earnings` (GET), `/delivery/earnings/cursor` (GET), `/delivery/available-orders` (GET), `/delivery/active-deliveries` (GET), `/delivery/delivery-history` (GET), `/delivery/{orderId}/accept` (POST), `/delivery/batches` (POST), `/delivery/batches/active` (GET) | `internal/handler/advanced_handler.go` | ❌ Missing |
| `RiderWalletController` | `/deliveries/riders/{agentId}/cod-wallet` (GET), `/deliveries/riders/{agentId}/cod-wallet/credit` (POST), `/deliveries/riders/{agentId}/cod-wallet/debit` (POST), `/earnings` (POST), `/riders/{agentId}/earnings` (GET), `/earnings/{earningId}/mark-paid` (POST) | `internal/handler/advanced_handler.go` | ❌ Missing |
| `AdminZoneController` | `/admin/zones` (GET/POST), `/admin/zones/{zoneId}` (PUT/DELETE), `/admin/cities` (GET/POST), `/admin/cities/{cityId}` (PUT/DELETE) | `internal/handler/advanced_handler.go` | ❌ Missing |
| `CityInternalController` | `/internal/cities` (GET/POST) | `internal/handler/advanced_handler.go` | ❌ Missing |
| `ServiceabilityController` | `/zones` (POST/GET), `/{zoneId}/surge` (POST/GET) | `internal/handler/advanced_handler.go` | ❌ Missing |
| `ServiceabilityCheckController` | `/serviceability/zones` (GET), `/serviceability/check` (GET) | `internal/handler/advanced_handler.go` | ❌ Missing |

### 4.2 Services to Implement

| Java Service | Go File | Business Logic |
|--------------|---------|----------------|
| `OrderService` | `internal/service/service.go` | Order creation, validation, status transitions, cancellation |
| `OrderCreationService` | `internal/service/service.go` | Atomic order creation with inventory reservation |
| `OrderLifecycleService` | `internal/service/service.go` | Status transitions, event publishing, timeline |
| `OrderStatusService` | `internal/service/service.go` | Status query, transition validation |
| `OrderQueryService` | `internal/service/order_query.go` | Order list, cursor pagination, customer orders, restaurant orders |
| `OrderReorderService` | `internal/service/service.go` | Reorder from past order, cart reconstruction |
| `OrderInvoiceService` | `internal/service/order_invoice.go` | Invoice generation, PDF rendering, email delivery |
| `OrderTimelineService` | `internal/service/service.go` | Timeline events, customer-facing tracking |
| `OrderEtaService` | `internal/service/service.go` | ETA calculation, delivery time estimation |
| `OrderEventPublisher` | `internal/service/event_publisher.go` | Order events to outbox/Kafka |
| `OrderSagaCompensationService` | `internal/service/saga.go` | Saga compensation on failure, rollback |
| `PaymentSagaEventConsumer` | `internal/service/saga.go` | Consume payment events, update order state |
| `SagaOutcome` | `internal/service/saga.go` | Saga result aggregation, success/failure handling |
| `StuckOrderSweep` | `internal/service/service.go` | Detect and resolve stuck orders |
| `ScheduledOrderProcessor` | `internal/service/service.go` | Process scheduled/recurring orders |
| `ScheduledOrderValidator` | `internal/service/service.go` | Validate scheduled order constraints |
| `SubscriptionService` | `internal/service/service.go` | Subscription CRUD, renewal, cancellation |
| `SubscriptionScheduler` | `internal/service/service.go` | Schedule recurring order generation |
| `CartService` | `internal/service/service.go` | Cart CRUD, item add/remove, subtotal calculation |
| `CartRecoveryService` | `internal/service/service.go` | Recover abandoned carts |
| `CouponService` | `internal/service/coupon_lifecycle.go` | Coupon validation, usage tracking, expiration |
| `CouponLifecycleService` | `internal/service/coupon_lifecycle.go` | Coupon lifecycle, bulk operations |
| `GroupOrderService` | `internal/service/service.go` | Group order creation, join, split, member management |
| `SocialOrderService` | `internal/service/service.go` | Convert social post to order, order-from-post |
| `OrderArchiveService` | `internal/service/service.go` | Archive old orders, export |
| `AsyncOrderCreateService` | `internal/service/service.go` | Async order creation with job tracking |
| `OrderCreateIdempotencyService` | `internal/service/idempotency.go` | Idempotent order creation, deduplication |
| `OrderCreateJobService` | `internal/service/service.go` | Background job processing for order creation |
| `AccountLookupServiceImpl` | `internal/service/service.go` | Customer account lookup for orders |
| `PaymentService` | `internal/service/payment_delivery.go` | Payment processing, authorization, capture |
| `WalletService` | `internal/service/payment_delivery.go` | Wallet balance, top-up, transactions |
| `CodWalletService` | `internal/service/payment_delivery.go` | COD wallet for riders, credit/debit |
| `WalletTransaction` | `internal/service/payment_delivery.go` | Transaction recording, cursor pagination |
| `AutoRefundService` | `internal/service/auto_refund.go` | Automatic refund processing, eligibility |
| `DunningService` | `internal/service/service.go` | Failed payment retry, dunning cycles |
| `CommissionTierService` | `internal/service/payment_delivery.go` | Commission tier management, calculation |
| `SettlementService` | `internal/service/payment_delivery.go` | Restaurant/ rider settlement runs |
| `SettlementAutomationService` | `internal/service/payment_delivery.go` | Automated settlement scheduling |
| `InternalPaymentService` | `internal/service/payment_delivery.go` | Internal service-to-service payment calls |
| `WebhookService` | `internal/service/payment_delivery.go` | Payment webhook handling (razorpay, etc.) |
| `RiderEarningService` | `internal/service/payment_delivery.go` | Rider earnings calculation, payout |
| `OrderAmountResolver` | `internal/service/payment_delivery.go` | Resolve order amount with discounts/tax |
| `DeliveryService` | `internal/service/payment_delivery.go` | Delivery assignment, tracking, completion |
| `DeliveryOpsService` | `internal/service/payment_delivery.go` | Delivery operations, batch management |
| `DeliveryEventPublisher` | `internal/service/payment_delivery.go` | Delivery events to outbox/Kafka |
| `EtaService` | `internal/service/payment_delivery.go` | ETA calculation with distance matrix |
| `RiderOpsService` | `internal/service/payment_delivery.go` | Rider onboarding, verification, availability |
| `RiderProximityMatcher` | `internal/service/payment_delivery.go` | Match nearby riders to orders |
| `RiderLocationRetentionService` | `internal/service/payment_delivery.go` | Store rider location history |
| `RiderLocationRetentionScheduler` | `internal/service/payment_delivery.go` | Schedule location cleanup |
| `HaversineDistanceCalculator` | `internal/service/payment_delivery.go` | Haversine distance calculation |
| `RoadNetworkDistanceCalculator` | `internal/service/payment_delivery.go` | Road network distance (OSRM/Google) |
| `DefaultEtaPort` | `internal/service/payment_delivery.go` | Default ETA implementation |
| `DistanceCalculator` | `internal/service/payment_delivery.go` | Distance calculator interface |
| `EtaDestinationResolver` | `internal/service/payment_delivery.go` | Resolve delivery destination |
| `EtaPort` | `internal/service/payment_delivery.go` | ETA port interface |

### 4.3 Entities to Create

| Entity | Go File |
|--------|---------|
| `Order` | `internal/entity/entity.go` |
| `OrderItem` | `internal/entity/entity.go` |
| `OrderTimelineEvent` | `internal/entity/entity.go` |
| `OrderInvoice` | `internal/entity/entity.go` |
| `OrderEtaSnapshot` | `internal/entity/entity.go` |
| `OrderDeliveryProof` | `internal/entity/entity.go` |
| `Cart` | `internal/entity/entity.go` |
| `CartItem` | `internal/entity/entity.go` |
| `Coupon` | `internal/entity/entity.go` |
| `CouponUsage` | `internal/entity/entity.go` |
| `GiftCard` | `internal/entity/entity.go` |
| `GiftOrder` | `internal/entity/entity.go` |
| `GroupOrder` | `internal/entity/entity.go` |
| `GroupOrderMember` | `internal/entity/entity.go` |
| `Subscription` | `internal/entity/entity.go` |
| `SubscriptionPlan` | `internal/entity/entity.go` |
| `SubscriptionDelivery` | `internal/entity/entity.go` |
| `Payment` | `internal/entity/entity.go` |
| `WalletBalance` | `internal/entity/entity.go` |
| `WalletTransaction` | `internal/entity/entity.go` |
| `AgentCodWallet` | `internal/entity/entity.go` |
| `CodWalletLedger` | `internal/entity/entity.go` |
| `CommissionTier` | `internal/entity/entity.go` |
| `DunningRun` | `internal/entity/entity.go` |
| `RestaurantSettlement` | `internal/entity/entity.go` |
| `SettlementRun` | `internal/entity/entity.go` |
| `RiderEarning` | `internal/entity/entity.go` |
| `DeliveryAgent` | `internal/entity/entity.go` |
| `DeliveryAssignment` | `internal/entity/entity.go` |
| `CityConfig` | `internal/entity/entity.go` |
| `DeliveryZone` | `internal/entity/entity.go` |
| `ZoneSurgeRule` | `internal/entity/entity.go` |
| `AgentActiveLoad` | `internal/entity/entity.go` |
| `AgentShift` | `internal/entity/entity.go` |
| `RiderDeliveryBatch` | `internal/entity/entity.go` |
| `RiderDeliveryBatchOrder` | `internal/entity/entity.go` |
| `RiderLocationUpdate` | `internal/entity/entity.go` |

### 4.4 Repositories to Create

| Repo | Go File |
|------|---------|
| `OrderRepository` | `internal/repository/repository.go` |
| `OrderItemRepository` | `internal/repository/sql_order_item.go` | ✅ Exists |
| `PaymentRepository` | `internal/repository/payment_delivery.go` | ✅ Partial |
| `WalletRepository` | `internal/repository/payment_delivery.go` | ✅ Partial |
| `CouponRepository` | `internal/repository/sql_commerce_ext.go` | ✅ Partial |
| `SubscriptionRepository` | `internal/repository/sql_subscription.go` | ✅ Partial |
| `DeliveryAgentRepository` | `internal/repository/repository.go` | ❌ Missing |
| `DeliveryZoneRepository` | `internal/repository/repository.go` | ❌ Missing |
| `CityRepository` | `internal/repository/repository.go` | ❌ Missing |
| `RiderEarningRepository` | `internal/repository/repository.go` | ❌ Missing |
| `SettlementRepository` | `internal/repository/repository.go` | ❌ Missing |
| `CommissionTierRepository` | `internal/repository/repository.go` | ❌ Missing |
| `DunningRepository` | `internal/repository/repository.go` | ❌ Missing |
| `CartRepository` | `internal/repository/repository.go` | ❌ Missing |
| `GroupOrderRepository` | `internal/repository/repository.go` | ❌ Missing |
| `GiftCardRepository` | `internal/repository/repository.go` | ❌ Missing |
| `InvoiceRepository` | `internal/repository/repository.go` | ❌ Missing |
| `IdempotencyRepository` | `internal/repository/repository.go` | ❌ Missing |
| `OutboxRepository` | `internal/repository/repository.go` | ❌ Missing (platform-lib) |

---

## PHASE 5 — ENGAGEMENT SERVICE (100% Business Logic)

### 5.1 Controllers to Implement

| Java Controller | Endpoints | Go File | Status |
|-----------------|-----------|---------|--------|
| `PostController` | `/social/posts` (POST), `/social/posts/{id}` (GET), `/social/posts/user/{userId}` (GET), `/social/posts/restaurant/{restaurantId}` (GET), `/social/posts/{postId}/comments` (GET), `/social/posts/{postId}/like` (POST), `/social/posts/{postId}/like` (DELETE), `/social/posts/{postId}/comments` (POST), `/social/posts/{postId}/order` (POST), `/social/feed/nearby` (GET) | `internal/handler/advanced_handler.go` | ✅ Partial |
| `OrderFromPostController` | `/social/posts/{postId}/order` (POST) | `internal/handler/advanced_handler.go` | ❌ Missing |
| `ChatController` | `/chat/sessions` (POST), `/chat/sessions/{sessionId}` (GET), `/chat/sessions/{sessionId}/messages` (GET/POST), `/chat/sessions/{sessionId}/close` (POST), `/chat/messages/{messageId}/attachments` (POST) | `internal/handler/handler.go` | ✅ Partial |
| `SupportChatController` | `/support/chat/rooms` (POST), `/support/chat/rooms/{roomId}/messages` (POST), `/support/chat/alerts` (POST) | `internal/handler/handler.go` | ✅ Partial |
| `FraudAlertController` | `/fraud/alerts/{publicId}/review` (POST) | `internal/handler/advanced_handler.go` | ❌ Missing |
| `FraudController` | `/fraud` (POST), `/fraud/cases` (GET), `/fraud/cases/{caseId}` (GET), `/fraud/cases/{caseId}/review` (POST), `/fraud/alerts` (GET), `/fraud/review-queue` (GET), `/fraud/review-queue/{eventId}/action` (POST), `/fraud/dashboard` (GET), `/fraud/events` (GET), `/fraud/pending` (GET), `/fraud/stats` (GET), `/fraud/summary` (GET), `/score` (GET) | `internal/handler/advanced_handler.go` | ✅ Partial |
| `LoyaltySelfController` | `/customers/{customerId}/loyalty` (GET), `/customers/{customerId}/loyalty/calculate` (GET), `/customers/{customerId}/loyalty/credit` (POST), `/customers/{customerId}/loyalty/redeem` (POST), `/rewards` (GET) | `internal/handler/handler.go` | ✅ Partial |
| `GrowthController` | `/campaigns` (GET/POST), `/campaigns/{campaignId}` (GET/PUT/DELETE), `/campaigns/active` (GET), `/campaigns/best-discount` (GET) | `internal/handler/advanced_handler.go` | ❌ Missing |
| `ReferralController` | `/referral/apply` (POST), `/customers/{customerId}/referral/code` (GET), `/customers/{customerId}/referral/stats` (GET), `/codes` (GET/POST), `/codes/{id}` (PUT/DELETE), `/codes/{id}/stats` (GET), `/internal/apply` (POST), `/internal/code` (POST), `/internal/verify` (POST), `/internal/affiliate-signup` (POST) | `internal/handler/advanced_handler.go` | ❌ Missing |
| `NotificationController` | `/notifications` (POST), `/notifications/test` (POST) | `internal/handler/handler.go` | ✅ Partial |
| `LiveStreamController` | `/live/stream` (SSE), `/live/stats/connections` (GET) | `internal/handler/advanced_handler.go` | ❌ Missing |
| `SurveyController` | `/reviews/survey` (POST), `/restaurants/{restaurantId}/survey-ratings` (GET), `/home/trending` (GET) | `internal/handler/advanced_handler.go` | ❌ Missing |
| `SupportTicketController` (admin) | `/tickets` (GET/POST), `/tickets/{ticketId}` (GET), `/admin/tickets` (GET), `/admin/tickets/{ticketId}/status` (PUT) | `internal/handler/advanced_handler.go` | ❌ Missing |

### 5.2 Services to Implement

| Java Service | Go File | Business Logic |
|--------------|---------|----------------|
| `SocialPostService` | `internal/service/service.go` | Post CRUD, visibility, feed generation |
| `SocialLikeService` | `internal/service/service.go` | Like/unlike posts, like counting |
| `LikeCounterManager` | `internal/service/service.go` | Distributed like counter, async sync |
| `LikeSyncService` | `internal/service/service.go` | Sync like counts to DB |
| `SocialFeedService` | `internal/service/service.go` | Nearby posts feed, user posts, restaurant posts |
| `PostOrderConversionService` | `internal/service/service.go` | Convert social post interaction to order |
| `OrderFromPostIdempotencyService` | `internal/service/service.go` | Idempotent order-from-post |
| `LoyaltyService` | `internal/service/service.go` | Points balance, credit, redeem, tier calculation |
| `LoyaltyCreditService` | `internal/service/service.go` | Credit points with reason, ledger entry |
| `LoyaltyReconciliationService` | `internal/service/service.go` | Reconcile loyalty ledger, fix drift |
| `ReferralTrackingService` | `internal/service/service.go` | Track referrals, attribute conversions, reward |
| `CampaignService` | `internal/service/service.go` | Campaign CRUD, targeting, budget, best-discount |
| `FraudDetectionEngine` | `internal/service/service.go` | Evaluate fraud risk, scoring rules |
| `FraudScoringEngine` | `internal/service/service.go` | Calculate fraud score, risk levels |
| `AttachmentValidator` | `internal/service/service.go` | Validate file attachments (type, size, virus scan) |
| `NotificationDispatchService` | `internal/service/notification/service.go` | Dispatch notifications via channel |
| `PushNotificationSender` | `internal/service/notification/service.go` | Send push via FCM/APNs |
| `SmsSender` | `internal/service/notification/service.go` | Send SMS via provider |
| `WhatsAppSender` | `internal/service/notification/service.go` | Send WhatsApp messages |
| `LoggingNotificationChannel` | `internal/service/notification/service.go` | Log notifications (dev mode) |
| `OrderLiveRelay` | `internal/service/service.go` | Relay order live events via Redis |
| `OrderLiveReplayStore` | `internal/service/service.go` | Store and replay order events |
| `OrderSseStreamService` | `internal/service/service.go` | SSE stream for order live updates |
| `OrderLiveEventConsumer` | `internal/service/service.go` | Consume order events from Kafka |
| `OrderLiveSseBridge` | `internal/service/service.go` | Bridge Kafka events to SSE |
| `RedisOrderLiveRelay` | `internal/service/service.go` | Redis-based order live relay |
| `RedisOrderLiveReplayStore` | `internal/service/service.go` | Redis-based replay store |
| `SseHeartbeatScheduler` | `internal/service/service.go` | SSE heartbeat to keep connections alive |
| `AffiliateService` | `internal/service/service.go` | Affiliate onboarding, code management |
| `ReferralService` | `internal/service/service.go` | Referral code generation, validation |
| `SurveyService` | `internal/service/service.go` | Survey creation, response collection, ratings |
| `TrendingDishService` | `internal/service/service.go` | Trending dish calculation, home page trending |
| `SupportTicketService` | `internal/service/service.go` | Ticket CRUD, status updates, assignment |
| `FraudCaseService` | `internal/service/service.go` | Fraud case management, review, action |
| `FraudFlagService` | `internal/service/service.go` | Fraud flag creation, review queue |
| `AttachmentService` | `internal/service/service.go` | Attachment upload, storage, retrieval |
| `ChatWebSocketService` | `internal/service/service.go` | WebSocket chat connections |
| `AIToolService` | `internal/service/service.go` | 16 AI tools (embedding, vector search, recommendation, etc.) |

### 5.3 Entities to Create

| Entity | Go File |
|--------|---------|
| `SocialPost` | `internal/entity/entity.go` |
| `PostLike` | `internal/entity/entity.go` |
| `PostComment` | `internal/entity/entity.go` |
| `PostOrderConversion` | `internal/entity/extended_entities.go` |
| `ChatSession` | `internal/entity/entity.go` |
| `ChatMessage` | `internal/entity/entity.go` |
| `Attachment` | `internal/entity/entity.go` |
| `FraudCase` | `internal/entity/entity.go` |
| `FraudFlag` | `internal/entity/entity.go` |
| `LoyaltyPointBalance` | `internal/entity/entity.go` |
| `LoyaltyPointsLedger` | `internal/entity/entity.go` |
| `ReferralRecord` | `internal/entity/entity.go` |
| `AffiliateCode` | `internal/entity/entity.go` |
| `AffiliateReferral` | `internal/entity/entity.go` |
| `ReferralRewardLedger` | `internal/entity/entity.go` |
| `UserReferralCode` | `internal/entity/entity.go` |
| `Notification` | `internal/entity/entity.go` |
| `ChatRoom` | `internal/entity/entity.go` |
| `FraudAlert` | `internal/entity/entity.go` |
| `OrderReference` | `internal/entity/entity.go` |
| `DeliverySurvey` | `internal/entity/entity.go` |
| `TrendingDish` | `internal/entity/extended_entities.go` |

### 5.4 Repositories to Create (~20)

| Repo | Go File |
|------|---------|
| `SocialPostRepository` | `internal/repository/engagement_repositories.go` |
| `PostLikeRepository` | `internal/repository/sql_comment.go` |
| `PostCommentRepository` | `internal/repository/sql_comment.go` |
| `ChatSessionRepository` | `internal/repository/sql_repositories_chat.go` | ✅ Partial |
| `ChatMessageRepository` | `internal/repository/sql_repositories_chat.go` | ✅ Partial |
| `LoyaltyPointRepository` | `internal/repository/sql_repositories_loyalty.go` | ✅ Partial |
| `ReferralRepository` | `internal/repository/engagement_repositories.go` |
| `AffiliateRepository` | `internal/repository/engagement_repositories.go` |
| `NotificationRepository` | `internal/repository/sql_notification.go` | ✅ Partial |
| `FraudCaseRepository` | `internal/repository/engagement_repositories.go` |
| `SurveyRepository` | `internal/repository/engagement_repositories.go` |
| `TrendingDishRepository` | `internal/repository/engagement_repositories.go` |
| `SupportTicketRepository` | `internal/repository/engagement_repositories.go` |
| `FraudAlertRepository` | `internal/repository/engagement_repositories.go` |
| `OrderReferenceRepository` | `internal/repository/sql_repositories_chat.go` | ✅ Partial |
| `ChatRoomRepository` | `internal/repository/sql_repositories_chat.go` | ✅ Partial |
| `AttachmentRepository` | `internal/repository/sql_repositories_chat.go` | ❌ Missing |
| `FraudFlagRepository` | `internal/repository/engagement_repositories.go` | ❌ Missing |
| `LikeCounterRepository` | `internal/repository/engagement_repositories.go` | ❌ Missing |
| `GrowthRepository` | `internal/repository/sql_repositories_growth.go` | ✅ Partial |

---

## PHASE 6 — ADMIN SERVICE (100% Business Logic)

### 6.1 Controllers to Implement

| Java Controller | Endpoints | Go File | Status |
|-----------------|-----------|---------|--------|
| `AdminController` | `/analytics` (GET), `/operations-dashboard` (GET), `/revenue` (GET) | `internal/handler/admin_controller.go` | ❌ Missing |
| `AdminGrowthController` | `/growth/restaurants` (GET), `/growth/restaurants/top` (GET), `/growth/fraud/summary` (GET) | `internal/handler/admin_ops_handler.go` | ✅ Partial |
| `AdminOperationsController` | `/operations-dashboard` (GET) | `internal/handler/admin_ops_handler.go` | ✅ Partial |
| `AdminOpsController` | `/consent/validate` (POST), `/metering/{tenantID}` (GET), `/fraud/stats` (GET), `/experiments/{key}/assign` (GET) | `internal/handler/admin_ops_handler.go` | ✅ Partial |
| `AdminPromotionController` | `/promotions` (GET/POST), `/campaigns` (GET/POST) | `internal/handler/admin_ops_handler.go` | ❌ Missing |
| `AdminUserOpsController` | `/users/{userId}/activate/deactivate/verify` (PUT), `/users` (GET), `/users/{userId}` (GET) | `internal/handler/admin_ops_handler.go` | ❌ Missing |
| `AnalyticsExportController` | `/analytics/export/orders` (GET), `/analytics/export/restaurants` (GET), `/analytics/export/riders` (GET), `/analytics/export/payments` (GET) | `internal/handler/handler.go` | ✅ Partial |
| `ChurnAdminController` | `/churn/high-risk` (GET), `/churn/rescore/{userID}` (POST) | `internal/handler/handler.go` | ✅ Partial |
| `CustomerComplianceController` | `/compliance/export` (POST), `/user/{userId}/erase` (POST GDPR) | `internal/handler/handler.go` | ❌ Missing |
| `ExperimentAdminController` | `/experiments/{key}/exposures` (GET) | `internal/handler/handler.go` | ❌ Missing |
| `FeatureFlagController` | `/feature-flags` (GET/POST), `/feature-flags/{key}` (PUT), `/feature-flags/{key}/enabled` (GET), `/flags/{name}` (GET/PUT) | `internal/handler/feature_flag_handler.go` | ✅ Partial |
| `FraudScoringController` | `/fraud/score` (GET), `/fraud/rules` (GET/POST) | `internal/handler/handler.go` | ❌ Missing |
| `SupportTicketController` | `/support/tickets` (GET), `/support/admin/tickets` (GET), `/admin/support/tickets` (GET), `/admin/support/tickets/{ticketId}/status` (PUT) | `internal/handler/admin_ops_handler.go` | ✅ Partial |
| `DisputeController` | `/customers/orders/{orderId}/disputes` (POST), `/customers/disputes` (GET), `/admin/disputes` (GET), `/admin/disputes/{disputeId}` (GET), `/admin/disputes/{disputeId}/resolve` (POST), `/admin/disputes/auto-resolve` (POST) | `internal/handler/admin_ops_handler.go` | ✅ Partial |
| `DlqManagementController` | `/dlq` (GET), `/dlq/count` (GET), `/dlq/reprocess` (POST), `/dlq/reprocess/batch` (POST), `/dlq/skip` (DELETE), `/outbox/dlq` (GET), `/outbox/dlq/pending/count` (GET) | `internal/handler/admin_ops_handler.go` | ✅ Partial |

### 6.2 Services to Implement

| Java Service | Go File | Business Logic |
|--------------|---------|----------------|
| `AnalyticsExportService` | `internal/service/analytics_export.go` | CSV export, scheduled export, file generation |
| `ChurnService` | `internal/service/service.go` | Churn scoring, high-risk customer identification, rescore |
| `ConsentService` | `internal/service/service.go` | Admin consent management, GDPR compliance |
| `DataExportService` | `internal/service/service.go` | Data export requests, file delivery |
| `DataRetentionService` | `internal/service/service.go` | Retention policy, data purging, archival |
| `FeatureFlagService` | `internal/service/feature_flag.go` | Flag evaluation, rollout percentage, targeting rules |
| `ExperimentAssignmentService` | `internal/service/experiment_assignment.go` | Experiment bucketing, exposure tracking |
| `FraudRiskScoringService` | `internal/service/fraud_scoring.go` | Risk score calculation, rule-based scoring |
| `FraudAnalyticsService` | `internal/service/service.go` | Fraud dashboards, stats, trends |
| `ApiKeyService` | `internal/service/service.go` | API key lifecycle, scope management |
| `TenantMeteringService` | `internal/service/service.go` | Tenant usage metering, billing |
| `DisputeResolutionService` | `internal/service/service.go` | Dispute resolution workflow, auto-resolve |
| `AdminQueryService` | `internal/repository/admin_query.go` | Cross-service admin queries, dashboards |
| `AuditService` | `internal/service/service.go` | Immutable audit log, event sourcing |
| `SupportTicketService` | `internal/service/service.go` | Ticket lifecycle, SLA, assignment, escalation |

### 6.3 Entities to Create

| Entity | Go File |
|--------|---------|
| `AnalyticsExportTask` | `internal/entity/entity.go` |
| `ApiKey` | `internal/entity/entity.go` |
| `AuditEvent` | `internal/entity/entity.go` |
| `ChurnScore` | `internal/entity/entity.go` |
| `ConsentRecord` | `internal/entity/entity.go` |
| `DataExportRequest` | `internal/entity/entity.go` |
| `ExperimentExposure` | `internal/entity/entity.go` |
| `FeatureFlag` | `internal/entity/entity.go` |
| `FraudEvent` | `internal/entity/entity.go` |
| `FraudReviewAction` | `internal/entity/entity.go` |
| `RestaurantOrderStat` | `internal/entity/entity.go` |
| `Dispute` | `internal/entity/entities_extended.go` |
| `SupportTicket` | `internal/entity/entities_extended.go` |

### 6.4 Repositories to Create

| Repo | Go File |
|------|---------|
| `AnalyticsExportTaskRepository` | `internal/repository/repository.go` |
| `ApiKeyRepository` | `internal/repository/repository.go` |
| `AuditEventRepository` | `internal/repository/repository.go` |
| `ChurnScoreRepository` | `internal/repository/repository.go` |
| `ConsentRecordRepository` | `internal/repository/repository.go` |
| `DataExportRequestRepository` | `internal/repository/repository.go` |
| `ExperimentExposureRepository` | `internal/repository/repository.go` |
| `FeatureFlagRepository` | `internal/repository/repository.go` |
| `FraudEventRepository` | `internal/repository/repository.go` |
| `FraudReviewActionRepository` | `internal/repository/repository.go` |
| `RestaurantOrderStatRepository` | `internal/repository/repository.go` |
| `DisputeRepository` | `internal/repository/repository.go` |
| `SupportTicketRepository` | `internal/repository/repository.go` |
| `AdminQueryRepository` | `internal/repository/admin_query.go` | ✅ Partial |

---

## PHASE 7 — GATEWAY SERVICE (100% Business Logic)

### 7.1 Filters to Complete

| Filter | Go File | Status | Business Logic |
|--------|---------|--------|----------------|
| Rate Limit | `internal/middleware/rate_limit.go` | ✅ | Redis-backed sliding window rate limiting |
| Account Lockout | `internal/middleware/account_lockout.go` | ✅ | Lua script-based lockout after N failed attempts |
| Cache | `internal/middleware/cache.go` | ✅ | Read-through cache, write-on-miss invalidation |
| Feature Flags | `internal/middleware/feature_flags.go` | ✅ | Pub/sub-based feature flag evaluation |
| Kill Switch | `internal/middleware/kill_switch.go` | ✅ | Emergency route/service kill switch |
| SSE Relay | `internal/middleware/sse_relay.go` | ✅ | SSE URI rewrite, upstream SSE passthrough |
| Secure Cookie | `internal/middleware/secure_cookie.go` | ✅ | HttpOnly, Secure, SameSite cookie handling |
| Size Limit | `internal/middleware/size_limit.go` | ✅ | 413 Request Entity Too Large |
| CORS | `internal/middleware/cors.go` | ✅ | CORS header management, origin validation |
| Hedging | `internal/middleware/hedging.go` | ✅ | Request hedging with timeout |
| Streaming Validation | `internal/middleware/request_validation.go` | ✅ | Request body validation, size limits |
| Upstream Error Mapping | `internal/middleware/upstream_unavailable.go` | ✅ | Map upstream errors to appropriate HTTP status |
| API Versioning | `internal/middleware/api_versioning.go` | ✅ | Deprecation headers, version routing |
| Authorization | `internal/middleware/authorization.go` | ✅ | JWT validation, role-based access |
| Transport Header Hygiene | `internal/middleware/transport_header_hygiene.go` | ✅ | Remove/add sensitive headers |
| Untrusted Header | `internal/middleware/untrusted_header.go` | ✅ | Strip untrusted headers |
| Errors | `internal/middleware/errors.go` | ✅ | Centralized error handling |

### 7.2 Route Table

**File:** `services/gateway/internal/router/router.go`

Need to implement config-driven route table that maps:
- `/api/v1/auth/*` → identity:8080
- `/api/v1/restaurants/*` → catalog:8081
- `/api/v1/menu/*` → catalog:8081
- `/api/v1/search/*` → catalog:8081
- `/api/v1/orders/*` → commerce:8082
- `/api/v1/payments/*` → commerce:8082
- `/api/v1/wallet/*` → commerce:8082
- `/api/v1/delivery/*` → commerce:8082
- `/api/v1/social/*` → engagement:8083
- `/api/v1/chat/*` → engagement:8083
- `/api/v1/loyalty/*` → engagement:8083
- `/api/v1/fraud/*` → engagement:8083
- `/api/v1/admin/*` → admin:8084
- `/api/v1/analytics/*` → admin:8084
- `/api/v1/disputes/*` → admin:8084
- `/api/v1/support/*` → admin:8084

---

## PHASE 8 — PLATFORM-LIB DEPTH

### 8.1 AWS Services (~30)

| Service | Go File | Business Logic |
|---------|---------|----------------|
| S3 | `aws/s3.go` | Upload, download, delete, presigned URLs |
| Secrets Manager | `aws/secrets.go` | Get secret, secret rotation, caching |
| KMS | `aws/kms.go` | Encrypt, decrypt, data key generation |
| SNS | `aws/sns.go` | Publish messages to topics |
| SQS | `aws/sqs.go` | Send, receive, delete messages |
| DynamoDB | `aws/dynamodb.go` | CRUD operations, queries |
| CloudWatch | `aws/cloudwatch.go` | Custom metrics, alarms |
| IAM | `aws/iam.go` | Role assumption, policy management |

### 8.2 Storage

| Service | Go File | Business Logic |
|---------|---------|----------------|
| S3 Store | `storage/s3_store.go` | File upload/download with multipart support |
| CloudFront | `storage/cloudfront.go` | Invalidation, signed URLs, cache behavior |

### 8.3 Security & AuthZ

| Service | Go File | Business Logic |
|---------|---------|----------------|
| Resource Ownership | `authz/resource_ownership.go` | Check if actor owns resource |
| Denial Listener | `authz/denial_listener.go` | Emit denial events for auditing |
| ABAC | `authz/abac.go` | Attribute-based access control |
| RBAC | `authz/rbac.go` | Role-based access control |
| JWT Utils | `security/jwt.go` | Token generation, validation, signing |

### 8.4 Cache

| Service | Go File | Business Logic |
|---------|---------|----------------|
| Redis Pool | `cache/redis_pool.go` | Dual pool (read/write), connection management |
| Invalidation | `cache/invalidation.go` | Pattern-based invalidation, TTL |
| Circuit Breaker | `cache/circuit_breaker.go` | Fail-fast on cache failures |

### 8.5 Scheduling

| Service | Go File | Business Logic |
|---------|---------|----------------|
| Cron | `scheduling/cron.go` | Job registration, execution, scheduling |
| Distributed Lock | `scheduling/distributed_lock.go` | Redis-based distributed locks |

### 8.6 Secrets

| Service | Go File | Business Logic |
|---------|---------|----------------|
| AWS Secrets | `secrets/aws_secrets.go` | Secret retrieval with caching |
| Vault | `secrets/vault.go` | HashiCorp Vault integration |

### 8.7 Datasource

| Service | Go File | Business Logic |
|---------|---------|----------------|
| Routing | `datasource/routing.go` | Read/write splitting, tenant routing |
| Read Replica | `datasource/read_replica.go` | Read replica connection management |

### 8.8 Kafka

| Service | Go File | Business Logic |
|---------|---------|----------------|
| Exactly-Once | `kafka/exactly_once.go` | Idempotent consumer, transactional producer |
| Consumer Group | `kafka/consumer_group.go` | Group management, rebalancing |
| Producer | `kafka/producer.go` | Message production with retries |

### 8.9 Notifier

| Service | Go File | Business Logic |
|---------|---------|----------------|
| Webhook | `notifier/webhook_sender.go` | HTTP webhook with retry, signature |
| Email | `notifier/email_sender.go` | SMTP/SES email delivery |
| SMS | `notifier/sms_sender.go` | SMS via Twilio/other provider |

---

## PHASE 9 — VALIDATION & CUTOVER

### 9.1 Build/Test/Vet

```bash
for d in platform-lib identity catalog commerce engagement admin gateway; do
  (cd services/$d && go build -buildvcs=false ./... && go vet -buildvcs=false ./... && go test -buildvcs=false ./...)
done
```

### 9.2 Contract Tests

```bash
go test ./tests/contract/...
```

Pact contract tests against real Java providers during parallel run.

### 9.3 Load Tests

```bash
k6 run tests/load/k6_script.js
```

2× peak load, all 6 services behind gateway.

### 9.4 Observability

- Wire `/metrics` endpoints (Prometheus) on all 6 services
- Configure structured logging (zap) with request IDs
- Set up alerting rules for error rates, latency, outbox lag

### 9.5 Strangler-Fig Cutover

1. Route 5% traffic through gateway to Go services
2. Monitor error rates, latency parity
3. Increase: 5% → 25% → 50% → 75% → 100%
4. Decommission Java services

---

## FILES TO CREATE (SUMMARY)

### Identity (~35 files)
```
services/identity/internal/config/config_loader.go
services/identity/internal/middleware/jwt_auth.go
services/identity/internal/handler/customer_self.go
services/identity/internal/handler/customer_account.go
services/identity/internal/handler/customer_admin.go
services/identity/internal/handler/compliance.go
services/identity/internal/handler/tenant.go
services/identity/internal/handler/affiliate.go
services/identity/internal/handler/membership.go
services/identity/internal/handler/key_rotation.go
services/identity/internal/handler/platform.go
services/identity/internal/service/address_service.go
services/identity/internal/service/account_profile_service.go
services/identity/internal/service/refresh_token_service.go
services/identity/internal/service/totp_service.go
services/identity/internal/service/membership_service.go
services/identity/internal/service/referral_service.go
services/identity/internal/service/consent_service.go
services/identity/internal/service/tenant_service.go
services/identity/internal/service/affiliate_service.go
services/identity/internal/service/event_publisher.go
services/identity/internal/repository/sql_admin_repo.go
services/identity/internal/repository/sql_refresh_token_repo.go
services/identity/internal/repository/sql_password_reset_repo.go
services/identity/internal/repository/sql_device_token_repo.go
services/identity/internal/repository/sql_api_key_repo.go
services/identity/internal/repository/sql_tenant_repo.go
services/identity/internal/repository/sql_membership_plan_repo.go
services/identity/internal/repository/sql_customer_membership_repo.go
services/identity/internal/repository/sql_affiliate_code_repo.go
services/identity/internal/repository/sql_affiliate_referral_repo.go
services/identity/internal/repository/sql_consent_repo.go
services/identity/internal/repository/sql_favorite_repo.go
services/identity/internal/repository/sql_restaurant_owner_repo.go
services/identity/internal/repository/sql_delivery_agent_repo.go
services/identity/internal/repository/sql_notification_pref_repo.go
services/identity/internal/repository/sql_audit_repo.go
services/identity/internal/repository/sql_fraud_event_repo.go
services/identity/internal/entity/admin.go
services/identity/internal/entity/refresh_token.go
services/identity/internal/entity/device_token.go
services/identity/internal/entity/api_key.go
services/identity/internal/entity/tenant.go
services/identity/internal/entity/membership_plan.go
services/identity/internal/entity/customer_membership.go
services/identity/internal/entity/affiliate_code.go
services/identity/internal/entity/affiliate_referral.go
services/identity/internal/entity/consent_record.go
services/identity/internal/entity/favorite.go
services/identity/internal/entity/restaurant_owner.go
services/identity/internal/entity/delivery_agent.go
services/identity/internal/entity/notification_pref.go
services/identity/internal/entity/audit_event.go
services/identity/internal/entity/fraud_event.go
```

### Catalog (~30 files)
```
services/catalog/internal/config/config_loader.go
services/catalog/internal/middleware/jwt_auth.go
services/catalog/internal/handler/restaurant.go
services/catalog/internal/handler/cuisine.go
services/catalog/internal/handler/menu_category.go
services/catalog/internal/handler/menu_bulk.go
services/catalog/internal/handler/menu_version.go
services/catalog/internal/handler/review.go
services/catalog/internal/handler/dynamic_pricing.go
services/catalog/internal/handler/inventory_alert.go
services/catalog/internal/handler/experiment_admin.go
services/catalog/internal/handler/tenant.go
services/catalog/internal/service/restaurant_service.go
services/catalog/internal/service/restaurant_query_service.go
services/catalog/internal/service/restaurant_admin_service.go
services/catalog/internal/service/cuisine_service.go
services/catalog/internal/service/menu_version_service.go
services/catalog/internal/service/review_service.go
services/catalog/internal/service/dynamic_pricing_service.go
services/catalog/internal/service/inventory_alert_service.go
services/catalog/internal/service/stock_reservation_service.go
services/catalog/internal/service/tenant_service.go
services/catalog/internal/service/location_service.go
services/catalog/internal/repository/sql_restaurant_repo.go
services/catalog/internal/repository/sql_menu_item_repo.go
services/catalog/internal/repository/sql_review_repo.go
services/catalog/internal/repository/sql_customization_repo.go
services/catalog/internal/repository/sql_tenant_repo.go
services/catalog/internal/repository/search_projection_repo.go
services/catalog/internal/repository/sql_dynamic_pricing_repo.go
services/catalog/internal/repository/sql_inventory_alert_repo.go
services/catalog/internal/repository/sql_promo_banner_repo.go
services/catalog/internal/repository/sql_promotion_campaign_repo.go
services/catalog/internal/repository/sql_menu_version_repo.go
services/catalog/internal/entity/restaurant.go
services/catalog/internal/entity/menu_item.go
services/catalog/internal/entity/review.go
services/catalog/internal/entity/cuisine.go
services/catalog/internal/entity/customization.go
services/catalog/internal/entity/dynamic_pricing_rule.go
services/catalog/internal/entity/inventory_alert.go
services/catalog/internal/entity/menu_version.go
services/catalog/internal/entity/tenant.go
```

### Commerce (~50 files)
```
services/commerce/internal/config/config_loader.go
services/commerce/internal/middleware/jwt_auth.go
services/commerce/internal/handler/customer_order.go
services/commerce/internal/handler/order_ops.go
services/commerce/internal/handler/order_assist.go
services/commerce/internal/handler/order_growth.go
services/commerce/internal/handler/order_dispute.go
services/commerce/internal/handler/internal_order.go
services/commerce/internal/handler/delivery_truth.go
services/commerce/internal/handler/internal_recommendation.go
services/commerce/internal/handler/legacy_order_compat.go
services/commerce/internal/handler/legacy_cart_compat.go
services/commerce/internal/handler/social_self_compat.go
services/commerce/internal/handler/order_adjunct.go
services/commerce/internal/handler/cart.go
services/commerce/internal/handler/subscription.go
services/commerce/internal/handler/gift_card.go
services/commerce/internal/handler/payment_ops.go
services/commerce/internal/handler/internal_payment.go
services/commerce/internal/handler/delivery_payment.go
services/commerce/internal/handler/rider_self.go
services/commerce/internal/handler/rider_wallet.go
services/commerce/internal/handler/admin_zone.go
services/commerce/internal/handler/city_internal.go
services/commerce/internal/handler/serviceability.go
services/commerce/internal/handler/serviceability_check.go
services/commerce/internal/service/order_lifecycle.go
services/commerce/internal/service/order_invoice.go
services/commerce/internal/service/order_reorder.go
services/commerce/internal/service/order_assist.go
services/commerce/internal/service/order_archive.go
services/commerce/internal/service/async_order_create.go
services/commerce/internal/service/order_create_idempotency.go
services/commerce/internal/service/stuck_order_sweep.go
services/commerce/internal/service/subscription_scheduler.go
services/commerce/internal/service/payment_saga_consumer.go
services/commerce/internal/service/saga_outcome.go
services/commerce/internal/service/social_order.go
services/commerce/internal/service/auto_refund.go
services/commerce/internal/service/cod_wallet.go
services/commerce/internal/service/internal_payment.go
services/commerce/internal/service/order_amount_resolver.go
services/commerce/internal/service/rider_earning.go
services/commerce/internal/service/settlement_automation.go
services/commerce/internal/service/eta.go
services/commerce/internal/service/rider_proximity_matcher.go
services/commerce/internal/service/rider_ops.go
services/commerce/internal/service/delivery_ops.go
services/commerce/internal/service/distance_calculators.go
services/commerce/internal/repository/sql_order_repo.go
services/commerce/internal/repository/sql_payment_repo.go
services/commerce/internal/repository/sql_wallet_repo.go
services/commerce/internal/repository/sql_coupon_repo.go
services/commerce/internal/repository/sql_subscription_repo.go
services/commerce/internal/repository/sql_delivery_agent_repo.go
services/commerce/internal/repository/sql_delivery_zone_repo.go
services/commerce/internal/repository/sql_city_repo.go
services/commerce/internal/repository/sql_rider_earning_repo.go
services/commerce/internal/repository/sql_settlement_repo.go
services/commerce/internal/repository/sql_commission_tier_repo.go
services/commerce/internal/repository/sql_dunning_repo.go
services/commerce/internal/repository/sql_cart_repo.go
services/commerce/internal/repository/sql_group_order_repo.go
services/commerce/internal/repository/sql_gift_card_repo.go
services/commerce/internal/repository/sql_invoice_repo.go
services/commerce/internal/repository/sql_idempotency_repo.go
services/commerce/internal/entity/order.go
services/commerce/internal/entity/order_item.go
services/commerce/internal/entity/cart.go
services/commerce/internal/entity/coupon.go
services/commerce/internal/entity/gift_card.go
services/commerce/internal/entity/group_order.go
services/commerce/internal/entity/subscription.go
services/commerce/internal/entity/payment.go
services/commerce/internal/entity/wallet.go
services/commerce/internal/entity/delivery_agent.go
services/commerce/internal/entity/delivery_zone.go
services/commerce/internal/entity/city.go
services/commerce/internal/entity/rider_earning.go
services/commerce/internal/entity/settlement.go
services/commerce/internal/entity/commission_tier.go
services/commerce/internal/entity/dunning.go
```

### Engagement (~30 files)
```
services/engagement/internal/config/config_loader.go
services/engagement/internal/middleware/jwt_auth.go
services/engagement/internal/handler/post.go
services/engagement/internal/handler/order_from_post.go
services/engagement/internal/handler/chat.go
services/engagement/internal/handler/support_chat.go
services/engagement/internal/handler/fraud_alert.go
services/engagement/internal/handler/fraud.go
services/engagement/internal/handler/growth.go
services/engagement/internal/handler/referral.go
services/engagement/internal/handler/live_stream.go
services/engagement/internal/handler/survey.go
services/engagement/internal/handler/support_ticket.go
services/engagement/internal/service/social_post.go
services/engagement/internal/service/social_like.go
services/engagement/internal/service/social_feed.go
services/engagement/internal/service/post_order_conversion.go
services/engagement/internal/service/loyalty.go
services/engagement/internal/service/referral_tracking.go
services/engagement/internal/service/campaign.go
services/engagement/internal/service/fraud_detection.go
services/engagement/internal/service/fraud_scoring.go
services/engagement/internal/service/attachment_validator.go
services/engagement/internal/service/notification_dispatch.go
services/engagement/internal/service/push_sender.go
services/engagement/internal/service/sms_sender.go
services/engagement/internal/service/order_live_relay.go
services/engagement/internal/service/order_live_replay.go
services/engagement/internal/service/order_sse.go
services/engagement/internal/service/affiliate.go
services/engagement/internal/service/survey.go
services/engagement/internal/service/trending_dish.go
services/engagement/internal/service/support_ticket.go
services/engagement/internal/service/fraud_case.go
services/engagement/internal/repository/sql_post_repo.go
services/engagement/internal/repository/sql_like_repo.go
services/engaged/internal/repository/sql_comment_repo.go
services/engagement/internal/repository/sql_loyalty_repo.go
services/engagement/internal/repository/sql_referral_repo.go
services/engagement/internal/repository/sql_affiliate_repo.go
services/engagement/internal/repository/sql_notification_repo.go
services/engagement/internal/repository/sql_fraud_case_repo.go
services/engagement/internal/repository/sql_survey_repo.go
services/engagement/internal/repository/sql_trending_dish_repo.go
services/engagement/internal/repository/sql_support_ticket_repo.go
services/engagement/internal/repository/sql_fraud_alert_repo.go
services/engagement/internal/repository/sql_like_counter_repo.go
services/engagement/internal/entity/social_post.go
services/engagement/internal/entity/post_like.go
services/engagement/internal/entity/post_comment.go
services/engagement/internal/entity/fraud_case.go
services/engagement/internal/entity/fraud_flag.go
services/engagement/internal/entity/loyalty_balance.go
services/engagement/internal/entity/loyalty_ledger.go
services/engagement/internal/entity/referral_record.go
services/engagement/internal/entity/affiliate_code.go
services/engagement/internal/entity/notification.go
services/engagement/internal/entity/chat_room.go
services/engagement/internal/entity/fraud_alert.go
services/engagement/internal/entity/delivery_survey.go
services/engagement/internal/entity/trending_dish.go
```

### Admin (~25 files)
```
services/admin/internal/config/config_loader.go
services/admin/internal/middleware/jwt_auth.go
services/admin/internal/handler/admin_controller.go
services/admin/internal/handler/admin_promotion.go
services/admin/internal/handler/admin_user_ops.go
services/admin/internal/handler/customer_compliance.go
services/admin/internal/handler/experiment_admin.go
services/admin/internal/handler/fraud_scoring.go
services/admin/internal/service/analytics_export.go
services/admin/internal/service/churn.go
services/admin/internal/service/consent.go
services/admin/internal/service/data_export.go
services/admin/internal/service/data_retention.go
services/admin/internal/service/feature_flag.go
services/admin/internal/service/experiment_assignment.go
services/admin/internal/service/fraud_risk_scoring.go
services/admin/internal/service/fraud_analytics.go
services/admin/internal/service/api_key.go
services/admin/internal/service/tenant_metering.go
services/admin/internal/service/dispute_resolution.go
services/admin/internal/service/admin_query.go
services/admin/internal/service/audit.go
services/admin/internal/service/support_ticket.go
services/admin/internal/repository/sql_analytics_export_repo.go
services/admin/internal/repository/sql_api_key_repo.go
services/admin/internal/repository/sql_audit_repo.go
services/admin/internal/repository/sql_churn_score_repo.go
services/admin/internal/repository/sql_consent_repo.go
services/admin/internal/repository/sql_data_export_repo.go
services/admin/internal/repository/sql_experiment_exposure_repo.go
services/admin/internal/repository/sql_feature_flag_repo.go
services/admin/internal/repository/sql_fraud_event_repo.go
services/admin/internal/repository/sql_fraud_review_action_repo.go
services/admin/internal/repository/sql_restaurant_order_stat_repo.go
services/admin/internal/repository/sql_dispute_repo.go
services/admin/internal/repository/sql_support_ticket_repo.go
services/admin/internal/entity/analytics_export_task.go
services/admin/internal/entity/api_key.go
services/admin/internal/entity/audit_event.go
services/admin/internal/entity/churn_score.go
services/admin/internal/entity/consent_record.go
services/admin/internal/entity/data_export_request.go
services/admin/internal/entity/experiment_exposure.go
services/admin/internal/entity/feature_flag.go
services/admin/internal/entity/fraud_event.go
services/admin/internal/entity/fraud_review_action.go
services/admin/internal/entity/restaurant_order_stat.go
services/admin/internal/entity/dispute.go
services/admin/internal/entity/support_ticket.go
```

### Platform-Lib (~30 files)
```
services/platform-lib/aws/s3.go
services/platform-lib/aws/secrets.go
services/platform-lib/aws/kms.go
services/platform-lib/aws/sns.go
services/platform-lib/aws/sqs.go
services/platform-lib/storage/s3_store.go
services/platform-lib/storage/cloudfront.go
services/platform-lib/authz/resource_ownership.go
services/platform-lib/authz/denial_listener.go
services/platform-lib/authz/abac.go
services/platform-lib/cache/redis_pool.go
services/platform-lib/cache/invalidation.go
services/platform-lib/scheduling/cron.go
services/platform-lib/scheduling/distributed_lock.go
services/platform-lib/secrets/aws_secrets.go
services/platform-lib/secrets/vault.go
services/platform-lib/datasource/routing.go
services/platform-lib/datasource/read_replica.go
services/platform-lib/kafka/exactly_once.go
services/platform-lib/kafka/consumer_group.go
services/platform-lib/kafka/producer.go
services/platform-lib/notifier/webhook_sender.go
services/platform-lib/notifier/email_sender.go
services/platform-lib/notifier/sms_sender.go
```

---

## EXECUTION ORDER

```
Phase 1: Cross-cutting foundation (config loader, JWT authz, outbox, platform-lib)
Phase 2: Identity service (all remaining controllers, services, repos, entities)
Phase 3: Catalog service (all remaining controllers, services, repos, entities)
Phase 4: Commerce service (all remaining controllers, services, repos, entities)
Phase 5: Engagement service (all remaining controllers, services, repos, entities)
Phase 6: Admin service (all remaining controllers, services, repos, entities)
Phase 7: Gateway service (route table, remaining filters)
Phase 8: Platform-lib depth (AWS, storage, authz, cache, scheduling, secrets, datasource, Kafka, notifier)
Phase 9: Validation (build/test/vet, contract, load, observability, cutover)
```

**Estimated effort:** 15-20 developer days for full 100% coverage.

---

## VERIFICATION COMMANDS

```bash
# Build + vet + test all modules
for d in platform-lib identity catalog commerce engagement admin gateway; do
  (cd services/$d && go build -buildvcs=false ./... && go vet -buildvcs=false ./... && go test -buildvcs=false ./...)
done

# Parity audit → TOTAL 0
python3 scripts/parity_audit.py

# All services running
curl -s -o /dev/null -w "%{http_code}" http://localhost:8080/health   # identity
curl -s -o /dev/null -w "%{http_code}" http://localhost:8081/health   # catalog
curl -s -o /dev/null -w "%{http_code}" http://localhost:8082/health   # commerce
curl -s -o /dev/null -w "%{http_code}" http://localhost:8083/health   # engagement
curl -s -o /dev/null -w "%{http_code}" http://localhost:8084/health   # admin
curl -s -o /dev/null -w "%{http_code}" http://localhost:8000/health   # gateway
```

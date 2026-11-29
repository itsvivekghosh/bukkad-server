# Bhukkad Backend: Java → Go Fiber Migration (100% Complete)

> **Version:** 1.0  
> **Date:** 2026-11-25  
> **Scope:** All 7 services + shared platform library (1,194 Java files → Go Fiber v2)  
> **Strategy:** Strangler Fig — parallel Go services alongside Java, traffic routed via Gateway  
> **Target Stack:** Go 1.26+, Fiber v2, PostgreSQL 16, Redis, Kafka (sarama), OpenTelemetry, AWS SDK v2 Go  

---

## Executive Summary

This document defines the complete end-to-end migration plan to port every Java source file in the `services/*` Maven modules to equivalent Go Fiber v2 microservices. The goal is **100% file-for-file coverage** of business logic, controllers, entities, repositories, domain services, DTOs, configuration, infrastructure clients, and event publishers — with zero Java functionality lost at cutover.

### Current State (Baseline)

| Service | Java Main Files | Java Controllers | Java Entities | Java Domain Services | Go Files | Framework | Coverage |
|---------|----------------|-----------------|---------------|---------------------|----------|-----------|----------|
| platform-lib | 330 | 2 | ~40 | ~15 | ~55 | N/A (lib) | ~15% |
| gateway | 26 | 1 | 0 | 0 | ~30 | Gin | ~10% |
| identity | 117 | 13 | 17 | 10 | ~15 | Gin | ~15% |
| catalog | 138 | 24 | 19 | ~25 | ~10 | Gin | ~8% |
| commerce | 266 | 28 | 39 | ~39 | ~50 | Fiber | ~45% |
| engagement | 220 | 17 | 36 | ~17 | ~13 | Gin | ~10% |
| admin | 97 | 19 | 14 | 14 | ~22 | Gin | ~25% |
| **Total** | **1,194** | **104** | **~104** | **~102** | **~145** | — | **~12%** |

### Critical Consolidation Decisions (Required Before Porting)

1. **Framework: Fiber v2 exclusively.** The migration plan mandates Fiber v2. All root-level `*-go` services currently using Gin (`admin-go`, `catalog-go`, `engagement-go`, `gateway-go`, `identity-go`) must be rewritten to Fiber v2. Only `commerce-go` already uses Fiber.
2. **Single Go codebase.** Two separate Go module trees exist:
   - Root-level `*-go/` (modules `github.com/bhukkad/*-go`)
   - `services/*/` (modules `com.bhukkad/*`)
   Consolidate into `services/*/` using Fiber v2, matching the migration plan. Delete root-level `*-go/` after migration.
3. **Single shared library.** `platform-go` (root) and `platform-lib` (`services/`) are duplicates. Consolidate into `services/platform-lib` as `com.bhukkad/platform-lib`, imported by all services via `replace` directive.
4. **Java sources remain untouched** during migration (strangler fig). Go services run in parallel.

---

## Go Module Structure Template (Per Service)

```
services/<service>/
├── go.mod                  # module com.bhukkad/<service>, go 1.26
├── go.sum
├── Dockerfile
├── cmd/<service>/
│   └── main.go             # Fiber app bootstrap + graceful shutdown
├── internal/
│   ├── handler/            # Fiber handlers (controllers)
│   ├── service/            # business logic (domain services)
│   ├── repository/         # pgx/sql.DB data access (repositories)
│   ├── entity/             # domain structs + DB null types (JPA entities)
│   ├── router/             # Fiber route registration + middleware
│   ├── middleware/         # JWT, tracing, error, logging, authz
│   ├── config/             # service config (env + GetEnv)
│   ├── dto/                # request/response DTOs (optional, can be handler-local)
│   ├── infrastructure/     # external clients, adapters, messaging
│   └── event/              # event publishers
├── migrations/             # retained Flyway SQL (applied separately, not ported)
├── pkg/                    # exported errors / shared DTOs (optional)
└── test/                   # unit + integration + contract tests
```

**platform-lib** is a shared library module imported via `replace com.bhukkad/platform-lib => ../platform-lib`.

---

## Phase 0 — Platform Library Foundation (services/platform-lib)

**Java source:** 330 files under `services/platform-lib/src/main/java/com/bhukkad/common/*`  
**Go target:** `services/platform-lib/` packages  
**Dependency:** Foundation — all service modules depend on it. Phase 0 must be green before Phase 1.

### Batch 0-A — Error + Web Client + Util

| Java File | Go Target Package | Go Target File(s) | Status |
|-----------|-------------------|-------------------|--------|
| `common/error/ApiError.java` | `error/` | `error.go` | Port |
| `common/error/BusinessException.java` | `error/` | `error.go` | Port |
| `common/error/ResourceNotFoundException.java` | `error/` | `error.go` | Port |
| `common/error/UnauthorizedException.java` | `error/` | `error.go` | Port |
| `common/error/DuplicateRequestException.java` | `error/` | `error.go` | Port |
| `common/error/FraudBlockedException.java` | `error/` | `error.go` | Port |
| `common/error/PageSizeExceededException.java` | `error/` | `error.go` | Port |
| `common/error/PaymentGatewayException.java` | `error/` | `error.go` | Port |
| `common/error/UpstreamUnavailableException.java` | `error/` | `error.go` | Port |
| `common/error/SseCapacityExceededException.java` | `error/` | `error.go` | Port |
| `common/web/client/CircuitBreakerFilter.java` | `web/client/` | `circuitbreaker.go` | Port |
| `common/web/client/CircuitBreakerPreflight.java` | `web/client/` | `preflight.go` | Port |
| `common/web/client/CircuitBreakerPreflightConfiguration.java` | `web/client/` | `preflight.go` | Port |
| `common/web/client/CircuitBreakerPreflightProperties.java` | `web/client/` | `preflight.go` | Port |
| `common/web/client/CircuitBreakerProperties.java` | `web/client/` | `properties.go` | Port |
| `common/web/client/PlatformWebClientBuilderFactory.java` | `web/client/` | `client.go` | Port |
| `common/web/client/RetryFilter.java` | `web/client/` | `retry.go` | Port |
| `common/web/client/WebClientConfig.java` | `web/client/` | `config.go` | Port |
| `common/web/client/WebClientPoolProperties.java` | `web/client/` | `pool.go` | Port |
| `common/util/Constants.java` | `util/` | `constants.go` | Port |
| `common/util/CursorUtils.java` | `util/` | `cursor.go` | Port |
| `common/util/DateTimeUtils.java` | `util/` | `datetime.go` | Port |
| `common/util/DistanceCalculator.java` | `util/` | `distance.go` | Port |
| `common/util/GeohashUtils.java` | `util/` | `geohash.go` | Port |
| `common/util/LogRedactor.java` | `util/` | `redactor.go` | Port |
| `common/util/OTPGenerator.java` | `util/` | `otp.go` | Port |
| `common/util/PaginationUtils.java` | `util/` | `pagination.go` | Port |
| `common/util/PriceCalculator.java` | `util/` | `price.go` | Port |
| `common/util/TOTPGenerator.java` | `util/` | `totp.go` | Port |
| `common/util/ValidationUtils.java` | `util/` | `validation.go` | Port |
| `common/util/GenerateOTP` (inline) | `util/` | `otp.go` | Port |
| `common/util/GenerateToken` (inline) | `util/` | `token.go` | Port |
| `common/util/HashPassword` (inline) | `util/` | `password.go` | Port |
| `common/util/CheckPassword` (inline) | `util/` | `password.go` | Port |
| `common/util/ConstantTimeCompare` (inline) | `util/` | `password.go` | Port |
| `common/util/GenerateID` (inline) | `util/` | `id.go` | Port |
| `common/util/randomString` (inline) | `util/` | `random.go` | Port |
| `common/util/IsValidEmail` (inline) | `util/` | `validation.go` | Port |
| `common/util/IsValidPhone` (inline) | `util/` | `validation.go` | Port |
| `common/util/MaskPhone` (inline) | `util/` | `mask.go` | Port |
| `common/util/MaskEmail` (inline) | `util/` | `mask.go` | Port |
| `common/util/ParseFloat64` (inline) | `util/` | `parse.go` | Port |
| `common/util/ParseInt64` (inline) | `util/` | `parse.go` | Port |
| `common/util/ParseBool` (inline) | `util/` | `parse.go` | Port |
| `common/util/RoundFloat` (inline) | `util/` | `math.go` | Port |
| `common/util/IsValidLatitude` (inline) | `util/` | `validation.go` | Port |
| `common/util/IsValidLongitude` (inline) | `util/` | `validation.go` | Port |
| `common/util/HaversineDistance` (inline) | `util/` | `distance.go` | Port |
| `common/util/IsValidIP` (inline) | `util/` | `validation.go` | Port |
| `common/util/GetLocalIP` (inline) | `util/` | `network.go` | Port |
| `common/util/IsValidURL` (inline) | `util/` | `validation.go` | Port |
| `common/util/TruncateString` (inline) | `util/` | `string.go` | Port |
| `common/util/SanitizeFilename` (inline) | `util/` | `string.go` | Port |
| `common/util/FormatDuration` (inline) | `util/` | `duration.go` | Port |
| `common/util/ParseDuration` (inline) | `util/` | `duration.go` | Port |
| `common/util/RandomInt` (inline) | `util/` | `random.go` | Port |
| `common/util/RandomString` (inline) | `util/` | `random.go` | Port |
| `common/util/Slugify` (inline) | `util/` | `string.go` | Port |
| `common/util/ContainsAny` (inline) | `util/` | `slice.go` | Port |
| `common/util/ContainsAll` (inline) | `util/` | `slice.go` | Port |
| `common/util/SplitAndTrim` (inline) | `util/` | `string.go` | Port |
| `common/util/MapKeys` (inline) | `util/` | `map.go` | Port |
| `common/util/MapValues` (inline) | `util/` | `map.go` | Port |
| `common/util/Contains` (inline) | `util/` | `slice.go` | Port |
| `common/util/Unique` (inline) | `util/` | `slice.go` | Port |

### Batch 0-B — Security + JWT + Validation + Config + Pagination + Audit + DTO

| Java File | Go Target Package | Go Target File(s) | Status |
|-----------|-------------------|-------------------|--------|
| `common/security/TokenPrincipal.java` | `security/` | `principal.go` | Port |
| `common/security/JwtValidator.java` | `security/` | `jwt.go` | Port |
| `common/security/JwtRevocationService.java` | `security/` | `revocation.go` | Port |
| `common/security/JwtSecretRotationService.java` | `security/` | `rotation.go` | Port |
| `common/security/PlatformJwtAuthFilter.java` | `security/` | `filter.go` | Port |
| `common/security/PlatformJwtProperties.java` | `security/` | `properties.go` | Port |
| `common/security/PrincipalGuard.java` | `security/` | `guard.go` | Port |
| `common/security/ReactivePlatformJwtAuthFilter.java` | `security/` | `reactive_filter.go` | Port |
| `common/security/ReactiveServiceJwtAuthFilter.java` | `security/` | `reactive_filter.go` | Port |
| `common/security/ServiceAuthAutoConfiguration.java` | `security/` | `autoconfig.go` | Port |
| `common/security/ServiceAuthProperties.java` | `security/` | `properties.go` | Port |
| `common/security/ServiceJwtAuthFilter.java` | `security/` | `filter.go` | Port |
| `common/security/ServiceJwtAuthTokenProvider.java` | `security/` | `token_provider.go` | Port |
| `common/security/authz/AuthorizationDecision.java` | `security/authz/` | `decision.go` | Port |
| `common/security/authz/AuthorizationDenialListener.java` | `security/authz/` | `listener.go` | Port |
| `common/security/authz/AuthorizationExpressionHelper.java` | `security/authz/` | `expression.go` | Port |
| `common/security/authz/AuthorizationPolicy.java` | `security/authz/` | `policy.go` | Port |
| `common/security/authz/AuthorizationRequest.java` | `security/authz/` | `request.go` | Port |
| `common/security/authz/AuthorizationService.java` | `security/authz/` | `service.go` | Port |
| `common/security/authz/ResourceOwnershipPolicy.java` | `security/authz/` | `ownership.go` | Port |
| `common/security/mtls/MtlsConfig.java` | `security/mtls/` | `config.go` | Port |
| `common/security/mtls/MtlsProperties.java` | `security/mtls/` | `properties.go` | Port |
| `common/validation/RequiredString.java` | `validation/` | `validation.go` | Port |
| `common/validation/Email.java` | `validation/` | `email.go` | Port |
| `common/config/GetEnv.java` | `config/` | `config.go` | Port |
| `common/pagination/Normalize.java` | `pagination/` | `pagination.go` | Port |
| `common/pagination/Offset.java` | `pagination/` | `pagination.go` | Port |
| `common/audit/AuditEvent.java` | `audit/` | `event.go` | Port |
| `common/audit/Logger.java` | `audit/` | `logger.go` | Port |
| `common/audit/NoopLogger.java` | `audit/` | `logger.go` | Port |
| `common/dto/response/ApiResponse.java` | `dto/` | `response.go` | Port |
| `common/dto/response/BlankResponse.java` | `dto/` | `response.go` | Port |
| `common/dto/response/CursorPagedResponse.java` | `dto/` | `response.go` | Port |
| `common/dto/response/DeadLetterEventResponse.java` | `dto/` | `response.go` | Port |
| `common/dto/response/PagedResponse.java` | `dto/` | `response.go` | Port |
| `common/dto/PageRequest.java` | `dto/` | `request.go` | Port |

### Batch 0-C — Outbox + Idempotency + Saga + Circuit Breaker + Async + Retry

| Java File | Go Target Package | Go Target File(s) | Status |
|-----------|-------------------|-------------------|--------|
| `common/outbox/DeadLetterEvent.java` | `outbox/` | `dlq.go` | Port |
| `common/outbox/DeadLetterEventRepository.java` | `outbox/` | `repository.go` | Port |
| `common/outbox/DeadLetterEventService.java` | `outbox/` | `service.go` | Port |
| `common/outbox/OutboxClient.java` | `outbox/` | `client.go` | Port |
| `common/outbox/OutboxEvent.java` | `outbox/` | `event.go` | Port |
| `common/outbox/OutboxEventRepository.java` | `outbox/` | `repository.go` | Port |
| `common/outbox/OutboxEventRepositoryCustom.java` | `outbox/` | `repository_custom.go` | Port |
| `common/outbox/OutboxEventRepositoryImpl.java` | `outbox/` | `repository_impl.go` | Port |
| `common/outbox/OutboxEventService.java` | `outbox/` | `service.go` | Port |
| `common/outbox/OutboxMetrics.java` | `outbox/` | `metrics.go` | Port |
| `common/outbox/OutboxPlatformConfig.java` | `outbox/` | `config.go` | Port |
| `common/outbox/OutboxPollPublisher.java` | `outbox/` | `publisher.go` | Port |
| `common/outbox/OutboxProperties.java` | `outbox/` | `properties.go` | Port |
| `common/outbox/OutboxRelayBootstrap.java` | `outbox/` | `bootstrap.go` | Port |
| `common/outbox/OutboxRetentionService.java` | `outbox/` | `retention.go` | Port |
| `common/outbox/OutboxWakeDrainListener.java` | `outbox/` | `listener.go` | Port |
| `common/outbox/OutboxWakePublisher.java` | `outbox/` | `publisher.go` | Port |
| `common/outbox/RedisOutboxWakePublisher.java` | `outbox/` | `redis_publisher.go` | Port |
| `common/outbox/mapper/DeadLetterEventResponseMapper.java` | `outbox/mapper/` | `mapper.go` | Port |
| `common/idempotency/IdempotencyCleanupScheduler.java` | `idempotency/` | `scheduler.go` | Port |
| `common/idempotency/IdempotencyRecord.java` | `idempotency/` | `record.go` | Port |
| `common/idempotency/IdempotencyRecordRepository.java` | `idempotency/` | `repository.go` | Port |
| `common/idempotency/IdempotencyService.java` | `idempotency/` | `service.go` | Port |
| `common/saga/SagaAction.java` | `saga/` | `action.go` | Port |
| `common/saga/SagaCoordinator.java` | `saga/` | `coordinator.go` | Port |
| `common/saga/SagaInstance.java` | `saga/` | `instance.go` | Port |
| `common/saga/SagaInstanceRepository.java` | `saga/` | `repository.go` | Port |
| `common/saga/SagaStep.java` | `saga/` | `step.go` | Port |
| `common/saga/SagaStepDefinition.java` | `saga/` | `definition.go` | Port |
| `common/saga/SagaStepExecutionException.java` | `saga/` | `exception.go` | Port |
| `common/saga/SagaStepRepository.java` | `saga/` | `repository.go` | Port |
| `common/retry/CircuitBreaker.java` | `retry/` | `circuitbreaker.go` | Port |
| `common/async/AsyncConfig.java` | `async/` | `config.go` | Port |
| `common/async/Task.java` | `async/` | `task.go` | Port |
| `common/async/Pool.java` | `async/` | `pool.go` | Port |
| `common/async/NewPool` (inline) | `async/` | `pool.go` | Port |
| `common/async/Submit` (inline) | `async/` | `pool.go` | Port |
| `common/async/Worker` (inline) | `async/` | `worker.go` | Port |

### Batch 0-D — Cache + Redis + Rate Limit + Event + Queue

| Java File | Go Target Package | Go Target File(s) | Status |
|-----------|-------------------|-------------------|--------|
| `common/cache/CacheAspect.java` | `cache/` | `aspect.go` | Port |
| `common/cache/CacheConstants.java` | `cache/` | `constants.go` | Port |
| `common/cache/CacheInvalidatedEvent.java` | `cache/` | `event.go` | Port |
| `common/cache/CacheInvalidationListenerStarter.java` | `cache/` | `listener.go` | Port |
| `common/cache/CacheInvalidationService.java` | `cache/` | `service.go` | Port |
| `common/cache/CacheInvalidationSubscriber.java` | `cache/` | `subscriber.go` | Port |
| `common/cache/CacheKeyGenerator.java` | `cache/` | `key.go` | Port |
| `common/cache/CacheOperationException.java` | `cache/` | `exception.go` | Port |
| `common/cache/CacheProperties.java` | `cache/` | `properties.go` | Port |
| `common/cache/CacheUnavailableException.java` | `cache/` | `exception.go` | Port |
| `common/cache/CacheWarmupEntry.java` | `cache/` | `warmup.go` | Port |
| `common/cache/CacheWarmupProperties.java` | `cache/` | `warmup.go` | Port |
| `common/cache/CacheWarmupRegistry.java` | `cache/` | `registry.go` | Port |
| `common/cache/CacheWarmupService.java` | `cache/` | `service.go` | Port |
| `common/cache/Cacheable.java` | `cache/` | `annotation.go` | Port |
| `common/cache/DistributedCacheInvalidator.java` | `cache/` | `invalidator.go` | Port |
| `common/cache/DynamicTtlResolver.java` | `cache/` | `ttl.go` | Port |
| `common/cache/FeedCacheKeys.java` | `cache/` | `keys.go` | Port |
| `common/cache/LocalCacheProperties.java` | `cache/` | `properties.go` | Port |
| `common/cache/LocalCacheService.java` | `cache/` | `service.go` | Port |
| `common/cache/NegativeCacheAspect.java` | `cache/` | `aspect.go` | Port |
| `common/cache/NegativeCacheMarker.java` | `cache/` | `marker.go` | Port |
| `common/cache/NegativeCacheProperties.java` | `cache/` | `properties.go` | Port |
| `common/cache/NegativeCacheable.java` | `cache/` | `annotation.go` | Port |
| `common/cache/RedisCacheService.java` | `cache/` | `redis.go` | Port |
| `common/cache/StampedeProperties.java` | `cache/` | `properties.go` | Port |
| `common/redis/RedisConfig.java` | `redis/` | `config.go` | Port |
| `common/ratelimit/InMemoryRateLimitService.java` | `ratelimit/` | `inmemory.go` | Port |
| `common/ratelimit/RateLimitAspect.java` | `ratelimit/` | `aspect.go` | Port |
| `common/ratelimit/RateLimitDecision.java` | `ratelimit/` | `decision.go` | Port |
| `common/ratelimit/RateLimitExceededException.java` | `ratelimit/` | `exception.go` | Port |
| `common/ratelimit/RateLimitProperties.java` | `ratelimit/` | `properties.go` | Port |
| `common/ratelimit/RateLimitService.java` | `ratelimit/` | `service.go` | Port |
| `common/ratelimit/RateLimitStartupGuard.java` | `ratelimit/` | `guard.go` | Port |
| `common/ratelimit/RateLimited.java` | `ratelimit/` | `annotation.go` | Port |
| `common/ratelimit/RedisRateLimitService.java` | `ratelimit/` | `redis.go` | Port |
| `common/event/DisputeEvents.java` | `eventbus/` | `events.go` | Port |
| `common/event/EventPlatformConfig.java` | `eventbus/` | `config.go` | Port |
| `common/event/ExternalEventBridge.java` | `eventbus/` | `bridge.go` | Port |
| `common/event/NoOpEventPublisher.java` | `eventbus/` | `noop.go` | Port |
| `common/event/OrderEvents.java` | `eventbus/` | `events.go` | Port |
| `common/event/PaymentEvents.java` | `eventbus/` | `events.go` | Port |
| `common/event/PlatformEvent.java` | `eventbus/` | `event.go` | Port |
| `common/event/PlatformEventMessage.java` | `eventbus/` | `message.go` | Port |
| `common/event/PlatformEventPublisher.java` | `eventbus/` | `publisher.go` | Port |
| `common/event/RestaurantEvents.java` | `eventbus/` | `events.go` | Port |

### Batch 0-E — Kafka + OTel + Tracing + Logging + Metrics + Feature Flag

| Java File | Go Target Package | Go Target File(s) | Status |
|-----------|-------------------|-------------------|--------|
| `common/kafka/KafkaConcurrencyGuard.java` | `kafka/` | `guard.go` | Port |
| `common/kafka/KafkaConcurrencyValidator.java` | `kafka/` | `validator.go` | Port |
| `common/kafka/KafkaConsumerMetrics.java` | `kafka/` | `metrics.go` | Port |
| `common/kafka/KafkaPlatformConfig.java` | `kafka/` | `config.go` | Port |
| `common/kafka/KafkaPlatformEventPublisher.java` | `kafka/` | `publisher.go` | Port |
| `common/kafka/KafkaPlatformProperties.java` | `kafka/` | `properties.go` | Port |
| `common/kafka/KafkaProperties.java` | `kafka/` | `properties.go` | Port |
| `common/kafka/PoisonEventException.java` | `kafka/` | `exception.go` | Port |
| `common/kafka/dlq/DlqProperties.java` | `kafka/dlq/` | `properties.go` | Port |
| `common/otel/*` | `otel/` | `tracer.go`, `provider.go` | Port |
| `common/tracing/TraceContext.java` | `tracing/` | `context.go` | Port |
| `common/tracing/Traceparent.java` | `tracing/` | `traceparent.go` | Port |
| `common/logging/AppLogger.java` | `logging/` | `logger.go` | Port |
| `common/logging/AuditLogger.java` | `logging/` | `audit.go` | Port |
| `common/logging/BusinessEventLogger.java` | `logging/` | `business.go` | Port |
| `common/logging/CachedBodyHttpServletRequest.java` | `logging/` | `cached_request.go` | Port |
| `common/logging/CachedBodyHttpServletResponse.java` | `logging/` | `cached_response.go` | Port |
| `common/logging/CircuitBreakerLogger.java` | `logging/` | `circuitbreaker.go` | Port |
| `common/logging/CorrelationIdFilter.java` | `logging/` | `correlation.go` | Port |
| `common/logging/DependencyHealthLogger.java` | `logging/` | `health.go` | Port |
| `common/logging/KafkaEventLogger.java` | `logging/` | `kafka.go` | Port |
| `common/logging/KafkaLagLogger.java` | `logging/` | `lag.go` | Port |
| `common/logging/LogMetadataEnricher.java` | `logging/` | `metadata.go` | Port |
| `common/logging/LogMetricsEmitter.java` | `logging/` | `metrics.go` | Port |
| `common/logging/LogSanitizer.java` | `logging/` | `sanitizer.go` | Port |
| `common/logging/LoggingAspect.java` | `logging/` | `aspect.go` | Port |
| `common/logging/LoggingConstants.java` | `logging/` | `constants.go` | Port |
| `common/logging/LoggingSampler.java` | `logging/` | `sampler.go` | Port |
| `common/logging/MdcContext.java` | `logging/` | `mdc.go` | Port |
| `common/logging/MdcTaskDecorator.java` | `logging/` | `decorator.go` | Port |
| `common/logging/PiiMaskingConverter.java` | `logging/` | `pii.go` | Port |
| `common/logging/ProductionRequestLoggingFilter.java` | `logging/` | `filter.go` | Port |
| `common/logging/RequestLoggingFilter.java` | `logging/` | `filter.go` | Port |
| `common/logging/RequestResponseLoggingFilter.java` | `logging/` | `filter.go` | Port |
| `common/logging/SecurityEventLogger.java` | `logging/` | `security.go` | Port |
| `common/logging/ServiceLogDiscriminator.java` | `logging/` | `discriminator.go` | Port |
| `common/logging/StartupLoggingListener.java` | `logging/` | `startup.go` | Port |
| `common/logging/TraceContext.java` | `logging/` | `trace.go` | Port |
| `common/logging/TraceEnricher.java` | `logging/` | `enricher.go` | Port |
| `common/logging/TraceIdResolver.java` | `logging/` | `trace_id.go` | Port |
| `common/logging/TracingBridge.java` | `logging/` | `bridge.go` | Port |
| `common/logging/alert/AlertCategory.java` | `logging/alert/` | `category.go` | Port |
| `common/logging/alert/AlertSeverity.java` | `logging/alert/` | `severity.go` | Port |
| `common/metrics/BusinessMetrics.java` | `metrics/` | `business.go` | Port |
| `common/metrics/CostAggregationService.java` | `metrics/` | `cost.go` | Port |
| `common/metrics/CostProperties.java` | `metrics/` | `cost.go` | Port |
| `common/metrics/CostSample.java` | `metrics/` | `cost.go` | Port |
| `common/metrics/EndpointSloMetrics.java` | `metrics/` | `slo.go` | Port |
| `common/metrics/MetricsConfig.java` | `metrics/` | `config.go` | Port |
| `common/metrics/QueryPlanCacheMetrics.java` | `metrics/` | `query.go` | Port |
| `common/metrics/RedisCommandMetricsAspect.java` | `metrics/` | `redis.go` | Port |
| `common/metrics/RedisPoolMetrics.java` | `metrics/` | `pool.go` | Port |
| `common/metrics/SloBurnRateCalculator.java` | `metrics/` | `slo.go` | Port |
| `common/metrics/SloProperties.java` | `metrics/` | `properties.go` | Port |
| `common/metrics/ThreadPoolMetrics.java` | `metrics/` | `thread.go` | Port |
| `common/featureflag/FeatureFlagHash.java` | `featureflag/` | `hash.go` | Port |
| `common/featureflag/FeatureFlagProperties.java` | `featureflag/` | `properties.go` | Port |

### Batch 0-F — Datasource + Storage + Secrets + MTLS + Tenant + Encryption + AWS + Chaos + Scheduling + Scan + Pool

| Java File | Go Target Package | Go Target File(s) | Status |
|-----------|-------------------|-------------------|--------|
| `common/datasource/DynamicHikariPoolConfig.java` | `datasource/` | `pool.go` | Port |
| `common/datasource/LatencyAwareReplicaSelector.java` | `datasource/` | `selector.go` | Port |
| `common/datasource/LatencyAwareRoutingDataSource.java` | `datasource/` | `datasource.go` | Port |
| `common/datasource/PgBouncerDataSourceConfig.java` | `datasource/` | `pgbouncer.go` | Port |
| `common/datasource/PgBouncerMetricsCollector.java` | `datasource/` | `metrics.go` | Port |
| `common/datasource/PgBouncerProperties.java` | `datasource/` | `properties.go` | Port |
| `common/datasource/ReadReplicaAspect.java` | `datasource/` | `replica.go` | Port |
| `common/datasource/ReadReplicaContext.java` | `datasource/` | `context.go` | Port |
| `common/datasource/ReadReplicaProperties.java` | `datasource/` | `properties.go` | Port |
| `common/datasource/ReadReplicaRoutingDataSource.java` | `datasource/` | `routing.go` | Port |
| `common/datasource/ReadReplicaSelector.java` | `datasource/` | `selector.go` | Port |
| `common/datasource/ReadReplicaType.java` | `datasource/` | `types.go` | Port |
| `common/datasource/ReplicaLagMetrics.java` | `datasource/` | `lag.go` | Port |
| `common/datasource/ReplicaRoutingConfig.java` | `datasource/` | `config.go` | Port |
| `common/datasource/ReplicaRoutingProperties.java` | `datasource/` | `properties.go` | Port |
| `common/datasource/Shard.java` | `datasource/` | `shard.go` | Port |
| `common/datasource/ShardAspect.java` | `datasource/` | `aspect.go` | Port |
| `common/datasource/ShardRouter.java` | `datasource/` | `router.go` | Port |
| `common/datasource/UseReadReplica.java` | `datasource/` | `annotation.go` | Port |
| `common/datasource/WriteFenceContext.java` | `datasource/` | `fence.go` | Port |
| `common/storage/CacheControlProperties.java` | `storage/` | `properties.go` | Port |
| `common/storage/CloudFrontConfig.java` | `storage/` | `config.go` | Port |
| `common/storage/CloudFrontProperties.java` | `storage/` | `properties.go` | Port |
| `common/storage/CloudFrontSignedUrlProvider.java` | `storage/` | `signed_url.go` | Port |
| `common/storage/ImageStorageConfig.java` | `storage/` | `config.go` | Port |
| `common/storage/ImageStorageProperties.java` | `storage/` | `properties.go` | Port |
| `common/secrets/SecretFileEnvironmentPostProcessor.java` | `secrets/` | `processor.go` | Port |
| `common/secrets/SecretResolver.java` | `secrets/` | `resolver.go` | Port |
| `common/secrets/SecretRotationRefresher.java` | `secrets/` | `rotation.go` | Port |
| `common/secrets/SecretsAutoConfiguration.java` | `secrets/` | `autoconfig.go` | Port |
| `common/mtls/MtlsConfig.java` | `mtls/` | `config.go` | Port |
| `common/mtls/MtlsProperties.java` | `mtls/` | `properties.go` | Port |
| `common/tenant/TenantContext.java` | `tenant/` | `context.go` | Port |
| `common/encryption/Encrypted.java` | `encryption/` | `encrypted.go` | Port |
| `common/encryption/EncryptedStringConverter.java` | `encryption/` | `converter.go` | Port |
| `common/encryption/FieldEncryption.java` | `encryption/` | `field.go` | Port |
| `common/aws/*` (30+ files) | `aws/` | one file per Java service | Port all |
| `common/chaos/ChaosExperimentRunner.java` | `chaos/` | `runner.go` | Port |
| `common/chaos/ChaosFault.java` | `chaos/` | `fault.go` | Port |
| `common/chaos/ChaosFaultInjectionAspect.java` | `chaos/` | `aspect.go` | Port |
| `common/chaos/ChaosProperties.java` | `chaos/` | `properties.go` | Port |
| `common/scheduling/SchedulerLockConfig.java` | `scheduling/` | `config.go` | Port |
| `common/scan/AllowFullScan.java` | `scan/` | `scan.go` | Port |
| `common/pool/PoolTuningConfig.java` | `pool/` | `config.go` | Port |
| `common/pool/PoolTuningProperties.java` | `pool/` | `properties.go` | Port |
| `common/loadtest/ApiLoadTester.java` | `loadtest/` | `tester.go` | Port |
| `common/loadtest/LoadTestHttpClient.java` | `loadtest/` | `client.go` | Port |

**Exit criteria Phase 0:** `go build -buildvcs=false ./...` and `go test -buildvcs=false ./...` green for all platform-lib packages.

---

## Phase 1 — Identity Service (Fiber v2)

**Java source:** 117 files under `services/identity/src/main/java/com/bhukkad/identity/*`  
**Go target:** `services/identity/`  
**Depends on:** platform-lib  

### Batch 1-A — Domain Entities (`services/identity/internal/entity/`)

| Java File | Go Target File | Status |
|-----------|----------------|--------|
| `domain/entity/User.java` | `user.go` | Port |
| `domain/entity/Admin.java` | `admin.go` | Port |
| `domain/entity/Customer.java` | `customer.go` | Port |
| `domain/entity/Address.java` | `address.go` | Port |
| `domain/entity/AffiliateCode.java` | `affiliate_code.go` | Port |
| `domain/entity/AffiliateReferral.java` | `affiliate_referral.go` | Port |
| `domain/entity/ApiKey.java` | `api_key.go` | Port |
| `domain/entity/ConsentRecord.java` | `consent_record.go` | Port |
| `domain/entity/CustomerMembership.java` | `customer_membership.go` | Port |
| `domain/entity/CustomerNotificationPreference.java` | `customer_notification_preference.go` | Port |
| `domain/entity/DeliveryAgent.java` | `delivery_agent.go` | Port |
| `domain/entity/DeviceToken.java` | `device_token.go` | Port |
| `domain/entity/FavoriteRestaurant.java` | `favorite_restaurant.go` | Port |
| `domain/entity/MembershipPlan.java` | `membership_plan.go` | Port |
| `domain/entity/RefreshToken.java` | `refresh_token.go` | Port |
| `domain/entity/RestaurantOwner.java` | `restaurant_owner.go` | Port |
| `domain/entity/Tenant.java` | `tenant.go` | Port |

### Batch 1-B — Repositories (`services/identity/internal/repository/`)

| Java File | Go Target File | Status |
|-----------|----------------|--------|
| `domain/repository/AddressRepository.java` | `address_repository.go` | Port |
| `domain/repository/AdminRepository.java` | `admin_repository.go` | Port |
| `domain/repository/AffiliateCodeRepository.java` | `affiliate_code_repository.go` | Port |
| `domain/repository/AffiliateReferralRepository.java` | `affiliate_referral_repository.go` | Port |
| `domain/repository/ApiKeyRepository.java` | `api_key_repository.go` | Port |
| `domain/repository/ConsentRecordRepository.java` | `consent_record_repository.go` | Port |
| `domain/repository/CustomerMembershipRepository.java` | `customer_membership_repository.go` | Port |
| `domain/repository/CustomerNotificationPreferenceRepository.java` | `customer_notification_preference_repository.go` | Port |
| `domain/repository/CustomerRepository.java` | `customer_repository.go` | Port |
| `domain/repository/DeliveryAgentRepository.java` | `delivery_agent_repository.go` | Port |
| `domain/repository/DeviceTokenRepository.java` | `device_token_repository.go` | Port |
| `domain/repository/FavoriteRestaurantRepository.java` | `favorite_restaurant_repository.go` | Port |
| `domain/repository/MembershipPlanRepository.java` | `membership_plan_repository.go` | Port |
| `domain/repository/RefreshTokenRepository.java` | `refresh_token_repository.go` | Port |
| `domain/repository/RestaurantOwnerRepository.java` | `restaurant_owner_repository.go` | Port |
| `domain/repository/TenantRepository.java` | `tenant_repository.go` | Port |
| `domain/repository/UserRepository.java` | `user_repository.go` | Port |

### Batch 1-C — Domain Services (`services/identity/internal/service/`)

| Java File | Go Target File | Status |
|-----------|----------------|--------|
| `domain/service/AccountProfileService.java` | `account_profile_service.go` | Port |
| `domain/service/impl/AccountProfileService.java` | `account_profile_service.go` | Port |
| `domain/service/impl/AddressService.java` | `address_service.go` | Port |
| `domain/service/impl/AffiliateService.java` | `affiliate_service.go` | Port |
| `domain/service/impl/ConsentService.java` | `consent_service.go` | Port |
| `domain/service/impl/IdentityService.java` | `identity_service.go` | Port |
| `domain/service/impl/MembershipService.java` | `membership_service.go` | Port |
| `domain/service/impl/ReferralService.java` | `referral_service.go` | Port |
| `domain/service/impl/RefreshTokenService.java` | `refresh_token_service.go` | Port |
| `domain/service/impl/TenantService.java` | `tenant_service.go` | Port |
| `domain/service/impl/TotpService.java` | `totp_service.go` | Port |
| `domain/service/impl/IdentityEventPublisher.java` | `identity_event_publisher.go` | Port |
| `domain/service/impl/ReferralProperties.java` | `referral_properties.go` | Port |

### Batch 1-D — DTOs (`services/identity/internal/dto/request/`, `services/identity/internal/dto/response/`)

| Java File | Go Target File | Status |
|-----------|----------------|--------|
| `api/dto/request/AddressRequest.java` | `dto/request/address_request.go` | Port |
| `api/dto/request/AffiliateCodeRequest.java` | `dto/request/affiliate_code_request.go` | Port |
| `api/dto/request/ChangePasswordRequest.java` | `dto/request/change_password_request.go` | Port |
| `api/dto/request/CompleteProfileRequest.java` | `dto/request/complete_profile_request.go` | Port |
| `api/dto/request/DeviceTokenRequest.java` | `dto/request/device_token_request.go` | Port |
| `api/dto/request/ForgotPasswordRequest.java` | `dto/request/forgot_password_request.go` | Port |
| `api/dto/request/LoginRequest.java` | `dto/request/login_request.go` | Port |
| `api/dto/request/OtpResendRequest.java` | `dto/request/otp_resend_request.go` | Port |
| `api/dto/request/OtpVerifyRequest.java` | `dto/request/otp_verify_request.go` | Port |
| `api/dto/request/PhoneRegisterRequest.java` | `dto/request/phone_register_request.go` | Port |
| `api/dto/request/PhoneSendOtpRequest.java` | `dto/request/phone_send_otp_request.go` | Port |
| `api/dto/request/ReferralCodeValidationRequest.java` | `dto/request/referral_code_validation_request.go` | Port |
| `api/dto/request/RefreshTokenRequest.java` | `dto/request/refresh_token_request.go` | Port |
| `api/dto/request/RegisterRequest.java` | `dto/request/register_request.go` | Port |
| `api/dto/request/ResetPasswordRequest.java` | `dto/request/reset_password_request.go` | Port |
| `api/dto/request/SubscribeMembershipRequest.java` | `dto/request/subscribe_membership_request.go` | Port |
| `api/dto/request/TenantRequest.java` | `dto/request/tenant_request.go` | Port |
| `api/dto/request/UpdateProfileRequest.java` | `dto/request/update_profile_request.go` | Port |
| `api/dto/response/AddressResponse.java` | `dto/response/address_response.go` | Port |
| `api/dto/response/AffiliateCodeResponse.java` | `dto/response/affiliate_code_response.go` | Port |
| `api/dto/response/AffiliateStatsResponse.java` | `dto/response/affiliate_stats_response.go` | Port |
| `api/dto/response/AuthResponse.java` | `dto/response/auth_response.go` | Port |
| `api/dto/response/CustomerProfileResponse.java` | `dto/response/customer_profile_response.go` | Port |
| `api/dto/response/CustomerResponse.java` | `dto/response/customer_response.go` | Port |
| `api/dto/response/DeviceTokenResponse.java` | `dto/response/device_token_response.go` | Port |
| `api/dto/response/FavoriteRestaurantResponse.java` | `dto/response/favorite_restaurant_response.go` | Port |
| `api/dto/response/MembershipPlanResponse.java` | `dto/response/membership_plan_response.go` | Port |
| `api/dto/response/MembershipStatusResponse.java` | `dto/response/membership_status_response.go` | Port |
| `api/dto/response/PhoneRegisterResponse.java` | `dto/response/phone_register_response.go` | Port |
| `api/dto/response/PhoneSendOtpResponse.java` | `dto/response/phone_send_otp_response.go` | Port |
| `api/dto/response/ReferralInfoResponse.java` | `dto/response/referral_info_response.go` | Port |
| `api/dto/response/TenantResponse.java` | `dto/response/tenant_response.go` | Port |

### Batch 1-E — Config + Security (`services/identity/internal/config/`, `services/identity/internal/middleware/`)

| Java File | Go Target File | Status |
|-----------|----------------|--------|
| `config/AccountFields.java` | `config/account_fields.go` | Port |
| `config/CustomUserDetailsService.java` | `config/custom_user_details.go` | Port |
| `config/DevAdminBootstrap.java` | `config/dev_admin_bootstrap.go` | Port |
| `config/JwtProperties.java` | `config/jwt_properties.go` | Port |
| `config/JwtService.java` | `config/jwt_service.go` | Port |
| `config/JwtSigningKeyConfig.java` | `config/jwt_signing_key_config.go` | Port |
| `config/PasswordService.java` | `config/password_service.go` | Port |
| `config/PlatformConfig.java` | `config/platform_config.go` | Port |
| `config/RsaKeyProperties.java` | `config/rsa_key_properties.go` | Port |
| `config/RsaSigningKeys.java` | `config/rsa_signing_keys.go` | Port |
| `config/SecurityConfig.java` | `config/security_config.go` | Port |
| `util/SecurityUtils.java` | `util/security_utils.go` | Port |

### Batch 1-F — API Controllers → Fiber Handlers (`services/identity/internal/handler/`)

| Java Controller | Go Handler File | Routes | Status |
|-----------------|-----------------|--------|--------|
| `api/controller/AdminUserInternalController.java` | `handler/admin_user_handler.go` | `/api/v1/admin/users/*` | Port |
| `api/controller/AffiliateController.java` | `handler/affiliate_handler.go` | `/api/v1/affiliate/*` | Port |
| `api/controller/ComplianceController.java` | `handler/compliance_handler.go` | `/api/v1/admin/compliance/*` | Port |
| `api/controller/CustomerAccountController.java` | `handler/customer_account_handler.go` | `/api/v1/customers/*` | Port |
| `api/controller/CustomerController.java` | `handler/customer_handler.go` | `/api/v1/customers/*` | Port |
| `api/controller/CustomerSelfController.java` | `handler/customer_self_handler.go` | `/api/v1/customers/me/*` | Port |
| `api/controller/IdentityController.java` | `handler/identity_handler.go` | `/api/v1/auth/*` | Port |
| `api/controller/JwksController.java` | `handler/jwks_handler.go` | `/.well-known/jwks.json` | Port |
| `api/controller/KeyRotationController.java` | `handler/key_rotation_handler.go` | `/api/v1/admin/keys/*` | Port |
| `api/controller/MembershipController.java` | `handler/membership_handler.go` | `/api/v1/membership/*` | Port |
| `api/controller/PlatformController.java` | `handler/platform_handler.go` | `/api/v1/platform/*` | Port |
| `api/controller/TenantController.java` | `handler/tenant_handler.go` | `/api/v1/admin/tenants/*` | Port |

### Batch 1-G — Infrastructure + Redis + Webhook (`services/identity/internal/infrastructure/`, `services/identity/internal/redis/`)

| Java File | Go Target File | Status |
|-----------|----------------|--------|
| `infrastructure/WebhookIdempotencyService.java` | `infrastructure/webhook_idempotency.go` | Port |
| `infrastructure/client/CustomerWalletSyncAdapter.java` | `infrastructure/client/customer_wallet_sync.go` | Port |
| `infrastructure/client/DeferredWalletCreditAdapter.java` | `infrastructure/client/deferred_wallet_credit.go` | Port |
| `infrastructure/client/ReferralServiceClient.java` | `infrastructure/client/referral_service_client.go` | Port |
| `infrastructure/ratelimit/LoginLockoutProperties.java` | `infrastructure/ratelimit/login_lockout_properties.go` | Port |
| `infrastructure/ratelimit/LoginLockoutService.java` | `infrastructure/ratelimit/login_lockout_service.go` | Port |
| `infrastructure/ratelimit/UserTierResolver.java` | `infrastructure/ratelimit/user_tier_resolver.go` | Port |
| `redis/RedisHealthConfig.java` | `redis/redis_health_config.go` | Port |
| `redis/ThresholdedRedisHealthIndicator.java` | `redis/thresholded_redis_health.go` | Port |

### Batch 1-H — Router + Main

| Java File | Go Target File | Status |
|-----------|----------------|--------|
| `IdentityServiceApplication.java` | `cmd/identity/main.go` | Port |
| — | `internal/router/router.go` | Create (Fiber route registration) |

**Exit criteria Phase 1:** Identity `go build` and `go test` green; register/login/health endpoints serving on Fiber.

---

## Phase 2 — Catalog Service (Fiber v2)

**Java source:** 138 files under `services/catalog/src/main/java/com/bhukkad/catalog/*`  
**Go target:** `services/catalog/`  
**Depends on:** platform-lib  

### Batch 2-A — Restaurant Domain Entities (`services/catalog/internal/entity/`)

| Java File | Go Target File | Status |
|-----------|----------------|--------|
| `restaurant/domain/entity/CampaignUsage.java` | `campaign_usage.go` | Port |
| `restaurant/domain/entity/Cuisine.java` | `cuisine.go` | Port |
| `restaurant/domain/entity/CustomizationChoice.java` | `customization_choice.go` | Port |
| `restaurant/domain/entity/CustomizationOption.java` | `customization_option.go` | Port |
| `restaurant/domain/entity/DynamicPricingRule.java` | `dynamic_pricing_rule.go` | Port |
| `restaurant/domain/entity/ExperimentExposure.java` | `experiment_exposure.go` | Port |
| `restaurant/domain/entity/InventoryAlert.java` | `inventory_alert.go` | Port |
| `restaurant/domain/entity/MenuCategory.java` | `menu_category.go` | Port |
| `restaurant/domain/entity/MenuItem.java` | `menu_item.go` | Port |
| `restaurant/domain/entity/MenuItemRating.java` | `menu_item_rating.go` | Port |
| `restaurant/domain/entity/MenuVersion.java` | `menu_version.go` | Port |
| `restaurant/domain/entity/PromoBanner.java` | `promo_banner.go` | Port |
| `restaurant/domain/entity/PromotionCampaign.java` | `promotion_campaign.go` | Port |
| `restaurant/domain/entity/Restaurant.java` | `restaurant.go` | Port |
| `restaurant/domain/entity/Review.java` | `review.go` | Port |
| `restaurant/domain/entity/Tenant.java` | `tenant.go` | Port |

### Batch 2-B — Search Domain Entities

| Java File | Go Target File | Status |
|-----------|----------------|--------|
| `search/domain/entity/MenuItemSearchEntity.java` | `entity/menu_item_search_entity.go` | Port |
| `search/domain/entity/RestaurantDocument.java` | `entity/restaurant_document.go` | Port |
| `search/domain/entity/RestaurantSearchEntity.java` | `entity/restaurant_search_entity.go` | Port |

### Batch 2-C — Restaurant Domain Repositories (`services/catalog/internal/repository/`)

| Java File | Go Target File | Status |
|-----------|----------------|--------|
| All 12+ repository interfaces | `restaurant_repository.go`, `menu_item_repository.go`, etc. | Port |

### Batch 2-D — Search Domain Repositories

| Java File | Go Target File | Status |
|-----------|----------------|--------|
| `search/domain/repository/MenuItemSearchRepository.java` | `repository/menu_item_search_repository.go` | Port |
| `search/domain/repository/RestaurantSearchRepository.java` | `repository/restaurant_search_repository.go` | Port |

### Batch 2-E — Restaurant Domain Services (`services/catalog/internal/service/`)

| Java File | Go Target File | Status |
|-----------|----------------|--------|
| `restaurant/domain/service/impl/AutocompleteService.java` | `autocomplete_service.go` | Port |
| `restaurant/domain/service/impl/CuisineService.java` | `cuisine_service.go` | Port |
| `restaurant/domain/service/impl/DynamicPricingService.java` | `dynamic_pricing_service.go` | Port |
| `restaurant/domain/service/impl/ExperimentAssignmentService.java` | `experiment_assignment_service.go` | Port |
| `restaurant/domain/service/impl/InventoryAlertService.java` | `inventory_alert_service.go` | Port |
| `restaurant/domain/service/impl/MenuCategoryService.java` | `menu_category_service.go` | Port |
| `restaurant/domain/service/impl/MenuSearchService.java` | `menu_search_service.go` | Port |
| `restaurant/domain/service/impl/MenuVersionService.java` | `menu_version_service.go` | Port |
| `restaurant/domain/service/impl/PromoBannerAdminService.java` | `promo_banner_admin_service.go` | Port |
| `restaurant/domain/service/impl/PromoBannerService.java` | `promo_banner_service.go` | Port |
| `restaurant/domain/service/impl/PromotionAdminService.java` | `promotion_admin_service.go` | Port |
| `restaurant/domain/service/impl/PromotionCampaignService.java` | `promotion_campaign_service.go` | Port |
| `restaurant/domain/service/impl/PromotionEngineService.java` | `promotion_engine_service.go` | Port |
| `restaurant/domain/service/impl/RestaurantAdminService.java` | `restaurant_admin_service.go` | Port |
| `restaurant/domain/service/impl/RestaurantBusyService.java` | `restaurant_busy_service.go` | Port |
| `restaurant/domain/service/impl/RestaurantDashboardService.java` | `restaurant_dashboard_service.go` | Port |
| `restaurant/domain/service/impl/RestaurantQueryService.java` | `restaurant_query_service.go` | Port |
| `restaurant/domain/service/impl/ReviewService.java` | `review_service.go` | Port |
| `restaurant/domain/service/impl/StockReservationService.java` | `stock_reservation_service.go` | Port |
| `restaurant/domain/service/impl/TenantService.java` | `tenant_service.go` | Port |
| `restaurant/domain/service/LocationService.java` | `location_service.go` | Port |

### Batch 2-F — Search + Personalization Services

| Java File | Go Target File | Status |
|-----------|----------------|--------|
| `search/domain/service/OptimizedSearchService.java` | `service/optimized_search_service.go` | Port |
| `search/domain/service/SearchService.java` | `service/search_service.go` | Port |
| `search/domain/service/impl/SearchSyncProjectionService.java` | `service/search_sync_projection_service.go` | Port |
| `personalization/domain/service/RecommendationQueryService.java` | `service/recommendation_query_service.go` | Port |
| `personalization/domain/service/RecommendationService.java` | `service/recommendation_service.go` | Port |

### Batch 2-G — Mappers + Event Publishers

| Java File | Go Target File | Status |
|-----------|----------------|--------|
| `restaurant/domain/mapper/ImageUrlResolver.java` | `mapper/image_url_resolver.go` | Port |
| `restaurant/domain/mapper/RestaurantMapper.java` | `mapper/restaurant_mapper.go` | Port |
| `restaurant/domain/event/MenuEventsPublisher.java` | `event/menu_events_publisher.go` | Port |
| `restaurant/domain/event/RestaurantEventPublisher.java` | `event/restaurant_event_publisher.go` | Port |

### Batch 2-H — API Controllers → Fiber Handlers

| Java Controller | Go Handler File | Routes | Status |
|-----------------|-----------------|--------|--------|
| `restaurant/api/controller/AdminRestaurantController.java` | `handler/admin_restaurant_handler.go` | `/api/v1/admin/restaurants/*` | Port |
| `restaurant/api/controller/AutocompleteController.java` | `handler/autocomplete_handler.go` | `/api/v1/search/autocomplete` | Port |
| `restaurant/api/controller/CuisineController.java` | `handler/cuisine_handler.go` | `/api/v1/cuisines/*` | Port |
| `restaurant/api/controller/DynamicPricingController.java` | `handler/dynamic_pricing_handler.go` | `/api/v1/dynamic-pricing-rules/*` | Port |
| `restaurant/api/controller/ExperimentAdminController.java` | `handler/experiment_admin_handler.go` | `/api/v1/experiments/*` | Port |
| `restaurant/api/controller/FeedController.java` | `handler/feed_handler.go` | `/api/v1/feed` | Port |
| `restaurant/api/controller/InternalMenuController.java` | `handler/internal_menu_handler.go` | `/api/v1/internal/menu/*` | Port |
| `restaurant/api/controller/InternalRestaurantController.java` | `handler/internal_restaurant_handler.go` | `/api/v1/internal/restaurants/*` | Port |
| `restaurant/api/controller/InventoryAlertController.java` | `handler/inventory_alert_handler.go` | `/api/v1/inventory-alerts/*` | Port |
| `restaurant/api/controller/InventoryStockReservationController.java` | `handler/inventory_stock_reservation_handler.go` | `/api/v1/inventory/stock/*` | Port |
| `restaurant/api/controller/MenuBulkController.java` | `handler/menu_bulk_handler.go` | `/api/v1/menu/bulk/*` | Port |
| `restaurant/api/controller/MenuCategoryCompatController.java` | `handler/menu_category_compat_handler.go` | `/api/v1/menu/categories/compat/*` | Port |
| `restaurant/api/controller/MenuCategoryController.java` | `handler/menu_category_handler.go` | `/api/v1/menu/categories/*` | Port |
| `restaurant/api/controller/MenuOpsController.java` | `handler/menu_ops_handler.go` | `/api/v1/menu/ops/*` | Port |
| `restaurant/api/controller/MenuVersionController.java` | `handler/menu_version_handler.go` | `/api/v1/menu-versions/*` | Port |
| `restaurant/api/controller/PromotionEvaluateController.java` | `handler/promotion_evaluate_handler.go` | `/api/v1/promotions/evaluate` | Port |
| `restaurant/api/controller/PublicBrowseController.java` | `handler/public_browse_handler.go` | `/api/v1/restaurants/*` (public) | Port |
| `restaurant/api/controller/RestaurantController.java` | `handler/restaurant_handler.go` | `/api/v1/restaurants/*` | Port |
| `restaurant/api/controller/RestaurantOwnerController.java` | `handler/restaurant_owner_handler.go` | `/api/v1/restaurant-owner/*` | Port |
| `restaurant/api/controller/ReviewController.java` | `handler/review_handler.go` | `/api/v1/reviews/*` | Port |
| `restaurant/api/controller/SearchController.java` | `handler/search_handler.go` | `/api/v1/search/*` | Port |
| `restaurant/api/controller/SurpriseMeController.java` | `handler/surprise_me_handler.go` | `/api/v1/surprise-me` | Port |
| `restaurant/api/controller/TenantController.java` | `handler/tenant_handler.go` | `/api/v1/tenants/*` | Port |
| `search/api/controller/SearchController.java` | `handler/search_handler.go` | `/api/v1/search/*` | Port |
| `personalization/api/controller/RecommendationController.java` | `handler/recommendation_handler.go` | `/api/v1/recommendations/*` | Port |

### Batch 2-I — Config + Infrastructure + Util

| Java File | Go Target File | Status |
|-----------|----------------|--------|
| `restaurant/config/ExperimentProperties.java` | `config/experiment_properties.go` | Port |
| `restaurant/config/PlatformConfig.java` | `config/platform_config.go` | Port |
| `restaurant/config/SecurityConfig.java` | `config/security_config.go` | Port |
| `restaurant/config/StockReservationProperties.java` | `config/stock_reservation_properties.go` | Port |
| `personalization/config/PersonalizationConfig.java` | `config/personalization_config.go` | Port |
| `personalization/config/RecommendationProperties.java` | `config/recommendation_properties.go` | Port |
| `search/config/ElasticsearchConfig.java` | `config/elasticsearch_config.go` | Port |
| `search/config/SearchFuzzyConfig.java` | `config/search_fuzzy_config.go` | Port |
| `search/config/SearchFuzzyProperties.java` | `config/search_fuzzy_properties.go` | Port |
| `search/config/SearchSchedulingConfig.java` | `config/search_scheduling_config.go` | Port |
| `search/config/SearchSyncProperties.java` | `config/search_sync_properties.go` | Port |
| `restaurant/infrastructure/cache/MenuCacheInvalidator.java` | `infrastructure/cache/menu_cache_invalidator.go` | Port |
| `restaurant/infrastructure/cache/RestaurantCacheKeys.java` | `infrastructure/cache/restaurant_cache_keys.go` | Port |
| `restaurant/util/TrieIndex.java` | `util/trie_index.go` | Port |

### Batch 2-J — Router + Main

| Java File | Go Target File | Status |
|-----------|----------------|--------|
| `CatalogServiceApplication.java` | `cmd/catalog/main.go` | Port |
| — | `internal/router/router.go` | Create |

**Exit criteria Phase 2:** Catalog build/test green; browse/search endpoints on Fiber.

---

## Phase 3 — Commerce Service (Fiber v2)

**Java source:** 266 files under `services/commerce/src/main/java/com/bhukkad/commerce/*`  
**Go target:** `services/commerce/`  
**Depends on:** platform-lib, identity client, catalog client  

### Batch 3-A — Order Domain Entities (`services/commerce/internal/domain/order/`)

| Java File | Go Target File | Status |
|-----------|----------------|--------|
| `order/domain/entity/Cart.java` | `cart.go` | Port |
| `order/domain/entity/CartItem.java` | `cart_item.go` | Port |
| `order/domain/entity/Coupon.java` | `coupon.go` | Port |
| `order/domain/entity/CouponUsage.java` | `coupon_usage.go` | Port |
| `order/domain/entity/GiftCard.java` | `gift_card.go` | Port |
| `order/domain/entity/GiftOrder.java` | `gift_order.go` | Port |
| `order/domain/entity/GroupOrder.java` | `group_order.go` | Port |
| `order/domain/entity/GroupOrderMember.java` | `group_order_member.go` | Port |
| `order/domain/entity/Order.java` | `order.go` | Port |
| `order/domain/entity/OrderDeliveryProof.java` | `order_delivery_proof.go` | Port |
| `order/domain/entity/OrderEtaSnapshot.java` | `order_eta_snapshot.go` | Port |
| `order/domain/entity/OrderInvoice.java` | `order_invoice.go` | Port |
| `order/domain/entity/OrderItem.java` | `order_item.go` | Port |
| `order/domain/entity/OrderTimelineEvent.java` | `order_timeline_event.go` | Port |
| `order/domain/entity/Subscription.java` | `subscription.go` | Port |
| `order/domain/entity/SubscriptionDelivery.java` | `subscription_delivery.go` | Port |
| `order/domain/entity/SubscriptionPlan.java` | `subscription_plan.go` | Port |

### Batch 3-B — Payment Domain Entities (`services/commerce/internal/domain/payment/`)

| Java File | Go Target File | Status |
|-----------|----------------|--------|
| `payment/domain/entity/AgentCodWallet.java` | `agent_cod_wallet.go` | Port |
| `payment/domain/entity/CodWalletLedger.java` | `cod_wallet_ledger.go` | Port |
| `payment/domain/entity/CommissionTier.java` | `commission_tier.go` | Port |
| `payment/domain/entity/DunningRun.java` | `dunning_run.go` | Port |
| `payment/domain/entity/Payment.java` | `payment.go` | Port |
| `payment/domain/entity/RestaurantSettlement.java` | `restaurant_settlement.go` | Port |
| `payment/domain/entity/RiderEarning.java` | `rider_earning.go` | Port |
| `payment/domain/entity/SettlementRun.java` | `settlement_run.go` | Port |
| `payment/domain/entity/WalletBalance.java` | `wallet_balance.go` | Port |
| `payment/domain/entity/WalletTransaction.java` | `wallet_transaction.go` | Port |

### Batch 3-C — Delivery Domain Entities (`services/commerce/internal/domain/delivery/`)

| Java File | Go Target File | Status |
|-----------|----------------|--------|
| `delivery/domain/entity/AgentActiveLoad.java` | `agent_active_load.go` | Port |
| `delivery/domain/entity/AgentShift.java` | `agent_shift.go` | Port |
| `delivery/domain/entity/CityConfig.java` | `city_config.go` | Port |
| `delivery/domain/entity/DeliveryAgent.java` | `delivery_agent.go` | Port |
| `delivery/domain/entity/DeliveryAssignment.java` | `delivery_assignment.go` | Port |
| `delivery/domain/entity/DeliveryZone.java` | `delivery_zone.go` | Port |
| `delivery/domain/entity/RiderDeliveryBatch.java` | `rider_delivery_batch.go` | Port |
| `delivery/domain/entity/RiderDeliveryBatchOrder.java` | `rider_delivery_batch_order.go` | Port |
| `delivery/domain/entity/RiderLocationUpdate.java` | `rider_location_update.go` | Port |
| `delivery/domain/entity/ZoneSurgeRule.java` | `zone_surge_rule.go` | Port |

### Batch 3-D — Repositories (order + payment + delivery, ~35 repositories)

| Java Repository | Go Target File | Status |
|-----------------|----------------|--------|
| `order/domain/repository/CartRepository.java` | `repository/order/cart_repository.go` | Port |
| `order/domain/repository/CartItemRepository.java` | `repository/order/cart_item_repository.go` | Port |
| `order/domain/repository/CouponRepository.java` | `repository/order/coupon_repository.go` | Port |
| `order/domain/repository/CouponUsageRepository.java` | `repository/order/coupon_usage_repository.go` | Port |
| `order/domain/repository/GiftCardRepository.java` | `repository/order/gift_card_repository.go` | Port |
| `order/domain/repository/GiftOrderRepository.java` | `repository/order/gift_order_repository.go` | Port |
| `order/domain/repository/GroupOrderRepository.java` | `repository/order/group_order_repository.go` | Port |
| `order/domain/repository/GroupOrderMemberRepository.java` | `repository/order/group_order_member_repository.go` | Port |
| `order/domain/repository/OrderRepository.java` | `repository/order/order_repository.go` | Port |
| `order/domain/repository/OrderDeliveryProofRepository.java` | `repository/order/order_delivery_proof_repository.go` | Port |
| `order/domain/repository/OrderEtaSnapshotRepository.java` | `repository/order/order_eta_snapshot_repository.go` | Port |
| `order/domain/repository/OrderInvoiceRepository.java` | `repository/order/order_invoice_repository.go` | Port |
| `order/domain/repository/OrderItemRepository.java` | `repository/order/order_item_repository.go` | Port |
| `order/domain/repository/OrderTimelineEventRepository.java` | `repository/order/order_timeline_event_repository.go` | Port |
| `order/domain/repository/SubscriptionRepository.java` | `repository/order/subscription_repository.go` | Port |
| `order/domain/repository/SubscriptionDeliveryRepository.java` | `repository/order/subscription_delivery_repository.go` | Port |
| `order/domain/repository/SubscriptionPlanRepository.java` | `repository/order/subscription_plan_repository.go` | Port |
| `payment/domain/repository/PaymentRepository.java` | `repository/payment/payment_repository.go` | Port |
| `payment/domain/repository/WalletBalanceRepository.java` | `repository/payment/wallet_balance_repository.go` | Port |
| `payment/domain/repository/WalletTransactionRepository.java` | `repository/payment/wallet_transaction_repository.go` | Port |
| `payment/domain/repository/AgentCodWalletRepository.java` | `repository/payment/agent_cod_wallet_repository.go` | Port |
| `payment/domain/repository/CodWalletLedgerRepository.java` | `repository/payment/cod_wallet_ledger_repository.go` | Port |
| `payment/domain/repository/CommissionTierRepository.java` | `repository/payment/commission_tier_repository.go` | Port |
| `payment/domain/repository/DunningRunRepository.java` | `repository/payment/dunning_run_repository.go` | Port |
| `payment/domain/repository/RestaurantSettlementRepository.java` | `repository/payment/restaurant_settlement_repository.go` | Port |
| `payment/domain/repository/RiderEarningRepository.java` | `repository/payment/rider_earning_repository.go` | Port |
| `payment/domain/repository/SettlementRunRepository.java` | `repository/payment/settlement_run_repository.go` | Port |
| `delivery/domain/repository/DeliveryAgentRepository.java` | `repository/delivery/delivery_agent_repository.go` | Port |
| `delivery/domain/repository/DeliveryAssignmentRepository.java` | `repository/delivery/delivery_assignment_repository.go` | Port |
| `delivery/domain/repository/DeliveryZoneRepository.java` | `repository/delivery/delivery_zone_repository.go` | Port |
| `delivery/domain/repository/CityConfigRepository.java` | `repository/delivery/city_config_repository.go` | Port |
| `delivery/domain/repository/RiderLocationUpdateRepository.java` | `repository/delivery/rider_location_update_repository.go` | Port |
| `delivery/domain/repository/RiderDeliveryBatchRepository.java` | `repository/delivery/rider_delivery_batch_repository.go` | Port |
| `delivery/domain/repository/ZoneSurgeRuleRepository.java` | `repository/delivery/zone_surge_rule_repository.go` | Port |

### Batch 3-E — Mappers

| Java File | Go Target File | Status |
|-----------|----------------|--------|
| `order/domain/mapper/CartMapper.java` | `mapper/order/cart_mapper.go` | Port |
| `order/domain/mapper/OrderMapper.java` | `mapper/order/order_mapper.go` | Port |
| `payment/domain/mapper/PaymentMapper.java` | `mapper/payment/payment_mapper.go` | Port |

### Batch 3-F — Order Domain Services (`services/commerce/internal/service/order/`)

| Java File | Go Target File | Status |
|-----------|----------------|--------|
| `order/domain/service/impl/AsyncOrderCreateService.java` | `async_order_create_service.go` | Port |
| `order/domain/service/impl/CartRecoveryService.java` | `cart_recovery_service.go` | Port |
| `order/domain/service/impl/CartService.java` | `cart_service.go` | Port |
| `order/domain/service/impl/CouponService.java` | `coupon_service.go` | Port |
| `order/domain/service/impl/GroupOrderService.java` | `group_order_service.go` | Port |
| `order/domain/service/impl/OrderArchiveService.java` | `order_archive_service.go` | Port |
| `order/domain/service/impl/OrderAssistService.java` | `order_assist_service.go` | Port |
| `order/domain/service/impl/OrderCreateIdempotencyService.java` | `order_create_idempotency_service.go` | Port |
| `order/domain/service/impl/OrderCreateJobService.java` | `order_create_job_service.go` | Port |
| `order/domain/service/impl/OrderCreationService.java` | `order_creation_service.go` | Port |
| `order/domain/service/impl/OrderEtaService.java` | `order_eta_service.go` | Port |
| `order/domain/service/impl/OrderEventPublisher.java` | `order_event_publisher.go` | Port |
| `order/domain/service/impl/OrderInvoiceService.java` | `order_invoice_service.go` | Port |
| `order/domain/service/impl/OrderLifecycleService.java` | `order_lifecycle_service.go` | Port |
| `order/domain/service/impl/OrderQueryService.java` | `order_query_service.go` | Port |
| `order/domain/service/impl/OrderReorderService.java` | `order_reorder_service.go` | Port |
| `order/domain/service/impl/OrderSagaCompensationService.java` | `order_saga_compensation_service.go` | Port |
| `order/domain/service/impl/OrderService.java` | `order_service.go` | Port |
| `order/domain/service/impl/OrderStatusService.java` | `order_status_service.go` | Port |
| `order/domain/service/impl/OrderTimelineService.java` | `order_timeline_service.go` | Port |
| `order/domain/service/impl/PaymentSagaEventConsumer.java` | `payment_saga_event_consumer.go` | Port |
| `order/domain/service/impl/SagaOutcome.java` | `saga_outcome.go` | Port |
| `order/domain/service/impl/ScheduledOrderProcessor.java` | `scheduled_order_processor.go` | Port |
| `order/domain/service/impl/ScheduledOrderValidator.java` | `scheduled_order_validator.go` | Port |
| `order/domain/service/impl/SocialOrderService.java` | `social_order_service.go` | Port |
| `order/domain/service/impl/StuckOrderSweep.java` | `stuck_order_sweep.go` | Port |
| `order/domain/service/impl/SubscriptionScheduler.java` | `subscription_scheduler.go` | Port |
| `order/domain/service/impl/SubscriptionService.java` | `subscription_service.go` | Port |

### Batch 3-G — Payment Domain Services (`services/commerce/internal/service/payment/`)

| Java File | Go Target File | Status |
|-----------|----------------|--------|
| `payment/domain/service/AutoRefundService.java` | `auto_refund_service.go` | Port |
| `payment/domain/service/CodWalletService.java` | `cod_wallet_service.go` | Port |
| `payment/domain/service/CommissionTierService.java` | `commission_tier_service.go` | Port |
| `payment/domain/service/DunningService.java` | `dunning_service.go` | Port |
| `payment/domain/service/InternalPaymentService.java` | `internal_payment_service.go` | Port |
| `payment/domain/service/PaymentService.java` | `payment_service.go` | Port |
| `payment/domain/service/RiderEarningService.java` | `rider_earning_service.go` | Port |
| `payment/domain/service/SettlementAutomationService.java` | `settlement_automation_service.go` | Port |
| `payment/domain/service/SettlementService.java` | `settlement_service.go` | Port |
| `payment/domain/service/WalletService.java` | `wallet_service.go` | Port |
| `payment/domain/service/WebhookService.java` | `webhook_service.go` | Port |

### Batch 3-H — Delivery Domain Services (`services/commerce/internal/service/delivery/`)

| Java File | Go Target File | Status |
|-----------|----------------|--------|
| `delivery/domain/service/impl/DeliveryOpsService.java` | `delivery_ops_service.go` | Port |
| `delivery/domain/service/impl/DeliveryService.java` | `delivery_service.go` | Port |
| `delivery/domain/service/impl/EtaService.java` | `eta_service.go` | Port |
| `delivery/domain/service/impl/RiderLocationRetentionService.java` | `rider_location_retention_service.go` | Port |
| `delivery/domain/service/impl/RiderOpsService.java` | `rider_ops_service.go` | Port |
| `delivery/domain/service/impl/RiderProximityMatcher.java` | `rider_proximity_matcher.go` | Port |

### Batch 3-I — Event Publishers

| Java File | Go Target File | Status |
|-----------|----------------|--------|
| `payment/domain/event/PaymentEventPublisher.java` | `event/payment_event_publisher.go` | Port |

### Batch 3-J — API Controllers → Fiber Handlers

| Java Controller | Go Handler File | Routes | Status |
|-----------------|-----------------|--------|--------|
| `order/api/controller/AdminOrderInternalController.java` | `handler/order/admin_order_handler.go` | `/api/v1/admin/orders/*` | Port |
| `order/api/controller/CartController.java` | `handler/order/cart_handler.go` | `/api/v1/carts/*` | Port |
| `order/api/controller/CouponController.java` | `handler/order/coupon_handler.go` | `/api/v1/coupons/*` | Port |
| `order/api/controller/CustomerOrderController.java` | `handler/order/customer_order_handler.go` | `/api/v1/orders/*` | Port |
| `order/api/controller/DeliveryTruthAliasController.java` | `handler/order/delivery_truth_alias_handler.go` | `/api/v1/delivery-truth/*` | Port |
| `order/api/controller/DisputeController.java` | `handler/order/dispute_handler.go` | `/api/v1/disputes/*` | Port |
| `order/api/controller/GiftCardController.java` | `handler/order/gift_card_handler.go` | `/api/v1/gift-cards/*` | Port |
| `order/api/controller/GroupOrderController.java` | `handler/order/group_order_handler.go` | `/api/v1/group-orders/*` | Port |
| `order/api/controller/InternalOrderController.java` | `handler/order/internal_order_handler.go` | `/api/v1/internal/orders/*` | Port |
| `order/api/controller/InternalRecommendationController.java` | `handler/order/internal_recommendation_handler.go` | `/api/v1/internal/recommendations/*` | Port |
| `order/api/controller/LegacyCartCompatController.java` | `handler/order/legacy_cart_compat_handler.go` | `/api/v1/legacy/cart/*` | Port |
| `order/api/controller/LegacyOrderCompatController.java` | `handler/order/legacy_order_compat_handler.go` | `/api/v1/legacy/orders/*` | Port |
| `order/api/controller/OrderAdjunctController.java` | `handler/order/order_adjunct_handler.go` | `/api/v1/orders/adjunct/*` | Port |
| `order/api/controller/OrderAssistController.java` | `handler/order/order_assist_handler.go` | `/api/v1/orders/assist/*` | Port |
| `order/api/controller/OrderController.java` | `handler/order/order_handler.go` | `/api/v1/orders/*` | Port |
| `order/api/controller/OrderGrowthController.java` | `handler/order/order_growth_handler.go` | `/api/v1/orders/growth/*` | Port |
| `order/api/controller/OrderOpsController.java` | `handler/order/order_ops_handler.go` | `/api/v1/orders/ops/*` | Port |
| `order/api/controller/OrderStreamController.java` | `handler/order/order_stream_handler.go` | `/api/v1/orders/stream/*` | Port |
| `order/api/controller/SocialSelfCompatController.java` | `handler/order/social_self_compat_handler.go` | `/api/v1/social/self/*` | Port |
| `order/api/controller/SubscriptionController.java` | `handler/order/subscription_handler.go` | `/api/v1/subscriptions/*` | Port |
| `payment/api/controller/DeliveryPaymentController.java` | `handler/payment/delivery_payment_handler.go` | `/api/v1/payment/delivery/*` | Port |
| `payment/api/controller/InternalPaymentController.java` | `handler/payment/internal_payment_handler.go` | `/api/v1/internal/payment/*` | Port |
| `payment/api/controller/PaymentController.java` | `handler/payment/payment_handler.go` | `/api/v1/payment/*` | Port |
| `payment/api/controller/PaymentOperationsController.java` | `handler/payment/payment_operations_handler.go` | `/api/v1/payment/ops/*` | Port |
| `payment/api/controller/PaymentWebhookController.java` | `handler/payment/payment_webhook_handler.go` | `/api/v1/payment/webhook/*` | Port |
| `payment/api/controller/WalletController.java` | `handler/payment/wallet_handler.go` | `/api/v1/wallet/*` | Port |
| `delivery/api/controller/AdminZoneController.java` | `handler/delivery/admin_zone_handler.go` | `/api/v1/delivery/zones/*` | Port |
| `delivery/api/controller/CityInternalController.java` | `handler/delivery/city_internal_handler.go` | `/api/v1/delivery/cities/*` | Port |
| `delivery/api/controller/DeliveryController.java` | `handler/delivery/delivery_handler.go` | `/api/v1/delivery/*` | Port |
| `delivery/api/controller/RiderSelfController.java` | `handler/delivery/rider_self_handler.go` | `/api/v1/delivery/rider/*` | Port |
| `delivery/api/controller/RiderWalletController.java` | `handler/delivery/rider_wallet_handler.go` | `/api/v1/delivery/wallet/*` | Port |
| `delivery/api/controller/ServiceabilityCheckController.java` | `handler/delivery/serviceability_check_handler.go` | `/api/v1/delivery/serviceability/check` | Port |
| `delivery/api/controller/ServiceabilityController.java` | `handler/delivery/serviceability_handler.go` | `/api/v1/delivery/serviceability/*` | Port |

### Batch 3-K — Config + AuthZ + Infrastructure Clients + Messaging

| Java File | Go Target File | Status |
|-----------|----------------|--------|
| `order/config/OrderSagaProperties.java` | `config/order_saga_properties.go` | Port |
| `order/config/ScheduledOrderProperties.java` | `config/scheduled_order_properties.go` | Port |
| `order/config/SubscriptionProperties.java` | `config/subscription_properties.go` | Port |
| `payment/config/GatewayConfig.java` | `config/payment_gateway_config.go` | Port |
| `payment/config/OrphanedPaymentCleanupScheduler.java` | `config/orphaned_payment_cleanup_scheduler.go` | Port |
| `payment/config/RazorpayWebhookPreflight.java` | `config/razorpay_webhook_preflight.go` | Port |
| `payment/config/SettlementAutomationProperties.java` | `config/settlement_automation_properties.go` | Port |
| `payment/config/SettlementAutomationScheduler.java` | `config/settlement_automation_scheduler.go` | Port |
| `delivery/config/DeliveryEtaConfig.java` | `config/delivery_eta_config.go` | Port |
| `delivery/config/DeliveryEtaProperties.java` | `config/delivery_eta_properties.go` | Port |
| `delivery/config/DeliveryMatchingProperties.java` | `config/delivery_matching_properties.go` | Port |
| `delivery/config/DeliveryProofProperties.java` | `config/delivery_proof_properties.go` | Port |
| `delivery/config/DeliveryTruthProperties.java` | `config/delivery_truth_properties.go` | Port |
| `delivery/config/GeoMatchingProperties.java` | `config/geo_matching_properties.go` | Port |
| `order/domain/authz/OrderOwnershipPolicy.java` | `authz/order_ownership_policy.go` | Port |
| `order/infrastructure/client/RestaurantClient.java` | `infrastructure/client/restaurant_client.go` | Port |
| `order/infrastructure/client/PaymentServiceClient.java` | `infrastructure/client/payment_service_client.go` | Port |
| `order/infrastructure/client/SupportTicketDisputeClient.java` | `infrastructure/client/support_ticket_dispute_client.go` | Port |
| `delivery/infrastructure/messaging/OrderLive*` | `infrastructure/messaging/order_live.go` | Port |

### Batch 3-L — Router + Main

| Java File | Go Target File | Status |
|-----------|----------------|--------|
| `CommerceServiceApplication.java` | `cmd/commerce/main.go` | Port |
| — | `internal/router/router.go` | Create |

**Exit criteria Phase 3:** Commerce build/test green; order/create/payment endpoints on Fiber.

---

## Phase 4 — Engagement Service (Fiber v2)

**Java source:** 220 files under `services/engagement/src/main/java/com/bhukkad/engagement/*`  
**Go target:** `services/engagement/`  
**Depends on:** platform-lib, commerce client, catalog client  

### Batch 4-A — Social Domain Entities (`services/engagement/internal/domain/social/`)

| Java File | Go Target File | Status |
|-----------|----------------|--------|
| `social/domain/entity/PostComment.java` | `post_comment.go` | Port |
| `social/domain/entity/PostLike.java` | `post_like.go` | Port |
| `social/domain/entity/PostOrderConversion.java` | `post_order_conversion.go` | Port |
| `social/domain/entity/SocialPost.java` | `social_post.go` | Port |

### Batch 4-B — Chat Domain Entities

| Java File | Go Target File | Status |
|-----------|----------------|--------|
| `chat/domain/entity/Attachment.java` | `attachment.go` | Port |
| `chat/domain/entity/ChatMessage.java` | `chat_message.go` | Port |
| `chat/domain/entity/ChatSession.java` | `chat_session.go` | Port |

### Batch 4-C — Growth Domain Entities

| Java File | Go Target File | Status |
|-----------|----------------|--------|
| `growth/domain/entity/LoyaltyPointBalance.java` | `loyalty_point_balance.go` | Port |
| `growth/domain/entity/LoyaltyPointsLedger.java` | `loyalty_points_ledger.go` | Port |
| `growth/domain/entity/PromotionCampaign.java` | `promotion_campaign.go` | Port |
| `growth/domain/entity/ReferralRecord.java` | `referral_record.go` | Port |

### Batch 4-D — Referral Domain Entities

| Java File | Go Target File | Status |
|-----------|----------------|--------|
| `referral/domain/entity/AffiliateCode.java` | `affiliate_code.go` | Port |
| `referral/domain/entity/AffiliateReferral.java` | `affiliate_referral.go` | Port |
| `referral/domain/entity/ReferralRewardLedger.java` | `referral_reward_ledger.go` | Port |
| `referral/domain/entity/UserReferralCode.java` | `user_referral_code.go` | Port |

### Batch 4-E — Notification Domain Entities

| Java File | Go Target File | Status |
|-----------|----------------|--------|
| `notification/domain/entity/Notification.java` | `notification.go` | Port |

### Batch 4-F — Realtime Domain Entities

| Java File | Go Target File | Status |
|-----------|----------------|--------|
| `realtime/domain/event/LiveUpdateEvent.java` | `event/live_update_event.go` | Port |
| `realtime/domain/event/OrderLiveUpdate.java` | `event/order_live_update.go` | Port |

### Batch 4-G — Survey Domain Entities

| Java File | Go Target File | Status |
|-----------|----------------|--------|
| `survey/domain/entity/DeliverySurvey.java` | `delivery_survey.go` | Port |
| `survey/domain/entity/TrendingDish.java` | `trending_dish.go` | Port |

### Batch 4-H — Fraud Domain Entities

| Java File | Go Target File | Status |
|-----------|----------------|--------|
| `fraud/domain/entity/FraudCase.java` | `fraud_case.go` | Port |
| `fraud/domain/entity/FraudFlag.java` | `fraud_flag.go` | Port |

### Batch 4-I — Support/Chat Domain Entities

| Java File | Go Target File | Status |
|-----------|----------------|--------|
| `support/chat/domain/entity/Attachment.java` | `attachment.go` | Port |
| `support/chat/domain/entity/ChatMessage.java` | `chat_message.go` | Port |
| `support/chat/domain/entity/ChatRoom.java` | `chat_room.go` | Port |
| `support/chat/domain/entity/FraudAlert.java` | `fraud_alert.go` | Port |
| `support/chat/domain/entity/OrderReference.java` | `order_reference.go` | Port |

### Batch 4-J — Repositories (~20 repositories across social/chat/growth/referral/notification/survey/fraud/support)

| Java Repository | Go Target File | Status |
|-----------------|----------------|--------|
| `social/domain/repository/*` (4 repositories) | `repository/social/*.go` | Port all |
| `chat/domain/repository/*` (3 repositories) | `repository/chat/*.go` | Port all |
| `growth/domain/repository/*` (4 repositories) | `repository/growth/*.go` | Port all |
| `referral/domain/repository/*` (4 repositories) | `repository/referral/*.go` | Port all |
| `notification/domain/repository/NotificationRepository.java` | `repository/notification/notification_repository.go` | Port |
| `fraud/domain/repository/FraudCaseRepository.java` | `repository/fraud/fraud_case_repository.go` | Port |
| `support/chat/domain/repository/*` (5 repositories) | `repository/support_chat/*.go` | Port all |
| `survey/domain/repository/*` (2 repositories) | `repository/survey/*.go` | Port all |

### Batch 4-K — Social Domain Services

| Java File | Go Target File | Status |
|-----------|----------------|--------|
| `social/domain/service/LikeCounterManager.java` | `service/social/like_counter_manager.go` | Port |
| `social/domain/service/LikeSyncService.java` | `service/social/like_sync_service.go` | Port |
| `social/domain/service/PostOrderConversionService.java` | `service/social/post_order_conversion_service.go` | Port |
| `social/domain/service/SocialFeedService.java` | `service/social/social_feed_service.go` | Port |
| `social/domain/service/SocialLikeService.java` | `service/social/social_like_service.go` | Port |
| `social/domain/service/SocialPostService.java` | `service/social/social_post_service.go` | Port |
| `social/domain/service/impl/OrderFromPostIdempotencyService.java` | `service/social/order_from_post_idempotency_service.go` | Port |

### Batch 4-L — Chat Domain Services + AI Tools

| Java File | Go Target File | Status |
|-----------|----------------|--------|
| `chat/ai/DevOrderLookupTool.java` | `service/chat/ai/dev_order_lookup_tool.go` | Port |
| `chat/ai/DevOrderTrackingTool.java` | `service/chat/ai/dev_order_tracking_tool.go` | Port |
| `chat/ai/DevRefundTool.java` | `service/chat/ai/dev_refund_tool.go` | Port |
| `chat/ai/DevSupportTicketTool.java` | `service/chat/ai/dev_support_ticket_tool.go` | Port |
| `chat/ai/EmbeddingProvider.java` | `service/chat/ai/embedding_provider.go` | Port |
| `chat/ai/EvaluationHarness.java` | `service/chat/ai/evaluation_harness.go` | Port |
| `chat/ai/InMemoryVectorStore.java` | `service/chat/ai/in_memory_vector_store.go` | Port |
| `chat/ai/IntentClassifier.java` | `service/chat/ai/intent_classifier.go` | Port |
| `chat/ai/KeywordIntentClassifier.java` | `service/chat/ai/keyword_intent_classifier.go` | Port |
| `chat/ai/KnowledgeIngestionService.java` | `service/chat/ai/knowledge_ingestion_service.go` | Port |
| `chat/ai/KnowledgeSourceProvider.java` | `service/chat/ai/knowledge_source_provider.go` | Port |
| `chat/ai/OrderLookupTool.java` | `service/chat/ai/order_lookup_tool.go` | Port |
| `chat/ai/OrderTrackingTool.java` | `service/chat/ai/order_tracking_tool.go` | Port |
| `chat/ai/PgVectorStore.java` | `service/chat/ai/pg_vector_store.go` | Port |
| `chat/ai/PiiRedactor.java` | `service/chat/ai/pii_redactor.go` | Port |
| `chat/ai/RefundTool.java` | `service/chat/ai/refund_tool.go` | Port |
| `chat/ai/SimpleEmbeddingProvider.java` | `service/chat/ai/simple_embedding_provider.go` | Port |
| `chat/ai/StaticKnowledgeSourceProvider.java` | `service/chat/ai/static_knowledge_source_provider.go` | Port |
| `chat/ai/SupportBotService.java` | `service/chat/ai/support_bot_service.go` | Port |
| `chat/ai/SupportTicketTool.java` | `service/chat/ai/support_ticket_tool.go` | Port |
| `chat/ai/SupportTicketToolImpl.java` | `service/chat/ai/support_ticket_tool_impl.go` | Port |
| `chat/ai/VectorStore.java` | `service/chat/ai/vector_store.go` | Port |
| `chat/ai/VectorStoreConfig.java` | `service/chat/ai/vector_store_config.go` | Port |

### Batch 4-M — Growth + Referral + Notification Services

| Java File | Go Target File | Status |
|-----------|----------------|--------|
| `growth/domain/service/CampaignService.java` | `service/growth/campaign_service.go` | Port |
| `growth/domain/service/LoyaltyCreditService.java` | `service/growth/loyalty_credit_service.go` | Port |
| `growth/domain/service/LoyaltyReconciliationService.java` | `service/growth/loyalty_reconciliation_service.go` | Port |
| `growth/domain/service/LoyaltyService.java` | `service/growth/loyalty_service.go` | Port |
| `growth/domain/service/ReferralTrackingService.java` | `service/growth/referral_tracking_service.go` | Port |
| `referral/domain/service/AffiliateService.java` | `service/referral/affiliate_service.go` | Port |
| `referral/domain/service/ReferralService.java` | `service/referral/referral_service.go` | Port |
| `notification/domain/service/impl/NotificationDispatchService.java` | `service/notification/notification_dispatch_service.go` | Port |

### Batch 4-N — Realtime + Survey + Fraud Services

| Java File | Go Target File | Status |
|-----------|----------------|--------|
| `realtime/domain/service/OrderSseStreamService.java` | `service/realtime/order_sse_stream_service.go` | Port |
| `survey/domain/service/SurveyService.java` | `service/survey/survey_service.go` | Port |
| `survey/domain/service/TrendingDishService.java` | `service/survey/trending_dish_service.go` | Port |
| `fraud/domain/service/AttachmentValidator.java` | `service/fraud/attachment_validator.go` | Port |
| `fraud/domain/service/FraudDetectionEngine.java` | `service/fraud/fraud_detection_engine.go` | Port |
| `fraud/domain/service/FraudScoringEngine.java` | `service/fraud/fraud_scoring_engine.go` | Port |

### Batch 4-O — Event Publishers + Feed + Cache

| Java File | Go Target File | Status |
|-----------|----------------|--------|
| `social/event/LikeToggledEvent.java` | `event/social/like_toggled_event.go` | Port |
| `social/event/PostCreatedEvent.java` | `event/social/post_created_event.go` | Port |
| `social/event/PostDeletedEvent.java` | `event/social/post_deleted_event.go` | Port |
| `chat/domain/event/MessageSentEvent.java` | `event/chat/message_sent_event.go` | Port |
| `chat/domain/listener/MessageEventProcessor.java` | `event/chat/message_event_processor.go` | Port |
| `social/feed/FeedInvalidationHandler.java` | `feed/social/feed_invalidation_handler.go` | Port |
| `social/feed/FeedSegmentBuilder.java` | `feed/social/feed_segment_builder.go` | Port |
| `social/cache/FeedCacheService.java` | `cache/social/feed_cache_service.go` | Port |

### Batch 4-P — API Controllers → Fiber Handlers

| Java Controller | Go Handler File | Routes | Status |
|-----------------|-----------------|--------|--------|
| `chat/api/controller/ChatBotController.java` | `handler/chat/chat_bot_handler.go` | `/api/v1/chat/bot/*` | Port |
| `chat/api/controller/ChatController.java` | `handler/chat/chat_handler.go` | `/api/v1/chat/*` | Port |
| `fraud/api/controller/FraudController.java` | `handler/fraud/fraud_handler.go` | `/api/v1/fraud/*` | Port |
| `growth/api/controller/GrowthController.java` | `handler/growth/growth_handler.go` | `/api/v1/growth/*` | Port |
| `growth/api/controller/LoyaltySelfController.java` | `handler/growth/loyalty_self_handler.go` | `/api/v1/loyalty/self/*` | Port |
| `notification/api/controller/NotificationController.java` | `handler/notification/notification_handler.go` | `/api/v1/notifications/*` | Port |
| `realtime/api/controller/LiveStreamController.java` | `handler/realtime/live_stream_handler.go` | `/api/v1/realtime/live/*` | Port |
| `referral/api/controller/ReferralController.java` | `handler/referral/referral_handler.go` | `/api/v1/referral/*` | Port |
| `social/api/controller/OrderFromPostController.java` | `handler/social/order_from_post_handler.go` | `/api/v1/social/order-from-post` | Port |
| `social/api/controller/PostController.java` | `handler/social/post_handler.go` | `/api/v1/posts/*` | Port |
| `support/chat/api/controller/FraudAlertController.java` | `handler/support_chat/fraud_alert_handler.go` | `/api/v1/support/chat/fraud-alerts/*` | Port |
| `support/chat/api/controller/SupportChatController.java` | `handler/support_chat/support_chat_handler.go` | `/api/v1/support/chat/*` | Port |
| `support/chat/websocket/ChatWebSocketController.java` | `handler/support_chat/chat_websocket_handler.go` | `/api/v1/support/chat/ws` | Port |
| `survey/api/controller/SurveyController.java` | `handler/survey/survey_handler.go` | `/api/v1/surveys/*` | Port |

### Batch 4-Q — Config

| Java File | Go Target File | Status |
|-----------|----------------|--------|
| `notification/config/*` | `config/notification/*.go` | Port all |
| `growth/config/*` | `config/growth/*.go` | Port all |
| `referral/config/*` | `config/referral/*.go` | Port all |
| `realtime/config/*` | `config/realtime/*.go` | Port all |
| `fraud/config/*` | `config/fraud/*.go` | Port all |

### Batch 4-R — Router + Main

| Java File | Go Target File | Status |
|-----------|----------------|--------|
| `EngagementServiceApplication.java` | `cmd/engagement/main.go` | Port |
| — | `internal/router/router.go` | Create |

**Exit criteria Phase 4:** Engagement build/test green; social/post/chat/realtime endpoints on Fiber.

---

## Phase 5 — Admin Service (Fiber v2)

**Java source:** 97 files under `services/admin/src/main/java/com/bhukkad/admin/*`  
**Go target:** `services/admin/`  
**Depends on:** platform-lib, commerce client  

### Batch 5-A — Analytics Domain Entities (`services/admin/internal/domain/analytics/`)

| Java File | Go Target File | Status |
|-----------|----------------|--------|
| `analytics/domain/entity/AnalyticsExportTask.java` | `analytics_export_task.go` | Port |
| `analytics/domain/entity/ApiKey.java` | `api_key.go` | Port |
| `analytics/domain/entity/AuditEvent.java` | `audit_event.go` | Port |
| `analytics/domain/entity/ChurnScore.java` | `churn_score.go` | Port |
| `analytics/domain/entity/ConsentRecord.java` | `consent_record.go` | Port |
| `analytics/domain/entity/DataExportRequest.java` | `data_export_request.go` | Port |
| `analytics/domain/entity/ExperimentExposure.java` | `experiment_exposure.go` | Port |
| `analytics/domain/entity/FeatureFlag.java` | `feature_flag.go` | Port |
| `analytics/domain/entity/FraudEvent.java` | `fraud_event.go` | Port |
| `analytics/domain/entity/FraudReviewAction.java` | `fraud_review_action.go` | Port |
| `analytics/domain/entity/RestaurantOrderStat.java` | `restaurant_order_stat.go` | Port |

### Batch 5-B — Support Domain Entities

| Java File | Go Target File | Status |
|-----------|----------------|--------|
| `support/domain/entity/Dispute.java` | `dispute.go` | Port |
| `support/domain/entity/SupportTicket.java` | `support_ticket.go` | Port |

### Batch 5-C — Analytics Domain Repositories (~11 repositories)

| Java Repository | Go Target File | Status |
|-----------------|----------------|--------|
| `analytics/domain/repository/AnalyticsExportTaskRepository.java` | `repository/analytics/analytics_export_task_repository.go` | Port |
| `analytics/domain/repository/ApiKeyRepository.java` | `repository/analytics/api_key_repository.go` | Port |
| `analytics/domain/repository/AuditEventRepository.java` | `repository/analytics/audit_event_repository.go` | Port |
| `analytics/domain/repository/ChurnScoreRepository.java` | `repository/analytics/churn_score_repository.go` | Port |
| `analytics/domain/repository/ConsentRecordRepository.java` | `repository/analytics/consent_record_repository.go` | Port |
| `analytics/domain/repository/DataExportRequestRepository.java` | `repository/analytics/data_export_request_repository.go` | Port |
| `analytics/domain/repository/ExperimentExposureRepository.java` | `repository/analytics/experiment_exposure_repository.go` | Port |
| `analytics/domain/repository/FeatureFlagRepository.java` | `repository/analytics/feature_flag_repository.go` | Port |
| `analytics/domain/repository/FraudEventRepository.java` | `repository/analytics/fraud_event_repository.go` | Port |
| `analytics/domain/repository/FraudReviewActionRepository.java` | `repository/analytics/fraud_review_action_repository.go` | Port |
| `analytics/domain/repository/RestaurantOrderStatRepository.java` | `repository/analytics/restaurant_order_stat_repository.go` | Port |
| `support/domain/repository/DisputeRepository.java` | `repository/support/dispute_repository.go` | Port |
| `support/domain/repository/SupportTicketRepository.java` | `repository/support/support_ticket_repository.go` | Port |

### Batch 5-D — Analytics Domain Services

| Java File | Go Target File | Status |
|-----------|----------------|--------|
| `analytics/domain/service/AdminQueryService.java` | `service/analytics/admin_query_service.go` | Port |
| `analytics/domain/service/AnalyticsExportService.java` | `service/analytics/analytics_export_service.go` | Port |
| `analytics/domain/service/ApiKeyService.java` | `service/analytics/api_key_service.go` | Port |
| `analytics/domain/service/AuditService.java` | `service/analytics/audit_service.go` | Port |
| `analytics/domain/service/ChurnService.java` | `service/analytics/churn_service.go` | Port |
| `analytics/domain/service/ConsentService.java` | `service/analytics/consent_service.go` | Port |
| `analytics/domain/service/DataExportService.java` | `service/analytics/data_export_service.go` | Port |
| `analytics/domain/service/DataRetentionService.java` | `service/analytics/data_retention_service.go` | Port |
| `analytics/domain/service/ExperimentAssignmentService.java` | `service/analytics/experiment_assignment_service.go` | Port |
| `analytics/domain/service/FeatureFlagService.java` | `service/analytics/feature_flag_service.go` | Port |
| `analytics/domain/service/FraudAnalyticsService.java` | `service/analytics/fraud_analytics_service.go` | Port |
| `analytics/domain/service/FraudRiskScoringService.java` | `service/analytics/fraud_risk_scoring_service.go` | Port |
| `analytics/domain/service/TenantMeteringService.java` | `service/analytics/tenant_metering_service.go` | Port |

### Batch 5-E — Support Domain Services

| Java File | Go Target File | Status |
|-----------|----------------|--------|
| `support/domain/service/impl/DisputeResolutionServiceImpl.java` | `service/support/dispute_resolution_service.go` | Port |
| `support/domain/service/impl/SupportTicketServiceImpl.java` | `service/support/support_ticket_service.go` | Port |

### Batch 5-F — Event + Mapper

| Java File | Go Target File | Status |
|-----------|----------------|--------|
| `analytics/domain/event/Audited.java` | `event/analytics/audited.go` | Port |
| `analytics/domain/event/FraudBlockedException.java` | `event/analytics/fraud_blocked_exception.go` | Port |
| `analytics/domain/event/FraudEventTypes.java` | `event/analytics/fraud_event_types.go` | Port |
| `analytics/domain/event/FraudRiskAssessment.java` | `event/analytics/fraud_risk_assessment.go` | Port |
| `analytics/domain/mapper/DeadLetterEventResponseMapper.java` | `mapper/analytics/dead_letter_event_response_mapper.go` | Port |

### Batch 5-G — API Controllers → Fiber Handlers

| Java Controller | Go Handler File | Routes | Status |
|-----------------|-----------------|--------|--------|
| `analytics/api/controller/AdminController.java` | `handler/analytics/admin_handler.go` | `/api/v1/admin/*` | Port |
| `analytics/api/controller/AdminGrowthController.java` | `handler/analytics/admin_growth_handler.go` | `/api/v1/admin/growth/*` | Port |
| `analytics/api/controller/AdminOperationsController.java` | `handler/analytics/admin_operations_handler.go` | `/api/v1/admin/operations/*` | Port |
| `analytics/api/controller/AdminOpsController.java` | `handler/analytics/admin_ops_handler.go` | `/api/v1/admin/ops/*` | Port |
| `analytics/api/controller/AdminPromotionController.java` | `handler/analytics/admin_promotion_handler.go` | `/api/v1/admin/promotion/*` | Port |
| `analytics/api/controller/AdminUserOpsController.java` | `handler/analytics/admin_user_ops_handler.go` | `/api/v1/admin/user-ops/*` | Port |
| `analytics/api/controller/AnalyticsExportController.java` | `handler/analytics/analytics_export_handler.go` | `/api/v1/analytics/export/*` | Port |
| `analytics/api/controller/ChurnAdminController.java` | `handler/analytics/churn_admin_handler.go` | `/api/v1/admin/churn/*` | Port |
| `analytics/api/controller/ComplianceController.java` | `handler/analytics/compliance_handler.go` | `/api/v1/admin/compliance/*` | Port |
| `analytics/api/controller/CustomerComplianceController.java` | `handler/analytics/customer_compliance_handler.go` | `/api/v1/admin/customer-compliance/*` | Port |
| `analytics/api/controller/ExperimentAdminController.java` | `handler/analytics/experiment_admin_handler.go` | `/api/v1/admin/experiments/*` | Port |
| `analytics/api/controller/FeatureFlagController.java` | `handler/analytics/feature_flag_handler.go` | `/api/v1/admin/feature-flags/*` | Port |
| `analytics/api/controller/FraudScoringController.java` | `handler/analytics/fraud_scoring_handler.go` | `/api/v1/admin/fraud-scoring/*` | Port |
| `kafka/dlq/DlqManagementController.java` | `handler/kafka/dlq_management_handler.go` | `/api/v1/dlq/*` | Port |
| `support/api/controller/DisputeController.java` | `handler/support/dispute_handler.go` | `/api/v1/support/disputes/*` | Port |
| `support/api/controller/SupportTicketController.java` | `handler/support/support_ticket_handler.go` | `/api/v1/support/tickets/*` | Port |

### Batch 5-H — Config + Infrastructure Clients + Kafka DLQ + AWS + DB

| Java File | Go Target File | Status |
|-----------|----------------|--------|
| `analytics/config/PlatformConfig.java` | `config/analytics_platform_config.go` | Port |
| `support/infrastructure/client/OrderServiceClient.java` | `infrastructure/client/order_service_client.go` | Port |
| `support/infrastructure/client/WalletCreditClient.java` | `infrastructure/client/wallet_credit_client.go` | Port |
| `support/infrastructure/client/WalletCreditClientImpl.java` | `infrastructure/client/wallet_credit_client_impl.go` | Port |
| `kafka/dlq/DlqConsumerConfig.java` | `infrastructure/kafka/dlq/dlq_consumer_config.go` | Port |
| `kafka/dlq/DlqConsumerService.java` | `infrastructure/kafka/dlq/dlq_consumer_service.go` | Port |
| `kafka/dlq/DlqReprocessService.java` | `infrastructure/kafka/dlq/dlq_reprocess_service.go` | Port |
| `kafka/dlq/KafkaDlqCondition.java` | `infrastructure/kafka/dlq/kafka_dlq_condition.go` | Port |
| `aws/AdminAwsService.java` | `infrastructure/aws/admin_aws_service.go` | Port |
| `db/DeploymentCoordinator.java` | `infrastructure/db/deployment_coordinator.go` | Port |
| `db/MigrationCallbacks.java` | `infrastructure/db/migration_callbacks.go` | Port |

### Batch 5-I — Router + Main

| Java File | Go Target File | Status |
|-----------|----------------|--------|
| `AdminServiceApplication.java` | `cmd/admin/main.go` | Port |
| — | `internal/router/router.go` | Create |

**Exit criteria Phase 5:** Admin build/test green; analytics/support endpoints on Fiber.

---

## Phase 6 — Gateway Service (Fiber v2)

**Java source:** 26 files under `services/gateway/src/main/java/com/bhukkad/gateway/*`  
**Go target:** `services/gateway/`  
**Depends on:** platform-lib security/retry  

### Batch 6-A — Filters + Config

| Java File | Go Target File | Status |
|-----------|----------------|--------|
| `ApiVersioningFilter.java` | `middleware/api_versioning.go` | Port |
| `AuthorizationFilter.java` | `middleware/authorization.go` | Port |
| `EdgeAccountLockoutFilter.java` | `middleware/edge_account_lockout.go` | Port |
| `EdgeApiErrors.java` | `middleware/edge_api_errors.go` | Port |
| `EdgeRateLimitFilter.java` | `middleware/edge_rate_limit.go` | Port |
| `EdgeRequestHedgingFilter.java` | `middleware/edge_request_hedging.go` | Port |
| `EdgeSizeLimitFilter.java` | `middleware/edge_size_limit.go` | Port |
| `RequestValidationFilter.java` | `middleware/request_validation.go` | Port |
| `SecureCookieFilter.java` | `middleware/secure_cookie.go` | Port |
| `TransportHeaderHygieneFilter.java` | `middleware/transport_header_hygiene.go` | Port |
| `UntrustedHeaderSanitizer.java` | `middleware/untrusted_header_sanitizer.go` | Port |
| `UpstreamUnavailableHandler.java` | `middleware/upstream_unavailable.go` | Port |
| `cache/EdgeCacheFilter.java` | `middleware/cache/edge_cache.go` | Port |
| `flags/EdgeFeatureFlags.java` | `middleware/flags/edge_feature_flags.go` | Port |
| `flags/EdgeKillSwitchFilter.java` | `middleware/flags/edge_kill_switch.go` | Port |
| `sse/ConsistentHashSseFilter.java` | `middleware/sse/consistent_hash_sse.go` | Port |

### Batch 6-B — Gateway Config Classes

| Java File | Go Target File | Status |
|-----------|----------------|--------|
| `GatewayApplication.java` | `cmd/gateway/main.go` | Port |
| `GatewayConfig.java` | `config/gateway_config.go` | Port |
| `GatewayAuthorizationConfig.java` | `config/gateway_authorization_config.go` | Port |
| `GatewayCorsConfig.java` | `config/gateway_cors_config.go` | Port |
| `GatewayMtlsConfig.java` | `config/gateway_mtls_config.go` | Port |
| `GatewayRedisClientConfig.java` | `config/gateway_redis_client_config.go` | Port |
| `GatewayRedisPoolProperties.java` | `config/gateway_redis_pool_properties.go` | Port |
| `GatewaySecurityHeadersConfig.java` | `config/gateway_security_headers_config.go` | Port |
| `GatewayValidationProperties.java` | `config/gateway_validation_properties.go` | Port |

### Batch 6-C — Controllers

| Java File | Go Target File | Status |
|-----------|----------------|--------|
| `FallbackController.java` | `handler/fallback_handler.go` | Port |

### Batch 6-D — Router + Main

| Java File | Go Target File | Status |
|-----------|----------------|--------|
| — | `internal/router/router.go` | Create (Fiber route registration + proxy) |

**Exit criteria Phase 6:** Gateway build/test green; `/health` + `/api/v1/{service}/*` proxying on Fiber.

---

## Phase 7 — Codebase Consolidation (Pre/Post Migration)

| Action | Detail | Status |
|--------|--------|--------|
| Consolidate platform-lib | Delete root-level `platform-go/`, keep `services/platform-lib/` as `com.bhukkad/platform-lib` | Do after Phase 0 green |
| Consolidate service modules | Delete root-level `*-go/` directories, keep `services/*/` as `com.bhukkad/*` | Do after all phases green |
| Framework unification | Rewrite all Gin-based handlers (`admin-go`, `catalog-go`, `engagement-go`, `gateway-go`, `identity-go`) to Fiber v2 | Part of each service phase |
| Add go.work | Create `go.work` at repo root for multi-module builds | After consolidation |
| Add go.work | Create `go.work` at repo root for multi-module builds | After consolidation |

---

## Phase 8 — Validation & Reporting

| Task | Detail | Status |
|------|--------|--------|
| `go build -buildvcs=false ./...` | All service modules + platform-lib | Do after each phase |
| `go test -buildvcs=false ./...` | All service modules + platform-lib | Do after each phase |
| `go vet ./...` | All service modules + platform-lib | Do after each phase |
| Coverage matrix | Java→Go port coverage matrix (file-by-file) by phase/batch | Do after Phase 7 |
| Document gaps | External-dep packages (aws-sdk-go-v2, go-redis, otel, kafka-go, elastic, grpc) | Do after Phase 7 |
| Integration tests | Infrastructure-dependent integration tests (Testcontainers) | Do after Phase 6 |
| Contract tests | Pact tests with all consumers | Do after Phase 6 |
| Load testing | k6 at 2x expected peak (10k RPS target) | Do after Phase 6 |
| Observability | Metrics, traces, logs, alerts wired | Do after Phase 6 |
| Cutover notes | Per-service strangler fig traffic split via Gateway | Do after Phase 6 |
| Java decommission | Parallel run (2 weeks), data consistency, DNS cutover, shutdown | After Phase 8 validation |

---

## Dependency Order (Phases Must Be Sequential)

```
Phase 0: platform-lib (foundation, all services depend on it)
    ↓
Phase 1: identity (authN/authZ needed by all services)
    ↓
Phase 2: catalog (read-heavy, needed by commerce)
    ↓
Phase 3: commerce (core business, orders/payments/delivery)
    ↓
Phase 4: engagement (social/chat/notifications, depends on commerce/catalog)
    ↓
Phase 5: admin (analytics/support/ops, depends on commerce)
    ↓
Phase 6: gateway (edge routing, depends on all services)
    ↓
Phase 7: consolidation (deduplicate codebases, unify framework)
    ↓
Phase 8: validation & cutover
```

---

## Per-Service File Count Summary

| Service | Java Files | Go Target Files (Est.) | Batches |
|---------|------------|----------------------|---------|
| platform-lib | 330 | ~160 | 0-A through 0-F |
| identity | 117 | ~75 | 1-A through 1-H |
| catalog | 138 | ~85 | 2-A through 2-J |
| commerce | 266 | ~145 | 3-A through 3-L |
| engagement | 220 | ~120 | 4-A through 4-R |
| admin | 97 | ~60 | 5-A through 5-I |
| gateway | 26 | ~35 | 6-A through 6-D |
| **Total** | **1,194** | **~680** | **8 phases** |

---

## Framework Mapping Cheat Sheet

| Java Construct | Go Fiber Equivalent | Target Location |
|---------------|---------------------|-----------------|
| `@RestController` class | Fiber handler struct + methods | `internal/handler/*.go` |
| `@Service` / `@Component` | Go service struct + constructor | `internal/service/*.go` |
| `@Repository` / JPA | pgx/sql.DB repository | `internal/repository/*.go` |
| Entity (`@Entity`) | Go struct + DB tags | `internal/entity/*.go` |
| `@ControllerAdvice` | Fiber error middleware | `internal/middleware/error.go` |
| Spring Security Filter | Fiber middleware (JWT, authz) | `internal/middleware/jwt.go`, `authz.go` |
| `application.yml` | env vars + `platform-lib/config` GetEnv | `internal/config/*.go` |
| `@KafkaListener` | Sarama consumer loop | `internal/infrastructure/kafka/` |
| `RestTemplate` / WebClient | `platform-lib/web/client` HTTPClient | `platform-lib/web/client/` |
| ShedLock | Redis-based lock | `platform-lib/ratelimit/` |
| Flyway migrations | Retained SQL (not ported) | `migrations/` |

---

## Notes

- Java sources remain in place during migration (strangler fig pattern).
- `package-info.java` and build-only markers are skipped (no Go equivalent).
- Use clean heredoc rewrites for generated Go files; `rm -f` then `cat > file <<'EOF'` to avoid duplicate declarations.
- All Go modules use `go 1.26.0` and Fiber v2.
- Shared library imported via `replace com.bhukkad/platform-lib => ../platform-lib` in each service `go.mod`.

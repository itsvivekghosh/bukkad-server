# Java to Go Fiber Migration Plan
## Bhukkad Platform - Complete Service Migration

**Document Version**: 1.0
**Date**: 2026-11-21
**Status**: Draft for Review

---

## Executive Summary

This document outlines the comprehensive migration plan for migrating the entire Bhukkad platform from Java Spring Boot to Go Fiber. The platform consists of **7 microservices** with **1,194 Java files** (~97,000 lines) in main source code.

### Current State
- **Commerce Service**: Partially migrated (13% complete) - Core domain, repositories, services, controllers, saga, outbox, observability
- **Catalog Service**: Not started (138 files, 10K lines)
- **Engagement Service**: Not started (220 files, 19K lines)
- **Identity Service**: Not started (117 files, 7K lines)
- **Admin Service**: Not started (97 files, 7K lines)
- **Gateway Service**: Not started (26 files, 3.4K lines)
- **Platform-lib**: Not started (330 files, 30K lines) - Shared library

### Target Architecture
```
┌─────────────────────────────────────────────────────────────────┐
│                      Go Fiber Services                          │
├──────────┬──────────┬──────────┬──────────┬──────────┬─────────┤
│ Commerce │ Catalog  │Engagement│ Identity │  Admin   │ Gateway │
├──────────┼──────────┼──────────┼──────────┼──────────┼─────────┤
│  8080    │  8081    │  8082    │  8083    │  8084    │  8085   │
└──────────┴──────────┴──────────┴──────────┴──────────┴─────────┘
         │
         ▼
┌─────────────────────────────────────────────────────────────────┐
│              Shared Go Platform Library (platform-go)           │
│  Config │ Database │ Redis │ Kafka │ Auth │ Metrics │ Logging  │
└─────────────────────────────────────────────────────────────────┘
```

---

## Migration Principles

### 1. Strangler Fig Pattern
- Run Java and Go services in parallel
- Route traffic incrementally via API Gateway
- Decommission Java services after validation

### 2. Domain-Driven Migration Order
```
Phase 1: Foundation (Platform-lib, Config, Infrastructure)
Phase 2: Identity (Auth, Users, Roles - needed by all)
Phase 3: Catalog (Products, Categories - needed by Commerce)
Phase 4: Commerce (Orders, Payments, Delivery - Core Business)
Phase 5: Engagement (Social, Reviews, Notifications)
Phase 6: Admin (Management, Analytics, Reports)
Phase 7: Gateway (API Gateway, Rate Limiting, Routing)
```

### 3. Per-Service Migration Pattern
```
For each service:
1. Domain Models & Entities (JPA → Go structs + GORM/pgx)
2. Repositories (Spring Data JPA → pgx + custom queries)
3. Domain Services (Business Logic - pure Go)
4. Application Services (Use Cases, Orchestration)
5. Controllers (REST → Fiber handlers)
6. Event Publishing (Kafka → segmentio/kafka-go)
7. Consumers (Kafka Listeners → Consumer groups)
8. Saga/Choreography (Saga Orchestrator)
9. Tests (Unit + Integration + Contract)
10. Observability (Metrics, Tracing, Logging)
```

---

## Phase 1: Foundation Services (Weeks 1-6)

### 1.1 Platform-Go Shared Library (Weeks 1-2)
**Target**: `platform-go/` (new module)

| Java Component | Go Implementation | Files | Priority |
|----------------|-------------------|-------|----------|
| `platform-lib/config` | `config/` (Viper + env) | 15 | P0 |
| `platform-lib/database` | `database/` (pgx pool + migrations) | 8 | P0 |
| `platform-lib/redis` | `redis/` (go-redis v9) | 6 | P0 |
| `platform-lib/kafka` | `kafka/` (segmentio/kafka-go) | 10 | P0 |
| `platform-lib/auth` | `auth/` (JWT, OAuth2, RBAC) | 12 | P0 |
| `platform-lib/metrics` | `observability/metrics` (Prometheus) | 8 | P0 |
| `platform-lib/tracing` | `observability/tracing` (OpenTelemetry) | 8 | P0 |
| `platform-lib/logging` | `observability/logging` (zerolog) | 6 | P0 |
| `platform-lib/errors` | `errors/` (custom error types) | 5 | P0 |
| `platform-lib/utils` | `utils/` (helpers, validators) | 15 | P1 |
| `platform-lib/test` | `test/` (mocks, fixtures, testcontainers) | 10 | P1 |

**Deliverable**: Published Go module `github.com/bhukkad/platform-go/v2`

---

### 1.2 Infrastructure Setup (Weeks 3-4)

| Component | Description | Effort |
|-----------|-------------|--------|
| **Go Module Structure** | Multi-module workspace with `go.work` | 2 days |
| **CI/CD Pipeline** | GitHub Actions: build, test, docker, deploy | 5 days |
| **Development Environment** | DevContainer, docker-compose (Postgres, Redis, Kafka) | 3 days |
| **Database Migration Tool** | golang-migrate with versioned SQL | 3 days |
| **API Gateway Config** | Kong/Traefik routes for gradual migration | 5 days |
| **Service Mesh** | gRPC/REST contracts, service discovery | 5 days |

---

### 1.3 Migration Tooling (Weeks 5-6)

| Tool | Purpose | Effort |
|------|---------|--------|
| **JPA → Go Generator** | Parse JPA entities → Go structs + GORM tags | 5 days |
| **Spring → Fiber Mapper** | Controller mapping, DTO conversion | 5 days |
| **Test Converter** | JUnit → testify + testcontainers | 5 days |
| **OpenAPI Sync** | Keep Java/Go contracts in sync | 3 days |

---

## Phase 2: Identity Service (Weeks 7-12)

**Java Files**: 117 | **Lines**: 7,039 | **Go Target**: `identity-go/`

### 2.1 Domain Models (Week 7)
| Java Package | Files | Go Files | Key Entities |
|--------------|-------|----------|--------------|
| `domain.user` | 12 | `user.go` | User, Profile, Preferences |
| `domain.role` | 8 | `role.go` | Role, Permission, Scope |
| `domain.session` | 6 | `session.go` | Session, Token, RefreshToken |
| `domain.oauth2` | 15 | `oauth2.go` | Client, AuthorizationCode, AccessToken |

### 2.2 Repositories (Week 8)
| Java Repository | Go Implementation |
|-----------------|-------------------|
| `UserRepository` | `UserRepository` (pgx) |
| `RoleRepository` | `RoleRepository` |
| `SessionRepository` | `SessionRepository` (Redis + PG) |
| `OAuth2ClientRepository` | `ClientRepository` |

### 2.3 Domain Services (Weeks 9-10)
| Java Service | Go Service | Key Logic |
|--------------|------------|-----------|
| `UserService` | `UserService` | CRUD, profile, verification |
| `AuthService` | `AuthService` | Login, register, MFA, password reset |
| `TokenService` | `TokenService` | JWT issue/validate, refresh, revoke |
| `OAuth2Service` | `OAuth2Service` | Auth code, implicit, client credentials flows |
| `PermissionService` | `PermissionService` | RBAC, scope validation |

### 2.4 Controllers (Week 11)
| Java Controller | Go Handler | Endpoints |
|-----------------|------------|-----------|
| `AuthController` | `AuthHandler` | `/auth/*` (login, register, refresh) |
| `UserController` | `UserHandler` | `/users/*` (CRUD, profile) |
| `RoleController` | `RoleHandler` | `/roles/*` (CRUD, assignments) |
| `OAuth2Controller` | `OAuth2Handler` | `/oauth2/*` (authorize, token) |

### 2.5 Integration & Tests (Week 12)
- Kafka events: `user.created`, `user.updated`, `role.assigned`
- Consumers for: session cleanup, audit logging
- Unit tests: 80% coverage
- Integration tests: Testcontainers (Postgres, Redis)
- Contract tests: Pact with API Gateway

---

## Phase 3: Catalog Service (Weeks 13-20)

**Java Files**: 138 | **Lines**: 10,114 | **Go Target**: `catalog-go/`

### 3.1 Domain Models (Week 13)
| Entity | Java Files | Go File | Key Fields |
|--------|------------|---------|------------|
| Restaurant | 15 | `restaurant.go` | ID, name, address, geo, hours, rating |
| Menu/Category | 12 | `menu.go` | Hierarchical categories, items |
| MenuItem | 18 | `item.go` | Variants, customizations, pricing, stock |
| Inventory | 8 | `inventory.go` | Stock levels, reservations, alerts |
| Cuisine/Tag | 6 | `taxonomy.go` | Searchable attributes |

### 3.2 Repositories (Week 14)
- PostGIS for geo-queries (restaurant search by distance)
- Full-text search (menu items)
- Redis caching for menu/restaurant lookups

### 3.3 Services (Weeks 15-17)
| Service | Key Logic |
|---------|-----------|
| `RestaurantService` | CRUD, onboarding, status, hours, geo-search |
| `MenuService` | Hierarchical categories, item management, variants |
| `InventoryService` | Stock tracking, reservations, low-stock alerts |
| `SearchService` | Full-text, filters, facets, autocomplete |
| `PricingService` | Dynamic pricing, discounts, tax calculation |

### 3.4 Controllers (Week 18)
| Controller | Endpoints |
|------------|-----------|
| `RestaurantController` | `/restaurants/*`, `/restaurants/nearby` |
| `MenuController` | `/menus/*`, `/categories/*` |
| `ItemController` | `/items/*`, `/items/search` |
| `InventoryController` | `/inventory/*`, `/stock/check` |

### 3.5 Events & Integration (Week 19)
- Events: `restaurant.created`, `menu.updated`, `item.stock.changed`
- Consumers: Commerce service (menu sync), Engagement (reviews)

### 3.6 Tests (Week 20)
- Geo-query tests with PostGIS
- Search relevance tests
- Inventory concurrency tests

---

## Phase 4: Commerce Service - Complete Migration (Weeks 21-36)

**Current**: 13% complete | **Target**: 100% production-ready

### 4.1 Missing External Integrations (Weeks 21-24)
| Integration | Java Client | Go Implementation | Effort |
|-------------|-------------|-------------------|--------|
| **Restaurant Client** | `RestaurantClient` (Feign) | `RestaurantClient` (REST + gRPC) | 5 days |
| **Catalog Client** | `MenuItemClient` | `CatalogClient` (gRPC preferred) | 5 days |
| **Payment Gateway - Razorpay** | `RazorpayClient` | `RazorpayClient` (official SDK) | 5 days |
| **Payment Gateway - Stripe** | `StripeClient` | `StripeClient` (official SDK) | 5 days |
| **Payment Gateway - COD** | Internal | `CODService` | 3 days |
| **Identity Client** | `UserClient` | `IdentityClient` (gRPC) | 3 days |
| **Notification Client** | `NotificationClient` | `NotificationClient` (Kafka async) | 3 days |
| **Support/Ticket Client** | `SupportTicketClient` | `SupportClient` | 3 days |

### 4.2 Advanced Order Features (Weeks 25-28)
| Feature | Java Implementation | Go Implementation | Effort |
|---------|---------------------|-------------------|--------|
| **Order Invoice** | PDF (iText), GST calc, email | `InvoiceService` (go-fpdf, GST lib) | 10 days |
| **Order Assist** | Support workflows, agent assignment | `AssistService` (state machine) | 10 days |
| **Order Growth** | Promotions, upsells, cross-sell | `GrowthService` (rule engine) | 10 days |
| **Scheduled Orders** | Quartz scheduler, recovery | `SchedulerService` (cron + recovery) | 8 days |
| **Social/Group Orders** | Invites, splits, tracking | Enhanced `GroupOrderService` | 8 days |
| **Gift Orders** | Purchase, send, redeem flow | Enhanced `GiftCardService` | 5 days |

### 4.3 Payment Gateway Integrations (Weeks 29-31)
| Gateway | Features | Effort |
|---------|----------|--------|
| **Razorpay** | Orders, payments, refunds, webhooks, subscriptions | 10 days |
| **Stripe** | Payment intents, refunds, webhooks, Connect | 10 days |
| **UPI/NetBanking** | Aggregator integration | 8 days |
| **Wallet** | Enhanced (loyalty, cashback, expiry) | 5 days |

### 4.4 Smart Dispatch & Real-time (Weeks 32-34)
| Feature | Java | Go | Effort |
|---------|------|-----|--------|
| **VRP Solver** | OR-Tools | `batch.VRPSolver` (OR-Tools Go) | 10 days |
| **Real-time Tracking** | WebSocket (STOMP) | `tracking.WebSocketHub` (gorilla/ws) | 8 days |
| **Live ETA** | WebSocket push | `eta.WebSocketBroadcaster` | 5 days |
| **Agent App APIs** | Dedicated endpoints | `agent.Handler` (auth, tasks, navigation) | 8 days |

### 4.5 Security & Compliance (Week 35)
| Feature | Implementation | Effort |
|---------|----------------|--------|
| **OAuth2 Resource Server** | JWT validation, scopes | 3 days |
| **Restaurant Ownership** | Resource-based auth | 3 days |
| **PCI DSS Compliance** | Tokenization, encryption | 5 days |
| **Audit Logging** | Immutable event store | 5 days |

### 4.6 Testing & Hardening (Week 36)
- Chaos testing (Litmus/Gremlin)
- Load testing (k6 - 10k RPS target)
- Contract testing (Pact - all consumers)
- Integration tests (full flow: order → payment → delivery)
- Documentation (OpenAPI, architecture diagrams)

---

## Phase 5: Engagement Service (Weeks 37-46)

**Java Files**: 220 | **Lines**: 18,951 | **Go Target**: `engagement-go/`

### 5.1 Domain Models (Week 37)
| Domain | Entities |
|--------|----------|
| **Reviews** | Review, Rating, Photo, Response |
| **Social** | Post, Comment, Like, Share, Follow |
| **Notifications** | Notification, Template, Channel, Preference |
| **Gamification** | Badge, Achievement, Leaderboard, Points |
| **Referrals** | Referral, Code, Reward, Tracking |

### 5.2 Services (Weeks 38-41)
| Service | Key Logic |
|---------|-----------|
| `ReviewService` | CRUD, moderation, sentiment, photos |
| `SocialService` | Feed, timeline, interactions, trending |
| `NotificationService` | Multi-channel (push, email, SMS, in-app), templates |
| `GamificationService` | Rules engine, badge awards, leaderboards |
| `ReferralService` | Code generation, attribution, rewards |

### 5.3 Real-time & Feeds (Weeks 42-43)
- WebSocket for live feed updates
- Fan-out pattern for notifications
- Redis Streams for activity feed

### 5.4 Controllers & Events (Week 44)
- REST + WebSocket endpoints
- Kafka events for cross-service integration

### 5.5 Tests (Weeks 45-46)

---

## Phase 6: Admin Service (Weeks 47-52)

**Java Files**: 97 | **Lines**: 7,352 | **Go Target**: `admin-go/`

### 6.1 Domain (Week 47)
- Dashboard metrics, analytics
- User management, impersonation
- Restaurant moderation, verification
- Financial reports, settlements
- System configuration, feature flags

### 6.2 Services (Weeks 48-50)
- `AnalyticsService` (ClickHouse/Postgres aggregations)
- `ReportService` (PDF/Excel exports)
- `ModerationService` (Content, restaurant, user)
- `ConfigService` (Dynamic feature flags)

### 6.2 Controllers & UI API (Week 51)
- Admin dashboard REST API
- Export endpoints
- Bulk operations

### 6.3 Tests (Week 52)

---

## Phase 7: Gateway Service (Weeks 53-56)

**Java Files**: 26 | **Lines**: 3,437 | **Go Target**: `gateway-go/`

### 7.1 Core Gateway (Week 53)
- Route management (dynamic, config-driven)
- Rate limiting (per-user, per-IP, per-service)
- Authentication proxy (JWT validation, token exchange)
- Request/Response transformation

### 7.2 Advanced Features (Weeks 54-55)
- Circuit breaker (gobreaker)
- Retry with exponential backoff
- Request shadowing/mirroring
- Canary routing
- GraphQL federation (if needed)

### 7.3 Observability & Ops (Week 56)
- Access logs (structured)
- Latency percentiles
- Error rate alerting
- Admin API for route management

---

## Phase 8: Platform Hardening & Cutover (Weeks 57-64)

### 8.1 Cross-Service Integration Testing (Weeks 57-58)
- End-to-end flows: User → Catalog → Commerce → Engagement
- Saga choreography validation
- Eventual consistency verification
- Data migration scripts (Java → Go)

### 8.2 Performance & Load Testing (Weeks 59-60)
| Test | Target |
|------|--------|
| **API Latency** | p99 < 200ms |
| **Throughput** | 10,000 RPS |
| **Error Rate** | < 0.1% |
| **Cold Start** | < 500ms |
| **Memory** | < 512MB per service |

### 8.3 Canary Deployment (Weeks 61-62)
- 5% → 25% → 50% → 100% traffic shift
- Automated rollback on error rate spike
- Feature flag controlled migration

### 8.4 Java Decommission (Weeks 63-64)
- Parallel run validation (2 weeks)
- Data consistency checks
- DNS cutover
- Java service shutdown
- Documentation handover

---

## Resource Allocation

### Team Structure (Recommended: 8-10 Engineers)

| Role | Count | Focus |
|------|-------|-------|
| **Platform Engineer** | 2 | Platform-lib, infra, CI/CD, shared tooling |
| **Backend Engineer (Core)** | 3 | Identity, Catalog, Commerce |
| **Backend Engineer (Engagement)** | 2 | Engagement, Admin |
| **Backend Engineer (Gateway/Infra)** | 1 | Gateway, Observability, Deployment |
| **QA/Automation** | 1 | Test frameworks, contract tests, load tests |
| **DevOps/SRE** | 1 | Kubernetes, monitoring, incidents |

### Parallel Workstreams
```
Weeks 1-6:   Platform-lib + Infra (2 eng) ──┐
                                          ├──→ Foundation for all
Weeks 7-12:  Identity (2 eng) ─────────────┤
Weeks 13-20: Catalog (2 eng) ──────────────┤
Weeks 21-36: Commerce Complete (4 eng) ────┤
Weeks 37-46: Engagement (2 eng) ───────────┤
Weeks 47-52: Admin (1 eng) ────────────────┤
Weeks 53-56: Gateway (1 eng) ──────────────┤
Weeks 57-64: Integration + Cutover (All) ──┘
```

---

## Risk Mitigation

| Risk | Probability | Impact | Mitigation |
|------|-------------|--------|------------|
| **Java/Go parity gaps** | High | High | Comprehensive contract testing, parallel run |
| **Performance regression** | Medium | High | Continuous load testing, benchmark baselines |
| **Data migration issues** | Medium | High | Dual-write period, reconciliation jobs |
| **Team velocity variance** | Medium | Medium | Buffer weeks, cross-training |
| **Third-party SDK gaps** | Low | Medium | Early evaluation, fallback to REST |
| **OR-Tools CGO issues** | Medium | Medium | Pre-built binaries, alternative (jsprit) |

---

## Success Criteria

### Per Service
- [ ] All Java endpoints migrated with equivalent functionality
- [ ] 80%+ unit test coverage, 60%+ integration coverage
- [ ] Contract tests passing with all consumers
- [ ] Load test passing at 2x expected peak
- [ ] Observability: metrics, traces, logs, alerts
- [ ] Documentation: OpenAPI, architecture, runbooks

### Platform
- [ ] Zero-downtime cutover
- [ ] < 0.1% error rate during migration
- [ ] Latency p99 < 200ms (vs Java baseline)
- [ ] Cost reduction > 30% (container density)
- [ ] Team velocity improvement > 20% (build times, deploy)

---

## Timeline Summary

| Phase | Service | Weeks | Cumulative |
|-------|---------|-------|------------|
| 1 | Foundation (Platform-lib, Infra) | 6 | 6 |
| 2 | Identity | 6 | 12 |
| 3 | Catalog | 8 | 20 |
| 4 | Commerce Complete | 16 | 36 |
| 5 | Engagement | 10 | 46 |
| 6 | Admin | 6 | 52 |
| 7 | Gateway | 4 | 56 |
| 8 | Integration, Testing, Cutover | 8 | 64 |

**Total Estimated Duration: 64 weeks (~15 months)**

---

## Appendix: File Mapping Reference

### Commerce Service - Detailed Java to Go Mapping

| Java Package | Files | Go Package | Status |
|--------------|-------|------------|--------|
| `order.api.controller` | 24 | `controller/order` | ✅ 80% |
| `order.api.dto` | 35 | `dto/order` | ✅ 90% |
| `order.domain.repository` | 15 | `repository/order` | ✅ 95% |
| `order.domain.service.impl` | 18 | `service/order` | ✅ 70% |
| `order.domain.model` | 25 | `domain/order` | ✅ 90% |
| `order.infrastructure.client` | 8 | `client/` | ❌ 0% |
| `order.config` | 5 | `config/` | ✅ 50% |
| `payment.*` | 61 | `payment/` | ✅ 60% |
| `delivery.*` | 68 | `delivery/` | ✅ 60% |

---

*Document maintained by: Platform Engineering Team*
*Next Review: Sprint Planning*
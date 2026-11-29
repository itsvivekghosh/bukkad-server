# BHUKKAD BACKEND - 100% BUSINESS LOGIC MIGRATION MASTER PLAN

**Version:** 1.0  
**Date:** 2026-11-28  
**Current Parity:** 414 total gaps across 6 services  
**Target:** 0 gaps (100% business logic coverage)

---

## EXECUTIVE SUMMARY

| Service | Java Endpoints | Go Endpoints | Gaps | Coverage |
|---------|----------------|--------------|------|----------|
| **Identity** | 67 | 80 | 52 | 60.6% |
| **Catalog** | 105 | 85 | 87 | 49.4% |
| **Commerce** | 161 | 27 | 153 | 14.9% |
| **Engagement** | 73 | 45 | 63 | 38.4% |
| **Admin** | 75 | 45 | 58 | 37.5% |
| **Gateway** | 1 | 8 | 1 | - |
| **TOTAL** | **482** | **290** | **414** | **40.9%** |

> **Note:** Go endpoint count exceeds Java in Identity due to additional admin/utility endpoints not in original Java spec.

---

## PHASE 1: COMMERCE SERVICE (HIGHEST PRIORITY - 153 GAPS)

**Priority:** CRITICAL | **Effort:** 8-10 weeks | **Team:** 3-4 engineers

### 1.1 Order Management (48 endpoints)
| Java Controller | Endpoints | Go Status | Action |
|-----------------|-----------|-----------|--------|
| `OrderController` | 12 | 3/12 | Implement remaining 9 |
| `CustomerOrderController` | 8 | 0/8 | Full implementation |
| `LegacyOrderCompatController` | 6 | 0/6 | Full implementation |
| `OrderGrowthController` | 5 | 0/5 | Full implementation |
| `OrderAdjunctController` | 4 | 0/4 | Full implementation |
| `OrderAssistController` | 4 | 0/4 | Full implementation |
| `OrderOpsController` | 6 | 0/6 | Full implementation |
| `OrderStreamController` (SSE) | 3 | 0/3 | SSE implementation |

**Missing Order Endpoints:**
```
GET    /api/v1/orders/cursor              # Paginated cursor-based listing
GET    /api/v1/orders/:id/details         # Full order details with items
POST   /api/v1/orders/:id/cancel          # ✅ DONE
POST   /api/v1/orders/:id/reorder         # Reorder from history
GET    /api/v1/orders/:id/timeline        # Order timeline events
GET    /api/v1/orders/customer/:id        # Customer's orders (dup fixed)
POST   /api/v1/orders/from-cart           # Create from cart
POST   /api/v1/orders/guest               # Guest checkout
GET    /api/v1/orders/:id/invoice         # Invoice PDF generation
POST   /api/v1/orders/:id/dispute         # File dispute
```

### 1.2 Payment & Wallet (32 endpoints)
| Java Controller | Endpoints | Go Status |
|-----------------|-----------|-----------|
| `PaymentController` | 12 | 2/12 |
| `WalletController` | 8 | 0/8 |
| `PaymentInternalController` | 6 | 0/6 |
| `PaymentOperationsController` | 4 | 0/4 |
| `PaymentWebhookController` | 4 | 0/4 |
| `DeliveryPaymentController` | 2 | 0/2 |

**Missing Payment Endpoints:**
```
GET    /api/v1/payments/:id               # Payment details
POST   /api/v1/payments/:id/refund        # Initiate refund
GET    /api/v1/wallet/balance             # Wallet balance
POST   /api/v1/wallet/topup               # Wallet top-up
POST   /api/v1/wallet/withdraw            # Withdraw to bank
GET    /api/v1/wallet/transactions        # Transaction history
POST   /api/v1/payments/webhook           # Payment gateway webhook
GET    /api/v1/payments/:id/receipt       # Payment receipt
```

### 1.3 Delivery & Logistics (28 endpoints)
| Java Controller | Endpoints | Go Status |
|-----------------|-----------|-----------|
| `DeliveryController` | 10 | 0/10 |
| `AdminZoneController` | 4 | 0/4 |
| `CityInternalController` | 3 | 0/3 |
| `RiderSelfController` | 6 | 0/6 |
| `RiderWalletController` | 4 | 0/4 |
| `ServiceabilityController` | 4 | 0/4 |

### 1.4 Cart & Subscriptions (25 endpoints)
| Java Controller | Endpoints | Go Status |
|-----------------|-----------|-----------|
| `CartController` | 8 | 0/8 |
| `CouponController` | 6 | 1/6 |
| `GiftCardController` | 5 | 0/5 |
| `GroupOrderController` | 6 | 0/6 |

### 1.5 Subscription Management (20 endpoints)
| Java Controller | Endpoints | Go Status |
|-----------------|-----------|-----------|
| `SubscriptionController` | 10 | 0/10 |
| `SubscriptionHandler` | 10 | 0/10 |

**Missing Subscription Endpoints:**
```
POST   /api/v1/subscriptions                # Create subscription
GET    /api/v1/subscriptions/:id            # Get subscription
PUT    /api/v1/subscriptions/:id            # Update subscription
POST   /api/v1/subscriptions/:id/pause      # Pause subscription
POST   /api/v1/subscriptions/:id/resume     # Resume subscription
POST   /api/v1/subscriptions/:id/cancel     # Cancel subscription
GET    /api/v1/subscriptions/:id/history    # Billing history
POST   /api/v1/subscriptions/:id/change-plan # Change plan
```

### 1.6 Dunning & Settlement (15 endpoints)
| Java Controller | Endpoints | Go Status |
|-----------------|-----------|-----------|
| `DunningController` | 6 | 0/6 |
| `SettlementController` | 5 | 0/5 |
| `SettlementRunController` | 4 | 0/4 |

---

## PHASE 2: CATALOG SERVICE (87 GAPS)

**Priority:** HIGH | **Effort:** 5-6 weeks | **Team:** 2-3 engineers

### 2.1 Restaurant & Menu Core (35 endpoints)
| Java Controller | Endpoints | Go Status |
|-----------------|-----------|-----------|
| `RestaurantController` | 12 | 6/12 |
| `MenuItemController` | 10 | 5/10 |
| `MenuCategoryController` | 8 | 6/8 |
| `CuisineController` | 5 | 5/5 |

**Missing Restaurant/Menu Endpoints:**
```
GET    /api/v1/restaurants/:id/menu           # Full menu with categories
GET    /api/v1/restaurants/:id/hours          # Operating hours
PUT    /api/v1/restaurants/:id/hours          # Update hours
GET    /api/v1/restaurants/:id/availability   # Real-time availability
GET    /api/v1/restaurants/:id/stats          # Restaurant statistics
POST   /api/v1/restaurants/:id/activate       # Activate restaurant
POST   /api/v1/restaurants/:id/deactivate     # Deactivate restaurant
GET    /api/v1/menu-items/:id/variants        # Item variants
POST   /api/v1/menu-items/:id/images          # Upload images
DELETE /api/v1/menu-items/:id/images/:imgId   # Delete image
```

### 2.2 Search & Discovery (20 endpoints)
| Java Controller | Endpoints | Go Status |
|-----------------|-----------|-----------|
| `SearchController` | 8 | 4/8 |
| `AutocompleteController` | 6 | 1/6 |
| `RecommendationController` | 12 | 4/12 |

**Missing Search/Reco Endpoints:**
```
GET    /api/v1/search/autocomplete          # ✅ Partial
GET    /api/v1/search/suggestions           # Search suggestions
GET    /api/v1/search/popular               # Popular searches
GET    /api/v1/search/trending              # ✅ Partial
GET    /api/v1/recommendations/surprise-me  # ✅ DONE
GET    /api/v1/recommendations/collaborative # ✅ DONE
GET    /api/v1/recommendations/time-aware   # ✅ DONE
GET    /api/v1/recommendations/feed-rank    # ✅ DONE
GET    /api/v1/recommendations/for-you      # ✅ Partial
GET    /api/v1/recommendations/trending     # ✅ Partial
GET    /api/v1/recommendations/nearby       # Geo-aware recommendations
```

### 2.3 Reviews & Ratings (12 endpoints)
| Java Controller | Endpoints | Go Status |
|-----------------|-----------|-----------|
| `ReviewController` | 8 | 3/8 |
| `MenuItemRatingController` | 4 | 0/4 |

### 2.4 Promotions & Dynamic Pricing (18 endpoints)
| Java Controller | Endpoints | Go Status |
|-----------------|-----------|-----------|
| `PromotionCampaignController` | 8 | 4/8 |
| `PromotionEvaluateController` | 4 | 0/4 |
| `DynamicPricingController` | 4 | 1/4 |
| `PromoBannerAdminController` | 2 | 2/2 |

### 2.5 Inventory & Stock (15 endpoints)
| Java Controller | Endpoints | Go Status |
|-----------------|-----------|-----------|
| `InventoryAlertController` | 6 | 4/6 |
| `InventoryStockReservationController` | 5 | 0/5 |
| `MenuItemInventoryController` | 4 | 0/4 |

### 2.6 Menu Versioning & Ops (12 endpoints)
| Java Controller | Endpoints | Go Status |
|-----------------|-----------|-----------|
| `MenuVersionController` | 6 | 4/6 |
| `MenuOpsController` | 6 | 2/6 |

### 2.7 Public Browse & Feed (18 endpoints)
| Java Controller | Endpoints | Go Status |
|-----------------|-----------|-----------|
| `PublicBrowseController` | 14 | 5/14 |
| `FeedController` | 4 | 1/4 |

---

## PHASE 3: ADMIN SERVICE (58 GAPS)

**Priority:** HIGH | **Effort:** 4-5 weeks | **Team:** 2 engineers

### 3.1 Analytics & Exports (18 endpoints)
| Java Controller | Endpoints | Go Status |
|-----------------|-----------|-----------|
| `AnalyticsExportController` | 4 | 4/4 ✅ |
| `AdminOperationsController` | 8 | 2/8 |
| `AdminQueryController` | 6 | 2/6 |

**Missing Admin Analytics:**
```
GET    /api/v1/admin/operations-dashboard   # Operations dashboard
GET    /api/v1/admin/dashboard              # Main admin dashboard
GET    /api/v1/admin/analytics              # Analytics overview
GET    /api/v1/admin/revenue                # Revenue analytics
GET    /api/v1/admin/fraud/dashboard        # Fraud dashboard
GET    /api/v1/admin/fraud-events           # Fraud events
GET    /api/v1/admin/fraud/review-queue     # Fraud review queue
POST   /api/v1/admin/fraud/review-queue/:id/action # Fraud action
```

### 3.2 Growth & Promotions (12 endpoints)
| Java Controller | Endpoints | Go Status |
|-----------------|-----------|-----------|
| `AdminGrowthController` | 4 | 3/4 ✅ |
| `AdminPromotionController` | 8 | 0/8 |

### 3.3 User & City Management (14 endpoints)
| Java Controller | Endpoints | Go Status |
|-----------------|-----------|-----------|
| `AdminUserOpsController` | 8 | 0/8 |
| `CityController` | 6 | 0/6 |

### 3.4 Compliance & Audit (8 endpoints)
| Java Controller | Endpoints | Go Status |
|-----------------|-----------|-----------|
| `ComplianceController` | 4 | 2/4 ✅ |
| `CustomerComplianceController` | 4 | 0/4 |

### 3.5 DLQ & Experiments (12 endpoints)
| Java Controller | Endpoints | Go Status |
|-----------------|-----------|-----------|
| `DlqManagementController` | 5 | 5/5 ✅ |
| `ExperimentAdminController` | 4 | 0/4 |
| `AdminChurnController` | 3 | 3/3 ✅ |

### 3.6 Support Tickets (8 endpoints)
| Java Controller | Endpoints | Go Status |
|-----------------|-----------|-----------|
| `SupportTicketController` | 8 | 2/8 ✅ |

### 3.7 Feature Flags & Config (6 endpoints)
| Java Controller | Endpoints | Go Status |
|-----------------|-----------|-----------|
| `FeatureFlagController` | 6 | 3/6 |

---

## PHASE 4: ENGAGEMENT SERVICE (63 GAPS)

**Priority:** MEDIUM | **Effort:** 4-5 weeks | **Team:** 2 engineers

### 4.1 Social & Posts (15 endpoints)
| Java Controller | Endpoints | Go Status |
|-----------------|-----------|-----------|
| `PostController` | 12 | 6/12 |
| `PostConversionController` | 3 | 0/3 |

**Missing Social Endpoints:**
```
GET    /api/v1/posts/:id/comments           # ✅ DONE
GET    /api/v1/posts/nearby                 # ✅ DONE
DELETE /api/v1/posts/:id                    # Delete post
GET    /api/v1/posts/:id/share              # Share post
POST   /api/v1/posts/:id/report             # Report post
GET    /api/v1/posts/:id/likes              # List likes
GET    /api/v1/posts/:id/views              # View count
```

### 4.2 Loyalty & Referrals (18 endpoints)
| Java Controller | Endpoints | Go Status |
|-----------------|-----------|-----------|
| `LoyaltyController` | 4 | 4/4 ✅ |
| `LoyaltySelfController` | 4 | 1/4 ✅ |
| `ReferralController` | 10 | 2/10 |

### 4.3 Fraud Detection (12 endpoints)
| Java Controller | Endpoints | Go Status |
|-----------------|-----------|-----------|
| `FraudDetectionController` | 4 | 3/4 ✅ |
| `FraudAlertController` | 4 | 0/4 |
| `FraudScoringController` | 4 | 2/4 |

**Missing Fraud Endpoints:**
```
GET    /api/v1/fraud/alerts                 # Fraud alerts list
GET    /api/v1/fraud/alerts/:id             # Fraud alert details
POST   /api/v1/fraud/alerts/:id/resolve     # Resolve alert
GET    /api/v1/fraud/stats                  # ✅ DONE
GET    /api/v1/fraud/cases                  # ✅ DONE
```

### 4.4 Chat & Support (15 endpoints)
| Java Controller | Endpoints | Go Status |
|-----------------|-----------|-----------|
| `ChatController` | 4 | 1/4 |
| `ChatSessionController` | 4 | 2/4 |
| `SupportChatController` | 4 | 2/4 |
| `SupportBotController` | 1 | 1/1 ✅ |
| `SupportTicketController` | 4 | 2/4 |

**Missing Chat/Support Endpoints:**
```
GET    /api/v1/chat/rooms/:id/messages      # ✅ DONE
POST   /api/v1/chat/rooms/:id/messages      # ✅ DONE
GET    /api/v1/support/tickets/:userID      # ✅ DONE
POST   /api/v1/support/tickets              # ✅ DONE
GET    /api/v1/admin/support/tickets        # Admin ticket list
PUT    /api/v1/admin/support/tickets/:id/status # ✅ DONE
WS     /api/v1/chat/ws                      # WebSocket support
WS     /api/v1/support/ws                   # WebSocket support
SSE    /api/v1/support/stream               # SSE support
```

### 4.5 Real-time & Streaming (12 endpoints)
| Java Controller | Endpoints | Go Status |
|-----------------|-----------|-----------|
| `OrderLiveController` | 4 | 2/4 |
| `RealtimeController` | 8 | 0/8 |

**Missing Real-time Endpoints:**
```
WS     /api/v1/orders/:id/live/ws           # Order live WebSocket
SSE    /api/v1/orders/:id/live/sse          # Order live SSE
GET    /api/v1/orders/:id/live/history      # ✅ DONE
POST   /api/v1/orders/:id/live/publish      # ✅ DONE
```

### 4.6 Surveys & Growth (8 endpoints)
| Java Controller | Endpoints | Go Status |
|-----------------|-----------|-----------|
| `SurveyController` | 4 | 2/4 |
| `GrowthController` | 4 | 2/4 |

---

## PHASE 5: IDENTITY SERVICE (52 GAPS)

**Priority:** MEDIUM | **Effort:** 3-4 weeks | **Team:** 1-2 engineers

### 5.1 Customer Profile & Self-Service (15 endpoints)
| Java Controller | Endpoints | Go Status |
|-----------------|-----------|-----------|
| `CustomerSelfController` | 10 | 7/10 ✅ |
| `CustomerAccountController` | 5 | 3/5 |

### 5.2 GDPR & Compliance (8 endpoints)
| Java Controller | Endpoints | Go Status |
|-----------------|-----------|-----------|
| `ComplianceController` | 4 | 3/4 ✅ |
| `CustomerComplianceController` | 4 | 1/4 |

### 5.3 Tenant & Platform Management (12 endpoints)
| Java Controller | Endpoints | Go Status |
|-----------------|-----------|-----------|
| `TenantController` | 8 | 6/8 ✅ |
| `PlatformController` | 4 | 3/4 ✅ |

### 5.4 Key Rotation & Security (8 endpoints)
| Java Controller | Endpoints | Go Status |
|-----------------|-----------|-----------|
| `KeyRotationController` | 4 | 3/4 ✅ |
| `JwksController` | 2 | 1/2 |
| `RsaSigningKeysController` | 2 | 0/2 |

### 5.5 Affiliate & Referral (6 endpoints)
| Java Controller | Endpoints | Go Status |
|-----------------|-----------|-----------|
| `AffiliateController` | 6 | 2/6 |

### 5.6 Admin User Management (6 endpoints)
| Java Controller | Endpoints | Go Status |
|-----------------|-----------|-----------|
| `AdminUserController` | 6 | 2/6 |

---

## PHASE 6: GATEWAY SERVICE (1 GAP - CONFIG COMPLETE)

**Priority:** LOW | **Effort:** 1-2 weeks | **Team:** 1 engineer

### 6.1 Remaining Filters (4 filters)
| Filter | Status | Notes |
|--------|--------|-------|
| Request Hedging | Partial | Retry logic needed |
| API Versioning | Partial | Deprecation headers |
| Kill Switch | Done | ✅ |
| Feature Flags | Done | ✅ |

### 6.2 Route Table Enhancement
| Feature | Status |
|---------|--------|
| Retry policies per route | Partial |
| Circuit breaker per route | Done |
| Request/response transformation | Missing |
| Rate limit per route | Done |
| Kill switch per route | Done |

---

## PHASE 7: CROSS-CUTTING CONCERNS (ALL SERVICES)

### 7.1 Data Layer Completeness
| Area | Services Affected | Status |
|------|-------------------|--------|
| SQL Repository Coverage | All | 60% |
| Transaction Management | All | Partial |
| Optimistic Locking | Commerce, Catalog | Missing |
| Soft Deletes | All | Partial |
| Audit Logging | All | Partial |

### 7.2 Event & Messaging
| Area | Services Affected | Status |
|------|-------------------|--------|
| Outbox Pattern | All | 70% |
| Event Publishing | All | 60% |
| Event Consumption | All | 40% |
| Saga Orchestration | Commerce | 30% |
| Idempotency Keys | Commerce | 50% |

### 7.3 Security & Auth
| Area | Services Affected | Status |
|------|-------------------|--------|
| JWT Validation | All | 90% |
| Role-based Access | All | 70% |
| Resource Ownership | All | 50% |
| Rate Limiting | All | 80% |
| Account Lockout | All | 90% |

### 7.4 Observability
| Area | Services Affected | Status |
|------|-------------------|--------|
| Distributed Tracing | All | 0% |
| Structured Logging | All | 70% |
| Custom Metrics | All | 60% |
| Health Checks | All | 90% |
| Readiness/Liveness | All | 80% |

---

## IMPLEMENTATION SEQUENCE & TIMELINE

```
WEEK 1-10:  Phase 1 - Commerce Service (153 gaps)
    ├─ Week 1-3:  Order Management (48 endpoints)
    ├─ Week 4-5:  Payment & Wallet (32 endpoints)
    ├─ Week 6-7:  Delivery & Logistics (28 endpoints)
    ├─ Week 8-9:  Cart, Subscriptions, Coupons (25 endpoints)
    └─ Week 10:   Dunning, Settlement (15 endpoints)

WEEK 11-16: Phase 2 - Catalog Service (87 gaps)
    ├─ Week 11-12: Restaurant & Menu Core (35)
    ├─ Week 13:    Search & Discovery (20)
    ├─ Week 14:    Reviews, Promotions, Inventory (45)
    └─ Week 15-16: Menu Versioning, Public Browse (30)

WEEK 17-21: Phase 3 - Admin Service (58 gaps)
    ├─ Week 17: Analytics & Exports (18)
    ├─ Week 18: Growth, Promotions, Users (32)
    └─ Week 19-21: Compliance, DLQ, Support, Flags (8)

WEEK 22-26: Phase 4 - Engagement Service (63 gaps)
    ├─ Week 22: Social & Posts (15)
    ├─ Week 23: Loyalty, Referrals, Fraud (30)
    ├─ Week 24: Chat, Support, Real-time (27)
    └─ Week 25-26: Surveys, Growth (8)

WEEK 27-29: Phase 5 - Identity Service (52 gaps)
    ├─ Week 27: Customer Profile, GDPR (23)
    ├─ Week 28: Tenant, Platform, Security (20)
    └─ Week 29: Affiliate, Admin Users (9)

WEEK 30-31: Phase 6 - Gateway (1 gap + filters)
    └─ Week 30-31: Filters, route enhancements

WEEK 32-34: Phase 7 - Cross-cutting Concerns
    ├─ Week 32: Data Layer, Events, Security (all services)
    ├─ Week 33: Tracing, Metrics, Logging (all services)
    └─ Week 34: Integration Testing, Load Testing

WEEK 35-36: Phase 8 - Validation & Cutover
    ├─ Week 35: Contract Tests, CI/CD, Staging Deploy
    ├─ Week 36: Production Deploy, Monitoring, Rollback Plan
```

**TOTAL ESTIMATED TIMELINE: 36 weeks (9 months) with 3-4 engineers**

---

## SUCCESS CRITERIA FOR 100% COVERAGE

### Per-Service Definition of Done
- [ ] All Java controller endpoints implemented in Go
- [ ] All domain service methods implemented
- [ ] All repository methods SQL-backed (no stubs)
- [ ] All routes registered with proper authz
- [ ] Unit tests ≥ 80% coverage
- [ ] Integration tests for critical paths
- [ ] Contract tests passing (Pact)
- [ ] Load test passing at 2× peak

### Cross-Service Definition of Done
- [ ] Zero stub repositories in request path
- [ ] Zero nil services in main wiring
- [ ] Distributed tracing operational
- [ ] Distributed logging with correlation IDs
- [ ] SLO dashboards for all services
- [ ] Automated contract validation in CI
- [ ] Automated load test in CI
- [ ] Chaos engineering experiments passing

---

## RISK MITIGATION

| Risk | Impact | Likelihood | Mitigation |
|------|--------|------------|------------|
| Commerce complexity | High | High | Start first, dedicate 2 engineers |
| Data migration | High | Medium | Dual-write pattern, CDC |
| Eventual consistency | High | Medium | Saga orchestration, idempotency |
| Team capacity | High | Medium | Prioritize, phase sequentially |
| Integration failures | Medium | High | Contract tests, staging env |

---

## DOCUMENT CONTROL

| Version | Date | Author | Changes |
|---------|------|--------|---------|
| 1.0 | 2026-11-28 | Migration Team | Initial comprehensive plan |

---

**END OF DOCUMENT** - This master plan covers all 414 identified gaps across 6 services in 8 phases over 36 weeks.
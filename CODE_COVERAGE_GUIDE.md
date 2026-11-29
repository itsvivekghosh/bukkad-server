# 100% Code Coverage Achievement Guide
## Java to Go Fiber Migration - Complete Test Coverage Plan

---

## Executive Summary

**Current State**: ~14% code migration complete (119 Go files vs 874 Java files)
**Target**: 100% code coverage across all 7 services + platform-go
**Test Framework**: Go standard library + testify + testify/mock + gomock + testcontainers-go
**Target Coverage**: ≥90% per package, ≥80% overall per service

---

## Phase 1: Testing Infrastructure & Standards (Week 1-2) ✅ IN PROGRESS

### 1.1 Standardize Test Structure
- [ ] Create `testutil` package in platform-go with:
  - [ ] `TestDB` - Testcontainers PostgreSQL wrapper
  - [ ] `TestRedis` - Testcontainers Redis wrapper
  - [ ] `TestKafka` - Testcontainers Kafka wrapper
  - [ ] `MockHTTPClient` - HTTP client mock
  - [ ] `TestHTTPServer` - httptest.Server wrapper
  - [ ] `AssertionHelpers` - Custom assertions
  - [ ] `FixtureLoader` - JSON/YAML test data loader

### 1.2 Standardize Test Patterns
- [ ] **Naming Convention**: `Test<Function>_<Scenario>_<ExpectedResult>`
- [ ] **Table-Driven Tests**: Mandatory for multiple input scenarios
- [ ] **Test Structure**: Given-When-Then (Arrange-Act-Assert)
- [ ] **Test Fixtures**: Shared test data in `testdata/` directories
- [ ] **Parallel Tests**: Use `t.Parallel()` where safe

### 1.3 Configure Coverage Tooling
- [ ] Add `go test -coverprofile=coverage.out -covermode=atomic` to all services
- [ ] Configure `goveralls` or `codecov` integration
- [ ] Set coverage thresholds in CI: `go test -cover -covermode=atomic -coverpkg=./...`
- [ ] Add `golangci-lint` with `testifylint`, `gocritic`, `gosec`

### 1.4 Test Utilities Package
```go
// platform-go/testutil/db.go
func NewTestDB(t *testing.T) (*sql.DB, func()) {
    // Testcontainers PostgreSQL setup
}

// platform-go/testutil/redis.go
func NewTestRedis(t *testing.T) *redis.Client {
    // Testcontainers Redis setup
}

// platform-go/testutil/kafka.go
func NewTestKafka(t *testing.T) (*kafka.Producer, *kafka.Consumer, func()) {
    // Testcontainers Kafka setup
}
```

---

## Phase 2: platform-go Shared Libraries Coverage (Week 2-4)

### 2.1 Core Packages Priority Order

| Package | Current Files | Target Coverage | Priority |
|---------|--------------|-----------------|----------|
| `database` | 2 | 95% | P0 |
| `config` | 2 | 95% | P0 |
| `errors` | 2 | 95% | P0 |
| `outbox` | 2 | 90% | P0 |
| `saga` | 2 | 90% | P0 |
| `cache` | 2 | 90% | P1 |
| `eventbus` | 2 | 90% | P1 |
| `ratelimit` | 2 | 90% | P1 |
| `retry` | 2 | 90% | P1 |
| `security` | 2 | 95% | P0 |
| `tenant` | 2 | 90% | P1 |
| `featureflag` | 2 | 90% | P1 |
| `idempotency` | 2 | 90% | P1 |
| `secrets` | 2 | 90% | P1 |
| `tracing` | 2 | 90% | P1 |
| `metrics` | 2 | 90% | P1 |
| `validation` | 2 | 90% | P1 |
| `web` | 2 | 90% | P1 |
| `circuitbreaker` | 2 | 90% | P1 |
| `scheduling` | 2 | 90% | P2 |
| `secrets` | 2 | 90% | P1 |
| `kafka` | 2 | 90% | P1 |
| `redis` | 2 | 90% | P1 |
| `health` | 2 | 90% | P1 |
| `observability` | 3 | 90% | P1 |

### 2.2 Test Templates per Package

#### Database Package
```go
// database/database_test.go
func TestPool_Query(t *testing.T) {
    db := testutil.NewTestDB(t)
    defer db.Close()
    
    pool := database.NewPool(db)
    
    // Test Query
    rows, err := pool.Query(context.Background(), "SELECT 1")
    assert.NoError(t, err)
    defer rows.Close()
    
    // Test QueryRow
    var val int
    err = pool.QueryRow(context.Background(), "SELECT $1", 42).Scan(&val)
    assert.NoError(t, err)
    assert.Equal(t, 42, val)
    
    // Test Exec
    result, err := pool.Exec(context.Background(), "CREATE TEMP TABLE test (id INT)")
    assert.NoError(t, err)
    assert.Equal(t, int64(0), result.RowsAffected())
}
```

#### Outbox Package
```go
// outbox/outbox_test.go
func TestOutboxRepository_SaveAndProcess(t *testing.T) {
    db := testutil.NewTestDB(t)
    defer db.Close()
    
    repo := outbox.NewOutboxRepository(database.NewPool(db))
    outbox.CreateOutboxTable(context.Background(), db)
    
    // Save event
    event := &outbox.OutboxEvent{
        AggregateID:   "order-123",
        AggregateType: "Order",
        EventType:     "OrderCreated",
        Payload:       json.RawMessage(`{"order_id": "123"}`),
    }
    err := repo.Save(context.Background(), event)
    assert.NoError(t, err)
    assert.NotEqual(t, uuid.Nil, event.ID)
    
    // Get unprocessed
    events, err := repo.GetUnprocessed(context.Background(), 10)
    assert.NoError(t, err)
    assert.Len(t, events, 1)
    
    // Mark processed
    err = repo.MarkProcessed(context.Background(), event.ID)
    assert.NoError(t, err)
    
    // Verify processed
    events, err = repo.GetUnprocessed(context.Background(), 10)
    assert.NoError(t, err)
    assert.Len(t, events, 0)
}
```

#### Saga Package
```go
// saga/saga_test.go
func TestSagaOrchestrator_Execute_Success(t *testing.T) {
    db := testutil.NewTestDB(t)
    defer db.Close()
    
    repo := saga.NewSagaRepository(database.NewPool(db))
    saga.CreateSagaTable(context.Background(), db)
    
    orchestrator := saga.NewSagaOrchestrator(repo)
    
    // Register saga
    orchestrator.Register(&saga.SagaDefinition{
        Name: "OrderSaga",
        Steps: []saga.SagaStep{
            {
                Name: "CreateOrder",
                Execute: func(ctx context.Context, data json.RawMessage) (json.RawMessage, error) {
                    return json.RawMessage(`{"order_id": "123"}`), nil
                },
                Compensate: func(ctx context.Context, data json.RawMessage) error {
                    return nil
                },
            },
        },
    })
    
    // Start saga
    instance, err := orchestrator.Start(context.Background(), "OrderSaga", json.RawMessage(`{}`))
    assert.NoError(t, err)
    assert.NotEqual(t, uuid.Nil, instance.ID)
    
    // Execute
    err = orchestrator.Execute(context.Background(), instance.ID)
    assert.NoError(t, err)
    
    // Verify completed
    instance, err = repo.Get(context.Background(), instance.ID)
    assert.NoError(t, err)
    assert.Equal(t, saga.SagaStateCompleted, instance.State)
}
```

#### Security Package (CRITICAL)
```go
// security/security_test.go
func TestAuthService_Register(t *testing.T) {
    repo := testutil.NewMockUserStore()
    tokenStore := testutil.NewMockTokenStore()
    service := security.NewAuthService(security.AuthConfig{
        JWTSecret: "test-secret",
    }, repo, tokenStore, nil)
    
    user, err := service.Register(context.Background(), "test@example.com", "+1234567890", "password123", "John", "Doe")
    assert.NoError(t, err)
    assert.Equal(t, "test@example.com", user.Email)
    assert.True(t, bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte("password123")) == nil)
}

func TestAuthService_Authenticate_ValidCredentials(t *testing.T) {
    // Setup user with known password
    hash, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
    repo := testutil.NewMockUserStoreWithUser(&User{
        ID: "1", Email: "test@test.com", PasswordHash: string(hash),
        IsActive: true, EmailVerified: true,
    })
    service := security.NewAuthService(AuthConfig{JWTSecret: "secret"}, repo, nil, nil)
    
    tokens, user, err := service.Authenticate(context.Background(), "test@test.com", "password123")
    assert.NoError(t, err)
    assert.NotEmpty(t, tokens.AccessToken)
    assert.NotEmpty(t, tokens.RefreshToken)
    assert.Equal(t, "test@test.com", user.Email)
}

func TestAuthService_ValidateToken(t *testing.T) {
    // Test valid token
    // Test expired token
    // Test revoked token
    // Test malformed token
}
```

### 2.3 Platform-Go Test Execution
```bash
# Run all platform-go tests with coverage
cd platform-go && go test -coverprofile=coverage.out -covermode=atomic ./...
go tool cover -html=coverage.out -o coverage.html

# Target: >90% coverage per package
```

---

## Phase 3: identity-go Service Coverage (Week 4-6)

### 3.1 Current State: 8 Go files vs 117 Java files

### 3.2 Coverage Targets by Layer

| Layer | Current Files | Target Files | Target Coverage |
|-------|--------------|--------------|-----------------|
| Model | 1 | 8 | 95% |
| Repository | 4 | 8 | 95% |
| Service | 1 | 6 | 95% |
| Handler | 1 | 4 | 90% |
| Middleware | 1 | 3 | 90% |

### 3.3 Test Scenarios per Component

#### Model Tests (95%)
```go
// model/model_test.go
func TestUser_Validate(t *testing.T) {
    tests := []struct {
        name    string
        user    *User
        wantErr bool
    }{
        {"valid user", &User{Email: "test@test.com", Phone: "+1234567890"}, false},
        {"invalid email", &User{Email: "invalid", Phone: "+1234567890"}, true},
        {"weak password", &User{Email: "test@test.com", Phone: "+1234567890", PasswordHash: "123"}, true},
    }
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            err := tt.user.Validate()
            if tt.wantErr {
                assert.Error(t, err)
            } else {
                assert.NoError(t, err)
            }
        })
    }
}
```

#### Repository Tests (95%)
```go
// repository/user_repository_test.go
func TestUserRepository_CreateUser(t *testing.T) {
    db := testutil.NewTestDB(t)
    defer db.Close()
    
    repo := user_repo.NewUserRepository(db)
    
    user := &model.User{
        Email: "test@test.com",
        Phone: "+1234567890",
        PasswordHash: "hashed",
        FirstName: "John",
        LastName: "Doe",
    }
    
    err := repo.CreateUser(context.Background(), user)
    assert.NoError(t, err)
    assert.NotEqual(t, uuid.Nil, user.ID)
    
    // Verify retrieval
    retrieved, err := repo.GetUserByID(context.Background(), user.ID)
    assert.NoError(t, err)
    assert.Equal(t, user.Email, retrieved.Email)
}
```

#### Service Tests (95%)
```go
// service/identity_service_test.go
func TestIdentityService_Register(t *testing.T) {
    mockRepo := mocks.NewMockUserStore()
    mockTokenStore := mocks.NewMockTokenStore()
    mockKafka := testutil.NewMockKafka()
    mockRedis := testutil.NewMockRedis()
    logger := testutil.NewTestLogger()
    
    service := NewIdentityService(mockRepo, mockTokenStore, nil, nil, nil, nil, nil, nil, mockKafka, mockRedis, logger)
    
    // Test successful registration
    mockRepo.On("GetUserByEmail", mock.Anything, "test@test.com").Return(nil, nil)
    mockRepo.On("GetUserByPhone", mock.Anything, "+1234567890").Return(nil, nil)
    mockRepo.On("CreateUser", mock.Anything, mock.AnythingOfType("*model.User")).Return(nil).Run(func(args mock.Arguments) {
        user := args.Get(1).(*model.User)
        user.ID = uuid.New().String()
    })
    mockKafka.On("Publish", mock.Anything, mock.Anything, mock.Anything).Return(nil)
    
    user, err := service.Register(ctx, "test@test.com", "+1234567890", "password123", "John", "Doe")
    assert.NoError(t, err)
    assert.Equal(t, "test@test.com", user.Email)
    mockRepo.AssertExpectations(t)
}

func TestAuthService_RefreshTokens(t *testing.T) {
    // Test valid refresh token
    // Test expired refresh token
    // Test revoked refresh token
    // Test invalid refresh token
}

func TestAuthService_MFA(t *testing.T) {
    // Test EnableMFA generates secret
    // Test VerifyMFA with valid code
    // Test VerifyMFA with invalid code
    // Test DisableMFA
}
```

#### Handler Tests (90%)
```go
// handler/identity_handler_test.go
func TestIdentityHandler_Register(t *testing.T) {
    gin.SetMode(gin.TestMode)
    
    mockService := mocks.NewMockIdentityService()
    mockAuth := mocks.NewMockAuthService()
    mockMetrics := mocks.NewMockMetrics()
    mockTracer := mocks.NewMockTracer()
    
    handler := NewIdentityHandler(mockService, mockAuth, mockMetrics, mockTracer)
    router := gin.New()
    handler.RegisterRoutes(router)
    
    reqBody := `{"email":"test@test.com","phone":"+1234567890","password":"password123","first_name":"John","last_name":"Doe"}`
    
    mockService.On("Register", mock.Anything, "test@test.com", "+1234567890", "password123", "John", "Doe").
        Return(&model.User{Email: "test@test.com"}, nil).Once()
    mockTracer.On("StartSpan", mock.Anything, "Register").Return(context.Background(), mock.Anything)
    mockMetrics.On("RecordHTTPRequest", "POST", "/auth/register", 201, mock.AnythingOfType("float64")).Once()
    
    w := httptest.NewRecorder()
    req, _ := http.NewRequest(http.MethodPost, "/auth/register", strings.NewReader(reqBody))
    req.Header.Set("Content-Type", "application/json")
    router.ServeHTTP(w, req)
    
    assert.Equal(t, http.StatusCreated, w.Code)
    mockService.AssertExpectations(t)
}
```

---

## Phase 4: catalog-go Service Coverage (Week 6-8)

### 4.1 Current State: 6 Go files vs 138 Java files

### 4.2 Coverage Targets

| Layer | Target Files | Target Coverage |
|-------|-------------|-----------------|
| Model | 8 | 95% |
| Repository | 8 | 95% |
| Service | 4 | 95% |
| Handler | 4 | 90% |

### 4.2 Key Test Scenarios

#### Restaurant Search
```go
func TestCatalogService_SearchRestaurants(t *testing.T) {
    tests := []struct{
        name string
        filter RestaurantSearchFilter
        expectedCount int
    }{
        {"by city", RestaurantSearchFilter{City: "San Francisco"}, 2},
        {"by cuisine", RestaurantSearchFilter{Cuisine: "Italian"}, 1},
        {"by rating", RestaurantSearchFilter{MinRating: 4.5}, 3},
        {"geo search", RestaurantSearchFilter{Lat: 37.77, Lng: -122.41, RadiusKm: 5}, 2},
    }
    // Test each scenario
}
```

#### Inventory Management
```go
func TestInventoryService_ReserveStock(t *testing.T) {
    // Test successful reservation
    // Test insufficient stock
    // Test concurrent reservations
    // Test stock release
}
```

---

## Phase 5: commerce-go Service Coverage (Week 8-12)

### 5.1 Current State: 53 Go files vs 266 Java files (~25%)

### 5.2 Coverage Targets by Domain

| Domain | Current Files | Target Coverage |
|--------|--------------|-----------------|
| Order | 15 | 95% |
| Cart | 5 | 95% |
| Coupon | 5 | 95% |
| Payment | 8 | 95% |
| Delivery | 8 | 95% |
| Subscription | 5 | 90% |
| Gift Card | 3 | 90% |
| Group Order | 4 | 90% |

### 5.2 Critical Test Scenarios

#### Order Saga Testing
```go
func TestOrderService_CreateOrder_Saga(t *testing.T) {
    // Test full order creation saga
    // - Create order
    // - Reserve inventory
    // - Process payment
    // - Create delivery
    // - Compensate on failure
}

func TestOrderService_Compensation(t *testing.T) {
    // Test compensation on payment failure
    // Test compensation on inventory failure
    // Test compensation on delivery failure
}
```

#### Payment Testing
```go
func TestPaymentService_ProcessPayment(t *testing.T) {
    // Test successful payment
    // Test failed payment (insufficient funds)
    // Test 3DS challenge
    // Test refund
    // Test partial refund
    // Test chargeback handling
}

func TestPaymentService_Webhook(t *testing.T) {
    // Test Stripe webhook
    // Test PayPal webhook
    // Test idempotency
}
```

---

## Phase 6: engagement-go Service Coverage (Week 12-14)

### 6.1 Current State: 6 Go files vs 220 Java files

### 6.2 Coverage Targets

| Domain | Target Coverage |
|--------|-----------------|
| Reviews | 90% |
| Social | 90% |
| Notifications | 90% |
| Gamification | 90% |
| Referrals | 90% |

### 6.2 Key Test Scenarios

#### Notification Testing
```go
func TestNotificationService_Send(t *testing.T) {
    // Test push notification
    // Test email
    // Test SMS
    // Test in-app
    // Test template rendering
    // Test preferences
    // Test batch sending
}
```

#### Referral Testing
```go
func TestReferralService_CreateReferral(t *testing.T) {
    // Test code generation
    // Test referral tracking
    // Test reward distribution
    // Test fraud detection
}
```

---

## Phase 7: gateway-go Service Coverage (Week 14-15)

### 7.1 Current State: 9 Go files vs 26 Java files

### 7.2 Coverage Targets

| Component | Target Coverage |
|-----------|-----------------|
| Router | 95% |
| Proxy | 90% |
| Rate Limiter | 95% |
| Circuit Breaker | 95% |
| Auth Middleware | 95% |
| Discovery | 90% |
| Circuit Breaker | 95% |

### 7.2 Key Test Scenarios

#### Rate Limiting
```go
func TestRateLimiter_TokenBucket(t *testing.T) {
    limiter := ratelimit.NewTokenBucketLimiter(redisClient, 100, 10)
    
    // Test allow within limit
    for i := 0; i < 10; i++ {
        allowed, _ := limiter.Allow(ctx, "user-1")
        assert.True(t, allowed)
    }
    
    // Test rate limit exceeded
    allowed, _ := limiter.Allow(ctx, "user-1")
    assert.False(t, allowed)
}
```

#### Circuit Breaker
```go
func TestCircuitBreaker(t *testing.T) {
    cb := retry.NewCircuitBreaker(3, time.Second)
    
    // Test closed state
    for i := 0; i < 3; i++ {
        err := cb.Execute(ctx, func() error { return errors.New("fail") })
        assert.Error(t, err)
    }
    
    // Should be open
    err := cb.Execute(ctx, func() error { return nil })
    assert.Error(t, err)
    assert.Contains(t, err.Error(), "circuit breaker is open")
    
    // Wait for half-open
    time.Sleep(time.Second + 100*time.Millisecond)
    err = cb.Execute(ctx, func() error { return nil })
    assert.NoError(t, err)
}
```

---

## Phase 8: admin-go Service Coverage (Week 15-16)

### 8.1 Current State: 6 Go files vs 97 Java files

### 8.2 Coverage Targets

| Domain | Target Coverage |
|--------|-----------------|
| Dashboard | 90% |
| Moderation | 90% |
| Analytics | 90% |
| Feature Flags | 95% |
| Audit Logs | 95% |

---

## Phase 9: Integration & Contract Testing (Week 16-18)

### 9.1 Testcontainers Integration Tests

```go
// tests/integration/order_e2e_test.go
func TestOrderE2E(t *testing.T) {
    suite := integration.NewTestSuite(t)
    defer suite.Cleanup(t)
    
    orderRepo := order.New(suite.GetPostgresDB())
    orderService := order.NewService(orderRepo, nil, nil)
    
    // Full order lifecycle
    req := &order_domain.OrderCreateRequest{
        CustomerID:     1,
        RestaurantID:   1,
        IdempotencyKey: uuid.New().String(),
        Items: []order_domain.OrderItemRequest{
            {
                MenuItemID:  1,
                ItemName:    "Burger",
                UnitPrice:   decimal.NewFromInt(200),
                Quantity:    2,
            },
        },
    }
    
    resp, err := orderService.CreateOrder(context.Background(), req)
    require.NoError(t, err)
    require.NotNil(t, resp)
    
    // Verify order created
    got, err := orderService.GetOrder(context.Background(), resp.Order.ID)
    require.NoError(t, err)
    assert.Equal(t, resp.Order.ID, got.Order.ID)
}
```

### 9.2 Contract Testing (Pact)

```go
// tests/contract/pact_test.go
func TestOrderServiceContract(t *testing.T) {
    pact := pact.NewConsumerPact(t, "commerce-service", "order-service")
    
    // Define interactions
    pact.
      UponReceiving("A request to create an order").
      WithRequest("POST", "/api/v1/orders").
      WithJSONBody(map[string]interface{}{
        "customer_id": 1,
        "restaurant_id": 1,
        "items": []map[string]interface{}{
            {"menu_item_id": 1, "quantity": 2},
        },
      }).
      WillRespondWith(201, map[string]interface{}{
        "order_id": pact.MatchInteger(123),
        "status": "CREATED",
      })
    
    // Run test against provider
}
```

### 9.3 Testcontainers E2E

```go
func TestFullOrderFlow(t *testing.T) {
    suite := NewTestSuite(t)
    defer suite.Cleanup(t)
    
    // 1. Create user via identity-service
    // 2. Create restaurant via catalog-service
    // 3. Create order via commerce-service
    // 4. Process payment
    // 5. Track delivery
    // 6. Verify events published
}
```

---

## Phase 10: Coverage Reporting & CI/CD (Week 19-20)

### 10.1 Coverage Reporting

```yaml
# .github/workflows/coverage.yml
name: Coverage Report
on: [push, pull_request]
jobs:
  coverage:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: '1.21'
      - name: Run tests with coverage
        run: |
          go test -coverprofile=coverage.out -covermode=atomic ./...
          go tool cover -func=coverage.out | grep total
      - name: Upload coverage
        uses: codecov/codecov-action@v3
        with:
          files: ./coverage.out
          flags: unittests
          fail_ci_if_error: true
```

### 10.2 Coverage Thresholds

```yaml
# .github/coverage-thresholds.yml
coverage:
  threshold:
    global: 80
    per_package: 90
    per_service: 80
  exclude:
    - "*_test.go"
    - "cmd/**"
    - "migrations/**"
    - "docs/**"
```

### 10.3 Coverage Badge & Reporting

```bash
# Generate coverage badge
go tool cover -html=coverage.out -o coverage.html
# Upload to codecov.io or coveralls.io
```

---

## Summary Checklist

### Per Service Checklist
- [ ] **identity-go**: 8 → 26 files, 90%+ coverage
- [ ] **catalog-go**: 6 → 25 files, 90%+ coverage
- [ ] **commerce-go**: 53 → 55+ files, 90%+ coverage
- [ ] **engagement-go**: 6 → 25 files, 90%+ coverage
- [ ] **gateway-go**: 9 → 20 files, 90%+ coverage
- [ ] **admin-go**: 6 → 20 files, 90%+ coverage
- [ ] **platform-go**: 31 → 50+ files, 90%+ coverage

### Coverage Commands
```bash
# Per service
cd identity-go && go test -coverprofile=coverage.out -covermode=atomic ./...
go tool cover -func=coverage.out | grep total

# All services
for d in *-go; do
  echo "=== $d ==="
  cd $d && go test -coverprofile=coverage.out -covermode=atomic ./... 2>&1 | tail -5
  cd ..
done

# Combined coverage
go test -coverprofile=coverage.out -covermode=atomic ./...
go tool cover -html=coverage.out -o coverage.html
```

### CI/CD Gates
```yaml
# Required in PR checks
- Unit tests pass
- Coverage ≥ 80% overall
- Coverage ≥ 90% per package
- No new lint errors
- Integration tests pass
- Contract tests pass
```

### 10.4 Mutation Testing (Advanced)

```bash
# Install go-mutesting
go install github.com/stevegt/mutest@latest

# Run mutation testing
mutest ./...
# Target: ≥80% mutation score
```

---

## Success Metrics

| Metric | Target |
|--------|--------|
| Overall Coverage | ≥ 80% |
| Per Package Coverage | ≥ 90% |
| Critical Path Coverage | 100% |
| Mutation Testing Score | ≥ 80% |
| Test Execution Time | < 5 min (unit), < 15 min (integration) |
| Flaky Test Rate | 0% |

---

## Tools & Dependencies

```go
// Required test dependencies (add to each go.mod)
github.com/stretchr/testify v1.9.0
github.com/golang/mock v1.6.0
github.com/testcontainers/testcontainers-go v0.24.0
github.com/testcontainers/testcontainers-go/modules/postgres v0.24.0
github.com/testcontainers/testcontainers-go/modules/redis v0.24.0
github.com/testcontainers/testcontainers-go/modules/kafka v0.24.0
github.com/pact-foundation/pact-go/v2 v2.2.0
github.com/google/go-cmp v0.6.0
github.com/goccy/go-json v0.10.2
```

---

**Document Version**: 1.0  
**Last Updated**: 2024-11-22  
**Owner**: Platform Team  
**Review Cycle**: Bi-weekly sprint reviews

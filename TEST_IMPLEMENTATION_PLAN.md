# Comprehensive Test Implementation Plan for 100% Coverage

## Current State
- **Overall coverage: 0-10%** across 12 Go services (~32,000 lines)
- **SonarQube config**: Points to dead Java monolith (needs update)
- **Target**: 100% coverage for SonarQube pipeline

## SonarQube Configuration Update Required

The `sonar-project.properties` must be updated for Go architecture:

```properties
# Go Microservices Architecture
sonar.projectKey=bhukkad-delivery-system
sonar.projectName=Bhukkad Delivery System

# Go module structure
sonar.modules=platform-lib,identity,catalog,commerce,engagement,admin,gateway,notification,tenant,platform

# Each module configuration
platform-lib.sonar.projectBaseDir=platform
identity.sonar.projectBaseDir=services/identity
catalog.sonar.projectBaseDir=services/catalog
commerce.sonar.projectBaseDir=services/commerce
engagement.sonar.projectBaseDir=services/engagement
admin.sonar.projectBaseDir=services/admin
gateway.sonar.projectBaseDir=services/gateway
notification.sonar.projectBaseDir=services/notification
tenant.sonar.projectBaseDir=services/tenant
platform.sonar.projectBaseDir=platform

# Go-specific settings
sonar.go.coverage.reportPaths=coverage.out
sonar.go.tests.reportPaths=test-report.xml
sonar.exclusions=**/mocks/**,**/*_test.go,**/mocks/**,**/testdata/**,**/vendor/**,**/gen/**
sonar.coverage.exclusions=**/mocks/**,**/*_test.go,**/gen/**

# Quality Gate: 100% coverage on new code
sonar.newCode.referenceBranch=main
sonar.qualitygate.wait=true
```

## Test Implementation Strategy

### Phase 1: Core Infrastructure (Week 1-2)
| Service | Priority | Target Coverage | Key Areas |
|---------|----------|-----------------|-----------|
| platform | Critical | 100% | worker pool, tracing, middleware |
| platform-lib | Critical | 100% | secrets, cache, scheduler, datasource, kafka |

### Phase 2: Identity & Auth (Week 2-3)
| Service | Priority | Target Coverage | Key Areas |
|---------|----------|-----------------|-----------|
| identity | Critical | 100% | user service, JWT, TOTP, affiliate, compliance |
| auth | High | 100% | login, register, MFA, session management |

### Phase 3: Core Business Services (Week 3-4)
| Service | Priority | Target Coverage | Key Areas |
|---------|----------|-----------------|-----------|
| catalog | High | 100% | restaurant, menu, pricing, inventory, reviews |
| commerce | High | 100% | orders, payments, wallet, delivery, sagas |
| engagement | High | 100% | social, loyalty, notifications, AI tools |

### Phase 4: Admin & Gateway (Week 4-5)
| Service | Priority | Target Coverage | Key Areas |
|---------|----------|-----------------|-----------|
| admin | High | 100% | audit, fraud, experiments, analytics, compliance |
| gateway | High | 100% | middleware, routing, SSE relay, rate limiting |

### Phase 5: Supporting Services (Week 5-6)
| Service | Priority | Target Coverage | Key Areas |
|---------|----------|-----------------|-----------|
| notification | Medium | 100% | channels, templates, preferences |
| tenant | Medium | 100% | CRUD, features, quotas |
| platform-lib | Critical | 100% | all packages |

## Test Patterns & Standards

### Unit Test Structure
```go
// <service>_test.go
package service

import (
    "context"
    "testing"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/mock"
    "github.com/bhukkad/platform/testutil"
)

type MockRepo struct {
    mock.Mock
}

func (m *MockRepo) GetUser(ctx context.Context, id string) (*User, error) {
    args := m.Called(ctx, id)
    return args.Get(0).(*User), args.Error(1)
}

func TestUserService_GetUser(t *testing.T) {
    tests := []struct{
        name string
        setup func(*MockRepo)
        wantErr bool
    }{
        {"found", func(m *MockRepo) { m.On("GetUser", mock.Anything, "1").Return(&User{ID: "1"}, nil) }, false},
        {"not found", func(m *MockRepo) { m.On("GetUser", mock.Anything, "2").Return(nil, ErrNotFound) }, true},
    }
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            mockRepo := new(MockRepo)
            tt.setup(mockRepo)
            svc := NewUserService(mockRepo)
            _, err := svc.GetUser(context.Background(), "1")
            if tt.wantErr { assert.Error(t, err) } else { assert.NoError(t, err) }
            mockRepo.AssertExpectations(t)
        })
    }
}
```

### Integration Test Structure
```go
// integration_test.go
package tests

import (
    "testing"
    "github.com/bhukkad/platform/testutil"
    "github.com/stretchr/testify/assert"
)

func TestUserAPI_CRUD(t *testing.T) {
    testutil.RunWithDB(t, func(t *testing.T, db *sql.DB) {
        // Setup test server
        server := testutil.NewTestServer()
        defer server.Close()
        
        // Test CRUD operations
        createResp := server.POST("/api/v1/users", User{Email: "test@test.com"})
        assert.Equal(t, 201, createResp.Code)
        
        getResp := server.GET("/api/v1/users/1")
        assert.Equal(t, 200, getResp.Code)
    })
}
```

## Coverage Enforcement

### CI Pipeline Integration
```yaml
# .github/workflows/test-coverage.yml
test:
  runs-on: ubuntu-latest
  steps:
    - uses: actions/checkout@v4
    - uses: actions/setup-go@v5
      with: { go-version: '1.21' }
    - name: Run tests with coverage
      run: |
        go test -coverprofile=coverage.out -covermode=atomic ./...
        go tool cover -func=coverage.out | grep total:
    - name: Check coverage threshold
      run: |
        COVERAGE=$(go tool cover -func=coverage.out | grep total: | awk '{print $3}' | sed 's/%//')
        if (( $(echo "$COVERAGE < 100" | bc -l) )); then
          echo "Coverage $COVERAGE% below 100%"
          exit 1
        fi
    - name: Upload to SonarQube
      uses: SonarSource/sonarqube-scan-action@v3
```

## Test Utilities Required

Create `platform/testutil/` with:
- `testutil.NewTestServer()` - spins up test HTTP server
- `testutil.RunWithDB(t, fn)` - provides test database with transactions
- `testutil.NewMockRepo()` - generates mock implementations
- `testutil.AssertCoverage(t, threshold)` - enforces minimum coverage

## Execution Order

1. **Update sonar-project.properties** for Go architecture
2. **Create platform/testutil** package with shared utilities
3. **Implement tests for platform & platform-lib** (foundation)
4. **Implement tests for identity & auth** (authentication)
5. **Implement tests for catalog, commerce, engagement** (core business)
6. **Implement tests for admin & gateway** (management)
7. **Implement tests for notification, tenant** (supporting)
8. **Enforce 100% coverage in CI pipeline**
9. **Configure SonarQube quality gate**

## Estimated Effort

| Service | Lines of Code | Est. Test Files | Est. Hours |
|---------|---------------|-----------------|------------|
| platform | ~2,000 | 8 | 16 |
| platform-lib | ~8,000 | 25 | 50 |
| identity | ~5,000 | 20 | 40 |
| auth | ~3,000 | 15 | 30 |
| catalog | ~6,000 | 25 | 50 |
| commerce | ~7,000 | 30 | 60 |
| engagement | ~6,000 | 25 | 50 |
| admin | ~5,000 | 20 | 40 |
| gateway | ~4,000 | 15 | 30 |
| notification | ~3,000 | 12 | 24 |
| tenant | ~2,000 | 10 | 20 |
| **Total** | **~51,000** | **205** | **~410** |

## Immediate Next Steps

1. Update `sonar-project.properties` for Go architecture
2. Create `platform/testutil` package
3. Start with platform worker pool tests (highest ROI)
4. Implement identity service user service tests
5. Set up CI pipeline with coverage enforcement

---

**Note**: Achieving true 100% coverage requires testing error paths, edge cases, and private functions. Some code (generated protobuf, main entry points) may need exclusion from coverage requirements.
# Service Test Implementation Plan for 100% Coverage

## Current State Analysis

### Services with Tests (1 test file each)
| Service | Test Files | Status |
|---------|------------|--------|
| admin | 1 | Minimal |
| auth | 1 | Minimal |
| catalog | 1 | Minimal |
| engagement | 1 | Minimal |
| gateway | 1 | Minimal |
| notification | 1 | Minimal |
| tenant | 1 | Minimal |

### Services WITHOUT Tests (CRITICAL)
| Service | Priority | Estimated Effort |
|---------|----------|------------------|
| commerce | HIGH | High |
| identity | HIGH | High |
| platform-lib | HIGH | Medium |

### Services Needing Expansion (MEDIUM)
| Service | Current Coverage | Target |
|---------|------------------|--------|
| admin | ~15% | 100% |
| auth | ~10% | 100% |
| catalog | ~15% | 100% |
| engagement | ~5% | 100% |
| gateway | ~5% | 100% |
| notification | ~5% | 100% |
| tenant | ~5% | 100% |

## Test Implementation Strategy

### Phase 1: Services Without Any Tests (Week 1-2)
1. **identity** - Core authentication/authorization service
2. **commerce** - Core business logic (orders, payments, delivery)
3. **platform-lib** - Shared library (foundation for all services)

### Phase 2: Core Services Expansion (Week 2-3)
1. **auth** - Authentication & authorization
3. **gateway** - API gateway
4. **identity** - User management

### Phase 3: Business Services (Week 3-4)
1. **catalog** - Restaurant/menu management
4. **commerce** - Orders, payments, delivery
5. **engagement** - Social, notifications, AI

### Phase 4: Supporting Services (Week 4-5)
5. **admin** - Admin panel
6. **notification** - Email/SMS/push
7. **tenant** - Multi-tenancy

### Phase 5: Integration & E2E Tests (Week 5-6)
1. Cross-service integration tests
2. E2E workflow tests
3. Performance/load tests
8. SonarQube pipeline integration

## Test Patterns & Standards

### Unit Test Structure
```go
// PackageName: <package>
// File: <file>_test.go
// Coverage: 100% target

package <package>

import (
    "testing"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/mock"
    "github.com/stretchr/testify/require"
)

func Test<FunctionName>_<Scenario>(t *testing.T) {
    // Arrange
    // Act
    // Assert
}
```

### Test Categories
1. **Happy Path** - Normal successful execution
2. **Error Cases** - All error paths
3. **Edge Cases** - Boundary values, nil inputs, empty strings
4. **Concurrency** - Race conditions, concurrent access
5. **Integration** - Database, Redis, Kafka interactions (testcontainers)

### Mock Strategy
- Use `testify/mock` for external dependencies
- Database: testcontainers with real PostgreSQL
- Redis: testcontainers with real Redis
- Kafka: testcontainers with real Kafka
- External APIs: Mock with httpmock or similar

### Coverage Requirements
- **Statements**: 100%
- **Branches**: 100%
- **Functions**: 100%
- **Lines**: 100%

## SonarQube Pipeline Integration

### sonar-project.properties
```properties
sonar.projectKey=bhukkad
sonar.projectName=Bhukkad Backend
sonar.sources=.
sonar.tests=.
sonar.go.coverage.reportPaths=coverage.out
sonar.go.tests.reportPaths=test-report.xml
sonar.coverage.exclusions=**/*_test.go,**/mocks/**,**/gen/**,**/cmd/**,**/migrations/**
sonar.newCode.referenceBranch=main
sonar.qualitygate.wait=true
```

### CI/CD Pipeline
```yaml
# .github/workflows/test.yml
test:
  runs-on: ubuntu-latest
  steps:
    - uses: actions/checkout@v4
    - uses: actions/setup-go@v5
      with: { go-version: '1.21' }
    - name: Run tests with coverage
      run: |
        go test -coverprofile=coverage.out -covermode=atomic ./...
        go tool cover -func=coverage.out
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

## Immediate Next Steps

### 1. Create Tests for Services Without Any Tests
1. **services/identity** - User management, authentication
2. **services/commerce** - Orders, payments, delivery
3. **services/platform-lib** - Shared utilities

### 2. Expand Existing Tests
1. **services/auth** - Expand from 1 to comprehensive test suite
3. **services/gateway** - Middleware, routing, SSE tests
4. **services/identity** - User management, MFA, sessions
5. **services/catalog** - Restaurant, menu, search tests
6. **services/commerce** - Order, payment, delivery tests
7. **services/engagement** - Social, notification, AI tests
7. **services/admin** - Admin panel, analytics, fraud tests
7. **services/notification** - Email, SMS, push, templates
7. **services/tenant** - Multi-tenancy tests

### 3. Integration Tests
1. Cross-service communication tests
2. Database transaction tests
3. Kafka message flow tests
4. Cache invalidation tests
5. Circuit breaker tests

### 4. SonarQube Integration
1. Configure sonar-project.properties
2. Set up GitHub Actions workflow
3. Configure quality gates
4. Set up quality gate enforcement

## Immediate Action Items

### Week 1: Foundation Services
- [ ] Create comprehensive tests for `services/identity`
- [ ] Create comprehensive tests for `services/commerce`
- [ ] Create comprehensive tests for `services/platform-lib`
- [ ] Set up testcontainers for integration tests

### Week 2: Core Services
- [ ] Expand `services/auth` tests
- [ ] Expand `services/gateway` tests
- [ ] Expand `services/identity` tests

### Week 3: Business Services
- [ ] Expand `services/catalog` tests
- [ ] Expand `services/commerce` tests
- [ ] Expand `services/engagement` tests

### Week 4: Supporting Services
- [ ] Expand `services/admin` tests
- [ ] Expand `services/notification` tests
- [ ] Expand `services/tenant` tests

### Week 5: Integration & E2E
- [ ] Cross-service integration tests
- [ ] E2E workflow tests
- [ ] Performance benchmarks

### Week 6: SonarQube & CI/CD
- [ ] Configure sonar-project.properties
- [ ] Set up GitHub Actions workflow
- [ ] Configure quality gates
- [ ] Enforce 100% coverage gate

## Test Utilities Needed

### platform/testutil (Already Created)
- `TestDB` - Test database with cleanup
- `TestServer` - HTTP test server
- `MockRepository` - Generic mock repository
- `MockService` - Generic mock service
- `CoverageConfig` - Coverage enforcement

### Service-Specific Test Utilities Needed
- **identity**: User factory, token factory, MFA helpers
- **commerce**: Order factory, payment factory, delivery factory
- **catalog**: Restaurant factory, menu factory, search helpers
- **engagement**: Post factory, notification factory, AI mock helpers
- **notification**: Template renderer, channel mocks
- **tenant**: Tenant factory, onboarding helpers

## Quality Gates

### SonarQube Quality Gate
- Coverage >= 100%
- Branch Coverage >= 100%
- Duplicated Lines < 3%
- Maintainability Rating >= A
- Reliability Rating >= A
- Security Rating >= A

### Build Pipeline
1. Code compiles
2. All unit tests pass
3. All integration tests pass
4. Coverage >= 100%
4. SonarQube quality gate passes
5. No critical vulnerabilities
6. No blocker issues

## Risk Mitigation

### High Risk Areas
1. **Cross-service dependencies** - Use testcontainers for isolation
2. **Database migrations** - Test with real PostgreSQL
3. **Kafka message flows** - Test with real Kafka
4. **Cache invalidation** - Test with real Redis
5. **Distributed transactions** - Test saga patterns

### Mitigation Strategies
1. Use testcontainers for all external dependencies
2. Run tests in parallel with proper isolation
3. Use unique database schemas per test
4. Clean up resources in test teardown
5. Use fixed ports for testcontainers

## Timeline Summary

| Week | Focus | Deliverable |
|------|-------|-------------|
| 1 | Foundation Services | identity, commerce, platform-lib tests |
| 2 | Core Services | auth, gateway, identity expansion |
| 3 | Business Services | catalog, commerce, engagement |
| 4 | Supporting Services | admin, notification, tenant |
| 5 | Integration | Cross-service, E2E, performance |
| 6 | SonarQube | Pipeline, quality gates, enforcement |

## Success Criteria

- [ ] All 10 services have 100% test coverage
- [ ] All platform packages have >90% coverage
- [ ] SonarQube quality gate passes
- [ ] CI/CD pipeline enforces 100% coverage
- [ ] All integration tests pass
- [ ] E2E tests cover critical user journeys
- [ ] Performance benchmarks established
- [ ] Documentation complete

---

**Note**: This is a living document. Update as implementation progresses.
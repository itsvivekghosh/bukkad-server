# 100% Test Coverage Implementation Plan

## Current Coverage Baseline

| Module | Coverage | Status |
|--------|----------|--------|
| platform | ~20% | Partial |
| services/admin | ~15% | Partial |
| services/auth | ~10% | Low |
| services/catalog | ~15% | Partial |
| services/commerce | ~5% | Very Low |
| services/engagement | ~2% | Very Low |
| services/gateway | ~5% | Low |
| services/identity | ~2% | Very Low |
| services/notification | ~0% | None |
| services/platform-lib | 0% | None |
| services/tenant | ~5% | Low |
| gen/go | 0% | None |

**Target: 100% coverage for all modules**

## Test Implementation Strategy

### Phase 1: Platform Libraries (Foundation)
Priority: HIGH - Used by all services

| Package | Current | Target | Files to Test |
|---------|---------|--------|---------------|
| platform/validation | 0% | 100% | validator.go |
| platform/redis | 0% | 100% | redis.go |
| platform/kafka | 0% | 100% | kafka.go |
| platform/cache | 0% | 100% | cache.go, invalidation.go |
| platform/pool | 0% | 100% | pool.go |
| platform/scheduler | 0% | 100% | scheduler.go |
| platform/secrets | 0% | 100% | secrets.go |
| platform/storage | 0% | 100% | storage.go |
| platform/resilience | 0% | 100% | circuitbreaker, retry, timeout |
| platform/errors | 0% | 100% | errors.go |
| platform/security | 0% | 100% | security.go |
| platform/config | 0% | 100% | config.go |
| platform/observability | 0% | 100% | tracing, metrics |
| platform/kafka | 0% | 100% | producer, consumer |
| platform/database | 0% | 100% | pool.go, migrations |
| platform/cache/invalidation | 0% | 100% | invalidation.go |

### Phase 2: Core Services (High Business Value)

#### 1. Identity Service (Critical - Auth Foundation)
| Package | Files to Test |
|---------|---------------|
| internal/service | user_service, totp_service, rsa_signing_keys, platform_service, affiliate_service |
| internal/repository | user_repo, refresh_token_repo, api_key_repo, tenant_repo, compliance_repo, jwt_repo |
| internal/handler | auth_handler, customer_handler, customer_self_handler, customer_account_handler, affiliate_handler, jwks_handler, key_rotation_handler, tenant_handler, platform_handler, compliance_handler, user_handler |

#### 2. Auth Service (Critical - Authentication)
| Package | Files to Test |
|---------|---------------|
| internal/domain/service | auth_service, token_service, email_service, mfa_service |
| internal/repository | user_repo, token_repo, session_repo, mfa_repo, favorite_repo, address_repo |
| internal/handler | auth_handler (HTTP + gRPC) |
| internal/infrastructure | postgres, redis, kafka |

#### 3. Gateway Service (Critical - Entry Point)
| Package | Files to Test |
|---------|---------------|
| internal/middleware | all middleware (cache, auth, rate_limit, tracing, etc.) |
| internal/routes | routes.go, routes_rewrite.go, upstream_env.go |
| internal/handler | gateway_handler.go |
| internal/sse | relay.go |
| internal/redis | client.go |

#### 3. Catalog Service
| Package | Files to Test |
|---------|---------------|
| internal/handler | catalog_handler.go |
| internal/middleware | all middleware |
| internal/repository | all repositories |
| internal/service | catalog_service.go |

### Phase 3: Business Services

#### Commerce Service
| Package | Files to Test |
|---------|---------------|
| internal/handler/order | order.go, extended.go, grouporder.go, subscription.go |
| internal/handler/payment | payment.go |
| internal/handler/delivery | delivery.go |
| internal/service | order_service, payment_service, delivery_service |
| internal/outbox | outbox.go |

#### Engagement Service
| Package | Files to Test |
|---------|---------------|
| internal/controller | all controllers |
| internal/service | ai/, live/, notification/ |
| internal/repository | all repositories |

#### Admin Service
| Package | Files to Test |
|---------|---------------|
| internal/handler | all handlers |
| internal/service | admin_service, analytics, sla, rbac, featureflag |
| internal/middleware | middleware |

#### Engagement Service
| Package | Files to Test |
|---------|---------------|
| internal/controller | all controllers |
| internal/service | all services |

#### Notification Service
| Package | Files to Test |
|---------|---------------|
| internal/handler | notification_handler.go |
| internal/service | notification_service.go |
| internal/channel | all channels (email, sms, push, webhook, resilient) |
| internal/template | engine.go |
| internal/consumer | notification_consumer.go |

#### Tenant Service
| Package | Files to Test |
|---------|---------------|
| internal/handler/grpc | tenant_handler.go |
| internal/handler/http | tenant_handler.go |
| internal/domain/service | tenant_service.go |
| internal/domain/repository | all repos |

#### Notification Service
| Package | Files to Test |
|---------|---------------|
| internal/handler | notification_handler.go |
| internal/service | notification_service.go |

#### Platform-lib
| Package | Files to Test |
|---------|---------------|
| cmd/api | main.go |

## Test Implementation Standards

### Unit Test Structure
```go
// PackageName: <package_name>
// File: <file>_test.go
// Coverage: 100% target

package <package>

import (
    "testing"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/mock"
    "github.com/bhukkad/platform/testutil"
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
5. **Integration** - Database, Redis, Kafka interactions (using testcontainers)

### Mock Strategy
- Use `testify/mock` for external dependencies
- Database: Use testcontainers with real PostgreSQL
- Redis: Use testcontainers with real Redis
- Kafka: Use testcontainers with real Kafka
- External APIs: Mock with httpmock or similar

### Coverage Requirements
- **Statements**: 100%
- **Branches**: 100%
- **Functions**: 100%
- **Lines**: 100%

## Implementation Order

### Week 1: Platform Libraries (Foundation)
1. platform/validation - 100%
2. platform/redis - 100%
3. platform/cache - 100%
4. platform/kafka - 100%
5. platform/database - 100%
6. platform/resilience - 100%
7. platform/secrets - 100%
8. platform/storage - 100%
9. platform/errors - 100%
10. platform/security - 100%
11. platform/config - 100%
12. platform/observability - 100%
13. platform/validation - 100%
14. platform/auth - 100%

### Week 2: Core Services
1. Identity Service - 100%
2. Auth Service - 100%
3. Gateway Service - 100%

### Week 3: Business Services
1. Catalog Service - 100%
2. Commerce Service - 100%
3. Engagement Service - 100%
4. Admin Service - 100%
5. Notification Service - 100%
5. Tenant Service - 100%

### Week 4: Integration & E2E
1. Integration tests for all services
2. E2E tests for critical flows
3. Performance benchmarks
6. SonarQube pipeline integration

## SonarQube Configuration

```yaml
# sonar-project.properties
sonar.projectKey=bhukkad
sonar.projectName=Bhukkad Backend
sonar.sources=.
sonar.tests=.
sonar.go.coverage.reportPaths=coverage.out
sonar.go.tests.reportPaths=test-report.xml
sonar.coverage.exclusions=**/*_test.go,**/mocks/**,**/mocks/**
sonar.coverage.minimum=100
sonar.coverage.branch.minimum=100
sonar.qualitygate.wait=true
```

## CI/CD Pipeline Integration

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
    - name: SonarQube Scan
      uses: SonarSource/sonarqube-scan-action@v3
      env:
        SONAR_TOKEN: ${{ secrets.SONAR_TOKEN }}
```

## Next Steps

1. Start with platform/validation - fix and add tests
2. Create test utilities in platform/testutil
3. Implement platform/redis tests
4. Implement platform/cache tests
5. Implement platform/kafka tests
6. Move to identity service tests
6. Then auth service tests
6. Then gateway service tests
6. Then business services
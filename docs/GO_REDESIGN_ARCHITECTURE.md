# Go Services Redesign Architecture Document

## Overview

This document outlines the complete redesign of the Bhukkad backend services from Java/Spring Boot to Go, leveraging GORM for ORM, gRPC for inter-service communication, Maxwell for CDC (Change Data Capture), and optimized concurrency patterns.

---

## 1. Target Architecture

### 1.1 Service Decomposition

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                              API Gateway (Go)                                │
│                    (gRPC-Gateway / REST + WebSocket)                        │
└─────────────────────────────────────────────────────────────────────────────┘
                                        │
        ┌───────────────┬───────────────┼───────────────┬───────────────┐
        ▼               ▼               ▼               ▼               ▼
┌───────────────┐ ┌───────────────┐ ┌───────────────┐ ┌───────────────┐ ┌───────────────┐
│   Auth Svc    │ │  Catalog Svc  │ │ Commerce Svc  │ │  Admin Svc    │ │ Notification  │
│   (gRPC)      │ │   (gRPC)      │ │   (gRPC)      │ │   (gRPC)      │ │    Svc        │
└───────────────┘ └───────────────┘ └───────────────┘ └───────────────┘ └───────────────┘
        │               │               │               │               │
        └───────────────┴───────────────┴───────────────┴───────────────┘
                                        │
                        ┌───────────────┴───────────────┐
                        ▼                               ▼
               ┌───────────────┐               ┌───────────────┐
               │  PostgreSQL   │               │    Redis      │
               │  (Primary)    │               │  (Cache/Queue)│
               └───────────────┘               └───────────────┘
                        │                               │
                        ▼                               ▼
               ┌───────────────┐               ┌───────────────┐
               │   Maxwell     │               │  Kafka/NATS   │
               │   (CDC)       │               │  (Event Bus)  │
               └───────────────┘               └───────────────┘
```

### 1.2 Technology Stack

| Layer | Technology | Version | Purpose |
|-------|------------|---------|---------|
| Language | Go | 1.22+ | Core services |
| Web Framework | Gin / gRPC-Gateway | Latest | HTTP/gRPC server |
| ORM | GORM | v2 | Database abstraction |
| Database | PostgreSQL | 16+ | Primary data store |
| Cache | Redis | 7+ | Caching, rate limiting, sorted sets |
| Message Queue | NATS JetStream / Kafka | Latest | Event streaming |
| CDC | Maxwell | Latest | MySQL/PostgreSQL binlog → Kafka |
| Service Mesh | gRPC + Protobuf | Latest | Inter-service communication |
| Observability | OpenTelemetry + Prometheus + Grafana | Latest | Metrics, traces, logs |
| Config | Viper + Consul/etcd | Latest | Configuration management |
| Testing | Testify + Ginkgo + Gomega | Latest | Unit/Integration tests |

---

## 2. Project Structure

### 2.1 Repository Layout (Monorepo)

```
backend-server/
├── api/                          # Shared Protobuf definitions
│   ├── proto/
│   │   ├── common/
│   │   │   ├── v1/
│   │   │   │   ├── common.proto
│   │   │   │   ├── pagination.proto
│   │   │   │   └── errors.proto
│   │   ├── auth/
│   │   │   └── v1/auth.proto
│   │   ├── catalog/
│   │   │   └── v1/catalog.proto
│   │   ├── commerce/
│   │   │   └── v1/commerce.proto
│   │   ├── admin/
│   │   │   └── v1/admin.proto
│   │   └── notification/
│   │       └── v1/notification.proto
│   ├── go.mod
│   └── Makefile                  # buf generate, protolint
│
├── services/                     # Individual microservices
│   ├── auth/
│   │   ├── cmd/
│   │   │   └── server/
│   │   │       ├── main.go
│   │   │       ├── wire.go       # Wire dependency injection
│   │   │       └── wire_gen.go
│   │   ├── internal/
│   │   │   ├── config/
│   │   │   │   └── config.go
│   │   │   ├── domain/
│   │   │   │   ├── entity/
│   │   │   │   │   ├── user.go
│   │   │   │   │   ├── role.go
│   │   │   │   │   ├── tenant.go
│   │   │   │   │   └── session.go
│   │   │   │   ├── repository/
│   │   │   │   │   ├── user_repository.go
│   │   │   │   │   ├── role_repository.go
│   │   │   │   │   ├── tenant_repository.go
│   │   │   │   │   └── session_repository.go
│   │   │   │   ├── service/
│   │   │   │   │   ├── auth_service.go
│   │   │   │   │   ├── token_service.go
│   │   │   │   │   ├── tenant_service.go
│   │   │   │   │   └── mfa_service.go
│   │   │   │   └── valueobject/
│   │   │   │       ├── email.go
│   │   │   │       ├── password.go
│   │   │   │       └── token.go
│   │   │   ├── handler/
│   │   │   │   ├── grpc/
│   │   │   │   │   ├── auth_handler.go
│   │   │   │   │   └── tenant_handler.go
│   │   │   │   └── http/
│   │   │   │       ├── auth_handler.go
│   │   │   │       └── middleware/
│   │   │   ├── infrastructure/
│   │   │   │   ├── database/
│   │   │   │   │   ├── postgres.go
│   │   │   │   │   └── migrations/
│   │   │   │   ├── cache/
│   │   │   │   │   └── redis.go
│   │   │   │   ├── messaging/
│   │   │   │   │   ├── nats_client.go
│   │   │   │   │   └── event_publisher.go
│   │   │   │   └── grpc/
│   │   │   │       ├── client.go
│   │   │   │       └── interceptor/
│   │   │   └── pkg/
│   │   │       ├── errors/
│   │   │       ├── logger/
│   │   │       ├── metrics/
│   │   │       ├── tracing/
│   │   │       └── validator/
│   │   ├── test/
│   │   │   ├── unit/
│   │   │   │   ├── service/
│   │   │   │   ├── repository/
│   │   │   │   └── handler/
│   │   │   ├── integration/
│   │   │   │   ├── database_test.go
│   │   │   │   ├── grpc_test.go
│   │   │   │   └── http_test.go
│   │   │   └── contract/
│   │   │       └── pact_test.go
│   │   ├── docker/
│   │   │   ├── Dockerfile
│   │   │   └── docker-compose.yml
│   │   ├── go.mod
│   │   ├── go.sum
│   │   └── Makefile
│   │
│   ├── catalog/
│   │   ├── cmd/server/...
│   │   ├── internal/...
│   │   ├── test/...
│   │   └── ...
│   │
│   ├── commerce/
│   │   ├── cmd/server/...
│   │   ├── internal/...
│   │   ├── test/...
│   │   └── ...
│   │
│   ├── admin/
│   │   ├── cmd/server/...
│   │   ├── internal/...
│   │   ├── test/...
│   │   └── ...
│   │
│   ├── notification/
│   │   ├── cmd/server/...
│   │   ├── internal/...
│   │   ├── test/...
│   │   └── ...
│   │
│   └── gateway/
│       ├── cmd/server/...
│       ├── internal/...
│       ├── test/...
│       └── ...
│
├── platform/                     # Shared platform libraries
│   ├── pkg/
│   │   ├── database/
│   │   │   ├── gormx/
│   │   │   │   ├── plugin/
│   │   │   │   │   ├── tenant.go          # Multi-tenant GORM plugin
│   │   │   │   │   ├── soft_delete.go
│   │   │   │   │   ├── audit.go
│   │   │   │   │   └── optimizer.go
│   │   │   │   ├── repository/
│   │   │   │   │   ├── base_repository.go
│   │   │   │   │   └── transaction.go
│   │   │   │   └── migration/
│   │   │   │       └── migrator.go
│   │   │   └── redis/
│   │   │       ├── client.go
│   │   │       ├── locker.go
│   │   │       ├── ratelimiter/
│   │   │       │   ├── sliding_window.go
│   │   │       │   └── token_bucket.go
│   │   │       └── sortedset/
│   │   │           └── metering.go        # Tenant metering with rolling windows
│   │   ├── grpc/
│   │   │   ├── interceptor/
│   │   │   │   ├── auth.go
│   │   │   │   ├── tenant.go              # Tenant context propagation
│   │   │   │   ├── logging.go
│   │   │   │   ├── metrics.go
│   │   │   │   ├── retry.go
│   │   │   │   └── circuitbreaker.go
│   │   │   ├── client/
│   │   │   │   └── pool.go
│   │   │   └── server/
│   │   │       └── options.go
│   │   ├── messaging/
│   │   │   ├── nats/
│   │   │   │   ├── publisher.go
│   │   │   │   ├── subscriber.go
│   │   │   │   ├── jetstream.go
│   │   │   │   └── consumer.go
│   │   │   ├── kafka/
│   │   │   │   ├── producer.go
│   │   │   │   └── consumer.go
│   │   │   └── event/
│   │   │       ├── envelope.go
│   │   │       └── serializer.go
│   │   ├── auth/
│   │   │   ├── jwt/
│   │   │   │   ├── parser.go
│   │   │   │   ├── claims.go
│   │   │   │   └── key_manager.go
│   │   │   ├── oauth2/
│   │   │   └── session/
│   │   ├── config/
│   │   │   ├── loader.go
│   │   │   ├── validator.go
│   │   │   └── watcher.go
│   │   ├── observability/
│   │   │   ├── logging/
│   │   │   │   └── zap.go
│   │   │   ├── metrics/
│   │   │   │   └── prometheus.go
│   │   │   └── tracing/
│   │   │       └── otel.go
│   │   └── errors/
│   │       ├── error.go
│   │       └── codes.go
│   ├── go.mod
│   └── go.sum
│
├── deployments/
│   ├── kubernetes/
│   │   ├── base/
│   │   │   ├── namespace.yaml
│   │   │   ├── network-policy.yaml
│   │   │   └── rbac.yaml
│   │   ├── services/
│   │   │   ├── auth/
│   │   │   ├── catalog/
│   │   │   ├── commerce/
│   │   │   ├── admin/
│   │   │   ├── notification/
│   │   │   └── gateway/
│   │   ├── platform/
│   │   │   ├── postgresql/
│   │   │   ├── redis/
│   │   │   ├── nats/
│   │   │   ├── kafka/
│   │   │   └── maxwell/
│   │   └── overlays/
│   │       ├── dev/
│   │       ├── staging/
│   │       └── prod/
│   ├── docker-compose.yml
│   └── helm/
│
├── scripts/
│   ├── generate-proto.sh
│   ├── generate-wire.sh
│   ├── migrate.sh
│   ├── test-all.sh
│   └── benchmark.sh
│
├── docs/
│   ├── architecture/
│   │   ├── GO_REDESIGN_ARCHITECTURE.md    # This file
│   │   ├── DATABASE_DESIGN.md
│   │   ├── API_DESIGN.md
│   │   ├── EVENT_CATALOG.md
│   │   └── SECURITY_MODEL.md
│   ├── api/
│   └── runbooks/
│
├── go.work                         # Go workspace for monorepo
├── Makefile                        # Root makefile
├── buf.yaml                        # Protobuf config
├── buf.gen.yaml                    # Protobuf generation config
└── README.md
```

---

## 3. Domain-Driven Design Implementation

### 3.1 Entity Design (GORM Models)

Each entity in its own file with proper GORM tags, indexes, and constraints.

```go
// services/auth/internal/domain/entity/user.go
package entity

import (
    "time"
    "github.com/google/uuid"
    "gorm.io/gorm"
    "github.com/bhukkad/platform/pkg/database/gormx"
)

// User represents a user in the system
type User struct {
    gormx.BaseModel                    // Embeds ID, CreatedAt, UpdatedAt, DeletedAt
    Email           Email              `gorm:"type:varchar(255);uniqueIndex:idx_user_email_tenant;not null" json:"email"`
    PasswordHash    string             `gorm:"column:password_hash;type:varchar(255);not null" json:"-"`
    FirstName       string             `gorm:"type:varchar(100);not null" json:"first_name"`
    LastName        string             `gorm:"type:varchar(100);not null" json:"last_name"`
    Phone           *string            `gorm:"type:varchar(20);uniqueIndex:idx_user_phone_tenant" json:"phone,omitempty"`
    AvatarURL       *string            `gorm:"type:varchar(500)" json:"avatar_url,omitempty"`
    IsActive        bool               `gorm:"default:true;not null" json:"is_active"`
    IsVerified      bool               `gorm:"default:false;not null" json:"is_verified"`
    LastLoginAt     *time.Time         `gorm:"column:last_login_at" json:"last_login_at,omitempty"`
    TenantID        uuid.UUID          `gorm:"type:uuid;not null;index:idx_user_tenant" json:"tenant_id"`
    Roles           []*Role            `gorm:"many2many:user_roles;joinForeignKey:UserID;joinReferences:RoleID" json:"roles,omitempty"`
    Sessions        []*Session         `gorm:"foreignKey:UserID" json:"-"`
    
    // Multi-tenancy: GORM plugin auto-filters by TenantID
}

// TableName specifies the table name
func (User) TableName() string {
    return "users"
}

// BeforeCreate hook
func (u *User) BeforeCreate(tx *gorm.DB) error {
    if u.ID == uuid.Nil {
        u.ID = uuid.New()
    }
    return nil
}
```

```go
// services/auth/internal/domain/entity/tenant.go
package entity

import (
    "time"
    "github.com/google/uuid"
    "gorm.io/gorm"
    "github.com/bhukkad/platform/pkg/database/gormx"
)

type TenantStatus string

const (
    TenantStatusPending   TenantStatus = "pending"
    TenantStatusActive    TenantStatus = "active"
    TenantStatusSuspended TenantStatus = "suspended"
    TenantStatusDeleted   TenantStatus = "deleted"
)

type Tenant struct {
    gormx.BaseModel
    Name            string         `gorm:"type:varchar(255);not null;index:idx_tenant_name" json:"name"`
    Slug            string         `gorm:"type:varchar(100);uniqueIndex:idx_tenant_slug;not null" json:"slug"`
    Domain          *string        `gorm:"type:varchar(255);uniqueIndex:idx_tenant_domain" json:"domain,omitempty"`
    LogoURL         *string        `gorm:"type:varchar(500)" json:"logo_url,omitempty"`
    Status          TenantStatus   `gorm:"type:varchar(20);default:'pending';not null;index:idx_tenant_status" json:"status"`
    Settings        JSONMap        `gorm:"type:jsonb;default:'{}'" json:"settings"`
    FeatureFlags    JSONMap        `gorm:"type:jsonb;default:'{}'" json:"feature_flags"`
    BillingEmail    *string        `gorm:"type:varchar(255)" json:"billing_email,omitempty"`
    TrialEndsAt     *time.Time     `gorm:"column:trial_ends_at" json:"trial_ends_at,omitempty"`
    SubscriptionID  *string        `gorm:"type:varchar(100)" json:"subscription_id,omitempty"`
    OwnerID         uuid.UUID      `gorm:"type:uuid;not null;index:idx_tenant_owner" json:"owner_id"`
    Users           []*User        `gorm:"foreignKey:TenantID" json:"-"`
}

// TableName specifies the table name
func (Tenant) TableName() string {
    return "tenants"
}
```

```go
// platform/pkg/database/gormx/base_model.go
package gormx

import (
    "time"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type BaseModel struct {
    ID        uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
    CreatedAt time.Time      `gorm:"autoCreateTime;not null;index" json:"created_at"`
    UpdatedAt time.Time      `gorm:"autoUpdateTime;not null" json:"updated_at"`
    DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
```

### 3.2 Repository Pattern (GORM-based)

```go
// services/auth/internal/domain/repository/user_repository.go
package repository

import (
    "context"
    "github.com/bhukkad/services/auth/internal/domain/entity"
    "github.com/bhukkad/platform/pkg/database/gormx"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type UserRepository interface {
    gormx.Repository[entity.User]
    FindByEmail(ctx context.Context, email string) (*entity.User, error)
    FindByPhone(ctx context.Context, phone string) (*entity.User, error)
    FindByTenant(ctx context.Context, tenantID uuid.UUID, opts ...gormx.QueryOption) ([]*entity.User, error)
    ExistsByEmail(ctx context.Context, email string, excludeID *uuid.UUID) (bool, error)
    UpdateLastLogin(ctx context.Context, userID uuid.UUID) error
    FindWithRoles(ctx context.Context, id uuid.UUID) (*entity.User, error)
}

type userRepository struct {
    *gormx.BaseRepository[entity.User]
    db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
    return &userRepository{
        BaseRepository: gormx.NewBaseRepository[entity.User](db),
        db:             db,
    }
}

func (r *userRepository) FindByEmail(ctx context.Context, email string) (*entity.User, error) {
    var user entity.User
    err := r.db.WithContext(ctx).
        Where("email = ?", email).
        First(&user).Error
    if err != nil {
        return nil, gormx.HandleError(err)
    }
    return &user, nil
}

func (r *userRepository) FindByPhone(ctx context.Context, phone string) (*entity.User, error) {
    var user entity.User
    err := r.db.WithContext(ctx).
        Where("phone = ?", phone).
        First(&user).Error
    if err != nil {
        return nil, gormx.HandleError(err)
    }
    return &user, nil
}

func (r *userRepository) FindByTenant(ctx context.Context, tenantID uuid.UUID, opts ...gormx.QueryOption) ([]*entity.User, error) {
    query := r.db.WithContext(ctx).Where("tenant_id = ?", tenantID)
    for _, opt := range opts {
        query = opt(query)
    }
    var users []*entity.User
    err := query.Find(&users).Error
    return users, gormx.HandleError(err)
}

func (r *userRepository) ExistsByEmail(ctx context.Context, email string, excludeID *uuid.UUID) (bool, error) {
    query := r.db.WithContext(ctx).Model(&entity.User{}).Where("email = ?", email)
    if excludeID != nil {
        query = query.Where("id != ?", *excludeID)
    }
    var count int64
    err := query.Count(&count).Error
    return count > 0, gormx.HandleError(err)
}

func (r *userRepository) UpdateLastLogin(ctx context.Context, userID uuid.UUID) error {
    return r.db.WithContext(ctx).
        Model(&entity.User{}).
        Where("id = ?", userID).
        Update("last_login_at", gorm.Expr("NOW()")).Error
}

func (r *userRepository) FindWithRoles(ctx context.Context, id uuid.UUID) (*entity.User, error) {
    var user entity.User
    err := r.db.WithContext(ctx).
        Preload("Roles").
        First(&user, "id = ?", id).Error
    return &user, gormx.HandleError(err)
}
```

### 3.3 Service Layer (Business Logic)

```go
// services/auth/internal/domain/service/auth_service.go
package service

import (
    "context"
    "errors"
    "time"
    "github.com/bhukkad/services/auth/internal/domain/entity"
    "github.com/bhukkad/services/auth/internal/domain/repository"
    "github.com/bhukkad/platform/pkg/auth/jwt"
    "github.com/bhukkad/platform/pkg/errors"
    "github.com/google/uuid"
    "golang.org/x/crypto/bcrypt"
)

type AuthService interface {
    Register(ctx context.Context, req *RegisterRequest) (*AuthResponse, error)
    Login(ctx context.Context, req *LoginRequest) (*AuthResponse, error)
    RefreshToken(ctx context.Context, refreshToken string) (*TokenPair, error)
    RevokeToken(ctx context.Context, token string) error
    VerifyEmail(ctx context.Context, token string) error
    RequestPasswordReset(ctx context.Context, email string) error
    ResetPassword(ctx context.Context, token, newPassword string) error
    EnableMFA(ctx context.Context, userID uuid.UUID) (*MFASetup, error)
    VerifyMFA(ctx context.Context, userID uuid.UUID, code string) error
}

type authService struct {
    userRepo     repository.UserRepository
    tenantRepo   repository.TenantRepository
    sessionRepo  repository.SessionRepository
    tokenSvc     jwt.TokenService
    emailSvc     EmailService
    config       *Config
}

func NewAuthService(
    userRepo repository.UserRepository,
    tenantRepo repository.TenantRepository,
    sessionRepo repository.SessionRepository,
    tokenSvc jwt.TokenService,
    emailSvc EmailService,
    config *Config,
) AuthService {
    return &authService{
        userRepo:    userRepo,
        tenantRepo:  tenantRepo,
        sessionRepo: sessionRepo,
        tokenSvc:    tokenSvc,
        emailSvc:    emailSvc,
        config:      config,
    }
}

func (s *authService) Register(ctx context.Context, req *RegisterRequest) (*AuthResponse, error) {
    // Check if user exists
    exists, err := s.userRepo.ExistsByEmail(ctx, req.Email, nil)
    if err != nil {
        return nil, err
    }
    if exists {
        return nil, errors.ErrUserAlreadyExists
    }

    // Hash password
    hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
    if err != nil {
        return nil, errors.ErrInternal.Wrap(err)
    }

    // Create tenant if not exists (for self-signup)
    var tenant *entity.Tenant
    if req.TenantSlug != "" {
        tenant, err = s.tenantRepo.FindBySlug(ctx, req.TenantSlug)
        if err != nil {
            return nil, errors.ErrTenantNotFound
        }
    } else {
        tenant = &entity.Tenant{
            Name:        req.TenantName,
            Slug:        generateSlug(req.TenantName),
            Status:      entity.TenantStatusPending,
            OwnerID:     uuid.Nil, // Will be set after user creation
            Settings:    entity.DefaultTenantSettings(),
            FeatureFlags: entity.DefaultFeatureFlags(),
        }
        if err := s.tenantRepo.Create(ctx, tenant); err != nil {
            return nil, err
        }
    }

    // Create user
    user := &entity.User{
        Email:        req.Email,
        PasswordHash: string(hashedPassword),
        FirstName:    req.FirstName,
        LastName:     req.LastName,
        Phone:        req.Phone,
        TenantID:     tenant.ID,
        IsActive:     true,
        IsVerified:   false,
    }

    if err := s.userRepo.Create(ctx, user); err != nil {
        return nil, err
    }

    // Update tenant owner
    tenant.OwnerID = user.ID
    if err := s.tenantRepo.Update(ctx, tenant); err != nil {
        return nil, err
    }

    // Assign default role
    if err := s.assignDefaultRole(ctx, user.ID, tenant.ID); err != nil {
        return nil, err
    }

    // Send verification email
    go s.sendVerificationEmail(user)

    // Generate tokens
    return s.generateAuthResponse(ctx, user, tenant)
}

func (s *authService) Login(ctx context.Context, req *LoginRequest) (*AuthResponse, error) {
    user, err := s.userRepo.FindByEmail(ctx, req.Email)
    if err != nil {
        if errors.IsNotFound(err) {
            return nil, errors.ErrInvalidCredentials
        }
        return nil, err
    }

    if !user.IsActive {
        return nil, errors.ErrAccountDisabled
    }

    if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
        return nil, errors.ErrInvalidCredentials
    }

    // Check MFA if enabled
    if user.MFAEnabled && !req.MFACode.Valid {
        return nil, errors.ErrMFARequired
    }

    if user.MFAEnabled && req.MFACode.Valid {
        if err := s.verifyMFA(user, req.MFACode.String); err != nil {
            return nil, errors.ErrInvalidMFACode
        }
    }

    // Update last login
    go s.userRepo.UpdateLastLogin(context.Background(), user.ID)

    tenant, err := s.tenantRepo.FindByID(ctx, user.TenantID)
    if err != nil {
        return nil, err
    }

    return s.generateAuthResponse(ctx, user, tenant)
}

func (s *authService) generateAuthResponse(ctx context.Context, user *entity.User, tenant *entity.Tenant) (*AuthResponse, error) {
    accessToken, refreshToken, err := s.tokenSvc.GenerateTokenPair(&jwt.Claims{
        UserID:    user.ID,
        TenantID:  tenant.ID,
        Email:     user.Email,
        Roles:     user.GetRoleNames(),
        Permissions: user.GetPermissions(),
    })
    if err != nil {
        return nil, err
    }

    // Store session
    session := &entity.Session{
        UserID:       user.ID,
        TenantID:     tenant.ID,
        AccessToken:  accessToken,
        RefreshToken: refreshToken,
        ExpiresAt:    time.Now().Add(s.config.AccessTokenTTL),
        UserAgent:    getUserAgent(ctx),
        IPAddress:    getClientIP(ctx),
    }
    if err := s.sessionRepo.Create(ctx, session); err != nil {
        return nil, err
    }

    return &AuthResponse{
        User:         user.ToDTO(),
        Tenant:       tenant.ToDTO(),
        AccessToken:  accessToken,
        RefreshToken: refreshToken,
        ExpiresIn:    int64(s.config.AccessTokenTTL.Seconds()),
    }, nil
}
```

---

## 4. Multi-Tenancy Implementation

### 4.1 GORM Tenant Plugin

```go
// platform/pkg/database/gormx/plugin/tenant.go
package plugin

import (
    "context"
    "github.com/google/uuid"
    "gorm.io/gorm"
    "gorm.io/gorm/clause"
)

type tenantContextKey string

const TenantContextKey tenantContextKey = "tenant_id"

type TenantPlugin struct{}

func (p *TenantPlugin) Name() string {
    return "tenant"
}

func (p *TenantPlugin) Initialize(db *gorm.DB) error {
    // Register callbacks for multi-tenancy
    db.Callback().Create().Before("gorm:create").Register("tenant:before_create", p.beforeCreate)
    db.Callback().Query().Before("gorm:query").Register("tenant:before_query", p.beforeQuery)
    db.Callback().Update().Before("gorm:update").Register("tenant:before_update", p.beforeUpdate)
    db.Callback().Delete().Before("gorm:delete").Register("tenant:before_delete", p.beforeDelete)
    db.Callback().Row().Before("gorm:row").Register("tenant:before_row", p.beforeQuery)
    db.Callback().Raw().Before("gorm:raw").Register("tenant:before_raw", p.beforeQuery)
    return nil
}

func (p *TenantPlugin) beforeCreate(db *gorm.DB) {
    tenantID := GetTenantID(db.Statement.Context)
    if tenantID != uuid.Nil {
        // Auto-set tenant_id on create
        if field := db.Statement.Schema.LookUpField("TenantID"); field != nil {
            if _, isZero := field.ValueOf(db.Statement.Context, db.Statement.ReflectValue); isZero {
                db.Statement.SetColumn("tenant_id", tenantID)
            }
        }
    }
}

func (p *TenantPlugin) beforeQuery(db *gorm.DB) {
    tenantID := GetTenantID(db.Statement.Context)
    if tenantID != uuid.Nil {
        // Auto-add tenant filter to all queries
        db.Statement.AddClause(clause.Where{Exprs: []clause.Expression{
            clause.Eq{Column: "tenant_id", Value: tenantID},
        }})
    }
}

func (p *TenantPlugin) beforeUpdate(db *gorm.DB) {
    p.beforeQuery(db)
    // Prevent tenant_id changes
    if db.Statement.Changed("TenantID") {
        db.Statement.AddError(ErrTenantIDImmutable)
    }
}

func (p *TenantPlugin) beforeDelete(db *gorm.DB) {
    p.beforeQuery(db)
}

func GetTenantID(ctx context.Context) uuid.UUID {
    if ctx == nil {
        return uuid.Nil
    }
    if val := ctx.Value(TenantContextKey); val != nil {
        if tid, ok := val.(uuid.UUID); ok {
            return tid
        }
    }
    return uuid.Nil
}

func WithTenantID(ctx context.Context, tenantID uuid.UUID) context.Context {
    return context.WithValue(ctx, TenantContextKey, tenantID)
}
```

### 4.2 Tenant Context Middleware (HTTP/gRPC)

```go
// platform/pkg/grpc/interceptor/tenant.go
package interceptor

import (
    "context"
    "google.golang.org/grpc"
    "google.golang.org/grpc/codes"
    "google.golang.org/grpc/metadata"
    "google.golang.org/grpc/status"
    "github.com/google/uuid"
    "github.com/bhukkad/platform/pkg/database/gormx/plugin"
)

const TenantHeader = "x-tenant-id"

func TenantInterceptor() grpc.UnaryServerInterceptor {
    return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
        md, ok := metadata.FromIncomingContext(ctx)
        if !ok {
            return nil, status.Error(codes.Unauthenticated, "missing metadata")
        }

        tenantIDs := md.Get(TenantHeader)
        if len(tenantIDs) == 0 {
            // Try to extract from JWT claims
            if claims := getClaimsFromContext(ctx); claims != nil {
                if claims.TenantID != uuid.Nil {
                    ctx = plugin.WithTenantID(ctx, claims.TenantID)
                    return handler(ctx, req)
                }
            }
            return nil, status.Error(codes.Unauthenticated, "tenant context required")
        }

        tenantID, err := uuid.Parse(tenantIDs[0])
        if err != nil {
            return nil, status.Error(codes.InvalidArgument, "invalid tenant ID")
        }

        ctx = plugin.WithTenantID(ctx, tenantID)
        return handler(ctx, req)
    }
}

func TenantStreamInterceptor() grpc.StreamServerInterceptor {
    return func(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
        ctx := ss.Context()
        md, ok := metadata.FromIncomingContext(ctx)
        if !ok {
            return status.Error(codes.Unauthenticated, "missing metadata")
        }

        tenantIDs := md.Get(TenantHeader)
        if len(tenantIDs) == 0 {
            return status.Error(codes.Unauthenticated, "tenant context required")
        }

        tenantID, err := uuid.Parse(tenantIDs[0])
        if err != nil {
            return status.Error(codes.InvalidArgument, "invalid tenant ID")
        }

        ctx = plugin.WithTenantID(ctx, tenantID)
        wrapped := &wrappedStream{ServerStream: ss, ctx: ctx}
        return handler(srv, wrapped)
    }
}

type wrappedStream struct {
    grpc.ServerStream
    ctx context.Context
}

func (w *wrappedStream) Context() context.Context {
    return w.ctx
}
```

---

## 5. gRPC Service Definitions

### 5.1 Auth Service Proto

```protobuf
// api/proto/auth/v1/auth.proto
syntax = "proto3";

package bhukkad.auth.v1;

option go_package = "github.com/bhukkad/api/gen/go/auth/v1;authv1";

import "google/protobuf/timestamp.proto";
import "google/protobuf/empty.proto";
import "api/proto/common/v1/common.proto";

service AuthService {
  // Authentication
  rpc Register(RegisterRequest) returns (AuthResponse);
  rpc Login(LoginRequest) returns (AuthResponse);
  rpc RefreshToken(RefreshTokenRequest) returns (TokenPair);
  rpc Logout(LogoutRequest) returns (google.protobuf.Empty);
  rpc RevokeAllSessions(RevokeAllSessionsRequest) returns (google.protobuf.Empty);

  // Email verification
  rpc VerifyEmail(VerifyEmailRequest) returns (google.protobuf.Empty);
  rpc ResendVerification(ResendVerificationRequest) returns (google.protobuf.Empty);

  // Password reset
  rpc RequestPasswordReset(RequestPasswordResetRequest) returns (google.protobuf.Empty);
  rpc ResetPassword(ResetPasswordRequest) returns (google.protobuf.Empty);

  // MFA
  rpc EnableMFA(EnableMFARequest) returns (MFASetup);
  rpc VerifyMFA(VerifyMFARequest) returns (google.protobuf.Empty);
  rpc DisableMFA(DisableMFARequest) returns (google.protobuf.Empty);

  // Session management
  rpc ListSessions(ListSessionsRequest) returns (ListSessionsResponse);
  rpc RevokeSession(RevokeSessionRequest) returns (google.protobuf.Empty);

  // Token validation (for gateway)
  rpc ValidateToken(ValidateTokenRequest) returns (ValidateTokenResponse);
  rpc IntrospectToken(IntrospectTokenRequest) returns (IntrospectTokenResponse);
}

// Messages
message RegisterRequest {
  string email = 1;
  string password = 2;
  string first_name = 3;
  string last_name = 4;
  string phone = 5;
  string tenant_name = 6;
  string tenant_slug = 7;
}

message LoginRequest {
  string email = 1;
  string password = 2;
  string mfa_code = 3;
  bool remember_me = 4;
}

message AuthResponse {
  User user = 1;
  Tenant tenant = 2;
  string access_token = 3;
  string refresh_token = 4;
  int64 expires_in = 5;
}

message TokenPair {
  string access_token = 1;
  string refresh_token = 2;
  int64 expires_in = 3;
}

message User {
  string id = 1;
  string email = 2;
  string first_name = 3;
  string last_name = 4;
  string phone = 5;
  string avatar_url = 6;
  bool is_active = 7;
  bool is_verified = 8;
  bool mfa_enabled = 9;
  google.protobuf.Timestamp last_login_at = 10;
  google.protobuf.Timestamp created_at = 11;
  repeated string roles = 12;
  repeated string permissions = 13;
}

message Tenant {
  string id = 1;
  string name = 2;
  string slug = 3;
  string domain = 4;
  string logo_url = 5;
  string status = 6;
  map<string, string> settings = 7;
  map<string, string> feature_flags = 8;
  google.protobuf.Timestamp trial_ends_at = 9;
  string subscription_id = 10;
}
```

---

## 6. Maxwell CDC Integration

### 6.1 Maxwell Configuration

```yaml
# deployments/docker-compose.yml (maxwell section)
maxwell:
  image: zendesk/maxwell:latest
  environment:
    - MYSQL_HOST=postgresql  # or use postgres-maxwell fork
    - MYSQL_USER=maxwell
    - MYSQL_PASSWORD=${MAXWELL_PASSWORD}
    - PRODUCER=kafka
    - KAFKA_BOOTSTRAP_SERVERS=kafka:9092
    - KAFKA_TOPIC=maxwell
    - CONFIG_FILE=/etc/maxwell/config.properties
  volumes:
    - ./maxwell/config.properties:/etc/maxwell/config.properties
  depends_on:
    - postgresql
    - kafka
```

```properties
# deployments/maxwell/config.properties
host=postgresql
user=maxwell
password=${MAXWELL_PASSWORD}
producer=kafka
kafka.bootstrap.servers=kafka:9092
kafka.topic=maxwell
kafka.partition_by=table
kafka_partition_by=table
binlog_position_file=/tmp/maxwell.position
exclude_databases=mysql,performance_schema,information_schema
include_tables=*.users,*.tenants,*.orders,*.products,*.restaurants
```

### 6.2 CDC Event Consumer

```go
// platform/pkg/messaging/kafka/consumer.go
package kafka

import (
    "context"
    "encoding/json"
    "github.com/segmentio/kafka-go"
    "github.com/bhukkad/platform/pkg/messaging/event"
    "go.uber.org/zap"
)

type MaxwellEvent struct {
    Database string          `json:"database"`
    Table    string          `json:"table"`
    Type     string          `json:"type"` // insert, update, delete
    Timestamp int64          `json:"ts"`
    XID      int             `json:"xid"`
    Commit   bool            `json:"commit"`
    Data     json.RawMessage `json:"data"`
    Old      json.RawMessage `json:"old,omitempty"`
}

type CDCHandler func(ctx context.Context, evt *event.DomainEvent) error

type MaxwellConsumer struct {
    reader  *kafka.Reader
    handlers map[string]CDCHandler
    logger  *zap.Logger
}

func NewMaxwellConsumer(brokers []string, topic, groupID string, logger *zap.Logger) *MaxwellConsumer {
    reader := kafka.NewReader(kafka.ReaderConfig{
        Brokers:        brokers,
        Topic:          topic,
        GroupID:        groupID,
        MinBytes:       10e3,
        MaxBytes:       10e6,
        CommitInterval: time.Second,
        StartOffset:    kafka.LastOffset,
    })
    return &MaxwellConsumer{
        reader:   reader,
        handlers: make(map[string]CDCHandler),
        logger:   logger,
    }
}

func (c *MaxwellConsumer) RegisterHandler(table string, handler CDCHandler) {
    c.handlers[table] = handler
}

func (c *MaxwellConsumer) Start(ctx context.Context) error {
    for {
        select {
        case <-ctx.Done():
            return c.reader.Close()
        default:
            msg, err := c.reader.FetchMessage(ctx)
            if err != nil {
                c.logger.Error("failed to fetch message", zap.Error(err))
                continue
            }

            var maxwellEvt MaxwellEvent
            if err := json.Unmarshal(msg.Value, &maxwellEvt); err != nil {
                c.logger.Error("failed to unmarshal maxwell event", zap.Error(err))
                c.reader.CommitMessages(ctx, msg)
                continue
            }

            if !maxwellEvt.Commit {
                c.reader.CommitMessages(ctx, msg)
                continue
            }

            domainEvt := &event.DomainEvent{
                EventID:     generateEventID(),
                EventType:   maxwellEvt.Type,
                AggregateID: extractAggregateID(maxwellEvt),
                AggregateType: maxwellEvt.Table,
                Payload:     maxwellEvt.Data,
                OldPayload:  maxwellEvt.Old,
                Timestamp:   time.Unix(maxwellEvt.Timestamp, 0),
                Metadata: map[string]string{
                    "database": maxwellEvt.Database,
                    "table":    maxwellEvt.Table,
                    "xid":      strconv.Itoa(maxwellEvt.XID),
                },
            }

            if handler, ok := c.handlers[maxwellEvt.Table]; ok {
                if err := handler(ctx, domainEvt); err != nil {
                    c.logger.Error("handler error", zap.Error(err), zap.String("table", maxwellEvt.Table))
                    // Don't commit - will retry
                    continue
                }
            }

            if err := c.reader.CommitMessages(ctx, msg); err != nil {
                c.logger.Error("failed to commit message", zap.Error(err))
            }
        }
    }
}
```

---

## 7. Concurrency & Threading Patterns

### 7.1 Worker Pool for Background Jobs

```go
// platform/pkg/worker/pool.go
package worker

import (
    "context"
    "runtime"
    "sync"
    "sync/atomic"
)

type Job func(ctx context.Context) error

type WorkerPool struct {
    workers    int
    jobQueue   chan Job
    wg         sync.WaitGroup
    stopped    atomic.Bool
    activeJobs atomic.Int64
}

func NewWorkerPool(workers int, queueSize int) *WorkerPool {
    if workers <= 0 {
        workers = runtime.NumCPU() * 2
    }
    return &WorkerPool{
        workers:  workers,
        jobQueue: make(chan Job, queueSize),
    }
}

func (p *WorkerPool) Start(ctx context.Context) {
    for i := 0; i < p.workers; i++ {
        p.wg.Add(1)
        go p.worker(ctx, i)
    }
}

func (p *WorkerPool) worker(ctx context.Context, id int) {
    defer p.wg.Done()
    for {
        select {
        case <-ctx.Done():
            return
        case job, ok := <-p.jobQueue:
            if !ok {
                return
            }
            p.activeJobs.Add(1)
            if err := job(ctx); err != nil {
                // Log error but continue
            }
            p.activeJobs.Add(-1)
        }
    }
}

func (p *WorkerPool) Submit(job Job) error {
    if p.stopped.Load() {
        return ErrPoolStopped
    }
    select {
    case p.jobQueue <- job:
        return nil
    default:
        return ErrQueueFull
    }
}

func (p *WorkerPool) SubmitWait(ctx context.Context, job Job) error {
    select {
    case <-ctx.Done():
        return ctx.Err()
    case p.jobQueue <- job:
        return nil
    }
}

func (p *WorkerPool) Stop() {
    p.stopped.Store(true)
    close(p.jobQueue)
    p.wg.Wait()
}

func (p *WorkerPool) ActiveJobs() int64 {
    return p.activeJobs.Load()
}
```

### 7.2 Async Processing with Context Propagation

```go
// services/auth/internal/domain/service/async.go
package service

import (
    "context"
    "github.com/bhukkad/platform/pkg/worker"
    "github.com/bhukkad/platform/pkg/database/gormx/plugin"
    "github.com/google/uuid"
)

func (s *authService) sendVerificationEmail(user *entity.User) {
    // Submit to worker pool with tenant context
    ctx := plugin.WithTenantID(context.Background(), user.TenantID)
    
    s.workerPool.Submit(func(ctx context.Context) error {
        return s.emailSvc.SendVerificationEmail(ctx, user.Email, user.ID)
    })
}

func (s *authService) processPasswordReset(ctx context.Context, user *entity.User) {
    // Use context with timeout for external API calls
    ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
    defer cancel()

    s.workerPool.SubmitWait(ctx, func(ctx context.Context) error {
        return s.emailSvc.SendPasswordResetEmail(ctx, user.Email, token)
    })
}
```

### 7.3 Database Connection Pooling

```go
// platform/pkg/database/postgres.go
package database

import (
    "context"
    "time"
    "gorm.io/driver/postgres"
    "gorm.io/gorm"
    "gorm.io/gorm/logger"
    "github.com/bhukkad/platform/pkg/database/gormx/plugin"
)

type PostgresConfig struct {
    Host            string
    Port            int
    User            string
    Password        string
    Database        string
    SSLMode         string
    MaxOpenConns    int
    MaxIdleConns    int
    ConnMaxLifetime time.Duration
    ConnMaxIdleTime time.Duration
    LogLevel        logger.LogLevel
}

func NewPostgresDB(cfg *PostgresConfig) (*gorm.DB, error) {
    dsn := buildDSN(cfg)
    
    db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
        Logger: logger.Default.LogMode(cfg.LogLevel),
        NowFunc: func() time.Time {
            return time.Now().UTC()
        },
        PrepareStmt: true,
        SkipDefaultTransaction: true,
    })
    if err != nil {
        return nil, err
    }

    sqlDB, err := db.DB()
    if err != nil {
        return nil, err
    }

    sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
    sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
    sqlDB.SetConnMaxLifetime(cfg.ConnMaxLifetime)
    sqlDB.SetConnMaxIdleTime(cfg.ConnMaxIdleTime)

    // Register tenant plugin
    if err := db.Use(&plugin.TenantPlugin{}); err != nil {
        return nil, err
    }

    // Register other plugins
    db.Use(&plugin.SoftDeletePlugin{})
    db.Use(&plugin.AuditPlugin{})
    db.Use(&plugin.OptimizerPlugin{})

    // Health check
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()
    if err := sqlDB.PingContext(ctx); err != nil {
        return nil, err
    }

    return db, nil
}
```

---

## 8. Redis-Based Tenant Metering

### 8.1 Rolling Window Metering

```go
// platform/pkg/database/redis/sortedset/metering.go
package sortedset

import (
    "context"
    "strconv"
    "time"
    "github.com/redis/go-redis/v9"
    "github.com/google/uuid"
)

type MeteringService struct {
    client *redis.Client
}

func NewMeteringService(client *redis.Client) *MeteringService {
    return &MeteringService{client: client}
}

func (s *MeteringService) Increment(ctx context.Context, tenantID uuid.UUID, metric string, count int64, window time.Duration) error {
    now := time.Now().UnixMilli()
    windowStart := now - window.Milliseconds()
    key := s.buildKey(tenantID, metric)

    pipe := s.client.Pipeline()
    // Add current count with timestamp as score
    pipe.ZAdd(ctx, key, redis.Z{Score: float64(now), Member: strconv.FormatInt(count, 10)})
    // Remove expired entries
    pipe.ZRemRangeByScore(ctx, key, "0", strconv.FormatInt(windowStart, 10))
    // Set expiry on key
    pipe.Expire(ctx, key, window+time.Minute)
    _, err := pipe.Exec(ctx)
    return err
}

func (s *MeteringService) GetCurrentUsage(ctx context.Context, tenantID uuid.UUID, metric string, window time.Duration) (int64, error) {
    now := time.Now().UnixMilli()
    windowStart := now - window.Milliseconds()
    key := s.buildKey(tenantID, metric)

    result, err := s.client.ZRangeByScore(ctx, key, &redis.ZRangeBy{
        Min: strconv.FormatInt(windowStart, 10),
        Max: strconv.FormatInt(now, 10),
    }).Result()
    if err != nil {
        return 0, err
    }

    var total int64
    for _, member := range result {
        if val, err := strconv.ParseInt(member, 10, 64); err == nil {
            total += val
        }
    }
    return total, nil
}

func (s *MeteringService) GetUsageSeries(ctx context.Context, tenantID uuid.UUID, metric string, window time.Duration, buckets int) ([]BucketUsage, error) {
    now := time.Now().UnixMilli()
    windowStart := now - window.Milliseconds()
    bucketSize := window.Milliseconds() / int64(buckets)
    key := s.buildKey(tenantID, metric)

    results, err := s.client.ZRangeByScoreWithScores(ctx, key, &redis.ZRangeBy{
        Min: strconv.FormatInt(windowStart, 10),
        Max: strconv.FormatInt(now, 10),
    }).Result()
    if err != nil {
        return nil, err
    }

    bucketsMap := make(map[int64]int64)
    for _, z := range results {
        timestamp := int64(z.Score)
        bucketIndex := (timestamp - windowStart) / bucketSize
        if bucketIndex >= 0 && bucketIndex < int64(buckets) {
            if val, err := strconv.ParseInt(z.Member.(string), 10, 64); err == nil {
                bucketsMap[bucketIndex] += val
            }
        }
    }

    series := make([]BucketUsage, buckets)
    for i := 0; i < buckets; i++ {
        series[i] = BucketUsage{
            Timestamp: windowStart + int64(i)*bucketSize,
            Count:     bucketsMap[int64(i)],
        }
    }
    return series, nil
}

func (s *MeteringService) CheckQuota(ctx context.Context, tenantID uuid.UUID, metric string, limit int64, window time.Duration) (bool, int64, error) {
    current, err := s.GetCurrentUsage(ctx, tenantID, metric, window)
    if err != nil {
        return false, 0, err
    }
    return current < limit, current, nil
}

func (s *MeteringService) buildKey(tenantID uuid.UUID, metric string) string {
    return "metering:" + tenantID.String() + ":" + metric
}

type BucketUsage struct {
    Timestamp int64 `json:"timestamp"`
    Count     int64 `json:"count"`
}
```

### 8.2 Billing Webhook Integration

```go
// services/admin/internal/domain/service/billing_service.go
package service

import (
    "context"
    "encoding/json"
    "time"
    "github.com/bhukkad/services/admin/internal/domain/entity"
    "github.com/bhukkad/services/admin/internal/domain/repository"
    "github.com/bhukkad/platform/pkg/database/redis/sortedset"
    "github.com/bhukkad/platform/pkg/messaging/nats"
    "github.com/google/uuid"
)

type BillingService interface {
    RecordUsage(ctx context.Context, req *RecordUsageRequest) error
    GetUsageReport(ctx context.Context, tenantID uuid.UUID, period Period) (*UsageReport, error)
    ProcessBillingCycle(ctx context.Context) error
    HandleWebhook(ctx context.Context, payload []byte) error
}

type billingService struct {
    tenantRepo    repository.TenantRepository
    meteringSvc   *sortedset.MeteringService
    natsClient    *nats.Client
    webhookSecret string
}

func (s *billingService) RecordUsage(ctx context.Context, req *RecordUsageRequest) error {
    tenant, err := s.tenantRepo.FindByID(ctx, req.TenantID)
    if err != nil {
        return err
    }

    if tenant.Status != entity.TenantStatusActive {
        return ErrTenantNotActive
    }

    // Increment metering
    if err := s.meteringSvc.Increment(ctx, req.TenantID, req.Metric, req.Count, req.Window); err != nil {
        return err
    }

    // Check quota
    quota := s.getQuotaForMetric(tenant, req.Metric)
    if quota > 0 {
        exceeded, current, err := s.meteringSvc.CheckQuota(ctx, req.TenantID, req.Metric, quota, req.Window)
        if err != nil {
            return err
        }
        if exceeded {
            // Emit quota exceeded event
            s.emitQuotaExceededEvent(ctx, tenant.ID, req.Metric, current, quota)
        }
    }

    return nil
}

func (s *billingService) ProcessBillingCycle(ctx context.Context) error {
    tenants, err := s.tenantRepo.FindActiveForBilling(ctx)
    if err != nil {
        return err
    }

    for _, tenant := range tenants {
        usage, err := s.collectTenantUsage(ctx, tenant.ID)
        if err != nil {
            continue // Log and continue
        }

        invoice := s.generateInvoice(tenant, usage)
        
        // Publish billing event for async processing
        event := &BillingEvent{
            TenantID:   tenant.ID,
            InvoiceID:  invoice.ID,
            Amount:     invoice.Total,
            Currency:   invoice.Currency,
            Period:     invoice.Period,
            Usage:      usage,
            Timestamp:  time.Now(),
        }
        
        if err := s.natsClient.Publish(ctx, "billing.invoice.generated", event); err != nil {
            // Log error
        }
    }
    return nil
}

func (s *billingService) HandleWebhook(ctx context.Context, payload []byte) error {
    var webhook BillingWebhook
    if err := json.Unmarshal(payload, &webhook); err != nil {
        return err
    }

    // Verify signature
    if !s.verifyWebhookSignature(payload, webhook.Signature) {
        return ErrInvalidSignature
    }

    switch webhook.Type {
    case "invoice.payment_succeeded":
        return s.handlePaymentSucceeded(ctx, webhook)
    case "invoice.payment_failed":
        return s.handlePaymentFailed(ctx, webhook)
    case "subscription.updated":
        return s.handleSubscriptionUpdated(ctx, webhook)
    case "subscription.cancelled":
        return s.handleSubscriptionCancelled(ctx, webhook)
    }
    return nil
}
```

---

## 9. Testing Strategy

### 9.1 Unit Test Structure

```go
// services/auth/test/unit/service/auth_service_test.go
package service_test

import (
    "context"
    "testing"
    "github.com/bhukkad/services/auth/internal/domain/entity"
    "github.com/bhukkad/services/auth/internal/domain/service"
    "github.com/bhukkad/services/auth/test/mocks"
    "github.com/google/uuid"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/mock"
    "golang.org/x/crypto/bcrypt"
)

func TestAuthService_Register(t *testing.T) {
    tests := []struct{
        name        string
        req         *service.RegisterRequest
        setupMocks  func(*mocks.UserRepository, *mocks.TenantRepository, *mocks.EmailService)
        wantErr     bool
        checkResult func(*testing.T, *service.AuthResponse)
    }{
        {
            name: "successful registration with new tenant",
            req: &service.RegisterRequest{
                Email:      "test@example.com",
                Password:   "SecurePass123!",
                FirstName:  "John",
                LastName:   "Doe",
                TenantName: "Acme Corp",
            },
            setupMocks: func(userRepo, tenantRepo, emailSvc *mocks.Mock) {
                userRepo.On("ExistsByEmail", mock.Anything, "test@example.com", (*uuid.UUID)(nil)).
                    Return(false, nil)
                tenantRepo.On("Create", mock.Anything, mock.AnythingOfType("*entity.Tenant")).
                    Return(nil)
                userRepo.On("Create", mock.Anything, mock.AnythingOfType("*entity.User")).
                    Run(func(args mock.Arguments) {
                        user := args.Get(1).(*entity.User)
                        user.ID = uuid.New()
                    }).
                    Return(nil)
                tenantRepo.On("Update", mock.Anything, mock.AnythingOfType("*entity.Tenant")).
                    Return(nil)
            },
            wantErr: false,
            checkResult: func(t *testing.T, resp *service.AuthResponse) {
                assert.NotNil(t, resp)
                assert.NotEmpty(t, resp.AccessToken)
                assert.NotEmpty(t, resp.RefreshToken)
                assert.Equal(t, "test@example.com", resp.User.Email)
            },
        },
        {
            name: "duplicate email returns error",
            req: &service.RegisterRequest{
                Email:      "existing@example.com",
                Password:   "SecurePass123!",
                FirstName:  "John",
                LastName:   "Doe",
            },
            setupMocks: func(userRepo, tenantRepo, emailSvc *mocks.Mock) {
                userRepo.On("ExistsByEmail", mock.Anything, "existing@example.com", (*uuid.UUID)(nil)).
                    Return(true, nil)
            },
            wantErr: true,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            userRepo := mocks.NewUserRepository(t)
            tenantRepo := mocks.NewTenantRepository(t)
            emailSvc := mocks.NewEmailService(t)
            tokenSvc := mocks.NewTokenService(t)

            if tt.setupMocks != nil {
                tt.setupMocks(userRepo, tenantRepo, emailSvc)
            }

            svc := service.NewAuthService(userRepo, tenantRepo, nil, tokenSvc, emailSvc, &Config{})
            
            resp, err := svc.Register(context.Background(), tt.req)
            
            if tt.wantErr {
                assert.Error(t, err)
            } else {
                assert.NoError(t, err)
                if tt.checkResult != nil {
                    tt.checkResult(t, resp)
                }
            }
            
            userRepo.AssertExpectations(t)
            tenantRepo.AssertExpectations(t)
        })
    }
}
```

### 9.2 Integration Tests with Testcontainers

```go
// services/auth/test/integration/database_test.go
package integration

import (
    "context"
    "testing"
    "time"
    "github.com/bhukkad/services/auth/internal/domain/entity"
    "github.com/bhukkad/services/auth/internal/domain/repository"
    "github.com/google/uuid"
    "github.com/stretchr/testify/require"
    "github.com/testcontainers/testcontainers-go"
    "github.com/testcontainers/testcontainers-go/modules/postgres"
    "gorm.io/driver/postgres"
    "gorm.io/gorm"
)

func SetupTestDB(t *testing.T) (*gorm.DB, func()) {
    ctx := context.Background()
    
    pgContainer, err := postgres.Run(ctx,
        "postgres:16-alpine",
        postgres.WithDatabase("testdb"),
        postgres.WithUsername("test"),
        postgres.WithPassword("test"),
        testcontainers.WithWaitStrategy(
            wait.ForLog("database system is ready to accept connections").
                WithOccurrence(2).
                WithStartupTimeout(30*time.Second)),
    )
    require.NoError(t, err)

    dsn, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
    require.NoError(t, err)

    db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
    require.NoError(t, err)

    // Run migrations
    require.NoError(t, db.AutoMigrate(
        &entity.User{},
        &entity.Tenant{},
        &entity.Role{},
        &entity.Session{},
    ))

    cleanup := func() {
        pgContainer.Terminate(ctx)
    }

    return db, cleanup
}

func TestUserRepository_Integration(t *testing.T) {
    db, cleanup := SetupTestDB(t)
    defer cleanup()

    repo := repository.NewUserRepository(db)
    ctx := context.Background()
    tenantID := uuid.New()

    t.Run("Create and Find", func(t *testing.T) {
        user := &entity.User{
            Email:       "integration@test.com",
            PasswordHash: "hashed",
            FirstName:   "Integration",
            LastName:    "Test",
            TenantID:    tenantID,
            IsActive:    true,
        }

        require.NoError(t, repo.Create(ctx, user))
        require.NotEqual(t, uuid.Nil, user.ID)

        found, err := repo.FindByEmail(ctx, "integration@test.com")
        require.NoError(t, err)
        require.Equal(t, user.Email, found.Email)
        require.Equal(t, user.TenantID, found.TenantID)
    })

    t.Run("Tenant Isolation", func(t *testing.T) {
        otherTenant := uuid.New()
        
        user1 := &entity.User{
            Email:       "tenant1@test.com",
            PasswordHash: "hashed",
            FirstName:   "User",
            LastName:    "One",
            TenantID:    tenantID,
            IsActive:    true,
        }
        user2 := &entity.User{
            Email:       "tenant2@test.com",
            PasswordHash: "hashed",
            FirstName:   "User",
            LastName:    "Two",
            TenantID:    otherTenant,
            IsActive:    true,
        }

        require.NoError(t, repo.Create(ctx, user1))
        require.NoError(t, repo.Create(ctx, user2))

        // With tenant context, should only find user1
        ctxWithTenant := plugin.WithTenantID(ctx, tenantID)
        users, err := repo.FindByTenant(ctxWithTenant, tenantID)
        require.NoError(t, err)
        require.Len(t, users, 1)
        require.Equal(t, user1.Email, users[0].Email)
    })
}
```

### 9.3 gRPC Contract Tests

```go
// services/auth/test/contract/grpc_test.go
package contract

import (
    "context"
    "testing"
    "github.com/bhukkad/api/gen/go/auth/v1"
    "github.com/stretchr/testify/require"
    "google.golang.org/grpc"
    "google.golang.org/grpc/test/bufconn"
)

const bufSize = 1024 * 1024

var lis *bufconn.Listener

func bufDialer(context.Context, string) (net.Conn, error) {
    return lis.Dial()
}

func TestAuthService_Contract(t *testing.T) {
    lis = bufconn.Listen(bufSize)
    s := grpc.NewServer()
    
    // Register service with test implementation
    authv1.RegisterAuthServiceServer(s, &testAuthServer{})
    
    go func() {
        if err := s.Serve(lis); err != nil {
            t.Logf("server error: %v", err)
        }
    }()
    defer s.Stop()

    conn, err := grpc.DialContext(context.Background(), "",
        grpc.WithContextDialer(bufDialer),
        grpc.WithInsecure(),
    )
    require.NoError(t, err)
    defer conn.Close()

    client := authv1.NewAuthServiceClient(conn)

    t.Run("Register", func(t *testing.T) {
        resp, err := client.Register(context.Background(), &authv1.RegisterRequest{
            Email:      "contract@test.com",
            Password:   "SecurePass123!",
            FirstName:  "Contract",
            LastName:   "Test",
            TenantName: "Contract Tenant",
        })
        require.NoError(t, err)
        require.NotEmpty(t, resp.AccessToken)
        require.NotEmpty(t, resp.RefreshToken)
        require.Equal(t, "contract@test.com", resp.User.Email)
    })

    t.Run("Login", func(t *testing.T) {
        // First register
        _, err := client.Register(context.Background(), &authv1.RegisterRequest{
            Email:      "login@test.com",
            Password:   "SecurePass123!",
            FirstName:  "Login",
            LastName:   "Test",
        })
        require.NoError(t, err)

        // Then login
        resp, err := client.Login(context.Background(), &authv1.LoginRequest{
            Email:    "login@test.com",
            Password: "SecurePass123!",
        })
        require.NoError(t, err)
        require.NotEmpty(t, resp.AccessToken)
    })
}
```

---

## 10. Configuration Management

### 10.1 Service Configuration

```go
// services/auth/internal/config/config.go
package config

import (
    "time"
    "github.com/spf13/viper"
)

type Config struct {
    Server   ServerConfig
    Database DatabaseConfig
    Redis    RedisConfig
    JWT      JWTConfig
    Email    EmailConfig
    NATS     NATSConfig
    Metrics  MetricsConfig
    Tracing  TracingConfig
}

type ServerConfig struct {
    Host         string
    Port         int
    GRPCPort     int
    ReadTimeout  time.Duration
    WriteTimeout time.Duration
    IdleTimeout  time.Duration
}

type DatabaseConfig struct {
    Host            string
    Port            int
    User            string
    Password        string
    Database        string
    SSLMode         string
    MaxOpenConns    int
    MaxIdleConns    int
    ConnMaxLifetime time.Duration
    ConnMaxIdleTime time.Duration
    LogLevel        string
}

type JWTConfig struct {
    AccessTokenTTL  time.Duration
    RefreshTokenTTL time.Duration
    SigningKey      string
    Issuer          string
    Audience        string
}

func Load() (*Config, error) {
    viper.SetConfigName("config")
    viper.SetConfigType("yaml")
    viper.AddConfigPath(".")
    viper.AddConfigPath("./config")
    viper.AddConfigPath("/etc/auth-service")
    viper.AutomaticEnv()

    // Defaults
    setDefaults()

    if err := viper.ReadInConfig(); err != nil {
        if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
            return nil, err
        }
    }

    var cfg Config
    if err := viper.Unmarshal(&cfg); err != nil {
        return nil, err
    }

    return &cfg, nil
}

func setDefaults() {
    viper.SetDefault("server.host", "0.0.0.0")
    viper.SetDefault("server.port", 8080)
    viper.SetDefault("server.grpc_port", 9090)
    viper.SetDefault("database.max_open_conns", 25)
    viper.SetDefault("database.max_idle_conns", 5)
    viper.SetDefault("database.conn_max_lifetime", "30m")
    viper.SetDefault("jwt.access_token_ttl", "15m")
    viper.SetDefault("jwt.refresh_token_ttl", "168h")
}
```

---

## 11. Migration Strategy

### 11.1 Phased Migration Plan

| Phase | Services | Description | Timeline |
|-------|----------|-------------|----------|
| 1 | Platform libs | GORM plugins, gRPC interceptors, Redis utilities | Week 1-2 |
| 2 | Auth Service | Core authentication, multi-tenancy, sessions | Week 2-3 |
| 3 | Admin Service | Tenant onboarding, billing, metering, feature flags | Week 3-4 |
| 4 | Catalog Service | Products, categories, search (read-heavy) | Week 4-5 |
| 5 | Commerce Service | Orders, payments, delivery (write-heavy) | Week 5-7 |
| 6 | Notification Service | Email, SMS, push, in-app | Week 7-8 |
| 7 | Gateway | gRPC-Gateway, rate limiting, auth proxy | Week 8-9 |
| 8 | Integration | E2E tests, load testing, documentation | Week 9-10 |

### 11.2 Data Migration

```sql
-- migrations/001_initial_schema.sql
-- Run via GORM migrator or golang-migrate

-- Tenants table
CREATE TABLE tenants (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    slug VARCHAR(100) UNIQUE NOT NULL,
    domain VARCHAR(255) UNIQUE,
    logo_url VARCHAR(500),
    status VARCHAR(20) DEFAULT 'pending' NOT NULL,
    settings JSONB DEFAULT '{}',
    feature_flags JSONB DEFAULT '{}',
    billing_email VARCHAR(255),
    trial_ends_at TIMESTAMPTZ,
    subscription_id VARCHAR(100),
    owner_id UUID NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX idx_tenant_name ON tenants(name);
CREATE INDEX idx_tenant_status ON tenants(status);
CREATE INDEX idx_tenant_owner ON tenants(owner_id);

-- Users table
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email VARCHAR(255) NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    first_name VARCHAR(100) NOT NULL,
    last_name VARCHAR(100) NOT NULL,
    phone VARCHAR(20),
    avatar_url VARCHAR(500),
    is_active BOOLEAN DEFAULT true,
    is_verified BOOLEAN DEFAULT false,
    mfa_enabled BOOLEAN DEFAULT false,
    mfa_secret VARCHAR(255),
    last_login_at TIMESTAMPTZ,
    tenant_id UUID NOT NULL REFERENCES tenants(id),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX idx_user_email_tenant ON users(email, tenant_id) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX idx_user_phone_tenant ON users(phone, tenant_id) WHERE deleted_at IS NULL AND phone IS NOT NULL;
CREATE INDEX idx_user_tenant ON users(tenant_id);

-- Enable RLS for multi-tenancy
ALTER TABLE tenants ENABLE ROW LEVEL SECURITY;
ALTER TABLE users ENABLE ROW LEVEL SECURITY;

-- RLS Policies
CREATE POLICY tenant_isolation ON tenants
    USING (id = current_setting('app.current_tenant')::uuid);

CREATE POLICY tenant_isolation ON users
    USING (tenant_id = current_setting('app.current_tenant')::uuid);
```

---

## 12. Observability

### 12.1 Structured Logging

```go
// platform/pkg/observability/logging/zap.go
package logging

import (
    "context"
    "go.uber.org/zap"
    "go.uber.org/zap/zapcore"
    "github.com/google/uuid"
    "github.com/bhukkad/platform/pkg/database/gormx/plugin"
)

var (
    Logger *zap.Logger
    Sugar  *zap.SugaredLogger
)

func InitLogger(env string) error {
    var config zap.Config
    if env == "production" {
        config = zap.NewProductionConfig()
        config.EncoderConfig.TimeKey = "timestamp"
        config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
    } else {
        config = zap.NewDevelopmentConfig()
        config.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
    }
    
    config.DisableStacktrace = true
    config.Sampling = &zap.SamplingConfig{
        Initial:    100,
        Thereafter: 100,
    }

    logger, err := config.Build(zap.AddCallerSkip(1))
    if err != nil {
        return err
    }

    Logger = logger
    Sugar = logger.Sugar()
    return nil
}

func WithContext(ctx context.Context) *zap.Logger {
    fields := []zap.Field{}
    
    if traceID := getTraceID(ctx); traceID != "" {
        fields = append(fields, zap.String("trace_id", traceID))
    }
    
    if tenantID := plugin.GetTenantID(ctx); tenantID != uuid.Nil {
        fields = append(fields, zap.String("tenant_id", tenantID.String()))
    }
    
    if userID := getUserID(ctx); userID != uuid.Nil {
        fields = append(fields, zap.String("user_id", userID.String()))
    }

    if len(fields) > 0 {
        return Logger.With(fields...)
    }
    return Logger
}
```

### 12.2 Metrics (Prometheus)

```go
// platform/pkg/observability/metrics/prometheus.go
package metrics

import (
    "strconv"
    "time"
    "github.com/prometheus/client_golang/prometheus"
    "github.com/prometheus/client_golang/prometheus/promauto"
)

var (
    HTTPRequestsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
        Name: "http_requests_total",
        Help: "Total number of HTTP requests",
    }, []string{"service", "method", "path", "status"})

    HTTPRequestDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
        Name:    "http_request_duration_seconds",
        Help:    "HTTP request latency in seconds",
        Buckets: prometheus.DefBuckets,
    }, []string{"service", "method", "path"})

    GRPCRequestsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
        Name: "grpc_requests_total",
        Help: "Total number of gRPC requests",
    }, []string{"service", "method", "status"})

    GRPCRequestDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
        Name:    "grpc_request_duration_seconds",
        Help:    "gRPC request latency in seconds",
        Buckets: prometheus.DefBuckets,
    }, []string{"service", "method"})

    DatabaseQueryDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
        Name:    "database_query_duration_seconds",
        Help:    "Database query latency in seconds",
        Buckets: []float64{.005, .01, .025, .05, .1, .25, .5, 1},
    }, []string{"service", "operation", "table"})

    TenantMeteringGauge = promauto.NewGaugeVec(prometheus.GaugeOpts{
        Name: "tenant_metering_current",
        Help: "Current tenant usage for metering",
    }, []string{"tenant_id", "metric"})

    ActiveConnections = promauto.NewGaugeVec(prometheus.GaugeOpts{
        Name: "active_connections",
        Help: "Number of active connections",
    }, []string{"service", "type"}) // type: http, grpc, ws
)

func RecordHTTPRequest(service, method, path string, status int, duration time.Duration) {
    HTTPRequestsTotal.WithLabelValues(service, method, path, strconv.Itoa(status)).Inc()
    HTTPRequestDuration.WithLabelValues(service, method, path).Observe(duration.Seconds())
}

func RecordGRPCRequest(service, method string, status string, duration time.Duration) {
    GRPCRequestsTotal.WithLabelValues(service, method, status).Inc()
    GRPCRequestDuration.WithLabelValues(service, method).Observe(duration.Seconds())
}
```

---

## 13. Security Considerations

### 13.1 TLS Configuration

```go
// platform/pkg/grpc/server/options.go
package server

import (
    "crypto/tls"
    "crypto/x509"
    "google.golang.org/grpc"
    "google.golang.org/grpc/credentials"
    "os"
)

func WithTLS(certFile, keyFile, caFile string) grpc.ServerOption {
    cert, err := tls.LoadX509KeyPair(certFile, keyFile)
    if err != nil {
        panic(err)
    }

    caCert, err := os.ReadFile(caFile)
    if err != nil {
        panic(err)
    }

    caPool := x509.NewCertPool()
    caPool.AppendCertsFromPEM(caCert)

    config := &tls.Config{
        Certificates: []tls.Certificate{cert},
        ClientAuth:   tls.RequireAndVerifyClientCert,
        ClientCAs:    caPool,
        MinVersion:   tls.VersionTLS12,
        CipherSuites: []uint16{
            tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384,
            tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256,
        },
    }

    return grpc.Creds(credentials.NewTLS(config))
}
```

### 13.2 Rate Limiting

```go
// platform/pkg/database/redis/ratelimiter/sliding_window.go
package ratelimiter

import (
    "context"
    "time"
    "github.com/redis/go-redis/v9"
    "github.com/google/uuid"
)

type SlidingWindowLimiter struct {
    client *redis.Client
    limit  int
    window time.Duration
}

func NewSlidingWindowLimiter(client *redis.Client, limit int, window time.Duration) *SlidingWindowLimiter {
    return &SlidingWindowLimiter{
        client: client,
        limit:  limit,
        window: window,
    }
}

func (l *SlidingWindowLimiter) Allow(ctx context.Context, key string) (bool, int, error) {
    now := time.Now().UnixMilli()
    windowStart := now - l.window.Milliseconds()
    redisKey := "ratelimit:" + key

    pipe := l.client.Pipeline()
    pipe.ZRemRangeByScore(ctx, redisKey, "0", strconv.FormatInt(windowStart, 10))
    pipe.ZCard(ctx, redisKey)
    pipe.ZAdd(ctx, redisKey, redis.Z{Score: float64(now), Member: strconv.FormatInt(now, 10)})
    pipe.Expire(ctx, redisKey, l.window+time.Second)
    
    results, err := pipe.Exec(ctx)
    if err != nil {
        return false, 0, err
    }

    current := results[1].(*redis.IntCmd).Val()
    allowed := current < int64(l.limit)
    remaining := l.limit - int(current)
    if remaining < 0 {
        remaining = 0
    }

    return allowed, remaining, nil
}
```

---

## 14. Deployment

### 14.1 Kubernetes Deployment

```yaml
# deployments/kubernetes/services/auth/deployment.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: auth-service
  namespace: bhukkad
  labels:
    app: auth-service
    version: v1
spec:
  replicas: 3
  selector:
    matchLabels:
      app: auth-service
  template:
    metadata:
      labels:
        app: auth-service
        version: v1
      annotations:
        prometheus.io/scrape: "true"
        prometheus.io/port: "9090"
        prometheus.io/path: "/metrics"
    spec:
      containers:
      - name: auth-service
        image: bhukkad/auth-service:latest
        ports:
        - containerPort: 8080
          name: http
        - containerPort: 9090
          name: grpc
        - containerPort: 9091
          name: metrics
        env:
        - name: CONFIG_ENV
          value: "production"
        - name: DATABASE_PASSWORD
          valueFrom:
            secretKeyRef:
              name: auth-service-secrets
              key: database-password
        - name: JWT_SIGNING_KEY
          valueFrom:
            secretKeyRef:
              name: auth-service-secrets
              key: jwt-signing-key
        resources:
          requests:
            cpu: "250m"
            memory: "256Mi"
          limits:
            cpu: "1000m"
            memory: "1Gi"
        livenessProbe:
          httpGet:
            path: /health/live
            port: 8080
          initialDelaySeconds: 30
          periodSeconds: 10
        readinessProbe:
          httpGet:
            path: /health/ready
            port: 8080
          initialDelaySeconds: 5
          periodSeconds: 5
---
apiVersion: v1
kind: Service
metadata:
  name: auth-service
  namespace: bhukkad
spec:
  selector:
    app: auth-service
  ports:
  - name: http
    port: 80
    targetPort: 8080
  - name: grpc
    port: 9090
    targetPort: 9090
  - name: metrics
    port: 9091
    targetPort: 9091
```

---

## 15. Summary of Key Improvements

| Aspect | Current (Java) | Redesigned (Go) | Benefit |
|--------|----------------|-----------------|---------|
| **ORM** | Hibernate/JPA | GORM v2 | Simpler, faster, less boilerplate |
| **Inter-service** | REST/Feign | gRPC + Protobuf | Type-safe, 10x faster, streaming |
| **CDC** | Debezium | Maxwell | Lighter weight, PostgreSQL native |
| **Concurrency** | Thread pools | Goroutines + Worker pools | 100x lighter, millions of concurrent |
| **Metering** | Custom SQL | Redis Sorted Sets | O(log n), rolling windows native |
| **Config** | Spring Config | Viper + Consul | Dynamic, env-agnostic |
| **Observability** | Micrometer | OpenTelemetry + Prometheus | Unified, vendor-neutral |
| **Testing** | JUnit/Testcontainers | Testify/Ginkgo + Testcontainers | Faster, parallel, better DX |
| **Deployment** | Spring Boot JAR | Static binary + distroless | 50MB vs 300MB, faster startup |

---

## 16. Next Steps

1. **Approve Architecture** - Review and approve this design
2. **Setup Monorepo** - Initialize Go workspace, buf, wire
3. **Implement Platform Libs** - GORM plugins, gRPC interceptors, Redis utilities
4. **Migrate Services** - Follow phased migration plan
5. **CI/CD Pipeline** - GitHub Actions for build, test, deploy
6. **Load Testing** - k6 scripts for performance validation
7. **Documentation** - API docs, runbooks, architecture diagrams

---

*Document Version: 1.0*  
*Last Updated: 2026*  
*Author: Platform Engineering Team*
# Bhukkad Backend Services - 100K TPS Implementation Guide

> **Target**: 100,000 transactions per second with <50ms p99 latency  
> **Architecture**: Go (Fiber) microservices, PostgreSQL, Redis, Kafka  
> **Current State**: Functional but not optimized for scale  
> **Timeline**: 8 weeks (4 phases)

---

## Table of Contents

1. [Phase 0: Codebase Refactoring & Architecture Alignment (Week 0-1)](#phase-0-codebase-refactoring--architecture-alignment-week-0-1)
2. [Phase 1: Foundation - Critical Infrastructure (Week 1-2)](#phase-1-foundation---critical-infrastructure-week-1-2)
3. [Phase 2: Core Optimizations - Database & Cache (Week 3-4)](#phase-2-core-optimizations---database--cache-week-3-4)
4. [Phase 3: Security & Observability (Week 5-6)](#phase-3-security--observability-week-5-6)
5. [Phase 4: Advanced Features & Validation (Week 7-8)](#phase-4-advanced-features--validation-week-7-8)
5. [Appendix: Configuration Reference](#appendix-configuration-reference)
6. [Appendix: Rollback Procedures](#appendix-rollback-procedures)
7. [Appendix: Monitoring Dashboards](#appendix-monitoring-dashboards)

---

# Phase 0: Codebase Refactoring & Architecture Alignment (Week 0-1)

> **Goal**: Establish a clean, maintainable, and scalable codebase foundation before performance optimizations. This phase addresses technical debt, enforces consistency, and aligns the architecture with enterprise-grade patterns to enable rapid, safe iteration during subsequent optimization phases.

---

## 0.1 Code Modularization and Documentation

### Current State
- Several files exceed 500-2000+ lines (e.g., `services/gateway/internal/middleware/middleware.go` ~1800 lines, `services/catalog/internal/service/catalog_service.go` ~2400 lines)
- Inconsistent documentation practices; some files lack file-level descriptions, others have minimal inline comments
- Logic and purpose often implicit, requiring deep code reading to understand intent
- Large files mix multiple concerns (configuration, business logic, infrastructure)

### Target State
- **No file exceeds 400 lines** (hard limit enforced by CI)
- **Every file has a file-level header comment** describing purpose, responsibilities, and key dependencies
- **Line-by-line comments** for non-trivial logic explaining "why" not just "what"
- **Function-level documentation** with input/output contracts and error behavior
- Files split by single responsibility principle

### Implementation Steps

#### Step 0.1.1: Enforce File Size Limit via CI

**New File**: `.golangci.yml` (add to root)

```yaml
linters-settings:
  gocyclo:
    min-complexity: 15
  goconst:
    min-len: 3
    min-occurrences: 3
  lll:
    line-length: 120
  funlen:
    lines: 80
    statements: 40
  nestif:
    min-complexity: 4

linters:
  enable:
    - gocyclo
    - goconst
    - lll
    - funlen
    - nestif
    - gocritic
    - govet
    - staticcheck
    - errcheck
    - ineffassign
    - unused
    - misspell
    - prealloc
    - bodyclose
    - noctx
    - rowserrcheck
    - sqlclosecheck
    - errorlint
  disable:
    - gocognit  # Use gocyclo instead

issues:
  max-same-issues: 0
  max-per-linter: 0
  new: false
  exclude-rules:
    - path: _test\.go
      linters:
        - funlen
        - gocyclo
```

**Add to Makefile or CI pipeline**:
```makefile
.PHONY: lint
lint:
	golangci-lint run --timeout=5m ./...

.PHONY: check-file-size
check-file-size:
	@find . -name "*.go" -not -path "./vendor/*" -not -path "*/.git/*" | xargs wc -l | awk '$$1 > 400 {print "FILE TOO LONG:", $$2, "(" $$1 " lines)"}'

.PHONY: check-docs
check-docs:
	@go run ./tools/check-docs/main.go ./...
```

#### Step 0.1.2: File-Level Documentation Standard

**New File**: `docs/standards/file_documentation_standard.md`

```markdown
# File Documentation Standard

Every Go file MUST start with a header comment block:

```go
// Package <name> provides <one-sentence purpose>.
// 
// This file implements <specific responsibility>.
// 
// Key dependencies:
//   - <dep1>: <why needed>
//   - <dep2>: <why needed>
// 
// Concurrency: <thread-safe/not-thread-safe, synchronization strategy>
// Testing: <unit/integration test approach>
//
// Example usage:
//   svc := NewService(...)
//   result, err := svc.DoSomething(ctx, input)
```

**Function Documentation Standard**:

```go
// <FunctionName> <one-line summary>.
// 
// <Detailed description of what it does, side effects, and invariants>.
// 
// Parameters:
//   - ctx: <purpose, cancellation behavior>
//   - param: <constraints, validation rules>
// 
// Returns:
//   - result: <description, nil conditions>
//   - error: <specific error types, retryability>
// 
// Errors:
//   - ErrNotFound: <condition>
//   - ErrConflict: <condition>
// 
// Concurrency: <thread-safety guarantees>
// Example:
//   result, err := Service.Method(ctx, input)
```

**Inline Comment Standard**:
- Explain **WHY** not WHAT (the code shows what)
- Document invariants, assumptions, edge cases
- Reference related functions/types
- Mark TODOs with issue links: `// TODO(#123): explanation`

#### Step 0.1.3: Automated Documentation Checker

**New File**: `tools/check-docs/main.go`

```go
package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, ".", nil, parser.ParseComments)
	if err != nil {
		panic(err)
	}

	hasErrors := false
	for _, pkg := range pkgs {
		for _, file := range pkg.Files {
			if !hasFileHeader(file) {
				report(filepath.Base(filepath.Dir(file.Pos())), "Missing file-level header comment")
			}
			for _, decl := range file.Decls {
				if fn, ok := decl.(*ast.FuncDecl); ok && fn.Name.IsExported() {
					if fn.Doc == nil || len(fn.Doc.List) == 0 {
						report(fn.Name.Name, "Missing documentation for exported function")
					}
				}
			}
		}
	}
	if hasErrors {
		os.Exit(1)
	}
}

func hasFileHeader(file *ast.File) bool {
	if file.Doc == nil || len(file.Doc.List) == 0 {
		return false
	}
	// Check for required sections
	content := file.Doc.Text()
	required := []string{"Package", "Key dependencies", "Concurrency"}
	for _, req := range required {
		if !strings.Contains(content, req) {
			return false
		}
	}
	return true
}

func report(location, msg string) {
	println("DOC ERROR:", location, "-", msg)
}
```

**Add to CI**:
```yaml
# .github/workflows/docs-check.yml
name: Documentation Check
on: [push, pull_request]
jobs:
  docs:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
      - run: go run ./tools/check-docs/main.go ./...
```

#### Step 0.1.4: Refactor Large Files (Priority Order)

| File | Current Lines | Target Files | Strategy |
|------|---------------|--------------|----------|
| `services/gateway/internal/middleware/middleware.go` | ~1800 | 8 files | Split by middleware type |
| `services/catalog/internal/service/catalog_service.go` | ~2400 | 6 files | Split by domain (restaurant, menu, inventory, etc.) |
| `services/gateway/internal/middleware/middleware.go` | ~1800 | 8 files | Split by middleware type |
| `services/engagement/internal/service/engagement_service.go` | ~2000 | 7 files | Split by domain |
| `services/admin/internal/service/admin_service.go` | ~1500 | 5 files | Split by domain |

**Refactoring Pattern** (example for middleware):

```go
// BEFORE: middleware.go (1800 lines)
// AFTER: middleware/
//   rate_limit.go          // RateLimitConfig, NewRateLimitMiddleware
//   account_lockout.go     // AccountLockoutConfig, NewAccountLockoutMiddleware
//   cache.go               // CacheConfig, NewCacheMiddleware
//   feature_flags.go       // FeatureFlagConfig, NewFeatureFlagMiddleware
//   kill_switch.go         // KillSwitchConfig, NewKillSwitchMiddleware
//   sse_rewrite.go         // SSERewriteConfig, NewSSERewriteMiddleware
//   cookie_rewrite.go      // CookieRewriteConfig, NewCookieRewriteMiddleware
//   chain.go               // MiddlewareChain, NewMiddlewareChain, Apply()
```

---

## 0.2 Standardized Directory Structure

### Current State
- Inconsistent directory layouts across services
- Models, repositories, services mixed in `internal/`
- No naming conventions for files
- Controllers/handlers mixed with business logic

### Target State
```
services/
├── <service-name>/
│   ├── cmd/
│   │   └── api/
│   │       └── main.go                 # Entry point only
│   ├── internal/
│   │   ├── config/                     # Configuration structs & loading
│   │   │   ├── config.go
│   │   │   └── config_test.go
│   │   ├── models/                     # Domain models ONLY
│   │   │   ├── user.model.go
│   │   │   ├── restaurant.model.go
│   │   │   ├── order.model.go
│   │   │   └── ...
│   │   ├── repos/                      # Data access layer (repositories)
│   │   │   ├── user.repo.go
│   │   │   ├── restaurant.repo.go
│   │   │   ├── batch.repo.go           # Batch operations
│   │   │   ├── repo_interfaces.go      # Repository interfaces
│   │   │   └── ...
│   │   ├── services/                   # Business logic layer (services)
│   │   │   ├── user.service.go
│   │   │   ├── restaurant.service.go
│   │   │   ├── auth.service.go
│   │   │   └── ...
│   │   ├── controllers/                # HTTP handlers (controllers)
│   │   │   ├── user.controller.go
│   │   │   ├── restaurant.controller.go
│   │   │   ├── middleware/             # HTTP middleware
│   │   │   │   ├── auth.middleware.go
110: │   │   │   ├── rate_limit.middleware.go
│   │   │   ├── routes.go               # Route registration
│   │   │   └── ...
│   │   ├── dto/                        # Data Transfer Objects (request/response)
│   │   │   ├── request/
│   │   │   │   ├── create_user.request.go
│   │   │   │   └── ...
│   │   │   ├── response/
│   │   │   │   ├── user.response.go
│   │   │   │   └── ...
│   │   ├── events/                     # Event definitions & publishers
│   │   │   ├── events.go
│   │   │   └── publishers.go
│   │   └── di/                         # Dependency injection container
│   │       ├── container.go
│   │       └── wire.go                 # Google Wire or manual DI
│   ├── pkg/                            # Public packages (if any)
│   └── go.mod
```

### Implementation Steps

#### Step 0.2.1: Create Standard Directory Structure Script

**New File**: `tools/create-service-structure/main.go`

```go
package main

import (
	"os"
	"path/filepath"
	"strings"
	"text/template"
)

func main() {
	serviceName := "identity" // from flag
	
	dirs := []string{
		"cmd/api",
		"internal/config",
		"internal/models",
		"internal/repos",
		"internal/services",
		"internal/controllers",
		"internal/controllers/middleware",
		"internal/dto/request",
		"internal/dto/response",
		"internal/events",
		"internal/di",
		"pkg",
	}
	
	for _, dir := range dirs {
		path := filepath.Join("services", serviceName, "internal", dir)
		os.MkdirAll(path, 0755)
	}
	
	// Generate boilerplate files
	generateBoilerplate(serviceName)
}

func generateBoilerplate(name string) {
	// models/user.model.go
	tmpl := template.Must(template.New("model").Parse(modelTemplate))
	// ...
}

const modelTemplate = `package models

import (
	"time"
	"github.com/google/uuid"
)

// {{.Name}} represents <description>.
type {{.Name}} struct {
	ID        uuid.UUID  `json:"id" db:"id"`
	CreatedAt time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt time.Time  `json:"updated_at" db:"updated_at"`
	// Domain fields...
}

// TableName returns the database table name.
func ({{.Name}}) TableName() string {
	return "{{.TableName}}"
}
```

#### Step 0.2.2: Naming Convention Enforcement

**New File**: `tools/enforce-naming/main.go`

```go
package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	modelPattern     = regexp.MustCompile(`(?i)^(.+)\.model\.go$`)
	repoPattern      = regexp.MustCompile(`(?i)^(.+)\.repo\.go$`)
	servicePattern   = regexp.MustCompile(`(?i)^(.+)\.service\.go$`)
	controllerPattern = regexp.MustCompile(`(?i)^(.+)\.controller\.go$`)
	middlewarePattern = regexp.MustCompile(`(?i)^(.+)\.middleware\.go$`)
	controllerDirPattern = regexp.MustCompile(`/controllers/`)
	modelDirPattern  = regexp.MustCompile(`/models/`)
	repoDirPattern   = regexp.MustCompile(`/repos/`)
	serviceDirPattern = regexp.MustCompile(`/services/`)
	middlewareDirPattern = regexp.MustCompile(`/middleware/`)
)

func main() {
	// Walk all .go files
	// Check:
	// 1. Files in /models/ end with .model.go
	// 2. Files in /repos/ end with .repo.go
	// 3. Files in /services/ end with .service.go
	// 4. Files in /controllers/ end with .controller.go
	// 4. Files in /middleware/ end with .middleware.go
	// 5. No files directly in internal/ (must be in subdir)
}
```

#### Step 0.2.3: Service Template Repository

**Create**: `tools/service-template/` (git submodule or template repo)

```
service-template/
├── cmd/api/main.go
├── internal/
│   ├── config/config.go
│   ├── models/example.model.go
│   ├── repos/example.repo.go
│   ├── services/example.service.go
│   ├── controllers/example.controller.go
│   ├── controllers/routes.go
│   ├── dto/request/create_example.request.go
│   ├── dto/response/example.response.go
│   ├── events/events.go
│   └── di/container.go
├── go.mod
├── go.sum
├── Makefile
├── Dockerfile
├── docker-compose.yml
└── README.md
```

**Usage**: `go run ./tools/create-service/main.go new-service-name`

---

## 0.3 Architectural Pattern Alignment

### Current State
- Mixed patterns: some services use constructor injection, others global variables
- No consistent DI pattern (mix of manual, Wire, global state)
- Business logic mixed with HTTP handlers
- No clear layer boundaries (handler → service → repo → db)
- No standardized error handling across layers
- Configuration scattered (env vars, config files, hardcoded)

### Target State: Java-Inspired Enterprise Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                      HTTP Layer (Controllers)                    │
│  • Request parsing & validation                                 │
│  • Response formatting & status codes                           │
│  • NO business logic                                            │
└────────────────────────────┬────────────────────────────────────┘
                             │
                    Dependency Injection
                             │
                             ▼
┌─────────────────────────────────────────────────────────────────┐
│                    Service Layer (Business Logic)                │
│  • Transaction management                                       │
│  • Domain logic & invariants                                    │
│  • Orchestration (repo, external API, events)                  │
│  • Domain errors (not HTTP errors)                              │
└────────────────────────────┬────────────────────────────────────┘
                             │
                    Dependency Injection
                             │
                             ▼
┌─────────────────────────────────────────────────────────────────┐
│                  Repository Layer (Data Access)                  │
│  • SQL queries & mapping                                        │
│  • No business logic                                            │
│  • Returns domain models or repo errors                         │
└────────────────────────────┬────────────────────────────────────┘
                             │
                    Dependency Injection
                             │
                             ▼
┌─────────────────────────────────────────────────────────────────┐
│                      Database / External APIs                    │
└─────────────────────────────────────────────────────────────────┘
```

### Implementation Steps

#### Step 0.3.1: Standardized Dependency Injection Container

**New File**: `platform/di/container.go`

```go
package di

import (
	"context"
	"sync"
)

// Container holds all application dependencies
type Container struct {
	mu           sync.RWMutex
	services     map[string]interface{}
	factories    map[string]FactoryFunc
	initialized  map[string]bool
	mu           sync.RWMutex
}

type FactoryFunc func(ctx context.Context, c *Container) (interface{}, error)

func NewContainer() *Container {
	return &Container{
		services:  make(map[string]interface{}),
		factories: make(map[string]FactoryFunc),
		initialized: make(map[string]bool),
	}
}

// Register registers a factory for a service
func (c *Container) Register(name string, factory FactoryFunc) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.factories[name] = factory
}

// Get retrieves a service, initializing it if needed
func (c *Container) Get(ctx context.Context, name string) (interface{}, error) {
	c.mu.RLock()
	initialized := c.initialized[name]
	service := c.services[name]
	factory := c.factories[name]
	c.mu.RUnlock()

	if initialized {
		return service, nil
	}

	if factory == nil {
		return nil, ErrNotRegistered
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	// Double-check after lock
	if c.initialized[name] {
		return c.services[name], nil
	}

	service, err := factory(ctx, c)
	if err != nil {
		return nil, err
	}

	c.services[name] = service
	c.initialized[name] = true
	return service, nil
}

// MustGet panics if service not found
func (c *Container) MustGet(ctx context.Context, name string) interface{} {
	svc, err := c.Get(ctx, name)
	if err != nil {
		panic(err)
	}
	return svc
}
```

#### Step 0.3.2: Service Base Pattern

**New File**: `platform/service/base.go`

```go
package service

import (
	"context"
	"errors"
	"fmt"
)

var (
	ErrNotFound     = errors.New("not found")
	ErrConflict     = errors.New("conflict")
	ErrUnauthorized = errors.New("unauthorized")
	ErrForbidden    = errors.New("forbidden")
	ErrValidation   = errors.New("validation failed")
)

// BaseService provides common functionality for all services
type BaseService struct {
	repo  Repository
	txMgr TransactionManager
}

func NewBaseService(repo Repository, txMgr TransactionManager) *BaseService {
	return &BaseService{repo: repo, txMgr: txMgr}
}

// WithTx executes a function within a transaction
func (s *BaseService) WithTx(ctx context.Context, fn func(ctx context.Context) error) error {
	return s.txMgr.WithTx(ctx, fn)
}

// WithReadOnlyTx executes a read-only transaction
func (s *BaseService) WithReadOnlyTx(ctx context.Context, fn func(ctx context.Context) error) error {
	return s.txMgr.WithReadOnlyTx(ctx, fn)
}

// Paginate applies pagination to a query
func (s *BaseService) Paginate(ctx context.Context, page, pageSize int) (offset, limit int) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	return (page - 1) * pageSize, pageSize
}

// ServiceError wraps an error with context
func ServiceError(code string, message string, cause error) error {
	return fmt.Errorf("%s: %s: %w", code, message, cause)
}

// IsNotFound checks if error is not found
func IsNotFound(err error) bool {
	return errors.Is(err, ErrNotFound)
}

// IsConflict checks if error is conflict
func IsConflict(err error) bool {
	return errors.Is(err, ErrConflict)
}
```

#### Step 0.3.3: Repository Interface Standardization

**File**: `internal/repos/repo_interfaces.go` (in each service)

```go
package repos

import (
	"context"
	"github.com/google/uuid"
)

// Repository defines the base repository interface
type Repository interface {
	// GetByID retrieves an entity by ID
	GetByID(ctx context.Context, id uuid.UUID) (interface{}, error)
	
	// GetByIDs retrieves multiple entities by IDs (batch)
	GetByIDs(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]interface{}, error)
	
	// Create inserts a new entity
	Create(ctx context.Context, entity interface{}) error
	
	// Update modifies an existing entity
	Update(ctx context.Context, entity interface{}) error
	
	// Delete removes an entity
	Delete(ctx context.Context, id uuid.UUID) error
	
	// List retrieves entities with pagination
	List(ctx context.Context, offset, limit int) ([]interface{}, int, error)
}

// TransactionManager handles database transactions
type TransactionManager interface {
	WithTx(ctx context.Context, fn func(ctx context.Context) error) error
	WithReadOnlyTx(ctx context.Context, fn func(ctx context.Context) error) error
}
```

#### Step 0.3.4: Service Implementation Pattern

**Example**: `internal/services/user.service.go`

```go
package services

import (
	"context"
	"fmt"
	"time"

	"github.com/bhukkad/identity/internal/models"
	"github.com/bhukkad/identity/internal/repos"
	"github.com/bhukkad/platform/service"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	*service.BaseService
	userRepo     repos.UserRepository
	affiliateSvc *AffiliateService
}

func NewUserService(
	userRepo repos.UserRepository,
	affiliateSvc *AffiliateService,
	base *service.BaseService,
) *UserService {
	return &UserService{
		BaseService:  base,
		userRepo:     userRepo,
		affiliateSvc: affiliateSvc,
	}
}

type CreateUserRequest struct {
	Email     string
	Password  string
	FirstName string
	LastName  string
	Phone     string
}

type CreateUserResponse struct {
	User         *models.User
	AccessToken  string
	RefreshToken string
}

func (s *UserService) Register(ctx context.Context, req *CreateUserRequest) (*CreateUserResponse, error) {
	// 1. Validate input (delegate to validator)
	if err := s.validateRegistration(req); err != nil {
		return nil, service.ServiceError("VALIDATION_ERROR", err.Error(), err)
	}

	// 2. Check uniqueness
	exists, err := s.userRepo.ExistsByEmail(ctx, req.Email)
	if err != nil {
		return nil, service.ServiceError("DB_ERROR", "failed to check email", err)
	}
	if exists {
		return nil, service.ErrConflict
	}

	// 3. Hash password
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, service.ServiceError("HASH_ERROR", "failed to hash password", err)
	}

	// 4. Execute in transaction
	var userID uuid.UUID
	err = s.WithTx(ctx, func(txCtx context.Context) error {
		// Create user
		user := &models.User{
			Email:        req.Email,
			PasswordHash: string(hash),
			FirstName:    req.FirstName,
			LastName:     req.LastName,
			Phone:        req.Phone,
			IsVerified:   false,
			IsActive:     true,
		}
		
		if err := s.userRepo.Create(txTx, user); err != nil {
			return fmt.Errorf("create user: %w", err)
		}
		userID = user.ID

		// Handle referral
		// ...

		return nil
	})
	if err != nil {
		return nil, err
	}

	// 5. Generate tokens
	accessToken, err := s.generateAccessToken(userID.String(), req.Email, []string{"customer"})
	if err != nil {
		return nil, service.ServiceError("TOKEN_ERROR", "failed to generate access token", err)
	}

	refreshToken, err := s.generateRefreshToken()
	if err != nil {
		return nil, service.ServiceError("TOKEN_ERROR", "failed to generate refresh token", err)
	}

	// 5. Store refresh token (using bigint ID for FK)
	if err := s.storeRefreshToken(ctx, userID, refreshToken); err != nil {
		return nil, err
	}

	// 6. Publish event (async, non-blocking)
	go s.publishUserRegistered(userID, req.Email)

	return &CreateUserResponse{
		User:         user,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}
```

#### Step 0.3.5: Controller Pattern

**Example**: `internal/controllers/user.controller.go`

```go
package controllers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/bhukkad/identity/internal/services"
	"github.com/bhukkad/identity/internal/dto/request"
	"github.com/bhukkad/identity/internal/dto/response"
)

type UserController struct {
	userService *services.UserService
}

func NewUserController(userService *services.UserService) *UserController {
	return &UserController{userService: userService}
}

func (h *UserController) RegisterRoutes(router fiber.Router) {
	auth := router.Group("/auth")
	auth.Post("/register", h.Register)
	auth.Post("/login", h.Login)
	auth.Post("/refresh", h.RefreshToken)
	
	users := router.Group("/users", auth.AuthMiddleware())
	users.Get("/me", h.GetProfile)
	users.Put("/me", h.UpdateProfile)
}

func (h *UserController) Register(c *fiber.Ctx) error {
	var req request.RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "Invalid request body",
		})
	}

	resp, err := h.userService.Register(c.UserContext(), &services.CreateUserRequest{
		Email:     req.Email,
		Password:  req.Password,
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Phone:     req.Phone,
	})
	if err != nil {
		return h.handleError(c, err)
	}

	return c.Status(fiber.StatusCreated).JSON(response.RegisterResponse{
		User:         toUserResponse(resp.User),
		AccessToken:  resp.AccessToken,
		RefreshToken: resp.RefreshToken,
	})
}

func (h *UserController) handleError(c *fiber.Ctx, err error) error {
	// Map domain errors to HTTP responses
	switch {
	case services.IsNotFound(err):
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "NOT_FOUND"})
	case services.IsConflict(err):
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": "CONFLICT"})
	default:
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "INTERNAL_ERROR",
		})
	}
}
```

#### Step 0.3.6: Centralized Configuration

**File**: `internal/config/config.go`

```go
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
	Kafka    KafkaConfig
	RateLimit RateLimitConfig
}

type ServerConfig struct {
	Port         string        `mapstructure:"port"`
	ReadTimeout  time.Duration `mapstructure:"read_timeout"`
	WriteTimeout time.Duration `mapstructure:"write_timeout"`
}

type DatabaseConfig struct {
	Host            string        `mapstructure:"host"`
	Port            int           `mapstructure:"port"`
	User            string        `mapstructure:"user"`
	Password        string        `mapstructure:"password"`
	Name            string        `mapstructure:"name"`
	SSLMode         string        `mapstructure:"sslmode"`
	MaxConns        int32         `mapstructure:"max_conns"`
	MinConns        int32         `mapstructure:"min_conns"`
	MaxConnLifetime time.Duration `mapstructure:"max_conn_lifetime"`
	ReadReplicas    []ReplicaConfig `mapstructure:"read_replicas"`
}

type ReplicaConfig struct {
	DSN    string `mapstructure:"dsn"`
	Weight int    `mapstructure:"weight"`
}

func Load() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./config")
	viper.AddConfigPath("/etc/app/")
	viper.AutomaticEnv()
	
	// Defaults
	setDefaults()
	
	if err := viper.ReadInConfig(); err != nil {
		return nil, err
	}
	
	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, err
	}
	
	return &cfg, nil
}

func setDefaults() {
	viper.SetDefault("server.port", "8080")
	viper.SetDefault("server.read_timeout", "30s")
	viper.SetDefault("server.write_timeout", "30s")
	viper.SetDefault("database.max_conns", 500)
	viper.SetDefault("database.min_conns", 100)
	// ...
}
```

---

## Phase 0 Deliverables Checklist

| Task | Status | Verification |
|------|--------|--------------|
| CI enforces max 400 lines/file | ☐ | `golangci-lint run` passes |
| File-level headers on all files | ☐ | `go run ./tools/check-docs` passes |
| Line-by-line comments on non-trivial logic | ☐ | Code review checklist |
| Directory structure standardized | ☐ | `tools/enforce-naming` passes |
| Models in `models/` with `.model.go` | ☐ | `tools/enforce-naming` passes |
| Repos in `repos/` with `.repo.go` | ☐ | `tools/enforce-naming` passes |
| Services in `services/` with `.service.go` | ☐ | `tools/enforce-naming` passes |
| Controllers in `controllers/` with `.controller.go` | ☐ | `tools/enforce-naming` passes |
| Middleware in `middleware/` with `.middleware.go` | ☐ | `tools/enforce-naming` passes |
| DI container implemented | ☐ | `go build ./platform/di/...` |
| Base service pattern implemented | ☐ | All services embed `BaseService` |
| Repository interfaces defined | ☐ | All repos implement `Repository` interface |
| Configuration centralized | ☐ | All services use `config.Load()` |
| Large files split (<400 lines) | ☐ | `make check-file-size` passes |

---

## Phase 0 Implementation Order

| Week | Day | Focus |
|------|-----|-------|
| 0 | 1-2 | CI setup: golangci-lint, file-size check, doc checker |
| 0 | 3-4 | Directory restructuring script + apply to all services |
| 0 | 5 | DI container, base service, repo interfaces |
| 1 | 1-2 | Split large files (gateway middleware, catalog service, etc.) |
| 1 | 3-4 | Apply service/controller/repo patterns to all services |
| 1 | 5 | Configuration centralization, config validation |

---

# Phase 1: Foundation - Critical Infrastructure (Week 1-2)

> **Goal**: Eliminate fundamental bottlenecks and security vulnerabilities that block all other optimizations

> **Goal**: Eliminate fundamental bottlenecks and security vulnerabilities that block all other optimizations

## 1.1 Database Connection Pool Optimization

### Current State
- Gateway: 32 connections (hardcoded)
- Services: Default pool sizes
- No prepared statement caching
- No read replica routing

### Target State
- 500 connections per service instance
- Prepared statement cache (1000 statements/connection)
- Read replica routing for GET/HEAD requests
- Pipelined batch queries

### Implementation Steps

#### Step 1.1.1: Update Pool Configuration (All Services)

**File**: `platform/datasource/datasource.go`

```go
// Add to PoolConfig struct
type PoolConfig struct {
    MaxConns           int32         // 500 for gateway/catalog/commerce, 300 for others
    MinConns           int32         // 100
    MaxConnLifetime    time.Duration // 30 * time.Minute
    MaxConnIdleTime    time.Duration // 5 * time.Minute
    HealthCheckPeriod  time.Duration // 1 * time.Minute
    
    // NEW: Prepared statement cache
    PrepareThreshold   int           // Cache after 5 executions
    StmtCacheSize      int           // 1000 statements per connection
    
    // NEW: Read replica routing
    ReadReplicaDSNs    []string
    ReadReplicaWeight  []int         // Weighted round-robin
}
```

#### Step 1.1.2: Implement Prepared Statement Cache

**New File**: `platform/database/prepared_cache.go`

```go
package database

import (
    "database/sql"
    "sync"
    "container/list"
)

type StmtCache struct {
    mu      sync.RWMutex
    stmts   map[string]*sql.Stmt
    order   *list.List
    maxSize int
}

func NewStmtCache(maxSize int) *StmtCache {
    return &StmtCache{
        stmts:   make(map[string]*sql.Stmt),
        order:   list.New(),
        maxSize: maxSize,
    }
}

func (c *StmtCache) Get(query string) (*sql.Stmt, bool) {
    c.mu.RLock()
    defer c.mu.RUnlock()
    
    if stmt, ok := c.stmts[query]; ok {
        // Move to front (LRU)
        c.order.MoveToFront(c.order.PushFront(query))
        return stmt, true
    }
    return nil, false
}

func (c *StmtCache) Put(query string, stmt *sql.Stmt) {
    c.mu.Lock()
    defer c.mu.Unlock()
    
    if _, ok := c.stmts[query]; ok {
        return // Already cached
    }
    
    if len(c.stmts) >= c.maxSize {
        // Evict LRU
        oldest := c.order.Back()
        if oldest != nil {
            delete(c.stmts, oldest.Value.(string))
            c.order.Remove(oldest)
        }
    }
    
    c.stmts[query] = stmt
    c.order.PushFront(query)
}
```

#### Step 1.1.3: Apply to All Services

**File**: `services/*/cmd/*/main.go` (each service)

```go
// In main(), after database connection
maxConns, minConns := platformdb.PoolBudgetFromEnv("SERVICE_DB_MAX_CONNS", 500, false)
db, err := platformdb.NewPoolFromDSNWithConfig(ctx, dsn, PoolConfig{
    MaxConns:        maxConns,
    MinConns:        minConns,
    MaxConnLifetime: 30 * time.Minute,
    MaxConnIdleTime: 5 * time.Minute,
    PrepareThreshold: 5,
    StmtCacheSize:   1000,
    ReadReplicaDSNs: getReadReplicaDSNs(),
    ReadReplicaWeight: []int{1, 1, 1}, // Equal weight for 3 replicas
})
```

#### Step 1.1.4: Implement Read Replica Routing

**New File**: `platform/datasource/readreplica.go`

```go
package datasource

import (
    "context"
    "sync/atomic"
)

type ReadReplicaKey struct{}

var ReadReplicaKey{} = ReadReplicaKey{}

// ReadReplicaMiddleware routes GET/HEAD to read replicas
func ReadReplicaMiddleware(next fiber.Handler) fiber.Handler {
    return func(c *fiber.Ctx) error {
        if c.Method() == "GET" || c.Method() == "HEAD" {
            ctx := context.WithValue(c.UserContext(), ReadReplicaKey{}, true)
            c.SetUserContext(ctx)
        }
        return c.Next()
    }
}

// In datasource.go, modify Query/Exec to check context
func (ds *MultiPoolDataSource) Query(ctx context.Context, sql string, args ...interface{}) (pgx.Rows, error) {
    // Check if read replica requested
    useReplica := false
    if v := ctx.Value(ReadReplicaKey{}); v != nil {
        if b, ok := v.(bool); ok && b && len(ds.readPools) > 0 {
            useReplica = true
        }
    }
    
    if useReplica {
        // Weighted round-robin selection
        idx := atomic.AddUint64(&ds.replicaCounter, 1) % uint64(len(ds.readPools))
        return ds.readPools[idx].Query(ctx, sql, args...)
    }
    
    return ds.primary.Query(ctx, sql, args...)
}
```

### Verification Commands

```bash
# Test pool sizing
go test ./platform/datasource/... -v -run TestPoolConfig

# Verify prepared statement caching
go test ./platform/database/... -v -run TestStmtCache

# Load test
hey -n 100000 -c 100 http://localhost:8080/api/v1/health/ready
```

---

## 1.2 Redis Connection Pool & Cache Optimization

### Current State
- 10 connections default
- No circuit breaker
- No early expiration refresh
- No local cache fallback

### Target State
- 500 connections
- Circuit breaker with local fallback
- Early refresh at 80% TTL
- Local LRU cache with TTL

### Implementation Steps

#### Step 1.2.1: Enhanced Redis Configuration

**File**: `services/gateway/internal/redis/client.go`

```go
type RedisConfig struct {
    Addr               string
    PoolSize           int        // 500
    MinIdleConns       int        // 100
    MaxConnAge         time.Duration // 30min
    PoolTimeout        time.Duration // 5s
    DialTimeout        time.Duration // 5s
    ReadTimeout        time.Duration // 3s
    WriteTimeout       time.Duration // 3s
    
    // Cluster support
    ClusterMode        bool
    ClusterSlots       int
    
    // Retry config
    MaxRetries         int        // 3
    MinRetryBackoff    time.Duration // 8ms
    MaxRetryBackoff    time.Duration // 512ms
}

func NewClient(cfg RedisConfig) (*redis.Client, error) {
    opts := &redis.Options{
        Addr:               cfg.Addr,
        PoolSize:           cfg.PoolSize,
        MinIdleConns:       cfg.MinIdleConns,
        MaxConnAge:         cfg.MaxConnAge,
        PoolTimeout:        cfg.PoolTimeout,
        DialTimeout:        cfg.DialTimeout,
        ReadTimeout:        cfg.ReadTimeout,
        WriteTimeout:       cfg.WriteTimeout,
        MaxRetries:         cfg.MaxRetries,
        MinRetryBackoff:    cfg.MinRetryBackoff,
        MaxRetryBackoff:    cfg.MaxRetryBackoff,
    }
    
    if cfg.ClusterMode {
        return redis.NewClusterClient(&redis.ClusterOptions{
            Addrs:        strings.Split(cfg.Addr, ","),
            PoolSize:     cfg.PoolSize,
            MinIdleConns: cfg.MinIdleConns,
        }), nil
    }
    
    return redis.NewClient(opts), nil
}
```

#### Step 1.2.2: Circuit Breaker with Local Fallback

**New File**: `platform/cache/circuit_breaker.go`

```go
package cache

import (
    "context"
    "sync"
    "sync/atomic"
    "time"
    
    "github.com/redis/go-redis/v9"
)

type RedisCircuitBreaker struct {
    redis        *redis.Client
    fallback     *LocalCache
    failureCount int32
    threshold    int32     // 10
    timeout      time.Duration // 30s
    mu           sync.RWMutex
    state        int32       // 0=closed, 1=open, 2=half-open
}

func NewRedisCircuitBreaker(redis *redis.Client, fallback *LocalCache) *RedisCircuitBreaker {
    return &RedisCircuitBreaker{
        redis:    redis,
        fallback: fallback,
        threshold: 10,
        timeout:   30 * time.Second,
    }
}

func (cb *RedisCircuitBreaker) Get(ctx context.Context, key string) (string, error) {
    // Fast path: circuit open
    if atomic.LoadInt32(&cb.state) == 1 {
        return cb.fallback.Get(ctx, key)
    }
    
    val, err := cb.redis.Get(ctx, key).Result()
    if err != nil {
        if atomic.AddInt32(&cb.failureCount, 1) >= cb.threshold {
            atomic.StoreInt32(&cb.state, 1) // Open circuit
            go cb.resetAfterTimeout()
        }
        return cb.fallback.Get(ctx, key)
    }
    
    atomic.StoreInt32(&cb.failureCount, 0)
    return val, nil
}

func (cb *RedisCircuitBreaker) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
    if atomic.LoadInt32(&cb.state) == 1 {
        return cb.fallback.Set(ctx, key, value, ttl)
    }
    
    err := cb.redis.Set(ctx, key, value, ttl).Err()
    if err != nil {
        atomic.AddInt32(&cb.failureCount, 1)
        return cb.fallback.Set(ctx, key, value, ttl)
    }
    return nil
}

func (cb *RedisCircuitBreaker) resetAfterTimeout() {
    time.Sleep(cb.timeout)
    atomic.StoreInt32(&cb.state, 2) // Half-open
    // Test with a probe
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()
    if err := cb.redis.Ping(ctx).Err(); err == nil {
        atomic.StoreInt32(&cb.state, 0) // Closed
    } else {
        atomic.StoreInt32(&cb.state, 1) // Back to open
        go cb.resetAfterTimeout()
    }
}
```

#### Step 1.2.3: Early Expiration Refresh

**New File**: `platform/cache/early_refresh.go`

```go
package cache

import (
    "context"
    "time"
    
    "github.com/redis/go-redis/v9"
)

type EarlyRefreshCache struct {
    redis      *redis.Client
    prefix     string
    defaultTTL time.Duration
    refreshAt  float64 // e.g., 0.8 = refresh at 80% TTL
}

func NewEarlyRefreshCache(redis *redis.Client, prefix string, defaultTTL time.Duration, refreshAt float64) *EarlyRefreshCache {
    if refreshAt <= 0 || refreshAt >= 1 {
        refreshAt = 0.8
    }
    return &EarlyRefreshCache{
        redis:      redis,
        prefix:     prefix,
        defaultTTL: defaultTTL,
        refreshAt:  refreshAt,
    }
}

func (c *EarlyRefreshCache) Get(ctx context.Context, key string) (string, error) {
    val, err := c.redis.Get(ctx, c.prefix+":"+key).Result()
    if err == redis.Nil {
        return "", err
    }
    if err != nil {
        return "", err
    }
    
    // Check TTL and trigger async refresh
    ttl, _ := c.redis.TTL(ctx, c.prefix+":"+key).Result()
    if ttl > 0 && ttl < time.Duration(float64(c.defaultTTL)*c.refreshAt) {
        go c.refreshAsync(ctx, key)
    }
    return val, nil
}

func (c *EarlyRefreshCache) refreshAsync(ctx context.Context, key string) {
    // In practice, this would call the data source to recompute
    // For now, just extend TTL to prevent stampede
    c.redis.Expire(ctx, c.prefix+":"+key, c.defaultTTL)
}
```

#### Step 1.2.4: Local LRU Cache with TTL

**New File**: `platform/cache/local_cache.go`

```go
package cache

import (
    "sync"
    "time"
)

type LocalCache struct {
    mu        sync.RWMutex
    items     map[string]*CacheEntry
    maxSize   int
    defaultTTL time.Duration
    onEvict   func(key string, value interface{})
}

type CacheEntry struct {
    value      interface{}
    expiresAt  time.Time
    accessTime time.Time
}

func NewLocalCache(maxSize int, defaultTTL time.Duration, onEvict func(key string, value interface{})) *LocalCache {
    c := &LocalCache{
        items:      make(map[string]*CacheEntry),
        maxSize:    maxSize,
        defaultTTL: defaultTTL,
        onEvict:    onEvict,
    }
    // Start cleanup goroutine
    go c.cleanupLoop()
    return c
}

func (c *LocalCache) Get(key string) (interface{}, bool) {
    c.mu.RLock()
    defer c.mu.RUnlock()
    
    entry, ok := c.items[key]
    if !ok {
        return nil, false
    }
    
    if time.Now().After(entry.expiresAt) {
        return nil, false // Expired
    }
    
    entry.accessTime = time.Now()
    return entry.value, true
}

func (c *LocalCache) Set(key string, value interface{}, ttl time.Duration) {
    if ttl <= 0 {
        ttl = c.defaultTTL
    }
    
    c.mu.Lock()
    defer c.mu.Unlock()
    
    // Evict if at capacity
    if len(c.items) >= c.maxSize {
        c.evictLRU()
    }
    
    c.items[key] = &CacheEntry{
        value:      value,
        expiresAt:  time.Now().Add(ttl),
        accessTime: time.Now(),
    }
}

func (c *LocalCache) Delete(key string) {
    c.mu.Lock()
    defer c.mu.Unlock()
    delete(c.items, key)
}

func (c *LocalCache) evictLRU() {
    var oldestKey string
    var oldestTime time.Time
    first := true
    
    for k, v := range c.items {
        if first || v.accessTime.Before(oldestTime) {
            oldestKey = k
            oldestTime = v.accessTime
            first = false
        }
    }
    
    if oldestKey != "" {
        if c.onEvict != nil {
            c.onEvict(oldestKey, c.items[oldestKey].value)
        }
        delete(c.items, oldestKey)
    }
}

func (c *LocalCache) cleanupLoop() {
    ticker := time.NewTicker(time.Minute)
    defer ticker.Stop()
    
    for range ticker.C {
        c.mu.Lock()
        now := time.Now()
        for k, v := range c.items {
            if now.After(v.expiresAt) {
                if c.onEvict != nil {
                    c.onEvict(k, v.value)
                }
                delete(c.items, k)
            }
        }
        c.mu.Unlock()
    }
}
```

#### Step 1.2.5: Update Cache Middleware

**File**: `services/gateway/internal/middleware/middleware.go`

```go
// In NewCacheMiddleware, wrap with circuit breaker and early refresh
func NewCacheMiddleware(cfg CacheConfig) fiber.Handler {
    // Wrap Redis client with circuit breaker
    localCache := NewLocalCache(10000, cfg.DefaultTTL, nil)
    circuitBreaker := NewRedisCircuitBreaker(cfg.RedisClient, localCache)
    earlyRefresh := NewEarlyRefreshCache(cfg.RedisClient.Universal(), cfg.KeyPrefix, cfg.DefaultTTL, 0.8)
    
    cacheAside := cache.NewCacheAsideUniversal(circuitBreaker, cfg.KeyPrefix, cfg.DefaultTTL)
    
    return func(c *fiber.Ctx) error {
        // ... existing logic ...
        
        // Try local cache first
        if val, ok := localCache.Get(key); ok {
            cacheHits.WithLabelValues("local_hit").Inc()
            // Restore response
            return nil
        }
        
        // Try early refresh cache
        if val, err := earlyRefresh.Get(ctx, key); err == nil {
            cacheHits.WithLabelValues("early_hit").Inc()
            // Restore response
            return nil
        }
        
        // ... rest of cache logic using circuitBreaker
    }
}
```

### Verification Commands

```bash
# Test Redis pool
redis-cli -h localhost -p 6379 INFO clients

# Test circuit breaker
hey -n 10000 -c 100 http://localhost:8080/api/v1/restaurants

# Test cache hit rate
redis-cli -h localhost -p 6379 INFO stats | grep keyspace
```

---

## 1.3 Go Runtime & GC Tuning

### Current State
- Default GOGC=100
- No memory limit
- No object pools
- Per-request allocations

### Target State
- GOGC=50
- Memory limit 4GB
- Object pools for hot allocations
- Streaming responses

### Implementation Steps

#### Step 1.3.1: Runtime Tuning

**File**: `services/*/cmd/*/main.go` (all services)

```go
import (
    "runtime"
    "runtime/debug"
)

func init() {
    // GC tuning for low latency, high throughput
    debug.SetGCPercent(50)        // Default 100, lower = more frequent, smaller heaps
    debug.SetMemoryLimit(4 << 30) // 4GB soft limit
    debug.SetPanicOnFault(true)
    
    // Reduce allocation in hot paths
    runtime.GOMAXPROCS(runtime.NumCPU())
}
```

#### Step 1.3.2: Object Pools

**New File**: `platform/pool/object_pool.go`

```go
package pool

import (
    "bytes"
    "strings"
    "sync"
)

var (
    // For response body buffering
    bytesBufferPool = sync.Pool{
        New: func() interface{} { return new(bytes.Buffer) },
    }
    
    // For query string building
    stringBuilderPool = sync.Pool{
        New: func() interface{} { return new(strings.Builder) },
    }
    
    // For JSON marshaling
    jsonEncoderPool = sync.Pool{
        New: func() interface{} {
            buf := new(bytes.Buffer)
            return json.NewEncoder(buf)
        },
    }
    
    // For JWT claims
    claimsPool = sync.Pool{
        New: func() interface{} { return &jwt.Claims{} },
    }
)

// Usage helpers
func GetBytesBuffer() *bytes.Buffer {
    buf := bytesBufferPool.Get().(*bytes.Buffer)
    buf.Reset()
    return buf
}

func PutBytesBuffer(buf *bytes.Buffer) {
    bytesBufferPool.Put(buf)
}

func GetStringBuilder() *strings.Builder {
    sb := stringBuilderPool.Get().(*strings.Builder)
    sb.Reset()
    return sb
}

func PutStringBuilder(sb *strings.Builder) {
    stringBuilderPool.Put(sb)
}
```

#### Step 1.3.3: Apply to Hot Paths

**File**: `services/gateway/internal/middleware/middleware.go`

```go
// In canonicalQueryString
func canonicalQueryString(c *fiber.Ctx) string {
    sb := pool.GetStringBuilder()
    defer pool.PutStringBuilder(sb)
    
    // ... build query string
    result := sb.String()
    return result
}

// In cache middleware
func (c *CacheMiddleware) captureResponse(c *fiber.Ctx) {
    buf := pool.GetBytesBuffer()
    defer pool.PutBytesBuffer(buf)
    
    buf.Write(c.Response().Body())
    // ...
}
```

#### Step 1.3.4: Streaming Responses

**New File**: `services/gateway/internal/handler/streaming.go`

```go
package handler

import (
    "github.com/gofiber/fiber/v2"
    "io"
)

func (h *GatewayHandler) StreamProxy(c *fiber.Ctx) error {
    // Stream response directly instead of buffering
    return c.SendStream(bodyStream, fiber.StatusOK)
}

// For large payloads, use streaming
func (h *GatewayHandler) LargePayloadHandler(c *fiber.Ctx) error {
    c.Set("Content-Type", "application/json")
    c.Set("Transfer-Encoding", "chunked")
    c.Context().SetBodyStreamWriter(func(w io.Writer) {
        // Stream data chunk by chunk
        encoder := json.NewEncoder(w)
        for item := range dataChannel {
            encoder.Encode(item)
        }
    })
    return nil
}
```

### Verification Commands

```bash
# Check GC stats
go tool pprof -http=:8081 http://localhost:8080/debug/pprof/heap

# Monitor GC
go tool pprof -http=:8082 http://localhost:8080/debug/pprof/gc

# Benchmark
hey -n 50000 -c 200 http://localhost:8080/api/v1/restaurants
```

---

## 1.4 HTTP Client & Connection Pooling

### Current State
- New HTTP client per hedge request
- No HTTP/2
- No connection pooling
- No request coalescing

### Target State
- Shared HTTP/2 client pool (500 connections)
- Request coalescing (deduplication)
- HTTP/2 with connection reuse

### Implementation Steps

#### Step 1.4.1: Shared HTTP Client Pool

**New File**: `platform/http/client_pool.go`

```go
package http

import (
    "crypto/tls"
    "net/http"
    "sync"
    "time"
)

var clientPool = sync.Pool{
    New: func() interface{} {
        return &http.Client{
            Transport: &http.Transport{
                MaxIdleConns:        500,
                MaxIdleConnsPerHost: 100,
                IdleConnTimeout:     90 * time.Second,
                TLSHandshakeTimeout: 10 * time.Second,
                ExpectContinueTimeout: 1 * time.Second,
                MaxConnsPerHost:     200,
                ResponseHeaderTimeout: 30 * time.Second,
                // HTTP/2
                ForceAttemptHTTP2:     true,
                TLSClientConfig: &tls.Config{
                    InsecureSkipVerify: false,
                },
            },
            Timeout: 30 * time.Second,
        }
    },
}

func GetHTTPClient() *http.Client {
    return clientPool.Get().(*http.Client)
}

func PutHTTPClient(client *http.Client) {
    clientPool.Put(client)
}
```

#### Step 1.4.2: Request Coalescing

**New File**: `platform/http/request_coalescer.go`

```go
package http

import (
    "context"
    "sync"
)

type RequestCoalescer struct {
    mu       sync.Mutex
    inFlight map[string]*coalescedRequest
}

type coalescedRequest struct {
    result chan *coalescedResult
    ctx    context.Context
}

type coalescedResult struct {
    resp *http.Response
    err  error
}

func NewRequestCoalescer() *RequestCoalescer {
    return &RequestCoalescer{
        inFlight: make(map[string]*coalescedRequest),
    }
}

func (rc *RequestCoalescer) Do(ctx context.Context, req *http.Request) (*http.Response, error) {
    key := req.Method + " " + req.URL.String()
    
    rc.mu.Lock()
    if existing, ok := rc.inFlight[key]; ok {
        rc.mu.Unlock()
        select {
        case result := <-existing.result:
            return result.resp, result.err
        case <-ctx.Done():
            return nil, ctx.Err()
        }
    }
    
    cr := &coalescedRequest{
        result: make(chan *coalescedResult, 1),
        ctx:    ctx,
    }
    rc.inFlight[key] = cr
    rc.mu.Unlock()
    
    // Execute request
    go func() {
        client := GetHTTPClient()
        defer PutHTTPClient(client)
        
        resp, err := client.Do(req.WithContext(ctx))
        cr.result <- &coalescedResult{resp: resp, err: err}
        close(cr.result)
        
        rc.mu.Lock()
        delete(rc.inFlight, key)
        rc.mu.Unlock()
    }()
    
    select {
    case result := <-cr.result:
        return result.resp, result.err
    case <-ctx.Done():
        return nil, ctx.Err()
    }
}

// Global coalescer
var GlobalCoalescer = NewRequestCoalescer()
```

#### Step 1.4.3: Update Hedging Middleware

**File**: `services/gateway/internal/middleware/middleware.go`

```go
// In NewHedgingMiddleware
func NewHedgingMiddleware(cfg HedgingConfig) fiber.Handler {
    // Reuse shared HTTP/2 client
    client := http.GetHTTPClient()
    defer http.PutHTTPClient(client)
    
    router := newHedgeRouterWithClient(cfg, client)
    // ...
}

func newHedgeRouterWithClient(cfg HedgingConfig, client *http.Client) *hedgeRouter {
    return &hedgeRouter{
        client: client,
    }
}
```

---

## 1.5 JWT Security Hardening

### Current Issues
1. Default secret fallback (`"default-secret"`)
2. No token denylist
3. No token binding
4. 7-day refresh token expiry

### Implementation Steps

#### Step 1.5.1: Remove Default Secret

**File**: `platform/auth/jwt/token.go`

```go
func init() {
    key := os.Getenv("JWT_PRIVATE_KEY")
    if key == "" {
        key = os.Getenv("JWT_SIGNING_KEY")
    }
    if key == "" {
        log.Fatal("JWT_PRIVATE_KEY or JWT_SIGNING_KEY environment variable is required")
    }
    // REMOVE: key = "default-secret" fallback
    
    issuer := os.Getenv("JWT_ISSUER")
    if issuer == "" {
        issuer = "bhukkad-auth"
    }
    audience := os.Getenv("JWT_AUDIENCE")
    if audience == "" {
        audience = "bhukkad-api"
    }
    defaultTokenService = NewTokenService(key, issuer, audience, 15*time.Minute, 24*time.Hour) // Reduced from 7 days
}
```

#### Step 1.5.2: Token Denylist

**New File**: `platform/auth/denylist.go`

```go
package auth

import (
    "context"
    "time"
    
    "github.com/redis/go-redis/v9"
)

type TokenDenylist struct {
    redis  *redis.Client
    prefix string
    local  *cache.LocalCache
}

func NewTokenDenylist(redis *redis.Client) *TokenDenylist {
    return &TokenDenylist{
        redis:  redis,
        prefix: "denylist:token",
        local:  cache.NewLocalCache(10000, time.Minute, nil),
    }
}

func (d *TokenDenylist) Add(ctx context.Context, tokenID string, expiresAt time.Time) error {
    ttl := time.Until(expiresAt)
    if ttl <= 0 {
        return nil
    }
    return d.redis.Set(ctx, d.prefix+":"+tokenID, "1", ttl).Err()
}

func (d *TokenDenylist) IsDenied(ctx context.Context, tokenID string) (bool, error) {
    // Check local cache first
    if denied, ok := d.local.Get(tokenID); ok && denied.(bool) {
        return true, nil
    }
    
    exists, err := d.redis.Exists(ctx, d.prefix+":"+tokenID).Result()
    if err != nil {
        return false, err
    }
    denied := exists > 0
    d.local.Set(tokenID, denied, time.Minute)
    return denied, nil
}
```

#### Step 1.5.3: Token Binding

**New File**: `platform/auth/token_binding.go`

```go
package auth

import (
    "crypto/sha256"
    "encoding/hex"
    "time"
)

type TokenBinding struct {
    DeviceFingerprint string `json:"dfp"`
    IPAddress         string `json:"ip"`
    UserAgent         string `json:"ua"`
    CreatedAt         time.Time `json:"iat"`
}

func GenerateBindingHash(binding *TokenBinding) string {
    data := binding.DeviceFingerprint + binding.IPAddress + binding.UserAgent
    hash := sha256.Sum256([]byte(data))
    return hex.EncodeToString(hash[:8])
}

func (s *tokenService) GenerateTokenPair(ctx context.Context, claims *Claims, binding *TokenBinding) (string, string, error) {
    if binding != nil {
        claims.Metadata["binding"] = GenerateBindingHash(binding)
    }
    // ... rest of token generation
}

func (s *tokenService) ValidateToken(ctx context.Context, tokenString string, binding *TokenBinding) (*Claims, error) {
    claims, err := s.validateToken(ctx, tokenString, s.accessExpiry)
    if err != nil {
        return nil, err
    }
    
    if binding != nil {
        expectedHash := GenerateBindingHash(binding)
        if claims.Metadata["binding"] != expectedHash {
            return nil, ErrInvalidTokenBinding
        }
    }
    return claims, nil
}
```

#### Step 1.5.4: Refresh Token Rotation

**New File**: `platform/auth/refresh_rotation.go`

```go
package auth

import (
    "context"
    "time"
    
    "github.com/redis/go-redis/v9"
)

type RefreshTokenStore struct {
    redis  *redis.Client
    prefix string
}

func NewRefreshTokenStore(redis *redis.Client) *RefreshTokenStore {
    return &RefreshTokenStore{
        redis:  redis,
        prefix: "refresh_token",
    }
}

func (s *RefreshTokenStore) Rotate(ctx context.Context, oldTokenID string, newToken string, expiresAt time.Time) error {
    pipe := s.redis.Pipeline()
    pipe.Del(ctx, s.prefix+":"+oldTokenID)
    pipe.Set(ctx, s.prefix+":"+newTokenID, "1", time.Until(expiresAt))
    _, err := pipe.Exec(ctx)
    return err
}

func (s *RefreshTokenStore) CheckReuse(ctx context.Context, tokenID string) (bool, error) {
    exists, err := s.redis.Exists(ctx, s.prefix+":used:"+tokenID).Result()
    return exists > 0, err
}

func (s *RefreshTokenStore) MarkUsed(ctx context.Context, tokenID string) error {
    return s.redis.Set(ctx, s.prefix+":used:"+tokenID, "1", 24*time.Hour).Err()
}
```

---

## Phase 1 Deliverables Checklist

| Task | Status | Verification |
|------|--------|--------------|
| DB pool increased to 500 | ☐ | `go test ./platform/datasource/...` |
| Prepared statement cache | ☐ | `go test ./platform/database/...` |
| Read replica routing | ☐ | Load test with GET requests |
| Redis pool 500 connections | ☐ | `redis-cli INFO clients` |
| Circuit breaker | ☐ | Kill Redis, verify fallback |
| Early cache refresh | ☐ | Monitor TTL metrics |
| Local LRU cache | ☐ | Cache hit rate > 85% |
| GOGC=50, memory limit | ☐ | `go tool pprof` |
| Object pools | ☐ | Reduced allocation rate |
| HTTP/2 client pool | ☐ | Connection reuse > 95% |
| Request coalescing | ☐ | Deduplication rate > 80% |
| JWT security | ☐ | No default secret, denylist works |
| Token binding | ☐ | Binding validation works |
| Refresh token rotation | ☐ | Rotation on each use |

---

# Phase 2: Core Optimizations - Database & Cache (Week 3-4)

> **Goal**: Eliminate N+1 queries, optimize hot paths, achieve >85% cache hit rate

## 2.1 Database Query Batching & N+1 Elimination

### Current Issues
- N+1 queries in catalog service (restaurant + menu + categories + images)
- Individual queries for each entity
- No batch loading

### Implementation Steps

#### Step 2.1.1: Batch Repository Methods

**New File**: `services/catalog/internal/repository/batch_repo.go`

```go
package repository

import (
    "context"
    "fmt"
    "strings"
    
    "github.com/bhukkad/catalog/internal/model"
    "github.com/jackc/pgx/v5/pgxpool"
)

type BatchRepository struct {
    db *pgxpool.Pool
}

func NewBatchRepository(db *pgxpool.Pool) *BatchRepository {
    return &BatchRepository{db: db}
}

func (r *BatchRepository) GetRestaurantsByIDs(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]*model.Restaurant, error) {
    if len(ids) == 0 {
        return map[uuid.UUID]*model.Restaurant{}, nil
    }
    
    placeholders := make([]string, len(ids))
    args := make([]interface{}, len(ids))
    for i, id := range ids {
        placeholders[i] = fmt.Sprintf("$%d", i+1)
        args[i] = id
    }
    
    query := fmt.Sprintf(`
        SELECT id, id_uuid, name, slug, description, address, phone, 
               cuisine_id, rating, image_url, is_active, is_open, created_at, updated_at
        FROM restaurants WHERE id IN (%s)
    `, strings.Join(placeholders, ","))
    
    rows, err := r.db.Query(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    result := make(map[uuid.UUID]*model.Restaurant)
    for rows.Next() {
        var r model.Restaurant
        rows.Scan(&r.ID, &r.IDUUID, &r.Name, &r.Slug, &r.Description, 
            &r.Address, &r.Phone, &r.CuisineID, &r.Rating, &r.ImageURL,
            &r.IsActive, &r.IsOpen, &r.CreatedAt, &r.UpdatedAt)
        result[r.IDUUID] = &r
    }
    return result, rows.Err()
}

func (r *BatchRepository) GetMenuItemsByRestaurantIDs(ctx context.Context, restaurantIDs []uuid.UUID) (map[uuid.UUID][]*model.MenuItem, error) {
    if len(restaurantIDs) == 0 {
        return map[uuid.UUID][]*model.MenuItem{}, nil
    }
    
    placeholders := make([]string, len(restaurantIDs))
    args := make([]interface{}, len(restaurantIDs))
    for i, id := range restaurantIDs {
        placeholders[i] = fmt.Sprintf("$%d", i+1)
        args[i] = id
    }
    
    query := fmt.Sprintf(`
        SELECT mi.id, mi.id_uuid, mi.restaurant_id, mi.name, mi.description, 
               mi.price, mi.category_id, mi.image_url, mi.is_available,
               mi.created_at, mi.updated_at
        FROM menu_items mi
        WHERE mi.restaurant_id IN (%s)
        ORDER BY mi.restaurant_id, mi.display_order
    `, strings.Join(placeholders, ","))
    
    rows, err := r.db.Query(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    result := make(map[uuid.UUID][]*model.MenuItem)
    for rows.Next() {
        var mi model.MenuItem
        var restaurantID uuid.UUID
        rows.Scan(&mi.ID, &mi.IDUUID, &restaurantID, &mi.Name, &mi.Description,
            &mi.Price, &mi.CategoryID, &mi.ImageURL, &mi.IsAvailable,
            &mi.CreatedAt, &mi.UpdatedAt)
        result[restaurantID] = append(result[restaurantID], &mi)
    }
    return result, rows.Err()
}
```

#### Step 2.1.2: Pipeline Multiple Queries

**New File**: `platform/database/pipeline.go`

```go
package database

import (
    "context"
    "sync"
    
    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgxpool"
)

type Pipeline struct {
    db      *pgxpool.Pool
    queries []PipelineQuery
    mu      sync.Mutex
}

type PipelineQuery struct {
    Query  string
    Args   []interface{}
    Result chan PipelineResult
}

type PipelineResult struct {
    Rows pgx.Rows
    Err  error
}

func NewPipeline(db *pgxpool.Pool) *Pipeline {
    return &Pipeline{db: db}
}

func (p *Pipeline) Add(query string, args []interface{}) <-chan PipelineResult {
    resultCh := make(chan PipelineResult, 1)
    p.mu.Lock()
    p.queries = append(p.queries, PipelineQuery{
        Query:  query,
        Args:   args,
        Result: make(chan PipelineResult, 1),
    })
    p.mu.Unlock()
    return p.queries[len(p.queries)-1].Result
}

func (p *Pipeline) Execute(ctx context.Context) error {
    p.mu.Lock()
    defer p.mu.Unlock()
    
    if len(p.queries) == 0 {
        return nil
    }
    
    batch := &pgx.Batch{}
    for _, q := range p.queries {
        batch.Queue(q.Query, q.Args...)
    }
    
    br := p.db.SendBatch(ctx, batch)
    defer br.Close()
    
    for i, q := range p.queries {
        rows, err := br.Query()
        q.Result <- PipelineResult{Rows: rows, Err: err}
    }
    
    return br.Close()
}
```

#### Step 2.1.3: Catalog Service - Single Query Restaurant + Menu

**File**: `services/catalog/internal/service/catalog_service.go`

```go
// Replace multiple queries with single JOIN query
func (s *CatalogService) GetRestaurantWithMenu(ctx context.Context, id uuid.UUID) (*RestaurantWithMenu, error) {
    query := `
        SELECT 
            r.id, r.id_uuid, r.name, r.slug, r.description, r.address, r.phone,
            r.cuisine_id, r.rating, r.image_url, r.is_active, r.is_open, r.created_at, r.updated_at,
            json_agg(DISTINCT jsonb_build_object(
                'id', mi.id_uuid, 'name', mi.name, 'price', mi.price,
                'category', jsonb_build_object('id', c.id_uuid, 'name', c.name)
            )) FILTER (WHERE mi.id IS NOT NULL) as menu
        FROM restaurants r
        LEFT JOIN menu_items mi ON mi.restaurant_id = r.id
        LEFT JOIN categories c ON c.id = mi.category_id
        WHERE r.id = $1
        GROUP BY r.id
    `
    
    var result RestaurantWithMenu
    err := s.db.QueryRow(ctx, query, id).Scan(
        &result.ID, &result.IDUUID, &result.Name, &result.Slug, &result.Description,
        &result.Address, &result.Phone, &result.CuisineID, &result.Rating,
        &result.ImageURL, &result.IsActive, &result.IsOpen, &result.CreatedAt, &result.UpdatedAt,
        &result.Menu,
    )
    return &result, err
}

// Batch load restaurants for feed
func (s *CatalogService) GetRestaurantsBatch(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]*model.Restaurant, error) {
    if len(ids) == 0 {
        return map[uuid.UUID]*model.Restaurant{}, nil
    }
    
    placeholders := make([]string, len(ids))
    args := make([]interface{}, len(ids))
    for i, id := range ids {
        placeholders[i] = fmt.Sprintf("$%d", i+1)
        args[i] = id
    }
    
    query := fmt.Sprintf("SELECT * FROM restaurants WHERE id IN (%s)", strings.Join(placeholders, ","))
    rows, err := s.db.Query(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    result := make(map[uuid.UUID]*model.Restaurant)
    for rows.Next() {
        var r model.Restaurant
        rows.Scan(&r.ID, &r.IDUUID, &r.Name, &r.Slug, &r.Description, 
            &r.Address, &r.Phone, &r.CuisineID, &r.Rating, &r.ImageURL,
            &r.IsActive, &r.IsOpen, &r.CreatedAt, &r.UpdatedAt)
        result[r.IDUUID] = &r
    }
    return result, rows.Err()
}
```

---

## 2.2 Cache Optimization

### Step 2.2.1: Multi-Level Cache Strategy

**New File**: `platform/cache/multi_level.go`

```go
package cache

import (
    "context"
    "time"
    
    "github.com/redis/go-redis/v9"
)

type MultiLevelCache struct {
    l1     *LocalCache      // In-process, ~10ms TTL
    l2     *RedisCache      // Redis, 5min TTL
    l3     *CacheAside      // Write-through
    stats  *CacheStats
}

type CacheStats struct {
    l1Hits   int64
    l2Hits   int64
    l3Hits   int64
    misses   int64
    errors   int64
}

func NewMultiLevelCache(l1 *LocalCache, l2 *RedisCache, l3 *CacheAside) *MultiLevelCache {
    return &MultiLevelCache{
        l1:    l1,
        l2:    l2,
        l3:    l3,
        stats: &CacheStats{},
    }
}

func (m *MultiLevelCache) Get(ctx context.Context, key string) (interface{}, error) {
    // L1: Local cache (fastest)
    if val, ok := m.l1.Get(key); ok {
        atomic.AddInt64(&m.stats.l1Hits, 1)
        return val, nil
    }
    
    // L2: Redis
    val, err := m.l2.Get(ctx, key)
    if err == nil {
        atomic.AddInt64(&m.stats.l2Hits, 1)
        // Populate L1
        m.l1.Set(key, val, time.Minute)
        return val, nil
    }
    
    // L3: Cache-aside (compute on miss)
    val, err = m.l3.Get(ctx, key, func() (interface{}, error) {
        return nil, ErrCacheMiss
    })
    if err == nil {
        atomic.AddInt64(&m.stats.l3Hits, 1)
        // Populate L1 and L2
        m.l1.Set(key, val, time.Minute)
        m.l2.Set(ctx, key, val, 5*time.Minute)
        return val, nil
    }
    
    atomic.AddInt64(&m.stats.misses, 1)
    return nil, ErrCacheMiss
}

func (m *MultiLevelCache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
    // Write to all levels
    m.l1.Set(key, val, time.Minute)
    m.l2.Set(ctx, key, val, ttl)
    return m.l3.Set(ctx, key, val, ttl)
}

func (m *MultiLevelCache) Stats() CacheStats {
    return CacheStats{
        l1Hits:   atomic.LoadInt64(&m.stats.l1Hits),
        l2Hits:   atomic.LoadInt64(&m.stats.l2Hits),
        l3Hits:   atomic.LoadInt64(&m.stats.l3Hits),
        misses:   atomic.LoadInt64(&m.stats.misses),
        errors:   atomic.LoadInt64(&m.stats.errors),
    }
}
```

---

## 2.3 HTTP/2 & Connection Optimization

### Step 2.3.1: HTTP/2 with Connection Pooling

**File**: `platform/http/client_pool.go`

```go
package http

import (
    "crypto/tls"
    "net/http"
    "sync"
    "time"
)

var clientPool = sync.Pool{
    New: func() interface{} {
        return &http.Client{
            Transport: &http.Transport{
                MaxIdleConns:        500,
                MaxIdleConnsPerHost: 100,
                IdleConnTimeout:     90 * time.Second,
                TLSHandshakeTimeout: 10 * time.Second,
                ExpectContinueTimeout: 1 * time.Second,
                MaxConnsPerHost:     200,
                ResponseHeaderTimeout: 30 * time.Second,
                // HTTP/2
                ForceAttemptHTTP2:     true,
                TLSClientConfig: &tls.Config{
                    InsecureSkipVerify: false,
                },
            },
            Timeout: 30 * time.Second,
        }
    },
}

func GetHTTPClient() *http.Client {
    return clientPool.Get().(*http.Client)
}

func PutHTTPClient(client *http.Client) {
    clientPool.Put(client)
}
```

#### Step 2.3.2: Request Coalescing

**New File**: `platform/http/request_coalescer.go`

```go
package http

import (
    "context"
    "sync"
)

type RequestCoalescer struct {
    mu       sync.Mutex
    inFlight map[string]*coalescedRequest
}

type coalescedRequest struct {
    result chan *coalescedResult
    ctx    context.Context
}

type coalescedResult struct {
    resp *http.Response
    err  error
}

func NewRequestCoalescer() *RequestCoalescer {
    return &RequestCoalescer{
        inFlight: make(map[string]*coalescedRequest),
    }
}

func (rc *RequestCoalescer) Do(ctx context.Context, req *http.Request) (*http.Response, error) {
    key := req.Method + " " + req.URL.String()
    
    rc.mu.Lock()
    if existing, ok := rc.inFlight[key]; ok {
        rc.mu.Unlock()
        select {
        case result := <-existing.result:
            return result.resp, result.err
        case <-ctx.Done():
            return nil, ctx.Done()
        }
    }
    
    cr := &coalescedRequest{
        result: make(chan *coalescedResult, 1),
        ctx:    ctx,
    }
    rc.inFlight[key] = cr
    rc.mu.Unlock()
    
    go func() {
        client := GetHTTPClient()
        defer PutHTTPClient(client)
        
        resp, err := client.Do(req.WithContext(ctx))
        cr.result <- &coalescedResult{resp: resp, err: err}
        close(cr.result)
        
        rc.mu.Lock()
        delete(rc.inFlight, key)
        rc.mu.Unlock()
    }()
    
    select {
    case result := <-cr.result:
        return result.resp, result.err
    case <-ctx.Done():
        return nil, ctx.Err()
    }
}

var GlobalCoalescer = NewRequestCoalescer()
```

#### Step 2.3.3: Update Hedging Middleware

**File**: `services/gateway/internal/middleware/middleware.go`

```go
func NewHedgingMiddleware(cfg HedgingConfig) fiber.Handler {
    // Reuse shared HTTP/2 client
    client := http.GetHTTPClient()
    defer http.PutHTTPClient(client)
    
    router := newHedgeRouterWithClient(cfg, client)
    // ...
}

func newHedgeRouterWithClient(cfg HedgingConfig, client *http.Client) *hedgeRouter {
    return &hedgeRouter{
        client: client,
    }
}
```

---

## Phase 2 Deliverables Checklist

| Task | Status | Verification |
|------|--------|--------------|
| Batch repositories | ☐ | `go test ./services/catalog/...` |
| Pipeline queries | ☐ | `go test ./platform/database/...` |
| Single JOIN queries | ☐ | Query plan analysis |
| Multi-level cache | ☐ | Cache hit rate > 85% |
| HTTP/2 client pool | ☐ | Connection reuse > 95% |
| Request coalescing | ☐ | Deduplication rate > 80% |
| Pipeline queries | ☐ | Query count reduction |

---

# Phase 3: Security & Observability (Week 5-6)

> **Goal**: Production-grade security and full observability stack

## 3.1 RBAC/ABAC Authorization

### Step 3.1.1: Centralized Policy Engine

**New File**: `platform/authz/policy_engine.go`

```go
package authz

import (
    "context"
    "github.com/google/cel-go/cel"
)

type PolicyEngine struct {
    store    PolicyStore
    cache    *PermissionCache
    evaluator *cel.Program
}

type Policy struct {
    ID          string
    Effect      string // "allow" or "deny"
    Resources   []string
    Actions     []string
    Conditions  map[string]interface{} // CEL expressions
    Priority    int
}

type AuthzRequest struct {
    Subject   string
    Tenant    string
    Resource  string
    Action    string
    Context   map[string]interface{}
}

type AuthzDecision struct {
    Allowed bool
    Reason  string
    Policies []string
}

func (e *PolicyEngine) Evaluate(ctx context.Context, req *AuthzRequest) (*AuthzDecision, error) {
    // Check cache
    cacheKey := fmt.Sprintf("%s:%s:%s", req.Subject, req.Resource, req.Action)
    if cached, ok := e.cache.Get(cacheKey); ok {
        return cached, nil
    }
    
    policies := e.store.GetPolicies(ctx, req.Subject)
    decision := &AuthzDecision{Allowed: false}
    
    for _, policy := range policies {
        if e.matches(policy, req) {
            if policy.Effect == "deny" {
                decision = &AuthzDecision{Allowed: false, Reason: "explicit_deny"}
                break
            }
            if policy.Effect == "allow" {
                decision = &AuthzDecision{Allowed: true, Reason: policy.ID}
            }
        }
    }
    
    e.cache.Set(cacheKey, decision, 5*time.Minute)
    return decision, nil
}
```

#### Step 3.1.2: Permission Cache

**New File**: `platform/authz/permission_cache.go`

```go
package authz

import (
    "sync"
    "time"
)

type PermissionCache struct {
    mu      sync.RWMutex
    entries map[string]*PermissionEntry
    ttl     time.Duration
}

type PermissionEntry struct {
    allowed      bool
    expiresAt    time.Time
    permissions  []string
}

func NewPermissionCache(ttl time.Duration) *PermissionCache {
    c := &PermissionCache{
        entries: make(map[string]*PermissionEntry),
        ttl:     ttl,
    }
    go c.cleanupLoop()
    return c
}

func (c *PermissionCache) Get(key string) (*PermissionEntry, bool) {
    c.mu.RLock()
    defer c.mu.RUnlock()
    
    entry, ok := c.entries[key]
    if !ok || time.Now().After(entry.expiresAt) {
        return nil, false
    }
    return entry, true
}

func (c *PermissionCache) Set(key string, entry *PermissionEntry) {
    c.mu.Lock()
    defer c.mu.Unlock()
    
    if len(c.entries) >= 100000 {
        c.evictLRU()
    }
    
    entry.expiresAt = time.Now().Add(c.ttl)
    c.entries[key] = entry
}

func (c *PermissionCache) cleanupLoop() {
    ticker := time.NewTicker(time.Minute)
    for range ticker.C {
        c.mu.Lock()
        now := time.Now()
        for k, v := range c.entries {
            if now.After(v.expiresAt) {
                delete(c.entries, k)
            }
        }
        c.mu.Unlock()
    }
}
```

#### Step 3.1.3: Middleware Integration

**New File**: `platform/auth/rbac_middleware.go`

```go
package auth

import (
    "github.com/gofiber/fiber/v2"
)

func RequirePermission(permission string) fiber.Handler {
    return func(c *fiber.Ctx) error {
        userID := c.Locals("user_id").(string)
        tenantID := c.Locals("tenant_id").(string)
        
        decision, err := policyEngine.Evaluate(c.Context(), &AuthzRequest{
            Subject:  userID,
            Tenant:   tenantID,
            Resource: extractResource(c.Path()),
            Action:   c.Method(),
            Context: map[string]interface{}{
                "path":   c.Path(),
                "method": c.Method(),
                "ip":     c.IP(),
            },
        })
        
        if err != nil || !decision.Allowed {
            return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
                "error":   "FORBIDDEN",
                "message": decision.Reason,
            })
        }
        
        return c.Next()
    }
}

func extractResource(path string) string {
    // /api/v1/restaurants/123 -> restaurants
    parts := strings.Split(strings.TrimPrefix(path, "/api/v1/"), "/")
    if len(parts) > 0 {
        return parts[0]
    }
    return ""
}
```

---

## 3.2 Input Validation & Sanitization

### Step 3.2.1: Centralized Validator

**New File**: `platform/validation/validator.go`

```go
package validation

import (
    "regexp"
    "github.com/gofiber/fiber/v2"
    "github.com/microcosm-cc/bluemonday"
)

type Validator struct {
    rules map[string]ValidationRule
}

type ValidationRule struct {
    Field       string
    Required    bool
    Type        string // "string", "int", "email", "uuid", "phone", "custom"
    MinLength   int
    MaxLength   int
    Pattern     *regexp.Regexp
    Custom      func(value interface{}) error
    Sanitize    func(value string) string
}

var (
    strictPolicy  = bluemonday.StrictPolicy()
    ugcPolicy     = bluemonday.UGCPolicy()
    commentPolicy = bluemonday.NewPolicy().AllowAttrs("href").OnElements("a")
)

func SanitizeInput(input string, policyType string) string {
    switch policyType {
    case "strict":
        return strictPolicy.Sanitize(input)
    case "ugc":
        return ugcPolicy.Sanitize(input)
    case "comment":
        return commentPolicy.Sanitize(input)
    default:
        return strictPolicy.Sanitize(input)
    }
}

func (v *Validator) Validate(c *fiber.Ctx, rules map[string]ValidationRule) error {
    // Validate body
    if err := v.validateBody(c, rules); err != nil {
        return err
    }
    
    // Validate query params
    if err := v.validateQuery(c, rules); err != nil {
        return err
    }
    
    // Validate path params
    return v.validateParams(c, rules)
}

func ValidateRequest(schema interface{}) fiber.Handler {
    return func(c *fiber.Ctx) error {
        req := reflect.New(reflect.TypeOf(schema)).Interface()
        if err := c.BodyParser(req); err != nil {
            return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
                "error": "INVALID_REQUEST",
                "message": err.Error(),
            })
        }
        
        if err := validator.Validate(req); err != nil {
            return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
                "error": "VALIDATION_FAILED",
                "details": err.Error(),
            })
        }
        
        c.Locals("validated_request", req)
        return c.Next()
    }
}

// Request size limits per endpoint
var sizeLimits = map[string]int64{
    "/api/v1/auth/register":       10 * 1024,
    "/api/v1/catalog/restaurants": 100 * 1024,
    "/api/v1/commerce/orders":     50 * 1024,
    "/api/v1/upload":              10 * 1024 * 1024,
    "default":                     100 * 1024,
}

func RequestSizeLimitMiddleware() fiber.Handler {
    return func(c *fiber.Ctx) error {
        limit := sizeLimits["default"]
        if l, ok := sizeLimits[c.Path()]; ok {
            limit = l
        }
        
        if c.Request().Header.ContentLength() > limit {
            return c.Status(fiber.StatusRequestEntityTooLarge).JSON(fiber.Map{
                "error": "REQUEST_TOO_LARGE",
                "max_size": limit,
            })
        }
        return c.Next()
    }
}
```

---

## 3.3 Distributed Tracing

### Step 3.3.1: OpenTelemetry Setup

**New File**: `platform/tracing/otel.go`

```go
package tracing

import (
    "context"
    "os"
    
    "go.opentelemetry.io/otel"
    "go.opentelemetry.io/otel/exporters/jaeger"
    "go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
    "go.opentelemetry.io/otel/propagation"
    "go.opentelemetry.io/otel/sdk/resource"
    "go.opentelemetry.io/otel/sdk/trace"
    semconv "go.opentelemetry.io/otel/semconv/v1.21.0"
)

func InitTracing(serviceName string) (*trace.TracerProvider, error) {
    // Jaeger exporter
    jaegerExporter, err := jaeger.New(jaeger.WithAgentEndpoint(
        jaeger.WithAgentHost("jaeger"),
        jaeger.WithAgentPort("6831"),
    ))
    if err != nil {
        return nil, err
    }
    
    // OTLP exporter for Grafana Tempo
    otlpExporter, err := otlptracehttp.New(ctx, otlptracehttp.WithEndpoint("tempo:4318"))
    if err != nil {
        return nil, err
    }
    
    // Resource
    res, _ := resource.New(ctx,
        resource.WithAttributes(
            semconv.ServiceName(serviceName),
            semconv.DeploymentEnvironment(os.Getenv("ENVIRONMENT")),
            semconv.ServiceVersion(os.Getenv("VERSION")),
        ),
    )
    
    // Sampler: 10% default, 100% for errors
    sampler := trace.ParentBased(trace.TraceIDRatioBased(0.1))
    
    tp := trace.NewTracerProvider(
        trace.WithBatcher(jaegerExporter, trace.WithBatchTimeout(5*time.Second)),
        trace.WithBatcher(otlpExporter, trace.WithBatchTimeout(5*time.Second)),
        trace.WithResource(res),
        trace.WithSampler(sampler),
    )
    
    otel.SetTracerProvider(tp)
    otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
        propagation.TraceContext{},
        propagation.Baggage{},
    ))
    
    return tp, nil
}
```

#### Step 3.3.2: Instrumented HTTP Client

**New File**: `platform/http/traced_client.go`

```go
package http

import (
    "context"
    "time"
    
    "go.opentelemetry.io/otel"
    "go.opentelemetry.io/otel/attribute"
    "go.opentelemetry.io/otel/codes"
    "go.opentelemetry.io/otel/propagation"
    "go.opentelemetry.io/otel/trace"
)

type TracedHTTPClient struct {
    client *http.Client
    tracer trace.Tracer
}

func NewTracedHTTPClient() *TracedHTTPClient {
    return &TracedHTTPClient{
        client: &http.Client{
            Transport: &http.Transport{
                MaxIdleConns:        500,
                MaxIdleConnsPerHost: 100,
                IdleConnTimeout:     90 * time.Second,
                ForceAttemptHTTP2:   true,
            },
            Timeout: 30 * time.Second,
        },
        tracer: otel.Tracer("http-client"),
    }
}

func (c *TracedHTTPClient) Do(ctx context.Context, req *http.Request) (*http.Response, error) {
    ctx, span := c.tracer.Start(ctx, "HTTP "+req.Method,
        trace.WithAttributes(
            attribute.String("http.method", req.Method),
            attribute.String("http.url", req.URL.String()),
            attribute.String("http.scheme", req.URL.Scheme),
            attribute.String("http.host", req.Host),
        ),
    )
    defer span.End()
    
    // Inject trace context
    otel.GetTextMapPropagator().Inject(ctx, propagation.HeaderCarrier(req.Header))
    
    start := time.Now()
    resp, err := c.client.Do(req.WithContext(ctx))
    duration := time.Since(start)
    
    span.SetAttributes(
        attribute.Int("http.status_code", resp.StatusCode),
        attribute.Int64("http.response_size", resp.ContentLength),
        attribute.Float64("http.duration_ms", float64(duration.Milliseconds())),
    )
    
    if err != nil {
        span.RecordError(err)
        span.SetStatus(codes.Error, err.Error())
    } else if resp.StatusCode >= 400 {
        span.SetStatus(codes.Error, "HTTP "+resp.Status)
    }
    
    return resp, err
}
```

#### Step 3.3.3: Database Tracing

**New File**: `platform/database/traced_pgx.go`

```go
package database

import (
    "context"
    "time"
    
    "github.com/jackc/pgx/v5"
    "go.opentelemetry.io/otel/attribute"
    "go.opentelemetry.io/otel/codes"
    "go.opentelemetry.io/otel/trace"
)

type TracedPgxPool struct {
    *pgxpool.Pool
    tracer trace.Tracer
}

func NewTracedPgxPool(pool *pgxpool.Pool) *TracedPgxPool {
    return &TracedPgxPool{
        Pool:   pool,
        tracer: otel.Tracer("database"),
    }
}

func (p *TracedPgxPool) Query(ctx context.Context, sql string, args ...interface{}) (pgx.Rows, error) {
    ctx, span := p.tracer.Start(ctx, "DB Query",
        trace.WithAttributes(
            attribute.String("db.system", "postgresql"),
            attribute.String("db.operation", extractOperation(sql)),
            attribute.String("db.statement", sanitizeSQL(sql)),
        ),
    )
    defer span.End()
    
    start := time.Now()
    rows, err := p.Pool.Query(ctx, sql, args...)
    duration := time.Since(start)
    
    span.SetAttributes(attribute.Int64("db.duration_ms", duration.Milliseconds()))
    
    if err != nil {
        span.RecordError(err)
        span.SetStatus(codes.Error, err.Error())
    }
    
    return rows, err
}

func extractOperation(sql string) string {
    // Extract SELECT/INSERT/UPDATE/DELETE
    // ...
    return "SELECT"
}

func sanitizeSQL(sql string) string {
    // Remove sensitive data
    // ...
    return sql
}
```

#### Step 3.3.4: Fiber Middleware

**New File**: `platform/middleware/tracing.go`

```go
package middleware

import (
    "github.com/gofiber/fiber/v2"
    "go.opentelemetry.io/otel"
    "go.opentelemetry.io/otel/attribute"
    "go.opentelemetry.io/otel/codes"
    "go.opentelemetry.io/otel/propagation"
    "go.opentelemetry.io/otel/trace"
)

func TracingMiddleware(tracer trace.Tracer) fiber.Handler {
    return func(c *fiber.Ctx) error {
        // Extract parent context
        ctx := otel.GetTextMapPropagator().Extract(c.UserContext(), 
            propagation.HeaderCarrier(c.GetReqHeaders()))
        
        ctx, span := tracer.Start(ctx, c.Method()+" "+c.Path(),
            trace.WithAttributes(
                attribute.String("http.method", c.Method()),
                attribute.String("http.url", c.OriginalURL()),
                attribute.String("http.scheme", c.Protocol()),
                attribute.String("http.host", c.Hostname()),
                attribute.String("http.target", c.Path()),
                attribute.String("http.flavor", c.Protocol()),
                attribute.String("net.peer.ip", c.IP()),
            ),
        )
        defer span.End()
        
        c.SetUserContext(ctx)
        
        // Inject trace context into response headers
        otel.GetTextMapPropagator().Inject(ctx, propagation.HeaderCarrier(c.Response().Header()))
        
        err := c.Next()
        
        span.SetAttributes(attribute.Int("http.status_code", c.Response().StatusCode()))
        
        if err != nil {
            span.RecordError(err)
            span.SetStatus(codes.Error, err.Error())
        }
        
        return err
    }
}
```

---

## 3.4 Metrics & SLO Tracking

### Step 3.4.1: Business Metrics

**New File**: `platform/metrics/business.go`

```go
package metrics

import (
    "github.com/prometheus/client_golang/prometheus"
    "github.com/prometheus/client_golang/prometheus/promauto"
)

var (
    // Orders
    ordersCreated = promauto.NewCounterVec(prometheus.CounterOpts{
        Name: "orders_created_total",
        Help: "Total orders created",
    }, []string{"service", "status", "payment_method"})
    
    orderValue = promauto.NewHistogramVec(prometheus.HistogramOpts{
        Name:    "order_value_usd",
        Help:    "Order value in USD",
        Buckets: []float64{10, 25, 50, 100, 250, 500, 1000},
    }, []string{"service", "restaurant_id"})
    
    // Users
    activeUsers = promauto.NewGaugeVec(prometheus.GaugeOpts{
        Name: "active_users",
        Help: "Currently active users",
    }, []string{"service", "tenant"})
    
    userSignups = promauto.NewCounterVec(prometheus.CounterOpts{
        Name: "user_signups_total",
        Help: "Total user signups",
    }, []string{"service", "source"})
    
    // Payments
    paymentLatency = promauto.NewHistogramVec(prometheus.HistogramOpts{
        Name:    "payment_latency_seconds",
        Help:    "Payment processing latency",
        Buckets: []float64{0.1, 0.5, 1, 2, 5, 10, 30},
    }, []string{"service", "payment_method", "status"})
    
    // Delivery
    deliveryTime = promauto.NewHistogramVec(prometheus.HistogramOpts{
        Name:    "delivery_time_minutes",
        Help:    "Delivery time in minutes",
        Buckets: []float64{15, 30, 45, 60, 90, 120, 180},
    }, []string{"service", "zone"})
)
```

#### Step 3.4.2: SLO/SLI Tracking

**New File**: `platform/metrics/slo.go`

```go
package metrics

import (
    "sync"
    "time"
    
    "github.com/prometheus/client_golang/prometheus"
    "github.com/prometheus/client_golang/prometheus/promauto"
)

type SLOConfig struct {
    Service     string
    SLI         string
    Target      float64
    Window      time.Duration
    ErrorBudget float64
}

type SLOTracker struct {
    configs map[string]*SLOConfig
    metrics *PrometheusMetrics
    mu      sync.RWMutex
}

func (t *SLOTracker) RecordRequest(service, endpoint string, latency time.Duration, err error) {
    // Record latency
    latencyHistogram.WithLabelValues(service, endpoint).Observe(latency.Seconds())
    
    // Record error
    if err != nil {
        errorCounter.WithLabelValues(service, endpoint, classifyError(err)).Inc()
    }
    
    // Check SLO
    key := service + ":" + endpoint
    t.mu.RLock()
    config, ok := t.configs[key]
    t.mu.RUnlock()
    
    if ok {
        // Update error budget
        // ...
    }
}

var (
    latencyHistogram = promauto.NewHistogramVec(prometheus.HistogramOpts{
        Name:    "http_request_duration_seconds",
        Help:    "HTTP request latency",
        Buckets: []float64{0.01, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10},
    }, []string{"service", "endpoint"})
    
    errorCounter = promauto.NewCounterVec(prometheus.CounterOpts{
        Name: "http_errors_total",
        Help: "Total HTTP errors",
    }, []string{"service", "endpoint", "error_type"})
)
```

---

## Phase 3 Deliverables Checklist

| Task | Status | Verification |
|------|--------|--------------|
| RBAC/ABAC engine | ☐ | `go test ./platform/authz/...` |
| Permission cache | ☐ | Cache hit rate > 90% |
| Centralized validator | ☐ | `go test ./platform/validation/...` |
| XSS sanitization | ☐ | XSS payloads blocked |
| Request size limits | ☐ | 413 responses for oversized |
| Security headers | ☐ | CSP, HSTS, X-Frame-Options |
| mTLS service-to-service | ☐ | TLS handshake verified |
| OpenTelemetry setup | ☐ | Traces in Jaeger/Tempo |
| Traced HTTP client | ☐ | Spans for all upstream calls |
| Traced database | ☐ | DB spans with query info |
| Business metrics | ☐ | Metrics in Prometheus |
| SLO tracking | ☐ | Error budget alerts |
| Distributed metrics | ☐ | Aggregated in Grafana |

---

# Phase 4: Advanced Features & Validation (Week 7-8)

> **Goal**: Production hardening, chaos engineering, load validation

## 4.1 API Versioning & Deprecation

**New File**: `platform/middleware/apideprecation.go`

```go
package middleware

import (
    "time"
    "github.com/gofiber/fiber/v2"
)

type APIDeprecationConfig struct {
    Versions      map[string]APIDeprecationRule
    HeaderName    string
    WarnDays      int
    SunsetDate    map[string]time.Time
    DefaultAction string
}

type APIDeprecationRule struct {
    Version          string
    Deprecated       bool
    SunsetDate       time.Time
    Replacement      string
    WarningMsg       string
    Paths            []string
    BlockAfterSunset bool
}

func NewAPIDeprecationMiddleware(cfg APIDeprecationConfig) fiber.Handler {
    if cfg.HeaderName == "" {
        cfg.HeaderName = "X-API-Version"
    }
    
    return func(c *fiber.Ctx) error {
        version := extractAPIVersion(c.Path())
        if version == "" {
            version = c.Get(cfg.HeaderName)
        }
        if version == "" {
            version = "v1"
        }
        
        rule, ok := cfg.Versions[version]
        if !ok || !rule.Deprecated {
            return c.Next()
        }
        
        now := time.Now()
        daysUntilSunset := 0
        if !rule.SunsetDate.IsZero() {
            daysUntilSunset = int(rule.SunsetDate.Sub(now).Hours() / 24)
        }
        
        // Check sunset
        if !rule.SunsetDate.IsZero() && now.After(rule.SunsetDate) {
            if rule.BlockAfterSunset || cfg.DefaultAction == "block" {
                return c.Status(fiber.StatusGone).JSON(fiber.Map{
                    "error":       "API version sunset",
                    "version":     version,
                    "replacement": rule.Replacement,
                    "sunset_date": rule.SunsetDate.Format(time.RFC3339),
                })
            }
        }
        
        // Add headers
        c.Set("Deprecation", "true")
        if !rule.SunsetDate.IsZero() {
            c.Set("Sunset", rule.SunsetDate.Format(http.TimeFormat))
        }
        if rule.Replacement != "" {
            c.Set("Link", `<`+rule.Replacement+`>; rel="successor-version"`)
        }
        
        // Warn if within warning period
        if daysUntilSunset > 0 && daysUntilSunset <= cfg.WarnDays {
            c.Set("Warning", `299 - "`+rule.WarningMsg+`"`)
        }
        
        return c.Next()
    }
}

func extractAPIVersion(path string) string {
    // /api/v1/users -> v1
    parts := splitPath(path)
    if len(parts) >= 2 && parts[0] == "api" {
        return parts[1]
    }
    return ""
}
```

---

## 4.2 Chaos Engineering

**New File**: `platform/chaos/injector.go`

```go
package chaos

import (
    "context"
    "math/rand"
    "time"
)

type ChaosInjector struct {
    enabled    bool
    latencyPct float64
    errorPct   float64
    latencyMs  int
    mu         sync.RWMutex
}

func NewChaosInjector() *ChaosInjector {
    return &ChaosInjector{
        enabled: false,
    }
}

func (c *ChaosInjector) Enable() {
    c.mu.Lock()
    defer c.mu.Unlock()
    c.enabled = true
}

func (c *ChaosInjector) Configure(latencyPct, errorPct float64, latencyMs int) {
    c.mu.Lock()
    defer c.mu.Unlock()
    c.latencyPct = latencyPct
    c.errorPct = errorPct
    c.latencyMs = latencyMs
}

func (c *ChaosInjector) Inject(ctx context.Context, fn func() error) error {
    c.mu.RLock()
    enabled := c.enabled
    latencyPct := c.latencyPct
    errorPct := c.errorPct
    latencyMs := c.latencyMs
    c.mu.RUnlock()
    
    if !enabled {
        return fn()
    }
    
    // Inject latency
    if rand.Float64() < latencyPct {
        time.Sleep(time.Duration(latencyMs) * time.Millisecond)
    }
    
    // Inject error
    if rand.Float64() < errorPct {
        return ErrChaosInjected
    }
    
    return fn()
}

// Middleware
func ChaosMiddleware(injector *ChaosInjector) fiber.Handler {
    return func(c *fiber.Ctx) error {
        return injector.Inject(c.UserContext(), c.Next)
    }
}
```

---

## 4.3 Load Testing & Validation

### Step 4.3.1: Load Test Script

**New File**: `scripts/load_test.go`

```go
package main

import (
    "context"
    "flag"
    "fmt"
    "sync"
    "time"
    
    "github.com/valyala/fasthttp"
)

func main() {
    url := flag.String("url", "http://localhost:8080/api/v1/restaurants", "Target URL")
    concurrency := flag.Int("c", 200, "Concurrency")
    requests := flag.Int("n", 100000, "Total requests")
    duration := flag.Duration("d", 0, "Duration (0 = infinite)")
    
    flag.Parse()
    
    client := &fasthttp.Client{
        MaxConnsPerHost:     *concurrency * 2,
        MaxIdleConnDuration: 90 * time.Second,
        ReadTimeout:         30 * time.Second,
        WriteTimeout:        30 * time.Second,
    }
    
    var wg sync.WaitGroup
    results := make(chan Result, *requests)
    
    start := time.Now()
    deadline := time.Time{}
    if *duration > 0 {
        deadline = start.Add(*duration)
    }
    
    // Workers
    for i := 0; i < *concurrency; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            req := fasthttp.AcquireRequest()
            resp := fasthttp.AcquireResponse()
            defer fasthttp.ReleaseRequest(req)
            defer fasthttp.ReleaseResponse(resp)
            
            req.SetRequestURI(*url)
            req.Header.SetMethod("GET")
            req.Header.Set("Authorization", "Bearer "+getTestToken())
            
            for {
                if *duration > 0 && time.Now().After(deadline) {
                    break
                }
                
                start := time.Now()
                err := client.Do(req, resp)
                latency := time.Since(start)
                
                results <- Result{
                    Latency: latency,
                    Status:  resp.StatusCode(),
                    Error:   err,
                }
                
                if *requests > 0 {
                    // Rate limiting
                    time.Sleep(time.Second / time.Duration(*concurrency/100))
                }
            }
        }()
    }
    
    wg.Wait()
    close(results)
    
    // Aggregate results
    var total, success, errors int64
    var latencies []time.Duration
    
    for r := range results {
        total++
        latencies = append(latencies, r.Latency)
        if r.Error == nil && r.Status == 200 {
            success++
        } else {
            errors++
        }
    }
    
    // Print percentiles
    printPercentiles(latencies, success, errors, time.Since(start))
}

type Result struct {
    Latency time.Duration
    Status  int
    Error   error
}

func printPercentiles(latencies []time.Duration, success, errors int64, duration time.Duration) {
    // Sort and calculate percentiles
    // ...
}
```

---

## Phase 4 Deliverables Checklist

| Task | Status | Verification |
|------|--------|--------------|
| API versioning | ☐ | Deprecation headers present |
| Chaos engineering | ☐ | Latency/error injection works |
| Load test 100K TPS | ☐ | `go run scripts/load_test.go -n 100000 -c 200` |
| Runbook documentation | ☐ | `docs/runbooks/` exists |
| Architecture diagrams | ☐ | `docs/architecture/` exists |
| Post-mortem templates | ☐ | `docs/incidents/template.md` exists |

---

# Appendix: Configuration Reference

## Environment Variables

### Database
```bash
DATABASE_URL=postgres://user:pass@host:5432/db?sslmode=disable
GATEWAY_DB_MAX_CONNS=500
GATEWAY_DB_MIN_CONNS=100
SERVICE_DB_MAX_CONNS=500
```

### Redis
```bash
REDIS_URL=redis://localhost:6379
REDIS_POOL_SIZE=500
REDIS_MIN_IDLE=100
REDIS_CLUSTER_MODE=false
```

### JWT
```bash
JWT_PRIVATE_KEY=-----BEGIN RSA PRIVATE KEY-----...
JWT_ISSUER=bhukkad-auth
JWT_AUDIENCE=bhukkad-api
JWKS_URL=http://identity-service:8080/.well-known/jwks.json
```

### Rate Limiting
```bash
RATE_LIMIT_RPS=1000
RATE_LIMIT_WINDOW=60
RATE_LIMIT_PER_TENANT=true
RATE_LIMIT_PER_USER=true
```

### Observability
```bash
OTLP_ENDPOINT=tempo:4318
JAEGER_AGENT_HOST=jaeger
JAEGER_AGENT_PORT=6831
OTEL_SERVICE_NAME=gateway
OTEL_SAMPLER_RATIO=0.1
```

### Feature Flags
```bash
FF_NEW_CACHE=true
FF_ADAPTIVE_RATE_LIMIT=true
FF_CHAOS_ENGINEERING=false
```

---

# Appendix: Rollback Procedures

## Database Migrations

```bash
# Rollback last migration
migrate -path migrations -database "$DATABASE_URL" down 1

# Verify
psql $DATABASE_URL -c "SELECT * FROM schema_migrations ORDER BY version DESC LIMIT 5"
```

## Service Rollback

```bash
# Kubernetes
kubectl rollout undo deployment/gateway -n bhukkad
kubectl rollout status deployment/gateway -n bhukkad

# Docker Compose
docker-compose pull gateway:v1.2.3
docker-compose up -d gateway
```

## Configuration Rollback

```bash
# Git-based config
git checkout v1.2.3 -- config/
kubectl apply -f config/
```

---

# Appendix: Monitoring Dashboards

## Grafana Dashboard JSON

```json
{
  "dashboard": {
    "title": "Bhukkad 100K TPS Overview",
    "panels": [
      {
        "title": "Requests Per Second",
        "targets": [{"expr": "rate(http_requests_total[1m])"}]
      },
      {
        "title": "Latency p50/p95/p99",
        "targets": [
          {"expr": "histogram_quantile(0.50, rate(http_request_duration_seconds_bucket[5m]))"},
          {"expr": "histogram_quantile(0.95, rate(http_request_duration_seconds_bucket[5m]))"},
          {"expr": "histogram_quantile(0.99, rate(http_request_duration_seconds_bucket[5m]))"}
        ]
      },
      {
        "title": "Error Rate",
        "targets": [{"expr": "rate(http_errors_total[5m])"}]
      },
      {
        "title": "Cache Hit Rate",
        "targets": [{"expr": "rate(gateway_cache_hits_total{result=\"hit\"}[5m]) / rate(gateway_cache_hits_total[5m])"}]
      },
      {
        "title": "DB Connection Pool",
        "targets": [
          {"expr": "pgx_pool_acquired_connections"},
          {"expr": "pgx_pool_idle_connections"},
          {"expr": "pgx_pool_max_connections"}
        ]
      },
      {
        "title": "Redis Connections",
        "targets": [{"expr": "redis_connected_clients"}]
      },
      {
        "title": "GC Pause",
        "targets": [{"expr": "go_gc_duration_seconds{quantile=\"0.99\"}"}]
      },
      {
        "title": "Error Budget",
        "targets": [{"expr": "1 - (rate(http_errors_total[5m]) / rate(http_requests_total[5m]))"}]
      }
    ]
  }
}
```

---

## Final Validation Checklist

### Pre-Launch
- [ ] All 67 test packages pass
- [ ] 100K TPS load test passes (10 min sustained)
- [ ] p99 latency < 50ms
- [ ] Error rate < 0.1%
- [ ] Cache hit rate > 85%
- [ ] DB connection efficiency > 85%
- [ ] GC pause p99 < 5ms
- [ ] All security headers present
- [ ] JWT denylist functional
- [ ] Token binding validated
- [ ] Refresh token rotation working
- [ ] mTLS between services
- [ ] OpenTelemetry traces visible
- [ ] SLO alerts configured
- [ ] Runbooks documented
- [ ] Chaos engineering validated
- [ ] Load test 100K TPS for 10 min

### Post-Launch (First 24h)
- [ ] Monitor error budget burn rate
- [ ] Verify auto-scaling triggers
- [ ] Check cache hit rates
- [ ] Review slow query logs
- [ ] Confirm alerting works
- [ ] Validate backup/restore

---

**Document Version**: 1.0  
**Last Updated**: 2026-12-13  
**Author**: Platform Engineering Team  
**Next Review**: 2026-12-20
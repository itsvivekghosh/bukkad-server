package testutil

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/bhukkad/platform/database/gormx/plugin"
)

// TenantFixture represents a test tenant
type TenantFixture struct {
	ID        uuid.UUID
	Name      string
	Slug      string
	Domain    *string
	Status    string
	Settings  map[string]string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// NewTenantFixture creates a new tenant fixture with defaults
func NewTenantFixture(opts ...TenantOption) *TenantFixture {
	f := &TenantFixture{
		ID:        uuid.New(),
		Name:      "Test Tenant",
		Slug:      "test-tenant",
		Status:    "active",
		Settings:  map[string]string{"theme": "light"},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	for _, opt := range opts {
		opt(f)
	}
	return f
}

// TenantOption is a functional option for TenantFixture
type TenantOption func(*TenantFixture)

func WithTenantID(id uuid.UUID) TenantOption {
	return func(f *TenantFixture) { f.ID = id }
}

func WithTenantName(name string) TenantOption {
	return func(f *TenantFixture) { f.Name = name }
}

func WithTenantSlug(slug string) TenantOption {
	return func(f *TenantFixture) { f.Slug = slug }
}

func WithTenantStatus(status string) TenantOption {
	return func(f *TenantFixture) { f.Status = status }
}

// UserFixture represents a test user
type UserFixture struct {
	ID           uuid.UUID
	Email        string
	PasswordHash string
	FirstName    string
	LastName     string
	Phone        *string
	Roles        []string
	Scopes       []string
	TenantID     uuid.UUID
	IsActive     bool
	IsVerified   bool
	EmailVerified bool
	PhoneVerified bool
	MFAEnabled   bool
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// NewUserFixture creates a new user fixture with defaults
func NewUserFixture(tenantID uuid.UUID, opts ...UserOption) *UserFixture {
	f := &UserFixture{
		ID:           uuid.New(),
		Email:        "test@example.com",
		PasswordHash: "$2a$10$hash", // bcrypt hash
		FirstName:    "Test",
		LastName:     "User",
		Roles:        []string{"user"},
		Scopes:       []string{},
		TenantID:     tenantID,
		IsActive:     true,
		IsVerified:   true,
		EmailVerified: true,
		PhoneVerified: false,
		MFAEnabled:   false,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	for _, opt := range opts {
		opt(f)
	}
	return f
}

// UserOption is a functional option for UserFixture
type UserOption func(*UserFixture)

func WithUserID(id uuid.UUID) UserOption {
	return func(f *UserFixture) { f.ID = id }
}

func WithUserEmail(email string) UserOption {
	return func(f *UserFixture) { f.Email = email }
}

func WithUserRoles(roles []string) UserOption {
	return func(f *UserFixture) { f.Roles = roles }
}

func WithUserScopes(scopes []string) UserOption {
	return func(f *UserFixture) { f.Scopes = scopes }
}

func WithUserActive(active bool) UserOption {
	return func(f *UserFixture) { f.IsActive = active }
}

// ContextWithTenant returns a context with tenant ID set
func ContextWithTenant(ctx context.Context, tenantID uuid.UUID) context.Context {
	return plugin.WithTenantID(ctx, tenantID)
}

// ContextWithPlatformAdmin returns a context with platform admin flag
func ContextWithPlatformAdmin(ctx context.Context) context.Context {
	return plugin.WithPlatformAdmin(ctx)
}

// ContextWithUser returns a context with user ID set
func ContextWithUser(ctx context.Context, userID uuid.UUID) context.Context {
	return context.WithValue(ctx, "user_id", userID)
}

// ContextWithTrace returns a context with trace ID set
func ContextWithTrace(ctx context.Context, traceID string) context.Context {
	return context.WithValue(ctx, "trace_id", traceID)
}
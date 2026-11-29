package tenant

import (
	"context"
	"fmt"
	"time"
)

// Tenant represents a tenant entity.
type Tenant struct {
	ID         int64     `json:"id" db:"id"`
	Name       string    `json:"name" db:"name"`
	Domain     string    `json:"domain" db:"domain"`
	BrandName  string    `json:"brand_name" db:"brand_name"`
	LogoURL    string    `json:"logo_url,omitempty" db:"logo_url"`
	ThemeColor string    `json:"theme_color,omitempty" db:"theme_color"`
	Currency   string    `json:"currency" db:"currency"`
	IsActive   bool      `json:"is_active" db:"is_active"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time `json:"updated_at" db:"updated_at"`
}

// ContextKey is the context key type for tenant.
type ContextKey string

const (
	// TenantContextKey is the context key for tenant.
	TenantContextKey ContextKey = "tenant"
)

// FromContext extracts the tenant from context.
func FromContext(ctx context.Context) (*Tenant, bool) {
	val := ctx.Value(TenantContextKey)
	if val == nil {
		return nil, false
	}
	tenant, ok := val.(*Tenant)
	return tenant, ok
}

// ToContext adds a tenant to context.
func ToContext(ctx context.Context, tenant *Tenant) context.Context {
	return context.WithValue(ctx, TenantContextKey, tenant)
}

// Required extracts the tenant from context and returns an error if missing.
func Required(ctx context.Context) (*Tenant, error) {
	tenant, ok := FromContext(ctx)
	if !ok {
		return nil, fmt.Errorf("tenant not found in context")
	}
	return tenant, nil
}

// IsActiveEnabled checks if the tenant is active.
func (t *Tenant) IsActiveEnabled() bool {
	return t.IsActive
}
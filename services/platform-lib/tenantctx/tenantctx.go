package tenantctx

import (
	"context"
)

// TenantKey is the context key for tenant information.
type TenantKey string

const (
	TenantIDKey    TenantKey = "tenant_id"
	TenantNameKey  TenantKey = "tenant_name"
	TenantScopeKey TenantKey = "tenant_scope"
)

// TenantContext holds tenant information.
type TenantContext struct {
	ID       string
	Name     string
	Scope    string
	Metadata map[string]string
}

// FromContext extracts TenantContext from context.
func FromContext(ctx context.Context) (*TenantContext, bool) {
	if tc, ok := ctx.Value(TenantIDKey).(*TenantContext); ok {
		return tc, true
	}
	// Fallback to individual values
	id, _ := ctx.Value(TenantIDKey).(string)
	name, _ := ctx.Value(TenantNameKey).(string)
	scope, _ := ctx.Value(TenantScopeKey).(string)
	if id == "" && name == "" && scope == "" {
		return nil, false
	}
	return &TenantContext{
		ID:    id,
		Name:  name,
		Scope: scope,
	}, true
}

// WithTenantID adds tenant ID to context.
func WithTenantID(ctx context.Context, tenantID string) context.Context {
	return context.WithValue(ctx, TenantIDKey, tenantID)
}

// WithTenantName adds tenant name to context.
func WithTenantName(ctx context.Context, tenantName string) context.Context {
	return context.WithValue(ctx, TenantNameKey, tenantName)
}

// WithTenantScope adds tenant scope to context.
func WithTenantScope(ctx context.Context, tenantScope string) context.Context {
	return context.WithValue(ctx, TenantScopeKey, tenantScope)
}

// WithTenantContext adds full TenantContext to context.
func WithTenantContext(ctx context.Context, tc *TenantContext) context.Context {
	return context.WithValue(ctx, TenantIDKey, tc)
}

// GetTenantID extracts tenant ID from context.
func GetTenantID(ctx context.Context) string {
	if tc, ok := FromContext(ctx); ok {
		return tc.ID
	}
	return ""
}

// GetTenantName extracts tenant name from context.
func GetTenantName(ctx context.Context) string {
	if tc, ok := FromContext(ctx); ok {
		return tc.Name
	}
	return ""
}

// GetTenantScope extracts tenant scope from context.
func GetTenantScope(ctx context.Context) string {
	if tc, ok := FromContext(ctx); ok {
		return tc.Scope
	}
	return ""
}

// RequireTenantID returns tenant ID from context or empty string if not present.
func RequireTenantID(ctx context.Context) (string, error) {
	id := GetTenantID(ctx)
	if id == "" {
		return "", ErrTenantNotFound
	}
	return id, nil
}

// ErrTenantNotFound is returned when tenant is not in context.
var ErrTenantNotFound = &TenantError{Message: "tenant not found in context"}

type TenantError struct {
	Message string
}

func (e *TenantError) Error() string {
	return e.Message
}

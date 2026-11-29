package tenantctx

import (
	"context"
	"testing"
)

func TestTenantContext(t *testing.T) {
	ctx := context.Background()

	// Initially no tenant
	if _, ok := FromContext(ctx); ok {
		t.Fatal("expected no tenant in empty context")
	}

	// Set tenant ID
	ctx = WithTenantID(ctx, "tenant-123")
	if GetTenantID(ctx) != "tenant-123" {
		t.Fatal("expected tenant ID tenant-123")
	}
	if GetTenantName(ctx) != "" {
		t.Fatal("expected empty tenant name")
	}

	// Set tenant name
	ctx = WithTenantName(ctx, "My Tenant")
	if GetTenantName(ctx) != "My Tenant" {
		t.Fatal("expected tenant name My Tenant")
	}

	// Set tenant scope
	ctx = WithTenantScope(ctx, "scope-a")
	if GetTenantScope(ctx) != "scope-a" {
		t.Fatal("expected tenant scope scope-a")
	}

	// Set full tenant context
	tc := &TenantContext{
		ID:    "tenant-456",
		Name:  "Other Tenant",
		Scope: "scope-b",
		Metadata: map[string]string{"key": "value"},
	}
	ctx = WithTenantContext(ctx, tc)
	retrieved, ok := FromContext(ctx)
	if !ok {
		t.Fatal("expected tenant context")
	}
	if retrieved.ID != "tenant-456" {
		t.Fatalf("expected tenant ID tenant-456, got %s", retrieved.ID)
	}
	if retrieved.Name != "Other Tenant" {
		t.Fatalf("expected tenant name Other Tenant, got %s", retrieved.Name)
	}
	if retrieved.Scope != "scope-b" {
		t.Fatalf("expected tenant scope scope-b, got %s", retrieved.Scope)
	}
}

func TestRequireTenantID(t *testing.T) {
	ctx := context.Background()
	if _, err := RequireTenantID(ctx); err == nil {
		t.Fatal("expected error for missing tenant ID")
	}

	ctx = WithTenantID(ctx, "tenant-789")
	id, err := RequireTenantID(ctx)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id != "tenant-789" {
		t.Fatalf("expected tenant ID tenant-789, got %s", id)
	}
}

func TestTenantError(t *testing.T) {
	err := &TenantError{Message: "test error"}
	if err.Error() != "test error" {
		t.Fatalf("expected 'test error', got %s", err.Error())
	}
}

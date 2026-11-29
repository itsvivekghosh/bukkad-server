package tenant

import (
	"context"
	"testing"
	"time"
)

func TestTenant(t *testing.T) {
	tenant := &Tenant{
		ID:         1,
		Name:       "Test Tenant",
		Domain:     "test.example.com",
		BrandName:  "Test Brand",
		Currency:   "INR",
		IsActive:   true,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	if tenant.ID != 1 {
		t.Fatalf("expected ID 1, got %d", tenant.ID)
	}
	if tenant.Name != "Test Tenant" {
		t.Fatalf("expected name Test Tenant, got %s", tenant.Name)
	}
	if tenant.Domain != "test.example.com" {
		t.Fatalf("expected domain test.example.com, got %s", tenant.Domain)
	}
	if tenant.Currency != "INR" {
		t.Fatalf("expected currency INR, got %s", tenant.Currency)
	}
	if !tenant.IsActive {
		t.Fatal("expected IsActive true")
	}
}

func TestTenant_IsActive(t *testing.T) {
	tenant := &Tenant{
		ID:       1,
		IsActive: true,
	}

	if !tenant.IsActiveEnabled() {
		t.Fatal("expected IsActive true")
	}

	tenant.IsActive = false
	if tenant.IsActiveEnabled() {
		t.Fatal("expected IsActive false")
	}
}

func TestTenant_FromContext(t *testing.T) {
	tenant := &Tenant{
		ID:     1,
		Name:   "Test Tenant",
		Domain: "test.example.com",
	}

	ctx := context.Background()
	ctx = ToContext(ctx, tenant)

	retrieved, ok := FromContext(ctx)
	if !ok {
		t.Fatal("expected tenant in context")
	}
	if retrieved.ID != 1 {
		t.Fatalf("expected ID 1, got %d", retrieved.ID)
	}
	if retrieved.Name != "Test Tenant" {
		t.Fatalf("expected name Test Tenant, got %s", retrieved.Name)
	}
}

func TestTenant_FromContextNotFound(t *testing.T) {
	ctx := context.Background()

	_, ok := FromContext(ctx)
	if ok {
		t.Fatal("expected not found for missing tenant")
	}
}

func TestTenant_Required(t *testing.T) {
	tenant := &Tenant{
		ID:     1,
		Name:   "Test Tenant",
		Domain: "test.example.com",
	}

	ctx := ToContext(context.Background(), tenant)

	tenant, err := Required(ctx)
	if err != nil {
		t.Fatalf("failed to get tenant: %v", err)
	}
	if tenant.ID != 1 {
		t.Fatalf("expected ID 1, got %d", tenant.ID)
	}
}

func TestTenant_RequiredNotFound(t *testing.T) {
	ctx := context.Background()

	_, err := Required(ctx)
	if err == nil {
		t.Fatal("expected error for missing tenant")
	}
}
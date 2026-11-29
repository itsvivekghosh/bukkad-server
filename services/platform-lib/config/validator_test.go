package config

import (
	"os"
	"testing"
)

func TestValidator_Validate_Missing(t *testing.T) {
	os.Unsetenv("TEST_REQUIRED")
	v := NewValidator("test", []string{"TEST_REQUIRED"}, nil)
	if err := v.Validate(); err == nil {
		t.Fatal("expected error for missing required var")
	}
}

func TestValidator_Validate_Present(t *testing.T) {
	os.Setenv("TEST_REQUIRED", "value")
	defer os.Unsetenv("TEST_REQUIRED")
	v := NewValidator("test", []string{"TEST_REQUIRED"}, nil)
	if err := v.Validate(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestValidator_Load(t *testing.T) {
	os.Setenv("DATABASE_URL", "postgres://test")
	os.Setenv("OUTBOX_ENABLED", "true")
	defer os.Unsetenv("DATABASE_URL")
	defer os.Unsetenv("OUTBOX_ENABLED")

	v := NewValidator("test", []string{"DATABASE_URL"}, nil)
	cfg := v.Load()
	if cfg.Database != "postgres://test" {
		t.Fatalf("expected database, got %s", cfg.Database)
	}
	if !cfg.Outbox {
		t.Fatal("expected outbox enabled")
	}
}

func TestServiceValidators_Exist(t *testing.T) {
	validators := []*Validator{
		IdentityValidator, CatalogValidator, CommerceValidator,
		EngagementValidator, AdminValidator, GatewayValidator,
	}
	for _, v := range validators {
		if v == nil {
			t.Fatal("validator should not be nil")
		}
	}
}
package config

import (
	"testing"

	"com.bhukkad/identity/internal/entity"
)

func TestJwtProperties_NewJwtProperties(t *testing.T) {
	// Valid properties
	jp, err := NewJwtProperties("abcdefghijklmnopqrstuvwxyz0123456789", 60, 15, 30, "my-audience")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if jp.Secret != "abcdefghijklmnopqrstuvwxyz0123456789" {
		t.Fatalf("expected secret, got %s", jp.Secret)
	}
	if jp.TtlMinutes != 60 {
		t.Fatalf("expected ttlMinutes 60, got %d", jp.TtlMinutes)
	}
	if jp.AccessTtlMinutes != 15 {
		t.Fatalf("expected accessTtlMinutes 15, got %d", jp.AccessTtlMinutes)
	}
	if jp.RefreshTtlDays != 30 {
		t.Fatalf("expected refreshTtlDays 30, got %d", jp.RefreshTtlDays)
	}
	if jp.Audience != "my-audience" {
		t.Fatalf("expected audience my-audience, got %s", jp.Audience)
	}
}

func TestJwtProperties_ShortSecret(t *testing.T) {
	_, err := NewJwtProperties("short", 60, 15, 30, "aud")
	if err == nil {
		t.Fatal("expected error for short secret")
	}
}

func TestJwtProperties_ZeroTtlMinutes(t *testing.T) {
	_, err := NewJwtProperties("abcdefghijklmnopqrstuvwxyz0123456789", 0, 15, 30, "aud")
	if err == nil {
		t.Fatal("expected error for zero ttlMinutes")
	}
}

func TestJwtProperties_Defaults(t *testing.T) {
	jp, err := NewJwtPropertiesBackwards("abcdefghijklmnopqrstuvwxyz0123456789", 60)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if jp.AccessTtlMinutes != 60 {
		t.Fatalf("expected accessTtlMinutes 60 (backwards compat), got %d", jp.AccessTtlMinutes)
	}
	if jp.RefreshTtlDays != DefaultRefreshTtlDays {
		t.Fatalf("expected refreshTtlDays %d, got %d", DefaultRefreshTtlDays, jp.RefreshTtlDays)
	}
	if jp.Audience != DefaultAudience {
		t.Fatalf("expected audience %s, got %s", DefaultAudience, jp.Audience)
	}
}

func TestJwtProperties_DefaultAudience(t *testing.T) {
	jp, err := NewJwtProperties("abcdefghijklmnopqrstuvwxyz0123456789", 60, 15, 30, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if jp.Audience != DefaultAudience {
		t.Fatalf("expected default audience %s, got %s", DefaultAudience, jp.Audience)
	}
}

func TestRsaKeyProperties_ApplyDefaults(t *testing.T) {
	rkp := &RsaKeyProperties{}
	rkp.ApplyDefaults()
	if rkp.KeyDir != "/home/bhukkad/.bhukkad/rsa-keys" {
		t.Fatalf("expected default keyDir, got %s", rkp.KeyDir)
	}
}

func TestRsaKeyProperties_ExistingKeyDir(t *testing.T) {
	rkp := &RsaKeyProperties{KeyDir: "/custom/path"}
	rkp.ApplyDefaults()
	if rkp.KeyDir != "/custom/path" {
		t.Fatalf("expected custom keyDir /custom/path, got %s", rkp.KeyDir)
	}
}

func TestRsaKeyProperties_NeedsStrict(t *testing.T) {
	rkp := &RsaKeyProperties{PrivateKeyPem: "some-key"}
	if rkp.NeedsStrict() {
		t.Fatal("expected NeedsStrict false when PrivateKeyPem is set")
	}

	rkp2 := &RsaKeyProperties{PrivateKeyPath: "/path/to/key"}
	if rkp2.NeedsStrict() {
		t.Fatal("expected NeedsStrict false when PrivateKeyPath is set")
	}

	rkp3 := &RsaKeyProperties{}
	if !rkp3.NeedsStrict() {
		t.Fatal("expected NeedsStrict true when neither PEM nor path is set")
	}
}

func TestAccountFields(t *testing.T) {
	af := NewAccountFields()

	customer := &entity.Customer{
		Email:        "test@example.com",
		PasswordHash: "hashed-password",
		FullName:     "Test User",
		PhoneNumber:  "+1234567890",
	}

	if af.Email(customer) != "test@example.com" {
		t.Fatalf("expected email test@example.com, got %s", af.Email(customer))
	}
	if af.Password(customer) != "hashed-password" {
		t.Fatalf("expected password hash, got %s", af.Password(customer))
	}
	if af.FullName(customer) != "Test User" {
		t.Fatalf("expected full name Test User, got %s", af.FullName(customer))
	}
	if af.PhoneNumber(customer) != "+1234567890" {
		t.Fatalf("expected phone +1234567890, got %s", af.PhoneNumber(customer))
	}

	// Test nil customer
	if af.Email(nil) != "" {
		t.Fatal("expected empty email for nil customer")
	}
	if af.Password(nil) != "" {
		t.Fatal("expected empty password for nil customer")
	}
}

func TestAccountFields_Setters(t *testing.T) {
	af := NewAccountFields()
	customer := &entity.Customer{Email: "old@example.com"}

	af.SetEmail(customer, "new@example.com")
	if customer.Email != "new@example.com" {
		t.Fatalf("expected new@example.com, got %s", customer.Email)
	}

	af.SetPassword(customer, "new-hash")
	if customer.PasswordHash != "new-hash" {
		t.Fatalf("expected new-hash, got %s", customer.PasswordHash)
	}

	af.SetFullName(customer, "New Name")
	if customer.FullName != "New Name" {
		t.Fatalf("expected New Name, got %s", customer.FullName)
	}

	af.SetPhoneNumber(customer, "+9999999999")
	if customer.PhoneNumber != "+9999999999" {
		t.Fatalf("expected +9999999999, got %s", customer.PhoneNumber)
	}
}

func TestPlatformConfig(t *testing.T) {
	pc := NewPlatformConfig()
	if !pc.OutboxEnabled {
		t.Fatal("expected OutboxEnabled true by default")
	}

	oc := NewOutboxClient(nil)
	if oc == nil {
		t.Fatal("expected non-nil OutboxClient")
	}
}

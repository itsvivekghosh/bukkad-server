package service

import (
	"testing"
)

func TestPasswordService_HashAndVerify(t *testing.T) {
	svc := NewPasswordService()

	// Test valid password
	hash, err := svc.Hash("testPassword123")
	if err != nil {
		t.Fatalf("failed to hash password: %v", err)
	}
	if hash == "" {
		t.Fatal("expected non-empty hash")
	}

	// Test correct password
	valid, err := svc.Verify("testPassword123", hash)
	if err != nil {
		t.Fatalf("failed to verify password: %v", err)
	}
	if !valid {
		t.Fatal("expected valid password")
	}

	// Test incorrect password
	valid, err = svc.Verify("wrongPassword", hash)
	if err != nil {
		t.Fatalf("failed to verify wrong password: %v", err)
	}
	if valid {
		t.Fatal("expected invalid password")
	}

	// Test empty password
	_, err = svc.Hash("")
	if err == nil {
		t.Fatal("expected error for empty password")
	}

	// Test short password
	_, err = svc.Hash("short")
	if err == nil {
		t.Fatal("expected error for short password")
	}
}

func TestPasswordService_ValidatePassword(t *testing.T) {
	svc := NewPasswordService()

	// Test valid password
	err := svc.ValidatePassword("ValidPass123")
	if err != nil {
		t.Fatalf("expected valid password, got error: %v", err)
	}

	// Test short password
	err = svc.ValidatePassword("short")
	if err == nil {
		t.Fatal("expected error for short password")
	}

	// Test empty password
	err = svc.ValidatePassword("")
	if err == nil {
		t.Fatal("expected error for empty password")
	}
}

func TestPasswordHash_EdgeCases(t *testing.T) {
	svc := NewPasswordService()

	// Test password with special characters
	hash, err := svc.Hash("P@ssw0rd!@#$%^&*()")
	if err != nil {
		t.Fatalf("failed to hash password with special chars: %v", err)
	}
	valid, err := svc.Verify("P@ssw0rd!@#$%^&*()", hash)
	if err != nil || !valid {
		t.Fatal("expected valid password with special chars")
	}

	// Test password with unicode
	hash, err = svc.Hash("パスワード123")
	if err != nil {
		t.Fatalf("failed to hash unicode password: %v", err)
	}
	valid, err = svc.Verify("パスワード123", hash)
	if err != nil || !valid {
		t.Fatal("expected valid unicode password")
	}

	// Test verify with empty hash
	_, err = svc.Verify("password", "")
	if err == nil {
		t.Fatal("expected error for empty hash")
	}
}

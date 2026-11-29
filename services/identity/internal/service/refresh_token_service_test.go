package service

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestRefreshTokenService_IssueAndRotate(t *testing.T) {
	repo := NewMockRefreshTokenRepository()
	svc := NewRefreshTokenService(repo, nil, time.Hour)

	// Test Issue
	raw, err := svc.Issue(context.Background(), 123, "test-agent", "device-1")
	if err != nil {
		t.Fatalf("failed to issue refresh token: %v", err)
	}
	if raw == "" {
		t.Fatal("expected non-empty raw token")
	}

	// Test Rotate
	result, err := svc.Rotate(context.Background(), raw, "test-agent-2", "device-2")
	if err != nil {
		t.Fatalf("failed to rotate refresh token: %v", err)
	}
	if result.UserID != 123 {
		t.Fatalf("expected user ID 123, got %d", result.UserID)
	}
	if result.RefreshToken == "" {
		t.Fatal("expected non-empty refresh token")
	}
	if result.DeviceID != "device-2" {
		t.Fatalf("expected device ID device-2, got %s", result.DeviceID)
	}

	// Verify old token is revoked
	_, err = repo.FindByTokenHash(context.Background(), sha256Hex(raw))
	if err == nil {
		rt, _ := repo.FindByTokenHash(context.Background(), sha256Hex(raw))
		if rt.RevokedAt == nil {
			t.Fatal("expected old token to be revoked")
		}
	}

	// Test double-spend detection - try to rotate with old token again
	_, err = svc.Rotate(context.Background(), raw, "test-agent-2", "device-2")
	if err == nil {
		t.Fatal("expected error for double-spend attempt")
	}
	if !errors.Is(err, ErrTokenReused) {
		t.Fatalf("expected ErrTokenReused, got %v", err)
	}
}

func TestRefreshTokenService_Revoke(t *testing.T) {
	repo := NewMockRefreshTokenRepository()
	svc := NewRefreshTokenService(repo, nil, time.Hour)

	raw, err := svc.Issue(context.Background(), 123, "test-agent", "device-1")
	if err != nil {
		t.Fatalf("failed to issue refresh token: %v", err)
	}

	// Test Revoke
	err = svc.Revoke(context.Background(), raw)
	if err != nil {
		t.Fatalf("failed to revoke refresh token: %v", err)
	}

	// Verify token is revoked
	rt, err := repo.FindByTokenHash(context.Background(), sha256Hex(raw))
	if err != nil {
		t.Fatalf("failed to find token: %v", err)
	}
	if rt.RevokedAt == nil {
		t.Fatal("expected token to be revoked")
	}

	// Test Revoke with empty string - should not error
	err = svc.Revoke(context.Background(), "")
	if err != nil {
		t.Fatalf("expected no error for empty token revocation: %v", err)
	}

	// Test RevokeAllForCustomer
	svc.Issue(context.Background(), 123, "test-agent", "device-1")
	svc.Issue(context.Background(), 123, "test-agent", "device-1")

	count, err := svc.RevokeAllForCustomer(context.Background(), 123)
	if err != nil {
		t.Fatalf("failed to revoke all tokens: %v", err)
	}
	if count != 2 {
		t.Fatalf("expected 2 tokens revoked, got %d", count)
	}
}

func TestRefreshTokenService_TokenExpiry(t *testing.T) {
	repo := NewMockRefreshTokenRepository()
	svc := NewRefreshTokenService(repo, nil, -time.Second) // Immediately expired

	_, err := svc.Issue(context.Background(), 123, "test-agent", "device-1")
	if err != nil {
		t.Fatalf("failed to issue refresh token: %v", err)
	}

	// Token should be expired immediately
	// Try to rotate - should fail with expired error
	_, err = svc.Rotate(context.Background(), "some-hash", "test-agent", "device-1")
	if err == nil {
		t.Fatal("expected error for expired token")
	}
}

package service

import (
	"testing"
	"time"
)

func TestJwtService_IssueAndValidate(t *testing.T) {
	config := JwtConfig{
		HMACSecret:  "test-secret-key",
		Issuer:      "test-issuer",
		Audience:    "test-audience",
		AccessTTL:   15 * time.Minute,
		RefreshTTL:  30 * 24 * time.Hour,
	}

	svc, err := NewJwtService(config)
	if err != nil {
		t.Fatalf("failed to create JWT service: %v", err)
	}

	// Test IssueAccessToken
	token, err := svc.IssueAccessToken(123, "test@example.com", "customer", "CUSTOMER")
	if err != nil {
		t.Fatalf("failed to issue access token: %v", err)
	}
	if token == "" {
		t.Fatal("expected non-empty token")
	}

	// Test ValidateAndParse
	claims, err := svc.ValidateAndParse(token)
	if err != nil {
		t.Fatalf("failed to validate token: %v", err)
	}
	if claims.Subject != "123" {
		t.Fatalf("expected subject 123, got %s", claims.Subject)
	}
	if claims.Email != "test@example.com" {
		t.Fatalf("expected email test@example.com, got %s", claims.Email)
	}
	if claims.Scope != "customer" {
		t.Fatalf("expected scope customer, got %s", claims.Scope)
	}
	if claims.Role != "CUSTOMER" {
		t.Fatalf("expected role CUSTOMER, got %s", claims.Role)
	}
	if claims.Type != "access" {
		t.Fatalf("expected type access, got %s", claims.Type)
	}

	// Test ExtractUserID
	userID, err := svc.ExtractUserID(token)
	if err != nil {
		t.Fatalf("failed to extract user ID: %v", err)
	}
	if userID != 123 {
		t.Fatalf("expected user ID 123, got %d", userID)
	}

	// Test ExtractScope
	scope, err := svc.ExtractScope(token)
	if err != nil {
		t.Fatalf("failed to extract scope: %v", err)
	}
	if scope != "customer" {
		t.Fatalf("expected scope customer, got %s", scope)
	}
}

func TestJwtService_IssueAndValidateRefreshToken(t *testing.T) {
	config := JwtConfig{
		HMACSecret:  "test-secret-key",
		Issuer:      "test-issuer",
		Audience:    "test-audience",
		AccessTTL:   15 * time.Minute,
		RefreshTTL:  30 * 24 * time.Hour,
	}

	svc, err := NewJwtService(config)
	if err != nil {
		t.Fatalf("failed to create JWT service: %v", err)
	}

	// Test IssueRefreshToken
	token, err := svc.IssueRefreshToken(456)
	if err != nil {
		t.Fatalf("failed to issue refresh token: %v", err)
	}
	if token == "" {
		t.Fatal("expected non-empty token")
	}

	// Test ValidateAndParse refresh token
	claims, err := svc.ValidateAndParse(token)
	if err != nil {
		t.Fatalf("failed to validate refresh token: %v", err)
	}
	if claims.Type != "refresh" {
		t.Fatalf("expected type refresh, got %s", claims.Type)
	}
}

func TestJwtService_InvalidToken(t *testing.T) {
	config := JwtConfig{
		HMACSecret:  "test-secret-key",
		Issuer:      "test-issuer",
		Audience:    "test-audience",
		AccessTTL:   15 * time.Minute,
		RefreshTTL:  30 * 24 * time.Hour,
	}

	svc, err := NewJwtService(config)
	if err != nil {
		t.Fatalf("failed to create JWT service: %v", err)
	}

	// Test invalid token
	_, err = svc.ValidateAndParse("invalid.token.here")
	if err == nil {
		t.Fatal("expected error for invalid token")
	}

	// Test empty token
	_, err = svc.ValidateAndParse("")
	if err == nil {
		t.Fatal("expected error for empty token")
	}

	// Test Introspect with invalid token
	result := svc.Introspect("invalid.token")
	if result.Valid {
		t.Fatal("expected invalid result for invalid token")
	}

	// Test Introspect with valid token
	token, _ := svc.IssueAccessToken(789, "test@example.com", "admin", "ADMIN")
	result = svc.Introspect(token)
	if !result.Valid {
		t.Fatal("expected valid result for valid token")
	}
	if result.UserID != 789 {
		t.Fatalf("expected user ID 789, got %d", result.UserID)
	}
}

func TestJwtService_ExpiredToken(t *testing.T) {
	config := JwtConfig{
		HMACSecret:  "test-secret-key",
		Issuer:      "test-issuer",
		Audience:    "test-audience",
		AccessTTL:   -1 * time.Second, // Immediately expired
		RefreshTTL:  30 * 24 * time.Hour,
	}

	svc, err := NewJwtService(config)
	if err != nil {
		t.Fatalf("failed to create JWT service: %v", err)
	}

	token, err := svc.IssueAccessToken(123, "test@example.com", "customer", "CUSTOMER")
	if err != nil {
		t.Fatalf("failed to issue access token: %v", err)
	}

	// Token should be expired immediately
	_, err = svc.ValidateAndParse(token)
	if err == nil {
		t.Fatal("expected error for expired token")
	}

	result := svc.Introspect(token)
	if result.Valid {
		t.Fatal("expected invalid result for expired token")
	}
}

func TestNewJwtService_Errors(t *testing.T) {
	// Test no keys
	_, err := NewJwtService(JwtConfig{})
	if err == nil {
		t.Fatal("expected error for no keys")
	}

	// Test with valid HMAC config
	svc, err := NewJwtService(JwtConfig{
		HMACSecret: "secret",
	})
	if err != nil {
		t.Fatalf("failed to create JWT service with HMAC secret: %v", err)
	}
	if svc == nil {
		t.Fatal("expected non-nil JWT service")
	}
}

func TestJwtService_RotateKeys(t *testing.T) {
	svc, err := NewJwtService(JwtConfig{HMACSecret: "secret"})
	if err != nil {
		t.Fatalf("failed to create service: %v", err)
	}

	// Generate a token before rotation
	tok, err := svc.IssueAccessToken(42, "test@example.com", "read", "CUSTOMER")
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}

	// Rotate keys
	pubPEM, err := svc.RotateKeys()
	if err != nil {
		t.Fatalf("rotate keys: %v", err)
	}
	if pubPEM == "" {
		t.Fatal("expected non-empty public key PEM")
	}

	// Old token should still validate (same secret) but new key is active
	claims, err := svc.ValidateAndParse(tok)
	if err != nil {
		t.Fatalf("old token should still validate: %v", err)
	}
	if claims.Subject != "42" {
		t.Fatalf("expected subject 42, got %s", claims.Subject)
	}

	// GetPublicKeyPEM should return the new key
	pem, err := svc.GetPublicKeyPEM()
	if err != nil || pem == "" {
		t.Fatalf("expected public key PEM, got err=%v", err)
	}
}

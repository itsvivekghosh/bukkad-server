package security

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func testValidatorWithKey(t *testing.T) (*Validator, *rsa.PrivateKey) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("failed to generate key: %v", err)
	}
	publicKeyPEM := encodePublicKeyPEM(t, &privateKey.PublicKey)
	validator, err := NewValidator(publicKeyPEM, "bhukkad-identity", "bhukkad-api")
	if err != nil {
		t.Fatalf("failed to create validator: %v", err)
	}
	return validator, privateKey
}

func encodePublicKeyPEM(t *testing.T, pub *rsa.PublicKey) string {
	der := x509.MarshalPKCS1PublicKey(pub)
	block := &pem.Block{Type: "RSA PUBLIC KEY", Bytes: der}
	return string(pem.EncodeToMemory(block))
}

func TestValidator_ValidateRS256(t *testing.T) {
	validator, privateKey := testValidatorWithKey(t)

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
		"sub":   "123",
		"email": "test@example.com",
		"iss":   "bhukkad-identity",
		"aud":   "bhukkad-api",
		"exp":   time.Now().Add(1 * time.Hour).Unix(),
	})
	tokenString, err := token.SignedString(privateKey)
	if err != nil {
		t.Fatalf("failed to sign token: %v", err)
	}

	parsed, err := validator.Validate(tokenString)
	if err != nil {
		t.Fatalf("failed to validate token: %v", err)
	}
	if !parsed.Valid {
		t.Fatal("token should be valid")
	}
}

func TestValidator_ValidateExpired(t *testing.T) {
	validator, privateKey := testValidatorWithKey(t)

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
		"sub":   "123",
		"iss":   "bhukkad-identity",
		"aud":   "bhukkad-api",
		"exp":   time.Now().Add(-1 * time.Hour).Unix(),
	})
	tokenString, _ := token.SignedString(privateKey)

	_, err := validator.Validate(tokenString)
	if err == nil {
		t.Fatal("expected error for expired token")
	}
}

func TestValidator_ValidateWrongIssuer(t *testing.T) {
	validator, privateKey := testValidatorWithKey(t)

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
		"sub":   "123",
		"iss":   "wrong-issuer",
		"aud":   "bhukkad-api",
		"exp":   time.Now().Add(1 * time.Hour).Unix(),
	})
	tokenString, _ := token.SignedString(privateKey)

	_, err := validator.Validate(tokenString)
	if err == nil {
		t.Fatal("expected error for wrong issuer")
	}
}

func TestValidator_ValidateHS256(t *testing.T) {
	validator := NewHS256Validator("test-secret-key-at-least-32-bytes-long", "bhukkad-identity", "bhukkad-api")

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":   "123",
		"iss":   "bhukkad-identity",
		"aud":   "bhukkad-api",
		"exp":   time.Now().Add(1 * time.Hour).Unix(),
	})
	tokenString, err := token.SignedString([]byte("test-secret-key-at-least-32-bytes-long"))
	if err != nil {
		t.Fatalf("failed to sign token: %v", err)
	}

	parsed, err := validator.Validate(tokenString)
	if err != nil {
		t.Fatalf("failed to validate HS256 token: %v", err)
	}
	if !parsed.Valid {
		t.Fatal("HS256 token should be valid")
	}
}

func TestValidator_ExtractPrincipal(t *testing.T) {
	validator, privateKey := testValidatorWithKey(t)

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
		"sub":   "123",
		"email": "test@example.com",
		"iss":   "bhukkad-identity",
		"aud":   "bhukkad-api",
		"exp":   time.Now().Add(1 * time.Hour).Unix(),
	})
	tokenString, _ := token.SignedString(privateKey)

	principal, err := validator.ExtractPrincipal(tokenString)
	if err != nil {
		t.Fatalf("failed to extract principal: %v", err)
	}
	if principal.UserID != 123 {
		t.Fatalf("expected userID 123, got %d", principal.UserID)
	}
	if principal.Email != "test@example.com" {
		t.Fatalf("expected email test@example.com, got %s", principal.Email)
	}
}

func TestRequireSelfOrAdmin(t *testing.T) {
	admin := &TokenPrincipal{UserID: 1, Scope: "ADMIN"}
	if err := RequireSelfOrAdmin(admin, 999); err != nil {
		t.Fatalf("admin should access any user: %v", err)
	}

	self := &TokenPrincipal{UserID: 123, Scope: "CUSTOMER"}
	if err := RequireSelfOrAdmin(self, 123); err != nil {
		t.Fatalf("user should access self: %v", err)
	}

	other := &TokenPrincipal{UserID: 123, Scope: "CUSTOMER"}
	if err := RequireSelfOrAdmin(other, 999); err == nil {
		t.Fatal("user should not access other user")
	}

	if err := RequireSelfOrAdmin(nil, 123); err == nil {
		t.Fatal("nil principal should fail")
	}
}

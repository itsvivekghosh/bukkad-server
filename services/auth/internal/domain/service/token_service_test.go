package service

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/bhukkad/platform/auth/jwt"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockTokenServiceInternal mocks the internal token service
type MockTokenServiceInternal struct {
	mock.Mock
}

func (m *MockTokenServiceInternal) GenerateTokenPair(ctx context.Context, claims *jwt.Claims) (string, string, error) {
	args := m.Called(ctx, claims)
	return args.String(0), args.String(1), args.Error(2)
}

func (m *MockTokenServiceInternal) ValidateAccessToken(ctx context.Context, tokenString string) (*jwt.Claims, error) {
	args := m.Called(ctx, tokenString)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*jwt.Claims), args.Error(1)
}

func (m *MockTokenServiceInternal) ValidateRefreshToken(ctx context.Context, tokenString string) (*jwt.Claims, error) {
	args := m.Called(ctx, tokenString)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*jwt.Claims), args.Error(1)
}

func (m *MockTokenServiceInternal) GenerateAccessToken(ctx context.Context, claims *jwt.Claims) (string, error) {
	args := m.Called(ctx, claims)
	return args.String(0), args.Error(1)
}

func (m *MockTokenServiceInternal) GenerateRefreshToken(ctx context.Context, claims *jwt.Claims) (string, error) {
	args := m.Called(ctx, claims)
	return args.String(0), args.Error(1)
}

func TestTokenService_NewTokenService(t *testing.T) {
	// Set test environment variables
	os.Setenv("JWT_PRIVATE_KEY", "test-private-key")
	os.Setenv("JWT_ISSUER", "test-issuer")
	os.Setenv("JWT_AUDIENCE", "test-audience")
	defer func() {
		os.Unsetenv("JWT_PRIVATE_KEY")
		os.Unsetenv("JWT_ISSUER")
		os.Unsetenv("JWT_AUDIENCE")
	}()

	config := &Config{
		AccessTokenTTL:  15 * time.Minute,
		RefreshTokenTTL: 24 * time.Hour,
		SigningKey:      "",
		Issuer:          "",
		Audience:        "",
		BCryptCost:      10,
	}

	svc := NewTokenService(config)
	assert.NotNil(t, svc)
	assert.Implements(t, (*TokenService)(nil), svc)
}

func TestTokenService_GenerateTokenPair(t *testing.T) {
	mockSvc := new(MockTokenServiceInternal)
	ctx := context.Background()
	claims := &jwt.Claims{
		UserID:      uuid.New().String(),
		TenantID:    uuid.New().String(),
		Email:       "test@example.com",
		Roles:       []string{"user"},
		Permissions: []string{"read", "write"},
	}

	mockSvc.On("GenerateTokenPair", ctx, claims).Return("access-token", "refresh-token", nil)

	accessToken, refreshToken, err := mockSvc.GenerateTokenPair(ctx, claims)

	assert.NoError(t, err)
	assert.Equal(t, "access-token", accessToken)
	assert.Equal(t, "refresh-token", refreshToken)
	mockSvc.AssertExpectations(t)
}

func TestTokenService_ValidateAccessToken(t *testing.T) {
	mockSvc := new(MockTokenServiceInternal)
	ctx := context.Background()

	claims := &jwt.Claims{
		UserID: "user-id",
		Email:  "test@example.com",
		Roles:  []string{"user"},
	}

	mockSvc.On("ValidateAccessToken", ctx, "valid-access-token").Return(claims, nil)

	result, err := mockSvc.ValidateAccessToken(ctx, "valid-access-token")

	assert.NoError(t, err)
	assert.Equal(t, "user-id", result.UserID)
	assert.Equal(t, "test@example.com", result.Email)
	mockSvc.AssertExpectations(t)
}

func TestTokenService_ValidateAccessToken_Invalid(t *testing.T) {
	mockSvc := new(MockTokenServiceInternal)
	ctx := context.Background()

	mockSvc.On("ValidateAccessToken", ctx, "invalid-token").Return((*jwt.Claims)(nil), assert.AnError)

	_, err := mockSvc.ValidateAccessToken(ctx, "invalid-token")

	assert.Error(t, err)
	mockSvc.AssertExpectations(t)
}

func TestTokenService_ValidateRefreshToken(t *testing.T) {
	mockSvc := new(MockTokenServiceInternal)
	ctx := context.Background()

	claims := &jwt.Claims{
		UserID: "user-id",
		Email:  "test@example.com",
	}

	mockSvc.On("ValidateRefreshToken", ctx, "valid-refresh-token").Return(claims, nil)

	result, err := mockSvc.ValidateRefreshToken(ctx, "valid-refresh-token")

	assert.NoError(t, err)
	assert.Equal(t, "user-id", result.UserID)
	mockSvc.AssertExpectations(t)
}

func TestTokenService_GenerateAccessToken(t *testing.T) {
	mockSvc := new(MockTokenServiceInternal)
	ctx := context.Background()
	claims := &jwt.Claims{
		UserID: "user-id",
		Email:  "test@example.com",
	}

	mockSvc.On("GenerateAccessToken", ctx, claims).Return("new-access-token", nil)

	token, err := mockSvc.GenerateAccessToken(ctx, claims)

	assert.NoError(t, err)
	assert.Equal(t, "new-access-token", token)
	mockSvc.AssertExpectations(t)
}

func TestTokenService_GenerateRefreshToken(t *testing.T) {
	mockSvc := new(MockTokenServiceInternal)
	ctx := context.Background()
	claims := &jwt.Claims{
		UserID: "user-id",
		Email:  "test@example.com",
	}

	mockSvc.On("GenerateRefreshToken", ctx, claims).Return("new-refresh-token", nil)

	token, err := mockSvc.GenerateRefreshToken(ctx, claims)

	assert.NoError(t, err)
	assert.Equal(t, "new-refresh-token", token)
	mockSvc.AssertExpectations(t)
}

func TestConfig_NewJWTConfig(t *testing.T) {
	config := &Config{
		AccessTokenTTL:  15 * time.Minute,
		RefreshTokenTTL: 24 * time.Hour,
		SigningKey:      "test-key",
		Issuer:          "test-issuer",
		Audience:        "test-audience",
		BCryptCost:      12,
	}

	assert.Equal(t, 15*time.Minute, config.AccessTokenTTL)
	assert.Equal(t, 24*time.Hour, config.RefreshTokenTTL)
	assert.Equal(t, "test-key", config.SigningKey)
	assert.Equal(t, "test-issuer", config.Issuer)
	assert.Equal(t, "test-audience", config.Audience)
	assert.Equal(t, 12, config.BCryptCost)
}

// TestTokenService_Integration tests the actual token service implementation
func TestTokenService_Integration(t *testing.T) {
	// Set test environment variables for the token service
	os.Setenv("JWT_PRIVATE_KEY", "test-private-key-for-testing-only")
	os.Setenv("JWT_SIGNING_KEY", "test-private-key-for-testing-only")
	os.Setenv("JWT_ISSUER", "test-issuer")
	os.Setenv("JWT_AUDIENCE", "test-audience")
	defer func() {
		os.Unsetenv("JWT_PRIVATE_KEY")
		os.Unsetenv("JWT_SIGNING_KEY")
		os.Unsetenv("JWT_ISSUER")
		os.Unsetenv("JWT_AUDIENCE")
	}()

	config := &Config{
		AccessTokenTTL:  15 * time.Minute,
		RefreshTokenTTL: 24 * time.Hour,
		SigningKey:      "",
		Issuer:          "",
		Audience:        "",
		BCryptCost:      10,
	}

	svc := NewTokenService(config)
	assert.NotNil(t, svc)

	ctx := context.Background()
	claims := &jwt.Claims{
		UserID:      uuid.New().String(),
		TenantID:    uuid.New().String(),
		Email:       "test@example.com",
		Roles:       []string{"user"},
		Permissions: []string{"read", "write"},
	}

	// Generate token pair
	accessToken, refreshToken, err := svc.GenerateTokenPair(ctx, claims)
	assert.NoError(t, err)
	assert.NotEmpty(t, accessToken)
	assert.NotEmpty(t, refreshToken)
	assert.NotEqual(t, accessToken, refreshToken)

	// Validate access token
	validatedClaims, err := svc.ValidateAccessToken(ctx, accessToken)
	assert.NoError(t, err)
	assert.NotNil(t, validatedClaims)
	assert.Equal(t, claims.UserID, validatedClaims.UserID)
	assert.Equal(t, claims.Email, validatedClaims.Email)
	assert.Equal(t, claims.Roles, validatedClaims.Roles)
	assert.Equal(t, claims.Permissions, validatedClaims.Permissions)

	// Validate refresh token
	validatedRefreshClaims, err := svc.ValidateRefreshToken(ctx, refreshToken)
	assert.NoError(t, err)
	assert.NotNil(t, validatedRefreshClaims)
	assert.Equal(t, claims.UserID, validatedRefreshClaims.UserID)

	// Generate access token only
	newAccessToken, err := svc.GenerateAccessToken(ctx, claims)
	assert.NoError(t, err)
	assert.NotEmpty(t, newAccessToken)

	// Generate refresh token only
	newRefreshToken, err := svc.GenerateRefreshToken(ctx, claims)
	assert.NoError(t, err)
	assert.NotEmpty(t, newRefreshToken)
}

func TestTokenService_InvalidToken(t *testing.T) {
	os.Setenv("JWT_PRIVATE_KEY", "test-private-key-for-testing-only")
	os.Setenv("JWT_SIGNING_KEY", "test-private-key-for-testing-only")
	os.Setenv("JWT_ISSUER", "test-issuer")
	os.Setenv("JWT_AUDIENCE", "test-audience")
	defer func() {
		os.Unsetenv("JWT_PRIVATE_KEY")
		os.Unsetenv("JWT_SIGNING_KEY")
		os.Unsetenv("JWT_ISSUER")
		os.Unsetenv("JWT_AUDIENCE")
	}()

	config := &Config{
		AccessTokenTTL:  15 * time.Minute,
		RefreshTokenTTL: 24 * time.Hour,
		SigningKey:      "",
		Issuer:          "",
		Audience:        "",
		BCryptCost:      10,
	}

	svc := NewTokenService(config)
	ctx := context.Background()

	// Test invalid access token
	_, err := svc.ValidateAccessToken(ctx, "invalid-token")
	assert.Error(t, err)

	// Test invalid refresh token
	_, err = svc.ValidateRefreshToken(ctx, "invalid-token")
	assert.Error(t, err)

	// Test expired token (we can't easily test this without time manipulation)
	// But we can test malformed token
	_, err = svc.ValidateAccessToken(ctx, "malformed.token.here")
	assert.Error(t, err)
}

func TestTokenService_DifferentClaims(t *testing.T) {
	os.Setenv("JWT_PRIVATE_KEY", "test-private-key-for-testing-only")
	os.Setenv("JWT_SIGNING_KEY", "test-private-key-for-testing-only")
	os.Setenv("JWT_ISSUER", "test-issuer")
	os.Setenv("JWT_AUDIENCE", "test-audience")
	defer func() {
		os.Unsetenv("JWT_PRIVATE_KEY")
		os.Unsetenv("JWT_SIGNING_KEY")
		os.Unsetenv("JWT_ISSUER")
		os.Unsetenv("JWT_AUDIENCE")
	}()

	config := &Config{
		AccessTokenTTL:  15 * time.Minute,
		RefreshTokenTTL: 24 * time.Hour,
		SigningKey:      "",
		Issuer:          "",
		Audience:        "",
		BCryptCost:      10,
	}

	svc := NewTokenService(config)
	ctx := context.Background()

	// Test with minimal claims
	minimalClaims := &jwt.Claims{
		UserID: uuid.New().String(),
	}

	accessToken, refreshToken, err := svc.GenerateTokenPair(ctx, minimalClaims)
	assert.NoError(t, err)
	assert.NotEmpty(t, accessToken)
	assert.NotEmpty(t, refreshToken)

	validatedClaims, err := svc.ValidateAccessToken(ctx, accessToken)
	assert.NoError(t, err)
	assert.Equal(t, minimalClaims.UserID, validatedClaims.UserID)

	// Test with metadata
	claimsWithMetadata := &jwt.Claims{
		UserID:   uuid.New().String(),
		Email:    "test@example.com",
		Metadata: map[string]string{"custom": "value"},
	}

	accessToken, refreshToken, err = svc.GenerateTokenPair(ctx, claimsWithMetadata)
	assert.NoError(t, err)

	validatedClaims, err = svc.ValidateAccessToken(ctx, accessToken)
	assert.NoError(t, err)
	assert.Equal(t, claimsWithMetadata.UserID, validatedClaims.UserID)
	assert.Equal(t, "value", validatedClaims.Metadata["custom"])
}

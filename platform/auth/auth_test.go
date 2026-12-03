package auth_test

import (
	"context"
	"testing"
	"time"

	"github.com/bhukkad/platform/auth"
	"github.com/bhukkad/platform/auth/jwt"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAuthService_Interface(t *testing.T) {
	// Verify that the AuthService interface is properly defined
	var _ auth.AuthService = (*mockAuthService)(nil)
}

func TestAuthService_RegisterRequest(t *testing.T) {
	req := &auth.RegisterRequest{
		Email:      "test@example.com",
		Password:   "password123",
		FirstName:  "Test",
		LastName:   "User",
		Phone:      "+1234567890",
		TenantName: "Test Tenant",
		TenantSlug: "test-tenant",
	}
	
	require.NotNil(t, req)
	assert.Equal(t, "test@example.com", req.Email)
	assert.Equal(t, "password123", req.Password)
	assert.Equal(t, "Test", req.FirstName)
	assert.Equal(t, "User", req.LastName)
	assert.Equal(t, "+1234567890", req.Phone)
	assert.Equal(t, "Test Tenant", req.TenantName)
	assert.Equal(t, "test-tenant", req.TenantSlug)
}

func TestAuthService_LoginRequest(t *testing.T) {
	req := &auth.LoginRequest{
		Email:      "test@example.com",
		Password:   "password123",
		MFACode:    "123456",
		RememberMe: true,
	}
	
	require.NotNil(t, req)
	assert.Equal(t, "test@example.com", req.Email)
	assert.Equal(t, "password123", req.Password)
	assert.Equal(t, "123456", req.MFACode)
	assert.True(t, req.RememberMe)
}

func TestAuthService_AuthResponse(t *testing.T) {
	now := time.Now()
	resp := &auth.AuthResponse{
		User: &auth.UserDTO{
			ID:           "user-123",
			Email:        "test@example.com",
			FirstName:    "Test",
			LastName:     "User",
			Phone:        "+1234567890",
			IsActive:     true,
			IsVerified:   true,
			MFAEnabled:   false,
			Roles:        []string{"user"},
			Permissions:  []string{},
		},
		Tenant: &auth.TenantDTO{
			ID:            "tenant-123",
			Name:          "Test Tenant",
			Slug:          "test-tenant",
			Status:        "active",
			Settings:      map[string]string{"theme": "dark"},
			FeatureFlags:  map[string]string{"new_ui": "true"},
			CreatedAt:     now,
			UpdatedAt:     now,
		},
		AccessToken:  "access-token",
		RefreshToken: "refresh-token",
		ExpiresIn:    int64(3600),
	}
	
	require.NotNil(t, resp)
	assert.NotNil(t, resp.User)
	assert.NotNil(t, resp.Tenant)
	assert.Equal(t, "access-token", resp.AccessToken)
	assert.Equal(t, "refresh-token", resp.RefreshToken)
	assert.Equal(t, int64(3600), resp.ExpiresIn)
}

func TestAuthService_TokenPair(t *testing.T) {
	pair := &auth.TokenPair{
		AccessToken:  "access-token",
		RefreshToken: "refresh-token",
		ExpiresIn:    int64(3600),
	}
	
	require.NotNil(t, pair)
	assert.Equal(t, "access-token", pair.AccessToken)
	assert.Equal(t, "refresh-token", pair.RefreshToken)
	assert.Equal(t, int64(3600), pair.ExpiresIn)
}

func TestAuthService_RefreshTokenRequest(t *testing.T) {
	req := &auth.RefreshTokenRequest{
		RefreshToken: "refresh-token",
	}
	
	require.NotNil(t, req)
	assert.Equal(t, "refresh-token", req.RefreshToken)
}

func TestAuthService_LogoutRequest(t *testing.T) {
	req := &auth.LogoutRequest{
		AccessToken: "access-token",
	}
	
	require.NotNil(t, req)
	assert.Equal(t, "access-token", req.AccessToken)
}

func TestAuthService_RevokeAllSessionsRequest(t *testing.T) {
	req := &auth.RevokeAllSessionsRequest{
		UserID: "user-123",
	}
	
	require.NotNil(t, req)
	assert.Equal(t, "user-123", req.UserID)
}

func TestAuthService_VerifyEmailRequest(t *testing.T) {
	req := &auth.VerifyEmailRequest{
		Token: "verify-token",
	}
	
	require.NotNil(t, req)
	assert.Equal(t, "verify-token", req.Token)
}

func TestAuthService_ResendVerificationRequest(t *testing.T) {
	req := &auth.ResendVerificationRequest{
		Email: "test@example.com",
	}
	
	require.NotNil(t, req)
	assert.Equal(t, "test@example.com", req.Email)
}

func TestAuthService_RequestPasswordResetRequest(t *testing.T) {
	req := &auth.RequestPasswordResetRequest{
		Email: "test@example.com",
	}
	
	require.NotNil(t, req)
	assert.Equal(t, "test@example.com", req.Email)
}

func TestAuthService_ResetPasswordRequest(t *testing.T) {
	req := &auth.ResetPasswordRequest{
		Token:       "reset-token",
		NewPassword: "new-password123",
	}
	
	require.NotNil(t, req)
	assert.Equal(t, "reset-token", req.Token)
	assert.Equal(t, "new-password123", req.NewPassword)
}

func TestAuthService_EnableMFARequest(t *testing.T) {
	req := &auth.EnableMFARequest{
		UserID: uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
	}
	
	require.NotNil(t, req)
	assert.NotEqual(t, uuid.Nil, req.UserID)
}

func TestAuthService_MFASetup(t *testing.T) {
	setup := &auth.MFASetup{
		Secret:      "secret",
		QRCode:      "qrcode",
		BackupCodes: []string{"code1", "code2", "code3"},
	}
	
	require.NotNil(t, setup)
	assert.Equal(t, "secret", setup.Secret)
	assert.Equal(t, "qrcode", setup.QRCode)
	assert.Len(t, setup.BackupCodes, 3)
}

func TestAuthService_VerifyMFARequest(t *testing.T) {
	req := &auth.VerifyMFARequest{
		UserID: uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
		Code:   "123456",
	}
	
	require.NotNil(t, req)
	assert.NotEqual(t, uuid.Nil, req.UserID)
	assert.Equal(t, "123456", req.Code)
}

func TestAuthService_DisableMFARequest(t *testing.T) {
	req := &auth.DisableMFARequest{
		UserID:   uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
		Password: "password123",
	}
	
	require.NotNil(t, req)
	assert.NotEqual(t, uuid.Nil, req.UserID)
	assert.Equal(t, "password123", req.Password)
}

func TestAuthService_ListSessionsRequest(t *testing.T) {
	req := &auth.ListSessionsRequest{
		UserID: "user-123",
		Limit:  10,
		Offset: 0,
	}
	
	require.NotNil(t, req)
	assert.Equal(t, "user-123", req.UserID)
	assert.Equal(t, 10, req.Limit)
	assert.Equal(t, 0, req.Offset)
}

func TestAuthService_ListSessionsResponse(t *testing.T) {
	now := time.Now()
	resp := &auth.ListSessionsResponse{
		Sessions: []*auth.Session{
			{
				ID:           "session-1",
				UserID:       "user-123",
				TenantID:     "tenant-123",
				AccessToken:  "access-token",
				RefreshToken: "refresh-token",
				ExpiresAt:    now.Add(time.Hour),
				UserAgent:    "Mozilla/5.0",
				IPAddress:    "192.168.1.1",
				CreatedAt:    now,
			},
		},
		Total: 1,
	}
	
	require.NotNil(t, resp)
	assert.Len(t, resp.Sessions, 1)
	assert.Equal(t, 1, resp.Total)
}

func TestAuthService_Session(t *testing.T) {
	now := time.Now()
	session := &auth.Session{
		ID:           "session-1",
		UserID:       "user-123",
		TenantID:     "tenant-123",
		AccessToken:  "access-token",
		RefreshToken: "refresh-token",
		ExpiresAt:    now.Add(time.Hour),
		UserAgent:    "Mozilla/5.0",
		IPAddress:    "192.168.1.1",
		CreatedAt:    now,
	}
	
	require.NotNil(t, session)
	assert.Equal(t, "session-1", session.ID)
	assert.Equal(t, "user-123", session.UserID)
	assert.Equal(t, "tenant-123", session.TenantID)
}

func TestAuthService_UserDTO(t *testing.T) {
	user := &auth.UserDTO{
		ID:           "user-123",
		Email:        "test@example.com",
		FirstName:    "Test",
		LastName:     "User",
		Phone:        "+1234567890",
		IsActive:     true,
		IsVerified:   true,
		MFAEnabled:   false,
		Roles:        []string{"user"},
		Permissions:  []string{},
	}
	
	require.NotNil(t, user)
	assert.Equal(t, "user-123", user.ID)
	assert.Equal(t, "test@example.com", user.Email)
}

func TestAuthService_TenantDTO(t *testing.T) {
	now := time.Now()
	tenant := &auth.TenantDTO{
		ID:            "tenant-123",
		Name:          "Test Tenant",
		Slug:          "test-tenant",
		Domain:        "test.example.com",
		Status:        "active",
		Settings:      map[string]string{"theme": "dark"},
		FeatureFlags:  map[string]string{"new_ui": "true"},
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	
	require.NotNil(t, tenant)
	assert.Equal(t, "tenant-123", tenant.ID)
	assert.Equal(t, "Test Tenant", tenant.Name)
}

func TestAuthService_TokenService_Interface(t *testing.T) {
	var _ auth.TokenService = (*mockTokenService)(nil)
}

func TestAuthService_SessionManager_Interface(t *testing.T) {
	var _ auth.SessionManager = (*mockSessionManager)(nil)
}

func TestAuthService_Config(t *testing.T) {
	cfg := auth.Config{
		AccessTokenTTL:  15 * time.Minute,
		RefreshTokenTTL: 7 * 24 * time.Hour,
		SigningKey:      "test-key",
		Issuer:          "test-issuer",
		Audience:        "test-audience",
		BCryptCost:      12,
	}
	
	require.NotNil(t, cfg)
	assert.Equal(t, 15*time.Minute, cfg.AccessTokenTTL)
	assert.Equal(t, 7*24*time.Hour, cfg.RefreshTokenTTL)
	assert.Equal(t, "test-key", cfg.SigningKey)
	assert.Equal(t, "test-issuer", cfg.Issuer)
	assert.Equal(t, "test-audience", cfg.Audience)
	assert.Equal(t, 12, cfg.BCryptCost)
}

func TestAuthService_Errors(t *testing.T) {
	// Test error constants are defined
	assert.Error(t, auth.ErrInvalidCredentials)
	assert.Error(t, auth.ErrUserNotFound)
	assert.Error(t, auth.ErrUserAlreadyExists)
	assert.Error(t, auth.ErrInvalidToken)
	assert.Error(t, auth.ErrTokenExpired)
	assert.Error(t, auth.ErrMFARequired)
	assert.Error(t, auth.ErrInvalidMFACode)
	
	assert.Equal(t, "invalid credentials", auth.ErrInvalidCredentials.Error())
	assert.Equal(t, "user not found", auth.ErrUserNotFound.Error())
	assert.Equal(t, "user already exists", auth.ErrUserAlreadyExists.Error())
	assert.Equal(t, "invalid token", auth.ErrInvalidToken.Error())
	assert.Equal(t, "token expired", auth.ErrTokenExpired.Error())
	assert.Equal(t, "MFA required", auth.ErrMFARequired.Error())
	assert.Equal(t, "invalid MFA code", auth.ErrInvalidMFACode.Error())
}

func TestJWT_Claims(t *testing.T) {
	claims := &jwt.Claims{
		UserID:      "user-123",
		Email:       "test@example.com",
		TenantID:    "tenant-123",
		Roles:       []string{"user"},
		Permissions: []string{},
	}
	
	require.NotNil(t, claims)
	assert.Equal(t, "user-123", claims.UserID)
	assert.Equal(t, "test@example.com", claims.Email)
	assert.Equal(t, "tenant-123", claims.TenantID)
}

// Mock implementations for interface testing
type mockAuthService struct{}

func (m *mockAuthService) Register(ctx context.Context, req *auth.RegisterRequest) (*auth.AuthResponse, error) { return nil, nil }
func (m *mockAuthService) Login(ctx context.Context, req *auth.LoginRequest) (*auth.AuthResponse, error) { return nil, nil }
func (m *mockAuthService) RefreshToken(ctx context.Context, refreshToken string) (*auth.TokenPair, error) { return nil, nil }
func (m *mockAuthService) Logout(ctx context.Context, accessToken string) error { return nil }
func (m *mockAuthService) RevokeAllSessions(ctx context.Context, userID string) error { return nil }
func (m *mockAuthService) VerifyEmail(ctx context.Context, token string) error { return nil }
func (m *mockAuthService) ResendVerification(ctx context.Context, email string) error { return nil }
func (m *mockAuthService) RequestPasswordReset(ctx context.Context, email string) error { return nil }
func (m *mockAuthService) ResetPassword(ctx context.Context, token, newPassword string) error { return nil }
func (m *mockAuthService) EnableMFA(ctx context.Context, userID uuid.UUID) (*auth.MFASetup, error) { return nil, nil }
func (m *mockAuthService) VerifyMFA(ctx context.Context, userID uuid.UUID, code string) error { return nil }
func (m *mockAuthService) DisableMFA(ctx context.Context, userID uuid.UUID, password string) error { return nil }

type mockTokenService struct{}

func (m *mockTokenService) GenerateTokenPair(ctx context.Context, claims *jwt.Claims) (accessToken, refreshToken string, err error) { return "", "", nil }
func (m *mockTokenService) ValidateAccessToken(ctx context.Context, tokenString string) (*jwt.Claims, error) { return nil, nil }
func (m *mockTokenService) ValidateRefreshToken(ctx context.Context, tokenString string) (*jwt.Claims, error) { return nil, nil }

type mockSessionManager struct{}

func (m *mockSessionManager) CreateSession(ctx context.Context, userID, tenantID uuid.UUID, userAgent, ipAddress string) (*auth.Session, error) { return nil, nil }
func (m *mockSessionManager) ValidateSession(ctx context.Context, token string) (*auth.Session, error) { return nil, nil }
func (m *mockSessionManager) RefreshSession(ctx context.Context, refreshToken string) (*auth.Session, error) { return nil, nil }
func (m *mockSessionManager) RevokeSession(ctx context.Context, token string) error { return nil }
func (m *mockSessionManager) RevokeAllUserSessions(ctx context.Context, userID uuid.UUID) error { return nil }
func (m *mockSessionManager) RevokeAllTenantSessions(ctx context.Context, tenantID uuid.UUID) error { return nil }
func (m *mockSessionManager) ListSessions(ctx context.Context, userID uuid.UUID) ([]*auth.Session, error) { return nil, nil }
func (m *mockSessionManager) GetSession(ctx context.Context, token string) (*auth.Session, error) { return nil, nil }
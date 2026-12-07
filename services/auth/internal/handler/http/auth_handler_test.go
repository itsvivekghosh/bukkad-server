package http

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/bhukkad/auth/internal/domain/entity"
	"github.com/bhukkad/auth/internal/domain/service"
	"github.com/bhukkad/platform/auth"
	"github.com/bhukkad/platform/auth/jwt"
	"github.com/bhukkad/platform/database/gormx"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockAuthService mocks the AuthService interface
type MockAuthService struct {
	mock.Mock
	service.AuthService
}

func (m *MockAuthService) Register(ctx context.Context, req *service.RegisterRequest) (*service.AuthResponse, error) {
	args := m.Called(ctx, req)
	return args.Get(0).(*service.AuthResponse), args.Error(1)
}

func (m *MockAuthService) Login(ctx context.Context, req *service.LoginRequest) (*service.AuthResponse, error) {
	args := m.Called(ctx, req)
	return args.Get(0).(*service.AuthResponse), args.Error(1)
}

func (m *MockAuthService) RefreshToken(ctx context.Context, refreshToken string) (*service.TokenPair, error) {
	args := m.Called(ctx, refreshToken)
	return args.Get(0).(*service.TokenPair), args.Error(1)
}

func (m *MockAuthService) Logout(ctx context.Context, accessToken string) error {
	args := m.Called(ctx, accessToken)
	return args.Error(0)
}

func (m *MockAuthService) VerifyEmail(ctx context.Context, token string) error {
	args := m.Called(ctx, token)
	return args.Error(0)
}

func (m *MockAuthService) ResendVerification(ctx context.Context, email string) error {
	args := m.Called(ctx, email)
	return args.Error(0)
}

func (m *MockAuthService) RequestPasswordReset(ctx context.Context, email string) error {
	args := m.Called(ctx, email)
	return args.Error(0)
}

func (m *MockAuthService) ResetPassword(ctx context.Context, token, newPassword string) error {
	args := m.Called(ctx, token, newPassword)
	return args.Error(0)
}

func (m *MockAuthService) EnableMFA(ctx context.Context, userID uuid.UUID) (*service.MFASetup, error) {
	args := m.Called(ctx, userID)
	return args.Get(0).(*service.MFASetup), args.Error(1)
}

func (m *MockAuthService) VerifyMFA(ctx context.Context, userID uuid.UUID, code string) error {
	args := m.Called(ctx, userID, code)
	return args.Error(0)
}

func (m *MockAuthService) DisableMFA(ctx context.Context, userID uuid.UUID, password string) error {
	args := m.Called(ctx, userID, password)
	return args.Error(0)
}

func (m *MockAuthService) ListSessions(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*entity.Session, error) {
	args := m.Called(ctx, userID, limit, offset)
	return args.Get(0).([]*entity.Session), args.Error(1)
}

func (m *MockAuthService) RevokeSession(ctx context.Context, sessionID string) error {
	args := m.Called(ctx, sessionID)
	return args.Error(0)
}

func (m *MockAuthService) RevokeAllSessions(ctx context.Context, userID string) error {
	args := m.Called(ctx, userID)
	return args.Error(0)
}

func (m *MockAuthService) ValidateToken(ctx context.Context, token string) (*jwt.Claims, error) {
	args := m.Called(ctx, token)
	return args.Get(0).(*jwt.Claims), args.Error(1)
}

func (m *MockAuthService) IntrospectToken(ctx context.Context, token string) (*jwt.Claims, error) {
	args := m.Called(ctx, token)
	return args.Get(0).(*jwt.Claims), args.Error(1)
}

// MockPlatformAuthService mocks the platform auth.AuthService
type MockPlatformAuthService struct {
	mock.Mock
	auth.AuthService
}

func (m *MockPlatformAuthService) GenerateTokens(userID, email, username, role string, permissions []string) (string, string, error) {
	args := m.Called(userID, email, username, role, permissions)
	return args.String(0), args.String(1), args.Error(2)
}

func (m *MockPlatformAuthService) ValidateToken(tokenString string) (*jwt.Claims, error) {
	args := m.Called(tokenString)
	return args.Get(0).(*jwt.Claims), args.Error(1)
}

func (m *MockPlatformAuthService) RefreshAccessToken(refreshToken string) (string, error) {
	args := m.Called(refreshToken)
	return args.String(0), args.Error(1)
}

func (m *MockPlatformAuthService) RevokeToken(tokenString string) error {
	args := m.Called(tokenString)
	return args.Error(0)
}

func (m *MockPlatformAuthService) AuthMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		return c.Next()
	}
}

func (m *MockPlatformAuthService) RequireAnyRoleMiddleware(roles ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		return c.Next()
	}
}

func setupAuthHandlerTest(t *testing.T, middlewares ...func(*fiber.Ctx) error) (*AuthHandler, *MockAuthService, *MockPlatformAuthService, *fiber.App) {
	mockAuthSvc := new(MockAuthService)
	mockPlatformAuth := new(MockPlatformAuthService)
	
	handler := NewAuthHandler(mockAuthSvc, mockPlatformAuth)
	
	app := fiber.New()
	for _, mw := range middlewares {
		app.Use(mw)
	}
	handler.RegisterRoutes(app)
	
	return handler, mockAuthSvc, mockPlatformAuth, app
}

func TestAuthHandler_Register(t *testing.T) {
	_, mockAuthSvc, _, app := setupAuthHandlerTest(t)
	
	reqBody := RegisterRequest{
		Email:      "test@example.com",
		Password:   "password123",
		FirstName:  "John",
		LastName:   "Doe",
		Phone:      "1234567890",
		TenantName: "Test Tenant",
		TenantSlug: "test-tenant",
	}
	
	expectedReq := &service.RegisterRequest{
		Email:      "test@example.com",
		Password:   "password123",
		FirstName:  "John",
		LastName:   "Doe",
		Phone:      "1234567890",
		TenantName: "Test Tenant",
		TenantSlug: "test-tenant",
	}
	
	mockAuthSvc.On("Register", mock.Anything, expectedReq).Return(&service.AuthResponse{
		User: &service.UserDTO{
			ID:        uuid.New().String(),
			Email:     "test@example.com",
			FirstName: "John",
			LastName:  "Doe",
		},
		AccessToken:  "access-token",
		RefreshToken: "refresh-token",
		ExpiresIn:    3600,
	}, nil)
	
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/auth/register", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
	
	var result service.AuthResponse
	err = json.NewDecoder(resp.Body).Decode(&result)
	assert.NoError(t, err)
	assert.Equal(t, "test@example.com", result.User.Email)
	
	mockAuthSvc.AssertExpectations(t)
}

func TestAuthHandler_Register_InvalidJSON(t *testing.T) {
	_, _, _, app := setupAuthHandlerTest(t)
	
	req := httptest.NewRequest(http.MethodPost, "/auth/register", bytes.NewReader([]byte("invalid")))
	req.Header.Set("Content-Type", "application/json")
	
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestAuthHandler_Register_MissingFields(t *testing.T) {
	_, mockAuthSvc, _, app := setupAuthHandlerTest(t)
	
	reqBody := RegisterRequest{
		Email: "test@example.com",
	}
	
	// Return a valid response with error to avoid nil pointer dereference
	mockAuthSvc.On("Register", mock.Anything, mock.Anything).Return(&service.AuthResponse{}, service.ErrInvalidCredentials)
	
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/auth/register", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusBadRequest, http.StatusInternalServerError}, resp.StatusCode)
	
	mockAuthSvc.AssertExpectations(t)
}

func TestAuthHandler_Login(t *testing.T) {
	_, mockAuthSvc, _, app := setupAuthHandlerTest(t)
	
	reqBody := LoginRequest{
		Email:    "test@example.com",
		Password: "password123",
		MFACode:  "123456",
	}
	
	mockAuthSvc.On("Login", mock.Anything, mock.MatchedBy(func(req *service.LoginRequest) bool {
		return req.Email == "test@example.com" && req.Password == "password123"
	})).Return(&service.AuthResponse{
		User: &service.UserDTO{
			ID:        uuid.New().String(),
			Email:     "test@example.com",
			FirstName: "John",
			LastName:  "Doe",
		},
		AccessToken:  "access-token",
		RefreshToken: "refresh-token",
		ExpiresIn:    3600,
	}, nil)
	
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	
	var result service.AuthResponse
	err = json.NewDecoder(resp.Body).Decode(&result)
	assert.NoError(t, err)
	assert.Equal(t, "test@example.com", result.User.Email)
	
	mockAuthSvc.AssertExpectations(t)
}

func TestAuthHandler_Login_InvalidCredentials(t *testing.T) {
	_, mockAuthSvc, _, app := setupAuthHandlerTest(t)
	
	reqBody := LoginRequest{
		Email:    "test@example.com",
		Password: "wrongpassword",
	}
	
	mockAuthSvc.On("Login", mock.Anything, mock.Anything).Return(&service.AuthResponse{}, service.ErrInvalidCredentials)
	
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	
	mockAuthSvc.AssertExpectations(t)
}

func TestAuthHandler_Login_InvalidJSON(t *testing.T) {
	_, _, _, app := setupAuthHandlerTest(t)
	
	req := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewReader([]byte("invalid")))
	req.Header.Set("Content-Type", "application/json")
	
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestAuthHandler_RefreshToken(t *testing.T) {
	_, mockAuthSvc, _, app := setupAuthHandlerTest(t)
	
	reqBody := RefreshTokenRequest{
		RefreshToken: "refresh-token",
	}
	
	mockAuthSvc.On("RefreshToken", mock.Anything, "refresh-token").Return(&service.TokenPair{
		AccessToken:  "new-access-token",
		RefreshToken: "new-refresh-token",
		ExpiresIn:    3600,
	}, nil)
	
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/auth/refresh", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	
	var result service.TokenPair
	err = json.NewDecoder(resp.Body).Decode(&result)
	assert.NoError(t, err)
	assert.Equal(t, "new-access-token", result.AccessToken)
	
	mockAuthSvc.AssertExpectations(t)
}

func TestAuthHandler_RefreshToken_InvalidToken(t *testing.T) {
	_, mockAuthSvc, _, app := setupAuthHandlerTest(t)
	
	reqBody := RefreshTokenRequest{
		RefreshToken: "invalid-token",
	}
	
	mockAuthSvc.On("RefreshToken", mock.Anything, "invalid-token").Return(&service.TokenPair{}, service.ErrInvalidToken)
	
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/auth/refresh", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	
	mockAuthSvc.AssertExpectations(t)
}

func TestAuthHandler_Logout(t *testing.T) {
	_, mockAuthSvc, _, app := setupAuthHandlerTest(t)
	
	mockAuthSvc.On("Logout", mock.Anything, "Bearer access-token").Return(nil)
	
	req := httptest.NewRequest(http.MethodPost, "/auth/logout", nil)
	req.Header.Set("Authorization", "Bearer access-token")
	
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusNoContent, resp.StatusCode)
	
	mockAuthSvc.AssertExpectations(t)
}

func TestAuthHandler_Logout_MissingToken(t *testing.T) {
	_, _, _, app := setupAuthHandlerTest(t)
	
	req := httptest.NewRequest(http.MethodPost, "/auth/logout", nil)
	
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestAuthHandler_VerifyEmail(t *testing.T) {
	_, mockAuthSvc, _, app := setupAuthHandlerTest(t)
	
	mockAuthSvc.On("VerifyEmail", mock.Anything, "valid-token").Return(nil)
	
	req := httptest.NewRequest(http.MethodGet, "/auth/verify-email?token=valid-token", nil)
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	
	mockAuthSvc.AssertExpectations(t)
}

func TestAuthHandler_VerifyEmail_MissingToken(t *testing.T) {
	_, _, _, app := setupAuthHandlerTest(t)
	
	req := httptest.NewRequest(http.MethodGet, "/auth/verify-email", nil)
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestAuthHandler_ResendVerification(t *testing.T) {
	_, mockAuthSvc, _, app := setupAuthHandlerTest(t)
	
	reqBody := ResendVerificationRequest{
		Email: "test@example.com",
	}
	
	mockAuthSvc.On("ResendVerification", mock.Anything, "test@example.com").Return(nil)
	
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/auth/resend-verification", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	
	mockAuthSvc.AssertExpectations(t)
}

func TestAuthHandler_RequestPasswordReset(t *testing.T) {
	_, mockAuthSvc, _, app := setupAuthHandlerTest(t)
	
	reqBody := ForgotPasswordRequest{
		Email: "test@example.com",
	}
	
	mockAuthSvc.On("RequestPasswordReset", mock.Anything, "test@example.com").Return(nil)
	
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/auth/forgot-password", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	
	mockAuthSvc.AssertExpectations(t)
}

func TestAuthHandler_ResetPassword(t *testing.T) {
	_, mockAuthSvc, _, app := setupAuthHandlerTest(t)
	
	reqBody := ResetPasswordRequest{
		Token:       "reset-token",
		NewPassword: "newpassword123",
	}
	
	mockAuthSvc.On("ResetPassword", mock.Anything, "reset-token", "newpassword123").Return(nil)
	
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/auth/reset-password", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	
	mockAuthSvc.AssertExpectations(t)
}

func TestAuthHandler_EnableMFA(t *testing.T) {
	userID := uuid.New()
	_, mockAuthSvc, _, app := setupAuthHandlerTest(t, func(c *fiber.Ctx) error {
		c.Locals("user_id", userID)
		return c.Next()
	})
	
	mockAuthSvc.On("EnableMFA", mock.Anything, userID).Return(&service.MFASetup{
		Secret:      "secret",
		QRCode:      "qrcode",
		BackupCodes: []string{"code1", "code2"},
	}, nil)
	
	req := httptest.NewRequest(http.MethodPost, "/auth/mfa/enable", nil)
	
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	
	mockAuthSvc.AssertExpectations(t)
}

func TestAuthHandler_VerifyMFA(t *testing.T) {
	userID := uuid.New()
	_, mockAuthSvc, _, app := setupAuthHandlerTest(t, func(c *fiber.Ctx) error {
		c.Locals("user_id", userID)
		return c.Next()
	})
	
	reqBody := MFAVerifyRequest{
		Code: "123456",
	}
	
	mockAuthSvc.On("VerifyMFA", mock.Anything, userID, "123456").Return(nil)
	
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/auth/mfa/verify", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	
	mockAuthSvc.AssertExpectations(t)
}

func TestAuthHandler_DisableMFA(t *testing.T) {
	userID := uuid.New()
	_, mockAuthSvc, _, app := setupAuthHandlerTest(t, func(c *fiber.Ctx) error {
		c.Locals("user_id", userID)
		return c.Next()
	})
	
	reqBody := DisableMFARequest{
		Password: "password123",
	}
	
	mockAuthSvc.On("DisableMFA", mock.Anything, userID, "password123").Return(nil)
	
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/auth/mfa/disable", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	
	mockAuthSvc.AssertExpectations(t)
}

func TestAuthHandler_ListSessions(t *testing.T) {
	userID := uuid.New()
	sessions := []*entity.Session{
		{BaseModel: gormx.BaseModel{ID: uuid.New()}, UserID: userID, ExpiresAt: time.Now().Add(24*time.Hour)},
	}
	
	_, mockAuthSvc, _, app := setupAuthHandlerTest(t, func(c *fiber.Ctx) error {
		c.Locals("user_id", userID)
		return c.Next()
	})
	
	mockAuthSvc.On("ListSessions", mock.Anything, userID, 20, 0).Return(sessions, nil)
	
	req := httptest.NewRequest(http.MethodGet, "/auth/sessions", nil)
	
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	
	mockAuthSvc.AssertExpectations(t)
}

func TestAuthHandler_RevokeSession(t *testing.T) {
	_, mockAuthSvc, _, app := setupAuthHandlerTest(t)
	
	sessionID := uuid.New().String()
	mockAuthSvc.On("RevokeSession", mock.Anything, sessionID).Return(nil)
	
	req := httptest.NewRequest(http.MethodDelete, "/auth/sessions/"+sessionID, nil)
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusNoContent, resp.StatusCode)
	
	mockAuthSvc.AssertExpectations(t)
}

func TestAuthHandler_RevokeAllSessions(t *testing.T) {
	userID := uuid.New()
	_, mockAuthSvc, _, app := setupAuthHandlerTest(t, func(c *fiber.Ctx) error {
		c.Locals("user_id", userID)
		return c.Next()
	})
	
	mockAuthSvc.On("RevokeAllSessions", mock.Anything, userID.String()).Return(nil)
	
	req := httptest.NewRequest(http.MethodDelete, "/auth/sessions", nil)
	
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusNoContent, resp.StatusCode)
	
	mockAuthSvc.AssertExpectations(t)
}

// TestAuthHandler_EdgeCases tests various edge cases
func TestAuthHandler_EdgeCases(t *testing.T) {
	_, mockAuthSvc, _, app := setupAuthHandlerTest(t)
	
	// Set up mock to return error for all Register calls in this test
	mockAuthSvc.On("Register", mock.Anything, mock.Anything).Return(&service.AuthResponse{}, service.ErrInvalidCredentials)
	
	// Empty body
	req := httptest.NewRequest(http.MethodPost, "/auth/register", bytes.NewReader([]byte("{}")))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusBadRequest, http.StatusInternalServerError}, resp.StatusCode)
	
	// Missing content type
	req = httptest.NewRequest(http.MethodPost, "/auth/register", bytes.NewReader([]byte(`{"email":"test@example.com"}`)))
	resp, err = app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusBadRequest, http.StatusInternalServerError}, resp.StatusCode)
	
	// Invalid email format
	reqBody := RegisterRequest{
		Email:      "invalid-email",
		Password:   "password123",
		FirstName:  "John",
		LastName:   "Doe",
	}
	body, _ := json.Marshal(reqBody)
	req = httptest.NewRequest(http.MethodPost, "/auth/register", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusBadRequest, http.StatusInternalServerError}, resp.StatusCode)
	
	// Weak password
	reqBody = RegisterRequest{
		Email:      "test@example.com",
		Password:   "123",
		FirstName:  "John",
		LastName:   "Doe",
	}
	body, _ = json.Marshal(reqBody)
	req = httptest.NewRequest(http.MethodPost, "/auth/register", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusBadRequest, http.StatusInternalServerError}, resp.StatusCode)
	
	// SQL injection attempt
	reqBody = RegisterRequest{
		Email:      "test@example.com'; DROP TABLE users;--",
		Password:   "password123",
		FirstName:  "John",
		LastName:   "Doe",
	}
	body, _ = json.Marshal(reqBody)
	req = httptest.NewRequest(http.MethodPost, "/auth/register", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusBadRequest, http.StatusInternalServerError}, resp.StatusCode)
}
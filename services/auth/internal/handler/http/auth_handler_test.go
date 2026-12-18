package http

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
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
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*jwt.Claims), args.Error(1)
}

func (m *MockAuthService) IntrospectToken(ctx context.Context, token string) (*jwt.Claims, error) {
	args := m.Called(ctx, token)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*jwt.Claims), args.Error(1)
}

func (m *MockAuthService) ChangePassword(ctx context.Context, userID uuid.UUID, oldPassword, newPassword string) error {
	args := m.Called(ctx, userID, oldPassword, newPassword)
	return args.Error(0)
}

func (m *MockAuthService) RegisterPhone(ctx context.Context, req *service.RegisterPhoneRequest) (*service.PhoneRegisterResponse, error) {
	args := m.Called(ctx, req)
	return args.Get(0).(*service.PhoneRegisterResponse), args.Error(1)
}

func (m *MockAuthService) ResendPhoneOtp(ctx context.Context, phoneNumber, channel string) error {
	args := m.Called(ctx, phoneNumber, channel)
	return args.Error(0)
}

func (m *MockAuthService) VerifyPhone(ctx context.Context, req *service.VerifyPhoneRequest) (*service.AuthResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*service.AuthResponse), args.Error(1)
}

func (m *MockAuthService) SendPhoneLoginOtp(ctx context.Context, req *service.SendPhoneLoginOtpRequest) (*service.PhoneSendOtpResponse, error) {
	args := m.Called(ctx, req)
	return args.Get(0).(*service.PhoneSendOtpResponse), args.Error(1)
}

func (m *MockAuthService) VerifyPhoneLogin(ctx context.Context, req *service.VerifyPhoneLoginRequest) (*service.AuthResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*service.AuthResponse), args.Error(1)
}

func (m *MockAuthService) CompleteProfile(ctx context.Context, userID uuid.UUID, req *service.CompleteProfileRequest) error {
	args := m.Called(ctx, userID, req)
	return args.Error(0)
}

func (m *MockAuthService) GetEncryptionKey(ctx context.Context) (*service.EncryptionKeyResponse, error) {
	args := m.Called(ctx)
	return args.Get(0).(*service.EncryptionKeyResponse), args.Error(1)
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
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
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

func createAuthUser(t *testing.T, id string) *service.UserDTO {
	return &service.UserDTO{
		ID:          id,
		Email:       "test@example.com",
		FirstName:   "John",
		LastName:    "Doe",
		Phone:       nil,
		AvatarURL:   nil,
		IsActive:    true,
		IsVerified:  true,
		MFAEnabled:  false,
		Roles:       []string{"user"},
		Permissions: []string{"read", "write"},
	}
}

func TestAuthHandler_Register_Success(t *testing.T) {
	_, mockAuthSvc, _, app := setupAuthHandlerTest(t)

	reqBody := RegisterRequest{
		Email:      "test@example.com",
		Password:   "password123",
		FirstName:  "John",
		LastName:   "Doe",
		Phone:      "+1234567890",
		TenantName: "Test Tenant",
		TenantSlug: "test-tenant",
	}

	userID := uuid.New().String()
	expectedReq := &service.RegisterRequest{
		Email:      "test@example.com",
		Password:   "password123",
		FirstName:  "John",
		LastName:   "Doe",
		Phone:      "+1234567890",
		TenantName: "Test Tenant",
		TenantSlug: "test-tenant",
	}

	mockAuthSvc.On("Register", mock.Anything, expectedReq).Return(&service.AuthResponse{
		User: &service.UserDTO{
			ID:        userID,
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

func TestAuthHandler_Register_ValidationError(t *testing.T) {
	_, _, _, app := setupAuthHandlerTest(t)

	reqBody := RegisterRequest{
		Email: "invalid-email",
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/auth/register", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestAuthHandler_Register_UserExists(t *testing.T) {
	_, mockAuthSvc, _, app := setupAuthHandlerTest(t)

	reqBody := RegisterRequest{
		Email:      "test@example.com",
		Password:   "password123",
		FirstName:  "John",
		LastName:   "Doe",
		TenantName: "Test Tenant",
		TenantSlug: "test-tenant",
	}

	expectedReq := &service.RegisterRequest{
		Email:      "test@example.com",
		Password:   "password123",
		FirstName:  "John",
		LastName:   "Doe",
		TenantName: "Test Tenant",
		TenantSlug: "test-tenant",
	}

	mockAuthSvc.On("Register", mock.Anything, expectedReq).Return(&service.AuthResponse{}, service.ErrUserAlreadyExists)

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/auth/register", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	mockAuthSvc.AssertExpectations(t)
}

func TestAuthHandler_Login_Success(t *testing.T) {
	_, mockAuthSvc, _, app := setupAuthHandlerTest(t)

	reqBody := LoginRequest{
		Email:    "test@example.com",
		Password: "password123",
		MFACode:  "123456",
	}

	userID := uuid.New().String()
	mockAuthSvc.On("Login", mock.Anything, mock.MatchedBy(func(req *service.LoginRequest) bool {
		return req.Email == "test@example.com" && req.Password == "password123"
	})).Return(&service.AuthResponse{
		User: &service.UserDTO{
			ID:        userID,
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

func TestAuthHandler_Login_MFARequired(t *testing.T) {
	_, mockAuthSvc, _, app := setupAuthHandlerTest(t)

	reqBody := LoginRequest{
		Email:    "test@example.com",
		Password: "password123",
	}

	mockAuthSvc.On("Login", mock.Anything, mock.Anything).Return(&service.AuthResponse{}, service.ErrMFARequired)

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)

	mockAuthSvc.AssertExpectations(t)
}

func TestAuthHandler_Login_AccountDisabled(t *testing.T) {
	_, mockAuthSvc, _, app := setupAuthHandlerTest(t)

	reqBody := LoginRequest{
		Email:    "test@example.com",
		Password: "password123",
	}

	mockAuthSvc.On("Login", mock.Anything, mock.Anything).Return(&service.AuthResponse{}, service.ErrAccountDisabled)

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

func TestAuthHandler_Login_ValidationError(t *testing.T) {
	_, _, _, app := setupAuthHandlerTest(t)

	reqBody := LoginRequest{
		Email: "invalid-email",
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestAuthHandler_RefreshToken_Success(t *testing.T) {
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

func TestAuthHandler_RefreshToken_ExpiredToken(t *testing.T) {
	_, mockAuthSvc, _, app := setupAuthHandlerTest(t)

	reqBody := RefreshTokenRequest{
		RefreshToken: "expired-token",
	}

	mockAuthSvc.On("RefreshToken", mock.Anything, "expired-token").Return(&service.TokenPair{}, service.ErrTokenExpired)

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/auth/refresh", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)

	mockAuthSvc.AssertExpectations(t)
}

func TestAuthHandler_RefreshToken_InvalidJSON(t *testing.T) {
	_, _, _, app := setupAuthHandlerTest(t)

	req := httptest.NewRequest(http.MethodPost, "/auth/refresh", bytes.NewReader([]byte("invalid")))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestAuthHandler_RefreshToken_MissingToken(t *testing.T) {
	_, _, _, app := setupAuthHandlerTest(t)

	reqBody := RefreshTokenRequest{}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/auth/refresh", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestAuthHandler_Logout_Success(t *testing.T) {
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

func TestAuthHandler_VerifyEmail_Success(t *testing.T) {
	_, mockAuthSvc, _, app := setupAuthHandlerTest(t)

	mockAuthSvc.On("VerifyEmail", mock.Anything, "valid-token").Return(nil)

	req := httptest.NewRequest(http.MethodGet, "/auth/verify-email?token=valid-token", nil)
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	mockAuthSvc.AssertExpectations(t)
}

func TestAuthHandler_VerifyEmail_PostMethod(t *testing.T) {
	_, mockAuthSvc, _, app := setupAuthHandlerTest(t)

	reqBody := struct {
		Token string `json:"token"`
	}{Token: "valid-token"}

	mockAuthSvc.On("VerifyEmail", mock.Anything, "valid-token").Return(nil)

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/auth/verify-email", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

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

func TestAuthHandler_VerifyEmail_InvalidToken(t *testing.T) {
	_, mockAuthSvc, _, app := setupAuthHandlerTest(t)

	mockAuthSvc.On("VerifyEmail", mock.Anything, "invalid-token").Return(assert.AnError)

	req := httptest.NewRequest(http.MethodGet, "/auth/verify-email?token=invalid-token", nil)
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	mockAuthSvc.AssertExpectations(t)
}

func TestAuthHandler_ResendVerification_Success(t *testing.T) {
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

func TestAuthHandler_ResendVerification_UserNotFound(t *testing.T) {
	_, mockAuthSvc, _, app := setupAuthHandlerTest(t)

	reqBody := ResendVerificationRequest{
		Email: "nonexistent@example.com",
	}

	mockAuthSvc.On("ResendVerification", mock.Anything, "nonexistent@example.com").Return(errors.New("record not found"))

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/auth/resend-verification", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)

	mockAuthSvc.AssertExpectations(t)
}

func TestAuthHandler_RequestPasswordReset_Success(t *testing.T) {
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

func TestAuthHandler_RequestPasswordReset_UserNotFound(t *testing.T) {
	_, mockAuthSvc, _, app := setupAuthHandlerTest(t)

	reqBody := ForgotPasswordRequest{
		Email: "nonexistent@example.com",
	}

	mockAuthSvc.On("RequestPasswordReset", mock.Anything, "nonexistent@example.com").Return(errors.New("record not found"))

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/auth/forgot-password", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode) // Anti-enumeration

	mockAuthSvc.AssertExpectations(t)
}

func TestAuthHandler_ResetPassword_Success(t *testing.T) {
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

func TestAuthHandler_ResetPassword_InvalidToken(t *testing.T) {
	_, mockAuthSvc, _, app := setupAuthHandlerTest(t)

	reqBody := ResetPasswordRequest{
		Token:       "invalid-token",
		NewPassword: "newpassword123",
	}

	mockAuthSvc.On("ResetPassword", mock.Anything, "invalid-token", "newpassword123").Return(assert.AnError)

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/auth/reset-password", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	mockAuthSvc.AssertExpectations(t)
}

func TestAuthHandler_ChangePassword_Success(t *testing.T) {
	userID := uuid.New()
	_, mockAuthSvc, _, app := setupAuthHandlerTest(t, func(c *fiber.Ctx) error {
		c.Locals("user_id", userID)
		return c.Next()
	})

	reqBody := ChangePasswordRequest{
		OldPassword: "oldpassword123",
		NewPassword: "newpassword123",
	}

	mockAuthSvc.On("ChangePassword", mock.Anything, userID, "oldpassword123", "newpassword123").Return(nil)

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/auth/change-password", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	mockAuthSvc.AssertExpectations(t)
}

func TestAuthHandler_ChangePassword_Unauthenticated(t *testing.T) {
	_, _, _, app := setupAuthHandlerTest(t)

	reqBody := ChangePasswordRequest{
		OldPassword: "oldpassword123",
		NewPassword: "newpassword123",
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/auth/change-password", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestAuthHandler_ChangePassword_WrongOldPassword(t *testing.T) {
	userID := uuid.New()
	_, mockAuthSvc, _, app := setupAuthHandlerTest(t, func(c *fiber.Ctx) error {
		c.Locals("user_id", userID)
		return c.Next()
	})

	reqBody := ChangePasswordRequest{
		OldPassword: "wrongpassword",
		NewPassword: "newpassword123",
	}

	mockAuthSvc.On("ChangePassword", mock.Anything, userID, "wrongpassword", "newpassword123").Return(service.ErrInvalidCredentials)

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/auth/change-password", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	mockAuthSvc.AssertExpectations(t)
}

func TestAuthHandler_EnableMFA_Success(t *testing.T) {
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

	var result map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&result)
	assert.NoError(t, err)
	assert.Equal(t, "secret", result["secret"])
	assert.Equal(t, "qrcode", result["qr_code"])
	assert.Len(t, result["backup_codes"], 2)

	mockAuthSvc.AssertExpectations(t)
}

func TestAuthHandler_EnableMFA_Unauthenticated(t *testing.T) {
	_, _, _, app := setupAuthHandlerTest(t)

	req := httptest.NewRequest(http.MethodPost, "/auth/mfa/enable", nil)

	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestAuthHandler_EnableMFA_AlreadyEnabled(t *testing.T) {
	userID := uuid.New()
	_, mockAuthSvc, _, app := setupAuthHandlerTest(t, func(c *fiber.Ctx) error {
		c.Locals("user_id", userID)
		return c.Next()
	})

	mockAuthSvc.On("EnableMFA", mock.Anything, userID).Return(&service.MFASetup{}, service.ErrMFAAlreadyEnabled)

	req := httptest.NewRequest(http.MethodPost, "/auth/mfa/enable", nil)

	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusConflict, resp.StatusCode)

	mockAuthSvc.AssertExpectations(t)
}

func TestAuthHandler_VerifyMFA_Success(t *testing.T) {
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

func TestAuthHandler_VerifyMFA_Unauthenticated(t *testing.T) {
	_, _, _, app := setupAuthHandlerTest(t)

	reqBody := MFAVerifyRequest{
		Code: "123456",
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/auth/mfa/verify", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestAuthHandler_VerifyMFA_InvalidCode(t *testing.T) {
	userID := uuid.New()
	_, mockAuthSvc, _, app := setupAuthHandlerTest(t, func(c *fiber.Ctx) error {
		c.Locals("user_id", userID)
		return c.Next()
	})

	reqBody := MFAVerifyRequest{
		Code: "000000",
	}

	mockAuthSvc.On("VerifyMFA", mock.Anything, userID, "000000").Return(service.ErrInvalidMFACode)

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/auth/mfa/verify", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	mockAuthSvc.AssertExpectations(t)
}

func TestAuthHandler_DisableMFA_Success(t *testing.T) {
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

func TestAuthHandler_DisableMFA_Unauthenticated(t *testing.T) {
	_, _, _, app := setupAuthHandlerTest(t)

	reqBody := DisableMFARequest{
		Password: "password123",
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/auth/mfa/disable", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestAuthHandler_DisableMFA_NotEnabled(t *testing.T) {
	userID := uuid.New()
	_, mockAuthSvc, _, app := setupAuthHandlerTest(t, func(c *fiber.Ctx) error {
		c.Locals("user_id", userID)
		return c.Next()
	})

	reqBody := DisableMFARequest{
		Password: "password123",
	}

	mockAuthSvc.On("DisableMFA", mock.Anything, userID, "password123").Return(service.ErrMFANotEnabled)

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/auth/mfa/disable", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	mockAuthSvc.AssertExpectations(t)
}

func TestAuthHandler_DisableMFA_WrongPassword(t *testing.T) {
	userID := uuid.New()
	_, mockAuthSvc, _, app := setupAuthHandlerTest(t, func(c *fiber.Ctx) error {
		c.Locals("user_id", userID)
		return c.Next()
	})

	reqBody := DisableMFARequest{
		Password: "wrongpassword",
	}

	mockAuthSvc.On("DisableMFA", mock.Anything, userID, "wrongpassword").Return(service.ErrInvalidCredentials)

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/auth/mfa/disable", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	mockAuthSvc.AssertExpectations(t)
}

func TestAuthHandler_ListSessions_Success(t *testing.T) {
	userID := uuid.New()
	sessions := []*entity.Session{
		{BaseModel: gormx.BaseModel{ID: uuid.New()}, UserID: userID, ExpiresAt: time.Now().Add(24 * time.Hour)},
		{BaseModel: gormx.BaseModel{ID: uuid.New()}, UserID: userID, ExpiresAt: time.Now().Add(12 * time.Hour)},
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

	var result []*entity.Session
	err = json.NewDecoder(resp.Body).Decode(&result)
	assert.NoError(t, err)
	assert.Len(t, result, 2)

	mockAuthSvc.AssertExpectations(t)
}

func TestAuthHandler_ListSessions_Unauthenticated(t *testing.T) {
	_, _, _, app := setupAuthHandlerTest(t)

	req := httptest.NewRequest(http.MethodGet, "/auth/sessions", nil)

	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestAuthHandler_ListSessions_WithParams(t *testing.T) {
	userID := uuid.New()
	sessions := []*entity.Session{
		{BaseModel: gormx.BaseModel{ID: uuid.New()}, UserID: userID, ExpiresAt: time.Now().Add(24 * time.Hour)},
	}

	_, mockAuthSvc, _, app := setupAuthHandlerTest(t, func(c *fiber.Ctx) error {
		c.Locals("user_id", userID)
		return c.Next()
	})

	mockAuthSvc.On("ListSessions", mock.Anything, userID, 10, 5).Return(sessions, nil)

	req := httptest.NewRequest(http.MethodGet, "/auth/sessions?limit=10&offset=5", nil)

	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	mockAuthSvc.AssertExpectations(t)
}

func TestAuthHandler_RevokeSession_Success(t *testing.T) {
	_, mockAuthSvc, _, app := setupAuthHandlerTest(t)

	sessionID := uuid.New().String()
	mockAuthSvc.On("RevokeSession", mock.Anything, sessionID).Return(nil)

	req := httptest.NewRequest(http.MethodDelete, "/auth/sessions/"+sessionID, nil)
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusNoContent, resp.StatusCode)

	mockAuthSvc.AssertExpectations(t)
}

func TestAuthHandler_RevokeAllSessions_Success(t *testing.T) {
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

func TestAuthHandler_RevokeAllSessions_Unauthenticated(t *testing.T) {
	_, _, _, app := setupAuthHandlerTest(t)

	req := httptest.NewRequest(http.MethodDelete, "/auth/sessions", nil)

	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestAuthHandler_GetEncryptionKey_Success(t *testing.T) {
	_, mockAuthSvc, _, app := setupAuthHandlerTest(t)

	mockAuthSvc.On("GetEncryptionKey", mock.Anything).Return(&service.EncryptionKeyResponse{
		PublicKey: "-----BEGIN PUBLIC KEY-----\ntest-key\n-----END PUBLIC KEY-----",
		ExpiresAt: time.Now().Add(24 * time.Hour).Unix(),
	}, nil)

	req := httptest.NewRequest(http.MethodGet, "/auth/encryption-key", nil)
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var result service.EncryptionKeyResponse
	err = json.NewDecoder(resp.Body).Decode(&result)
	assert.NoError(t, err)
	assert.Contains(t, result.PublicKey, "BEGIN PUBLIC KEY")

	mockAuthSvc.AssertExpectations(t)
}

func TestAuthHandler_RegisterPhone_Success(t *testing.T) {
	_, mockAuthSvc, _, app := setupAuthHandlerTest(t)

	reqBody := RegisterPhoneRequest{
		PhoneNumber: "+1234567890",
	}

	mockAuthSvc.On("RegisterPhone", mock.Anything, mock.AnythingOfType("*service.RegisterPhoneRequest")).Return(&service.PhoneRegisterResponse{
		PhoneNumber:      "+1234567890",
		Message:          "OTP sent",
		OTPExpiryMinutes: 10,
	}, nil)

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/auth/register/phone", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	mockAuthSvc.AssertExpectations(t)
}

func TestAuthHandler_ResendPhoneOtp_Success(t *testing.T) {
	_, mockAuthSvc, _, app := setupAuthHandlerTest(t)

	reqBody := ResendPhoneOtpRequest{
		PhoneNumber: "+1234567890",
		Channel:     "sms",
	}

	mockAuthSvc.On("ResendPhoneOtp", mock.Anything, "+1234567890", "sms").Return(nil)

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/auth/resend-phone-otp", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	mockAuthSvc.AssertExpectations(t)
}

func TestAuthHandler_VerifyPhone_Success(t *testing.T) {
	_, mockAuthSvc, _, app := setupAuthHandlerTest(t)

	userID := uuid.New().String()
	reqBody := VerifyPhoneRequest{
		PhoneNumber: "+1234567890",
		Code:        "123456",
	}

	mockAuthSvc.On("VerifyPhone", mock.Anything, mock.AnythingOfType("*service.VerifyPhoneRequest")).Return(&service.AuthResponse{
		User: &service.UserDTO{
			ID:    userID,
			Email: "test@example.com",
		},
		AccessToken:  "access-token",
		RefreshToken: "refresh-token",
		ExpiresIn:    3600,
	}, nil)

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/auth/verify-phone", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	mockAuthSvc.AssertExpectations(t)
}

func TestAuthHandler_VerifyPhone_InvalidCode(t *testing.T) {
	_, mockAuthSvc, _, app := setupAuthHandlerTest(t)

	reqBody := VerifyPhoneRequest{
		PhoneNumber: "+1234567890",
		Code:        "000000",
	}

	mockAuthSvc.On("VerifyPhone", mock.Anything, mock.AnythingOfType("*service.VerifyPhoneRequest")).Return(nil, service.ErrInvalidCredentials)

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/auth/verify-phone", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)

	mockAuthSvc.AssertExpectations(t)
}

func TestAuthHandler_SendPhoneLoginOtp_Success(t *testing.T) {
	_, mockAuthSvc, _, app := setupAuthHandlerTest(t)

	reqBody := SendPhoneLoginOtpRequest{
		PhoneNumber: "+1234567890",
		Channel:     "sms",
	}

	mockAuthSvc.On("SendPhoneLoginOtp", mock.Anything, mock.AnythingOfType("*service.SendPhoneLoginOtpRequest")).Return(&service.PhoneSendOtpResponse{
		PhoneNumber:      "+1234567890",
		OTPExpiryMinutes: 10,
		IsNewUser:        false,
	}, nil)

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/auth/send-phone-login-otp", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	mockAuthSvc.AssertExpectations(t)
}

func TestAuthHandler_VerifyPhoneLogin_Success(t *testing.T) {
	_, mockAuthSvc, _, app := setupAuthHandlerTest(t)

	userID := uuid.New().String()
	reqBody := VerifyPhoneLoginRequest{
		PhoneNumber: "+1234567890",
		Code:        "123456",
	}

	mockAuthSvc.On("VerifyPhoneLogin", mock.Anything, mock.AnythingOfType("*service.VerifyPhoneLoginRequest")).Return(&service.AuthResponse{
		User: &service.UserDTO{
			ID:    userID,
			Email: "test@example.com",
		},
		AccessToken:  "access-token",
		RefreshToken: "refresh-token",
		ExpiresIn:    3600,
	}, nil)

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/auth/verify-phone-login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	mockAuthSvc.AssertExpectations(t)
}

func TestAuthHandler_CompleteProfile_Success(t *testing.T) {
	userID := uuid.New()
	_, mockAuthSvc, _, app := setupAuthHandlerTest(t, func(c *fiber.Ctx) error {
		c.Locals("user_id", userID)
		return c.Next()
	})

	reqBody := CompleteProfileRequest{
		Email:    "new@example.com",
		FullName: "New Name",
	}

	mockAuthSvc.On("CompleteProfile", mock.Anything, userID, mock.AnythingOfType("*service.CompleteProfileRequest")).Return(nil)

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/auth/complete-profile", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	mockAuthSvc.AssertExpectations(t)
}

func TestAuthHandler_CompleteProfile_Unauthenticated(t *testing.T) {
	_, _, _, app := setupAuthHandlerTest(t)

	reqBody := CompleteProfileRequest{
		Email:    "new@example.com",
		FullName: "New Name",
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/auth/complete-profile", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestAuthHandler_Routes_BothPrefixes(t *testing.T) {
	_, _, _, app := setupAuthHandlerTest(t)

	// Test /auth prefix
	req := httptest.NewRequest(http.MethodPost, "/auth/register", bytes.NewReader([]byte(`{"email":"test@test.com","password":"pass123","first_name":"T","last_name":"U"}`)))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req, -1)
	assert.NotEqual(t, http.StatusNotFound, resp.StatusCode)

	// Test /api/v1/auth prefix
	req = httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader([]byte(`{"email":"test@test.com","password":"pass123","first_name":"T","last_name":"U"}`)))
	req.Header.Set("Content-Type", "application/json")
	resp, _ = app.Test(req, -1)
	assert.NotEqual(t, http.StatusNotFound, resp.StatusCode)
}

func TestAuthHandler_EdgeCases(t *testing.T) {
	_, mockAuthSvc, _, app := setupAuthHandlerTest(t)

	mockAuthSvc.On("Register", mock.Anything, mock.Anything).Return(&service.AuthResponse{}, service.ErrInvalidCredentials)

	// Empty body
	req := httptest.NewRequest(http.MethodPost, "/auth/register", bytes.NewReader([]byte("{}")))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	// Missing content type
	req = httptest.NewRequest(http.MethodPost, "/auth/register", bytes.NewReader([]byte(`{"email":"test@example.com"}`)))
	resp, err = app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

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
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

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
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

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
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestAuthHandler_ApiV1Prefix_AllEndpoints(t *testing.T) {
	_, mockAuthSvc, _, app := setupAuthHandlerTest(t)

	// Test a few endpoints under /api/v1/auth prefix
	mockAuthSvc.On("VerifyEmail", mock.Anything, "token").Return(nil)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/verify-email?token=token", nil)
	resp, _ := app.Test(req, -1)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	mockAuthSvc.On("ResendVerification", mock.Anything, "test@test.com").Return(nil)
	reqBody := ResendVerificationRequest{Email: "test@test.com"}
	body, _ := json.Marshal(reqBody)
	req = httptest.NewRequest(http.MethodPost, "/api/v1/auth/resend-verification", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ = app.Test(req, -1)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

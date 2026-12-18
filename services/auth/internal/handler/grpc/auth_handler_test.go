package grpc

import (
	"context"
	"testing"

	"github.com/bhukkad/api/gen/go/auth/v1"
	"github.com/bhukkad/auth/internal/domain/entity"
	"github.com/bhukkad/auth/internal/domain/service"
	"github.com/bhukkad/platform/auth/jwt"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// MockAuthService mocks the AuthService interface for gRPC tests
type MockAuthServiceGRPC struct {
	mock.Mock
	service.AuthService
}

func (m *MockAuthServiceGRPC) Register(ctx context.Context, req *service.RegisterRequest) (*service.AuthResponse, error) {
	args := m.Called(ctx, req)
	return args.Get(0).(*service.AuthResponse), args.Error(1)
}

func (m *MockAuthServiceGRPC) Login(ctx context.Context, req *service.LoginRequest) (*service.AuthResponse, error) {
	args := m.Called(ctx, req)
	return args.Get(0).(*service.AuthResponse), args.Error(1)
}

func (m *MockAuthServiceGRPC) RefreshToken(ctx context.Context, refreshToken string) (*service.TokenPair, error) {
	args := m.Called(ctx, refreshToken)
	return args.Get(0).(*service.TokenPair), args.Error(1)
}

func (m *MockAuthServiceGRPC) Logout(ctx context.Context, accessToken string) error {
	args := m.Called(ctx, accessToken)
	return args.Error(0)
}

func (m *MockAuthServiceGRPC) RevokeAllSessions(ctx context.Context, userID string) error {
	args := m.Called(ctx, userID)
	return args.Error(0)
}

func (m *MockAuthServiceGRPC) VerifyEmail(ctx context.Context, token string) error {
	args := m.Called(ctx, token)
	return args.Error(0)
}

func (m *MockAuthServiceGRPC) ResendVerification(ctx context.Context, email string) error {
	args := m.Called(ctx, email)
	return args.Error(0)
}

func (m *MockAuthServiceGRPC) RequestPasswordReset(ctx context.Context, email string) error {
	args := m.Called(ctx, email)
	return args.Error(0)
}

func (m *MockAuthServiceGRPC) ResetPassword(ctx context.Context, token, newPassword string) error {
	args := m.Called(ctx, token, newPassword)
	return args.Error(0)
}

func (m *MockAuthServiceGRPC) EnableMFA(ctx context.Context, userID uuid.UUID) (*service.MFASetup, error) {
	args := m.Called(ctx, userID)
	return args.Get(0).(*service.MFASetup), args.Error(1)
}

func (m *MockAuthServiceGRPC) VerifyMFA(ctx context.Context, userID uuid.UUID, code string) error {
	args := m.Called(ctx, userID, code)
	return args.Error(0)
}

func (m *MockAuthServiceGRPC) DisableMFA(ctx context.Context, userID uuid.UUID, password string) error {
	args := m.Called(ctx, userID, password)
	return args.Error(0)
}

func (m *MockAuthServiceGRPC) ListSessions(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*entity.Session, error) {
	args := m.Called(ctx, userID, limit, offset)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.Session), args.Error(1)
}

func (m *MockAuthServiceGRPC) RevokeSession(ctx context.Context, sessionID string) error {
	args := m.Called(ctx, sessionID)
	return args.Error(0)
}

func (m *MockAuthServiceGRPC) ValidateToken(ctx context.Context, token string) (*jwt.Claims, error) {
	args := m.Called(ctx, token)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*jwt.Claims), args.Error(1)
}

func (m *MockAuthServiceGRPC) IntrospectToken(ctx context.Context, token string) (*jwt.Claims, error) {
	args := m.Called(ctx, token)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*jwt.Claims), args.Error(1)
}

func (m *MockAuthServiceGRPC) ChangePassword(ctx context.Context, userID uuid.UUID, oldPassword, newPassword string) error {
	args := m.Called(ctx, userID, oldPassword, newPassword)
	return args.Error(0)
}

func (m *MockAuthServiceGRPC) RegisterPhone(ctx context.Context, req *service.RegisterPhoneRequest) (*service.PhoneRegisterResponse, error) {
	args := m.Called(ctx, req)
	return args.Get(0).(*service.PhoneRegisterResponse), args.Error(1)
}

func (m *MockAuthServiceGRPC) ResendPhoneOtp(ctx context.Context, phoneNumber, channel string) error {
	args := m.Called(ctx, phoneNumber, channel)
	return args.Error(0)
}

func (m *MockAuthServiceGRPC) VerifyPhone(ctx context.Context, req *service.VerifyPhoneRequest) (*service.AuthResponse, error) {
	args := m.Called(ctx, req)
	return args.Get(0).(*service.AuthResponse), args.Error(1)
}

func (m *MockAuthServiceGRPC) SendPhoneLoginOtp(ctx context.Context, req *service.SendPhoneLoginOtpRequest) (*service.PhoneSendOtpResponse, error) {
	args := m.Called(ctx, req)
	return args.Get(0).(*service.PhoneSendOtpResponse), args.Error(1)
}

func (m *MockAuthServiceGRPC) VerifyPhoneLogin(ctx context.Context, req *service.VerifyPhoneLoginRequest) (*service.AuthResponse, error) {
	args := m.Called(ctx, req)
	return args.Get(0).(*service.AuthResponse), args.Error(1)
}

func (m *MockAuthServiceGRPC) CompleteProfile(ctx context.Context, userID uuid.UUID, req *service.CompleteProfileRequest) error {
	args := m.Called(ctx, userID, req)
	return args.Error(0)
}

func (m *MockAuthServiceGRPC) GetEncryptionKey(ctx context.Context) (*service.EncryptionKeyResponse, error) {
	args := m.Called(ctx)
	return args.Get(0).(*service.EncryptionKeyResponse), args.Error(1)
}

func setupGRPCHandlerTest(t *testing.T) (*AuthServer, *MockAuthServiceGRPC) {
	mockAuthSvc := new(MockAuthServiceGRPC)
	server := NewAuthServer(mockAuthSvc)
	return server, mockAuthSvc
}

func TestAuthServer_Register_Success(t *testing.T) {
	server, mockAuthSvc := setupGRPCHandlerTest(t)

	userID := uuid.New().String()
	req := &authv1.RegisterRequest{
		Email:      "test@example.com",
		Password:   "password123",
		FirstName:  "John",
		LastName:   "Doe",
		Phone:      "+1234567890",
		TenantName: "Test Tenant",
		TenantSlug: "test-tenant",
	}

	mockAuthSvc.On("Register", mock.Anything, mock.MatchedBy(func(r *service.RegisterRequest) bool {
		return r.Email == "test@example.com" && r.Password == "password123"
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

	resp, err := server.Register(context.Background(), req)

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, userID, resp.User.Id)
	assert.Equal(t, "test@example.com", resp.User.Email)
	assert.Equal(t, "access-token", resp.AccessToken)
	assert.Equal(t, "refresh-token", resp.RefreshToken)

	mockAuthSvc.AssertExpectations(t)
}

func TestAuthServer_Register_UserExists(t *testing.T) {
	server, mockAuthSvc := setupGRPCHandlerTest(t)

	req := &authv1.RegisterRequest{
		Email:      "existing@example.com",
		Password:   "password123",
		FirstName:  "John",
		LastName:   "Doe",
	}

	mockAuthSvc.On("Register", mock.Anything, mock.Anything).Return(&service.AuthResponse{}, service.ErrUserAlreadyExists)

	_, err := server.Register(context.Background(), req)

	assert.Error(t, err)
	st, ok := status.FromError(err)
	assert.True(t, ok)
	assert.Equal(t, codes.AlreadyExists, st.Code())

	mockAuthSvc.AssertExpectations(t)
}

func TestAuthServer_Login_Success(t *testing.T) {
	server, mockAuthSvc := setupGRPCHandlerTest(t)

	userID := uuid.New().String()
	req := &authv1.LoginRequest{
		Email:    "test@example.com",
		Password: "password123",
		MfaCode:  "123456",
	}

	mockAuthSvc.On("Login", mock.Anything, mock.MatchedBy(func(r *service.LoginRequest) bool {
		return r.Email == "test@example.com" && r.Password == "password123"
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

	resp, err := server.Login(context.Background(), req)

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, userID, resp.User.Id)
	assert.Equal(t, "access-token", resp.AccessToken)

	mockAuthSvc.AssertExpectations(t)
}

func TestAuthServer_Login_InvalidCredentials(t *testing.T) {
	server, mockAuthSvc := setupGRPCHandlerTest(t)

	req := &authv1.LoginRequest{
		Email:    "test@example.com",
		Password: "wrongpassword",
	}

	mockAuthSvc.On("Login", mock.Anything, mock.Anything).Return(&service.AuthResponse{}, service.ErrInvalidCredentials)

	_, err := server.Login(context.Background(), req)

	assert.Error(t, err)
	st, ok := status.FromError(err)
	assert.True(t, ok)
	assert.Equal(t, codes.Unauthenticated, st.Code())

	mockAuthSvc.AssertExpectations(t)
}

func TestAuthServer_Login_MFARequired(t *testing.T) {
	server, mockAuthSvc := setupGRPCHandlerTest(t)

	req := &authv1.LoginRequest{
		Email:    "test@example.com",
		Password: "password123",
	}

	mockAuthSvc.On("Login", mock.Anything, mock.Anything).Return(&service.AuthResponse{}, service.ErrMFARequired)

	_, err := server.Login(context.Background(), req)

	assert.Error(t, err)
	st, ok := status.FromError(err)
	assert.True(t, ok)
	assert.Equal(t, codes.Unauthenticated, st.Code())

	mockAuthSvc.AssertExpectations(t)
}

func TestAuthServer_RefreshToken_Success(t *testing.T) {
	server, mockAuthSvc := setupGRPCHandlerTest(t)

	req := &authv1.RefreshTokenRequest{
		RefreshToken: "refresh-token",
	}

	mockAuthSvc.On("RefreshToken", mock.Anything, "refresh-token").Return(&service.TokenPair{
		AccessToken:  "new-access-token",
		RefreshToken: "new-refresh-token",
		ExpiresIn:    3600,
	}, nil)

	resp, err := server.RefreshToken(context.Background(), req)

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, "new-access-token", resp.AccessToken)
	assert.Equal(t, "new-refresh-token", resp.RefreshToken)

	mockAuthSvc.AssertExpectations(t)
}

func TestAuthServer_RefreshToken_InvalidToken(t *testing.T) {
	server, mockAuthSvc := setupGRPCHandlerTest(t)

	req := &authv1.RefreshTokenRequest{
		RefreshToken: "invalid-token",
	}

	mockAuthSvc.On("RefreshToken", mock.Anything, "invalid-token").Return(&service.TokenPair{}, service.ErrInvalidToken)

	_, err := server.RefreshToken(context.Background(), req)

	assert.Error(t, err)
	st, ok := status.FromError(err)
	assert.True(t, ok)
	assert.Equal(t, codes.Unauthenticated, st.Code())

	mockAuthSvc.AssertExpectations(t)
}

func TestAuthServer_Logout_Success(t *testing.T) {
	server, mockAuthSvc := setupGRPCHandlerTest(t)

	req := &authv1.LogoutRequest{
		AccessToken: "Bearer access-token",
	}

	mockAuthSvc.On("Logout", mock.Anything, "Bearer access-token").Return(nil)

	resp, err := server.Logout(context.Background(), req)

	assert.NoError(t, err)
	assert.NotNil(t, resp)

	mockAuthSvc.AssertExpectations(t)
}

func TestAuthServer_RevokeAllSessions_Success(t *testing.T) {
	server, mockAuthSvc := setupGRPCHandlerTest(t)

	userID := uuid.New().String()
	req := &authv1.RevokeAllSessionsRequest{
		UserId: userID,
	}

	mockAuthSvc.On("RevokeAllSessions", mock.Anything, userID).Return(nil)

	resp, err := server.RevokeAllSessions(context.Background(), req)

	assert.NoError(t, err)
	assert.NotNil(t, resp)

	mockAuthSvc.AssertExpectations(t)
}

func TestAuthServer_VerifyEmail_Success(t *testing.T) {
	server, mockAuthSvc := setupGRPCHandlerTest(t)

	req := &authv1.VerifyEmailRequest{
		Token: "valid-token",
	}

	mockAuthSvc.On("VerifyEmail", mock.Anything, "valid-token").Return(nil)

	resp, err := server.VerifyEmail(context.Background(), req)

	assert.NoError(t, err)
	assert.NotNil(t, resp)

	mockAuthSvc.AssertExpectations(t)
}

func TestAuthServer_VerifyEmail_InvalidToken(t *testing.T) {
	server, mockAuthSvc := setupGRPCHandlerTest(t)

	req := &authv1.VerifyEmailRequest{
		Token: "invalid-token",
	}

	mockAuthSvc.On("VerifyEmail", mock.Anything, "invalid-token").Return(assert.AnError)

	_, err := server.VerifyEmail(context.Background(), req)

	assert.Error(t, err)
	mockAuthSvc.AssertExpectations(t)
}

func TestAuthServer_ResendVerification_Success(t *testing.T) {
	server, mockAuthSvc := setupGRPCHandlerTest(t)

	req := &authv1.ResendVerificationRequest{
		Email: "test@example.com",
	}

	mockAuthSvc.On("ResendVerification", mock.Anything, "test@example.com").Return(nil)

	resp, err := server.ResendVerification(context.Background(), req)

	assert.NoError(t, err)
	assert.NotNil(t, resp)

	mockAuthSvc.AssertExpectations(t)
}

func TestAuthServer_RequestPasswordReset_Success(t *testing.T) {
	server, mockAuthSvc := setupGRPCHandlerTest(t)

	req := &authv1.RequestPasswordResetRequest{
		Email: "test@example.com",
	}

	mockAuthSvc.On("RequestPasswordReset", mock.Anything, "test@example.com").Return(nil)

	resp, err := server.RequestPasswordReset(context.Background(), req)

	assert.NoError(t, err)
	assert.NotNil(t, resp)

	mockAuthSvc.AssertExpectations(t)
}

func TestAuthServer_ResetPassword_Success(t *testing.T) {
	server, mockAuthSvc := setupGRPCHandlerTest(t)

	req := &authv1.ResetPasswordRequest{
		Token:       "reset-token",
		NewPassword: "newpassword123",
	}

	mockAuthSvc.On("ResetPassword", mock.Anything, "reset-token", "newpassword123").Return(nil)

	resp, err := server.ResetPassword(context.Background(), req)

	assert.NoError(t, err)
	assert.NotNil(t, resp)

	mockAuthSvc.AssertExpectations(t)
}

func TestAuthServer_EnableMFA_Success(t *testing.T) {
	server, mockAuthSvc := setupGRPCHandlerTest(t)

	userID := uuid.New()
	req := &authv1.EnableMFARequest{
		UserId: userID.String(),
	}

	mockAuthSvc.On("EnableMFA", mock.Anything, userID).Return(&service.MFASetup{
		Secret:      "secret",
		QRCode:      "qrcode",
		BackupCodes: []string{"code1", "code2"},
	}, nil)

	resp, err := server.EnableMFA(context.Background(), req)

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, "secret", resp.Secret)
	assert.Equal(t, "qrcode", resp.QrCode)
	assert.Len(t, resp.BackupCodes, 2)

	mockAuthSvc.AssertExpectations(t)
}

func TestAuthServer_EnableMFA_InvalidUserID(t *testing.T) {
	server, _ := setupGRPCHandlerTest(t)

	req := &authv1.EnableMFARequest{
		UserId: "invalid-uuid",
	}

	_, err := server.EnableMFA(context.Background(), req)

	assert.Error(t, err)
	st, ok := status.FromError(err)
	assert.True(t, ok)
	assert.Equal(t, codes.InvalidArgument, st.Code())
}

func TestAuthServer_EnableMFA_AlreadyEnabled(t *testing.T) {
	server, mockAuthSvc := setupGRPCHandlerTest(t)

	userID := uuid.New()
	req := &authv1.EnableMFARequest{
		UserId: userID.String(),
	}

	mockAuthSvc.On("EnableMFA", mock.Anything, userID).Return(&service.MFASetup{}, service.ErrMFAAlreadyEnabled)

	_, err := server.EnableMFA(context.Background(), req)

	assert.Error(t, err)
	st, ok := status.FromError(err)
	assert.True(t, ok)
	assert.Equal(t, codes.AlreadyExists, st.Code())

	mockAuthSvc.AssertExpectations(t)
}

func TestAuthServer_VerifyMFA_Success(t *testing.T) {
	server, mockAuthSvc := setupGRPCHandlerTest(t)

	userID := uuid.New()
	req := &authv1.VerifyMFARequest{
		UserId: userID.String(),
		Code:   "123456",
	}

	mockAuthSvc.On("VerifyMFA", mock.Anything, userID, "123456").Return(nil)

	resp, err := server.VerifyMFA(context.Background(), req)

	assert.NoError(t, err)
	assert.NotNil(t, resp)

	mockAuthSvc.AssertExpectations(t)
}

func TestAuthServer_VerifyMFA_InvalidCode(t *testing.T) {
	server, mockAuthSvc := setupGRPCHandlerTest(t)

	userID := uuid.New()
	req := &authv1.VerifyMFARequest{
		UserId: userID.String(),
		Code:   "000000",
	}

	mockAuthSvc.On("VerifyMFA", mock.Anything, userID, "000000").Return(service.ErrInvalidMFACode)

	_, err := server.VerifyMFA(context.Background(), req)

	assert.Error(t, err)
	st, ok := status.FromError(err)
	assert.True(t, ok)
	assert.Equal(t, codes.Unauthenticated, st.Code())

	mockAuthSvc.AssertExpectations(t)
}

func TestAuthServer_DisableMFA_Success(t *testing.T) {
	server, mockAuthSvc := setupGRPCHandlerTest(t)

	userID := uuid.New()
	req := &authv1.DisableMFARequest{
		UserId:   userID.String(),
		Password: "password123",
	}

	mockAuthSvc.On("DisableMFA", mock.Anything, userID, "password123").Return(nil)

	resp, err := server.DisableMFA(context.Background(), req)

	assert.NoError(t, err)
	assert.NotNil(t, resp)

	mockAuthSvc.AssertExpectations(t)
}

func TestAuthServer_DisableMFA_NotEnabled(t *testing.T) {
	server, mockAuthSvc := setupGRPCHandlerTest(t)

	userID := uuid.New()
	req := &authv1.DisableMFARequest{
		UserId:   userID.String(),
		Password: "password123",
	}

	mockAuthSvc.On("DisableMFA", mock.Anything, userID, "password123").Return(service.ErrMFANotEnabled)

	_, err := server.DisableMFA(context.Background(), req)

	assert.Error(t, err)
	st, ok := status.FromError(err)
	assert.True(t, ok)
	assert.Equal(t, codes.NotFound, st.Code())

	mockAuthSvc.AssertExpectations(t)
}

func TestAuthServer_ListSessions_Success(t *testing.T) {
	server, mockAuthSvc := setupGRPCHandlerTest(t)

	userID := uuid.New()
	req := &authv1.ListSessionsRequest{
		UserId: userID.String(),
		Limit:  10,
		Offset: 0,
	}

	mockAuthSvc.On("ListSessions", mock.Anything, userID, 10, 0).Return([]*entity.Session{}, nil)

	resp, err := server.ListSessions(context.Background(), req)

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, int64(0), resp.Total)

	mockAuthSvc.AssertExpectations(t)
}

func TestAuthServer_RevokeSession_Success(t *testing.T) {
	server, mockAuthSvc := setupGRPCHandlerTest(t)

	sessionID := uuid.New().String()
	req := &authv1.RevokeSessionRequest{
		SessionId: sessionID,
	}

	mockAuthSvc.On("RevokeSession", mock.Anything, sessionID).Return(nil)

	resp, err := server.RevokeSession(context.Background(), req)

	assert.NoError(t, err)
	assert.NotNil(t, resp)

	mockAuthSvc.AssertExpectations(t)
}

func TestAuthServer_ValidateToken_Success(t *testing.T) {
	server, mockAuthSvc := setupGRPCHandlerTest(t)

	req := &authv1.ValidateTokenRequest{
		AccessToken: "valid-token",
	}

	claims := &jwt.Claims{
		UserID:      "user-id",
		Email:       "test@example.com",
		Roles:       []string{"user"},
		Permissions: []string{"read"},
	}

	mockAuthSvc.On("ValidateToken", mock.Anything, "valid-token").Return(claims, nil)

	resp, err := server.ValidateToken(context.Background(), req)

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.True(t, resp.Valid)
	assert.Equal(t, "user-id", resp.User.Id)

	mockAuthSvc.AssertExpectations(t)
}

func TestAuthServer_ValidateToken_InvalidToken(t *testing.T) {
	server, mockAuthSvc := setupGRPCHandlerTest(t)

	req := &authv1.ValidateTokenRequest{
		AccessToken: "invalid-token",
	}

	mockAuthSvc.On("ValidateToken", mock.Anything, "invalid-token").Return((*jwt.Claims)(nil), assert.AnError)

	_, err := server.ValidateToken(context.Background(), req)

	assert.Error(t, err)
	mockAuthSvc.AssertExpectations(t)
}

func TestAuthServer_IntrospectToken(t *testing.T) {
	server, _ := setupGRPCHandlerTest(t)

	req := &authv1.IntrospectTokenRequest{
		Token: "some-token",
	}

	resp, err := server.IntrospectToken(context.Background(), req)

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.True(t, resp.Active)
}

func TestAuthServer_HandleError_Mapping(t *testing.T) {
	server, _ := setupGRPCHandlerTest(t)

	testCases := []struct {
		err        error
		expectedCode codes.Code
	}{
		{service.ErrUserAlreadyExists, codes.AlreadyExists},
		{service.ErrInvalidCredentials, codes.Unauthenticated},
		{service.ErrUserNotFound, codes.NotFound},
		{service.ErrAccountDisabled, codes.PermissionDenied},
		{service.ErrMFARequired, codes.Unauthenticated},
		{service.ErrInvalidMFACode, codes.Unauthenticated},
		{service.ErrTokenExpired, codes.Unauthenticated},
		{service.ErrInvalidToken, codes.Unauthenticated},
		{assert.AnError, codes.Internal},
	}

	for _, tc := range testCases {
		err := server.handleError(tc.err)
		st, ok := status.FromError(err)
		assert.True(t, ok, "error should be a status error")
		assert.Equal(t, tc.expectedCode, st.Code(), "error code for %v", tc.err)
	}
}

package service

import (
	"context"
	"encoding/base32"
	"strings"
	"testing"
	"time"

	"github.com/bhukkad/auth/internal/domain/entity"
	"github.com/bhukkad/platform/auth/jwt"
	"github.com/bhukkad/platform/database/gormx"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
)

func setupAuthServiceTest(t *testing.T) (*authService, *MockUserRepository, *MockSessionRepository, *MockMFARepository, *MockTokenService, *MockSessionManager, *MockEmailService) {
	mockUserRepo := new(MockUserRepository)
	mockSessionRepo := new(MockSessionRepository)
	mockMFARepo := new(MockMFARepository)
	mockTokenSvc := new(MockTokenService)
	mockSessionMgr := new(MockSessionManager)
	mockEmailSvc := new(MockEmailService)

	config := &Config{
		AccessTokenTTL:  15 * time.Minute,
		RefreshTokenTTL: 24 * time.Hour,
		SigningKey:      "test-signing-key",
		Issuer:          "test-issuer",
		Audience:        "test-audience",
		BCryptCost:      bcrypt.MinCost,
	}

	svc := NewAuthService(
		mockUserRepo,
		mockSessionRepo,
		mockMFARepo,
		mockTokenSvc,
		mockSessionMgr,
		mockEmailSvc,
		config,
	).(*authService)

	return svc, mockUserRepo, mockSessionRepo, mockMFARepo, mockTokenSvc, mockSessionMgr, mockEmailSvc
}

func createTestUser(t *testing.T, id uuid.UUID, email string) *entity.User {
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.MinCost)
	return &entity.User{
		BaseModel:    gormx.BaseModel{ID: id},
		Email:        email,
		PasswordHash: string(hashedPassword),
		FirstName:    "John",
		LastName:     "Doe",
		IsActive:     true,
		IsVerified:   true,
		MFAEnabled:   false,
		Roles:        entity.StringList{"user"},
		Scopes:       entity.StringList{"read", "write"},
	}
}

func TestAuthService_Register_Success(t *testing.T) {
	svc, mockUserRepo, mockSessionRepo, _, mockTokenSvc, _, mockEmailSvc := setupAuthServiceTest(t)

	req := &RegisterRequest{
		Email:      "newuser@example.com",
		Password:   "password123",
		FirstName:  "Jane",
		LastName:   "Doe",
		Phone:      "+1234567890",
		TenantName: "Test Tenant",
		TenantSlug: "test-tenant",
	}

	userID := uuid.New()
	expectedUser := createTestUser(t, userID, req.Email)
	expectedUser.FirstName = req.FirstName
	expectedUser.LastName = req.LastName
	phonePtr := req.Phone
	expectedUser.Phone = &phonePtr

	mockUserRepo.On("ExistsByEmail", mock.Anything, req.Email, (*uuid.UUID)(nil)).Return(false, nil)
	mockUserRepo.On("Create", mock.Anything, mock.MatchedBy(func(u *entity.User) bool {
		return u.Email == req.Email && u.FirstName == req.FirstName
	})).Return(nil).Run(func(args mock.Arguments) {
		u := args.Get(1).(*entity.User)
		u.ID = userID
	})
	mockUserRepo.On("AssignRole", mock.Anything, userID, "user").Return(nil)
	mockTokenSvc.On("GenerateTokenPair", mock.Anything, mock.AnythingOfType("*jwt.Claims")).Return("access-token", "refresh-token", nil)
	mockSessionRepo.On("Create", mock.Anything, mock.AnythingOfType("*entity.Session")).Return(nil)

	mockEmailSvc.On("SendVerificationEmail", mock.Anything, mock.Anything, mock.Anything).Return(nil)

	resp, err := svc.Register(context.Background(), req)

	assert.NoError(t, err)
	svc.WaitForEmails()
	assert.NotNil(t, resp)
	assert.Equal(t, req.Email, resp.User.Email)
	assert.Equal(t, req.FirstName, resp.User.FirstName)
	assert.Equal(t, "access-token", resp.AccessToken)
	assert.Equal(t, "refresh-token", resp.RefreshToken)
	assert.Equal(t, int64(15*60), resp.ExpiresIn)

	mockUserRepo.AssertExpectations(t)
	mockSessionRepo.AssertExpectations(t)
	mockTokenSvc.AssertExpectations(t)
	mockEmailSvc.AssertExpectations(t)
}

func TestAuthService_Register_UserAlreadyExists(t *testing.T) {
	svc, mockUserRepo, _, _, _, _, _ := setupAuthServiceTest(t)

	req := &RegisterRequest{
		Email:     "existing@example.com",
		Password:  "password123",
		FirstName: "John",
		LastName:  "Doe",
	}

	mockUserRepo.On("ExistsByEmail", mock.Anything, req.Email, (*uuid.UUID)(nil)).Return(true, nil)

	_, err := svc.Register(context.Background(), req)

	assert.Error(t, err)
	assert.Equal(t, ErrUserAlreadyExists, err)
	mockUserRepo.AssertExpectations(t)
}

func TestAuthService_Login_Success(t *testing.T) {
	svc, mockUserRepo, mockSessionRepo, _, mockTokenSvc, _, _ := setupAuthServiceTest(t)

	userID := uuid.New()
	user := createTestUser(t, userID, "test@example.com")

	req := &LoginRequest{
		Email:    "test@example.com",
		Password: "password123",
	}

	mockUserRepo.On("GetByEmail", mock.Anything, req.Email).Return(user, nil)
	mockUserRepo.On("UpdateLastLogin", mock.Anything, userID).Return(nil)
	mockTokenSvc.On("GenerateTokenPair", mock.Anything, mock.AnythingOfType("*jwt.Claims")).Return("access-token", "refresh-token", nil)
	mockSessionRepo.On("Create", mock.Anything, mock.AnythingOfType("*entity.Session")).Return(nil)

	resp, err := svc.Login(context.Background(), req)

	assert.NoError(t, err)
	svc.WaitForEmails()
	assert.NotNil(t, resp)
	assert.Equal(t, req.Email, resp.User.Email)
	assert.Equal(t, "access-token", resp.AccessToken)
	mockUserRepo.AssertExpectations(t)
	mockSessionRepo.AssertExpectations(t)
	mockTokenSvc.AssertExpectations(t)
}

func TestAuthService_Login_InvalidCredentials(t *testing.T) {
	svc, mockUserRepo, _, _, _, _, _ := setupAuthServiceTest(t)

	req := &LoginRequest{
		Email:    "test@example.com",
		Password: "wrongpassword",
	}

	userID := uuid.New()
	user := createTestUser(t, userID, "test@example.com")

	mockUserRepo.On("GetByEmail", mock.Anything, req.Email).Return(user, nil)

	_, err := svc.Login(context.Background(), req)

	assert.Error(t, err)
	assert.Equal(t, ErrInvalidCredentials, err)
	mockUserRepo.AssertExpectations(t)
}

func TestAuthService_Login_UserNotFound(t *testing.T) {
	svc, mockUserRepo, _, _, _, _, _ := setupAuthServiceTest(t)

	req := &LoginRequest{
		Email:    "nonexistent@example.com",
		Password: "password123",
	}

	mockUserRepo.On("GetByEmail", mock.Anything, req.Email).Return(nil, assert.AnError)

	_, err := svc.Login(context.Background(), req)

	assert.Error(t, err)
	assert.Equal(t, ErrInvalidCredentials, err)
	mockUserRepo.AssertExpectations(t)
}

func TestAuthService_Login_AccountDisabled(t *testing.T) {
	svc, mockUserRepo, _, _, _, _, _ := setupAuthServiceTest(t)

	userID := uuid.New()
	user := createTestUser(t, userID, "test@example.com")
	user.IsActive = false

	req := &LoginRequest{
		Email:    "test@example.com",
		Password: "password123",
	}

	mockUserRepo.On("GetByEmail", mock.Anything, req.Email).Return(user, nil)

	_, err := svc.Login(context.Background(), req)

	assert.Error(t, err)
	assert.Equal(t, ErrAccountDisabled, err)
	mockUserRepo.AssertExpectations(t)
}

func TestAuthService_Login_MFARequired(t *testing.T) {
	svc, mockUserRepo, _, _, _, _, _ := setupAuthServiceTest(t)

	userID := uuid.New()
	user := createTestUser(t, userID, "test@example.com")
	user.MFAEnabled = true

	req := &LoginRequest{
		Email:    "test@example.com",
		Password: "password123",
	}

	mockUserRepo.On("GetByEmail", mock.Anything, req.Email).Return(user, nil)

	_, err := svc.Login(context.Background(), req)

	assert.Error(t, err)
	assert.Equal(t, ErrMFARequired, err)
	mockUserRepo.AssertExpectations(t)
}

func TestAuthService_Login_MFAVerified(t *testing.T) {
	svc, mockUserRepo, mockSessionRepo, mockMFARepo, mockTokenSvc, _, _ := setupAuthServiceTest(t)

	userID := uuid.New()
	user := createTestUser(t, userID, "test@example.com")
	user.MFAEnabled = true

	secret := "JBSWY3DPEHPK3PXP"
	clean := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(secret), " ", ""))
	key, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(clean)
	require.NoError(t, err)
	counter := uint64(time.Now().Unix() / 30)
	validCode := totpCode(key, counter)

	mfaDevice := &entity.MFADevice{
		BaseModel: gormx.BaseModel{ID: uuid.New()},
		UserID:    userID,
		Secret:    secret,
	}

	req := &LoginRequest{
		Email:    "test@example.com",
		Password: "password123",
		MFACode:  validCode,
	}

	mockUserRepo.On("GetByEmail", mock.Anything, req.Email).Return(user, nil)
	mockUserRepo.On("UpdateLastLogin", mock.Anything, userID).Return(nil)
	mockMFARepo.On("GetByUserID", mock.Anything, userID).Return([]*entity.MFADevice{mfaDevice}, nil)
	mockTokenSvc.On("GenerateTokenPair", mock.Anything, mock.AnythingOfType("*jwt.Claims")).Return("access-token", "refresh-token", nil)
	mockSessionRepo.On("Create", mock.Anything, mock.AnythingOfType("*entity.Session")).Return(nil)

	resp, err := svc.Login(context.Background(), req)

	assert.NoError(t, err)
	svc.WaitForEmails()
	assert.NotNil(t, resp)
	mockUserRepo.AssertExpectations(t)
	mockMFARepo.AssertExpectations(t)
}

func TestAuthService_RefreshToken_Success(t *testing.T) {
	svc, _, mockSessionRepo, _, mockTokenSvc, _, _ := setupAuthServiceTest(t)

	userID := uuid.New()
	tenantID := uuid.New()
	session := &entity.Session{
		BaseModel:    gormx.BaseModel{ID: uuid.New()},
		UserID:       userID,
		TenantID:     &tenantID,
		AccessToken:  "old-access-token",
		RefreshToken: "valid-refresh-token",
		ExpiresAt:    time.Now().Add(1 * time.Hour),
		RevokedAt:    nil,
	}

	mockSessionRepo.On("GetByRefreshToken", mock.Anything, "valid-refresh-token").Return(session, nil)
	mockTokenSvc.On("GenerateTokenPair", mock.Anything, mock.AnythingOfType("*jwt.Claims")).Return("new-access-token", "new-refresh-token", nil)
	mockSessionRepo.On("Update", mock.Anything, mock.AnythingOfType("*entity.Session")).Return(nil)

	resp, err := svc.RefreshToken(context.Background(), "valid-refresh-token")

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, "new-access-token", resp.AccessToken)
	assert.Equal(t, "new-refresh-token", resp.RefreshToken)
	mockSessionRepo.AssertExpectations(t)
	mockTokenSvc.AssertExpectations(t)
}

func TestAuthService_RefreshToken_InvalidToken(t *testing.T) {
	svc, _, mockSessionRepo, _, _, _, _ := setupAuthServiceTest(t)

	mockSessionRepo.On("GetByRefreshToken", mock.Anything, "invalid-token").Return(nil, assert.AnError)

	_, err := svc.RefreshToken(context.Background(), "invalid-token")

	assert.Error(t, err)
	assert.Equal(t, ErrInvalidToken, err)
	mockSessionRepo.AssertExpectations(t)
}

func TestAuthService_RefreshToken_RevokedSession(t *testing.T) {
	svc, _, mockSessionRepo, _, _, _, _ := setupAuthServiceTest(t)

	revokedAt := time.Now()
	session := &entity.Session{
		BaseModel:    gormx.BaseModel{ID: uuid.New()},
		UserID:       uuid.New(),
		RefreshToken: "revoked-refresh-token",
		ExpiresAt:    time.Now().Add(1 * time.Hour),
		RevokedAt:    &revokedAt,
	}

	mockSessionRepo.On("GetByRefreshToken", mock.Anything, "revoked-refresh-token").Return(session, nil)

	_, err := svc.RefreshToken(context.Background(), "revoked-refresh-token")

	assert.Error(t, err)
	assert.Equal(t, ErrInvalidToken, err)
	mockSessionRepo.AssertExpectations(t)
}

func TestAuthService_RefreshToken_ExpiredToken(t *testing.T) {
	svc, _, mockSessionRepo, _, _, _, _ := setupAuthServiceTest(t)

	session := &entity.Session{
		BaseModel:    gormx.BaseModel{ID: uuid.New()},
		UserID:       uuid.New(),
		RefreshToken: "expired-refresh-token",
		ExpiresAt:    time.Now().Add(-1 * time.Hour),
		RevokedAt:    nil,
	}

	mockSessionRepo.On("GetByRefreshToken", mock.Anything, "expired-refresh-token").Return(session, nil)

	_, err := svc.RefreshToken(context.Background(), "expired-refresh-token")

	assert.Error(t, err)
	assert.Equal(t, ErrTokenExpired, err)
	mockSessionRepo.AssertExpectations(t)
}

func TestAuthService_Logout_Success(t *testing.T) {
	svc, _, mockSessionRepo, _, _, _, _ := setupAuthServiceTest(t)

	mockSessionRepo.On("Revoke", mock.Anything, "Bearer access-token").Return(nil)

	err := svc.Logout(context.Background(), "Bearer access-token")

	assert.NoError(t, err)
	mockSessionRepo.AssertExpectations(t)
}

func TestAuthService_RevokeAllSessions_Success(t *testing.T) {
	svc, _, mockSessionRepo, _, _, _, _ := setupAuthServiceTest(t)

	userID := uuid.New().String()
	mockSessionRepo.On("RevokeAllUserSessions", mock.Anything, mock.AnythingOfType("uuid.UUID")).Return(nil)

	err := svc.RevokeAllSessions(context.Background(), userID)

	assert.NoError(t, err)
	mockSessionRepo.AssertExpectations(t)
}

func TestAuthService_VerifyEmail_Success(t *testing.T) {
	svc, mockUserRepo, _, _, _, _, _ := setupAuthServiceTest(t)

	userID := uuid.New()
	user := createTestUser(t, userID, "test@example.com")
	user.IsVerified = false
	verificationToken := "verify-token-123"
	user.VerificationToken = &verificationToken

	mockUserRepo.On("GetByVerificationToken", mock.Anything, verificationToken).Return(user, nil)
	mockUserRepo.On("Update", mock.Anything, mock.MatchedBy(func(u *entity.User) bool {
		return u.IsVerified && u.VerificationToken == nil && u.VerifiedAt != nil
	})).Return(nil)

	err := svc.VerifyEmail(context.Background(), verificationToken)

	assert.NoError(t, err)
	mockUserRepo.AssertExpectations(t)
}

func TestAuthService_VerifyEmail_InvalidToken(t *testing.T) {
	svc, mockUserRepo, _, _, _, _, _ := setupAuthServiceTest(t)

	mockUserRepo.On("GetByVerificationToken", mock.Anything, "invalid-token").Return(nil, assert.AnError)

	err := svc.VerifyEmail(context.Background(), "invalid-token")

	assert.Error(t, err)
	mockUserRepo.AssertExpectations(t)
}

func TestAuthService_ResendVerification_Success(t *testing.T) {
	svc, mockUserRepo, _, _, _, _, mockEmailSvc := setupAuthServiceTest(t)

	userID := uuid.New()
	user := createTestUser(t, userID, "test@example.com")
	user.IsVerified = false

	mockUserRepo.On("GetByEmail", mock.Anything, "test@example.com").Return(user, nil)
	mockEmailSvc.On("SendVerificationEmail", mock.Anything, mock.Anything, mock.Anything).Return(nil)

	err := svc.ResendVerification(context.Background(), "test@example.com")

	assert.NoError(t, err)
	svc.WaitForEmails()
	mockUserRepo.AssertExpectations(t)
	mockEmailSvc.AssertExpectations(t)
}

func TestAuthService_RequestPasswordReset_Success(t *testing.T) {
	svc, mockUserRepo, _, _, _, _, mockEmailSvc := setupAuthServiceTest(t)

	userID := uuid.New()
	user := createTestUser(t, userID, "test@example.com")

	mockUserRepo.On("GetByEmail", mock.Anything, "test@example.com").Return(user, nil)
	mockUserRepo.On("Update", mock.Anything, mock.MatchedBy(func(u *entity.User) bool {
		return u.PasswordResetToken != nil && u.PasswordResetExpAt != nil
	})).Return(nil)
	mockEmailSvc.On("SendPasswordResetEmail", mock.Anything, mock.Anything, mock.Anything).Return(nil)

	err := svc.RequestPasswordReset(context.Background(), "test@example.com")

	assert.NoError(t, err)
	svc.WaitForEmails()
	mockUserRepo.AssertExpectations(t)
	mockEmailSvc.AssertExpectations(t)
}

func TestAuthService_ResetPassword_Success(t *testing.T) {
	svc, mockUserRepo, mockSessionRepo, _, _, _, _ := setupAuthServiceTest(t)

	userID := uuid.New()
	user := createTestUser(t, userID, "test@example.com")
	resetToken := "reset-token-123"
	expiresAt := time.Now().Add(1 * time.Hour)
	user.PasswordResetToken = &resetToken
	user.PasswordResetExpAt = &expiresAt

	mockUserRepo.On("GetByPasswordResetToken", mock.Anything, resetToken).Return(user, nil)
	mockUserRepo.On("Update", mock.Anything, mock.MatchedBy(func(u *entity.User) bool {
		return u.ID == userID && u.PasswordResetToken == nil && u.PasswordResetExpAt == nil
	})).Return(nil)
	mockSessionRepo.On("RevokeAllUserSessions", mock.Anything, userID).Return(nil)

	err := svc.ResetPassword(context.Background(), resetToken, "newpassword123")

	assert.NoError(t, err)
	mockUserRepo.AssertExpectations(t)
	mockSessionRepo.AssertExpectations(t)
}

func TestAuthService_ResetPassword_ExpiredToken(t *testing.T) {
	svc, mockUserRepo, _, _, _, _, _ := setupAuthServiceTest(t)

	userID := uuid.New()
	user := createTestUser(t, userID, "test@example.com")
	resetToken := "expired-reset-token"
	expiresAt := time.Now().Add(-1 * time.Hour)
	user.PasswordResetToken = &resetToken
	user.PasswordResetExpAt = &expiresAt

	mockUserRepo.On("GetByPasswordResetToken", mock.Anything, resetToken).Return(user, nil)

	err := svc.ResetPassword(context.Background(), resetToken, "newpassword123")

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "expired")
	mockUserRepo.AssertExpectations(t)
}

func TestAuthService_ChangePassword_Success(t *testing.T) {
	svc, mockUserRepo, _, _, _, _, _ := setupAuthServiceTest(t)

	userID := uuid.New()
	user := createTestUser(t, userID, "test@example.com")

	mockUserRepo.On("GetByID", mock.Anything, userID).Return(user, nil)
	mockUserRepo.On("Update", mock.Anything, mock.MatchedBy(func(u *entity.User) bool {
		return u.ID == userID
	})).Return(nil)

	err := svc.ChangePassword(context.Background(), userID, "password123", "newpassword123")

	assert.NoError(t, err)
	mockUserRepo.AssertExpectations(t)
}

func TestAuthService_ChangePassword_WrongOldPassword(t *testing.T) {
	svc, mockUserRepo, _, _, _, _, _ := setupAuthServiceTest(t)

	userID := uuid.New()
	user := createTestUser(t, userID, "test@example.com")

	mockUserRepo.On("GetByID", mock.Anything, userID).Return(user, nil)

	err := svc.ChangePassword(context.Background(), userID, "wrongpassword", "newpassword123")

	assert.Error(t, err)
	assert.Equal(t, ErrInvalidCredentials, err)
	mockUserRepo.AssertExpectations(t)
}

func TestAuthService_EnableMFA_Success(t *testing.T) {
	svc, mockUserRepo, _, mockMFARepo, _, _, _ := setupAuthServiceTest(t)

	userID := uuid.New()
	user := createTestUser(t, userID, "test@example.com")
	user.MFAEnabled = false

	mockUserRepo.On("GetByID", mock.Anything, userID).Return(user, nil)
	mockMFARepo.On("Create", mock.Anything, mock.AnythingOfType("*entity.MFADevice")).Return(nil)
	mockUserRepo.On("Update", mock.Anything, mock.MatchedBy(func(u *entity.User) bool {
		return u.MFAEnabled && u.MFASecret != nil
	})).Return(nil)

	setup, err := svc.EnableMFA(context.Background(), userID)

	assert.NoError(t, err)
	assert.NotNil(t, setup)
	assert.NotEmpty(t, setup.Secret)
	assert.NotEmpty(t, setup.QRCode)
	assert.Len(t, setup.BackupCodes, 10)
	mockUserRepo.AssertExpectations(t)
	mockMFARepo.AssertExpectations(t)
}

func TestAuthService_EnableMFA_AlreadyEnabled(t *testing.T) {
	svc, mockUserRepo, _, _, _, _, _ := setupAuthServiceTest(t)

	userID := uuid.New()
	user := createTestUser(t, userID, "test@example.com")
	user.MFAEnabled = true

	mockUserRepo.On("GetByID", mock.Anything, userID).Return(user, nil)

	_, err := svc.EnableMFA(context.Background(), userID)

	assert.Error(t, err)
	assert.Equal(t, ErrMFAAlreadyEnabled, err)
	mockUserRepo.AssertExpectations(t)
}

func TestAuthService_VerifyMFA_Success(t *testing.T) {
	svc, _, _, mockMFARepo, _, _, _ := setupAuthServiceTest(t)

	userID := uuid.New()
	secret := "JBSWY3DPEHPK3PXP"
	clean := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(secret), " ", ""))
	key, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(clean)
	require.NoError(t, err)
	counter := uint64(time.Now().Unix() / 30)
	validCode := totpCode(key, counter)

	mfaDevice := &entity.MFADevice{
		BaseModel: gormx.BaseModel{ID: uuid.New()},
		UserID:    userID,
		Secret:    secret,
	}

	mockMFARepo.On("GetByUserID", mock.Anything, userID).Return([]*entity.MFADevice{mfaDevice}, nil)
	mockMFARepo.On("Update", mock.Anything, mock.MatchedBy(func(d *entity.MFADevice) bool {
		return d.LastUsedAt != nil
	})).Return(nil)

	err = svc.VerifyMFA(context.Background(), userID, validCode)

	assert.NoError(t, err)
	mockMFARepo.AssertExpectations(t)
}

func TestAuthService_VerifyMFA_InvalidCode(t *testing.T) {
	svc, _, _, mockMFARepo, _, _, _ := setupAuthServiceTest(t)

	userID := uuid.New()
	mfaDevice := &entity.MFADevice{
		BaseModel: gormx.BaseModel{ID: uuid.New()},
		UserID:    userID,
		Secret:    "JBSWY3DPEHPK3PXP",
	}

	mockMFARepo.On("GetByUserID", mock.Anything, userID).Return([]*entity.MFADevice{mfaDevice}, nil)

	err := svc.VerifyMFA(context.Background(), userID, "000000")

	assert.Error(t, err)
	assert.Equal(t, ErrInvalidMFACode, err)
	mockMFARepo.AssertExpectations(t)
}

func TestAuthService_DisableMFA_Success(t *testing.T) {
	svc, mockUserRepo, _, mockMFARepo, _, _, _ := setupAuthServiceTest(t)

	userID := uuid.New()
	user := createTestUser(t, userID, "test@example.com")
	user.MFAEnabled = true
	secret := "JBSWY3DPEHPK3PXP"
	user.MFASecret = &secret

	mockUserRepo.On("GetByID", mock.Anything, userID).Return(user, nil)
	mockMFARepo.On("DeleteByUserID", mock.Anything, userID).Return(nil)
	mockUserRepo.On("Update", mock.Anything, mock.MatchedBy(func(u *entity.User) bool {
		return !u.MFAEnabled && u.MFASecret == nil
	})).Return(nil)

	err := svc.DisableMFA(context.Background(), userID, "password123")

	assert.NoError(t, err)
	mockUserRepo.AssertExpectations(t)
	mockMFARepo.AssertExpectations(t)
}

func TestAuthService_DisableMFA_NotEnabled(t *testing.T) {
	svc, mockUserRepo, _, _, _, _, _ := setupAuthServiceTest(t)

	userID := uuid.New()
	user := createTestUser(t, userID, "test@example.com")
	user.MFAEnabled = false

	mockUserRepo.On("GetByID", mock.Anything, userID).Return(user, nil)

	err := svc.DisableMFA(context.Background(), userID, "password123")

	assert.Error(t, err)
	assert.Equal(t, ErrMFANotEnabled, err)
	mockUserRepo.AssertExpectations(t)
}

func TestAuthService_DisableMFA_WrongPassword(t *testing.T) {
	svc, mockUserRepo, _, _, _, _, _ := setupAuthServiceTest(t)

	userID := uuid.New()
	user := createTestUser(t, userID, "test@example.com")
	user.MFAEnabled = true

	mockUserRepo.On("GetByID", mock.Anything, userID).Return(user, nil)

	err := svc.DisableMFA(context.Background(), userID, "wrongpassword")

	assert.Error(t, err)
	assert.Equal(t, ErrInvalidCredentials, err)
	mockUserRepo.AssertExpectations(t)
}

func TestAuthService_ListSessions_Success(t *testing.T) {
	svc, _, mockSessionRepo, _, _, _, _ := setupAuthServiceTest(t)

	userID := uuid.New()
	sessions := []*entity.Session{
		{BaseModel: gormx.BaseModel{ID: uuid.New()}, UserID: userID, ExpiresAt: time.Now().Add(24 * time.Hour)},
		{BaseModel: gormx.BaseModel{ID: uuid.New()}, UserID: userID, ExpiresAt: time.Now().Add(12 * time.Hour)},
	}

	mockSessionRepo.On("ListByUserID", mock.Anything, userID, 20, 0).Return(sessions, nil)

	result, err := svc.ListSessions(context.Background(), userID, 20, 0)

	assert.NoError(t, err)
	assert.Len(t, result, 2)
	mockSessionRepo.AssertExpectations(t)
}

func TestAuthService_RevokeSession_Success(t *testing.T) {
	svc, _, mockSessionRepo, _, _, _, _ := setupAuthServiceTest(t)

	sessionID := uuid.New().String()
	mockSessionRepo.On("Revoke", mock.Anything, sessionID).Return(nil)

	err := svc.RevokeSession(context.Background(), sessionID)

	assert.NoError(t, err)
	mockSessionRepo.AssertExpectations(t)
}

func TestAuthService_ValidateToken_Success(t *testing.T) {
	svc, _, _, _, mockTokenSvc, _, _ := setupAuthServiceTest(t)

	claims := &jwt.Claims{
		UserID: "user-id",
		Email:  "test@example.com",
	}

	mockTokenSvc.On("ValidateAccessToken", mock.Anything, "valid-token").Return(claims, nil)

	result, err := svc.ValidateToken(context.Background(), "valid-token")

	assert.NoError(t, err)
	assert.Equal(t, claims.UserID, result.UserID)
	assert.Equal(t, claims.Email, result.Email)
	mockTokenSvc.AssertExpectations(t)
}

func TestAuthService_IntrospectToken_Success(t *testing.T) {
	svc, _, _, _, mockTokenSvc, _, _ := setupAuthServiceTest(t)

	claims := &jwt.Claims{
		UserID: "user-id",
		Email:  "test@example.com",
	}

	mockTokenSvc.On("ValidateAccessToken", mock.Anything, "valid-token").Return(claims, nil)

	result, err := svc.IntrospectToken(context.Background(), "valid-token")

	assert.NoError(t, err)
	assert.Equal(t, claims.UserID, result.UserID)
	mockTokenSvc.AssertExpectations(t)
}

func TestAuthService_GenerateMFASecret(t *testing.T) {
	secret1 := generateMFASecret()
	secret2 := generateMFASecret()

	assert.NotEmpty(t, secret1)
	assert.NotEmpty(t, secret2)
	assert.NotEqual(t, secret1, secret2)
	assert.Equal(t, 32, len(secret1))
}

func TestAuthService_GenerateResetToken(t *testing.T) {
	token1 := generateResetToken()
	token2 := generateResetToken()

	assert.NotEmpty(t, token1)
	assert.NotEmpty(t, token2)
	assert.NotEqual(t, token1, token2)
}

func TestAuthService_GenerateQRCode(t *testing.T) {
	email := "test@example.com"
	secret := "JBSWY3DPEHPK3PXP"
	qrCode := generateQRCode(email, secret)

	assert.Contains(t, qrCode, "otpauth://totp/")
	assert.Contains(t, qrCode, email)
	assert.Contains(t, qrCode, secret)
	assert.Contains(t, qrCode, "issuer=Bhukkad")
}

func TestAuthService_GenerateBackupCodes(t *testing.T) {
	codes := generateBackupCodes()

	assert.Len(t, codes, 10)
	for _, code := range codes {
		assert.Len(t, code, 6)
	}
}

func TestAuthService_VerifyTOTP(t *testing.T) {
	secret := "JBSWY3DPEHPK3PXP"

	// Decode the base32 secret to get the raw key for totpCode
	clean := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(secret), " ", ""))
	key, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(clean)
	require.NoError(t, err)

	// Generate a valid TOTP code for current time
	counter := uint64(time.Now().Unix() / 30)
	validCode := totpCode(key, counter)

	assert.True(t, verifyTOTP(secret, validCode))
	assert.True(t, verifyTOTP(secret, validCode+" ")) // with whitespace
	assert.False(t, verifyTOTP(secret, "000000"))
	assert.False(t, verifyTOTP(secret, "12345"))   // wrong length
	assert.False(t, verifyTOTP("invalid", "123456"))
}

func TestAuthService_TOTPCode(t *testing.T) {
	key := []byte("testkey")
	counter := uint64(123456789)
	code := totpCode(key, counter)

	assert.Len(t, code, 6)
}

func TestAuthService_PtrTime(t *testing.T) {
	t1 := time.Now()
	ptr := ptrTime(t1)

	assert.Equal(t, t1, *ptr)
}

func TestAuthService_RegisterPhone_Success(t *testing.T) {
	svc, mockUserRepo, _, _, _, _, _ := setupAuthServiceTest(t)

	req := &RegisterPhoneRequest{
		PhoneNumber: "+1234567890",
	}

	mockUserRepo.On("ExistsByPhone", mock.Anything, req.PhoneNumber).Return(false, nil)

	resp, err := svc.RegisterPhone(context.Background(), req)

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, req.PhoneNumber, resp.PhoneNumber)
	mockUserRepo.AssertExpectations(t)
}

func TestAuthService_RegisterPhone_AlreadyExists(t *testing.T) {
	svc, mockUserRepo, _, _, _, _, _ := setupAuthServiceTest(t)

	req := &RegisterPhoneRequest{
		PhoneNumber: "+1234567890",
	}

	mockUserRepo.On("ExistsByPhone", mock.Anything, req.PhoneNumber).Return(true, nil)

	_, err := svc.RegisterPhone(context.Background(), req)

	assert.Error(t, err)
	assert.Equal(t, ErrUserAlreadyExists, err)
	mockUserRepo.AssertExpectations(t)
}

func TestAuthService_ResendPhoneOtp(t *testing.T) {
	svc, _, _, _, _, _, _ := setupAuthServiceTest(t)

	err := svc.ResendPhoneOtp(context.Background(), "+1234567890", "sms")

	assert.NoError(t, err)
}

func TestAuthService_VerifyPhone_NotImplemented(t *testing.T) {
	svc, _, _, _, _, _, _ := setupAuthServiceTest(t)

	req := &VerifyPhoneRequest{
		PhoneNumber: "+1234567890",
		Code:        "123456",
	}

	_, err := svc.VerifyPhone(context.Background(), req)

	assert.Error(t, err)
	assert.Equal(t, ErrInvalidCredentials, err)
}

func TestAuthService_SendPhoneLoginOtp_NewUser(t *testing.T) {
	svc, mockUserRepo, _, _, _, _, _ := setupAuthServiceTest(t)

	req := &SendPhoneLoginOtpRequest{
		PhoneNumber: "+1234567890",
		Channel:     "sms",
	}

	mockUserRepo.On("GetByPhone", mock.Anything, req.PhoneNumber).Return(nil, assert.AnError)

	resp, err := svc.SendPhoneLoginOtp(context.Background(), req)

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.True(t, resp.IsNewUser)
	mockUserRepo.AssertExpectations(t)
}

func TestAuthService_SendPhoneLoginOtp_ExistingUser(t *testing.T) {
	svc, mockUserRepo, _, _, _, _, _ := setupAuthServiceTest(t)

	userID := uuid.New()
	user := createTestUser(t, userID, "test@example.com")
	phone := "+1234567890"
	user.Phone = &phone

	req := &SendPhoneLoginOtpRequest{
		PhoneNumber: "+1234567890",
		Channel:     "sms",
	}

	mockUserRepo.On("GetByPhone", mock.Anything, req.PhoneNumber).Return(user, nil)

	resp, err := svc.SendPhoneLoginOtp(context.Background(), req)

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.False(t, resp.IsNewUser)
	mockUserRepo.AssertExpectations(t)
}

func TestAuthService_VerifyPhoneLogin_NotImplemented(t *testing.T) {
	svc, _, _, _, _, _, _ := setupAuthServiceTest(t)

	req := &VerifyPhoneLoginRequest{
		PhoneNumber: "+1234567890",
		Code:        "123456",
	}

	_, err := svc.VerifyPhoneLogin(context.Background(), req)

	assert.Error(t, err)
	assert.Equal(t, ErrInvalidCredentials, err)
}

func TestAuthService_CompleteProfile_Success(t *testing.T) {
	svc, mockUserRepo, _, _, _, _, _ := setupAuthServiceTest(t)

	userID := uuid.New()
	user := createTestUser(t, userID, "old@example.com")
	user.FirstName = "Old"
	user.LastName = "Name"

	mockUserRepo.On("GetByID", mock.Anything, userID).Return(user, nil)
	mockUserRepo.On("Update", mock.Anything, mock.MatchedBy(func(u *entity.User) bool {
		return u.Email == "new@example.com" && u.FirstName == "New" && u.LastName == "Name"
	})).Return(nil)

	req := &CompleteProfileRequest{
		Email:    "new@example.com",
		FullName: "New Name",
	}

	err := svc.CompleteProfile(context.Background(), userID, req)

	assert.NoError(t, err)
	mockUserRepo.AssertExpectations(t)
}

func TestAuthService_GetEncryptionKey(t *testing.T) {
	svc, _, _, _, _, _, _ := setupAuthServiceTest(t)

	resp, err := svc.GetEncryptionKey(context.Background())

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Contains(t, resp.PublicKey, "BEGIN PUBLIC KEY")
	assert.Greater(t, resp.ExpiresAt, time.Now().Unix())
}

func TestAuthService_GenerateAuthResponse(t *testing.T) {
	svc, _, mockSessionRepo, _, mockTokenSvc, _, _ := setupAuthServiceTest(t)

	userID := uuid.New()
	user := createTestUser(t, userID, "test@example.com")

	mockTokenSvc.On("GenerateTokenPair", mock.Anything, mock.AnythingOfType("*jwt.Claims")).Return("access-token", "refresh-token", nil)
	mockSessionRepo.On("Create", mock.Anything, mock.AnythingOfType("*entity.Session")).Return(nil)

	resp, err := svc.generateAuthResponse(context.Background(), user, nil)

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, "access-token", resp.AccessToken)
	assert.Equal(t, "refresh-token", resp.RefreshToken)
	assert.Equal(t, user.Email, resp.User.Email)
	mockTokenSvc.AssertExpectations(t)
	mockSessionRepo.AssertExpectations(t)
}

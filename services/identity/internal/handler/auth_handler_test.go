package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/bhukkad/identity/internal/model"
	"github.com/bhukkad/identity/internal/service"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Manual mock implementations for testing

type mockIdentityService struct {
	registerFunc      func(ctx context.Context, req *service.RegisterRequest) (*service.RegisterResponse, error)
	loginFunc         func(ctx context.Context, email, password string) (*service.RegisterResponse, error)
	generateAccessTokenFunc      func(ctx context.Context, userID, email string, roles []string) (string, error)
	generateAccessTokenWithBindingFunc func(ctx context.Context, userID, email string, roles []string, bindingHash string) (string, error)
	generateRefreshTokenFunc     func() (string, error)
	forgotPasswordFunc    func(ctx context.Context, email string) error
	resetPasswordFunc     func(ctx context.Context, token, newPassword string) error
	verifyEmailFunc       func(ctx context.Context, token string) error
	verifyTOTPFunc        func(ctx context.Context, userID, code string) error
	changePasswordFunc    func(ctx context.Context, userID, currentPassword, newPassword string) error
	enrollTOTPFunc        func(ctx context.Context, userID, email string) (*service.TotpEnrollmentResponse, error)
	confirmTOTPFunc       func(ctx context.Context, userID, code string) error
}

func (m *mockIdentityService) Register(ctx context.Context, req *service.RegisterRequest) (*service.RegisterResponse, error) {
	if m.registerFunc != nil {
		return m.registerFunc(ctx, req)
	}
	return nil, nil
}

func (m *mockIdentityService) Login(ctx context.Context, email, password string) (*service.RegisterResponse, error) {
	if m.loginFunc != nil {
		return m.loginFunc(ctx, email, password)
	}
	return nil, nil
}

func (m *mockIdentityService) GenerateAccessToken(ctx context.Context, userID, email string, roles []string) (string, error) {
	if m.generateAccessTokenFunc != nil {
		return m.generateAccessTokenFunc(ctx, userID, email, roles)
	}
	return "", nil
}

func (m *mockIdentityService) GenerateAccessTokenWithBinding(ctx context.Context, userID, email string, roles []string, bindingHash string) (string, error) {
	if m.generateAccessTokenWithBindingFunc != nil {
		return m.generateAccessTokenWithBindingFunc(ctx, userID, email, roles, bindingHash)
	}
	return "", nil
}

func (m *mockIdentityService) GenerateRefreshToken() (string, error) {
	if m.generateRefreshTokenFunc != nil {
		return m.generateRefreshTokenFunc()
	}
	return "", nil
}

func (m *mockIdentityService) ForgotPassword(ctx context.Context, email string) error {
	if m.forgotPasswordFunc != nil {
		return m.forgotPasswordFunc(ctx, email)
	}
	return nil
}

func (m *mockIdentityService) ResetPassword(ctx context.Context, token, newPassword string) error {
	if m.resetPasswordFunc != nil {
		return m.resetPasswordFunc(ctx, token, newPassword)
	}
	return nil
}

func (m *mockIdentityService) VerifyEmail(ctx context.Context, token string) error {
	if m.verifyEmailFunc != nil {
		return m.verifyEmailFunc(ctx, token)
	}
	return nil
}

func (m *mockIdentityService) VerifyTOTP(ctx context.Context, userID, code string) error {
	if m.verifyTOTPFunc != nil {
		return m.verifyTOTPFunc(ctx, userID, code)
	}
	return nil
}

func (m *mockIdentityService) ChangePassword(ctx context.Context, userID, currentPassword, newPassword string) error {
	if m.changePasswordFunc != nil {
		return m.changePasswordFunc(ctx, userID, currentPassword, newPassword)
	}
	return nil
}

func (m *mockIdentityService) EnrollTOTP(ctx context.Context, userID, email string) (*service.TotpEnrollmentResponse, error) {
	if m.enrollTOTPFunc != nil {
		return m.enrollTOTPFunc(ctx, userID, email)
	}
	return nil, nil
}

func (m *mockIdentityService) ConfirmTOTP(ctx context.Context, userID, code string) error {
	if m.confirmTOTPFunc != nil {
		return m.confirmTOTPFunc(ctx, userID, code)
	}
	return nil
}

func (m *mockIdentityService) SetJWTService(jwtService *service.JWTService)   {}
func (m *mockIdentityService) SetTotpService(totpService *service.TotpService) {}

type mockUserService struct {
	listUsersFunc              func(ctx context.Context, offset, limit int) ([]*model.User, int, error)
	getUserByIDFunc            func(ctx context.Context, id string) (*model.User, error)
	verifyUserFunc             func(ctx context.Context, id string) error
	activateUserFunc           func(ctx context.Context, id string) error
	deactivateUserFunc         func(ctx context.Context, id string) error
	eraseUserFunc              func(ctx context.Context, id string) error
	createAddressFunc          func(ctx context.Context, userID uuid.UUID, req *model.CreateAddressRequest) (*model.Address, error)
	getAddressesFunc           func(ctx context.Context, userID uuid.UUID) ([]*model.Address, error)
	getAddressByIDFunc         func(ctx context.Context, userID, addressID uuid.UUID) (*model.Address, error)
	updateAddressFunc          func(ctx context.Context, userID, addressID uuid.UUID, req *model.UpdateAddressRequest) (*model.Address, error)
	deleteAddressFunc          func(ctx context.Context, userID, addressID uuid.UUID) error
	setDefaultAddressFunc      func(ctx context.Context, userID, addressID uuid.UUID) error
	addFavoriteFunc            func(ctx context.Context, userID, restaurantID uuid.UUID) error
	removeFavoriteFunc         func(ctx context.Context, userID, restaurantID uuid.UUID) error
	getFavoritesFunc           func(ctx context.Context, userID uuid.UUID) ([]*model.Favorite, error)
	isFavoriteFunc             func(ctx context.Context, userID, restaurantID uuid.UUID) (bool, error)
	createDeviceTokenFunc      func(ctx context.Context, userID uuid.UUID, token, platform string) (*model.DeviceToken, error)
	getDeviceTokensFunc        func(ctx context.Context, userID uuid.UUID) ([]*model.DeviceToken, error)
	deactivateDeviceTokenFunc  func(ctx context.Context, userID uuid.UUID, token string) error
	deleteDeviceTokenFunc      func(ctx context.Context, userID uuid.UUID, token string) error
	getNotificationPreferencesFunc func(ctx context.Context, userID uuid.UUID) (*model.NotificationPreferences, error)
	updateNotificationPreferencesFunc func(ctx context.Context, userID uuid.UUID, prefs *model.NotificationPreferences) error
	getUserDataForExportFunc   func(ctx context.Context, userID uuid.UUID) (map[string]interface{}, error)
	eraseUserDataFunc          func(ctx context.Context, userID uuid.UUID) error
	updateUserProfileFunc      func(ctx context.Context, userID uuid.UUID, firstName, lastName, phone string) error
	getUserBigIntIDFunc        func(ctx context.Context, userID uuid.UUID) (int64, error)
}

func (m *mockUserService) ListUsers(ctx context.Context, offset, limit int) ([]*model.User, int, error) {
	if m.listUsersFunc != nil {
		return m.listUsersFunc(ctx, offset, limit)
	}
	return nil, 0, nil
}

func (m *mockUserService) GetUserByID(ctx context.Context, id string) (*model.User, error) {
	if m.getUserByIDFunc != nil {
		return m.getUserByIDFunc(ctx, id)
	}
	return nil, nil
}

func (m *mockUserService) VerifyUser(ctx context.Context, id string) error {
	if m.verifyUserFunc != nil {
		return m.verifyUserFunc(ctx, id)
	}
	return nil
}

func (m *mockUserService) ActivateUser(ctx context.Context, id string) error {
	if m.activateUserFunc != nil {
		return m.activateUserFunc(ctx, id)
	}
	return nil
}

func (m *mockUserService) DeactivateUser(ctx context.Context, id string) error {
	if m.deactivateUserFunc != nil {
		return m.deactivateUserFunc(ctx, id)
	}
	return nil
}

func (m *mockUserService) EraseUser(ctx context.Context, id string) error {
	if m.eraseUserFunc != nil {
		return m.eraseUserFunc(ctx, id)
	}
	return nil
}

func (m *mockUserService) CreateAddress(ctx context.Context, userID uuid.UUID, req *model.CreateAddressRequest) (*model.Address, error) {
	if m.createAddressFunc != nil {
		return m.createAddressFunc(ctx, userID, req)
	}
	return nil, nil
}

func (m *mockUserService) GetAddresses(ctx context.Context, userID uuid.UUID) ([]*model.Address, error) {
	if m.getAddressesFunc != nil {
		return m.getAddressesFunc(ctx, userID)
	}
	return nil, nil
}

func (m *mockUserService) GetAddressByID(ctx context.Context, userID, addressID uuid.UUID) (*model.Address, error) {
	if m.getAddressByIDFunc != nil {
		return m.getAddressByIDFunc(ctx, userID, addressID)
	}
	return nil, nil
}

func (m *mockUserService) UpdateAddress(ctx context.Context, userID, addressID uuid.UUID, req *model.UpdateAddressRequest) (*model.Address, error) {
	if m.updateAddressFunc != nil {
		return m.updateAddressFunc(ctx, userID, addressID, req)
	}
	return nil, nil
}

func (m *mockUserService) DeleteAddress(ctx context.Context, userID, addressID uuid.UUID) error {
	if m.deleteAddressFunc != nil {
		return m.deleteAddressFunc(ctx, userID, addressID)
	}
	return nil
}

func (m *mockUserService) SetDefaultAddress(ctx context.Context, userID, addressID uuid.UUID) error {
	if m.setDefaultAddressFunc != nil {
		return m.setDefaultAddressFunc(ctx, userID, addressID)
	}
	return nil
}

func (m *mockUserService) AddFavorite(ctx context.Context, userID, restaurantID uuid.UUID) error {
	if m.addFavoriteFunc != nil {
		return m.addFavoriteFunc(ctx, userID, restaurantID)
	}
	return nil
}

func (m *mockUserService) RemoveFavorite(ctx context.Context, userID, restaurantID uuid.UUID) error {
	if m.removeFavoriteFunc != nil {
		return m.removeFavoriteFunc(ctx, userID, restaurantID)
	}
	return nil
}

func (m *mockUserService) GetFavorites(ctx context.Context, userID uuid.UUID) ([]*model.Favorite, error) {
	if m.getFavoritesFunc != nil {
		return m.getFavoritesFunc(ctx, userID)
	}
	return nil, nil
}

func (m *mockUserService) IsFavorite(ctx context.Context, userID, restaurantID uuid.UUID) (bool, error) {
	if m.isFavoriteFunc != nil {
		return m.isFavoriteFunc(ctx, userID, restaurantID)
	}
	return false, nil
}

func (m *mockUserService) CreateDeviceToken(ctx context.Context, userID uuid.UUID, token, platform string) (*model.DeviceToken, error) {
	if m.createDeviceTokenFunc != nil {
		return m.createDeviceTokenFunc(ctx, userID, token, platform)
	}
	return nil, nil
}

func (m *mockUserService) GetDeviceTokens(ctx context.Context, userID uuid.UUID) ([]*model.DeviceToken, error) {
	if m.getDeviceTokensFunc != nil {
		return m.getDeviceTokensFunc(ctx, userID)
	}
	return nil, nil
}

func (m *mockUserService) DeactivateDeviceToken(ctx context.Context, userID uuid.UUID, token string) error {
	if m.deactivateDeviceTokenFunc != nil {
		return m.deactivateDeviceTokenFunc(ctx, userID, token)
	}
	return nil
}

func (m *mockUserService) DeleteDeviceToken(ctx context.Context, userID uuid.UUID, token string) error {
	if m.deleteDeviceTokenFunc != nil {
		return m.deleteDeviceTokenFunc(ctx, userID, token)
	}
	return nil
}

func (m *mockUserService) GetNotificationPreferences(ctx context.Context, userID uuid.UUID) (*model.NotificationPreferences, error) {
	if m.getNotificationPreferencesFunc != nil {
		return m.getNotificationPreferencesFunc(ctx, userID)
	}
	return nil, nil
}

func (m *mockUserService) UpdateNotificationPreferences(ctx context.Context, userID uuid.UUID, prefs *model.NotificationPreferences) error {
	if m.updateNotificationPreferencesFunc != nil {
		return m.updateNotificationPreferencesFunc(ctx, userID, prefs)
	}
	return nil
}

func (m *mockUserService) GetUserDataForExport(ctx context.Context, userID uuid.UUID) (map[string]interface{}, error) {
	if m.getUserDataForExportFunc != nil {
		return m.getUserDataForExportFunc(ctx, userID)
	}
	return nil, nil
}

func (m *mockUserService) EraseUserData(ctx context.Context, userID uuid.UUID) error {
	if m.eraseUserDataFunc != nil {
		return m.eraseUserDataFunc(ctx, userID)
	}
	return nil
}

func (m *mockUserService) UpdateUserProfile(ctx context.Context, userID uuid.UUID, firstName, lastName, phone string) error {
	if m.updateUserProfileFunc != nil {
		return m.updateUserProfileFunc(ctx, userID, firstName, lastName, phone)
	}
	return nil
}

func (m *mockUserService) GetUserBigIntID(ctx context.Context, userID uuid.UUID) (int64, error) {
	if m.getUserBigIntIDFunc != nil {
		return m.getUserBigIntIDFunc(ctx, userID)
	}
	return 0, nil
}

type mockRefreshTokenService struct {
	createRefreshTokenFunc      func(ctx context.Context, userID int64) (string, error)
	validateRefreshTokenFunc    func(ctx context.Context, tokenString string) (*model.RefreshToken, error)
	revokeRefreshTokenFunc      func(ctx context.Context, tokenString string) error
	revokeAllForUserFunc        func(ctx context.Context, userID int64) error
	getAccessEpochFunc          func(ctx context.Context, userID int64) (int64, error)
	cleanupExpiredTokensFunc    func(ctx context.Context) (int64, error)
	rotateRefreshTokenFunc      func(ctx context.Context, userID int64, newToken string) error
}

func (m *mockRefreshTokenService) CreateRefreshToken(ctx context.Context, userID int64) (string, error) {
	if m.createRefreshTokenFunc != nil {
		return m.createRefreshTokenFunc(ctx, userID)
	}
	return "", nil
}

func (m *mockRefreshTokenService) ValidateRefreshToken(ctx context.Context, tokenString string) (*model.RefreshToken, error) {
	if m.validateRefreshTokenFunc != nil {
		return m.validateRefreshTokenFunc(ctx, tokenString)
	}
	return nil, nil
}

func (m *mockRefreshTokenService) RevokeRefreshToken(ctx context.Context, tokenString string) error {
	if m.revokeRefreshTokenFunc != nil {
		return m.revokeRefreshTokenFunc(ctx, tokenString)
	}
	return nil
}

func (m *mockRefreshTokenService) RevokeAllForUser(ctx context.Context, userID int64) error {
	if m.revokeAllForUserFunc != nil {
		return m.revokeAllForUserFunc(ctx, userID)
	}
	return nil
}

func (m *mockRefreshTokenService) GetAccessEpoch(ctx context.Context, userID int64) (int64, error) {
	if m.getAccessEpochFunc != nil {
		return m.getAccessEpochFunc(ctx, userID)
	}
	return 0, nil
}

func (m *mockRefreshTokenService) CleanupExpiredTokens(ctx context.Context) (int64, error) {
	if m.cleanupExpiredTokensFunc != nil {
		return m.cleanupExpiredTokensFunc(ctx)
	}
	return 0, nil
}

func (m *mockRefreshTokenService) RotateRefreshToken(ctx context.Context, userID int64, newToken string) error {
	if m.rotateRefreshTokenFunc != nil {
		return m.rotateRefreshTokenFunc(ctx, userID, newToken)
	}
	return nil
}

func setupAuthHandler(t *testing.T) (*AuthHandler, *fiber.App, *mockIdentityService, *mockUserService, *mockRefreshTokenService) {
	mockIdentity := &mockIdentityService{}
	mockUser := &mockUserService{}
	mockRefresh := &mockRefreshTokenService{}

	handler := NewAuthHandler(mockIdentity, mockUser, mockRefresh)

	app := fiber.New()
	
	// Test middleware to set locals from headers
	app.Use(func(c *fiber.Ctx) error {
		if userID := c.Get("X-Test-User-ID"); userID != "" {
			c.Locals("user_id", userID)
		}
		if email := c.Get("X-Test-Email"); email != "" {
			c.Locals("email", email)
		}
		if roles := c.Get("X-Test-Roles"); roles != "" {
			c.Locals("roles", roles)
		}
		return c.Next()
	})
	
	// Manually register all routes
	auth := app.Group("/auth")
	auth.Post("/register", handler.Register)
	auth.Post("/login", handler.Login)
	auth.Post("/refresh", handler.Refresh)
	auth.Post("/forgot-password", handler.ForgotPassword)
	auth.Post("/reset-password", handler.ResetPassword)
	auth.Get("/verify-email", handler.VerifyEmail)
	auth.Post("/verify-email", handler.VerifyEmail)
	auth.Post("/logout", handler.Logout)
	auth.Post("/change-password", handler.ChangePassword)
	auth.Post("/mfa/verify", handler.VerifyMFA)
	auth.Post("/totp/enroll", handler.EnrollTOTP)
	auth.Post("/totp/confirm", handler.ConfirmTOTP)

	return handler, app, mockIdentity, mockUser, mockRefresh
}

func withUserLocals(req *http.Request, userID uuid.UUID, email string) *http.Request {
	req.Header.Set("X-Test-User-ID", userID.String())
	req.Header.Set("X-Test-Email", email)
	req.Header.Set("X-Test-Roles", "customer")
	return req
}

func TestAuthHandler_Register_Success(t *testing.T) {
	_, app, mockIdentity, _, _ := setupAuthHandler(t)

	uid := uuid.New()
	resp := &service.RegisterResponse{
		User: &model.User{
			ID:        uid,
			Email:     "test@example.com",
			FirstName: "John",
			LastName:  "Doe",
		},
		AccessToken:  "access-token",
		RefreshToken: "refresh-token",
	}

	mockIdentity.registerFunc = func(ctx context.Context, req *service.RegisterRequest) (*service.RegisterResponse, error) {
		assert.Equal(t, "test@example.com", req.Email)
		assert.Equal(t, "password123", req.Password)
		return resp, nil
	}

	reqBody := map[string]interface{}{
		"email":        "test@example.com",
		"password":     "password123",
		"first_name":   "John",
		"last_name":    "Doe",
		"phone":        "+1234567890",
		"referral_code": "REF123",
	}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/auth/register", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, res.StatusCode)

	var result map[string]interface{}
	err = json.NewDecoder(res.Body).Decode(&result)
	require.NoError(t, err)
	assert.Equal(t, "test@example.com", result["user"].(map[string]interface{})["email"])
	assert.Equal(t, "access-token", result["access_token"])
}

func TestAuthHandler_Register_MissingFields(t *testing.T) {
	_, app, _, _, _ := setupAuthHandler(t)

	reqBody := map[string]interface{}{
		"email": "test@example.com",
	}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/auth/register", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, res.StatusCode)
}

func TestAuthHandler_Register_InvalidJSON(t *testing.T) {
	_, app, _, _, _ := setupAuthHandler(t)

	req := httptest.NewRequest(http.MethodPost, "/auth/register", bytes.NewReader([]byte("invalid")))
	req.Header.Set("Content-Type", "application/json")

	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, res.StatusCode)
}

func TestAuthHandler_Login_Success(t *testing.T) {
	_, app, mockIdentity, _, _ := setupAuthHandler(t)

	uid := uuid.New()
	resp := &service.RegisterResponse{
		User: &model.User{
			ID:        uid,
			Email:     "test@example.com",
			FirstName: "John",
			LastName:  "Doe",
			Roles:     []string{"customer"},
		},
		AccessToken:  "access-token",
		RefreshToken: "refresh-token",
	}

	mockIdentity.loginFunc = func(ctx context.Context, email, password string) (*service.RegisterResponse, error) {
		assert.Equal(t, "test@example.com", email)
		assert.Equal(t, "password123", password)
		return resp, nil
	}

	reqBody := map[string]interface{}{
		"email":    "test@example.com",
		"password": "password123",
	}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)

	var result map[string]interface{}
	err = json.NewDecoder(res.Body).Decode(&result)
	require.NoError(t, err)
	assert.Equal(t, "test@example.com", result["user"].(map[string]interface{})["email"])
}

func TestAuthHandler_Login_InvalidCredentials(t *testing.T) {
	_, app, mockIdentity, _, _ := setupAuthHandler(t)

	mockIdentity.loginFunc = func(ctx context.Context, email, password string) (*service.RegisterResponse, error) {
		return nil, assert.AnError
	}

	reqBody := map[string]interface{}{
		"email":    "test@example.com",
		"password": "wrong",
	}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, res.StatusCode)
}

func TestAuthHandler_Refresh_Success(t *testing.T) {
	_, app, mockIdentity, mockUser, mockRefresh := setupAuthHandler(t)

	uid := int64(1)
	userUUID := uuid.New()
	storedToken := &model.RefreshToken{
		UserID:    uid,
		Token:     "old-refresh",
		ExpiresAt: time.Now().Add(time.Hour),
		Revoked:   false,
	}

	mockRefresh.validateRefreshTokenFunc = func(ctx context.Context, tokenString string) (*model.RefreshToken, error) {
		assert.Equal(t, "old-refresh", tokenString)
		return storedToken, nil
	}
	mockUser.getUserByIDFunc = func(ctx context.Context, id string) (*model.User, error) {
		assert.Equal(t, "1", id)
		return &model.User{
			BigIntID: uid,
			ID:       userUUID,
			Email:    "test@example.com",
			Roles:    []string{"customer"},
		}, nil
	}
	mockIdentity.generateAccessTokenWithBindingFunc = func(ctx context.Context, userID, email string, roles []string, bindingHash string) (string, error) {
		assert.Equal(t, userUUID.String(), userID)
		assert.Equal(t, "test@example.com", email)
		return "new-access", nil
	}
	mockRefresh.createRefreshTokenFunc = func(ctx context.Context, userID int64) (string, error) {
		assert.Equal(t, uid, userID)
		return "new-refresh", nil
	}
	mockRefresh.revokeRefreshTokenFunc = func(ctx context.Context, tokenString string) error {
		assert.Equal(t, "old-refresh", tokenString)
		return nil
	}

	reqBody := map[string]interface{}{
		"refresh_token": "old-refresh",
	}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/auth/refresh", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)

	var result map[string]interface{}
	err = json.NewDecoder(res.Body).Decode(&result)
	require.NoError(t, err)
	assert.Equal(t, "new-access", result["access_token"])
	assert.Equal(t, "new-refresh", result["refresh_token"])
}

func TestAuthHandler_Refresh_InvalidToken(t *testing.T) {
	_, app, _, _, mockRefresh := setupAuthHandler(t)

	mockRefresh.validateRefreshTokenFunc = func(ctx context.Context, tokenString string) (*model.RefreshToken, error) {
		assert.Equal(t, "invalid", tokenString)
		return nil, assert.AnError
	}

	reqBody := map[string]interface{}{
		"refresh_token": "invalid",
	}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/auth/refresh", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, res.StatusCode)
}

func TestAuthHandler_ForgotPassword(t *testing.T) {
	_, app, mockIdentity, _, _ := setupAuthHandler(t)

	mockIdentity.forgotPasswordFunc = func(ctx context.Context, email string) error {
		assert.Equal(t, "test@example.com", email)
		return nil
	}

	reqBody := map[string]interface{}{
		"email": "test@example.com",
	}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/auth/forgot-password", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)

	var result map[string]interface{}
	err = json.NewDecoder(res.Body).Decode(&result)
	require.NoError(t, err)
	assert.Contains(t, result["message"].(string), "reset email")
}

func TestAuthHandler_ResetPassword(t *testing.T) {
	_, app, mockIdentity, _, _ := setupAuthHandler(t)

	mockIdentity.resetPasswordFunc = func(ctx context.Context, token, newPassword string) error {
		assert.Equal(t, "reset-token", token)
		assert.Equal(t, "newpassword123", newPassword)
		return nil
	}

	reqBody := map[string]interface{}{
		"token":       "reset-token",
		"new_password": "newpassword123",
	}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/auth/reset-password", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)
}

func TestAuthHandler_VerifyEmail_QueryParam(t *testing.T) {
	_, app, mockIdentity, _, _ := setupAuthHandler(t)

	mockIdentity.verifyEmailFunc = func(ctx context.Context, token string) error {
		assert.Equal(t, "verify-token", token)
		return nil
	}

	req := httptest.NewRequest(http.MethodGet, "/auth/verify-email?token=verify-token", nil)
	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)
}

func TestAuthHandler_VerifyEmail_BodyParam(t *testing.T) {
	_, app, mockIdentity, _, _ := setupAuthHandler(t)

	mockIdentity.verifyEmailFunc = func(ctx context.Context, token string) error {
		assert.Equal(t, "verify-token", token)
		return nil
	}

	reqBody := map[string]interface{}{"token": "verify-token"}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/auth/verify-email", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)
}

func TestAuthHandler_VerifyEmail_MissingToken(t *testing.T) {
	_, app, _, _, _ := setupAuthHandler(t)

	req := httptest.NewRequest(http.MethodGet, "/auth/verify-email", nil)
	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, res.StatusCode)
}

func TestAuthHandler_Logout(t *testing.T) {
	_, app, _, mockUser, mockRefresh := setupAuthHandler(t)

	uid := int64(1)
	userUUID := uuid.New()
	mockUser.getUserBigIntIDFunc = func(ctx context.Context, userID uuid.UUID) (int64, error) {
		assert.Equal(t, userUUID, userID)
		return uid, nil
	}
	mockRefresh.revokeRefreshTokenFunc = func(ctx context.Context, tokenString string) error {
		assert.Equal(t, "refresh-token", tokenString)
		return nil
	}
	mockRefresh.revokeAllForUserFunc = func(ctx context.Context, userID int64) error {
		assert.Equal(t, uid, userID)
		return nil
	}

	reqBody := map[string]interface{}{
		"refresh_token": "refresh-token",
	}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/auth/logout", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer access-token")
	withUserLocals(req, userUUID, "test@example.com")

	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)
}

func TestAuthHandler_ChangePassword(t *testing.T) {
	_, app, mockIdentity, _, _ := setupAuthHandler(t)

	uid := uuid.New()
	mockIdentity.changePasswordFunc = func(ctx context.Context, userID, currentPassword, newPassword string) error {
		assert.Equal(t, uid.String(), userID)
		assert.Equal(t, "oldpassword", currentPassword)
		assert.Equal(t, "newpassword123", newPassword)
		return nil
	}

	reqBody := map[string]interface{}{
		"current_password": "oldpassword",
		"new_password":     "newpassword123",
	}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/auth/change-password", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	withUserLocals(req, uid, "test@example.com")

	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)
}

func TestAuthHandler_VerifyMFA(t *testing.T) {
	_, app, mockIdentity, mockUser, mockRefresh := setupAuthHandler(t)

	uid := int64(1)
	userUUID := uuid.New()
	mockIdentity.verifyTOTPFunc = func(ctx context.Context, userID, code string) error {
		assert.Equal(t, userUUID.String(), userID)
		assert.Equal(t, "123456", code)
		return nil
	}
	mockUser.getUserByIDFunc = func(ctx context.Context, id string) (*model.User, error) {
		assert.Equal(t, userUUID.String(), id)
		return &model.User{
			BigIntID: uid,
			ID:       userUUID,
			Email:    "test@example.com",
			Roles:    []string{"customer"},
		}, nil
	}
	mockIdentity.generateAccessTokenWithBindingFunc = func(ctx context.Context, userID, email string, roles []string, bindingHash string) (string, error) {
		assert.Equal(t, userUUID.String(), userID)
		assert.Equal(t, "test@example.com", email)
		return "access-token", nil
	}
	mockRefresh.createRefreshTokenFunc = func(ctx context.Context, userID int64) (string, error) {
		assert.Equal(t, uid, userID)
		return "refresh-token", nil
	}

	reqBody := map[string]interface{}{
		"user_id": userUUID.String(),
		"code":    "123456",
	}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/auth/mfa/verify", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)

	var result map[string]interface{}
	err = json.NewDecoder(res.Body).Decode(&result)
	require.NoError(t, err)
	assert.Equal(t, "access-token", result["access_token"])
}

func TestAuthHandler_EnrollTOTP(t *testing.T) {
	_, app, mockIdentity, _, _ := setupAuthHandler(t)

	uid := uuid.New()
	mockIdentity.enrollTOTPFunc = func(ctx context.Context, userID, email string) (*service.TotpEnrollmentResponse, error) {
		assert.Equal(t, uid.String(), userID)
		assert.Equal(t, "test@example.com", email)
		return &service.TotpEnrollmentResponse{
			Secret:      "secret",
			QRCodeURL:   "qrcode",
			BackupCodes: []string{"code1", "code2"},
		}, nil
	}

	req := httptest.NewRequest(http.MethodPost, "/auth/totp/enroll", nil)
	withUserLocals(req, uid, "test@example.com")

	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)

	var result map[string]interface{}
	err = json.NewDecoder(res.Body).Decode(&result)
	require.NoError(t, err)
	assert.Equal(t, "secret", result["secret"])
}

func TestAuthHandler_ConfirmTOTP(t *testing.T) {
	_, app, mockIdentity, _, _ := setupAuthHandler(t)

	uid := uuid.New()
	mockIdentity.confirmTOTPFunc = func(ctx context.Context, userID, code string) error {
		assert.Equal(t, uid.String(), userID)
		assert.Equal(t, "123456", code)
		return nil
	}

	reqBody := map[string]interface{}{"code": "123456"}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/auth/totp/confirm", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	withUserLocals(req, uid, "test@example.com")

	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)
}

func TestAuthHandler_EnrollTOTP_Unauthenticated(t *testing.T) {
	_, app, _, _, _ := setupAuthHandler(t)

	req := httptest.NewRequest(http.MethodPost, "/auth/totp/enroll", nil)
	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, res.StatusCode)
}
package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/bhukkad/identity/internal/model"
	"github.com/bhukkad/identity/internal/service"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockUserServiceForSelfHandler struct {
	listUsersFunc                func(ctx context.Context, offset, limit int) ([]*model.User, int, error)
	getUserByIDFunc              func(ctx context.Context, id string) (*model.User, error)
	verifyUserFunc               func(ctx context.Context, id string) error
	activateUserFunc             func(ctx context.Context, id string) error
	deactivateUserFunc           func(ctx context.Context, id string) error
	eraseUserFunc                func(ctx context.Context, id string) error
	updateUserProfileFunc        func(ctx context.Context, userID uuid.UUID, firstName, lastName, phone string) error
	getAddressesFunc             func(ctx context.Context, userID uuid.UUID) ([]*model.Address, error)
	createAddressFunc            func(ctx context.Context, userID uuid.UUID, req *model.CreateAddressRequest) (*model.Address, error)
	updateAddressFunc            func(ctx context.Context, userID, addressID uuid.UUID, req *model.UpdateAddressRequest) (*model.Address, error)
	deleteAddressFunc            func(ctx context.Context, userID, addressID uuid.UUID) error
	setDefaultAddressFunc        func(ctx context.Context, userID, addressID uuid.UUID) error
	getFavoritesFunc             func(ctx context.Context, userID uuid.UUID) ([]*model.Favorite, error)
	addFavoriteFunc              func(ctx context.Context, userID, restaurantID uuid.UUID) error
	removeFavoriteFunc           func(ctx context.Context, userID, restaurantID uuid.UUID) error
	isFavoriteFunc               func(ctx context.Context, userID, restaurantID uuid.UUID) (bool, error)
	getNotificationPreferencesFunc func(ctx context.Context, userID uuid.UUID) (*model.NotificationPreferences, error)
	updateNotificationPreferencesFunc func(ctx context.Context, userID uuid.UUID, prefs *model.NotificationPreferences) error
	getUserDataForExportFunc     func(ctx context.Context, userID uuid.UUID) (map[string]interface{}, error)
	eraseUserDataFunc            func(ctx context.Context, userID uuid.UUID) error
	createDeviceTokenFunc        func(ctx context.Context, userID uuid.UUID, token, platform string) (*model.DeviceToken, error)
	getDeviceTokensFunc          func(ctx context.Context, userID uuid.UUID) ([]*model.DeviceToken, error)
	deactivateDeviceTokenFunc    func(ctx context.Context, userID uuid.UUID, token string) error
	deleteDeviceTokenFunc        func(ctx context.Context, userID uuid.UUID, token string) error
	getAddressByIDFunc           func(ctx context.Context, userID, addressID uuid.UUID) (*model.Address, error)
	getUserBigIntIDFunc          func(ctx context.Context, userID uuid.UUID) (int64, error)
}

func (m *mockUserServiceForSelfHandler) GetUserByID(ctx context.Context, id string) (*model.User, error) {
	if m.getUserByIDFunc != nil {
		return m.getUserByIDFunc(ctx, id)
	}
	return nil, nil
}

func (m *mockUserServiceForSelfHandler) UpdateUserProfile(ctx context.Context, userID uuid.UUID, firstName, lastName, phone string) error {
	if m.updateUserProfileFunc != nil {
		return m.updateUserProfileFunc(ctx, userID, firstName, lastName, phone)
	}
	return nil
}

func (m *mockUserServiceForSelfHandler) GetUserBigIntID(ctx context.Context, userID uuid.UUID) (int64, error) {
	if m.getUserBigIntIDFunc != nil {
		return m.getUserBigIntIDFunc(ctx, userID)
	}
	return 0, nil
}

func (m *mockUserServiceForSelfHandler) GetAddresses(ctx context.Context, userID uuid.UUID) ([]*model.Address, error) {
	if m.getAddressesFunc != nil {
		return m.getAddressesFunc(ctx, userID)
	}
	return nil, nil
}

func (m *mockUserServiceForSelfHandler) CreateAddress(ctx context.Context, userID uuid.UUID, req *model.CreateAddressRequest) (*model.Address, error) {
	if m.createAddressFunc != nil {
		return m.createAddressFunc(ctx, userID, req)
	}
	return nil, nil
}

func (m *mockUserServiceForSelfHandler) UpdateAddress(ctx context.Context, userID, addressID uuid.UUID, req *model.UpdateAddressRequest) (*model.Address, error) {
	if m.updateAddressFunc != nil {
		return m.updateAddressFunc(ctx, userID, addressID, req)
	}
	return nil, nil
}

func (m *mockUserServiceForSelfHandler) DeleteAddress(ctx context.Context, userID, addressID uuid.UUID) error {
	if m.deleteAddressFunc != nil {
		return m.deleteAddressFunc(ctx, userID, addressID)
	}
	return nil
}

func (m *mockUserServiceForSelfHandler) SetDefaultAddress(ctx context.Context, userID, addressID uuid.UUID) error {
	if m.setDefaultAddressFunc != nil {
		return m.setDefaultAddressFunc(ctx, userID, addressID)
	}
	return nil
}

func (m *mockUserServiceForSelfHandler) GetFavorites(ctx context.Context, userID uuid.UUID) ([]*model.Favorite, error) {
	if m.getFavoritesFunc != nil {
		return m.getFavoritesFunc(ctx, userID)
	}
	return nil, nil
}

func (m *mockUserServiceForSelfHandler) AddFavorite(ctx context.Context, userID, restaurantID uuid.UUID) error {
	if m.addFavoriteFunc != nil {
		return m.addFavoriteFunc(ctx, userID, restaurantID)
	}
	return nil
}

func (m *mockUserServiceForSelfHandler) RemoveFavorite(ctx context.Context, userID, restaurantID uuid.UUID) error {
	if m.removeFavoriteFunc != nil {
		return m.removeFavoriteFunc(ctx, userID, restaurantID)
	}
	return nil
}

func (m *mockUserServiceForSelfHandler) GetNotificationPreferences(ctx context.Context, userID uuid.UUID) (*model.NotificationPreferences, error) {
	if m.getNotificationPreferencesFunc != nil {
		return m.getNotificationPreferencesFunc(ctx, userID)
	}
	return nil, nil
}

func (m *mockUserServiceForSelfHandler) UpdateNotificationPreferences(ctx context.Context, userID uuid.UUID, prefs *model.NotificationPreferences) error {
	if m.updateNotificationPreferencesFunc != nil {
		return m.updateNotificationPreferencesFunc(ctx, userID, prefs)
	}
	return nil
}

func (m *mockUserServiceForSelfHandler) GetUserDataForExport(ctx context.Context, userID uuid.UUID) (map[string]interface{}, error) {
	if m.getUserDataForExportFunc != nil {
		return m.getUserDataForExportFunc(ctx, userID)
	}
	return nil, nil
}

func (m *mockUserServiceForSelfHandler) EraseUserData(ctx context.Context, userID uuid.UUID) error {
	if m.eraseUserDataFunc != nil {
		return m.eraseUserDataFunc(ctx, userID)
	}
	return nil
}

func (m *mockUserServiceForSelfHandler) ListUsers(ctx context.Context, offset, limit int) ([]*model.User, int, error) {
	if m.listUsersFunc != nil {
		return m.listUsersFunc(ctx, offset, limit)
	}
	return nil, 0, nil
}

func (m *mockUserServiceForSelfHandler) VerifyUser(ctx context.Context, id string) error {
	if m.verifyUserFunc != nil {
		return m.verifyUserFunc(ctx, id)
	}
	return nil
}

func (m *mockUserServiceForSelfHandler) ActivateUser(ctx context.Context, id string) error {
	if m.activateUserFunc != nil {
		return m.activateUserFunc(ctx, id)
	}
	return nil
}

func (m *mockUserServiceForSelfHandler) DeactivateUser(ctx context.Context, id string) error {
	if m.deactivateUserFunc != nil {
		return m.deactivateUserFunc(ctx, id)
	}
	return nil
}

func (m *mockUserServiceForSelfHandler) EraseUser(ctx context.Context, id string) error {
	if m.eraseUserFunc != nil {
		return m.eraseUserFunc(ctx, id)
	}
	return nil
}

func (m *mockUserServiceForSelfHandler) GetAddressByID(ctx context.Context, userID, addressID uuid.UUID) (*model.Address, error) {
	if m.getAddressByIDFunc != nil {
		return m.getAddressByIDFunc(ctx, userID, addressID)
	}
	return nil, nil
}

func (m *mockUserServiceForSelfHandler) IsFavorite(ctx context.Context, userID, restaurantID uuid.UUID) (bool, error) {
	if m.isFavoriteFunc != nil {
		return m.isFavoriteFunc(ctx, userID, restaurantID)
	}
	return false, nil
}

func (m *mockUserServiceForSelfHandler) CreateDeviceToken(ctx context.Context, userID uuid.UUID, token, platform string) (*model.DeviceToken, error) {
	if m.createDeviceTokenFunc != nil {
		return m.createDeviceTokenFunc(ctx, userID, token, platform)
	}
	return nil, nil
}

func (m *mockUserServiceForSelfHandler) GetDeviceTokens(ctx context.Context, userID uuid.UUID) ([]*model.DeviceToken, error) {
	if m.getDeviceTokensFunc != nil {
		return m.getDeviceTokensFunc(ctx, userID)
	}
	return nil, nil
}

func (m *mockUserServiceForSelfHandler) DeactivateDeviceToken(ctx context.Context, userID uuid.UUID, token string) error {
	if m.deactivateDeviceTokenFunc != nil {
		return m.deactivateDeviceTokenFunc(ctx, userID, token)
	}
	return nil
}

func (m *mockUserServiceForSelfHandler) DeleteDeviceToken(ctx context.Context, userID uuid.UUID, token string) error {
	if m.deleteDeviceTokenFunc != nil {
		return m.deleteDeviceTokenFunc(ctx, userID, token)
	}
	return nil
}

type mockIdentityServiceForSelfHandler struct {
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

func (m *mockIdentityServiceForSelfHandler) Register(ctx context.Context, req *service.RegisterRequest) (*service.RegisterResponse, error) {
	if m.registerFunc != nil {
		return m.registerFunc(ctx, req)
	}
	return nil, nil
}

func (m *mockIdentityServiceForSelfHandler) Login(ctx context.Context, email, password string) (*service.RegisterResponse, error) {
	if m.loginFunc != nil {
		return m.loginFunc(ctx, email, password)
	}
	return nil, nil
}

func (m *mockIdentityServiceForSelfHandler) GenerateAccessToken(ctx context.Context, userID, email string, roles []string) (string, error) {
	if m.generateAccessTokenFunc != nil {
		return m.generateAccessTokenFunc(ctx, userID, email, roles)
	}
	return "", nil
}

func (m *mockIdentityServiceForSelfHandler) GenerateAccessTokenWithBinding(ctx context.Context, userID, email string, roles []string, bindingHash string) (string, error) {
	if m.generateAccessTokenWithBindingFunc != nil {
		return m.generateAccessTokenWithBindingFunc(ctx, userID, email, roles, bindingHash)
	}
	return "", nil
}

func (m *mockIdentityServiceForSelfHandler) GenerateRefreshToken() (string, error) {
	if m.generateRefreshTokenFunc != nil {
		return m.generateRefreshTokenFunc()
	}
	return "", nil
}

func (m *mockIdentityServiceForSelfHandler) ForgotPassword(ctx context.Context, email string) error {
	if m.forgotPasswordFunc != nil {
		return m.forgotPasswordFunc(ctx, email)
	}
	return nil
}

func (m *mockIdentityServiceForSelfHandler) ResetPassword(ctx context.Context, token, newPassword string) error {
	if m.resetPasswordFunc != nil {
		return m.resetPasswordFunc(ctx, token, newPassword)
	}
	return nil
}

func (m *mockIdentityServiceForSelfHandler) VerifyEmail(ctx context.Context, token string) error {
	if m.verifyEmailFunc != nil {
		return m.verifyEmailFunc(ctx, token)
	}
	return nil
}

func (m *mockIdentityServiceForSelfHandler) VerifyTOTP(ctx context.Context, userID, code string) error {
	if m.verifyTOTPFunc != nil {
		return m.verifyTOTPFunc(ctx, userID, code)
	}
	return nil
}

func (m *mockIdentityServiceForSelfHandler) ChangePassword(ctx context.Context, userID, currentPassword, newPassword string) error {
	if m.changePasswordFunc != nil {
		return m.changePasswordFunc(ctx, userID, currentPassword, newPassword)
	}
	return nil
}

func (m *mockIdentityServiceForSelfHandler) EnrollTOTP(ctx context.Context, userID, email string) (*service.TotpEnrollmentResponse, error) {
	if m.enrollTOTPFunc != nil {
		return m.enrollTOTPFunc(ctx, userID, email)
	}
	return nil, nil
}

func (m *mockIdentityServiceForSelfHandler) ConfirmTOTP(ctx context.Context, userID, code string) error {
	if m.confirmTOTPFunc != nil {
		return m.confirmTOTPFunc(ctx, userID, code)
	}
	return nil
}

func (m *mockIdentityServiceForSelfHandler) SetJWTService(jwtService *service.JWTService)   {}
func (m *mockIdentityServiceForSelfHandler) SetTotpService(totpService *service.TotpService) {}

type mockReferralServiceForSelfHandler struct {
	initializeNewCustomerFunc func(ctx context.Context, userID uuid.UUID, referralCode string) error
	getReferralStatsFunc      func(ctx context.Context, userID uuid.UUID) (*model.ReferralStats, error)
}

func (m *mockReferralServiceForSelfHandler) InitializeNewCustomer(ctx context.Context, userID uuid.UUID, referralCode string) error {
	if m.initializeNewCustomerFunc != nil {
		return m.initializeNewCustomerFunc(ctx, userID, referralCode)
	}
	return nil
}

func (m *mockReferralServiceForSelfHandler) GetReferralStats(ctx context.Context, userID uuid.UUID) (*model.ReferralStats, error) {
	if m.getReferralStatsFunc != nil {
		return m.getReferralStatsFunc(ctx, userID)
	}
	return nil, nil
}

type mockComplianceServiceForSelfHandler struct {
	listConsentsFunc       func(ctx context.Context, userID string) ([]*model.UserConsent, error)
	updateConsentFunc      func(ctx context.Context, userID, purpose string, req *model.UpdateConsentRequest) error
	deleteConsentFunc      func(ctx context.Context, userID, purpose string) error
	checkConsentSatisfiedFunc func(ctx context.Context, userID, purpose string) (bool, error)
	exportComplianceFunc   func(ctx context.Context, userID string) ([][]string, error)
}

func (m *mockComplianceServiceForSelfHandler) ListConsents(ctx context.Context, userID string) ([]*model.UserConsent, error) {
	if m.listConsentsFunc != nil {
		return m.listConsentsFunc(ctx, userID)
	}
	return nil, nil
}

func (m *mockComplianceServiceForSelfHandler) UpdateConsent(ctx context.Context, userID, purpose string, req *model.UpdateConsentRequest) error {
	if m.updateConsentFunc != nil {
		return m.updateConsentFunc(ctx, userID, purpose, req)
	}
	return nil
}

func (m *mockComplianceServiceForSelfHandler) DeleteConsent(ctx context.Context, userID, purpose string) error {
	if m.deleteConsentFunc != nil {
		return m.deleteConsentFunc(ctx, userID, purpose)
	}
	return nil
}

func (m *mockComplianceServiceForSelfHandler) CheckConsentSatisfied(ctx context.Context, userID, purpose string) (bool, error) {
	if m.checkConsentSatisfiedFunc != nil {
		return m.checkConsentSatisfiedFunc(ctx, userID, purpose)
	}
	return false, nil
}

func (m *mockComplianceServiceForSelfHandler) ExportCompliance(ctx context.Context, userID string) ([][]string, error) {
	if m.exportComplianceFunc != nil {
		return m.exportComplianceFunc(ctx, userID)
	}
	return nil, nil
}

type mockRefreshTokenServiceForSelfHandler struct {
	validateRefreshTokenFunc func(ctx context.Context, tokenString string) (*model.RefreshToken, error)
	rotateRefreshTokenFunc   func(ctx context.Context, userID uuid.UUID, newToken string) error
	revokeAllForUserFunc     func(ctx context.Context, userID uuid.UUID) error
	cleanupExpiredTokensFunc func(ctx context.Context) (int64, error)
	getAccessEpochFunc       func(ctx context.Context, userID uuid.UUID) (int64, error)
	createRefreshTokenFunc   func(ctx context.Context, userID uuid.UUID) (string, error)
	revokeRefreshTokenFunc   func(ctx context.Context, tokenString string) error
}

func (m *mockRefreshTokenServiceForSelfHandler) ValidateRefreshToken(ctx context.Context, tokenString string) (*model.RefreshToken, error) {
	if m.validateRefreshTokenFunc != nil {
		return m.validateRefreshTokenFunc(ctx, tokenString)
	}
	return nil, nil
}

func (m *mockRefreshTokenServiceForSelfHandler) RotateRefreshToken(ctx context.Context, userID uuid.UUID, newToken string) error {
	if m.rotateRefreshTokenFunc != nil {
		return m.rotateRefreshTokenFunc(ctx, userID, newToken)
	}
	return nil
}

func (m *mockRefreshTokenServiceForSelfHandler) RevokeAllForUser(ctx context.Context, userID uuid.UUID) error {
	if m.revokeAllForUserFunc != nil {
		return m.revokeAllForUserFunc(ctx, userID)
	}
	return nil
}

func (m *mockRefreshTokenServiceForSelfHandler) CleanupExpiredTokens(ctx context.Context) (int64, error) {
	if m.cleanupExpiredTokensFunc != nil {
		return m.cleanupExpiredTokensFunc(ctx)
	}
	return 0, nil
}

func (m *mockRefreshTokenServiceForSelfHandler) GetAccessEpoch(ctx context.Context, userID uuid.UUID) (int64, error) {
	if m.getAccessEpochFunc != nil {
		return m.getAccessEpochFunc(ctx, userID)
	}
	return 0, nil
}

func (m *mockRefreshTokenServiceForSelfHandler) CreateRefreshToken(ctx context.Context, userID uuid.UUID) (string, error) {
	if m.createRefreshTokenFunc != nil {
		return m.createRefreshTokenFunc(ctx, userID)
	}
	return "", nil
}

func (m *mockRefreshTokenServiceForSelfHandler) RevokeRefreshToken(ctx context.Context, tokenString string) error {
	if m.revokeRefreshTokenFunc != nil {
		return m.revokeRefreshTokenFunc(ctx, tokenString)
	}
	return nil
}

func setupCustomerSelfHandlerTest(t *testing.T) (*CustomerSelfHandler, *fiber.App, *mockUserServiceForSelfHandler, *mockIdentityServiceForSelfHandler, *mockReferralServiceForSelfHandler, *mockComplianceServiceForSelfHandler, *mockRefreshTokenServiceForSelfHandler) {
	mockUser := &mockUserServiceForSelfHandler{}
	mockIdentity := &mockIdentityServiceForSelfHandler{}
	mockReferral := &mockReferralServiceForSelfHandler{}
	mockCompliance := &mockComplianceServiceForSelfHandler{}
	mockRefresh := &mockRefreshTokenServiceForSelfHandler{}

	handler := NewCustomerSelfHandler(mockUser, mockIdentity, mockReferral, mockCompliance, mockRefresh)

	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("user_id", "11111111-2222-3333-4444-555555555555")
		c.Locals("email", "test@example.com")
		c.Locals("roles", []string{"customer"})
		return c.Next()
	})

	me := app.Group("/customers/me")
	me.Get("/profile", handler.GetProfile)
	me.Put("/profile", handler.UpdateProfile)
	me.Get("/referral", handler.GetReferralInfo)
	me.Get("/favorites", handler.GetFavorites)
	me.Post("/favorites", handler.AddFavorite)
	me.Post("/favorites/:restaurantId", handler.AddFavorite)
	me.Delete("/favorites/:restaurantId", handler.DeleteFavorite)
	me.Get("/addresses", handler.ListAddresses)
	me.Post("/addresses", handler.CreateAddress)
	me.Put("/addresses/:addressId", handler.UpdateAddress)
	me.Put("/addresses/:addressId/set-default", handler.SetDefaultAddress)
	me.Delete("/addresses/:addressId", handler.DeleteAddress)
	me.Get("/data-export", handler.GetDataExport)
	me.Delete("/data", handler.DeleteAccount)

	customers := app.Group("/customers")
	customers.Use(func(c *fiber.Ctx) error {
		c.Locals("user_id", "11111111-2222-3333-4444-555555555555")
		c.Locals("email", "test@example.com")
		c.Locals("roles", []string{"customer"})
		return c.Next()
	})
	customers.Get("/profile", handler.GetProfile)
	customers.Put("/profile", handler.UpdateProfile)
	customers.Get("/addresses", handler.ListAddresses)
	customers.Post("/addresses", handler.CreateAddress)
	customers.Put("/addresses/:addressId", handler.UpdateAddress)
	customers.Delete("/addresses/:addressId", handler.DeleteAddress)
	customers.Get("/favorites", handler.GetFavorites)
	customers.Post("/favorites", handler.AddFavorite)
	customers.Post("/favorites/:restaurantId", handler.AddFavorite)
	customers.Delete("/favorites/:restaurantId", handler.DeleteFavorite)
	customers.Get("/data-export", handler.GetDataExport)
	customers.Get("/referral", handler.GetReferralInfo)

	app.Post("/referral/apply", func(c *fiber.Ctx) error {
		c.Locals("user_id", "11111111-2222-3333-4444-555555555555")
		return handler.ApplyReferral(c)
	})
	app.Post("/referrals/generate", func(c *fiber.Ctx) error {
		c.Locals("user_id", "11111111-2222-3333-4444-555555555555")
		return handler.GenerateReferralCode(c)
	})

	return handler, app, mockUser, mockIdentity, mockReferral, mockCompliance, mockRefresh
}

func TestCustomerSelfHandler_GetProfile(t *testing.T) {
	_, app, mockUser, _, _, _, _ := setupCustomerSelfHandlerTest(t)

	uid := uuid.MustParse("11111111-2222-3333-4444-555555555555")
	user := &model.User{ID: uid, Email: "test@example.com", FirstName: "John", LastName: "Doe"}

	mockUser.getUserByIDFunc = func(ctx context.Context, id string) (*model.User, error) {
		assert.Equal(t, uid.String(), id)
		return user, nil
	}

	req := httptest.NewRequest(http.MethodGet, "/customers/me/profile", nil)
	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)

	var result model.User
	err = json.NewDecoder(res.Body).Decode(&result)
	require.NoError(t, err)
	assert.Equal(t, uid.String(), result.ID.String())
}

func TestCustomerSelfHandler_GetProfile_NotFound(t *testing.T) {
	_, app, mockUser, _, _, _, _ := setupCustomerSelfHandlerTest(t)

	mockUser.getUserByIDFunc = func(ctx context.Context, id string) (*model.User, error) {
		return nil, assert.AnError
	}

	req := httptest.NewRequest(http.MethodGet, "/customers/me/profile", nil)
	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, res.StatusCode)
}

func TestCustomerSelfHandler_UpdateProfile(t *testing.T) {
	_, app, mockUser, _, _, _, _ := setupCustomerSelfHandlerTest(t)

	uid := uuid.MustParse("11111111-2222-3333-4444-555555555555")
	mockUser.updateUserProfileFunc = func(ctx context.Context, userID uuid.UUID, firstName, lastName, phone string) error {
		assert.Equal(t, uid, userID)
		assert.Equal(t, "Jane", firstName)
		assert.Equal(t, "Smith", lastName)
		assert.Equal(t, "+15550100", phone)
		return nil
	}

	reqBody := map[string]interface{}{
		"first_name": "Jane",
		"last_name":  "Smith",
		"phone":      "+15550100",
	}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPut, "/customers/me/profile", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)

	var result map[string]interface{}
	err = json.NewDecoder(res.Body).Decode(&result)
	require.NoError(t, err)
	assert.Equal(t, "profile updated successfully", result["message"])
}

func TestCustomerSelfHandler_UpdateProfile_InvalidPhone(t *testing.T) {
	_, app, mockUser, _, _, _, _ := setupCustomerSelfHandlerTest(t)

	mockUser.updateUserProfileFunc = func(ctx context.Context, userID uuid.UUID, firstName, lastName, phone string) error {
		return errors.New("invalid phone number format")
	}

	reqBody := map[string]interface{}{
		"first_name": "Jane",
		"last_name":  "Smith",
		"phone":      "invalid",
	}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPut, "/customers/me/profile", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, res.StatusCode)
}

func TestCustomerSelfHandler_GetReferralInfo(t *testing.T) {
	_, app, _, _, mockReferral, _, _ := setupCustomerSelfHandlerTest(t)

	uid := uuid.MustParse("11111111-2222-3333-4444-555555555555")
	stats := &model.ReferralStats{Code: "REF123", TotalReferrals: 5, TotalEarnings: 100.0}

	mockReferral.getReferralStatsFunc = func(ctx context.Context, userID uuid.UUID) (*model.ReferralStats, error) {
		assert.Equal(t, uid, userID)
		return stats, nil
	}

	req := httptest.NewRequest(http.MethodGet, "/customers/me/referral", nil)
	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)

	var result model.ReferralStats
	err = json.NewDecoder(res.Body).Decode(&result)
	require.NoError(t, err)
	assert.Equal(t, "REF123", result.Code)
}

func TestCustomerSelfHandler_GetFavorites(t *testing.T) {
	_, app, mockUser, _, _, _, _ := setupCustomerSelfHandlerTest(t)

	uid := uuid.MustParse("11111111-2222-3333-4444-555555555555")
	favs := []*model.Favorite{
		{ID: uuid.New(), UserID: uid, RestaurantID: uuid.New()},
	}

	mockUser.getFavoritesFunc = func(ctx context.Context, userID uuid.UUID) ([]*model.Favorite, error) {
		assert.Equal(t, uid, userID)
		return favs, nil
	}

	req := httptest.NewRequest(http.MethodGet, "/customers/me/favorites", nil)
	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)

	var result []model.Favorite
	err = json.NewDecoder(res.Body).Decode(&result)
	require.NoError(t, err)
	assert.Len(t, result, 1)
}

func TestCustomerSelfHandler_AddFavorite(t *testing.T) {
	_, app, mockUser, _, _, _, _ := setupCustomerSelfHandlerTest(t)

	uid := uuid.MustParse("11111111-2222-3333-4444-555555555555")
	restID := uuid.New()

	mockUser.addFavoriteFunc = func(ctx context.Context, userID, restaurantID uuid.UUID) error {
		assert.Equal(t, uid, userID)
		assert.Equal(t, restID, restaurantID)
		return nil
	}

	req := httptest.NewRequest(http.MethodPost, "/customers/me/favorites/"+restID.String(), nil)
	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)

	var result map[string]interface{}
	err = json.NewDecoder(res.Body).Decode(&result)
	require.NoError(t, err)
	assert.Equal(t, "favorite added", result["message"])
}

func TestCustomerSelfHandler_AddFavorite_BodyParam(t *testing.T) {
	_, app, mockUser, _, _, _, _ := setupCustomerSelfHandlerTest(t)

	uid := uuid.MustParse("11111111-2222-3333-4444-555555555555")
	restID := uuid.New()

	mockUser.addFavoriteFunc = func(ctx context.Context, userID, restaurantID uuid.UUID) error {
		assert.Equal(t, uid, userID)
		assert.Equal(t, restID, restaurantID)
		return nil
	}

	reqBody := map[string]interface{}{"restaurant_id": restID.String()}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/customers/me/favorites", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)
}

func TestCustomerSelfHandler_DeleteFavorite(t *testing.T) {
	_, app, mockUser, _, _, _, _ := setupCustomerSelfHandlerTest(t)

	uid := uuid.MustParse("11111111-2222-3333-4444-555555555555")
	restID := uuid.New()

	mockUser.removeFavoriteFunc = func(ctx context.Context, userID, restaurantID uuid.UUID) error {
		assert.Equal(t, uid, userID)
		assert.Equal(t, restID, restaurantID)
		return nil
	}

	req := httptest.NewRequest(http.MethodDelete, "/customers/me/favorites/"+restID.String(), nil)
	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)

	var result map[string]interface{}
	err = json.NewDecoder(res.Body).Decode(&result)
	require.NoError(t, err)
	assert.Equal(t, "favorite removed", result["message"])
}

func TestCustomerSelfHandler_ListAddresses(t *testing.T) {
	_, app, mockUser, _, _, _, _ := setupCustomerSelfHandlerTest(t)

	uid := uuid.MustParse("11111111-2222-3333-4444-555555555555")
	addrs := []*model.Address{
		{ID: uuid.New(), UserID: uid, City: "NYC", IsDefault: true},
	}

	mockUser.getAddressesFunc = func(ctx context.Context, userID uuid.UUID) ([]*model.Address, error) {
		assert.Equal(t, uid, userID)
		return addrs, nil
	}

	req := httptest.NewRequest(http.MethodGet, "/customers/me/addresses", nil)
	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)

	var result []model.Address
	err = json.NewDecoder(res.Body).Decode(&result)
	require.NoError(t, err)
	assert.Len(t, result, 1)
}

func TestCustomerSelfHandler_CreateAddress(t *testing.T) {
	_, app, mockUser, _, _, _, _ := setupCustomerSelfHandlerTest(t)

	uid := uuid.MustParse("11111111-2222-3333-4444-555555555555")
	addr := &model.Address{ID: uuid.New(), UserID: uid, City: "NYC"}

	mockUser.createAddressFunc = func(ctx context.Context, userID uuid.UUID, req *model.CreateAddressRequest) (*model.Address, error) {
		assert.Equal(t, uid, userID)
		assert.Equal(t, "123 Main St", req.AddressLine1)
		assert.Equal(t, "NYC", req.City)
		return addr, nil
	}

	reqBody := map[string]interface{}{
		"address_line1": "123 Main St",
		"city":          "NYC",
		"postal_code":   "10001",
		"country":       "US",
	}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/customers/me/addresses", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, res.StatusCode)
}

func TestCustomerSelfHandler_CreateAddress_ValidationError(t *testing.T) {
	_, app, mockUser, _, _, _, _ := setupCustomerSelfHandlerTest(t)

	mockUser.createAddressFunc = func(ctx context.Context, userID uuid.UUID, req *model.CreateAddressRequest) (*model.Address, error) {
		return nil, errors.New("address_line1, city, postal_code and country are required")
	}

	reqBody := map[string]interface{}{
		"address_line1": "",
		"city":          "NYC",
		"postal_code":   "10001",
		"country":       "US",
	}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/customers/me/addresses", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, res.StatusCode)
}

func TestCustomerSelfHandler_UpdateAddress(t *testing.T) {
	_, app, mockUser, _, _, _, _ := setupCustomerSelfHandlerTest(t)

	uid := uuid.MustParse("11111111-2222-3333-4444-555555555555")
	addrID := uuid.New()
	addr := &model.Address{ID: addrID, UserID: uid, City: "LA"}

	mockUser.getAddressByIDFunc = func(ctx context.Context, userID, addressID uuid.UUID) (*model.Address, error) {
		assert.Equal(t, uid, userID)
		assert.Equal(t, addrID, addressID)
		return &model.Address{ID: addrID, UserID: uid, City: "NYC"}, nil
	}
	mockUser.updateAddressFunc = func(ctx context.Context, userID, addressID uuid.UUID, req *model.UpdateAddressRequest) (*model.Address, error) {
		assert.Equal(t, uid, userID)
		assert.Equal(t, addrID, addressID)
		return addr, nil
	}

	reqBody := map[string]interface{}{"city": "LA"}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPut, "/customers/me/addresses/"+addrID.String(), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)
}

func TestCustomerSelfHandler_UpdateAddress_NotFound(t *testing.T) {
	_, app, mockUser, _, _, _, _ := setupCustomerSelfHandlerTest(t)

	addrID := uuid.New()

	mockUser.updateAddressFunc = func(ctx context.Context, userID, addressID uuid.UUID, req *model.UpdateAddressRequest) (*model.Address, error) {
		return nil, model.ErrAddressNotFound
	}

	reqBody := map[string]interface{}{"city": "LA"}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPut, "/customers/me/addresses/"+addrID.String(), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, res.StatusCode)
}

func TestCustomerSelfHandler_SetDefaultAddress(t *testing.T) {
	_, app, mockUser, _, _, _, _ := setupCustomerSelfHandlerTest(t)

	uid := uuid.MustParse("11111111-2222-3333-4444-555555555555")
	addrID := uuid.New()

	mockUser.setDefaultAddressFunc = func(ctx context.Context, userID, addressID uuid.UUID) error {
		assert.Equal(t, uid, userID)
		assert.Equal(t, addrID, addressID)
		return nil
	}

	req := httptest.NewRequest(http.MethodPut, "/customers/me/addresses/"+addrID.String()+"/set-default", nil)
	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)

	var result map[string]interface{}
	err = json.NewDecoder(res.Body).Decode(&result)
	require.NoError(t, err)
	assert.Equal(t, "default address set", result["message"])
}

func TestCustomerSelfHandler_DeleteAddress(t *testing.T) {
	_, app, mockUser, _, _, _, _ := setupCustomerSelfHandlerTest(t)

	uid := uuid.MustParse("11111111-2222-3333-4444-555555555555")
	addrID := uuid.New()

	mockUser.deleteAddressFunc = func(ctx context.Context, userID, addressID uuid.UUID) error {
		assert.Equal(t, uid, userID)
		assert.Equal(t, addrID, addressID)
		return nil
	}

	req := httptest.NewRequest(http.MethodDelete, "/customers/me/addresses/"+addrID.String(), nil)
	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)

	var result map[string]interface{}
	err = json.NewDecoder(res.Body).Decode(&result)
	require.NoError(t, err)
	assert.Equal(t, "address deleted", result["message"])
}

func TestCustomerSelfHandler_GetDataExport(t *testing.T) {
	_, app, mockUser, _, _, _, _ := setupCustomerSelfHandlerTest(t)

	uid := uuid.MustParse("11111111-2222-3333-4444-555555555555")
	data := map[string]interface{}{"user": map[string]string{"email": "test@example.com"}}

	mockUser.getUserDataForExportFunc = func(ctx context.Context, userID uuid.UUID) (map[string]interface{}, error) {
		assert.Equal(t, uid, userID)
		return data, nil
	}

	req := httptest.NewRequest(http.MethodGet, "/customers/me/data-export", nil)
	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)

	var result map[string]interface{}
	err = json.NewDecoder(res.Body).Decode(&result)
	require.NoError(t, err)
	assert.Equal(t, "test@example.com", result["user"].(map[string]interface{})["email"])
}

func TestCustomerSelfHandler_DeleteAccount(t *testing.T) {
	_, app, mockUser, _, _, _, _ := setupCustomerSelfHandlerTest(t)

	uid := uuid.MustParse("11111111-2222-3333-4444-555555555555")

	mockUser.eraseUserDataFunc = func(ctx context.Context, userID uuid.UUID) error {
		assert.Equal(t, uid, userID)
		return nil
	}

	req := httptest.NewRequest(http.MethodDelete, "/customers/me/data", nil)
	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)

	var result map[string]interface{}
	err = json.NewDecoder(res.Body).Decode(&result)
	require.NoError(t, err)
	assert.Equal(t, "account deleted", result["message"])
}

func TestCustomerSelfHandler_ApplyReferral(t *testing.T) {
	_, app, _, _, mockReferral, _, _ := setupCustomerSelfHandlerTest(t)

	uid := uuid.MustParse("11111111-2222-3333-4444-555555555555")

	mockReferral.initializeNewCustomerFunc = func(ctx context.Context, userID uuid.UUID, referralCode string) error {
		assert.Equal(t, uid, userID)
		assert.Equal(t, "REF123", referralCode)
		return nil
	}

	reqBody := map[string]interface{}{"code": "REF123"}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/referral/apply", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)

	var result map[string]interface{}
	err = json.NewDecoder(res.Body).Decode(&result)
	require.NoError(t, err)
	assert.Equal(t, "referral applied", result["message"])
}

func TestCustomerSelfHandler_GenerateReferralCode(t *testing.T) {
	_, app, _, _, mockReferral, _, _ := setupCustomerSelfHandlerTest(t)

	uid := uuid.MustParse("11111111-2222-3333-4444-555555555555")
	stats := &model.ReferralStats{Code: "GEN123", TotalReferrals: 3, TotalEarnings: 50.0}

	mockReferral.getReferralStatsFunc = func(ctx context.Context, userID uuid.UUID) (*model.ReferralStats, error) {
		assert.Equal(t, uid, userID)
		return stats, nil
	}

	req := httptest.NewRequest(http.MethodPost, "/referrals/generate", nil)
	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)

	var result map[string]interface{}
	err = json.NewDecoder(res.Body).Decode(&result)
	require.NoError(t, err)
	assert.Equal(t, "GEN123", result["code"])
}

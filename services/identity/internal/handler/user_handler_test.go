package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/bhukkad/identity/internal/model"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockUserServiceForUserHandler struct {
	listUsersFunc                func(ctx context.Context, offset, limit int) ([]*model.User, int, error)
	getUserByIDFunc              func(ctx context.Context, id string) (*model.User, error)
	verifyUserFunc               func(ctx context.Context, id string) error
	activateUserFunc             func(ctx context.Context, id string) error
	deactivateUserFunc           func(ctx context.Context, id string) error
	eraseUserFunc                func(ctx context.Context, id string) error
	createAddressFunc            func(ctx context.Context, userID uuid.UUID, req *model.CreateAddressRequest) (*model.Address, error)
	getAddressesFunc             func(ctx context.Context, userID uuid.UUID) ([]*model.Address, error)
	getAddressByIDFunc           func(ctx context.Context, userID, addressID uuid.UUID) (*model.Address, error)
	updateAddressFunc            func(ctx context.Context, userID, addressID uuid.UUID, req *model.UpdateAddressRequest) (*model.Address, error)
	deleteAddressFunc            func(ctx context.Context, userID, addressID uuid.UUID) error
	setDefaultAddressFunc        func(ctx context.Context, userID, addressID uuid.UUID) error
	addFavoriteFunc              func(ctx context.Context, userID, restaurantID uuid.UUID) error
	removeFavoriteFunc           func(ctx context.Context, userID, restaurantID uuid.UUID) error
	getFavoritesFunc             func(ctx context.Context, userID uuid.UUID) ([]*model.Favorite, error)
	isFavoriteFunc               func(ctx context.Context, userID, restaurantID uuid.UUID) (bool, error)
	createDeviceTokenFunc        func(ctx context.Context, userID uuid.UUID, token, platform string) (*model.DeviceToken, error)
	getDeviceTokensFunc          func(ctx context.Context, userID uuid.UUID) ([]*model.DeviceToken, error)
	deactivateDeviceTokenFunc    func(ctx context.Context, userID uuid.UUID, token string) error
	deleteDeviceTokenFunc        func(ctx context.Context, userID uuid.UUID, token string) error
	getNotificationPreferencesFunc func(ctx context.Context, userID uuid.UUID) (*model.NotificationPreferences, error)
	updateNotificationPreferencesFunc func(ctx context.Context, userID uuid.UUID, prefs *model.NotificationPreferences) error
	getUserDataForExportFunc     func(ctx context.Context, userID uuid.UUID) (map[string]interface{}, error)
	eraseUserDataFunc            func(ctx context.Context, userID uuid.UUID) error
	updateUserProfileFunc        func(ctx context.Context, userID uuid.UUID, firstName, lastName, phone string) error
	getUserBigIntIDFunc          func(ctx context.Context, userID uuid.UUID) (int64, error)
}

func (m *mockUserServiceForUserHandler) ListUsers(ctx context.Context, offset, limit int) ([]*model.User, int, error) {
	if m.listUsersFunc != nil {
		return m.listUsersFunc(ctx, offset, limit)
	}
	return nil, 0, nil
}

func (m *mockUserServiceForUserHandler) GetUserByID(ctx context.Context, id string) (*model.User, error) {
	if m.getUserByIDFunc != nil {
		return m.getUserByIDFunc(ctx, id)
	}
	return nil, nil
}

func (m *mockUserServiceForUserHandler) VerifyUser(ctx context.Context, id string) error {
	if m.verifyUserFunc != nil {
		return m.verifyUserFunc(ctx, id)
	}
	return nil
}

func (m *mockUserServiceForUserHandler) ActivateUser(ctx context.Context, id string) error {
	if m.activateUserFunc != nil {
		return m.activateUserFunc(ctx, id)
	}
	return nil
}

func (m *mockUserServiceForUserHandler) DeactivateUser(ctx context.Context, id string) error {
	if m.deactivateUserFunc != nil {
		return m.deactivateUserFunc(ctx, id)
	}
	return nil
}

func (m *mockUserServiceForUserHandler) EraseUser(ctx context.Context, id string) error {
	if m.eraseUserFunc != nil {
		return m.eraseUserFunc(ctx, id)
	}
	return nil
}

func (m *mockUserServiceForUserHandler) CreateAddress(ctx context.Context, userID uuid.UUID, req *model.CreateAddressRequest) (*model.Address, error) {
	if m.createAddressFunc != nil {
		return m.createAddressFunc(ctx, userID, req)
	}
	return nil, nil
}

func (m *mockUserServiceForUserHandler) GetAddresses(ctx context.Context, userID uuid.UUID) ([]*model.Address, error) {
	if m.getAddressesFunc != nil {
		return m.getAddressesFunc(ctx, userID)
	}
	return nil, nil
}

func (m *mockUserServiceForUserHandler) GetAddressByID(ctx context.Context, userID, addressID uuid.UUID) (*model.Address, error) {
	if m.getAddressByIDFunc != nil {
		return m.getAddressByIDFunc(ctx, userID, addressID)
	}
	return nil, nil
}

func (m *mockUserServiceForUserHandler) UpdateAddress(ctx context.Context, userID, addressID uuid.UUID, req *model.UpdateAddressRequest) (*model.Address, error) {
	if m.updateAddressFunc != nil {
		return m.updateAddressFunc(ctx, userID, addressID, req)
	}
	return nil, nil
}

func (m *mockUserServiceForUserHandler) DeleteAddress(ctx context.Context, userID, addressID uuid.UUID) error {
	if m.deleteAddressFunc != nil {
		return m.deleteAddressFunc(ctx, userID, addressID)
	}
	return nil
}

func (m *mockUserServiceForUserHandler) SetDefaultAddress(ctx context.Context, userID, addressID uuid.UUID) error {
	if m.setDefaultAddressFunc != nil {
		return m.setDefaultAddressFunc(ctx, userID, addressID)
	}
	return nil
}

func (m *mockUserServiceForUserHandler) AddFavorite(ctx context.Context, userID, restaurantID uuid.UUID) error {
	if m.addFavoriteFunc != nil {
		return m.addFavoriteFunc(ctx, userID, restaurantID)
	}
	return nil
}

func (m *mockUserServiceForUserHandler) RemoveFavorite(ctx context.Context, userID, restaurantID uuid.UUID) error {
	if m.removeFavoriteFunc != nil {
		return m.removeFavoriteFunc(ctx, userID, restaurantID)
	}
	return nil
}

func (m *mockUserServiceForUserHandler) GetFavorites(ctx context.Context, userID uuid.UUID) ([]*model.Favorite, error) {
	if m.getFavoritesFunc != nil {
		return m.getFavoritesFunc(ctx, userID)
	}
	return nil, nil
}

func (m *mockUserServiceForUserHandler) IsFavorite(ctx context.Context, userID, restaurantID uuid.UUID) (bool, error) {
	if m.isFavoriteFunc != nil {
		return m.isFavoriteFunc(ctx, userID, restaurantID)
	}
	return false, nil
}

func (m *mockUserServiceForUserHandler) CreateDeviceToken(ctx context.Context, userID uuid.UUID, token, platform string) (*model.DeviceToken, error) {
	if m.createDeviceTokenFunc != nil {
		return m.createDeviceTokenFunc(ctx, userID, token, platform)
	}
	return nil, nil
}

func (m *mockUserServiceForUserHandler) GetDeviceTokens(ctx context.Context, userID uuid.UUID) ([]*model.DeviceToken, error) {
	if m.getDeviceTokensFunc != nil {
		return m.getDeviceTokensFunc(ctx, userID)
	}
	return nil, nil
}

func (m *mockUserServiceForUserHandler) DeactivateDeviceToken(ctx context.Context, userID uuid.UUID, token string) error {
	if m.deactivateDeviceTokenFunc != nil {
		return m.deactivateDeviceTokenFunc(ctx, userID, token)
	}
	return nil
}

func (m *mockUserServiceForUserHandler) DeleteDeviceToken(ctx context.Context, userID uuid.UUID, token string) error {
	if m.deleteDeviceTokenFunc != nil {
		return m.deleteDeviceTokenFunc(ctx, userID, token)
	}
	return nil
}

func (m *mockUserServiceForUserHandler) GetNotificationPreferences(ctx context.Context, userID uuid.UUID) (*model.NotificationPreferences, error) {
	if m.getNotificationPreferencesFunc != nil {
		return m.getNotificationPreferencesFunc(ctx, userID)
	}
	return nil, nil
}

func (m *mockUserServiceForUserHandler) UpdateNotificationPreferences(ctx context.Context, userID uuid.UUID, prefs *model.NotificationPreferences) error {
	if m.updateNotificationPreferencesFunc != nil {
		return m.updateNotificationPreferencesFunc(ctx, userID, prefs)
	}
	return nil
}

func (m *mockUserServiceForUserHandler) GetUserDataForExport(ctx context.Context, userID uuid.UUID) (map[string]interface{}, error) {
	if m.getUserDataForExportFunc != nil {
		return m.getUserDataForExportFunc(ctx, userID)
	}
	return nil, nil
}

func (m *mockUserServiceForUserHandler) EraseUserData(ctx context.Context, userID uuid.UUID) error {
	if m.eraseUserDataFunc != nil {
		return m.eraseUserDataFunc(ctx, userID)
	}
	return nil
}

func (m *mockUserServiceForUserHandler) UpdateUserProfile(ctx context.Context, userID uuid.UUID, firstName, lastName, phone string) error {
	if m.updateUserProfileFunc != nil {
		return m.updateUserProfileFunc(ctx, userID, firstName, lastName, phone)
	}
	return nil
}

func (m *mockUserServiceForUserHandler) GetUserBigIntID(ctx context.Context, userID uuid.UUID) (int64, error) {
	if m.getUserBigIntIDFunc != nil {
		return m.getUserBigIntIDFunc(ctx, userID)
	}
	return 0, nil
}

func setupUserHandlerTest(t *testing.T) (*UserHandler, *fiber.App, *mockUserServiceForUserHandler) {
	mockUser := &mockUserServiceForUserHandler{}
	handler := NewUserHandler(mockUser)

	app := fiber.New()

	admin := app.Group("/internal/admin")
	admin.Get("/users", handler.ListUsers)
	admin.Get("/users/:userId", handler.GetUserByID)
	admin.Put("/users/:userId/verify", handler.VerifyUser)
	admin.Put("/users/:userId/activate", handler.ActivateUser)
	admin.Put("/users/:userId/deactivate", handler.DeactivateUser)
	admin.Post("/users/:userId/erase", handler.EraseUser)

	internal := app.Group("/internal")
	internal.Post("/verify", handler.VerifyInternal)

	return handler, app, mockUser
}

func TestUserHandler_ListUsers(t *testing.T) {
	_, app, mockUser := setupUserHandlerTest(t)

	uid := uuid.New()
	users := []*model.User{
		{ID: uid, Email: "test@example.com", FirstName: "John", LastName: "Doe", Roles: []string{"customer"}},
	}

	mockUser.listUsersFunc = func(ctx context.Context, offset, limit int) ([]*model.User, int, error) {
		assert.Equal(t, 0, offset)
		assert.Equal(t, 20, limit)
		return users, 1, nil
	}

	req := httptest.NewRequest(http.MethodGet, "/internal/admin/users", nil)
	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)

	var result map[string]interface{}
	err = json.NewDecoder(res.Body).Decode(&result)
	require.NoError(t, err)
	assert.Equal(t, float64(1), result["total"])
	assert.Len(t, result["data"].([]interface{}), 1)
}

func TestUserHandler_ListUsers_InvalidParams(t *testing.T) {
	_, app, mockUser := setupUserHandlerTest(t)

	mockUser.listUsersFunc = func(ctx context.Context, offset, limit int) ([]*model.User, int, error) {
		assert.Equal(t, 0, offset)
		assert.Equal(t, 20, limit)
		return []*model.User{}, 0, nil
	}

	req := httptest.NewRequest(http.MethodGet, "/internal/admin/users?offset=-5&limit=500", nil)
	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)
}

func TestUserHandler_GetUserByID(t *testing.T) {
	_, app, mockUser := setupUserHandlerTest(t)

	uid := uuid.New()
	user := &model.User{ID: uid, Email: "test@example.com", FirstName: "John", LastName: "Doe"}

	mockUser.getUserByIDFunc = func(ctx context.Context, id string) (*model.User, error) {
		assert.Equal(t, uid.String(), id)
		return user, nil
	}

	req := httptest.NewRequest(http.MethodGet, "/internal/admin/users/"+uid.String(), nil)
	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)

	var result model.User
	err = json.NewDecoder(res.Body).Decode(&result)
	require.NoError(t, err)
	assert.Equal(t, uid.String(), result.ID.String())
}

func TestUserHandler_GetUserByID_NotFound(t *testing.T) {
	_, app, mockUser := setupUserHandlerTest(t)

	mockUser.getUserByIDFunc = func(ctx context.Context, id string) (*model.User, error) {
		return nil, assert.AnError
	}

	uid := uuid.New()
	req := httptest.NewRequest(http.MethodGet, "/internal/admin/users/"+uid.String(), nil)
	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, res.StatusCode)
}

func TestUserHandler_VerifyUser(t *testing.T) {
	_, app, mockUser := setupUserHandlerTest(t)

	uid := uuid.New()
	mockUser.verifyUserFunc = func(ctx context.Context, id string) error {
		assert.Equal(t, uid.String(), id)
		return nil
	}

	req := httptest.NewRequest(http.MethodPut, "/internal/admin/users/"+uid.String()+"/verify", nil)
	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)

	var result map[string]interface{}
	err = json.NewDecoder(res.Body).Decode(&result)
	require.NoError(t, err)
	assert.Equal(t, "user verified", result["message"])
}

func TestUserHandler_ActivateUser(t *testing.T) {
	_, app, mockUser := setupUserHandlerTest(t)

	uid := uuid.New()
	mockUser.activateUserFunc = func(ctx context.Context, id string) error {
		assert.Equal(t, uid.String(), id)
		return nil
	}

	req := httptest.NewRequest(http.MethodPut, "/internal/admin/users/"+uid.String()+"/activate", nil)
	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)

	var result map[string]interface{}
	err = json.NewDecoder(res.Body).Decode(&result)
	require.NoError(t, err)
	assert.Equal(t, "user activated", result["message"])
}

func TestUserHandler_DeactivateUser(t *testing.T) {
	_, app, mockUser := setupUserHandlerTest(t)

	uid := uuid.New()
	mockUser.deactivateUserFunc = func(ctx context.Context, id string) error {
		assert.Equal(t, uid.String(), id)
		return nil
	}

	req := httptest.NewRequest(http.MethodPut, "/internal/admin/users/"+uid.String()+"/deactivate", nil)
	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)

	var result map[string]interface{}
	err = json.NewDecoder(res.Body).Decode(&result)
	require.NoError(t, err)
	assert.Equal(t, "user deactivated", result["message"])
}

func TestUserHandler_EraseUser(t *testing.T) {
	_, app, mockUser := setupUserHandlerTest(t)

	uid := uuid.New()
	mockUser.eraseUserFunc = func(ctx context.Context, id string) error {
		assert.Equal(t, uid.String(), id)
		return nil
	}

	req := httptest.NewRequest(http.MethodPost, "/internal/admin/users/"+uid.String()+"/erase", nil)
	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)

	var result map[string]interface{}
	err = json.NewDecoder(res.Body).Decode(&result)
	require.NoError(t, err)
	assert.Equal(t, "user erased", result["message"])
}

func TestUserHandler_EraseUser_InvalidID(t *testing.T) {
	_, app, _ := setupUserHandlerTest(t)

	req := httptest.NewRequest(http.MethodPost, "/internal/admin/users/not-a-uuid/erase", nil)
	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, res.StatusCode)
}

func TestUserHandler_VerifyInternal(t *testing.T) {
	_, app, mockUser := setupUserHandlerTest(t)

	uid := uuid.New()
	user := &model.User{ID: uid, Email: "test@example.com", Roles: []string{"customer"}}

	mockUser.getUserByIDFunc = func(ctx context.Context, id string) (*model.User, error) {
		assert.Equal(t, uid.String(), id)
		return user, nil
	}

	reqBody := map[string]interface{}{
		"user_id":       uid.String(),
		"expected_role": "customer",
	}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/internal/verify", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)

	var result map[string]interface{}
	err = json.NewDecoder(res.Body).Decode(&result)
	require.NoError(t, err)
	assert.Equal(t, true, result["valid"])
	assert.Equal(t, uid.String(), result["user_id"])
}

func TestUserHandler_VerifyInternal_RoleMismatch(t *testing.T) {
	_, app, mockUser := setupUserHandlerTest(t)

	uid := uuid.New()
	user := &model.User{ID: uid, Email: "test@example.com", Roles: []string{"customer"}}

	mockUser.getUserByIDFunc = func(ctx context.Context, id string) (*model.User, error) {
		assert.Equal(t, uid.String(), id)
		return user, nil
	}

	reqBody := map[string]interface{}{
		"user_id":       uid.String(),
		"expected_role": "admin",
	}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/internal/verify", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusForbidden, res.StatusCode)
}

func TestUserHandler_VerifyInternal_MissingUserID(t *testing.T) {
	_, app, _ := setupUserHandlerTest(t)

	reqBody := map[string]interface{}{
		"expected_role": "customer",
	}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/internal/verify", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, res.StatusCode)
}

func TestUserHandler_VerifyInternal_UserNotFound(t *testing.T) {
	_, app, mockUser := setupUserHandlerTest(t)

	mockUser.getUserByIDFunc = func(ctx context.Context, id string) (*model.User, error) {
		return nil, assert.AnError
	}

	reqBody := map[string]interface{}{
		"user_id": "non-existent",
	}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/internal/verify", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, res.StatusCode)
}

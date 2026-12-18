package user

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/bhukkad/admin/internal/mocks"
	"github.com/bhukkad/admin/internal/model"
	"github.com/bhukkad/admin/internal/testutil"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"golang.org/x/crypto/bcrypt"
)

func createTestUser(t *testing.T) *model.AdminUser {
	password := "testpassword123"
	hash, _ := bcrypt.GenerateFromPassword([]byte(password), 12)
	return &model.AdminUser{
		ID:           uuid.New(),
		Email:        "admin@test.com",
		Username:     "testadmin",
		PasswordHash: string(hash),
		FirstName:    "Test",
		LastName:     "Admin",
		Role:         "admin",
		Permissions:  []string{"read", "write"},
		IsActive:     true,
	}
}

func TestUserHandler_CreateAdminUser_Success(t *testing.T) {
	user := createTestUser(t)

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("CreateAdminUser", mock.Anything, user.Email, user.Username, "testpassword123", user.FirstName, user.LastName, user.Role, user.Permissions).Return(user, nil)

	handler := NewUserHandler(mockSvc, nil, &testutil.MockHandlerTracer{})

	app := fiber.New()
	app.Post("/admin/users", handler.CreateAdminUser)

	body := `{"email":"` + user.Email + `","username":"` + user.Username + `","password":"testpassword123","first_name":"` + user.FirstName + `","last_name":"` + user.LastName + `","role":"` + user.Role + `","permissions":["read","write"]}`
	req := httptest.NewRequest(http.MethodPost, "/admin/users", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestUserHandler_CreateAdminUser_InvalidBody(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	handler := NewUserHandler(mockSvc, nil, &testutil.MockHandlerTracer{})

	app := fiber.New()
	app.Post("/admin/users", handler.CreateAdminUser)

	req := httptest.NewRequest(http.MethodPost, "/admin/users", strings.NewReader(`{invalid json`))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestUserHandler_CreateAdminUser_ServiceError(t *testing.T) {
	user := createTestUser(t)

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("CreateAdminUser", mock.Anything, mock.AnythingOfType("string"), mock.AnythingOfType("string"), mock.AnythingOfType("string"), mock.AnythingOfType("string"), mock.AnythingOfType("string"), mock.AnythingOfType("string"), mock.AnythingOfType("[]string")).Return((*model.AdminUser)(nil), assert.AnError)

	handler := NewUserHandler(mockSvc, nil, &testutil.MockHandlerTracer{})

	app := fiber.New()
	app.Post("/admin/users", handler.CreateAdminUser)

	body := `{"email":"` + user.Email + `","username":"` + user.Username + `","password":"testpassword123","first_name":"` + user.FirstName + `","last_name":"` + user.LastName + `","role":"` + user.Role + `","permissions":["read","write"]}`
	req := httptest.NewRequest(http.MethodPost, "/admin/users", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestUserHandler_ListAdminUsers_Success(t *testing.T) {
	users := []*model.AdminUser{
		{ID: uuid.New(), Email: "user1@test.com", Username: "user1", Role: "admin", IsActive: true},
		{ID: uuid.New(), Email: "user2@test.com", Username: "user2", Role: "moderator", IsActive: true},
	}

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("ListAdminUsers", mock.Anything, mock.AnythingOfType("model.AdminUserFilter")).Return(users, int64(2), nil)

	handler := NewUserHandler(mockSvc, nil, &testutil.MockHandlerTracer{})

	app := fiber.New()
	app.Get("/admin/users", handler.ListAdminUsers)

	req := httptest.NewRequest(http.MethodGet, "/admin/users?page=1&page_size=20", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestUserHandler_ListAdminUsers_WithFilters(t *testing.T) {
	users := []*model.AdminUser{
		{ID: uuid.New(), Email: "admin1@test.com", Username: "admin1", Role: "admin", IsActive: true},
	}

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("ListAdminUsers", mock.Anything, mock.MatchedBy(func(f model.AdminUserFilter) bool {
		return f.Role != nil && *f.Role == "admin" && f.IsActive != nil && *f.IsActive == true
	})).Return(users, int64(1), nil)

	handler := NewUserHandler(mockSvc, nil, &testutil.MockHandlerTracer{})

	app := fiber.New()
	app.Get("/admin/users", handler.ListAdminUsers)

	req := httptest.NewRequest(http.MethodGet, "/admin/users?role=admin&is_active=true&page=1&page_size=20", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestUserHandler_GetAdminUser_Success(t *testing.T) {
	user := createTestUser(t)

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetAdminUserByID", mock.Anything, user.ID).Return(user, nil)

	handler := NewUserHandler(mockSvc, nil, &testutil.MockHandlerTracer{})

	app := fiber.New()
	app.Get("/admin/users/:id", handler.GetAdminUser)

	req := httptest.NewRequest(http.MethodGet, "/admin/users/"+user.ID.String(), nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestUserHandler_GetAdminUser_NotFound(t *testing.T) {
	id := uuid.New()

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetAdminUserByID", mock.Anything, id).Return((*model.AdminUser)(nil), nil)

	handler := NewUserHandler(mockSvc, nil, &testutil.MockHandlerTracer{})

	app := fiber.New()
	app.Get("/admin/users/:id", handler.GetAdminUser)

	req := httptest.NewRequest(http.MethodGet, "/admin/users/"+id.String(), nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestUserHandler_GetAdminUser_InvalidID(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	handler := NewUserHandler(mockSvc, nil, &testutil.MockHandlerTracer{})

	app := fiber.New()
	app.Get("/admin/users/:id", handler.GetAdminUser)

	req := httptest.NewRequest(http.MethodGet, "/admin/users/not-a-uuid", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestUserHandler_UpdateAdminUser_Success(t *testing.T) {
	user := createTestUser(t)

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("UpdateAdminUser", mock.Anything, mock.MatchedBy(func(u *model.AdminUser) bool {
		return u.ID == user.ID && u.Email == "updated@test.com"
	})).Return(nil)

	handler := NewUserHandler(mockSvc, nil, &testutil.MockHandlerTracer{})

	app := fiber.New()
	app.Put("/admin/users/:id", handler.UpdateAdminUser)

	body := `{"email":"updated@test.com","username":"updated","first_name":"Updated","last_name":"User","role":"admin","permissions":["read"]}`
	req := httptest.NewRequest(http.MethodPut, "/admin/users/"+user.ID.String(), strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestUserHandler_DeleteAdminUser_Success(t *testing.T) {
	id := uuid.New()

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("DeleteAdminUser", mock.Anything, id).Return(nil)

	handler := NewUserHandler(mockSvc, nil, &testutil.MockHandlerTracer{})

	app := fiber.New()
	app.Delete("/admin/users/:id", handler.DeleteAdminUser)

	req := httptest.NewRequest(http.MethodDelete, "/admin/users/"+id.String(), nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestUserHandler_ActivateUser_Success(t *testing.T) {
	id := uuid.New()

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("ActivateUser", mock.Anything, id).Return(nil)

	handler := NewUserHandler(mockSvc, nil, &testutil.MockHandlerTracer{})

	app := fiber.New()
	app.Put("/admin/users/:id/activate", handler.ActivateUser)

	req := httptest.NewRequest(http.MethodPut, "/admin/users/"+id.String()+"/activate", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestUserHandler_DeactivateUser_Success(t *testing.T) {
	id := uuid.New()

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("DeactivateUser", mock.Anything, id).Return(nil)

	handler := NewUserHandler(mockSvc, nil, &testutil.MockHandlerTracer{})

	app := fiber.New()
	app.Put("/admin/users/:id/deactivate", handler.DeactivateUser)

	req := httptest.NewRequest(http.MethodPut, "/admin/users/"+id.String()+"/deactivate", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestUserHandler_EraseUser_Success(t *testing.T) {
	id := uuid.New()

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("EraseUser", mock.Anything, id).Return(nil)

	handler := NewUserHandler(mockSvc, nil, &testutil.MockHandlerTracer{})

	app := fiber.New()
	app.Post("/admin/users/:id/erase", handler.EraseUser)

	req := httptest.NewRequest(http.MethodPost, "/admin/users/"+id.String()+"/erase", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestUserHandler_VerifyOwner_Success(t *testing.T) {
	id := uuid.New()

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("VerifyOwner", mock.Anything, id).Return(nil)

	handler := NewUserHandler(mockSvc, nil, &testutil.MockHandlerTracer{})

	app := fiber.New()
	app.Put("/admin/owners/:userId/verify", handler.VerifyOwner)

	req := httptest.NewRequest(http.MethodPut, "/admin/owners/"+id.String()+"/verify", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestUserHandler_VerifyAgent_Success(t *testing.T) {
	id := uuid.New()

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("VerifyAgent", mock.Anything, id).Return(nil)

	handler := NewUserHandler(mockSvc, nil, &testutil.MockHandlerTracer{})

	app := fiber.New()
	app.Put("/admin/agents/:userId/verify", handler.VerifyAgent)

	req := httptest.NewRequest(http.MethodPut, "/admin/agents/"+id.String()+"/verify", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestUserHandler_RegisterRoutes(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	handler := NewUserHandler(mockSvc, nil, &testutil.MockHandlerTracer{})

	app := fiber.New()
	handler.RegisterRoutes(app)

	routes := app.GetRoutes()
	assert.Greater(t, len(routes), 0)

	expectedRoutes := map[string][]string{
		"/admin/users":                 {"POST", "GET"},
		"/admin/users/:id":             {"GET", "PUT", "DELETE"},
		"/admin/users/:id/activate":    {"PUT"},
		"/admin/users/:id/deactivate":  {"PUT"},
		"/admin/users/:id/erase":       {"POST"},
		"/admin/owners/:userId/verify": {"PUT"},
		"/admin/agents/:userId/verify": {"PUT"},
	}

	found := make(map[string]bool)
	for _, r := range routes {
		key := r.Path + "|" + r.Method
		found[key] = true
	}

	for path, methods := range expectedRoutes {
		for _, method := range methods {
			key := path + "|" + method
			assert.True(t, found[key], "Route %s %s not found", method, path)
		}
	}
}

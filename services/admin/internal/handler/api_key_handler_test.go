package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/bhukkad/admin/internal/mocks"
	"github.com/bhukkad/admin/internal/model"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.opentelemetry.io/otel/trace"
)

func TestApiKeyHandler_ListAPIKeys_Success(t *testing.T) {
	keys := []*model.APIKey{
		{ID: uuid.New(), Name: "Key 1", Prefix: "bhk_1", Permissions: []string{"read"}, CreatedAt: time.Now()},
		{ID: uuid.New(), Name: "Key 2", Prefix: "bhk_2", Permissions: []string{"read", "write"}, CreatedAt: time.Now()},
	}

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("ListAPIKeys", mock.Anything, mock.AnythingOfType("model.APIKeyFilter")).Return(keys, int64(2), nil)

	handler := NewApiKeyHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Get("/api-keys", handler.ListAPIKeys)

	req := httptest.NewRequest(http.MethodGet, "/api-keys?page=1&page_size=50", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestApiKeyHandler_CreateAPIKey_Success(t *testing.T) {
	key := &model.APIKey{
		ID:           uuid.New(),
		Name:         "New Key",
		Prefix:       "bhk_new",
		PlaintextKey: "bhk_new_abcdef123456",
		Permissions:  []string{"read", "write"},
	}

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("CreateAPIKey", mock.Anything, mock.MatchedBy(func(r *model.APIKeyRequest) bool {
		return r.Name == "New Key" && len(r.Permissions) == 2
	})).Return(key, nil)

	handler := NewApiKeyHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Post("/api-keys", handler.CreateAPIKey)

	body := `{"name":"New Key","permissions":["read","write"]}`
	req := httptest.NewRequest(http.MethodPost, "/api-keys", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestApiKeyHandler_ValidateAPIKey_Success(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("ValidateAPIKey", mock.Anything, "bhk_test_abcdef123456").Return(true, nil)

	handler := NewApiKeyHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Get("/api-keys/validate", handler.ValidateAPIKey)

	req := httptest.NewRequest(http.MethodGet, "/api-keys/validate?key=bhk_test_abcdef123456", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestApiKeyHandler_ValidateAPIKey_MissingKey(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	handler := NewApiKeyHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Get("/api-keys/validate", handler.ValidateAPIKey)

	req := httptest.NewRequest(http.MethodGet, "/api-keys/validate", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestApiKeyHandler_ValidateAPIKey_Invalid(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("ValidateAPIKey", mock.Anything, "invalid_key").Return(false, nil)

	handler := NewApiKeyHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Get("/api-keys/validate", handler.ValidateAPIKey)

	req := httptest.NewRequest(http.MethodGet, "/api-keys/validate?key=invalid_key", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestApiKeyHandler_RegisterRoutes(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	handler := NewApiKeyHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	handler.RegisterRoutes(app)

	routes := app.GetRoutes()
	assert.Greater(t, len(routes), 0)

	expectedRoutes := map[string][]string{
		"/api-keys/":          {"GET", "POST"},
		"/api-keys/validate":  {"GET"},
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
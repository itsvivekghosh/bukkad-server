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

func TestFeatureFlagHandler_ListFeatureFlags_Success(t *testing.T) {
	flags := []*model.FeatureFlag{
		{ID: uuid.New(), Key: "flag1", Name: "Flag 1", Enabled: true, CreatedAt: time.Now()},
		{ID: uuid.New(), Key: "flag2", Name: "Flag 2", Enabled: false, CreatedAt: time.Now()},
	}

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetFeatureFlags", mock.Anything, mock.AnythingOfType("model.AdminSearchFilter")).Return(flags, int64(2), nil)

	handler := NewFeatureFlagHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Get("/feature-flags", handler.ListFeatureFlags)

	req := httptest.NewRequest(http.MethodGet, "/feature-flags?page=1&page_size=50", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestFeatureFlagHandler_ListFeatureFlags_Error(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetFeatureFlags", mock.Anything, mock.AnythingOfType("model.AdminSearchFilter")).Return(([]*model.FeatureFlag)(nil), int64(0), assert.AnError)

	handler := NewFeatureFlagHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Get("/feature-flags", handler.ListFeatureFlags)

	req := httptest.NewRequest(http.MethodGet, "/feature-flags?page=1&page_size=50", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestFeatureFlagHandler_GetFeatureFlag_Success(t *testing.T) {
	flag := &model.FeatureFlag{
		ID:          uuid.New(),
		Key:         "test-flag",
		Name:        "Test Flag",
		Description: "Test description",
		Enabled:     true,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetFeatureFlag", mock.Anything, "test-flag").Return(flag, nil)

	handler := NewFeatureFlagHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Get("/feature-flags/:name", handler.GetFeatureFlag)

	req := httptest.NewRequest(http.MethodGet, "/feature-flags/test-flag", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestFeatureFlagHandler_GetFeatureFlag_NotFound(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetFeatureFlag", mock.Anything, "nonexistent").Return((*model.FeatureFlag)(nil), nil)

	handler := NewFeatureFlagHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Get("/feature-flags/:name", handler.GetFeatureFlag)

	req := httptest.NewRequest(http.MethodGet, "/feature-flags/nonexistent", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestFeatureFlagHandler_CreateFeatureFlag_Success(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("CreateFeatureFlag", mock.Anything, mock.MatchedBy(func(f *model.FeatureFlag) bool {
		return f.Key == "new-flag" && f.Name == "New Flag" && f.Enabled == true
	})).Return(nil)

	handler := NewFeatureFlagHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Post("/feature-flags", handler.CreateFeatureFlag)

	body := `{"key":"new-flag","name":"New Flag","description":"New feature flag","enabled":true}`
	req := httptest.NewRequest(http.MethodPost, "/feature-flags", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestFeatureFlagHandler_UpdateFeatureFlag_Success(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("UpdateFeatureFlag", mock.Anything, mock.MatchedBy(func(f *model.FeatureFlag) bool {
		return f.Key == "test-flag" && f.Name == "Updated Flag" && f.Enabled == false
	})).Return(nil)

	handler := NewFeatureFlagHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Put("/feature-flags/:name", handler.UpdateFeatureFlag)

	body := `{"key":"test-flag","name":"Updated Flag","description":"Updated description","enabled":false}`
	req := httptest.NewRequest(http.MethodPut, "/feature-flags/test-flag", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestFeatureFlagHandler_RegisterRoutes(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	handler := NewFeatureFlagHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	handler.RegisterRoutes(app)

	routes := app.GetRoutes()
	assert.Greater(t, len(routes), 0)

	expectedRoutes := map[string][]string{
		"/feature-flags/":      {"GET", "POST"},
		"/feature-flags/:name": {"GET", "PUT"},
		"/flags/":              {"GET"},
		"/flags/:name":         {"GET"},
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
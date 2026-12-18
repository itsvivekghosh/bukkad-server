package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/bhukkad/admin/internal/mocks"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.opentelemetry.io/otel/trace"
)

func TestExperimentHandler_ListExposures_Success(t *testing.T) {
	key := uuid.New().String()
	counts := map[string]int{
		"control":  100,
		"treatment": 95,
	}

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetExperimentExposures", mock.Anything, key).Return(counts, nil)

	handler := NewExperimentHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Get("/experiments/:key/exposures", handler.ListExposures)

	req := httptest.NewRequest(http.MethodGet, "/experiments/"+key+"/exposures", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestExperimentHandler_ListExposures_InvalidKey(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	handler := NewExperimentHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Get("/experiments/:key/exposures", handler.ListExposures)

	req := httptest.NewRequest(http.MethodGet, "/experiments/invalid-uuid/exposures", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestExperimentHandler_ListExposures_ServiceError(t *testing.T) {
	key := uuid.New().String()

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetExperimentExposures", mock.Anything, key).Return(nil, assert.AnError)

	handler := NewExperimentHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Get("/experiments/:key/exposures", handler.ListExposures)

	req := httptest.NewRequest(http.MethodGet, "/experiments/"+key+"/exposures", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestExperimentHandler_ListExposures_NilService(t *testing.T) {
	key := uuid.New().String()

	handler := NewExperimentHandler(nil, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Get("/experiments/:key/exposures", handler.ListExposures)

	req := httptest.NewRequest(http.MethodGet, "/experiments/"+key+"/exposures", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}

func TestExperimentHandler_RegisterRoutes(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	handler := NewExperimentHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	handler.RegisterRoutes(app)

	routes := app.GetRoutes()
	assert.Greater(t, len(routes), 0)

	expectedRoutes := map[string]string{
		"/experiments/:key/exposures": "GET",
	}

	found := make(map[string]bool)
	for _, r := range routes {
		key := r.Path + "|" + r.Method
		found[key] = true
	}

	for path, method := range expectedRoutes {
		key := path + "|" + method
		assert.True(t, found[key], "Route %s %s not found", method, path)
	}
}
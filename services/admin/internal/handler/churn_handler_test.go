package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/bhukkad/admin/internal/mocks"
	"github.com/bhukkad/admin/internal/entity"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.opentelemetry.io/otel/trace"
)

func TestChurnHandler_GetHighRisk_Success(t *testing.T) {
	users := []*entity.ChurnScore{
		{UserID: uuid.New(), Score: 0.9, RiskLevel: "critical"},
		{UserID: uuid.New(), Score: 0.8, RiskLevel: "high"},
	}

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetHighRiskChurn", mock.Anything).Return(users, nil)

	handler := NewChurnHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Get("/churn/high-risk", handler.GetHighRisk)

	req := httptest.NewRequest(http.MethodGet, "/churn/high-risk", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestChurnHandler_GetHighRisk_Error(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetHighRiskChurn", mock.Anything).Return(([]*entity.ChurnScore)(nil), assert.AnError)

	handler := NewChurnHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Get("/churn/high-risk", handler.GetHighRisk)

	req := httptest.NewRequest(http.MethodGet, "/churn/high-risk", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestChurnHandler_Rescore_Success(t *testing.T) {
	userID := uuid.New()

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("RescoreChurn", mock.Anything, userID).Return(nil)

	handler := NewChurnHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Post("/churn/rescore/:userId", handler.Rescore)

	req := httptest.NewRequest(http.MethodPost, "/churn/rescore/"+userID.String(), nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestChurnHandler_Rescore_InvalidID(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	handler := NewChurnHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Post("/churn/rescore/:userId", handler.Rescore)

	req := httptest.NewRequest(http.MethodPost, "/churn/rescore/invalid-uuid", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestChurnHandler_Rescore_ServiceError(t *testing.T) {
	userID := uuid.New()

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("RescoreChurn", mock.Anything, userID).Return(assert.AnError)

	handler := NewChurnHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Post("/churn/rescore/:userId", handler.Rescore)

	req := httptest.NewRequest(http.MethodPost, "/churn/rescore/"+userID.String(), nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestChurnHandler_RegisterRoutes(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	handler := NewChurnHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	handler.RegisterRoutes(app)

	routes := app.GetRoutes()
	assert.Greater(t, len(routes), 0)

	expectedRoutes := map[string]string{
		"/churn/high-risk":       "GET",
		"/churn/rescore/:userId": "POST",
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
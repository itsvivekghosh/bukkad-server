package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/bhukkad/admin/internal/mocks"
	"github.com/bhukkad/admin/internal/model"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.opentelemetry.io/otel/trace"
)

func TestFraudAnalyticsHandler_GetFraudAnalyticsSummary_Success(t *testing.T) {
	summary := &model.FraudSummary{
		TotalEvents:   100,
		PendingReview: 10,
		ResolvedToday: 50,
		FraudRate:     0.05,
	}

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetFraudSummary", mock.Anything).Return(summary, nil)

	handler := NewFraudAnalyticsHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Get("/fraud/analytics/summary", handler.GetFraudAnalyticsSummary)

	req := httptest.NewRequest(http.MethodGet, "/fraud/analytics/summary", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestFraudAnalyticsHandler_GetFraudAnalyticsSummary_Error(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetFraudSummary", mock.Anything).Return((*model.FraudSummary)(nil), assert.AnError)

	handler := NewFraudAnalyticsHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Get("/fraud/analytics/summary", handler.GetFraudAnalyticsSummary)

	req := httptest.NewRequest(http.MethodGet, "/fraud/analytics/summary", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestFraudAnalyticsHandler_GetFraudDashboard_Success(t *testing.T) {
	dashboard := &model.FraudDashboard{
		TotalEvents:   100,
		OpenCases:     20,
		ResolvedCases: 80,
		TotalAmount:   5000.00,
	}

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetFraudDashboard", mock.Anything).Return(dashboard, nil)

	handler := NewFraudAnalyticsHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Get("/fraud/analytics/dashboard", handler.GetFraudDashboard)

	req := httptest.NewRequest(http.MethodGet, "/fraud/analytics/dashboard", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestFraudAnalyticsHandler_GetFraudDashboard_Error(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetFraudDashboard", mock.Anything).Return((*model.FraudDashboard)(nil), assert.AnError)

	handler := NewFraudAnalyticsHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Get("/fraud/analytics/dashboard", handler.GetFraudDashboard)

	req := httptest.NewRequest(http.MethodGet, "/fraud/analytics/dashboard", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestFraudAnalyticsHandler_GetPendingFraud_Success(t *testing.T) {
	events := []*model.FraudEvent{
		{OrderID: "order-1", CustomerID: uuid.New(), Reason: "test", Status: "pending", Amount: 100},
		{OrderID: "order-2", CustomerID: uuid.New(), Reason: "test2", Status: "pending", Amount: 200},
	}

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetPendingFraud", mock.Anything).Return(events, nil)

	handler := NewFraudAnalyticsHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Get("/fraud/analytics/pending", handler.GetPendingFraud)

	req := httptest.NewRequest(http.MethodGet, "/fraud/analytics/pending", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestFraudAnalyticsHandler_GetPendingFraud_Error(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetPendingFraud", mock.Anything).Return(nil, assert.AnError)

	handler := NewFraudAnalyticsHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Get("/fraud/analytics/pending", handler.GetPendingFraud)

	req := httptest.NewRequest(http.MethodGet, "/fraud/analytics/pending", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestFraudAnalyticsHandler_RegisterRoutes(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	handler := NewFraudAnalyticsHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	handler.RegisterRoutes(app)

	routes := app.GetRoutes()
	assert.Greater(t, len(routes), 0)

	expectedRoutes := map[string]string{
		"/fraud/analytics/summary": "GET",
		"/fraud/analytics/dashboard": "GET",
		"/fraud/analytics/pending": "GET",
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
package dashboard

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/bhukkad/admin/internal/mocks"
	"github.com/bhukkad/admin/internal/model"
	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestDashboardHandler_GetDashboard_Success(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetDashboard", mock.Anything).Return(&model.Dashboard{
		TotalOrders:   1000,
		TotalRevenue:  50000.00,
		ActiveUsers:   500,
		AvgOrderValue: 50.00,
		RetentionRate: 0.75,
		NewUsersToday: 25,
		OrdersToday:   100,
		RevenueToday:  5000.00,
	}, nil)

	handler := NewDashboardHandler(mockSvc)

	app := fiber.New()
	app.Get("/admin/dashboard", handler.GetDashboard)

	req := httptest.NewRequest(http.MethodGet, "/admin/dashboard", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestDashboardHandler_GetDashboard_Error(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetDashboard", mock.Anything).Return((*model.Dashboard)(nil), assert.AnError)

	handler := NewDashboardHandler(mockSvc)

	app := fiber.New()
	app.Get("/admin/dashboard", handler.GetDashboard)

	req := httptest.NewRequest(http.MethodGet, "/admin/dashboard", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestDashboardHandler_GetFraudDashboard_Success(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetFraudDashboard", mock.Anything).Return(&model.FraudDashboard{
		TotalEvents:   100,
		OpenCases:     20,
		ResolvedCases: 80,
		TotalAmount:   5000.00,
	}, nil)

	handler := NewDashboardHandler(mockSvc)

	app := fiber.New()
	app.Get("/admin/dashboard/fraud", handler.GetFraudDashboard)

	req := httptest.NewRequest(http.MethodGet, "/admin/dashboard/fraud", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestDashboardHandler_GetOperationsDashboard_Success(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetOperationsDashboard", mock.Anything).Return(&model.OperationsDashboard{
		TotalOrders:   1000,
		TotalRevenue:  50000.00,
		ActiveUsers:   500,
		AvgOrderValue: 50.00,
		RetentionRate: 0.75,
	}, nil)

	handler := NewDashboardHandler(mockSvc)

	app := fiber.New()
	app.Get("/admin/dashboard/operations", handler.GetOperationsDashboard)

	req := httptest.NewRequest(http.MethodGet, "/admin/dashboard/operations", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestDashboardHandler_GetSystemHealth_Success(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetSystemHealth", mock.Anything).Return(&model.SystemHealthSummary{
		OverallStatus:     "healthy",
		Healthy:           10,
		Degraded:          1,
		Down:              0,
		Total:             11,
		AvgResponseTimeMs: 50,
		AvgErrorRate:      0.001,
	}, nil)

	handler := NewDashboardHandler(mockSvc)

	app := fiber.New()
	app.Get("/admin/dashboard/health", handler.GetSystemHealth)

	req := httptest.NewRequest(http.MethodGet, "/admin/dashboard/health", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestDashboardHandler_GetSystemHealthSummary_Success(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetSystemHealthSummary", mock.Anything).Return(&model.SystemHealthSummary{
		OverallStatus:     "healthy",
		Healthy:           10,
		Degraded:          1,
		Down:              0,
		Total:             11,
		AvgResponseTimeMs: 50,
		AvgErrorRate:      0.001,
	}, nil)

	handler := NewDashboardHandler(mockSvc)

	app := fiber.New()
	app.Get("/admin/dashboard/health/summary", handler.GetSystemHealthSummary)

	req := httptest.NewRequest(http.MethodGet, "/admin/dashboard/health/summary", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestDashboardHandler_RegisterRoutes(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	handler := NewDashboardHandler(mockSvc)

	app := fiber.New()
	handler.RegisterRoutes(app)

	routes := app.GetRoutes()
	assert.Greater(t, len(routes), 0)

	expectedRoutes := map[string]string{
		"/admin/dashboard/":               "GET",
		"/admin/dashboard/fraud":          "GET",
		"/admin/dashboard/operations":     "GET",
		"/admin/dashboard/health":         "GET",
		"/admin/dashboard/health/summary": "GET",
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

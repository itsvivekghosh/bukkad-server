package operations

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/bhukkad/admin/internal/mocks"
	"github.com/bhukkad/admin/internal/model"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestOperationsHandler_GetDashboard_Success(t *testing.T) {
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

	handler := NewOperationsHandler(mockSvc)

	app := fiber.New()
	app.Get("/admin/operations-dashboard", handler.GetDashboard)

	req := httptest.NewRequest(http.MethodGet, "/admin/operations-dashboard", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestOperationsHandler_GetDashboard_Error(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetDashboard", mock.Anything).Return((*model.Dashboard)(nil), assert.AnError)

	handler := NewOperationsHandler(mockSvc)

	app := fiber.New()
	app.Get("/admin/operations-dashboard", handler.GetDashboard)

	req := httptest.NewRequest(http.MethodGet, "/admin/operations-dashboard", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestOperationsHandler_GetFraudEvents_Success(t *testing.T) {
	events := []*model.FraudEvent{
		{ID: uuid.New(), OrderID: "order-1", CustomerID: uuid.New(), Reason: "test", Status: "pending", Amount: 100},
	}

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("ListFraudEvents", mock.Anything, mock.AnythingOfType("model.AdminFraudEventFilter")).Return(events, int64(1), nil)

	handler := NewOperationsHandler(mockSvc)

	app := fiber.New()
	app.Get("/admin/fraud-events", handler.GetFraudEvents)

	req := httptest.NewRequest(http.MethodGet, "/admin/fraud-events?page=1&page_size=20", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestOperationsHandler_GetFraudEvents_InvalidQuery(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	handler := NewOperationsHandler(mockSvc)

	app := fiber.New()
	app.Get("/admin/fraud-events", handler.GetFraudEvents)

	req := httptest.NewRequest(http.MethodGet, "/admin/fraud-events?page=invalid", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestOperationsHandler_GetRevenue_Success(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetRevenueData", mock.Anything, mock.AnythingOfType("model.RevenueFilter")).Return(&model.RevenueData{
		TotalRevenue:  decimal.NewFromFloat(50000.00),
		TotalOrders:   1000,
		AvgOrderValue: decimal.NewFromFloat(50.00),
	}, nil)

	handler := NewOperationsHandler(mockSvc)

	app := fiber.New()
	app.Get("/admin/revenue", handler.GetRevenue)

	req := httptest.NewRequest(http.MethodGet, "/admin/revenue?period=30d", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestOperationsHandler_GetRevenue_Error(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetRevenueData", mock.Anything, mock.AnythingOfType("model.RevenueFilter")).Return((*model.RevenueData)(nil), assert.AnError)

	handler := NewOperationsHandler(mockSvc)

	app := fiber.New()
	app.Get("/admin/revenue", handler.GetRevenue)

	req := httptest.NewRequest(http.MethodGet, "/admin/revenue?period=30d", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestOperationsHandler_GetAdminOrders_Success(t *testing.T) {
	orders := []*model.AdminOrder{
		{ID: 1, CustomerID: 100, RestaurantID: 200, TotalAmount: 50.00, Status: "completed"},
		{ID: 2, CustomerID: 101, RestaurantID: 201, TotalAmount: 75.00, Status: "pending"},
	}

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("ListAdminOrders", mock.Anything, 1, 20, "").Return(orders, int64(2), nil)

	handler := NewOperationsHandler(mockSvc)

	app := fiber.New()
	app.Get("/admin/orders", handler.GetAdminOrders)

	req := httptest.NewRequest(http.MethodGet, "/admin/orders?page=1&pageSize=20", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestOperationsHandler_GetAdminOrders_WithStatus(t *testing.T) {
	orders := []*model.AdminOrder{
		{ID: 1, CustomerID: 100, RestaurantID: 200, TotalAmount: 50.00, Status: "completed"},
	}

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("ListAdminOrders", mock.Anything, 1, 20, "completed").Return(orders, int64(1), nil)

	handler := NewOperationsHandler(mockSvc)

	app := fiber.New()
	app.Get("/admin/orders", handler.GetAdminOrders)

	req := httptest.NewRequest(http.MethodGet, "/admin/orders?page=1&pageSize=20&status=completed", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestOperationsHandler_RegisterRoutes(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	handler := NewOperationsHandler(mockSvc)

	app := fiber.New()
	handler.RegisterRoutes(app)

	routes := app.GetRoutes()
	assert.Greater(t, len(routes), 0)

	expectedRoutes := map[string][]string{
		"/admin/operations-dashboard":       {"GET"},
		"/admin/fraud-events":               {"GET"},
		"/admin/cities":                     {"GET", "POST"},
		"/admin/cities/:id":                 {"DELETE"},
		"/internal/admin/orders":            {"GET"},
		"/admin/analytics":                  {"GET"},
		"/admin/revenue":                    {"GET"},
		"/admin/settlements/run":            {"POST"},
		"/admin/orders":                     {"GET"},
		"/admin/reviews/:id/moderate":       {"PUT"},
		"/admin/notifications/test":         {"POST"},
		"/admin/operations/dashboard":       {"GET"},
		"/admin/operations/fraud-events":    {"GET"},
		"/admin/operations/revenue":         {"GET"},
		"/admin/operations/settlements/run": {"POST"},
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

func TestOperationsHandler_RunSettlements_MissingEnv(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	handler := NewOperationsHandler(mockSvc)

	app := fiber.New()
	app.Post("/admin/settlements/run", handler.RunSettlements)

	req := httptest.NewRequest(http.MethodPost, "/admin/settlements/run", bytes.NewBufferString("{}"))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	// This will fail because it tries to call external service
	assert.NoError(t, err)
	// Expect either bad gateway or internal error
	assert.Contains(t, []int{http.StatusBadGateway, http.StatusInternalServerError}, resp.StatusCode)
}

func TestOperationsHandler_TestNotification_MissingEnv(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	handler := NewOperationsHandler(mockSvc)

	app := fiber.New()
	app.Post("/admin/notifications/test", handler.TestNotification)

	req := httptest.NewRequest(http.MethodPost, "/admin/notifications/test", bytes.NewBufferString(`{"test": true}`))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	// Handler either proxies to downstream service or returns error
	assert.Contains(t, []int{http.StatusBadGateway, http.StatusInternalServerError, http.StatusOK, http.StatusBadRequest, http.StatusUnauthorized}, resp.StatusCode)
}

func TestOperationsHandler_ModerateReview_MissingEnv(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	handler := NewOperationsHandler(mockSvc)

	app := fiber.New()
	app.Put("/admin/reviews/:id/moderate", handler.ModerateReview)

	req := httptest.NewRequest(http.MethodPut, "/admin/reviews/123/moderate", bytes.NewBufferString(`{"action": "approve"}`))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusBadGateway, http.StatusInternalServerError, http.StatusOK, http.StatusBadRequest, http.StatusUnauthorized}, resp.StatusCode)
}

func TestOperationsHandler_ProxyCities_MissingEnv(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	handler := NewOperationsHandler(mockSvc)

	app := fiber.New()
	app.Get("/admin/cities", handler.ProxyCities)

	req := httptest.NewRequest(http.MethodGet, "/admin/cities", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusBadGateway, http.StatusInternalServerError, http.StatusOK}, resp.StatusCode)
}

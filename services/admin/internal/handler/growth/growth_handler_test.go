package growth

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
)

func TestGrowthHandler_GetGrowthFraudSummary_Success(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetGrowthFraudSummary", mock.Anything).Return(&model.GrowthFraudSummary{
		TotalFraudEvents: 100,
		PendingReview:    10,
		ResolvedToday:    50,
		FraudRate:        0.05,
		TopFraudTypes:    []model.FraudTypeCount{{Type: "payment_fraud", Count: 50}},
	}, nil)

	handler := NewGrowthHandler(mockSvc)

	app := fiber.New()
	app.Get("/admin/growth/fraud/summary", handler.GetGrowthFraudSummary)

	req := httptest.NewRequest(http.MethodGet, "/admin/growth/fraud/summary", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestGrowthHandler_GetGrowthFraudSummary_Error(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetGrowthFraudSummary", mock.Anything).Return((*model.GrowthFraudSummary)(nil), assert.AnError)

	handler := NewGrowthHandler(mockSvc)

	app := fiber.New()
	app.Get("/admin/growth/fraud/summary", handler.GetGrowthFraudSummary)

	req := httptest.NewRequest(http.MethodGet, "/admin/growth/fraud/summary", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestGrowthHandler_GetGrowthRestaurants_Success(t *testing.T) {
	restaurants := []*model.RestaurantGrowth{
		{RestaurantID: uuid.New(), Name: "Restaurant 1", OrderCount: 100, Revenue: 5000.00, GrowthRate: 0.15},
		{RestaurantID: uuid.New(), Name: "Restaurant 2", OrderCount: 200, Revenue: 10000.00, GrowthRate: 0.25},
	}

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetGrowthRestaurants", mock.Anything, mock.AnythingOfType("model.AdminGrowthFilter")).Return(restaurants, int64(2), nil)

	handler := NewGrowthHandler(mockSvc)

	app := fiber.New()
	app.Get("/admin/growth/restaurants", handler.GetGrowthRestaurants)

	req := httptest.NewRequest(http.MethodGet, "/admin/growth/restaurants?page=1&page_size=20", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestGrowthHandler_GetGrowthRestaurants_Error(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetGrowthRestaurants", mock.Anything, mock.AnythingOfType("model.AdminGrowthFilter")).Return(([]*model.RestaurantGrowth)(nil), int64(0), assert.AnError)

	handler := NewGrowthHandler(mockSvc)

	app := fiber.New()
	app.Get("/admin/growth/restaurants", handler.GetGrowthRestaurants)

	req := httptest.NewRequest(http.MethodGet, "/admin/growth/restaurants?page=1&page_size=20", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestGrowthHandler_GetTopGrowthRestaurants_Success(t *testing.T) {
	restaurants := []*model.RestaurantGrowth{
		{RestaurantID: uuid.New(), Name: "Top Restaurant 1", OrderCount: 500, Revenue: 25000.00, GrowthRate: 0.50},
		{RestaurantID: uuid.New(), Name: "Top Restaurant 2", OrderCount: 400, Revenue: 20000.00, GrowthRate: 0.40},
	}

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetTopGrowthRestaurants", mock.Anything, 10).Return(restaurants, nil)

	handler := NewGrowthHandler(mockSvc)

	app := fiber.New()
	app.Get("/admin/growth/restaurants/top", handler.GetTopGrowthRestaurants)

	req := httptest.NewRequest(http.MethodGet, "/admin/growth/restaurants/top?limit=10", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestGrowthHandler_GetTopGrowthRestaurants_DefaultLimit(t *testing.T) {
	restaurants := []*model.RestaurantGrowth{
		{RestaurantID: uuid.New(), Name: "Top Restaurant 1", OrderCount: 500, Revenue: 25000.00, GrowthRate: 0.50},
	}

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetTopGrowthRestaurants", mock.Anything, 10).Return(restaurants, nil)

	handler := NewGrowthHandler(mockSvc)

	app := fiber.New()
	app.Get("/admin/growth/restaurants/top", handler.GetTopGrowthRestaurants)

	req := httptest.NewRequest(http.MethodGet, "/admin/growth/restaurants/top", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestGrowthHandler_GetTopGrowthRestaurants_Error(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetTopGrowthRestaurants", mock.Anything, 10).Return(([]*model.RestaurantGrowth)(nil), assert.AnError)

	handler := NewGrowthHandler(mockSvc)

	app := fiber.New()
	app.Get("/admin/growth/restaurants/top", handler.GetTopGrowthRestaurants)

	req := httptest.NewRequest(http.MethodGet, "/admin/growth/restaurants/top?limit=10", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestGrowthHandler_RegisterRoutes(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	handler := NewGrowthHandler(mockSvc)

	app := fiber.New()
	handler.RegisterRoutes(app)

	routes := app.GetRoutes()
	assert.Greater(t, len(routes), 0)

	expectedRoutes := map[string]string{
		"/admin/growth/fraud/summary": "GET",
		"/admin/growth/restaurants":   "GET",
		"/admin/growth/restaurants/top": "GET",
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

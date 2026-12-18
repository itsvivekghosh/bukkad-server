package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/bhukkad/admin/internal/mocks"
	"github.com/bhukkad/admin/internal/model"
	"github.com/gofiber/fiber/v2"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.opentelemetry.io/otel/trace"
)

func TestAnalyticsExportHandler_ExportOrders_Success(t *testing.T) {
	csvData := []byte("id,amount,status\n1,100.00,completed\n")

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("ExportPayments", mock.Anything, mock.AnythingOfType("model.PaymentExportFilter")).Return(csvData, nil)

	handler := NewAnalyticsExportHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Get("/export/orders", handler.ExportOrders)

	req := httptest.NewRequest(http.MethodGet, "/export/orders", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, "text/csv", resp.Header.Get("Content-Type"))
	mockSvc.AssertExpectations(t)
}

func TestAnalyticsExportHandler_ExportRestaurants_Success(t *testing.T) {
	csvData := []byte("id,name,status\n1,Restaurant 1,active\n")

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("ExportRestaurants", mock.Anything, mock.AnythingOfType("model.RestaurantExportFilter")).Return(csvData, nil)

	handler := NewAnalyticsExportHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Get("/export/restaurants", handler.ExportRestaurants)

	req := httptest.NewRequest(http.MethodGet, "/export/restaurants", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, "text/csv", resp.Header.Get("Content-Type"))
	mockSvc.AssertExpectations(t)
}

func TestAnalyticsExportHandler_ExportRiders_Success(t *testing.T) {
	csvData := []byte("id,name,status\n1,Rider 1,active\n")

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("ExportRiders", mock.Anything, mock.AnythingOfType("model.RiderExportFilter")).Return(csvData, nil)

	handler := NewAnalyticsExportHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Get("/export/riders", handler.ExportRiders)

	req := httptest.NewRequest(http.MethodGet, "/export/riders", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, "text/csv", resp.Header.Get("Content-Type"))
	mockSvc.AssertExpectations(t)
}

func TestAnalyticsExportHandler_ExportPayments_Success(t *testing.T) {
	csvData := []byte("id,amount,status\n1,100.00,completed\n")

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("ExportPayments", mock.Anything, mock.AnythingOfType("model.PaymentExportFilter")).Return(csvData, nil)

	handler := NewAnalyticsExportHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Get("/export/payments", handler.ExportPayments)

	req := httptest.NewRequest(http.MethodGet, "/export/payments", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, "text/csv", resp.Header.Get("Content-Type"))
	mockSvc.AssertExpectations(t)
}

func TestAnalyticsExportHandler_GetRevenueData_Success(t *testing.T) {
	revenueData := &model.RevenueData{
		TotalRevenue:  decimal.NewFromFloat(50000.00),
		TotalOrders:   1000,
		AvgOrderValue: decimal.NewFromFloat(50.00),
	}

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetRevenueData", mock.Anything, mock.AnythingOfType("model.RevenueFilter")).Return(revenueData, nil)

	handler := NewAnalyticsExportHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Get("/revenue/data", handler.GetRevenueData)

	req := httptest.NewRequest(http.MethodGet, "/revenue/data?period=30d", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestAnalyticsExportHandler_CreateExportJob_Success(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("CreateDataExportJob", mock.Anything, mock.MatchedBy(func(j *model.DataExportJob) bool {
		return j.EntityType == "orders" && j.Format == "CSV"
	})).Return(nil)

	handler := NewAnalyticsExportHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Post("/export", handler.CreateExportJob)

	body := `{"entity_type":"orders","format":"CSV"}`
	req := httptest.NewRequest(http.MethodPost, "/export", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestAnalyticsExportHandler_RegisterRoutes(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	handler := NewAnalyticsExportHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	handler.RegisterRoutes(app)

	routes := app.GetRoutes()
	assert.Greater(t, len(routes), 0)

	expectedRoutes := map[string]string{
		"/export/orders":       "GET",
		"/export/restaurants":  "GET",
		"/export/riders":       "GET",
		"/export/payments":     "GET",
		"/export":              "POST",
		"/exports":             "POST",
		"/revenue/data":        "GET",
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
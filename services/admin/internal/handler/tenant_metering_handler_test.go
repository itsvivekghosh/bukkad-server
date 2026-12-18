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

func TestTenantMeteringHandler_GetTenantMetering_Success(t *testing.T) {
	tenantID := uuid.New()
	records := []*model.TenantMeteringRecord{
		{ID: uuid.New(), TenantID: tenantID, Metric: model.MeteringMetricAPICalls, Count: 1000, Timestamp: time.Now()},
		{ID: uuid.New(), TenantID: tenantID, Metric: model.MeteringMetricOrders, Count: 50, Timestamp: time.Now()},
	}

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("ListMeteringRecords", mock.Anything, mock.MatchedBy(func(f model.TenantMeteringFilter) bool {
		return f.TenantID != nil && *f.TenantID == tenantID
	})).Return(records, int64(2), nil)

	handler := NewTenantMeteringHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Get("/tenant-metering/:tenantId", handler.GetTenantMetering)

	req := httptest.NewRequest(http.MethodGet, "/tenant-metering/"+tenantID.String()+"?page=1&pageSize=20", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestTenantMeteringHandler_GetTenantMetering_InvalidID(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	handler := NewTenantMeteringHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Get("/tenant-metering/:tenantId", handler.GetTenantMetering)

	req := httptest.NewRequest(http.MethodGet, "/tenant-metering/invalid-uuid", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestTenantMeteringHandler_RecordUsage_Success(t *testing.T) {
	tenantID := uuid.New()

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("RecordMeteringEvent", mock.Anything, mock.MatchedBy(func(r *model.TenantMeteringRecordRequest) bool {
		return r.TenantID == tenantID && r.Metric == model.MeteringMetricAPICalls && r.Count == 100
	})).Return(nil)

	handler := NewTenantMeteringHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Post("/tenant-metering/:tenantId/record", handler.RecordUsage)

	body := `{"metric":"api_calls","count":100}`
	req := httptest.NewRequest(http.MethodPost, "/tenant-metering/"+tenantID.String()+"/record", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestTenantMeteringHandler_RecordUsage_InvalidID(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	handler := NewTenantMeteringHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Post("/tenant-metering/:tenantId/record", handler.RecordUsage)

	req := httptest.NewRequest(http.MethodPost, "/tenant-metering/invalid-uuid/record", strings.NewReader(`{"metric":"api_calls","count":100}`))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestTenantMeteringHandler_RecordUsage_InvalidBody(t *testing.T) {
	tenantID := uuid.New()

	mockSvc := new(mocks.AdminServiceInterface)
	handler := NewTenantMeteringHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Post("/tenant-metering/:tenantId/record", handler.RecordUsage)

	req := httptest.NewRequest(http.MethodPost, "/tenant-metering/"+tenantID.String()+"/record", strings.NewReader(`{invalid json`))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestTenantMeteringHandler_RecordUsage_MissingFields(t *testing.T) {
	tenantID := uuid.New()

	mockSvc := new(mocks.AdminServiceInterface)
	handler := NewTenantMeteringHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Post("/tenant-metering/:tenantId/record", handler.RecordUsage)

	req := httptest.NewRequest(http.MethodPost, "/tenant-metering/"+tenantID.String()+"/record", strings.NewReader(`{"metric":""}`))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestTenantMeteringHandler_RegisterRoutes(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	handler := NewTenantMeteringHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	handler.RegisterRoutes(app)

	routes := app.GetRoutes()
	assert.Greater(t, len(routes), 0)

	expectedRoutes := map[string]string{
		"/tenant-metering/:tenantId":       "GET",
		"/tenant-metering/:tenantId/usage": "GET",
		"/tenant-metering/:tenantId/record": "POST",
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
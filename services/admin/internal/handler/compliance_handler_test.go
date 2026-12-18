package handler

import (
	"net/http"
	"net/http/httptest"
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

func TestComplianceHandler_SearchAuditLogs_Success(t *testing.T) {
	logs := []*model.AuditLog{
		{ID: uuid.New(), AdminUserID: uuid.New(), Action: "create", EntityType: "user", EntityID: "123", CreatedAt: time.Now()},
		{ID: uuid.New(), AdminUserID: uuid.New(), Action: "update", EntityType: "order", EntityID: "456", CreatedAt: time.Now()},
	}

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetComplianceAuditLogs", mock.Anything, mock.AnythingOfType("model.ComplianceAuditFilter")).Return(logs, int64(2), nil)

	handler := NewComplianceHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Get("/compliance/audit-logs", handler.SearchAuditLogs)

	req := httptest.NewRequest(http.MethodGet, "/compliance/audit-logs?page=1&pageSize=20", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestComplianceHandler_SearchAuditLogs_WithFilters(t *testing.T) {
	userID := uuid.New()
	logs := []*model.AuditLog{
		{ID: uuid.New(), AdminUserID: userID, Action: "create", EntityType: "user", EntityID: "123", CreatedAt: time.Now()},
	}

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetComplianceAuditLogs", mock.Anything, mock.MatchedBy(func(f model.ComplianceAuditFilter) bool {
		return f.UserID != nil && *f.UserID == userID
	})).Return(logs, int64(1), nil)

	handler := NewComplianceHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Get("/compliance/audit-logs", handler.SearchAuditLogs)

	req := httptest.NewRequest(http.MethodGet, "/compliance/audit-logs?user_id="+userID.String()+"&page=1&pageSize=20", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestComplianceHandler_SearchAuditLogs_Error(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetComplianceAuditLogs", mock.Anything, mock.AnythingOfType("model.ComplianceAuditFilter")).Return(([]*model.AuditLog)(nil), int64(0), assert.AnError)

	handler := NewComplianceHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Get("/compliance/audit-logs", handler.SearchAuditLogs)

	req := httptest.NewRequest(http.MethodGet, "/compliance/audit-logs?page=1&pageSize=20", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestComplianceHandler_ExportAuditLogs_Success(t *testing.T) {
	csvData := []byte("id,action,entity_type,entity_id,created_at\n1,create,user,123,2024-01-01T00:00:00Z\n")

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("ExportAuditLogs", mock.Anything, mock.AnythingOfType("model.ComplianceAuditFilter")).Return(csvData, nil)

	handler := NewComplianceHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Get("/compliance/audit-logs/export", handler.ExportAuditLogs)

	req := httptest.NewRequest(http.MethodGet, "/compliance/audit-logs/export?page=1&pageSize=20", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, "text/csv", resp.Header.Get("Content-Type"))
	mockSvc.AssertExpectations(t)
}

func TestComplianceHandler_ExportAuditLogs_Error(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("ExportAuditLogs", mock.Anything, mock.AnythingOfType("model.ComplianceAuditFilter")).Return([]byte{}, assert.AnError)

	handler := NewComplianceHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Get("/compliance/audit-logs/export", handler.ExportAuditLogs)

	req := httptest.NewRequest(http.MethodGet, "/compliance/audit-logs/export?page=1&pageSize=20", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestComplianceHandler_RegisterRoutes(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	handler := NewComplianceHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	handler.RegisterRoutes(app)

	routes := app.GetRoutes()
	assert.Greater(t, len(routes), 0)

	expectedRoutes := map[string]string{
		"/compliance/audit-logs":         "GET",
		"/compliance/audit-logs/export":  "GET",
		"/admin/audit":                   "GET",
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
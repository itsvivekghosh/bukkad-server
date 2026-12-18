package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/bhukkad/admin/internal/mocks"
	"github.com/bhukkad/admin/internal/model"
	"github.com/bhukkad/platform/auth/jwt"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.opentelemetry.io/otel/trace"
)

func TestGDPRHandler_CreateGDPRRequest_Success(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("CreateGDPRRequest", mock.Anything, mock.MatchedBy(func(r *model.GDPRRequest) bool {
		return r.RequestType == model.GDPRRequestTypeAccess && r.Email == "user@example.com"
	})).Return(nil)

	handler := NewGDPRHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Post("/gdpr/requests", handler.CreateGDPRRequest)

	body := `{"request_type":"ACCESS","customer_id":"` + uuid.New().String() + `","email":"user@example.com"}`
	httpReq := httptest.NewRequest(http.MethodPost, "/gdpr/requests", strings.NewReader(body))
	httpReq.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(httpReq, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestGDPRHandler_ListGDPRRequests_Success(t *testing.T) {
	requests := []*model.GDPRRequest{
		{ID: uuid.New(), RequestType: model.GDPRRequestTypeAccess, CustomerID: uuid.New(), Email: "user1@example.com", Status: model.GDPRRequestStatusPending, RequestedAt: time.Now()},
		{ID: uuid.New(), RequestType: model.GDPRRequestTypeErasure, CustomerID: uuid.New(), Email: "user2@example.com", Status: model.GDPRRequestStatusProcessing, RequestedAt: time.Now()},
	}

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetGDPRRequests", mock.Anything, mock.AnythingOfType("model.GDPRRequestFilter")).Return(requests, int64(2), nil)

	handler := NewGDPRHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Get("/gdpr/requests", handler.ListGDPRRequests)

	req := httptest.NewRequest(http.MethodGet, "/gdpr/requests?page=1&pageSize=20", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestGDPRHandler_CreateRetentionPolicy_Success(t *testing.T) {
	adminID := uuid.New()

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("CreateRetentionPolicy", mock.Anything, mock.MatchedBy(func(p *model.GDPRRetentionPolicy) bool {
		return p.EntityType == "user" && p.RetentionDays == 365
	})).Return(nil)

	handler := NewGDPRHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	// Add claims middleware
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("claims", &jwt.Claims{UserID: adminID.String()})
		return c.Next()
	})
	app.Post("/gdpr/retention-policies", handler.CreateRetentionPolicy)

	body := `{"entity_type":"user","retention_days":365,"description":"User data retention","is_active":true}`
	req := httptest.NewRequest(http.MethodPost, "/gdpr/retention-policies", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestGDPRHandler_ListRetentionPolicies_Success(t *testing.T) {
	policies := []*model.GDPRRetentionPolicy{
		{ID: uuid.New(), EntityType: "user", RetentionDays: 365, IsActive: true},
		{ID: uuid.New(), EntityType: "order", RetentionDays: 2555, IsActive: true},
	}

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("ListRetentionPolicies", mock.Anything, mock.AnythingOfType("model.DataRetentionPolicyFilter")).Return(policies, int64(2), nil)

	handler := NewGDPRHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Get("/gdpr/retention-policies", handler.ListRetentionPolicies)

	req := httptest.NewRequest(http.MethodGet, "/gdpr/retention-policies?page=1&pageSize=20", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestGDPRHandler_CreateDataExportJob_Success(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("CreateDataExportJob", mock.Anything, mock.MatchedBy(func(j *model.DataExportJob) bool {
		return j.EntityType == "user" && j.Format == "CSV"
	})).Return(nil)

	handler := NewGDPRHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Post("/gdpr/export-jobs", handler.CreateDataExportJob)

	body := `{"entity_type":"user","format":"CSV"}`
	req := httptest.NewRequest(http.MethodPost, "/gdpr/export-jobs", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestGDPRHandler_RegisterRoutes(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	handler := NewGDPRHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	handler.RegisterRoutes(app)

	routes := app.GetRoutes()
	assert.Greater(t, len(routes), 0)

	expectedRoutes := map[string][]string{
		"/gdpr/requests":              {"POST", "GET"},
		"/gdpr/requests/:id":          {"GET", "PATCH"},
		"/gdpr/requests/:id/process":  {"POST"},
		"/gdpr/requests/:id/reject":   {"POST"},
		"/gdpr/retention-policies":    {"POST", "GET"},
		"/gdpr/retention-policies/:id": {"GET", "PATCH"},
		"/gdpr/export-jobs":           {"POST", "GET"},
		"/gdpr/export-jobs/:id":       {"GET", "PATCH"},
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
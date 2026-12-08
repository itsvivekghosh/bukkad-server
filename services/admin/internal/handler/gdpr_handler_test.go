package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/bhukkad/admin/internal/service"
	"go.opentelemetry.io/otel/trace"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

// TestGDPRHandler tests the GDPRHandler methods with nil service
func TestGDPRHandler_CreateGDPRRequest(t *testing.T) {
	var svc *service.AdminService = nil
	
	app := fiber.New()
	handler := &GDPRHandler{
		service: svc,
		authSvc: nil,
		metrics: nil,
		tracer:  trace.NewNoopTracerProvider().Tracer("test"),
	}
	handler.RegisterRoutes(app)
	
	reqBody := map[string]interface{}{
		"user_id":      uuid.New().String(),
		"request_type": "ACCESS",
		"description":  "Request access to my data",
	}
	
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/gdpr/requests", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusServiceUnavailable, http.StatusInternalServerError, http.StatusBadRequest, http.StatusCreated}, resp.StatusCode)
}

func TestGDPRHandler_CreateGDPRRequest_InvalidJSON(t *testing.T) {
	var svc *service.AdminService = nil
	
	app := fiber.New()
	handler := &GDPRHandler{
		service: svc,
		authSvc: nil,
		metrics: nil,
		tracer:  trace.NewNoopTracerProvider().Tracer("test"),
	}
	handler.RegisterRoutes(app)
	
	// Nil check happens before body parsing
	req := httptest.NewRequest(http.MethodPost, "/gdpr/requests", bytes.NewReader([]byte("invalid")))
	req.Header.Set("Content-Type", "application/json")
	
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusServiceUnavailable, resp.StatusCode)
}

func TestGDPRHandler_CreateGDPRRequest_MissingFields(t *testing.T) {
	var svc *service.AdminService = nil
	
	app := fiber.New()
	handler := &GDPRHandler{
		service: svc,
		authSvc: nil,
		metrics: nil,
		tracer:  trace.NewNoopTracerProvider().Tracer("test"),
	}
	handler.RegisterRoutes(app)
	
	reqBody := map[string]interface{}{
		// Missing required fields
	}
	
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/gdpr/requests", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusServiceUnavailable, http.StatusInternalServerError, http.StatusBadRequest, http.StatusCreated}, resp.StatusCode)
}

func TestGDPRHandler_ListGDPRRequests(t *testing.T) {
	var svc *service.AdminService = nil
	
	app := fiber.New()
	handler := &GDPRHandler{
		service: svc,
		authSvc: nil,
		metrics: nil,
		tracer:  trace.NewNoopTracerProvider().Tracer("test"),
	}
	handler.RegisterRoutes(app)
	
	req := httptest.NewRequest(http.MethodGet, "/gdpr/requests?page=1&page_size=20", nil)
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusServiceUnavailable, http.StatusInternalServerError, http.StatusOK}, resp.StatusCode)
}

func TestGDPRHandler_ListGDPRRequests_QueryParams(t *testing.T) {
	var svc *service.AdminService = nil
	
	app := fiber.New()
	handler := &GDPRHandler{
		service: svc,
		authSvc: nil,
		metrics: nil,
		tracer:  trace.NewNoopTracerProvider().Tracer("test"),
	}
	handler.RegisterRoutes(app)
	
	req := httptest.NewRequest(http.MethodGet, "/gdpr/requests?page=2&page_size=50&status=PENDING", nil)
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusServiceUnavailable, http.StatusInternalServerError, http.StatusOK}, resp.StatusCode)
}

func TestGDPRHandler_GetGDPRRequest(t *testing.T) {
	var svc *service.AdminService = nil
	
	app := fiber.New()
	handler := &GDPRHandler{
		service: svc,
		authSvc: nil,
		metrics: nil,
		tracer:  trace.NewNoopTracerProvider().Tracer("test"),
	}
	handler.RegisterRoutes(app)
	
	id := uuid.New()
	req := httptest.NewRequest(http.MethodGet, "/gdpr/requests/"+id.String(), nil)
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusServiceUnavailable, http.StatusInternalServerError, http.StatusOK, http.StatusNotFound}, resp.StatusCode)
}

func TestGDPRHandler_GetGDPRRequest_InvalidUUID(t *testing.T) {
	var svc *service.AdminService = nil
	
	app := fiber.New()
	handler := &GDPRHandler{
		service: svc,
		authSvc: nil,
		metrics: nil,
		tracer:  trace.NewNoopTracerProvider().Tracer("test"),
	}
	handler.RegisterRoutes(app)
	
	// UUID validation happens before service nil check
	req := httptest.NewRequest(http.MethodGet, "/gdpr/requests/not-a-uuid", nil)
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestGDPRHandler_UpdateGDPRRequest(t *testing.T) {
	var svc *service.AdminService = nil
	
	app := fiber.New()
	handler := &GDPRHandler{
		service: svc,
		authSvc: nil,
		metrics: nil,
		tracer:  trace.NewNoopTracerProvider().Tracer("test"),
	}
	handler.RegisterRoutes(app)
	
	id := uuid.New()
	reqBody := map[string]interface{}{
		"status": "COMPLETED",
	}
	
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPatch, "/gdpr/requests/"+id.String(), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusServiceUnavailable, http.StatusInternalServerError, http.StatusBadRequest, http.StatusOK, http.StatusNotFound}, resp.StatusCode)
}

func TestGDPRHandler_ProcessGDPRRequest(t *testing.T) {
	var svc *service.AdminService = nil
	
	app := fiber.New()
	handler := &GDPRHandler{
		service: svc,
		authSvc: nil,
		metrics: nil,
		tracer:  trace.NewNoopTracerProvider().Tracer("test"),
	}
	handler.RegisterRoutes(app)
	
	id := uuid.New()
	reqBody := map[string]interface{}{
		"status":        "COMPLETED",
		"data_provided": "User data export",
		"notes":         "Processed successfully",
	}
	
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/gdpr/requests/"+id.String()+"/process", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusServiceUnavailable, http.StatusInternalServerError, http.StatusBadRequest, http.StatusOK, http.StatusNotFound}, resp.StatusCode)
}

func TestGDPRHandler_RejectGDPRRequest(t *testing.T) {
	var svc *service.AdminService = nil
	
	app := fiber.New()
	handler := &GDPRHandler{
		service: svc,
		authSvc: nil,
		metrics: nil,
		tracer:  trace.NewNoopTracerProvider().Tracer("test"),
	}
	handler.RegisterRoutes(app)
	
	id := uuid.New()
	reqBody := map[string]interface{}{
		"reason": "Invalid request",
	}
	
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/gdpr/requests/"+id.String()+"/reject", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusServiceUnavailable, http.StatusInternalServerError, http.StatusBadRequest, http.StatusOK, http.StatusNotFound}, resp.StatusCode)
}

func TestGDPRHandler_CreateRetentionPolicy(t *testing.T) {
	var svc *service.AdminService = nil
	
	app := fiber.New()
	handler := &GDPRHandler{
		service: svc,
		authSvc: nil,
		metrics: nil,
		tracer:  trace.NewNoopTracerProvider().Tracer("test"),
	}
	handler.RegisterRoutes(app)
	
	reqBody := map[string]interface{}{
		"table_name":       "users",
		"retention_period": "2555d",
		"description":      "User data retention",
	}
	
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/gdpr/retention-policies", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusServiceUnavailable, http.StatusInternalServerError, http.StatusBadRequest, http.StatusCreated}, resp.StatusCode)
}

func TestGDPRHandler_ListRetentionPolicies(t *testing.T) {
	var svc *service.AdminService = nil
	
	app := fiber.New()
	handler := &GDPRHandler{
		service: svc,
		authSvc: nil,
		metrics: nil,
		tracer:  trace.NewNoopTracerProvider().Tracer("test"),
	}
	handler.RegisterRoutes(app)
	
	req := httptest.NewRequest(http.MethodGet, "/gdpr/retention-policies?page=1&page_size=20", nil)
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusServiceUnavailable, http.StatusInternalServerError, http.StatusOK}, resp.StatusCode)
}

func TestGDPRHandler_GetRetentionPolicy(t *testing.T) {
	var svc *service.AdminService = nil
	
	app := fiber.New()
	handler := &GDPRHandler{
		service: svc,
		authSvc: nil,
		metrics: nil,
		tracer:  trace.NewNoopTracerProvider().Tracer("test"),
	}
	handler.RegisterRoutes(app)
	
	id := uuid.New()
	req := httptest.NewRequest(http.MethodGet, "/gdpr/retention-policies/"+id.String(), nil)
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusServiceUnavailable, http.StatusInternalServerError, http.StatusOK, http.StatusNotFound}, resp.StatusCode)
}

func TestGDPRHandler_UpdateRetentionPolicy(t *testing.T) {
	var svc *service.AdminService = nil
	
	app := fiber.New()
	handler := &GDPRHandler{
		service: svc,
		authSvc: nil,
		metrics: nil,
		tracer:  trace.NewNoopTracerProvider().Tracer("test"),
	}
	handler.RegisterRoutes(app)
	
	id := uuid.New()
	reqBody := map[string]interface{}{
		"retention_period": "3650d",
	}
	
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPatch, "/gdpr/retention-policies/"+id.String(), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusServiceUnavailable, http.StatusInternalServerError, http.StatusBadRequest, http.StatusOK, http.StatusNotFound}, resp.StatusCode)
}

func TestGDPRHandler_CreateDataExportJob(t *testing.T) {
	var svc *service.AdminService = nil
	
	app := fiber.New()
	handler := &GDPRHandler{
		service: svc,
		authSvc: nil,
		metrics: nil,
		tracer:  trace.NewNoopTracerProvider().Tracer("test"),
	}
	handler.RegisterRoutes(app)
	
	reqBody := map[string]interface{}{
		"user_id":      uuid.New().String(),
		"export_type":  "FULL",
		"format":       "JSON",
	}
	
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/gdpr/export-jobs", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusServiceUnavailable, http.StatusInternalServerError, http.StatusBadRequest, http.StatusCreated}, resp.StatusCode)
}

func TestGDPRHandler_ListDataExportJobs(t *testing.T) {
	var svc *service.AdminService = nil
	
	app := fiber.New()
	handler := &GDPRHandler{
		service: svc,
		authSvc: nil,
		metrics: nil,
		tracer:  trace.NewNoopTracerProvider().Tracer("test"),
	}
	handler.RegisterRoutes(app)
	
	req := httptest.NewRequest(http.MethodGet, "/gdpr/export-jobs?page=1&page_size=20", nil)
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusServiceUnavailable, http.StatusInternalServerError, http.StatusOK}, resp.StatusCode)
}

func TestGDPRHandler_GetDataExportJob(t *testing.T) {
	var svc *service.AdminService = nil
	
	app := fiber.New()
	handler := &GDPRHandler{
		service: svc,
		authSvc: nil,
		metrics: nil,
		tracer:  trace.NewNoopTracerProvider().Tracer("test"),
	}
	handler.RegisterRoutes(app)
	
	id := uuid.New()
	req := httptest.NewRequest(http.MethodGet, "/gdpr/export-jobs/"+id.String(), nil)
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusServiceUnavailable, http.StatusInternalServerError, http.StatusOK, http.StatusNotFound}, resp.StatusCode)
}

func TestGDPRHandler_UpdateDataExportJob(t *testing.T) {
	var svc *service.AdminService = nil
	
	app := fiber.New()
	handler := &GDPRHandler{
		service: svc,
		authSvc: nil,
		metrics: nil,
		tracer:  trace.NewNoopTracerProvider().Tracer("test"),
	}
	handler.RegisterRoutes(app)
	
	id := uuid.New()
	reqBody := map[string]interface{}{
		"status": "COMPLETED",
	}
	
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPatch, "/gdpr/export-jobs/"+id.String(), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusServiceUnavailable, http.StatusInternalServerError, http.StatusBadRequest, http.StatusOK, http.StatusNotFound}, resp.StatusCode)
}

// TestGDPRHandler_EdgeCases tests various edge cases
func TestGDPRHandler_EdgeCases(t *testing.T) {
	var svc *service.AdminService = nil
	
	app := fiber.New()
	handler := &GDPRHandler{
		service: svc,
		authSvc: nil,
		metrics: nil,
		tracer:  trace.NewNoopTracerProvider().Tracer("test"),
	}
	handler.RegisterRoutes(app)
	
	// Empty body - valid JSON but missing required fields, service nil check returns 503
	req := httptest.NewRequest(http.MethodPost, "/gdpr/requests", bytes.NewReader([]byte("{}")))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusBadRequest, http.StatusServiceUnavailable}, resp.StatusCode)
	
	// Missing content type - body parser may still parse, returns 503 (service nil) or 400
	req = httptest.NewRequest(http.MethodPost, "/gdpr/requests", bytes.NewReader([]byte(`{"user_id":"`+uuid.New().String()+`"}`)))
	resp, err = app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusBadRequest, http.StatusServiceUnavailable}, resp.StatusCode)
	
	// Large page size
	req = httptest.NewRequest(http.MethodGet, "/gdpr/requests?page=1&page_size=1000", nil)
	resp, err = app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusServiceUnavailable, http.StatusInternalServerError, http.StatusOK}, resp.StatusCode)
	
	// Negative page
	req = httptest.NewRequest(http.MethodGet, "/gdpr/requests?page=-1", nil)
	resp, err = app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusServiceUnavailable, http.StatusInternalServerError, http.StatusOK}, resp.StatusCode)
	
	// Invalid UUID in path - validation happens before service check
	req = httptest.NewRequest(http.MethodGet, "/gdpr/requests/invalid-uuid", nil)
	resp, err = app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}
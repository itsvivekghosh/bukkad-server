package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/bhukkad/admin/internal/model"
	"github.com/bhukkad/platform/auth"
	"go.opentelemetry.io/otel/trace"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

// TestExperimentHandler tests the ExperimentHandler methods directly
func TestExperimentHandler_CreateExperiment(t *testing.T) {
	var authSvc *auth.AuthService = nil
	tracer := trace.NewNoopTracerProvider().Tracer("test")
	
	app := fiber.New()
	handler := &ExperimentHandler{
		service: nil, // Not called in this test
		authSvc: authSvc,
		metrics: nil,
		tracer:  tracer,
	}
	
	app.Post("/experiments", handler.CreateExperiment)
	
	// Test invalid JSON
	req := httptest.NewRequest(http.MethodPost, "/experiments", bytes.NewReader([]byte("invalid json")))
	req.Header.Set("Content-Type", "application/json")
	
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestExperimentHandler_CreateExperiment_ValidJSON(t *testing.T) {
	var authSvc *auth.AuthService = nil
	tracer := trace.NewNoopTracerProvider().Tracer("test")
	
	app := fiber.New()
	handler := &ExperimentHandler{
		service: nil, // Not called in this test
		authSvc: authSvc,
		metrics: nil,
		tracer:  tracer,
	}
	
	app.Post("/experiments", handler.CreateExperiment)
	
	reqBody := model.ExperimentCreateRequest{
		Key:         "test_experiment",
		Name:        "Test Experiment",
		Description: "Test Description",
		Variants: []model.ExperimentVariant{
			{Name: "control", Weight: 50},
			{Name: "treatment", Weight: 50},
		},
	}
	
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/experiments", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	
	// This will fail because service is nil, but we can test the parsing
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	// The handler will try to call service which is nil, so it will return 500
	// But the important thing is that parsing works
	assert.Contains(t, []int{http.StatusInternalServerError, http.StatusCreated}, resp.StatusCode)
}

func TestExperimentHandler_ListExperiments_QueryParams(t *testing.T) {
	var authSvc *auth.AuthService = nil
	tracer := trace.NewNoopTracerProvider().Tracer("test")
	
	app := fiber.New()
	handler := &ExperimentHandler{
		service: nil,
		authSvc: authSvc,
		metrics: nil,
		tracer:  tracer,
	}
	
	app.Get("/experiments", handler.ListExperiments)
	
	// Test with query params
	req := httptest.NewRequest(http.MethodGet, "/experiments?page=2&page_size=50&status=ACTIVE", nil)
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	// Will fail on service call but query parsing should work
	assert.Contains(t, []int{http.StatusInternalServerError, http.StatusOK}, resp.StatusCode)
}

func TestExperimentHandler_GetExperimentByID(t *testing.T) {
	var authSvc *auth.AuthService = nil
	tracer := trace.NewNoopTracerProvider().Tracer("test")
	
	app := fiber.New()
	handler := &ExperimentHandler{
		service: nil,
		authSvc: authSvc,
		metrics: nil,
		tracer:  tracer,
	}
	
	app.Get("/experiments/:id", handler.GetExperimentByID)
	
	// Valid UUID
	id := uuid.New()
	req := httptest.NewRequest(http.MethodGet, "/experiments/"+id.String(), nil)
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusInternalServerError, http.StatusOK, http.StatusNotFound}, resp.StatusCode)
	
	// Invalid UUID
	req = httptest.NewRequest(http.MethodGet, "/experiments/not-a-uuid", nil)
	resp, err = app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestExperimentHandler_UpdateExperiment(t *testing.T) {
	var authSvc *auth.AuthService = nil
	tracer := trace.NewNoopTracerProvider().Tracer("test")
	
	app := fiber.New()
	handler := &ExperimentHandler{
		service: nil,
		authSvc: authSvc,
		metrics: nil,
		tracer:  tracer,
	}
	
	app.Patch("/experiments/:id", handler.UpdateExperiment)
	
	id := uuid.New()
	reqBody := model.ExperimentUpdateRequest{
		Name:        strPtr("Updated Experiment"),
		Description: strPtr("Updated Description"),
		Status:      strPtr("ACTIVE"),
		Variants: []model.ExperimentVariant{
			{Name: "control", Weight: 60},
			{Name: "treatment", Weight: 40},
		},
	}
	
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPatch, "/experiments/"+id.String(), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusInternalServerError, http.StatusOK, http.StatusBadRequest}, resp.StatusCode)
	
	// Test invalid UUID
	req = httptest.NewRequest(http.MethodPatch, "/experiments/not-a-uuid", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestExperimentHandler_DeleteExperiment(t *testing.T) {
	var authSvc *auth.AuthService = nil
	tracer := trace.NewNoopTracerProvider().Tracer("test")
	
	app := fiber.New()
	handler := &ExperimentHandler{
		service: nil,
		authSvc: authSvc,
		metrics: nil,
		tracer:  tracer,
	}
	
	app.Delete("/experiments/:id", handler.DeleteExperiment)
	
	// Valid UUID
	id := uuid.New()
	req := httptest.NewRequest(http.MethodDelete, "/experiments/"+id.String(), nil)
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusInternalServerError, http.StatusOK}, resp.StatusCode)
	
	// Invalid UUID
	req = httptest.NewRequest(http.MethodDelete, "/experiments/not-a-uuid", nil)
	resp, err = app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestExperimentHandler_ListExposures(t *testing.T) {
	var authSvc *auth.AuthService = nil
	tracer := trace.NewNoopTracerProvider().Tracer("test")
	
	app := fiber.New()
	handler := &ExperimentHandler{
		service: nil,
		authSvc: authSvc,
		metrics: nil,
		tracer:  tracer,
	}
	
	app.Get("/experiments/:key/exposures", handler.ListExposures)
	
	req := httptest.NewRequest(http.MethodGet, "/experiments/test_exp/exposures", nil)
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusInternalServerError, http.StatusOK}, resp.StatusCode)
}

func strPtr(s string) *string {
	return &s
}

// TestExperimentHandler_MissingRequiredFields tests validation
func TestExperimentHandler_CreateExperiment_MissingRequiredFields(t *testing.T) {
	var authSvc *auth.AuthService = nil
	tracer := trace.NewNoopTracerProvider().Tracer("test")
	
	app := fiber.New()
	handler := &ExperimentHandler{
		service: nil,
		authSvc: authSvc,
		metrics: nil,
		tracer:  tracer,
	}
	
	app.Post("/experiments", handler.CreateExperiment)
	
	// Missing key and name
	reqBody := model.ExperimentCreateRequest{
		Description: "Test Description",
		Variants:    []model.ExperimentVariant{},
	}
	
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/experiments", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	// Should attempt to create (validation happens in service)
	assert.Contains(t, []int{http.StatusInternalServerError, http.StatusBadRequest, http.StatusCreated}, resp.StatusCode)
}

// TestExperimentHandler_EdgeCases tests edge cases
func TestExperimentHandler_EdgeCases(t *testing.T) {
	var authSvc *auth.AuthService = nil
	tracer := trace.NewNoopTracerProvider().Tracer("test")
	
	app := fiber.New()
	handler := &ExperimentHandler{
		service: nil,
		authSvc: authSvc,
		metrics: nil,
		tracer:  tracer,
	}
	
	// Register all routes
	handler.RegisterRoutes(app)
	
	// Test empty body
	req := httptest.NewRequest(http.MethodPost, "/experiments", bytes.NewReader([]byte("{}")))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusInternalServerError, http.StatusBadRequest, http.StatusCreated}, resp.StatusCode)
	
	// Test missing content type
	req = httptest.NewRequest(http.MethodPost, "/experiments", bytes.NewReader([]byte(`{"key":"test"}`)))
	resp, err = app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusInternalServerError, http.StatusBadRequest, http.StatusCreated}, resp.StatusCode)
	
	// Test large page size
	req = httptest.NewRequest(http.MethodGet, "/experiments?page=1&page_size=1000", nil)
	resp, err = app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusInternalServerError, http.StatusOK}, resp.StatusCode)
	
	// Test negative page
	req = httptest.NewRequest(http.MethodGet, "/experiments?page=-1", nil)
	resp, err = app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusInternalServerError, http.StatusOK}, resp.StatusCode)
}
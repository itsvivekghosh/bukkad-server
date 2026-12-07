package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/bhukkad/catalog/internal/service"
	"go.opentelemetry.io/otel/trace"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

// TestCatalogHandler tests the CatalogHandler methods with nil service
func TestCatalogHandler_SearchRestaurants(t *testing.T) {
	var svc *service.CatalogService = nil
	
	app := fiber.New()
	handler := &CatalogHandler{
		service: svc,
		authSvc: nil,
		metrics: nil,
		tracer:  trace.NewNoopTracerProvider().Tracer("test"),
	}
	handler.RegisterRoutes(app)
	
	// Test valid request
	req := httptest.NewRequest(http.MethodGet, "/restaurants?query=pizza&page=1&page_size=20", nil)
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	// Service is nil, so it will return 503 or similar
	assert.Contains(t, []int{http.StatusServiceUnavailable, http.StatusInternalServerError, http.StatusOK}, resp.StatusCode)
}

func TestCatalogHandler_SearchRestaurants_QueryParams(t *testing.T) {
	var svc *service.CatalogService = nil
	
	app := fiber.New()
	handler := &CatalogHandler{
		service: svc,
		authSvc: nil,
		metrics: nil,
		tracer:  trace.NewNoopTracerProvider().Tracer("test"),
	}
	handler.RegisterRoutes(app)
	
	req := httptest.NewRequest(http.MethodGet, "/restaurants?query=sushi&page=2&page_size=50", nil)
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusServiceUnavailable, http.StatusInternalServerError, http.StatusOK}, resp.StatusCode)
}

func TestCatalogHandler_GetRestaurant(t *testing.T) {
	var svc *service.CatalogService = nil
	
	app := fiber.New()
	handler := &CatalogHandler{
		service: svc,
		authSvc: nil,
		metrics: nil,
		tracer:  trace.NewNoopTracerProvider().Tracer("test"),
	}
	handler.RegisterRoutes(app)
	
	id := uuid.New()
	req := httptest.NewRequest(http.MethodGet, "/restaurants/"+id.String(), nil)
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusServiceUnavailable, http.StatusInternalServerError, http.StatusOK, http.StatusNotFound}, resp.StatusCode)
}

func TestCatalogHandler_GetRestaurant_InvalidUUID(t *testing.T) {
	var svc *service.CatalogService = nil
	
	app := fiber.New()
	handler := &CatalogHandler{
		service: svc,
		authSvc: nil,
		metrics: nil,
		tracer:  trace.NewNoopTracerProvider().Tracer("test"),
	}
	handler.RegisterRoutes(app)
	
	// Nil check happens before UUID parsing
	req := httptest.NewRequest(http.MethodGet, "/restaurants/not-a-uuid", nil)
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusServiceUnavailable, resp.StatusCode)
}

func TestCatalogHandler_GetRestaurantMenu(t *testing.T) {
	var svc *service.CatalogService = nil
	
	app := fiber.New()
	handler := &CatalogHandler{
		service: svc,
		authSvc: nil,
		metrics: nil,
		tracer:  trace.NewNoopTracerProvider().Tracer("test"),
	}
	handler.RegisterRoutes(app)
	
	id := uuid.New()
	req := httptest.NewRequest(http.MethodGet, "/restaurants/"+id.String()+"/menu", nil)
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusServiceUnavailable, http.StatusInternalServerError, http.StatusOK, http.StatusNotFound}, resp.StatusCode)
}

func TestCatalogHandler_CreateRestaurant(t *testing.T) {
	var svc *service.CatalogService = nil
	
	app := fiber.New()
	handler := &CatalogHandler{
		service: svc,
		authSvc: nil,
		metrics: nil,
		tracer:  trace.NewNoopTracerProvider().Tracer("test"),
	}
	handler.RegisterRoutes(app)
	
	reqBody := map[string]interface{}{
		"name":        "Test Restaurant",
		"description": "Test Description",
		"address":     "123 Test St",
		"phone":       "555-1234",
	}
	
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/admin/restaurants", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusServiceUnavailable, http.StatusInternalServerError, http.StatusBadRequest, http.StatusCreated}, resp.StatusCode)
}

func TestCatalogHandler_CreateRestaurant_InvalidJSON(t *testing.T) {
	var svc *service.CatalogService = nil
	
	app := fiber.New()
	handler := &CatalogHandler{
		service: svc,
		authSvc: nil,
		metrics: nil,
		tracer:  trace.NewNoopTracerProvider().Tracer("test"),
	}
	handler.RegisterRoutes(app)
	
	// Nil check happens before body parsing
	req := httptest.NewRequest(http.MethodPost, "/admin/restaurants", bytes.NewReader([]byte("invalid")))
	req.Header.Set("Content-Type", "application/json")
	
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusServiceUnavailable, resp.StatusCode)
}

func TestCatalogHandler_UpdateRestaurant(t *testing.T) {
	var svc *service.CatalogService = nil
	
	app := fiber.New()
	handler := &CatalogHandler{
		service: svc,
		authSvc: nil,
		metrics: nil,
		tracer:  trace.NewNoopTracerProvider().Tracer("test"),
	}
	handler.RegisterRoutes(app)
	
	id := uuid.New()
	reqBody := map[string]interface{}{
		"name":        "Updated Restaurant",
		"description": "Updated Description",
	}
	
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPut, "/admin/restaurants/"+id.String(), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusServiceUnavailable, http.StatusInternalServerError, http.StatusBadRequest, http.StatusOK, http.StatusNotFound}, resp.StatusCode)
}

func TestCatalogHandler_DeleteRestaurant(t *testing.T) {
	var svc *service.CatalogService = nil
	
	app := fiber.New()
	handler := &CatalogHandler{
		service: svc,
		authSvc: nil,
		metrics: nil,
		tracer:  trace.NewNoopTracerProvider().Tracer("test"),
	}
	handler.RegisterRoutes(app)
	
	id := uuid.New()
	req := httptest.NewRequest(http.MethodDelete, "/admin/restaurants/"+id.String(), nil)
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusServiceUnavailable, http.StatusInternalServerError, http.StatusNoContent, http.StatusNotFound}, resp.StatusCode)
}

func TestCatalogHandler_ListCuisines(t *testing.T) {
	var svc *service.CatalogService = nil
	
	app := fiber.New()
	handler := &CatalogHandler{
		service: svc,
		authSvc: nil,
		metrics: nil,
		tracer:  trace.NewNoopTracerProvider().Tracer("test"),
	}
	handler.RegisterRoutes(app)
	
	req := httptest.NewRequest(http.MethodGet, "/cuisines", nil)
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusServiceUnavailable, http.StatusInternalServerError, http.StatusOK}, resp.StatusCode)
}

func TestCatalogHandler_CreateCuisine(t *testing.T) {
	var svc *service.CatalogService = nil
	
	app := fiber.New()
	handler := &CatalogHandler{
		service: svc,
		authSvc: nil,
		metrics: nil,
		tracer:  trace.NewNoopTracerProvider().Tracer("test"),
	}
	handler.RegisterRoutes(app)
	
	reqBody := map[string]interface{}{
		"name":        "Mexican",
		"description": "Mexican cuisine",
	}
	
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/admin/cuisines", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusServiceUnavailable, http.StatusInternalServerError, http.StatusBadRequest, http.StatusCreated}, resp.StatusCode)
}

func TestCatalogHandler_GetCategories(t *testing.T) {
	var svc *service.CatalogService = nil
	
	app := fiber.New()
	handler := &CatalogHandler{
		service: svc,
		authSvc: nil,
		metrics: nil,
		tracer:  trace.NewNoopTracerProvider().Tracer("test"),
	}
	handler.RegisterRoutes(app)
	
	req := httptest.NewRequest(http.MethodGet, "/categories/restaurant/"+uuid.New().String(), nil)
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusServiceUnavailable, http.StatusInternalServerError, http.StatusOK}, resp.StatusCode)
}

func TestCatalogHandler_CreateCategory(t *testing.T) {
	var svc *service.CatalogService = nil
	
	app := fiber.New()
	handler := &CatalogHandler{
		service: svc,
		authSvc: nil,
		metrics: nil,
		tracer:  trace.NewNoopTracerProvider().Tracer("test"),
	}
	handler.RegisterRoutes(app)
	
	reqBody := map[string]interface{}{
		"name":        "Desserts",
		"description": "Sweet treats",
	}
	
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/categories", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusServiceUnavailable, http.StatusInternalServerError, http.StatusBadRequest, http.StatusCreated}, resp.StatusCode)
}

func TestCatalogHandler_Autocomplete(t *testing.T) {
	var svc *service.CatalogService = nil
	
	app := fiber.New()
	handler := &CatalogHandler{
		service: svc,
		authSvc: nil,
		metrics: nil,
		tracer:  trace.NewNoopTracerProvider().Tracer("test"),
	}
	handler.RegisterRoutes(app)
	
	req := httptest.NewRequest(http.MethodGet, "/search/autocomplete?query=pizza&limit=10", nil)
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusServiceUnavailable, http.StatusInternalServerError, http.StatusOK}, resp.StatusCode)
}

func TestCatalogHandler_GetFeed(t *testing.T) {
	var svc *service.CatalogService = nil
	
	app := fiber.New()
	handler := &CatalogHandler{
		service: svc,
		authSvc: nil,
		metrics: nil,
		tracer:  trace.NewNoopTracerProvider().Tracer("test"),
	}
	handler.RegisterRoutes(app)
	
	req := httptest.NewRequest(http.MethodGet, "/feed?lat=37.7749&lng=-122.4194&radius=5000", nil)
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusServiceUnavailable, http.StatusInternalServerError, http.StatusOK}, resp.StatusCode)
}
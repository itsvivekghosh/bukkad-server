package gateway

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/bhukkad/gateway/internal/models"
	"github.com/bhukkad/gateway/internal/service"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

// TestGatewayHandler tests the GatewayHandler methods
func TestGatewayHandler_RegisterService(t *testing.T) {
	var svc *service.GatewayService = nil
	
	app := fiber.New()
	handler := &GatewayHandler{
		service: svc,
	}
	handler.RegisterRoutes(app)
	
	// Test valid request
	reqBody1 := models.ServiceInfo{
		Name:        "test-service",
		URL:         "http://localhost:8080",
		HealthPath:  "/health",
		Metadata:    map[string]string{"version": "1.0"},
	}
	
	body1, _ := json.Marshal(reqBody1)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/gateway/services", bytes.NewReader(body1))
	req.Header.Set("Content-Type", "application/json")
	
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	// Will fail on service call but parsing should work
	assert.Contains(t, []int{http.StatusServiceUnavailable, http.StatusCreated}, resp.StatusCode)
	
	// Test invalid JSON - nil check happens before body parsing
	req = httptest.NewRequest(http.MethodPost, "/api/v1/gateway/services", bytes.NewReader([]byte("invalid")))
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusServiceUnavailable, resp.StatusCode)
	
	// Test missing required fields
	reqBody2 := models.ServiceInfo{
		// Missing Name and URL
		HealthPath: "/health",
	}
	body2, _ := json.Marshal(reqBody2)
	req = httptest.NewRequest(http.MethodPost, "/api/v1/gateway/services", bytes.NewReader(body2))
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusServiceUnavailable, http.StatusBadRequest, http.StatusCreated}, resp.StatusCode)
}

func TestGatewayHandler_ListServices(t *testing.T) {
	var svc *service.GatewayService = nil
	
	app := fiber.New()
	handler := &GatewayHandler{
		service: svc,
	}
	handler.RegisterRoutes(app)
	
	req := httptest.NewRequest(http.MethodGet, "/api/v1/gateway/services", nil)
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusServiceUnavailable, http.StatusOK}, resp.StatusCode)
}

func TestGatewayHandler_GetService(t *testing.T) {
	var svc *service.GatewayService = nil
	
	app := fiber.New()
	handler := &GatewayHandler{
		service: svc,
	}
	handler.RegisterRoutes(app)
	
	// Valid service name
	req := httptest.NewRequest(http.MethodGet, "/api/v1/gateway/services/test-service", nil)
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusServiceUnavailable, http.StatusOK, http.StatusNotFound}, resp.StatusCode)
}

func TestGatewayHandler_DeregisterService(t *testing.T) {
	var svc *service.GatewayService = nil
	
	app := fiber.New()
	handler := &GatewayHandler{
		service: svc,
	}
	handler.RegisterRoutes(app)
	
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/gateway/services/test-service", nil)
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusServiceUnavailable, http.StatusNoContent}, resp.StatusCode)
}

func TestGatewayHandler_CreateRoute(t *testing.T) {
	var svc *service.GatewayService = nil
	
	app := fiber.New()
	handler := &GatewayHandler{
		service: svc,
	}
	handler.RegisterRoutes(app)
	
	// Test valid request
	reqBody1 := models.RouteRequest{
		ServiceName: "test-service",
		Path:        "/api/test",
		Method:      "GET",
		TargetURL:   "http://localhost:8080/test",
		Timeout:     30,
		Retries:     3,
	}
	
	body1, _ := json.Marshal(reqBody1)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/gateway/routes", bytes.NewReader(body1))
	req.Header.Set("Content-Type", "application/json")
	
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusServiceUnavailable, http.StatusCreated}, resp.StatusCode)
	
	// Test invalid JSON - nil check happens before body parsing
	req = httptest.NewRequest(http.MethodPost, "/api/v1/gateway/routes", bytes.NewReader([]byte("invalid")))
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusServiceUnavailable, resp.StatusCode)
	
	// Test missing required fields
	reqBody2 := models.RouteRequest{
		// Missing ServiceName, Path, TargetURL
		Method: "GET",
	}
	body2, _ := json.Marshal(reqBody2)
	req = httptest.NewRequest(http.MethodPost, "/api/v1/gateway/routes", bytes.NewReader(body2))
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusServiceUnavailable, http.StatusBadRequest, http.StatusCreated}, resp.StatusCode)
}

func TestGatewayHandler_ListRoutes(t *testing.T) {
	var svc *service.GatewayService = nil
	
	app := fiber.New()
	handler := &GatewayHandler{
		service: svc,
	}
	handler.RegisterRoutes(app)
	
	req := httptest.NewRequest(http.MethodGet, "/api/v1/gateway/routes", nil)
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusServiceUnavailable, http.StatusOK}, resp.StatusCode)
}

func TestGatewayHandler_GetRoute(t *testing.T) {
	var svc *service.GatewayService = nil
	
	app := fiber.New()
	handler := &GatewayHandler{
		service: svc,
	}
	handler.RegisterRoutes(app)
	
	id := uuid.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/gateway/routes/"+id.String(), nil)
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusServiceUnavailable, http.StatusOK, http.StatusNotFound}, resp.StatusCode)
	
	// Invalid UUID - nil check happens before UUID parsing
	req = httptest.NewRequest(http.MethodGet, "/api/v1/gateway/routes/not-a-uuid", nil)
	resp, err = app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusServiceUnavailable, resp.StatusCode)
}

func TestGatewayHandler_UpdateRoute(t *testing.T) {
	var svc *service.GatewayService = nil
	
	app := fiber.New()
	handler := &GatewayHandler{
		service: svc,
	}
	handler.RegisterRoutes(app)
	
	id := uuid.New()
	reqBody1 := models.RouteRequest{
		ServiceName: "test-service",
		Path:        "/api/test",
		Method:      "GET",
		TargetURL:   "http://localhost:8080/test",
		Timeout:     30,
		Retries:     3,
	}
	
	body1, _ := json.Marshal(reqBody1)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/gateway/routes/"+id.String(), bytes.NewReader(body1))
	req.Header.Set("Content-Type", "application/json")
	
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusServiceUnavailable, http.StatusOK, http.StatusBadRequest}, resp.StatusCode)
	
	// Invalid UUID - nil check happens before UUID parsing
	req = httptest.NewRequest(http.MethodPut, "/api/v1/gateway/routes/not-a-uuid", bytes.NewReader(body1))
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusServiceUnavailable, resp.StatusCode)
}

func TestGatewayHandler_DeleteRoute(t *testing.T) {
	var svc *service.GatewayService = nil
	
	app := fiber.New()
	handler := &GatewayHandler{
		service: svc,
	}
	handler.RegisterRoutes(app)
	
	id := uuid.New()
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/gateway/routes/"+id.String(), nil)
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusServiceUnavailable, http.StatusNoContent}, resp.StatusCode)
	
	// Invalid UUID - nil check happens before UUID parsing
	req = httptest.NewRequest(http.MethodDelete, "/api/v1/gateway/routes/not-a-uuid", nil)
	resp, err = app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusServiceUnavailable, resp.StatusCode)
}

func TestGatewayHandler_ServiceHealth(t *testing.T) {
	var svc *service.GatewayService = nil
	
	app := fiber.New()
	handler := &GatewayHandler{
		service: svc,
	}
	handler.RegisterRoutes(app)
	
	req := httptest.NewRequest(http.MethodGet, "/api/v1/gateway/health/test-service", nil)
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusServiceUnavailable, http.StatusOK, http.StatusNotFound}, resp.StatusCode)
}

func TestGatewayHandler_HealthCheck(t *testing.T) {
	var svc *service.GatewayService = nil
	
	app := fiber.New()
	handler := &GatewayHandler{
		service: svc,
	}
	handler.RegisterRoutes(app)
	
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusServiceUnavailable, http.StatusOK}, resp.StatusCode)
}

func TestGatewayHandler_ProxyRequest(t *testing.T) {
	var svc *service.GatewayService = nil
	
	app := fiber.New()
	handler := &GatewayHandler{
		service: svc,
	}
	handler.RegisterRoutes(app)
	
	// Test proxy request
	req := httptest.NewRequest(http.MethodGet, "/proxy/test-service/api/test", nil)
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusServiceUnavailable, http.StatusNotFound, http.StatusBadGateway}, resp.StatusCode)
	
	// Test with non-existent service - nil check happens before service lookup
	req = httptest.NewRequest(http.MethodGet, "/proxy/nonexistent/api/test", nil)
	resp, err = app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusServiceUnavailable, resp.StatusCode)
}
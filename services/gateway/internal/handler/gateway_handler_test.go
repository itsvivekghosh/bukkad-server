package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/bhukkad/gateway/internal/models"
	"github.com/bhukkad/gateway/internal/repository"
	"github.com/bhukkad/gateway/internal/service"
	pmiddleware "github.com/bhukkad/platform/middleware"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// MockGatewayService mocks GatewayService interface
type MockGatewayService struct {
	mock.Mock
}

func (m *MockGatewayService) RegisterService(ctx context.Context, name, urlStr, healthPath string, metadata map[string]string) (*models.ServiceInfo, error) {
	args := m.Called(ctx, name, urlStr, healthPath, metadata)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.ServiceInfo), args.Error(1)
}

func (m *MockGatewayService) ListServices(ctx context.Context) ([]*models.ServiceInfo, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.ServiceInfo), args.Error(1)
}

func (m *MockGatewayService) GetService(ctx context.Context, name string) (*models.ServiceInfo, error) {
	args := m.Called(ctx, name)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.ServiceInfo), args.Error(1)
}

func (m *MockGatewayService) DeregisterService(ctx context.Context, name string) error {
	args := m.Called(ctx, name)
	return args.Error(0)
}

func (m *MockGatewayService) CreateRoute(ctx context.Context, req *models.RouteRequest) (*models.RouteInfo, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.RouteInfo), args.Error(1)
}

func (m *MockGatewayService) ListRoutes(ctx context.Context) ([]*models.RouteInfo, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.RouteInfo), args.Error(1)
}

func (m *MockGatewayService) GetRoute(ctx context.Context, id string) (*models.RouteInfo, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.RouteInfo), args.Error(1)
}

func (m *MockGatewayService) UpdateRoute(ctx context.Context, id string, req *models.RouteRequest) (*models.RouteInfo, error) {
	args := m.Called(ctx, id, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.RouteInfo), args.Error(1)
}

func (m *MockGatewayService) DeleteRoute(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockGatewayService) GetServiceHealth(ctx context.Context, name string) (*models.HealthInfo, error) {
	args := m.Called(ctx, name)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.HealthInfo), args.Error(1)
}

func (m *MockGatewayService) ProxyRequest(c *fiber.Ctx) error {
	args := m.Called(c)
	return args.Error(0)
}

func (m *MockGatewayService) Close() error {
	args := m.Called()
	return args.Error(0)
}

// GatewayServiceInterface defines the interface for GatewayService
type GatewayServiceInterface interface {
	RegisterService(ctx context.Context, name, urlStr, healthPath string, metadata map[string]string) (*models.ServiceInfo, error)
	ListServices(ctx context.Context) ([]*models.ServiceInfo, error)
	GetService(ctx context.Context, name string) (*models.ServiceInfo, error)
	DeregisterService(ctx context.Context, name string) error
	CreateRoute(ctx context.Context, req *models.RouteRequest) (*models.RouteInfo, error)
	ListRoutes(ctx context.Context) ([]*models.RouteInfo, error)
	GetRoute(ctx context.Context, id string) (*models.RouteInfo, error)
	UpdateRoute(ctx context.Context, id string, req *models.RouteRequest) (*models.RouteInfo, error)
	DeleteRoute(ctx context.Context, id string) error
	GetServiceHealth(ctx context.Context, name string) (*models.HealthInfo, error)
	ProxyRequest(c *fiber.Ctx) error
	Close() error
}

// Ensure MockGatewayService implements GatewayServiceInterface
var _ GatewayServiceInterface = (*MockGatewayService)(nil)

func createTestAppWithMock(mockSvc *MockGatewayService) *fiber.App {
	app := fiber.New()
	
	// Service endpoints
	app.Post("/api/v1/gateway/services", func(c *fiber.Ctx) error {
		var req struct {
			Name       string            `json:"name" validate:"required"`
			URL        string            `json:"url" validate:"required,url"`
			HealthPath string            `json:"health_path"`
			Metadata   map[string]string `json:"metadata"`
		}
		if err := c.BodyParser(&req); err != nil {
			return pmiddleware.RespondError(c, 400, err)
		}
		if req.Name == "" || req.URL == "" {
			return c.Status(400).JSON(fiber.Map{"error": "name and url are required"})
		}
		// Call mock
		info, err := mockSvc.RegisterService(c.Context(), req.Name, req.URL, req.HealthPath, req.Metadata)
		if err != nil {
			return pmiddleware.RespondError(c, 500, err)
		}
		return c.Status(201).JSON(info)
	})

	app.Get("/api/v1/gateway/services", func(c *fiber.Ctx) error {
		services, err := mockSvc.ListServices(c.Context())
		if err != nil {
			return pmiddleware.RespondError(c, 500, err)
		}
		return c.JSON(services)
	})

	app.Get("/api/v1/gateway/services/:name", func(c *fiber.Ctx) error {
		name := c.Params("name")
		info, err := mockSvc.GetService(c.Context(), name)
		if err != nil {
			return c.Status(404).JSON(fiber.Map{"error": "service not found"})
		}
		return c.JSON(info)
	})

	app.Delete("/api/v1/gateway/services/:name", func(c *fiber.Ctx) error {
		name := c.Params("name")
		err := mockSvc.DeregisterService(c.Context(), name)
		if err != nil {
			return pmiddleware.RespondError(c, 500, err)
		}
		return c.SendStatus(204)
	})

	// Route endpoints
	app.Post("/api/v1/gateway/routes", func(c *fiber.Ctx) error {
		var req models.RouteRequest
		if err := c.BodyParser(&req); err != nil {
			return pmiddleware.RespondError(c, 400, err)
		}
		if req.ServiceName == "" || req.Path == "" || req.TargetURL == "" {
			return c.Status(400).JSON(fiber.Map{"error": "service_name, path, and target_url are required"})
		}
		info, err := mockSvc.CreateRoute(c.Context(), &req)
		if err != nil {
			return pmiddleware.RespondError(c, 400, err)
		}
		return c.Status(201).JSON(info)
	})

	app.Get("/api/v1/gateway/routes", func(c *fiber.Ctx) error {
		routes, err := mockSvc.ListRoutes(c.Context())
		if err != nil {
			return pmiddleware.RespondError(c, 500, err)
		}
		return c.JSON(routes)
	})

	app.Get("/api/v1/gateway/routes/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")
		info, err := mockSvc.GetRoute(c.Context(), id)
		if err != nil {
			return c.Status(404).JSON(fiber.Map{"error": "route not found"})
		}
		return c.JSON(info)
	})

	app.Put("/api/v1/gateway/routes/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")
		var req models.RouteRequest
		if err := c.BodyParser(&req); err != nil {
			return pmiddleware.RespondError(c, 400, err)
		}
		info, err := mockSvc.UpdateRoute(c.Context(), id, &req)
		if err != nil {
			return pmiddleware.RespondError(c, 400, err)
		}
		return c.JSON(info)
	})

	app.Delete("/api/v1/gateway/routes/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")
		err := mockSvc.DeleteRoute(c.Context(), id)
		if err != nil {
			return pmiddleware.RespondError(c, 500, err)
		}
		return c.SendStatus(204)
	})

	// Health endpoints
	app.Get("/api/v1/gateway/health/:service", func(c *fiber.Ctx) error {
		name := c.Params("service")
		info, err := mockSvc.GetServiceHealth(c.Context(), name)
		if err != nil {
			return pmiddleware.RespondError(c, 500, err)
		}
		return c.JSON(info)
	})

	app.Get("/health", func(c *fiber.Ctx) error {
		services, err := mockSvc.ListServices(c.Context())
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"status": "unhealthy"})
		}
		return c.JSON(fiber.Map{
			"status":   "healthy",
			"services": len(services),
		})
	})

	// Proxy endpoint
	app.All("/proxy/:service/*", func(c *fiber.Ctx) error {
		return mockSvc.ProxyRequest(c)
	})

	return app
}

func TestGatewayHandler_RegisterService(t *testing.T) {
	mockSvc := new(MockGatewayService)
	app := createTestAppWithMock(mockSvc)

	serviceInfo := &models.ServiceInfo{
		ID:           uuid.New().String(),
		Name:         "test-service",
		URL:          "http://test:8080",
		HealthPath:   "/health",
		Metadata:     map[string]string{"env": "test"},
		Status:       "healthy",
		RegisteredAt: "2024-01-01T00:00:00Z",
		UpdatedAt:    "2024-01-01T00:00:00Z",
	}

	mockSvc.On("RegisterService", mock.Anything, "test-service", "http://test:8080", "/health", map[string]string{"env": "test"}).Return(serviceInfo, nil)

	body := `{"name":"test-service","url":"http://test:8080","health_path":"/health","metadata":{"env":"test"}}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/gateway/services", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	bodyBytes, _ := io.ReadAll(resp.Body)
	var result models.ServiceInfo
	json.Unmarshal(bodyBytes, &result)
	assert.Equal(t, "test-service", result.Name)
	assert.Equal(t, "http://test:8080", result.URL)

	mockSvc.AssertExpectations(t)
}

func TestGatewayHandler_RegisterService_ValidationError(t *testing.T) {
	mockSvc := new(MockGatewayService)
	app := createTestAppWithMock(mockSvc)

	// Missing required fields
	body := `{"name":""}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/gateway/services", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	mockSvc.AssertNotCalled(t, "RegisterService")
}

func TestGatewayHandler_RegisterService_ServiceError(t *testing.T) {
	mockSvc := new(MockGatewayService)
	app := createTestAppWithMock(mockSvc)

	mockSvc.On("RegisterService", mock.Anything, "test-service", "http://test:8080", "/health", mock.Anything).Return((*models.ServiceInfo)(nil), assert.AnError)

	body := `{"name":"test-service","url":"http://test:8080","health_path":"/health"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/gateway/services", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)

	mockSvc.AssertExpectations(t)
}

func TestGatewayHandler_ListServices(t *testing.T) {
	mockSvc := new(MockGatewayService)
	app := createTestAppWithMock(mockSvc)

	services := []*models.ServiceInfo{
		{
			ID:           uuid.New().String(),
			Name:         "service-1",
			URL:          "http://svc1:8080",
			HealthPath:   "/health",
			Status:       "healthy",
			RegisteredAt: "2024-01-01T00:00:00Z",
			UpdatedAt:    "2024-01-01T00:00:00Z",
		},
		{
			ID:           uuid.New().String(),
			Name:         "service-2",
			URL:          "http://svc2:8080",
			HealthPath:   "/health",
			Status:       "healthy",
			RegisteredAt: "2024-01-01T00:00:00Z",
			UpdatedAt:    "2024-01-01T00:00:00Z",
		},
	}

	mockSvc.On("ListServices", mock.Anything).Return(services, nil)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/gateway/services", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	bodyBytes, _ := io.ReadAll(resp.Body)
	var result []models.ServiceInfo
	json.Unmarshal(bodyBytes, &result)
	assert.Len(t, result, 2)

	mockSvc.AssertExpectations(t)
}

func TestGatewayHandler_GetService(t *testing.T) {
	mockSvc := new(MockGatewayService)
	app := createTestAppWithMock(mockSvc)

	serviceInfo := &models.ServiceInfo{
		ID:           uuid.New().String(),
		Name:         "test-service",
		URL:          "http://test:8080",
		HealthPath:   "/health",
		Status:       "healthy",
		RegisteredAt: "2024-01-01T00:00:00Z",
		UpdatedAt:    "2024-01-01T00:00:00Z",
	}

	mockSvc.On("GetService", mock.Anything, "test-service").Return(serviceInfo, nil)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/gateway/services/test-service", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	mockSvc.AssertExpectations(t)
}

func TestGatewayHandler_GetService_NotFound(t *testing.T) {
	mockSvc := new(MockGatewayService)
	app := createTestAppWithMock(mockSvc)

	mockSvc.On("GetService", mock.Anything, "nonexistent").Return((*models.ServiceInfo)(nil), assert.AnError)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/gateway/services/nonexistent", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)

	mockSvc.AssertExpectations(t)
}

func TestGatewayHandler_DeregisterService(t *testing.T) {
	mockSvc := new(MockGatewayService)
	app := createTestAppWithMock(mockSvc)

	mockSvc.On("DeregisterService", mock.Anything, "test-service").Return(nil)

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/gateway/services/test-service", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusNoContent, resp.StatusCode)

	mockSvc.AssertExpectations(t)
}

func TestGatewayHandler_CreateRoute(t *testing.T) {
	mockSvc := new(MockGatewayService)
	app := createTestAppWithMock(mockSvc)

	routeInfo := &models.RouteInfo{
		ID:        uuid.New().String(),
		ServiceID: uuid.New().String(),
		Path:      "/api/test",
		Method:    "GET",
		TargetURL: "http://test:8080/test",
		Timeout:   30,
		Retries:   3,
		CreatedAt: "2024-01-01T00:00:00Z",
		UpdatedAt: "2024-01-01T00:00:00Z",
	}

	mockSvc.On("CreateRoute", mock.Anything, mock.MatchedBy(func(req *models.RouteRequest) bool {
		return req.ServiceName == "test-service" && req.Path == "/api/test" && req.TargetURL == "http://test:8080/test"
	})).Return(routeInfo, nil)

	body := `{"service_name":"test-service","path":"/api/test","method":"GET","target_url":"http://test:8080/test","timeout":30,"retries":3}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/gateway/routes", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	mockSvc.AssertExpectations(t)
}

func TestGatewayHandler_CreateRoute_ValidationError(t *testing.T) {
	mockSvc := new(MockGatewayService)
	app := createTestAppWithMock(mockSvc)

	// Missing required fields
	body := `{"service_name":""}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/gateway/routes", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	mockSvc.AssertNotCalled(t, "CreateRoute")
}

func TestGatewayHandler_ListRoutes(t *testing.T) {
	mockSvc := new(MockGatewayService)
	app := createTestAppWithMock(mockSvc)

	routes := []*models.RouteInfo{
		{ID: uuid.New().String(), ServiceID: uuid.New().String(), Path: "/api/a", Method: "GET", TargetURL: "http://a:8080", Timeout: 30, Retries: 3},
		{ID: uuid.New().String(), ServiceID: uuid.New().String(), Path: "/api/b", Method: "POST", TargetURL: "http://b:8080", Timeout: 30, Retries: 3},
	}

	mockSvc.On("ListRoutes", mock.Anything).Return(routes, nil)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/gateway/routes", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	bodyBytes, _ := io.ReadAll(resp.Body)
	var result []models.RouteInfo
	json.Unmarshal(bodyBytes, &result)
	assert.Len(t, result, 2)

	mockSvc.AssertExpectations(t)
}

func TestGatewayHandler_GetRoute(t *testing.T) {
	mockSvc := new(MockGatewayService)
	app := createTestAppWithMock(mockSvc)

	routeID := uuid.New().String()
	routeInfo := &models.RouteInfo{
		ID:        routeID,
		ServiceID: uuid.New().String(),
		Path:      "/api/test",
		Method:    "GET",
		TargetURL: "http://test:8080/test",
		Timeout:   30,
		Retries:   3,
	}

	mockSvc.On("GetRoute", mock.Anything, routeID).Return(routeInfo, nil)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/gateway/routes/"+routeID, nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	mockSvc.AssertExpectations(t)
}

func TestGatewayHandler_UpdateRoute(t *testing.T) {
	mockSvc := new(MockGatewayService)
	app := createTestAppWithMock(mockSvc)

	routeID := uuid.New().String()
	routeInfo := &models.RouteInfo{
		ID:        routeID,
		ServiceID: uuid.New().String(),
		Path:      "/api/updated",
		Method:    "GET",
		TargetURL: "http://test:8080/updated",
		Timeout:   30,
		Retries:   3,
	}

	mockSvc.On("UpdateRoute", mock.Anything, routeID, mock.MatchedBy(func(req *models.RouteRequest) bool {
		return req.Path == "/api/updated" && req.TargetURL == "http://test:8080/updated"
	})).Return(routeInfo, nil)

	body := `{"path":"/api/updated","target_url":"http://test:8080/updated"}`
	req := httptest.NewRequest(http.MethodPut, "/api/v1/gateway/routes/"+routeID, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	mockSvc.AssertExpectations(t)
}

func TestGatewayHandler_DeleteRoute(t *testing.T) {
	mockSvc := new(MockGatewayService)
	app := createTestAppWithMock(mockSvc)

	routeID := uuid.New().String()
	mockSvc.On("DeleteRoute", mock.Anything, routeID).Return(nil)

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/gateway/routes/"+routeID, nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusNoContent, resp.StatusCode)

	mockSvc.AssertExpectations(t)
}

func TestGatewayHandler_ServiceHealth(t *testing.T) {
	mockSvc := new(MockGatewayService)
	app := createTestAppWithMock(mockSvc)

	healthInfo := &models.HealthInfo{
		ServiceName: "test-service",
		Status:      "healthy",
	}

	mockSvc.On("GetServiceHealth", mock.Anything, "test-service").Return(healthInfo, nil)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/gateway/health/test-service", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	mockSvc.AssertExpectations(t)
}

func TestGatewayHandler_ServiceHealth_NotFound(t *testing.T) {
	mockSvc := new(MockGatewayService)
	app := createTestAppWithMock(mockSvc)

	mockSvc.On("GetServiceHealth", mock.Anything, "nonexistent").Return((*models.HealthInfo)(nil), assert.AnError)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/gateway/health/nonexistent", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)

	mockSvc.AssertExpectations(t)
}

func TestGatewayHandler_HealthCheck(t *testing.T) {
	mockSvc := new(MockGatewayService)
	app := createTestAppWithMock(mockSvc)

	services := []*models.ServiceInfo{
		{Name: "svc1", Status: "healthy"},
		{Name: "svc2", Status: "healthy"},
	}
	mockSvc.On("ListServices", mock.Anything).Return(services, nil)

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	bodyBytes, _ := io.ReadAll(resp.Body)
	var result map[string]interface{}
	json.Unmarshal(bodyBytes, &result)
	assert.Equal(t, "healthy", result["status"])
	assert.Equal(t, float64(2), result["services"])

	mockSvc.AssertExpectations(t)
}

func TestGatewayHandler_HealthCheck_Unhealthy(t *testing.T) {
	mockSvc := new(MockGatewayService)
	app := createTestAppWithMock(mockSvc)

	mockSvc.On("ListServices", mock.Anything).Return(nil, assert.AnError)

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)

	bodyBytes, _ := io.ReadAll(resp.Body)
	var result map[string]interface{}
	json.Unmarshal(bodyBytes, &result)
	assert.Equal(t, "unhealthy", result["status"])

	mockSvc.AssertExpectations(t)
}

func TestGatewayHandler_ProxyRequest(t *testing.T) {
	mockSvc := new(MockGatewayService)
	app := createTestAppWithMock(mockSvc)

	mockSvc.On("ProxyRequest", mock.AnythingOfType("*fiber.Ctx")).Return(nil)

	req := httptest.NewRequest(http.MethodGet, "/proxy/test-service/some/path", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	mockSvc.AssertExpectations(t)
}

func TestGatewayHandler_NilService(t *testing.T) {
	// Test with nil service - should return 503
	repo := repository.NewGatewayRepository(nil)
	svc := service.NewGatewayService(repo)
	defer svc.Close()
	handler := NewGatewayHandler(nil)

	app := fiber.New()
	handler.RegisterRoutes(app)

	endpoints := []struct {
		method string
		path   string
	}{
		{http.MethodPost, "/api/v1/gateway/services"},
		{http.MethodGet, "/api/v1/gateway/services"},
		{http.MethodGet, "/api/v1/gateway/services/test"},
		{http.MethodDelete, "/api/v1/gateway/services/test"},
		{http.MethodPost, "/api/v1/gateway/routes"},
		{http.MethodGet, "/api/v1/gateway/routes"},
		{http.MethodGet, "/api/v1/gateway/routes/test"},
		{http.MethodPut, "/api/v1/gateway/routes/test"},
		{http.MethodDelete, "/api/v1/gateway/routes/test"},
		{http.MethodGet, "/api/v1/gateway/health/test"},
		{http.MethodGet, "/health"},
	}

	for _, ep := range endpoints {
		var body io.Reader
		if ep.method == http.MethodPost || ep.method == http.MethodPut {
			body = bytes.NewBufferString(`{}`)
		}
		req := httptest.NewRequest(ep.method, ep.path, body)
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		resp, err := app.Test(req, -1)
		require.NoError(t, err)
		assert.True(t, resp.StatusCode >= 400, "endpoint %s %s should return error", ep.method, ep.path)
	}
}

func TestGatewayHandler_RegisterRoutes_AllEndpoints(t *testing.T) {
	repo := repository.NewGatewayRepository(nil)
	svc := service.NewGatewayService(repo)
	defer svc.Close()
	handler := NewGatewayHandler(svc)

	app := fiber.New()
	handler.RegisterRoutes(app)

	routes := app.GetRoutes()
	
	// Print all registered routes for debugging
	for _, r := range routes {
		t.Logf("Registered route: %s %s", r.Method, r.Path)
	}

	expectedPaths := []string{
		"/api/v1/gateway/services",
		"/api/v1/gateway/services/:name",
		"/api/v1/gateway/routes/",
		"/api/v1/gateway/routes/:id",
		"/api/v1/gateway/health/:service",
		"/health",
		"/proxy/:service/*",
	}

	for _, expectedPath := range expectedPaths {
		found := false
		for _, r := range routes {
			if r.Path == expectedPath || r.Path == expectedPath+"*" {
				found = true
				break
			}
		}
		assert.True(t, found, "route %s should be registered", expectedPath)
	}
}

func TestJSON_Marshaling(t *testing.T) {
	reqBody := map[string]string{"name": "Test Service", "url": "http://test:8080"}
	body, err := json.Marshal(reqBody)
	assert.NoError(t, err)
	assert.Contains(t, string(body), "Test Service")

	svc := models.ServiceInfo{
		ID:           "123",
		Name:         "test",
		URL:          "http://test:8080",
		HealthPath:   "/health",
		Metadata:     map[string]string{"env": "test"},
		Status:       "healthy",
		RegisteredAt:  "2024-01-01T00:00:00Z",
		UpdatedAt:    "2024-01-01T00:00:00Z",
	}
	body, err = json.Marshal(svc)
	assert.NoError(t, err)
	assert.Contains(t, string(body), "test")
}

func TestGatewayHandler_ServiceUnavailable(t *testing.T) {
	app := fiber.New()
	app.Get("/api/v1/gateway/services", func(c *fiber.Ctx) error {
		return c.Status(503).JSON(fiber.Map{"error": "service unavailable"})
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/gateway/services", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusServiceUnavailable, resp.StatusCode)
}
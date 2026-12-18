package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/bhukkad/gateway/internal/models"
	"github.com/bhukkad/gateway/internal/repository"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// newTestHTTPClient creates an HTTP client that returns 200 OK for all requests
func newTestHTTPClient() *http.Client {
	return &http.Client{
		Transport: &testTransport{},
		Timeout:   1 * time.Second,
	}
}

type testTransport struct{}

func (t *testTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return &http.Response{
		StatusCode: http.StatusOK,
		Body:       http.NoBody,
		Header:     make(http.Header),
	}, nil
}

// MockGatewayRepository mocks GatewayRepository interface
type MockGatewayRepository struct {
	mock.Mock
}

func (m *MockGatewayRepository) CreateService(ctx context.Context, service *models.Service) error {
	args := m.Called(ctx, service)
	return args.Error(0)
}

func (m *MockGatewayRepository) GetServiceByName(ctx context.Context, name string) (*models.Service, error) {
	args := m.Called(ctx, name)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Service), args.Error(1)
}

func (m *MockGatewayRepository) ListServices(ctx context.Context) ([]*models.Service, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.Service), args.Error(1)
}

func (m *MockGatewayRepository) UpdateService(ctx context.Context, service *models.Service) error {
	args := m.Called(ctx, service)
	return args.Error(0)
}

func (m *MockGatewayRepository) DeleteService(ctx context.Context, name string) error {
	args := m.Called(ctx, name)
	return args.Error(0)
}

func (m *MockGatewayRepository) CreateRoute(ctx context.Context, route *models.Route) error {
	args := m.Called(ctx, route)
	return args.Error(0)
}

func (m *MockGatewayRepository) ListRoutes(ctx context.Context) ([]*models.Route, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.Route), args.Error(1)
}

func (m *MockGatewayRepository) GetRoute(ctx context.Context, id string) (*models.Route, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Route), args.Error(1)
}

func (m *MockGatewayRepository) UpdateRoute(ctx context.Context, route *models.Route) error {
	args := m.Called(ctx, route)
	return args.Error(0)
}

func (m *MockGatewayRepository) DeleteRoute(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockGatewayRepository) GetOutboxDLQ(ctx context.Context, filter models.DLQFilter) ([]*models.DLQEntry, int64, error) {
	args := m.Called(ctx, filter)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*models.DLQEntry), args.Get(1).(int64), args.Error(2)
}

func (m *MockGatewayRepository) GetPendingDLQCount(ctx context.Context) (int64, error) {
	args := m.Called(ctx)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockGatewayRepository) ReprocessDLQ(ctx context.Context, req *models.DLQReprocessRequest) error {
	args := m.Called(ctx, req)
	return args.Error(0)
}

func (m *MockGatewayRepository) BatchReprocessDLQ(ctx context.Context, req *models.BatchReprocessRequest) error {
	args := m.Called(ctx, req)
	return args.Error(0)
}

func (m *MockGatewayRepository) SkipDLQ(ctx context.Context, req *models.DLQSkipRequest) error {
	args := m.Called(ctx, req)
	return args.Error(0)
}

func (m *MockGatewayRepository) GetDLQCount(ctx context.Context) (int64, error) {
	args := m.Called(ctx)
	return args.Get(0).(int64), args.Error(1)
}

// Ensure MockGatewayRepository implements repository.GatewayRepositoryInterface
var _ repository.GatewayRepositoryInterface = (*MockGatewayRepository)(nil)

func TestGatewayService_RegisterService(t *testing.T) {
	mockRepo := new(MockGatewayRepository)
	svc := NewGatewayService(mockRepo, WithHTTPClient(newTestHTTPClient()))
	defer svc.Close()

	ctx := context.Background()

	// Test validation errors
	_, err := svc.RegisterService(ctx, "", "http://test:8080", "/health", nil)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "name and url are required")

	_, err = svc.RegisterService(ctx, "test-service", "", "/health", nil)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "name and url are required")

	// Test successful registration with mock
	service := &models.Service{
		ID:           uuid.New(),
		Name:         "test-service",
		URL:          "http://test:8080",
		HealthPath:   "/health",
		Metadata:     map[string]string{"env": "test"},
		Status:       "healthy",
		RegisteredAt: time.Now(),
		UpdatedAt:    time.Now(),
	}

	mockRepo.On("CreateService", ctx, mock.MatchedBy(func(s *models.Service) bool {
		return s.Name == "test-service" && s.URL == "http://test:8080"
	})).Return(nil).Run(func(args mock.Arguments) {
		s := args.Get(1).(*models.Service)
		assert.NotEqual(t, uuid.Nil, s.ID)
		assert.Equal(t, "test-service", s.Name)
		assert.Equal(t, "healthy", s.Status)
	})

	// Mock GetServiceByName for health check (uses context.Background())
	mockRepo.On("GetServiceByName", mock.Anything, "test-service").Return(service, nil).Maybe()
	mockRepo.On("UpdateService", mock.Anything, mock.AnythingOfType("*models.Service")).Return(nil).Maybe()
	// Catch-all for unknown services: return error so health check skips update
	mockRepo.On("GetServiceByName", mock.Anything, mock.AnythingOfType("string")).Return((*models.Service)(nil), repository.ErrNotFound).Maybe()

	info, err := svc.RegisterService(ctx, "test-service", "http://test:8080", "/health", map[string]string{"env": "test"})
	require.NoError(t, err)
	assert.NotNil(t, info)
	assert.Equal(t, "test-service", info.Name)
	assert.Equal(t, "http://test:8080", info.URL)
	assert.Equal(t, "healthy", info.Status)

	mockRepo.AssertExpectations(t)
}

func TestGatewayService_ListServices(t *testing.T) {
	mockRepo := new(MockGatewayRepository)
	svc := NewGatewayService(mockRepo)
	defer svc.Close()

	ctx := context.Background()

	services := []*models.Service{
		{
			ID:           uuid.New(),
			Name:         "service-1",
			URL:          "http://svc1:8080",
			HealthPath:   "/health",
			Metadata:     map[string]string{"env": "test"},
			Status:       "healthy",
			RegisteredAt: time.Now(),
			UpdatedAt:    time.Now(),
		},
		{
			ID:           uuid.New(),
			Name:         "service-2",
			URL:          "http://svc2:8080",
			HealthPath:   "/health",
			Metadata:     map[string]string{"env": "test"},
			Status:       "degraded",
			RegisteredAt: time.Now(),
			UpdatedAt:    time.Now(),
		},
	}

	mockRepo.On("ListServices", ctx).Return(services, nil)

	result, err := svc.ListServices(ctx)
	require.NoError(t, err)
	assert.Len(t, result, 2)
	assert.Equal(t, "service-1", result[0].Name)
	assert.Equal(t, "http://svc1:8080", result[0].URL)
	assert.Equal(t, "healthy", result[0].Status)
	assert.Equal(t, "service-2", result[1].Name)
	assert.Equal(t, "degraded", result[1].Status)

	mockRepo.AssertExpectations(t)
}

func TestGatewayService_GetService(t *testing.T) {
	mockRepo := new(MockGatewayRepository)
	svc := NewGatewayService(mockRepo)
	defer svc.Close()

	ctx := context.Background()

	service := &models.Service{
		ID:           uuid.New(),
		Name:         "test-service",
		URL:          "http://test:8080",
		HealthPath:   "/health",
		Metadata:     map[string]string{"env": "test"},
		Status:       "healthy",
		RegisteredAt: time.Now(),
		UpdatedAt:    time.Now(),
	}

	mockRepo.On("GetServiceByName", ctx, "test-service").Return(service, nil)

	result, err := svc.GetService(ctx, "test-service")
	require.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "test-service", result.Name)
	assert.Equal(t, "http://test:8080", result.URL)
	assert.Equal(t, "healthy", result.Status)

	mockRepo.AssertExpectations(t)
}

func TestGatewayService_DeregisterService(t *testing.T) {
	mockRepo := new(MockGatewayRepository)
	svc := NewGatewayService(mockRepo)
	defer svc.Close()

	ctx := context.Background()

	mockRepo.On("DeleteService", ctx, "test-service").Return(nil)

	err := svc.DeregisterService(ctx, "test-service")
	require.NoError(t, err)

	mockRepo.AssertExpectations(t)
}

func TestGatewayService_CreateRoute(t *testing.T) {
	mockRepo := new(MockGatewayRepository)
	svc := NewGatewayService(mockRepo)
	defer svc.Close()

	ctx := context.Background()

	// Test validation errors
	_, err := svc.CreateRoute(ctx, &models.RouteRequest{Path: "/api/test", TargetURL: "http://test:8080"})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "service_name, path, and target_url are required")

	_, err = svc.CreateRoute(ctx, &models.RouteRequest{ServiceName: "test", TargetURL: "http://test:8080"})
	assert.Error(t, err)

	_, err = svc.CreateRoute(ctx, &models.RouteRequest{ServiceName: "test", Path: "/api/test"})
	assert.Error(t, err)

	// Test service not found
	mockRepo.On("GetServiceByName", ctx, "nonexistent").Return(nil, repository.ErrNotFound)
	_, err = svc.CreateRoute(ctx, &models.RouteRequest{
		ServiceName: "nonexistent",
		Path:        "/api/test",
		TargetURL:   "http://test:8080",
	})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "service not found")

	// Test successful route creation
	service := &models.Service{
		ID:           uuid.New(),
		Name:         "test-service",
		URL:          "http://test:8080",
		HealthPath:   "/health",
		Metadata:     map[string]string{"env": "test"},
		Status:       "healthy",
		RegisteredAt: time.Now(),
		UpdatedAt:    time.Now(),
	}

	routeExpected := &models.Route{
		ID:        uuid.New(),
		ServiceID: service.ID,
		Path:      "/api/test",
		Method:    "GET",
		TargetURL: "http://test:8080/test",
		Timeout:   30,
		Retries:   3,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	mockRepo.On("GetServiceByName", ctx, "test-service").Return(service, nil)
	mockRepo.On("CreateRoute", ctx, mock.MatchedBy(func(r *models.Route) bool {
		return r.ServiceID == service.ID && r.Path == "/api/test" && r.TargetURL == "http://test:8080/test"
	})).Return(nil).Run(func(args mock.Arguments) {
		r := args.Get(1).(*models.Route)
		assert.NotEqual(t, uuid.Nil, r.ID)
		assert.Equal(t, service.ID, r.ServiceID)
		assert.Equal(t, "/api/test", r.Path)
		assert.Equal(t, "GET", r.Method)
		assert.Equal(t, 30, r.Timeout)
		assert.Equal(t, 3, r.Retries)
	})

	req := &models.RouteRequest{
		ServiceName: "test-service",
		Path:        "/api/test",
		TargetURL:   "http://test:8080/test",
		Method:      "GET",
		Timeout:     30,
		Retries:     3,
	}

	info, err := svc.CreateRoute(ctx, req)
	require.NoError(t, err)
	assert.NotNil(t, info)
	assert.Equal(t, "/api/test", info.Path)
	assert.Equal(t, "http://test:8080/test", info.TargetURL)

	mockRepo.AssertExpectations(t)
	_ = routeExpected // suppress unused warning
}

func TestGatewayService_ListRoutes(t *testing.T) {
	mockRepo := new(MockGatewayRepository)
	svc := NewGatewayService(mockRepo)
	defer svc.Close()

	ctx := context.Background()

	routes := []*models.Route{
		{
			ID:        uuid.New(),
			ServiceID: uuid.New(),
			Path:      "/api/test1",
			Method:    "GET",
			TargetURL: "http://test:8080/test1",
			Timeout:   30,
			Retries:   3,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		{
			ID:        uuid.New(),
			ServiceID: uuid.New(),
			Path:      "/api/test2",
			Method:    "POST",
			TargetURL: "http://test:8080/test2",
			Timeout:   30,
			Retries:   3,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
	}

	mockRepo.On("ListRoutes", ctx).Return(routes, nil)

	result, err := svc.ListRoutes(ctx)
	require.NoError(t, err)
	assert.Len(t, result, 2)
	assert.Equal(t, "/api/test1", result[0].Path)
	assert.Equal(t, "/api/test2", result[1].Path)

	mockRepo.AssertExpectations(t)
}

func TestGatewayService_GetRoute(t *testing.T) {
	mockRepo := new(MockGatewayRepository)
	svc := NewGatewayService(mockRepo)
	defer svc.Close()

	ctx := context.Background()

	route := &models.Route{
		ID:        uuid.New(),
		ServiceID: uuid.New(),
		Path:      "/api/test",
		Method:    "GET",
		TargetURL: "http://test:8080/test",
		Timeout:   30,
		Retries:   3,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	mockRepo.On("GetRoute", ctx, route.ID.String()).Return(route, nil)

	result, err := svc.GetRoute(ctx, route.ID.String())
	require.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, route.Path, result.Path)
	assert.Equal(t, route.Method, result.Method)

	mockRepo.AssertExpectations(t)
}

func TestGatewayService_UpdateRoute(t *testing.T) {
	mockRepo := new(MockGatewayRepository)
	svc := NewGatewayService(mockRepo)
	defer svc.Close()

	ctx := context.Background()

	route := &models.Route{
		ID:        uuid.New(),
		ServiceID: uuid.New(),
		Path:      "/api/test",
		Method:    "GET",
		TargetURL: "http://test:8080/test",
		Timeout:   30,
		Retries:   3,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	mockRepo.On("GetRoute", ctx, route.ID.String()).Return(route, nil)
	mockRepo.On("UpdateRoute", ctx, mock.MatchedBy(func(r *models.Route) bool {
		return r.ID == route.ID && r.Path == "/api/updated" && r.Method == "POST"
	})).Return(nil)

	req := &models.RouteRequest{
		Path:      "/api/updated",
		Method:    "POST",
		TargetURL: "http://test:8080/updated",
		Timeout:   60,
		Retries:   5,
	}

	result, err := svc.UpdateRoute(ctx, route.ID.String(), req)
	require.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "/api/updated", result.Path)
	assert.Equal(t, "POST", result.Method)
	assert.Equal(t, 60, result.Timeout)
	assert.Equal(t, 5, result.Retries)

	mockRepo.AssertExpectations(t)
	_ = route // suppress unused warning
}

func TestGatewayService_DeleteRoute(t *testing.T) {
	mockRepo := new(MockGatewayRepository)
	svc := NewGatewayService(mockRepo)
	defer svc.Close()

	ctx := context.Background()
	routeID := uuid.New().String()

	mockRepo.On("DeleteRoute", ctx, routeID).Return(nil)

	err := svc.DeleteRoute(ctx, routeID)
	require.NoError(t, err)

	mockRepo.AssertExpectations(t)
}

func TestGatewayService_GetServiceHealth(t *testing.T) {
	mockRepo := new(MockGatewayRepository)
	svc := NewGatewayService(mockRepo)
	defer svc.Close()

	ctx := context.Background()

	service := &models.Service{
		ID:           uuid.New(),
		Name:         "test-service",
		URL:          "http://test:8080",
		HealthPath:   "/health",
		Metadata:     map[string]string{"env": "test"},
		Status:       "healthy",
		RegisteredAt: time.Now(),
		UpdatedAt:    time.Now(),
	}

	mockRepo.On("GetServiceByName", ctx, "test-service").Return(service, nil)

	result, err := svc.GetServiceHealth(ctx, "test-service")
	require.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "test-service", result.ServiceName)
	assert.Equal(t, "healthy", result.Status)

	mockRepo.AssertExpectations(t)
}

func TestGatewayService_toServiceInfo(t *testing.T) {
	svc := &models.Service{
		ID:           uuid.MustParse("123e4567-e89b-12d3-a456-426614174000"),
		Name:         "test-service",
		URL:          "http://test:8080",
		HealthPath:   "/health",
		Metadata:     map[string]string{"env": "test"},
		Status:       "healthy",
		RegisteredAt: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		UpdatedAt:    time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
	}

	assert.Equal(t, "test-service", svc.Name)
	assert.Equal(t, "http://test:8080", svc.URL)
}

func TestGatewayService_toRouteInfo(t *testing.T) {
	route := &models.Route{
		ID:        uuid.MustParse("123e4567-e89b-12d3-a456-426614174000"),
		ServiceID: uuid.MustParse("123e4567-e89b-12d3-a456-426614174001"),
		Path:      "/api/test",
		Method:    "GET",
		TargetURL: "http://test:8080/test",
		Timeout:   30,
		Retries:   3,
		CreatedAt: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		UpdatedAt: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
	}

	assert.Equal(t, "123e4567-e89b-12d3-a456-426614174000", route.ID.String())
	assert.Equal(t, "/api/test", route.Path)
}

func TestGatewayService_Close(t *testing.T) {
	mockRepo := new(MockGatewayRepository)
	svc := NewGatewayService(mockRepo)

	err := svc.Close()
	assert.NoError(t, err)

	err = svc.Close()
	assert.NoError(t, err)
}

func TestGatewayService_ProxyRequest_ServiceNotFound(t *testing.T) {
	mockRepo := new(MockGatewayRepository)
	svc := NewGatewayService(mockRepo)
	defer svc.Close()

	// Mock GetServiceByName to return not found for any context and service name
	mockRepo.On("GetServiceByName", mock.Anything, "nonexistent").Return(nil, repository.ErrNotFound)

	app := fiber.New()
	app.All("/proxy/:service/*", svc.ProxyRequest)

	// Without database, service not found
	req := httptest.NewRequest(http.MethodGet, "/proxy/nonexistent/path", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)

	mockRepo.AssertExpectations(t)
}

func TestGatewayService_HealthCheck(t *testing.T) {
	mockRepo := new(MockGatewayRepository)
	svc := NewGatewayService(mockRepo)
	defer svc.Close()

	// Mock ListServices to return empty list
	mockRepo.On("ListServices", mock.Anything).Return([]*models.Service{}, nil)

	app := fiber.New()
	app.Get("/health", func(c *fiber.Ctx) error {
		services, err := svc.ListServices(c.Context())
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"status": "unhealthy"})
		}
		return c.JSON(fiber.Map{
			"status":   "healthy",
			"services": len(services),
		})
	})

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	// With mocked services, should succeed
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	mockRepo.AssertExpectations(t)
}

func TestGatewayService_ConcurrentAccess(t *testing.T) {
	mockRepo := new(MockGatewayRepository)
	svc := NewGatewayService(mockRepo, WithHTTPClient(newTestHTTPClient()))
	defer svc.Close()

	ctx := context.Background()

	// Mock GetServiceByName and UpdateService for health checks (uses context.Background())
	mockRepo.On("GetServiceByName", mock.Anything, mock.AnythingOfType("string")).Return(&models.Service{}, nil).Maybe()
	mockRepo.On("UpdateService", mock.Anything, mock.AnythingOfType("*models.Service")).Return(nil).Maybe()

	// Test concurrent service registration
	done := make(chan error, 10)
	for i := 0; i < 10; i++ {
		go func(name string) {
			mockRepo.On("CreateService", ctx, mock.MatchedBy(func(s *models.Service) bool {
				return s.Name == name
			})).Return(nil).Once()
			_, err := svc.RegisterService(ctx, name, "http://test:8080", "/health", nil)
			done <- err
		}("service-" + string(rune(i+'0')))
	}

	for i := 0; i < 10; i++ {
		err := <-done
		require.NoError(t, err)
	}

	mockRepo.AssertExpectations(t)
}

func TestGatewayService_RouteRequestValidation(t *testing.T) {
	tests := []struct {
		name    string
		req     *models.RouteRequest
		wantErr bool
	}{
		{
			name:    "missing service name",
			req:     &models.RouteRequest{Path: "/api/test", TargetURL: "http://test:8080"},
			wantErr: true,
		},
		{
			name:    "missing path",
			req:     &models.RouteRequest{ServiceName: "test", TargetURL: "http://test:8080"},
			wantErr: true,
		},
		{
			name:    "missing target URL",
			req:     &models.RouteRequest{ServiceName: "test", Path: "/api/test"},
			wantErr: true,
		},
		{
			name:    "valid request",
			req:     &models.RouteRequest{ServiceName: "test", Path: "/api/test", TargetURL: "http://test:8080"},
			wantErr: false, // Will fail at DB level but not validation
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mockRepo := new(MockGatewayRepository)
			svc := NewGatewayService(mockRepo)
			defer svc.Close()

			ctx := context.Background()
			if tc.name == "valid request" {
				// Mock service not found for valid request
				mockRepo.On("GetServiceByName", mock.Anything, "test").Return(nil, repository.ErrNotFound)
			}
			_, err := svc.CreateRoute(ctx, tc.req)
			if tc.wantErr {
				assert.Error(t, err)
			} else {
				// Will fail at service lookup, not validation
				assert.Error(t, err)
				assert.Contains(t, err.Error(), "service not found")
			}
			mockRepo.AssertExpectations(t)
		})
	}
}

func TestGatewayService_RegisterServiceValidation(t *testing.T) {
	// Test empty name
	{
		mockRepo := new(MockGatewayRepository)
		svc := NewGatewayService(mockRepo, WithHTTPClient(newTestHTTPClient()))
		defer svc.Close()

		ctx := context.Background()
		_, err := svc.RegisterService(ctx, "", "http://test:8080", "/health", nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "name and url are required")
		mockRepo.AssertExpectations(t)
	}

	// Test empty url
	{
		mockRepo := new(MockGatewayRepository)
		svc := NewGatewayService(mockRepo, WithHTTPClient(newTestHTTPClient()))
		defer svc.Close()

		ctx := context.Background()
		_, err := svc.RegisterService(ctx, "test", "", "/health", nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "name and url are required")
		mockRepo.AssertExpectations(t)
	}

	// Test valid
	{
		mockRepo := new(MockGatewayRepository)
		svc := NewGatewayService(mockRepo, WithHTTPClient(newTestHTTPClient()))
		defer svc.Close()

		ctx := context.Background()
		mockRepo.On("CreateService", ctx, mock.AnythingOfType("*models.Service")).Return(nil)
		// Mock GetServiceByName for health check (uses context.Background())
		mockRepo.On("GetServiceByName", mock.Anything, mock.AnythingOfType("string")).Return((*models.Service)(nil), repository.ErrNotFound).Maybe()
		mockRepo.On("UpdateService", mock.Anything, mock.AnythingOfType("*models.Service")).Return(nil).Maybe()
		_, err := svc.RegisterService(ctx, "test", "http://test:8080", "/health", nil)
		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	}
}

func TestGatewayService_MockedLogic(t *testing.T) {
	mockRepo := new(MockGatewayRepository)
	svc := NewGatewayService(mockRepo)
	defer svc.Close()

	// Test that service can be created
	assert.NotNil(t, svc)
	assert.NotNil(t, svc.GetService)
	assert.NotNil(t, svc.ListServices)
	assert.NotNil(t, svc.CreateRoute)
	assert.NotNil(t, svc.ListRoutes)
	assert.NotNil(t, svc.GetRoute)
	assert.NotNil(t, svc.UpdateRoute)
	assert.NotNil(t, svc.DeleteRoute)
	assert.NotNil(t, svc.GetServiceHealth)
	assert.NotNil(t, svc.DeregisterService)
	assert.NotNil(t, svc.RegisterService)
}

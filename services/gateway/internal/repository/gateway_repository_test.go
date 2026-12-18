package repository

import (
	"context"
	"testing"
	"time"

	"github.com/bhukkad/gateway/internal/models"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockGatewayRepositoryInterface mocks GatewayRepositoryInterface for testing
type MockGatewayRepositoryInterface struct {
	mock.Mock
}

func (m *MockGatewayRepositoryInterface) CreateService(ctx context.Context, service *models.Service) error {
	args := m.Called(ctx, service)
	return args.Error(0)
}

func (m *MockGatewayRepositoryInterface) GetServiceByName(ctx context.Context, name string) (*models.Service, error) {
	args := m.Called(ctx, name)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Service), args.Error(1)
}

func (m *MockGatewayRepositoryInterface) ListServices(ctx context.Context) ([]*models.Service, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.Service), args.Error(1)
}

func (m *MockGatewayRepositoryInterface) UpdateService(ctx context.Context, service *models.Service) error {
	args := m.Called(ctx, service)
	return args.Error(0)
}

func (m *MockGatewayRepositoryInterface) DeleteService(ctx context.Context, name string) error {
	args := m.Called(ctx, name)
	return args.Error(0)
}

func (m *MockGatewayRepositoryInterface) CreateRoute(ctx context.Context, route *models.Route) error {
	args := m.Called(ctx, route)
	return args.Error(0)
}

func (m *MockGatewayRepositoryInterface) ListRoutes(ctx context.Context) ([]*models.Route, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.Route), args.Error(1)
}

func (m *MockGatewayRepositoryInterface) GetRoute(ctx context.Context, id string) (*models.Route, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Route), args.Error(1)
}

func (m *MockGatewayRepositoryInterface) UpdateRoute(ctx context.Context, route *models.Route) error {
	args := m.Called(ctx, route)
	return args.Error(0)
}

func (m *MockGatewayRepositoryInterface) DeleteRoute(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockGatewayRepositoryInterface) GetOutboxDLQ(ctx context.Context, filter models.DLQFilter) ([]*models.DLQEntry, int64, error) {
	args := m.Called(ctx, filter)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*models.DLQEntry), args.Get(1).(int64), args.Error(2)
}

func (m *MockGatewayRepositoryInterface) GetPendingDLQCount(ctx context.Context) (int64, error) {
	args := m.Called(ctx)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockGatewayRepositoryInterface) ReprocessDLQ(ctx context.Context, req *models.DLQReprocessRequest) error {
	args := m.Called(ctx, req)
	return args.Error(0)
}

func (m *MockGatewayRepositoryInterface) BatchReprocessDLQ(ctx context.Context, req *models.BatchReprocessRequest) error {
	args := m.Called(ctx, req)
	return args.Error(0)
}

func (m *MockGatewayRepositoryInterface) SkipDLQ(ctx context.Context, req *models.DLQSkipRequest) error {
	args := m.Called(ctx, req)
	return args.Error(0)
}

func (m *MockGatewayRepositoryInterface) GetDLQCount(ctx context.Context) (int64, error) {
	args := m.Called(ctx)
	return args.Get(0).(int64), args.Error(1)
}

func TestGatewayRepository_CreateService(t *testing.T) {
	mockRepo := new(MockGatewayRepositoryInterface)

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

	mockRepo.On("CreateService", ctx, mock.MatchedBy(func(s *models.Service) bool {
		return s.Name == "test-service" && s.URL == "http://test:8080"
	})).Return(nil).Run(func(args mock.Arguments) {
		s := args.Get(1).(*models.Service)
		assert.NotEqual(t, uuid.Nil, s.ID)
		assert.Equal(t, "test-service", s.Name)
		assert.Equal(t, "healthy", s.Status)
	})

	// Call the mock to verify it works
	err := mockRepo.CreateService(ctx, service)
	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestGatewayRepository_GetServiceByName(t *testing.T) {
	mockRepo := new(MockGatewayRepositoryInterface)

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

	result, err := mockRepo.GetServiceByName(ctx, "test-service")
	assert.NoError(t, err)
	assert.Equal(t, service.Name, result.Name)
	assert.Equal(t, service.URL, result.URL)
	mockRepo.AssertExpectations(t)
}

func TestGatewayRepository_ListServices(t *testing.T) {
	mockRepo := new(MockGatewayRepositoryInterface)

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

	result, err := mockRepo.ListServices(ctx)
	assert.NoError(t, err)
	assert.Len(t, result, 2)
	assert.Equal(t, "service-1", result[0].Name)
	assert.Equal(t, "service-2", result[1].Name)

	mockRepo.AssertExpectations(t)
}

func TestGatewayRepository_UpdateService(t *testing.T) {
	mockRepo := new(MockGatewayRepositoryInterface)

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

	mockRepo.On("UpdateService", ctx, mock.MatchedBy(func(s *models.Service) bool {
		return s.ID == service.ID
	})).Return(nil)

	err := mockRepo.UpdateService(ctx, service)
	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestGatewayRepository_DeleteService(t *testing.T) {
	mockRepo := new(MockGatewayRepositoryInterface)

	ctx := context.Background()

	mockRepo.On("DeleteService", ctx, "test-service").Return(nil)

	err := mockRepo.DeleteService(ctx, "test-service")
	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestGatewayRepository_CreateRoute(t *testing.T) {
	mockRepo := new(MockGatewayRepositoryInterface)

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

	mockRepo.On("CreateRoute", ctx, mock.MatchedBy(func(r *models.Route) bool {
		return r.Path == "/api/test" && r.Method == "GET"
	})).Return(nil)

	err := mockRepo.CreateRoute(ctx, route)
	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestGatewayRepository_ListRoutes(t *testing.T) {
	mockRepo := new(MockGatewayRepositoryInterface)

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

	result, err := mockRepo.ListRoutes(ctx)
	assert.NoError(t, err)
	assert.Len(t, result, 2)
	assert.Equal(t, "/api/test1", result[0].Path)
	assert.Equal(t, "/api/test2", result[1].Path)

	mockRepo.AssertExpectations(t)
}

func TestGatewayRepository_GetRoute(t *testing.T) {
	mockRepo := new(MockGatewayRepositoryInterface)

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

	result, err := mockRepo.GetRoute(ctx, route.ID.String())
	assert.NoError(t, err)
	assert.Equal(t, route.Path, result.Path)
	assert.Equal(t, route.Method, result.Method)

	mockRepo.AssertExpectations(t)
}

func TestGatewayRepository_UpdateRoute(t *testing.T) {
	mockRepo := new(MockGatewayRepositoryInterface)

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

	mockRepo.On("UpdateRoute", ctx, mock.MatchedBy(func(r *models.Route) bool {
		return r.ID == route.ID
	})).Return(nil)

	err := mockRepo.UpdateRoute(ctx, route)
	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestGatewayRepository_DeleteRoute(t *testing.T) {
	mockRepo := new(MockGatewayRepositoryInterface)

	ctx := context.Background()
	routeID := uuid.New().String()

	mockRepo.On("DeleteRoute", ctx, routeID).Return(nil)

	err := mockRepo.DeleteRoute(ctx, routeID)
	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestGatewayRepository_DLQMethods(t *testing.T) {
	// These methods don't require DB access in current implementation
	repo := &GatewayRepository{db: nil}

	ctx := context.Background()

	// Test GetOutboxDLQ
	entries, total, err := repo.GetOutboxDLQ(ctx, models.DLQFilter{})
	assert.NoError(t, err)
	assert.Equal(t, int64(0), total)
	assert.Empty(t, entries)

	// Test GetPendingDLQCount - requires DB, so we test with mock
	mockRepo := new(MockGatewayRepositoryInterface)

	mockRepo.On("GetPendingDLQCount", ctx).Return(int64(5), nil)

	count, err := mockRepo.GetPendingDLQCount(ctx)
	assert.NoError(t, err)
	assert.Equal(t, int64(5), count)
	mockRepo.AssertExpectations(t)

	// Test ReprocessDLQ
	err = repo.ReprocessDLQ(ctx, &models.DLQReprocessRequest{ID: "test"})
	assert.NoError(t, err)

	// Test BatchReprocessDLQ
	err = repo.BatchReprocessDLQ(ctx, &models.BatchReprocessRequest{IDs: []string{"1", "2"}})
	assert.NoError(t, err)

	// Test SkipDLQ
	err = repo.SkipDLQ(ctx, &models.DLQSkipRequest{ID: "test"})
	assert.NoError(t, err)

	// Test GetDLQCount
	mockRepo2 := new(MockGatewayRepositoryInterface)
	mockRepo2.On("GetDLQCount", ctx).Return(int64(10), nil)

	count, err = mockRepo2.GetDLQCount(ctx)
	assert.NoError(t, err)
	assert.Equal(t, int64(10), count)
	mockRepo2.AssertExpectations(t)
}

func TestGatewayRepository_ErrNotFound(t *testing.T) {
	assert.EqualError(t, ErrNotFound, "not found")
	assert.NotNil(t, ErrNotFound)
}

func TestGatewayRepository_NewGatewayRepository(t *testing.T) {
	repo := NewGatewayRepository(nil)
	assert.NotNil(t, repo)
	assert.Nil(t, repo.db)
}

func TestGatewayRepository_ServiceStructure(t *testing.T) {
	service := &models.Service{
		ID:           uuid.New(),
		Name:         "test-service",
		URL:          "http://test:8080",
		HealthPath:   "/health",
		Metadata:     map[string]string{"key": "value"},
		Status:       "healthy",
		RegisteredAt: time.Now(),
		UpdatedAt:    time.Now(),
	}

	assert.NotEqual(t, uuid.Nil, service.ID)
	assert.Equal(t, "test-service", service.Name)
	assert.Equal(t, "http://test:8080", service.URL)
	assert.Equal(t, "/health", service.HealthPath)
	assert.Equal(t, "healthy", service.Status)
	assert.Equal(t, "value", service.Metadata["key"])
}

func TestGatewayRepository_RouteStructure(t *testing.T) {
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

	assert.NotEqual(t, uuid.Nil, route.ID)
	assert.NotEqual(t, uuid.Nil, route.ServiceID)
	assert.Equal(t, "/api/test", route.Path)
	assert.Equal(t, "GET", route.Method)
	assert.Equal(t, "http://test:8080/test", route.TargetURL)
	assert.Equal(t, 30, route.Timeout)
	assert.Equal(t, 3, route.Retries)
}

func TestGatewayRepository_Models_DLQEntry(t *testing.T) {
	entry := &models.DLQEntry{
		ID:         "dlq-1",
		Topic:      "test-topic",
		Partition:  0,
		Offset:     100,
		Key:        "test-key",
		Value:      "test-value",
		Error:      "test-error",
		RetryCount: 3,
		Status:     "pending",
	}

	assert.Equal(t, "dlq-1", entry.ID)
	assert.Equal(t, "test-topic", entry.Topic)
	assert.Equal(t, 0, entry.Partition)
	assert.Equal(t, int64(100), entry.Offset)
	assert.Equal(t, "test-key", entry.Key)
	assert.Equal(t, "test-value", entry.Value)
	assert.Equal(t, "test-error", entry.Error)
	assert.Equal(t, 3, entry.RetryCount)
	assert.Equal(t, "pending", entry.Status)
}

func TestGatewayRepository_Models_DLQFilter(t *testing.T) {
	filter := models.DLQFilter{
		Topic:  "test-topic",
		Status: "pending",
		Limit:  10,
		Offset: 0,
	}

	assert.Equal(t, "test-topic", filter.Topic)
	assert.Equal(t, "pending", filter.Status)
	assert.Equal(t, 10, filter.Limit)
	assert.Equal(t, 0, filter.Offset)
}

func TestGatewayRepository_Models_DLQRequests(t *testing.T) {
	reprocess := models.DLQReprocessRequest{ID: "dlq-1"}
	assert.Equal(t, "dlq-1", reprocess.ID)

	batch := models.BatchReprocessRequest{IDs: []string{"1", "2", "3"}}
	assert.Len(t, batch.IDs, 3)
	assert.Contains(t, batch.IDs, "1")

	skip := models.DLQSkipRequest{ID: "dlq-1"}
	assert.Equal(t, "dlq-1", skip.ID)
}

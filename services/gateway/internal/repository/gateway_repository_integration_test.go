package repository

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/bhukkad/gateway/internal/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMain(m *testing.M) {
	// Ensure DATABASE_URL is set for tests
	if os.Getenv("DATABASE_URL") == "" {
		os.Setenv("DATABASE_URL", "postgres://bhukkad:bhukkad@localhost:5432/bhukkad?sslmode=disable")
	}
	os.Exit(m.Run())
}

func setupTestDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	require.NoError(t, err, "Failed to connect to test database")

	// Clean up tables before each test
	_, err = pool.Exec(ctx, "TRUNCATE TABLE routes, services RESTART IDENTITY CASCADE")
	require.NoError(t, err)

	return pool
}

func TestGatewayRepository_Integration_CreateService(t *testing.T) {
	pool := setupTestDB(t)
	defer pool.Close()

	repo := NewGatewayRepository(pool)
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

	err := repo.CreateService(ctx, service)
	assert.NoError(t, err)

	// Verify the service was created
	created, err := repo.GetServiceByName(ctx, "test-service")
	assert.NoError(t, err)
	assert.Equal(t, "test-service", created.Name)
	assert.Equal(t, "http://test:8080", created.URL)
	assert.Equal(t, "healthy", created.Status)
}

func TestGatewayRepository_Integration_GetServiceByName(t *testing.T) {
	pool := setupTestDB(t)
	defer pool.Close()

	repo := NewGatewayRepository(pool)
	ctx := context.Background()

	// Create a service first
	service := &models.Service{
		ID:           uuid.New(),
		Name:         "get-service",
		URL:          "http://get:8080",
		HealthPath:   "/health",
		Metadata:     map[string]string{"key": "value"},
		Status:       "healthy",
		RegisteredAt: time.Now(),
		UpdatedAt:    time.Now(),
	}
	err := repo.CreateService(ctx, service)
	require.NoError(t, err)

	// Get the service by name
	retrieved, err := repo.GetServiceByName(ctx, "get-service")
	assert.NoError(t, err)
	assert.Equal(t, "get-service", retrieved.Name)
	assert.Equal(t, "http://get:8080", retrieved.URL)
	assert.Equal(t, "value", retrieved.Metadata["key"])
}

func TestGatewayRepository_Integration_GetServiceByName_NotFound(t *testing.T) {
	pool := setupTestDB(t)
	defer pool.Close()

	repo := NewGatewayRepository(pool)
	ctx := context.Background()

	_, err := repo.GetServiceByName(ctx, "non-existent")
	assert.Error(t, err)
	assert.Equal(t, ErrNotFound, err)
}

func TestGatewayRepository_Integration_ListServices(t *testing.T) {
	pool := setupTestDB(t)
	defer pool.Close()

	repo := NewGatewayRepository(pool)
	ctx := context.Background()

	// Create multiple services
	services := []*models.Service{
		{
			ID:           uuid.New(),
			Name:         "service-a",
			URL:          "http://a:8080",
			HealthPath:   "/health",
			Metadata:     map[string]string{},
			Status:       "healthy",
			RegisteredAt: time.Now(),
			UpdatedAt:    time.Now(),
		},
		{
			ID:           uuid.New(),
			Name:         "service-b",
			URL:          "http://b:8080",
			HealthPath:   "/health",
			Metadata:     map[string]string{},
			Status:       "degraded",
			RegisteredAt: time.Now(),
			UpdatedAt:    time.Now(),
		},
	}

	for _, s := range services {
		err := repo.CreateService(ctx, s)
		require.NoError(t, err)
	}

	list, err := repo.ListServices(ctx)
	assert.NoError(t, err)
	assert.Len(t, list, 2)

	// Should be ordered by name
	assert.Equal(t, "service-a", list[0].Name)
	assert.Equal(t, "service-b", list[1].Name)
}

func TestGatewayRepository_Integration_UpdateService(t *testing.T) {
	pool := setupTestDB(t)
	defer pool.Close()

	repo := NewGatewayRepository(pool)
	ctx := context.Background()

	// Create a service
	service := &models.Service{
		ID:           uuid.New(),
		Name:         "update-service",
		URL:          "http://update:8080",
		HealthPath:   "/health",
		Metadata:     map[string]string{"version": "1"},
		Status:       "healthy",
		RegisteredAt: time.Now(),
		UpdatedAt:    time.Now(),
	}
	err := repo.CreateService(ctx, service)
	require.NoError(t, err)

	// Update the service
	service.URL = "http://updated:8080"
	service.Status = "degraded"
	service.Metadata["version"] = "2"
	service.UpdatedAt = time.Now()

	err = repo.UpdateService(ctx, service)
	assert.NoError(t, err)

	// Verify the update
	updated, err := repo.GetServiceByName(ctx, "update-service")
	assert.NoError(t, err)
	assert.Equal(t, "http://updated:8080", updated.URL)
	assert.Equal(t, "degraded", updated.Status)
	assert.Equal(t, "2", updated.Metadata["version"])
}

func TestGatewayRepository_Integration_DeleteService(t *testing.T) {
	pool := setupTestDB(t)
	defer pool.Close()

	repo := NewGatewayRepository(pool)
	ctx := context.Background()

	// Create a service
	service := &models.Service{
		ID:           uuid.New(),
		Name:         "delete-service",
		URL:          "http://delete:8080",
		HealthPath:   "/health",
		Metadata:     map[string]string{},
		Status:       "healthy",
		RegisteredAt: time.Now(),
		UpdatedAt:    time.Now(),
	}
	err := repo.CreateService(ctx, service)
	require.NoError(t, err)

	// Delete the service
	err = repo.DeleteService(ctx, "delete-service")
	assert.NoError(t, err)

	// Verify it's deleted
	_, err = repo.GetServiceByName(ctx, "delete-service")
	assert.Error(t, err)
	assert.Equal(t, ErrNotFound, err)
}

func TestGatewayRepository_Integration_CreateRoute(t *testing.T) {
	pool := setupTestDB(t)
	defer pool.Close()

	repo := NewGatewayRepository(pool)
	ctx := context.Background()

	// Create a service first (required for foreign key)
	service := &models.Service{
		ID:           uuid.New(),
		Name:         "route-service",
		URL:          "http://route:8080",
		HealthPath:   "/health",
		Metadata:     map[string]string{},
		Status:       "healthy",
		RegisteredAt: time.Now(),
		UpdatedAt:    time.Now(),
	}
	err := repo.CreateService(ctx, service)
	require.NoError(t, err)

	// Create a route
	route := &models.Route{
		ID:        uuid.New(),
		ServiceID: service.ID,
		Path:      "/api/test",
		Method:    "GET",
		TargetURL: "http://target:8080/test",
		Timeout:   30,
		Retries:   3,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	err = repo.CreateRoute(ctx, route)
	assert.NoError(t, err)

	// Verify the route was created
	created, err := repo.GetRoute(ctx, route.ID.String())
	assert.NoError(t, err)
	assert.Equal(t, "/api/test", created.Path)
	assert.Equal(t, "GET", created.Method)
	assert.Equal(t, "http://target:8080/test", created.TargetURL)
}

func TestGatewayRepository_Integration_ListRoutes(t *testing.T) {
	pool := setupTestDB(t)
	defer pool.Close()

	repo := NewGatewayRepository(pool)
	ctx := context.Background()

	// Create a service first
	service := &models.Service{
		ID:           uuid.New(),
		Name:         "list-route-service",
		URL:          "http://list:8080",
		HealthPath:   "/health",
		Metadata:     map[string]string{},
		Status:       "healthy",
		RegisteredAt: time.Now(),
		UpdatedAt:    time.Now(),
	}
	err := repo.CreateService(ctx, service)
	require.NoError(t, err)

	// Create multiple routes
	routes := []*models.Route{
		{
			ID:        uuid.New(),
			ServiceID: service.ID,
			Path:      "/api/route1",
			Method:    "GET",
			TargetURL: "http://target:8080/1",
			Timeout:   30,
			Retries:   3,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		{
			ID:        uuid.New(),
			ServiceID: service.ID,
			Path:      "/api/route2",
			Method:    "POST",
			TargetURL: "http://target:8080/2",
			Timeout:   30,
			Retries:   3,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
	}

	for _, r := range routes {
		err := repo.CreateRoute(ctx, r)
		require.NoError(t, err)
	}

	list, err := repo.ListRoutes(ctx)
	assert.NoError(t, err)
	assert.Len(t, list, 2)
}

func TestGatewayRepository_Integration_GetRoute(t *testing.T) {
	pool := setupTestDB(t)
	defer pool.Close()

	repo := NewGatewayRepository(pool)
	ctx := context.Background()

	service := &models.Service{
		ID:           uuid.New(),
		Name:         "get-route-service",
		URL:          "http://getroute:8080",
		HealthPath:   "/health",
		Metadata:     map[string]string{},
		Status:       "healthy",
		RegisteredAt: time.Now(),
		UpdatedAt:    time.Now(),
	}
	err := repo.CreateService(ctx, service)
	require.NoError(t, err)

	route := &models.Route{
		ID:        uuid.New(),
		ServiceID: service.ID,
		Path:      "/api/get",
		Method:    "GET",
		TargetURL: "http://target:8080/get",
		Timeout:   30,
		Retries:   3,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	err = repo.CreateRoute(ctx, route)
	require.NoError(t, err)

	retrieved, err := repo.GetRoute(ctx, route.ID.String())
	assert.NoError(t, err)
	assert.Equal(t, route.Path, retrieved.Path)
	assert.Equal(t, route.Method, retrieved.Method)
}

func TestGatewayRepository_Integration_GetRoute_NotFound(t *testing.T) {
	pool := setupTestDB(t)
	defer pool.Close()

	repo := NewGatewayRepository(pool)
	ctx := context.Background()

	_, err := repo.GetRoute(ctx, uuid.New().String())
	assert.Error(t, err)
}

func TestGatewayRepository_Integration_UpdateRoute(t *testing.T) {
	pool := setupTestDB(t)
	defer pool.Close()

	repo := NewGatewayRepository(pool)
	ctx := context.Background()

	service := &models.Service{
		ID:           uuid.New(),
		Name:         "update-route-service",
		URL:          "http://updateroute:8080",
		HealthPath:   "/health",
		Metadata:     map[string]string{},
		Status:       "healthy",
		RegisteredAt: time.Now(),
		UpdatedAt:    time.Now(),
	}
	err := repo.CreateService(ctx, service)
	require.NoError(t, err)

	route := &models.Route{
		ID:        uuid.New(),
		ServiceID: service.ID,
		Path:      "/api/update",
		Method:    "GET",
		TargetURL: "http://target:8080/update",
		Timeout:   30,
		Retries:   3,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	err = repo.CreateRoute(ctx, route)
	require.NoError(t, err)

	// Update the route
	route.Path = "/api/updated"
	route.Method = "POST"
	route.TargetURL = "http://target:8080/updated"
	route.UpdatedAt = time.Now()

	err = repo.UpdateRoute(ctx, route)
	assert.NoError(t, err)

	updated, err := repo.GetRoute(ctx, route.ID.String())
	assert.NoError(t, err)
	assert.Equal(t, "/api/updated", updated.Path)
	assert.Equal(t, "POST", updated.Method)
}

func TestGatewayRepository_Integration_DeleteRoute(t *testing.T) {
	pool := setupTestDB(t)
	defer pool.Close()

	repo := NewGatewayRepository(pool)
	ctx := context.Background()

	service := &models.Service{
		ID:           uuid.New(),
		Name:         "delete-route-service",
		URL:          "http://deleteroute:8080",
		HealthPath:   "/health",
		Metadata:     map[string]string{},
		Status:       "healthy",
		RegisteredAt: time.Now(),
		UpdatedAt:    time.Now(),
	}
	err := repo.CreateService(ctx, service)
	require.NoError(t, err)

	route := &models.Route{
		ID:        uuid.New(),
		ServiceID: service.ID,
		Path:      "/api/delete",
		Method:    "GET",
		TargetURL: "http://target:8080/delete",
		Timeout:   30,
		Retries:   3,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	err = repo.CreateRoute(ctx, route)
	require.NoError(t, err)

	err = repo.DeleteRoute(ctx, route.ID.String())
	assert.NoError(t, err)

	_, err = repo.GetRoute(ctx, route.ID.String())
	assert.Error(t, err)
}

func TestGatewayRepository_Integration_DLQMethods(t *testing.T) {
	pool := setupTestDB(t)
	defer pool.Close()

	repo := NewGatewayRepository(pool)
	ctx := context.Background()

	// Test GetOutboxDLQ (returns empty without DB)
	entries, total, err := repo.GetOutboxDLQ(ctx, models.DLQFilter{})
	assert.NoError(t, err)
	assert.Equal(t, int64(0), total)
	assert.Empty(t, entries)

	// Test ReprocessDLQ (no-op)
	err = repo.ReprocessDLQ(ctx, &models.DLQReprocessRequest{ID: "test"})
	assert.NoError(t, err)

	// Test BatchReprocessDLQ (no-op)
	err = repo.BatchReprocessDLQ(ctx, &models.BatchReprocessRequest{IDs: []string{"1", "2"}})
	assert.NoError(t, err)

	// Test SkipDLQ (no-op)
	err = repo.SkipDLQ(ctx, &models.DLQSkipRequest{ID: "test"})
	assert.NoError(t, err)

	// Test GetPendingDLQCount - requires DLQ table
	count, err := repo.GetPendingDLQCount(ctx)
	assert.NoError(t, err)
	assert.GreaterOrEqual(t, count, int64(0))

	// Test GetDLQCount
	count, err = repo.GetDLQCount(ctx)
	assert.NoError(t, err)
	assert.GreaterOrEqual(t, count, int64(0))
}

func TestGatewayRepository_Integration_NewGatewayRepository(t *testing.T) {
	repo := NewGatewayRepository(nil)
	assert.NotNil(t, repo)
	// db field is private, just verify repo is created
}

func TestGatewayRepository_Integration_ServiceStructure(t *testing.T) {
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

func TestGatewayRepository_Integration_RouteStructure(t *testing.T) {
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

func TestGatewayRepository_Integration_Models_DLQEntry(t *testing.T) {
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

func TestGatewayRepository_Integration_Models_DLQFilter(t *testing.T) {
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

func TestGatewayRepository_Integration_Models_DLQRequests(t *testing.T) {
	reprocess := models.DLQReprocessRequest{ID: "dlq-1"}
	assert.Equal(t, "dlq-1", reprocess.ID)

	batch := models.BatchReprocessRequest{IDs: []string{"1", "2", "3"}}
	assert.Len(t, batch.IDs, 3)
	assert.Contains(t, batch.IDs, "1")

	skip := models.DLQSkipRequest{ID: "dlq-1"}
	assert.Equal(t, "dlq-1", skip.ID)
}

func TestGatewayRepository_Integration_ErrorPaths(t *testing.T) {
	pool := setupTestDB(t)
	defer pool.Close()

	repo := NewGatewayRepository(pool)
	ctx := context.Background()

	// Test GetServiceByName with non-existent service (covers ErrNotFound path)
	_, err := repo.GetServiceByName(ctx, "definitely-not-exists")
	assert.Error(t, err)
	assert.Equal(t, ErrNotFound, err)

	// Test ListServices with closed pool (covers query error path)
	pool.Close()
	_, err = repo.ListServices(ctx)
	assert.Error(t, err)

	// Recreate pool for next tests
	pool2 := setupTestDB(t)
	defer pool2.Close()
	repo2 := NewGatewayRepository(pool2)

	// Test ListRoutes with closed pool (covers query error path)
	pool2.Close()
	_, err = repo2.ListRoutes(ctx)
	assert.Error(t, err)

	// Test GetRoute with non-existent ID (covers error path)
	pool3 := setupTestDB(t)
	defer pool3.Close()
	repo3 := NewGatewayRepository(pool3)
	_, err = repo3.GetRoute(ctx, uuid.New().String())
	assert.Error(t, err)
}

func TestGatewayRepository_Integration_ErrNotFound(t *testing.T) {
	assert.EqualError(t, ErrNotFound, "not found")
	assert.NotNil(t, ErrNotFound)
}
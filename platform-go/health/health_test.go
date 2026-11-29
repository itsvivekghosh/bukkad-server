package health

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestChecker_Check(t *testing.T) {
	checker := NewChecker("1.0.0")

	healthy := &mockChecker{
		name:    "test-checker",
		status:  StatusHealthy,
		message: "all good",
	}
	checker.Register(healthy)

	ctx := context.Background()
	response := checker.Check(ctx)

	assert.Equal(t, StatusHealthy, response.Status)
	assert.Equal(t, "1.0.0", response.Version)
	assert.Greater(t, response.Uptime, time.Duration(0))
	assert.Len(t, response.Components, 1)
	assert.Equal(t, "test-checker", response.Components[0].Name)
	assert.Equal(t, StatusHealthy, response.Components[0].Status)
	assert.Equal(t, "all good", response.Components[0].Message)
}

func TestChecker_Check_Unhealthy(t *testing.T) {
	checker := NewChecker("1.0.0")

	unhealthy := &mockChecker{
		name:    "failing-checker",
		status:  StatusUnhealthy,
		message: "something went wrong",
	}
	checker.Register(unhealthy)

	ctx := context.Background()
	response := checker.Check(ctx)

	assert.Equal(t, StatusUnhealthy, response.Status)
	assert.Len(t, response.Components, 1)
	assert.Equal(t, StatusUnhealthy, response.Components[0].Status)
}

func TestChecker_Check_Degraded(t *testing.T) {
	checker := NewChecker("1.0.0")

	healthy := &mockChecker{name: "healthy", status: StatusHealthy}
	degraded := &mockChecker{name: "degraded", status: StatusDegraded}

	checker.Register(healthy)
	checker.Register(degraded)

	ctx := context.Background()
	response := checker.Check(ctx)

	assert.Equal(t, StatusDegraded, response.Status)
	assert.Len(t, response.Components, 2)
}

func TestChecker_MixedStatuses(t *testing.T) {
	checker := NewChecker("1.0.0")

	checker.Register(&mockChecker{name: "healthy-1", status: StatusHealthy})
	checker.Register(&mockChecker{name: "healthy-2", status: StatusHealthy})
	checker.Register(&mockChecker{name: "degraded", status: StatusDegraded})

	ctx := context.Background()
	response := checker.Check(ctx)

	assert.Equal(t, StatusDegraded, response.Status)
	assert.Len(t, response.Components, 3)
}

func TestChecker_Unregister(t *testing.T) {
	checker := NewChecker("1.0.0")
	checker.Register(&mockChecker{name: "test", status: StatusHealthy})

	checker.Unregister("test")

	response := checker.Check(context.Background())
	assert.Equal(t, StatusHealthy, response.Status)
	assert.Len(t, response.Components, 0)
}

func TestChecker_GetOverallStatus(t *testing.T) {
	checker := NewChecker("1.0.0")
	checker.Register(&mockChecker{name: "test", status: StatusHealthy})

	status := checker.GetOverallStatus(context.Background())
	assert.Equal(t, StatusHealthy, status)
}

func TestChecker_Timeout(t *testing.T) {
	checker := NewChecker("1.0.0")
	checker.defaultTimeout = 1 * time.Millisecond

	slow := &slowChecker{
		name:   "slow",
		delay:  100 * time.Millisecond,
		status: StatusHealthy,
	}
	checker.Register(slow)

	ctx := context.Background()
	response := checker.Check(ctx)

	assert.Equal(t, StatusUnhealthy, response.Status)
}

func TestHTTPChecker(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	}))
	defer server.Close()

	checker := NewHTTPChecker("test-api", server.URL, 5*time.Second)
	ctx := context.Background()
	health := checker.Check(ctx)

	assert.Equal(t, "test-api", health.Name)
	assert.Equal(t, StatusHealthy, health.Status)
	assert.Contains(t, health.Message, "200")
}

func TestHTTPChecker_Unhealthy(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	checker := NewHTTPChecker("failing-api", server.URL, 5*time.Second)
	ctx := context.Background()
	health := checker.Check(ctx)

	assert.Equal(t, StatusDegraded, health.Status)
	assert.Contains(t, health.Message, "500")
}

func TestHTTPChecker_Timeout(t *testing.T) {
	// Create a server that delays longer than the checker timeout.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	checker := NewHTTPChecker("slow-api", server.URL, 10*time.Millisecond)

	// Use a context with a short deadline to force timeout
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	health := checker.Check(ctx)

	// The request should fail because the server is slower than the context deadline
	assert.Equal(t, StatusUnhealthy, health.Status)
	assert.Contains(t, health.Message, "failed")
}

func TestCompositeChecker(t *testing.T) {
	healthy := &mockChecker{name: "healthy", status: StatusHealthy}
	unhealthy := &mockChecker{name: "unhealthy", status: StatusUnhealthy}

	composite := NewCompositeChecker("composite", healthy, unhealthy)

	ctx := context.Background()
	health := composite.Check(ctx)

	assert.Equal(t, "composite", health.Name)
	assert.Equal(t, StatusUnhealthy, health.Status)
	assert.Contains(t, health.Message, "2 checks")
}

func TestCompositeChecker_AllHealthy(t *testing.T) {
	healthy1 := &mockChecker{name: "healthy-1", status: StatusHealthy}
	healthy2 := &mockChecker{name: "healthy-2", status: StatusHealthy}

	composite := NewCompositeChecker("all-healthy", healthy1, healthy2)
	ctx := context.Background()
	health := composite.Check(ctx)

	assert.Equal(t, StatusHealthy, health.Status)
}

func TestChecker_ContextCancellation(t *testing.T) {
	checker := NewChecker("1.0.0")
	checker.defaultTimeout = 10 * time.Millisecond

	slow := &slowChecker{
		name:   "slow",
		delay:  100 * time.Millisecond,
		status: StatusHealthy,
	}
	checker.Register(slow)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Millisecond)
	defer cancel()

	response := checker.Check(ctx)
	assert.Equal(t, StatusUnhealthy, response.Status)
}

// mockChecker is a test double implementing HealthChecker.
type mockChecker struct {
	name    string
	status  HealthStatus
	message string
}

func (m *mockChecker) Name() string { return m.name }

func (m *mockChecker) Check(ctx context.Context) ComponentHealth {
	return ComponentHealth{
		Name:        m.name,
		Status:      m.status,
		Message:     m.message,
		LastChecked: time.Now(),
	}
}

// slowChecker simulates a checker that exceeds its deadline.
type slowChecker struct {
	name   string
	delay  time.Duration
	status HealthStatus
}

func (s *slowChecker) Name() string { return s.name }

func (s *slowChecker) Check(ctx context.Context) ComponentHealth {
	select {
	case <-ctx.Done():
		return ComponentHealth{
			Name:        s.name,
			Status:      StatusUnhealthy,
			Message:     "timeout",
			LastChecked: time.Now(),
		}
	case <-time.After(s.delay):
		return ComponentHealth{
			Name:        s.name,
			Status:      s.status,
			Message:     "slow but ok",
			LastChecked: time.Now(),
		}
	}
}
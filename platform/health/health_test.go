package health

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHealthStatus_Constants(t *testing.T) {
	assert.Equal(t, HealthStatus("healthy"), StatusHealthy)
	assert.Equal(t, HealthStatus("unhealthy"), StatusUnhealthy)
	assert.Equal(t, HealthStatus("degraded"), StatusDegraded)
}

func TestComponentHealth_Fields(t *testing.T) {
	comp := ComponentHealth{
		Name:        "test",
		Status:      StatusHealthy,
		Message:     "OK",
		LatencyMs:   10,
		Details:     map[string]interface{}{"key": "value"},
		Timestamp:   time.Now(),
	}

	assert.Equal(t, "test", comp.Name)
	assert.Equal(t, StatusHealthy, comp.Status)
	assert.Equal(t, "OK", comp.Message)
	assert.Equal(t, int64(10), comp.LatencyMs)
	assert.Equal(t, "value", comp.Details["key"])
	assert.False(t, comp.Timestamp.IsZero())
}

func TestHealthResponse_Fields(t *testing.T) {
	resp := HealthResponse{
		Status:     StatusHealthy,
		Components: []ComponentHealth{{Name: "test", Status: StatusHealthy}},
		Timestamp:  time.Now(),
		Version:    "1.0.0",
	}

	assert.Equal(t, StatusHealthy, resp.Status)
	assert.Len(t, resp.Components, 1)
	assert.Equal(t, "1.0.0", resp.Version)
	assert.False(t, resp.Timestamp.IsZero())
}

func TestCheckerFunc_Name(t *testing.T) {
	fn := CheckerFunc(func(ctx context.Context) error { return nil })
	assert.Equal(t, "anonymous", fn.Name())
}

func TestNamedCheckerFunc_Name(t *testing.T) {
	n := NamedCheckerFunc{name: "test", fn: func(ctx context.Context) error { return nil }}
	assert.Equal(t, "test", n.Name())
}

func TestNamedCheckerFunc_Check(t *testing.T) {
	n := NamedCheckerFunc{name: "test", fn: func(ctx context.Context) error { return nil }}
	err := n.Check(context.Background())
	require.NoError(t, err)
}

func TestNamedCheckerFunc_Check_Error(t *testing.T) {
	n := NamedCheckerFunc{name: "test", fn: func(ctx context.Context) error { return assert.AnError }}
	err := n.Check(context.Background())
	require.Error(t, err)
}

func TestNewNamedChecker(t *testing.T) {
	checker := NewNamedChecker("test", func(ctx context.Context) error { return nil })
	require.NotNil(t, checker)
	assert.Equal(t, "test", checker.Name())
}

func TestCompositeChecker_Add(t *testing.T) {
	cc := NewCompositeChecker()
	checker1 := NewNamedChecker("check1", func(ctx context.Context) error { return nil })
	checker2 := NewNamedChecker("check2", func(ctx context.Context) error { return nil })

	cc.Add(checker1)
	cc.Add(checker2)

	assert.Equal(t, "composite", cc.Name())
}

func TestCompositeChecker_Check_Success(t *testing.T) {
	cc := NewCompositeChecker(
		NewNamedChecker("check1", func(ctx context.Context) error { return nil }),
		NewNamedChecker("check2", func(ctx context.Context) error { return nil }),
	)

	err := cc.Check(context.Background())
	require.NoError(t, err)
}

func TestCompositeChecker_Check_Failure(t *testing.T) {
	cc := NewCompositeChecker(
		NewNamedChecker("check1", func(ctx context.Context) error { return nil }),
		NewNamedChecker("check2", func(ctx context.Context) error { return assert.AnError }),
	)

	err := cc.Check(context.Background())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "check2")
}

func TestCompositeChecker_Check_MultipleFailures(t *testing.T) {
	cc := NewCompositeChecker(
		NewNamedChecker("check1", func(ctx context.Context) error { return assert.AnError }),
		NewNamedChecker("check2", func(ctx context.Context) error { return assert.AnError }),
	)

	err := cc.Check(context.Background())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "check1")
	assert.Contains(t, err.Error(), "check2")
}

func TestRegistry_New(t *testing.T) {
	reg := NewRegistry("1.0.0")
	assert.NotNil(t, reg)
}

func TestRegistry_Register(t *testing.T) {
	reg := NewRegistry("1.0.0")
	checker := NewNamedChecker("test", func(ctx context.Context) error { return nil })
	reg.Register(checker)

	// Verify registration by checking health
	resp := reg.CheckAll(context.Background())
	assert.Len(t, resp.Components, 1)
	assert.Equal(t, "test", resp.Components[0].Name)
}

func TestRegistry_Unregister(t *testing.T) {
	reg := NewRegistry("1.0.0")
	checker := NewNamedChecker("test", func(ctx context.Context) error { return nil })
	reg.Register(checker)
	reg.Unregister("test")

	resp := reg.CheckAll(context.Background())
	assert.Len(t, resp.Components, 0)
}

func TestRegistry_CheckAll_AllHealthy(t *testing.T) {
	reg := NewRegistry("1.0.0")
	reg.Register(NewNamedChecker("check1", func(ctx context.Context) error { return nil }))
	reg.Register(NewNamedChecker("check2", func(ctx context.Context) error { return nil }))

	resp := reg.CheckAll(context.Background())
	assert.Equal(t, StatusHealthy, resp.Status)
	assert.Len(t, resp.Components, 2)
	assert.Equal(t, "1.0.0", resp.Version)
}

func TestRegistry_CheckAll_OneUnhealthy(t *testing.T) {
	reg := NewRegistry("1.0.0")
	reg.Register(NewNamedChecker("healthy", func(ctx context.Context) error { return nil }))
	reg.Register(NewNamedChecker("unhealthy", func(ctx context.Context) error { return assert.AnError }))

	resp := reg.CheckAll(context.Background())
	assert.Equal(t, StatusUnhealthy, resp.Status)
	assert.Len(t, resp.Components, 2)
}

func TestRegistry_CheckAll_AllUnhealthy(t *testing.T) {
	reg := NewRegistry("1.0.0")
	reg.Register(NewNamedChecker("unhealthy1", func(ctx context.Context) error { return assert.AnError }))
	reg.Register(NewNamedChecker("unhealthy2", func(ctx context.Context) error { return assert.AnError }))

	resp := reg.CheckAll(context.Background())
	assert.Equal(t, StatusUnhealthy, resp.Status)
	assert.Len(t, resp.Components, 2)
}

func TestRegistry_CheckAll_Empty(t *testing.T) {
	reg := NewRegistry("1.0.0")
	resp := reg.CheckAll(context.Background())
	assert.Equal(t, StatusHealthy, resp.Status)
	assert.Len(t, resp.Components, 0)
}

func TestNewPostgresChecker(t *testing.T) {
	// Skip - requires real pgxpool
	t.Skip("Requires pgxpool")
}

func TestNewRedisChecker(t *testing.T) {
	// Skip - requires real redis client
	t.Skip("Requires redis client")
}

func TestNewDiskSpaceChecker(t *testing.T) {
	checker := NewDiskSpaceChecker("/tmp", 1024)
	assert.NotNil(t, checker)
	assert.Equal(t, "disk_space", checker.Name())
}

func TestNewMemoryChecker(t *testing.T) {
	checker := NewMemoryChecker(1024)
	assert.NotNil(t, checker)
	assert.Equal(t, "memory", checker.Name())
}

func TestNewGoroutineChecker(t *testing.T) {
	checker := NewGoroutineChecker(1000)
	assert.NotNil(t, checker)
	assert.Equal(t, "goroutines", checker.Name())
}

func TestNewHTTPChecker(t *testing.T) {
	checker := NewHTTPChecker("test", "http://localhost:8080", time.Second)
	assert.NotNil(t, checker)
	assert.Equal(t, "test", checker.Name())
}

func TestNewTCPChecker(t *testing.T) {
	checker := NewTCPChecker("tcp", "localhost:8080", time.Second)
	assert.NotNil(t, checker)
	assert.Equal(t, "tcp", checker.Name())
}

func TestNewCustomChecker(t *testing.T) {
	checker := NewCustomChecker("custom", func(ctx context.Context) (map[string]interface{}, error) {
		return map[string]interface{}{"key": "value"}, nil
	})
	assert.NotNil(t, checker)
	assert.Equal(t, "custom", checker.Name())
}

func TestHealthServer_New(t *testing.T) {
	reg := NewRegistry("1.0.0")
	hs := NewHealthServer(reg, ":0")
	assert.NotNil(t, hs)
}

func TestHealthServer_LivenessHandler(t *testing.T) {
	hs := NewHealthServer(NewRegistry("1.0.0"), ":0")

	req := httptest.NewRequest(http.MethodGet, "/health/live", nil)
	w := httptest.NewRecorder()
	hs.livenessHandler(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, `{"status":"alive"}`, w.Body.String())
}

func TestHealthServer_ReadinessHandler_Healthy(t *testing.T) {
	reg := NewRegistry("1.0.0")
	reg.Register(NewNamedChecker("test", func(ctx context.Context) error { return nil }))
	hs := NewHealthServer(reg, ":0")

	req := httptest.NewRequest(http.MethodGet, "/health/ready", nil)
	w := httptest.NewRecorder()
	hs.readinessHandler(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "healthy")
}

func TestHealthServer_ReadinessHandler_Unhealthy(t *testing.T) {
	reg := NewRegistry("1.0.0")
	reg.Register(NewNamedChecker("fail", func(ctx context.Context) error { return assert.AnError }))
	hs := NewHealthServer(reg, ":0")

	req := httptest.NewRequest(http.MethodGet, "/health/ready", nil)
	w := httptest.NewRecorder()
	hs.readinessHandler(w, req)

	assert.Equal(t, http.StatusServiceUnavailable, w.Code)
	assert.Contains(t, w.Body.String(), "unhealthy")
}

func TestHealthServer_HealthHandler_Healthy(t *testing.T) {
	reg := NewRegistry("1.0.0")
	reg.Register(NewNamedChecker("test", func(ctx context.Context) error { return nil }))
	hs := NewHealthServer(reg, ":0")

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()
	hs.healthHandler(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "healthy")
}

func TestHealthServer_HealthHandler_Unhealthy(t *testing.T) {
	reg := NewRegistry("1.0.0")
	reg.Register(NewNamedChecker("fail", func(ctx context.Context) error { return assert.AnError }))
	hs := NewHealthServer(reg, ":0")

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()
	hs.healthHandler(w, req)

	assert.Equal(t, http.StatusServiceUnavailable, w.Code)
	assert.Contains(t, w.Body.String(), "unhealthy")
}

func TestMetricsHandler(t *testing.T) {
	handler := MetricsHandler()
	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	w := httptest.NewRecorder()
	handler(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Header().Get("Content-Type"), "text/plain")
	assert.Contains(t, w.Body.String(), "Metrics endpoint")
}

func TestCheckerFunc_Check(t *testing.T) {
	fn := CheckerFunc(func(ctx context.Context) error { return nil })
	err := fn(context.Background())
	require.NoError(t, err)
}

func TestCheckerFunc_Check_Error(t *testing.T) {
	fn := CheckerFunc(func(ctx context.Context) error { return assert.AnError })
	err := fn(context.Background())
	require.Error(t, err)
}

func TestNamedCheckerFunc_Check_Success(t *testing.T) {
	n := NamedCheckerFunc{name: "test", fn: func(ctx context.Context) error { return nil }}
	err := n.Check(context.Background())
	require.NoError(t, err)
}

func TestNamedCheckerFunc_Check_Failure(t *testing.T) {
	n := NamedCheckerFunc{name: "test", fn: func(ctx context.Context) error { return assert.AnError }}
	err := n.Check(context.Background())
	require.Error(t, err)
}
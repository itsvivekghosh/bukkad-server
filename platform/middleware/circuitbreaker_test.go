package middleware

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/sony/gobreaker"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewCircuitBreakerHTTPClient(t *testing.T) {
	client := NewCircuitBreakerHTTPClient(nil, CircuitBreakerConfig{
		Enabled: true,
		Name:    "test-service",
	})
	require.NotNil(t, client)
	assert.Equal(t, gobreaker.StateClosed, client.GetState())
}

func TestCircuitBreakerHTTPClient_Disabled(t *testing.T) {
	client := NewCircuitBreakerHTTPClient(nil, CircuitBreakerConfig{
		Enabled: false,
		Name:    "test-service",
	})
	require.NotNil(t, client)
	assert.Nil(t, client.breaker)
}

func TestCircuitBreakerHTTPClient_OpensOnFailures(t *testing.T) {
	client := NewCircuitBreakerHTTPClient(nil, CircuitBreakerConfig{
		Enabled:       true,
		Name:          "test-fail",
		MaxRequests:   1,
		Interval:      100 * time.Millisecond,
		Timeout:       100 * time.Millisecond,
		FailureRatio:  0.5,
		MinRequests:   2,
	})

	// Create a test server that always returns 500
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	// Make failing requests
	for i := 0; i < 3; i++ {
		req, _ := http.NewRequest(http.MethodGet, server.URL, nil)
		resp, err := client.Do(req)
		if err != nil {
			t.Logf("Request %d error: %v", i, err)
		} else {
			t.Logf("Request %d status: %d", i, resp.StatusCode)
		}
	}

	// Circuit should be open now
	assert.Equal(t, gobreaker.StateOpen, client.GetState())

	// Next request should fail fast with 503
	req, _ := http.NewRequest(http.MethodGet, server.URL, nil)
	resp, err := client.Do(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusServiceUnavailable, resp.StatusCode)
}

func TestCircuitBreakerHTTPClient_HalfOpenAfterTimeout(t *testing.T) {
	client := NewCircuitBreakerHTTPClient(nil, CircuitBreakerConfig{
		Enabled:       true,
		Name:          "test-halfopen",
		MaxRequests:   1,
		Interval:      50 * time.Millisecond,
		Timeout:       50 * time.Millisecond,
		FailureRatio:  0.5,
		MinRequests:   1,
	})

	// Create a test server that always returns 500
	failServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer failServer.Close()

	// Cause failure to open circuit
	req, _ := http.NewRequest(http.MethodGet, failServer.URL, nil)
	_, _ = client.Do(req)

	// Wait for timeout
	time.Sleep(100 * time.Millisecond)

	// Create a test server that returns 200
	successServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer successServer.Close()

	// Should allow one request in half-open state
	req, _ = http.NewRequest(http.MethodGet, successServer.URL, nil)
	resp, err := client.Do(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	// Circuit should close after success
	time.Sleep(50 * time.Millisecond)
	assert.Equal(t, gobreaker.StateClosed, client.GetState())
}

func TestCircuitBreakerHTTPClient_GetCounts(t *testing.T) {
	client := NewCircuitBreakerHTTPClient(nil, CircuitBreakerConfig{
		Enabled: true,
		Name:    "test-counts",
	})

	counts := client.GetCounts()
	assert.Equal(t, uint32(0), counts.Requests)
	assert.Equal(t, uint32(0), counts.TotalFailures)
}

func TestCircuitBreakerMiddleware(t *testing.T) {
	app := fiber.New()
	middleware := NewCircuitBreakerMiddleware(CircuitBreakerConfig{
		Enabled:       true,
		Name:          "test-middleware",
		MaxRequests:   1,
		Interval:      100 * time.Millisecond,
		Timeout:       100 * time.Millisecond,
		FailureRatio:  0.5,
		MinRequests:   1,
	})

	handler := middleware.Middleware()

	app.Get("/test", handler, func(c *fiber.Ctx) error {
		return c.SendString("OK")
	})

	// First call should succeed
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	// Simulate failures by calling Execute directly
	for i := 0; i < 2; i++ {
		_, err := middleware.breaker.Execute(func() (interface{}, error) {
			return nil, errors.New("failure")
		})
		assert.Error(t, err)
	}

	// Circuit should be open now
	assert.Equal(t, gobreaker.StateOpen, middleware.breaker.State())

	// Next request should fail with 503
	req = httptest.NewRequest(http.MethodGet, "/test", nil)
	resp, err = app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusServiceUnavailable, resp.StatusCode)
}

func TestCreateCircuitBreakerConfigFromEnv(t *testing.T) {
	// Test with defaults
	cfg := CreateCircuitBreakerConfigFromEnv("test-service")
	assert.True(t, cfg.Enabled)
	assert.Equal(t, "test-service", cfg.Name)
	assert.Equal(t, uint32(5), cfg.MaxRequests)
	assert.Equal(t, 30*time.Second, cfg.Interval)
	assert.Equal(t, 60*time.Second, cfg.Timeout)
	assert.Equal(t, 0.5, cfg.FailureRatio)
	assert.Equal(t, uint32(20), cfg.MinRequests)
}

func TestStateConstants(t *testing.T) {
	assert.Equal(t, StateClosed, gobreaker.StateClosed)
	assert.Equal(t, StateOpen, gobreaker.StateOpen)
	assert.Equal(t, StateHalfOpen, gobreaker.StateHalfOpen)
}
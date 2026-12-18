package models

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestService_JSON(t *testing.T) {
	s := Service{
		ID:           uuid.New(),
		Name:         "test-service",
		URL:          "http://test:8080",
		HealthPath:   "/health",
		Metadata:     map[string]string{"key": "value"},
		Status:       "healthy",
		RegisteredAt: time.Now(),
		UpdatedAt:    time.Now(),
	}

	data, err := json.Marshal(s)
	require.NoError(t, err)
	assert.Contains(t, string(data), "test-service")
	assert.Contains(t, string(data), "http://test:8080")
}

func TestRoute_JSON(t *testing.T) {
	r := Route{
		ID:        uuid.New(),
		ServiceID: uuid.New(),
		Path:      "/api/test",
		Method:    "GET",
		TargetURL: "http://target:8080",
		Timeout:   30,
		Retries:   3,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	data, err := json.Marshal(r)
	require.NoError(t, err)
	assert.Contains(t, string(data), "/api/test")
	assert.Contains(t, string(data), "GET")
}

func TestServiceInfo_JSON(t *testing.T) {
	si := ServiceInfo{
		ID:           "123",
		Name:         "test",
		URL:          "http://test:8080",
		HealthPath:   "/health",
		Metadata:     map[string]string{"k": "v"},
		Status:       "healthy",
		RegisteredAt: "2024-01-01T00:00:00Z",
		UpdatedAt:    "2024-01-01T00:00:00Z",
	}

	data, err := json.Marshal(si)
	require.NoError(t, err)
	assert.Contains(t, string(data), "test")
}

func TestRouteRequest_Validation(t *testing.T) {
	req := RouteRequest{
		ServiceName: "svc",
		Path:        "/api/test",
		Method:      "GET",
		TargetURL:   "http://target:8080",
		Timeout:     30,
		Retries:     3,
	}

	assert.Equal(t, "svc", req.ServiceName)
	assert.Equal(t, "/api/test", req.Path)
	assert.Equal(t, "GET", req.Method)
}

func TestRouteInfo_JSON(t *testing.T) {
	ri := RouteInfo{
		ID:        "123",
		ServiceID: "456",
		Path:      "/api/test",
		Method:    "GET",
		TargetURL: "http://target:8080",
		Timeout:   30,
		Retries:   3,
		CreatedAt: "2024-01-01T00:00:00Z",
		UpdatedAt: "2024-01-01T00:00:00Z",
	}

	data, err := json.Marshal(ri)
	require.NoError(t, err)
	assert.Contains(t, string(data), "/api/test")
}

func TestHealthInfo_JSON(t *testing.T) {
	hi := HealthInfo{
		ServiceName: "test",
		Status:      "healthy",
		LastCheck:   time.Now(),
	}

	data, err := json.Marshal(hi)
	require.NoError(t, err)
	assert.Contains(t, string(data), "test")
	assert.Contains(t, string(data), "healthy")
}

func TestDLQEntry_JSON(t *testing.T) {
	dlq := DLQEntry{
		ID:         "1",
		Topic:      "test-topic",
		Partition:  0,
		Offset:     100,
		Key:        "key",
		Value:      "value",
		Error:      "error",
		RetryCount: 3,
		Status:     "pending",
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	data, err := json.Marshal(dlq)
	require.NoError(t, err)
	assert.Contains(t, string(data), "test-topic")
}

func TestDLQFilter_Defaults(t *testing.T) {
	f := DLQFilter{}
	assert.Equal(t, 0, f.Limit)
	assert.Equal(t, 0, f.Offset)
}

func TestDLQReprocessRequest_JSON(t *testing.T) {
	r := DLQReprocessRequest{ID: "123"}
	data, err := json.Marshal(r)
	require.NoError(t, err)
	assert.Contains(t, string(data), "123")
}

func TestBatchReprocessRequest_JSON(t *testing.T) {
	r := BatchReprocessRequest{IDs: []string{"1", "2", "3"}}
	data, err := json.Marshal(r)
	require.NoError(t, err)
	assert.Contains(t, string(data), "1")
	assert.Contains(t, string(data), "2")
	assert.Contains(t, string(data), "3")
}

func TestDLQSkipRequest_JSON(t *testing.T) {
	r := DLQSkipRequest{ID: "123"}
	data, err := json.Marshal(r)
	require.NoError(t, err)
	assert.Contains(t, string(data), "123")
}
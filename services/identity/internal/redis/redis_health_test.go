package redis

import (
	"context"
	"errors"
	"testing"
)

// MockRedisConnectionFactory is a mock implementation of RedisConnectionFactory for testing.
type MockRedisConnectionFactory struct {
	pingErr error
}

func NewMockRedisConnectionFactory() *MockRedisConnectionFactory {
	return &MockRedisConnectionFactory{}
}

func (m *MockRedisConnectionFactory) Ping(ctx context.Context) error {
	return m.pingErr
}

func TestThresholdedRedisHealthIndicator_Healthy(t *testing.T) {
	factory := NewMockRedisConnectionFactory()
	hi := NewThresholdedRedisHealthIndicator(factory)

	status, err := hi.Health()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if status != "up" {
		t.Fatalf("expected status up, got %s", status)
	}
}

func TestThresholdedRedisHealthIndicator_Unhealthy(t *testing.T) {
	factory := &MockRedisConnectionFactory{pingErr: errors.New("connection refused")}
	hi := NewThresholdedRedisHealthIndicatorWithThreshold(factory, 3)

	// First two failures should return degraded
	for i := 0; i < 2; i++ {
		status, err := hi.Health()
		if err == nil {
			t.Fatalf("expected error on attempt %d", i+1)
		}
		if status != "degraded" {
			t.Fatalf("expected status degraded, got %s", status)
		}
	}

	// Third failure should return out_of_service
	status, err := hi.Health()
	if err == nil {
		t.Fatal("expected error on third failure")
	}
	if status != "out_of_service" {
		t.Fatalf("expected status out_of_service, got %s", status)
	}
}

func TestThresholdedRedisHealthIndicator_Recovery(t *testing.T) {
	factory := &MockRedisConnectionFactory{pingErr: errors.New("connection refused")}
	hi := NewThresholdedRedisHealthIndicatorWithThreshold(factory, 2)

	// First failure
	_, err := hi.Health()
	if err == nil {
		t.Fatal("expected error on first failure")
	}

	// Second failure - out of service
	status, err := hi.Health()
	if err == nil {
		t.Fatal("expected error on second failure")
	}
	if status != "out_of_service" {
		t.Fatalf("expected status out_of_service, got %s", status)
	}

	// Now fix the factory
	factory.pingErr = nil

	// Should recover
	status, err = hi.Health()
	if err != nil {
		t.Fatalf("unexpected error after recovery: %v", err)
	}
	if status != "up" {
		t.Fatalf("expected status up after recovery, got %s", status)
	}
}

func TestThresholdedRedisHealthIndicator_NilFactory(t *testing.T) {
	hi := NewThresholdedRedisHealthIndicator(nil)

	status, err := hi.Health()
	if err == nil {
		t.Fatal("expected error for nil factory")
	}
	if status != "out_of_service" {
		t.Fatalf("expected status out_of_service, got %s", status)
	}
}

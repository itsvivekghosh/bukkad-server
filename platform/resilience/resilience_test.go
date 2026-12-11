package resilience

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/sony/gobreaker"
)

func TestRetryConfig(t *testing.T) {
	config := RetryConfig{
		MaxRetries: 3,
		BaseDelay:  time.Second,
		MaxDelay:   time.Minute,
		Jitter:     true,
		Retryable:  func(err error) bool { return true },
	}
	assert.Equal(t, 3, config.MaxRetries)
	assert.Equal(t, time.Second, config.BaseDelay)
	assert.Equal(t, time.Minute, config.MaxDelay)
	assert.True(t, config.Jitter)
	assert.NotNil(t, config.Retryable)
}

func TestCircuitBreakerConfig(t *testing.T) {
	config := CircuitBreakerConfig{
		Name:         "test",
		MaxRequests:  10,
		Interval:     time.Minute,
		Timeout:      time.Minute,
		FailureRatio: 0.5,
		MinRequests:  5,
	}
	assert.Equal(t, "test", config.Name)
	assert.Equal(t, uint32(10), config.MaxRequests)
	assert.Equal(t, 0.5, config.FailureRatio)
}

func TestExecuteWithCircuitBreaker(t *testing.T) {
	cb := gobreaker.NewCircuitBreaker(gobreaker.Settings{
		Name: "test",
	})
	result, err := ExecuteWithCircuitBreaker(context.Background(), cb, func() (interface{}, error) {
		return "success", nil
	})
	assert.NoError(t, err)
	assert.Equal(t, "success", result)
}

func TestRetry(t *testing.T) {
	config := RetryConfig{
		MaxRetries: 3,
		BaseDelay:  time.Millisecond,
		MaxDelay:   time.Second,
		Jitter:     true,
		Retryable:  func(err error) bool { return true },
	}
	err := Retry(context.Background(), config, func() error {
		return nil
	})
	assert.NoError(t, err)
}

func TestDefaultRetryConfig(t *testing.T) {
	config := DefaultRetryConfig()
	assert.Equal(t, 3, config.MaxRetries)
	assert.Equal(t, 100*time.Millisecond, config.BaseDelay)
	assert.Equal(t, 3*time.Second, config.MaxDelay)
	assert.True(t, config.Jitter)
	assert.NotNil(t, config.Retryable)
}
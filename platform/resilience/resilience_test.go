package resilience

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/sony/gobreaker"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewCircuitBreaker(t *testing.T) {
	cb := NewCircuitBreaker(CircuitBreakerConfig{
		Name: "test-cb",
	})
	require.NotNil(t, cb)
	assert.Equal(t, "test-cb", cb.Name())
}

func TestCircuitBreaker_Defaults(t *testing.T) {
	cb := NewCircuitBreaker(CircuitBreakerConfig{
		Name: "test-cb",
	})
	
	// Test defaults by checking the settings through Execute
	ctx := context.Background()
	result, err := ExecuteWithCircuitBreaker(ctx, cb, func() (interface{}, error) {
		return "success", nil
	})
	assert.NoError(t, err)
	assert.Equal(t, "success", result)
}

func TestCircuitBreaker_OpensOnFailures(t *testing.T) {
	cb := NewCircuitBreaker(CircuitBreakerConfig{
		Name:         "test-cb-fail",
		MaxRequests:  1,
		Interval:     100 * time.Millisecond,
		Timeout:      100 * time.Millisecond,
		FailureRatio: 0.5,
		MinRequests:  2,
	})
	
	ctx := context.Background()
	
	// First failure
	_, err := ExecuteWithCircuitBreaker(ctx, cb, func() (interface{}, error) {
		return nil, errors.New("failure")
	})
	assert.Error(t, err)
	
	// Second failure should open circuit
	_, err = ExecuteWithCircuitBreaker(ctx, cb, func() (interface{}, error) {
		return nil, errors.New("failure")
	})
	assert.Error(t, err)
	
	// Third request should fail fast due to open circuit
	_, err = ExecuteWithCircuitBreaker(ctx, cb, func() (interface{}, error) {
		return "success", nil
	})
	assert.Error(t, err)
	assert.ErrorIs(t, err, gobreaker.ErrOpenState)
}

func TestCircuitBreaker_HalfOpenAfterTimeout(t *testing.T) {
	cb := NewCircuitBreaker(CircuitBreakerConfig{
		Name:         "test-cb-halfopen",
		MaxRequests:  1,
		Interval:     50 * time.Millisecond,
		Timeout:      50 * time.Millisecond,
		FailureRatio: 0.5,
		MinRequests:  1,
	})
	
	ctx := context.Background()
	
	// Cause failure to open circuit
	_, _ = ExecuteWithCircuitBreaker(ctx, cb, func() (interface{}, error) {
		return nil, errors.New("failure")
	})
	
	// Wait for timeout
	time.Sleep(100 * time.Millisecond)
	
	// Should allow one request in half-open state
	result, err := ExecuteWithCircuitBreaker(ctx, cb, func() (interface{}, error) {
		return "half-open success", nil
	})
	assert.NoError(t, err)
	assert.Equal(t, "half-open success", result)
	
	// Circuit should close after success
	result, err = ExecuteWithCircuitBreaker(ctx, cb, func() (interface{}, error) {
		return "closed success", nil
	})
	assert.NoError(t, err)
	assert.Equal(t, "closed success", result)
}

func TestDefaultRetryConfig(t *testing.T) {
	cfg := DefaultRetryConfig()
	
	assert.Equal(t, 3, cfg.MaxRetries)
	assert.Equal(t, 100*time.Millisecond, cfg.BaseDelay)
	assert.Equal(t, 3*time.Second, cfg.MaxDelay)
	assert.True(t, cfg.Jitter)
	
	// Test retryable function
	assert.True(t, cfg.Retryable(errors.New("some error")))
	assert.False(t, cfg.Retryable(nil))
	assert.False(t, cfg.Retryable(context.Canceled))
	assert.False(t, cfg.Retryable(context.DeadlineExceeded))
}

func TestRetry_Success(t *testing.T) {
	cfg := DefaultRetryConfig()
	cfg.BaseDelay = 1 * time.Millisecond
	cfg.MaxRetries = 3
	
	callCount := 0
	err := Retry(context.Background(), cfg, func() error {
		callCount++
		if callCount < 2 {
			return errors.New("temporary error")
		}
		return nil
	})
	
	assert.NoError(t, err)
	assert.Equal(t, 2, callCount)
}

func TestRetry_FailureAfterMaxRetries(t *testing.T) {
	cfg := DefaultRetryConfig()
	cfg.BaseDelay = 1 * time.Millisecond
	cfg.MaxRetries = 2
	
	callCount := 0
	err := Retry(context.Background(), cfg, func() error {
		callCount++
		return errors.New("permanent error")
	})
	
	assert.Error(t, err)
	assert.Equal(t, 3, callCount) // Initial + 2 retries
	assert.Contains(t, err.Error(), "max retries exceeded")
}

func TestRetry_NonRetryableError(t *testing.T) {
	cfg := DefaultRetryConfig()
	cfg.BaseDelay = 1 * time.Millisecond
	cfg.MaxRetries = 3
	
	callCount := 0
	err := Retry(context.Background(), cfg, func() error {
		callCount++
		return context.Canceled // Non-retryable
	})
	
	assert.Error(t, err)
	assert.ErrorIs(t, err, context.Canceled)
	assert.Equal(t, 1, callCount) // Should not retry
}

func TestRetry_ContextCancellation(t *testing.T) {
	cfg := DefaultRetryConfig()
	cfg.BaseDelay = 10 * time.Millisecond
	cfg.MaxRetries = 10
	
	ctx, cancel := context.WithCancel(context.Background())
	
	callCount := 0
	go func() {
		time.Sleep(5 * time.Millisecond)
		cancel()
	}()
	
	err := Retry(ctx, cfg, func() error {
		callCount++
		return errors.New("temporary error")
	})
	
	assert.Error(t, err)
	assert.ErrorIs(t, err, context.Canceled)
}

func TestRetryWithResult_Success(t *testing.T) {
	cfg := DefaultRetryConfig()
	cfg.BaseDelay = 1 * time.Millisecond
	cfg.MaxRetries = 3
	
	callCount := 0
	result, err := RetryWithResult(context.Background(), cfg, func() (interface{}, error) {
		callCount++
		if callCount < 2 {
			return nil, errors.New("temporary error")
		}
		return "success", nil
	})
	
	assert.NoError(t, err)
	assert.Equal(t, "success", result)
	assert.Equal(t, 2, callCount)
}

func TestRetryWithResult_Failure(t *testing.T) {
	cfg := DefaultRetryConfig()
	cfg.BaseDelay = 1 * time.Millisecond
	cfg.MaxRetries = 2
	
	callCount := 0
	result, err := RetryWithResult(context.Background(), cfg, func() (interface{}, error) {
		callCount++
		return "", errors.New("permanent error")
	})
	
	assert.Error(t, err)
	assert.Equal(t, "", result)
	assert.Equal(t, 3, callCount)
}

func TestWithTimeout_Success(t *testing.T) {
	cfg := TimeoutConfig{Timeout: 100 * time.Millisecond}
	
	err := WithTimeout(context.Background(), cfg, func(ctx context.Context) error {
		return nil
	})
	assert.NoError(t, err)
}

func TestWithTimeout_Timeout(t *testing.T) {
	cfg := TimeoutConfig{Timeout: 10 * time.Millisecond}
	
	err := WithTimeout(context.Background(), cfg, func(ctx context.Context) error {
		time.Sleep(50 * time.Millisecond)
		return nil
	})
	
	assert.Error(t, err)
	assert.ErrorIs(t, err, context.DeadlineExceeded)
}

func TestWithTimeoutResult_Success(t *testing.T) {
	cfg := TimeoutConfig{Timeout: 100 * time.Millisecond}
	
	result, err := WithTimeoutResult(context.Background(), cfg, func(ctx context.Context) (interface{}, error) {
		return "success", nil
	})
	
	assert.NoError(t, err)
	assert.Equal(t, "success", result)
}


func TestTokenBucketRateLimiter(t *testing.T) {
	rl := NewTokenBucketRateLimiter(RateLimiterConfig{
		RequestsPerSecond: 10,
		Burst:             5,
	})
	
	// Should allow burst
	for i := 0; i < 5; i++ {
		assert.True(t, rl.Allow(), "burst %d should be allowed", i)
	}
	
	// Should deny after burst
	assert.False(t, rl.Allow(), "should deny after burst")
	
	// Wait for refill
	time.Sleep(200 * time.Millisecond)
	assert.True(t, rl.Allow(), "should allow after refill")
}

func TestTokenBucketRateLimiter_AllowN(t *testing.T) {
	rl := NewTokenBucketRateLimiter(RateLimiterConfig{
		RequestsPerSecond: 100,
		Burst:             10,
	})
	
	assert.True(t, rl.AllowN(5))
	assert.True(t, rl.AllowN(3))
	assert.False(t, rl.AllowN(3)) // Only 2 left
}


func TestBulkhead(t *testing.T) {
	bh := NewBulkhead(BulkheadConfig{
		MaxConcurrent: 2,
		MaxQueue:      5,
	})
	defer bh.Close()
	
	// Execute simple task
	err := bh.Execute(context.Background(), func() error {
		return nil
	})
	assert.NoError(t, err)
	
	// Execute with result
	result, err := bh.ExecuteWithResult(context.Background(), func() (interface{}, error) {
		return 42, nil
	})
	assert.NoError(t, err)
	assert.Equal(t, 42, result)
}



func TestNewResilienceMiddleware(t *testing.T) {
	m := NewResilienceMiddleware()
	require.NotNil(t, m)
	
	handler := m.Middleware()
	require.NotNil(t, handler)
}

func TestExecuteWithCircuitBreaker(t *testing.T) {
	cb := NewCircuitBreaker(CircuitBreakerConfig{
		Name: "test-exec",
	})
	
	result, err := ExecuteWithCircuitBreaker(context.Background(), cb, func() (interface{}, error) {
		return "test", nil
	})
	
	assert.NoError(t, err)
	assert.Equal(t, "test", result)
}
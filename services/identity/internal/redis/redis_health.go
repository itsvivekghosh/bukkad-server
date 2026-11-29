package redis

import (
	"context"
	"fmt"
	"time"
)

// RedisConnectionFactory represents a Redis connection factory interface.
type RedisConnectionFactory interface {
	Ping(ctx context.Context) error
}

// RedisHealthConfig replaces Spring Boot's auto-configured RedisHealthIndicator
// with a thresholded variant that tolerates brief Redis blips. The readiness
// group includes this indicator; it only flips to OUT_OF_SERVICE after
// failureThreshold consecutive failures.
type RedisHealthConfig struct {
	connectionFactory RedisConnectionFactory
}

// NewRedisHealthConfig creates a new RedisHealthConfig.
func NewRedisHealthConfig(connectionFactory RedisConnectionFactory) *RedisHealthConfig {
	return &RedisHealthConfig{connectionFactory: connectionFactory}
}

// ThresholdedRedisHealthIndicator prevents readiness flaps on brief Redis
// blips by requiring failureThreshold consecutive failures before reporting
// OUT_OF_SERVICE. This stops HPA scale-down/up churn when Redis latency
// spikes for < 5s.
type ThresholdedRedisHealthIndicator struct {
	connectionFactory   RedisConnectionFactory
	failureThreshold    int
	consecutiveFailures int
}

const defaultFailureThreshold = 3

// NewThresholdedRedisHealthIndicator creates a new ThresholdedRedisHealthIndicator
// with the default failure threshold of 3.
func NewThresholdedRedisHealthIndicator(connectionFactory RedisConnectionFactory) *ThresholdedRedisHealthIndicator {
	return NewThresholdedRedisHealthIndicatorWithThreshold(connectionFactory, defaultFailureThreshold)
}

// NewThresholdedRedisHealthIndicatorWithThreshold creates a new
// ThresholdedRedisHealthIndicator with a custom failure threshold.
func NewThresholdedRedisHealthIndicatorWithThreshold(connectionFactory RedisConnectionFactory, failureThreshold int) *ThresholdedRedisHealthIndicator {
	return &ThresholdedRedisHealthIndicator{
		connectionFactory: connectionFactory,
		failureThreshold:  failureThreshold,
	}
}

// Health checks the Redis connection health.
func (h *ThresholdedRedisHealthIndicator) Health() (string, error) {
	if h.connectionFactory == nil {
		h.consecutiveFailures++
		return "out_of_service", fmt.Errorf("no connection factory")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err := h.connectionFactory.Ping(ctx)
	if err != nil {
		failures := h.consecutiveFailures + 1
		h.consecutiveFailures = failures
		down := failures >= h.failureThreshold
		if down {
			return "out_of_service", fmt.Errorf("consecutive failures: %d, error: %w", failures, err)
		}
		return "degraded", fmt.Errorf("consecutive failures: %d, error: %w", failures, err)
	}

	h.consecutiveFailures = 0
	return "up", nil
}

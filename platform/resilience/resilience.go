package resilience

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"net/http"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/sony/gobreaker"
)

// CircuitBreakerConfig holds circuit breaker configuration
type CircuitBreakerConfig struct {
	Name          string
	MaxRequests   uint32
	Interval      time.Duration
	Timeout       time.Duration
	FailureRatio  float64
	MinRequests   uint32
	OnStateChange func(name string, from, to gobreaker.State)
}

// NewCircuitBreaker creates a new circuit breaker
func NewCircuitBreaker(cfg CircuitBreakerConfig) *gobreaker.CircuitBreaker {
	if cfg.MaxRequests == 0 {
		cfg.MaxRequests = 3
	}
	if cfg.Interval == 0 {
		cfg.Interval = 10 * time.Second
	}
	if cfg.Timeout == 0 {
		cfg.Timeout = 30 * time.Second
	}
	if cfg.FailureRatio == 0 {
		cfg.FailureRatio = 0.5
	}
	if cfg.MinRequests == 0 {
		cfg.MinRequests = 10
	}

	settings := gobreaker.Settings{
		Name:        cfg.Name,
		MaxRequests: cfg.MaxRequests,
		Interval:    cfg.Interval,
		Timeout:     cfg.Timeout,
		ReadyToTrip: func(counts gobreaker.Counts) bool {
			if counts.Requests < cfg.MinRequests {
				return false
			}
			failureRatio := float64(counts.TotalFailures) / float64(counts.Requests)
			return failureRatio >= cfg.FailureRatio
		},
		OnStateChange: cfg.OnStateChange,
	}

	return gobreaker.NewCircuitBreaker(settings)
}

// ExecuteWithCircuitBreaker executes a function with circuit breaker protection
func ExecuteWithCircuitBreaker(ctx context.Context, cb *gobreaker.CircuitBreaker, fn func() (interface{}, error)) (interface{}, error) {
	return cb.Execute(func() (interface{}, error) {
		return fn()
	})
}

// RetryConfig holds retry configuration
type RetryConfig struct {
	MaxRetries   int
	BaseDelay    time.Duration
	MaxDelay     time.Duration
	Jitter       bool
	Retryable    func(error) bool
}

// DefaultRetryConfig returns a default retry configuration
func DefaultRetryConfig() RetryConfig {
	return RetryConfig{
		MaxRetries: 3,
		BaseDelay:  100 * time.Millisecond,
		MaxDelay:   3 * time.Second,
		Jitter:     true,
		Retryable: func(err error) bool {
			if err == nil {
				return false
			}
			// Don't retry on context cancellation
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return false
			}
			return true
		},
	}
}

// Retry executes a function with retry logic
func Retry(ctx context.Context, cfg RetryConfig, fn func() error) error {
	var lastErr error

	retryable := cfg.Retryable
	if retryable == nil {
		retryable = func(err error) bool {
			if err == nil {
				return false
			}
			// Don't retry on context cancellation
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return false
			}
			return true
		}
	}

	for attempt := 0; attempt <= cfg.MaxRetries; attempt++ {
		err := fn()
		if err == nil {
			return nil
		}

		lastErr = err

		// Check if error is retryable
		if !retryable(err) {
			return err
		}

		if attempt < cfg.MaxRetries {
			delay := cfg.BaseDelay * time.Duration(1<<attempt)
			if delay > cfg.MaxDelay {
				delay = cfg.MaxDelay
			}

			if cfg.Jitter {
				// Add jitter: ±25%
				jitter := time.Duration(rand.Float64() * float64(delay) * 0.5)
				delay = delay - jitter/2 + jitter
			}

			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(delay):
			}
		}
	}

	return fmt.Errorf("max retries exceeded: %w", lastErr)
}

// RetryResult holds the result of a retry operation
type RetryResult struct {
	Result interface{}
	Error  error
}

// RetryWithResult executes a function with retry logic and returns a result
func RetryWithResult(ctx context.Context, cfg RetryConfig, fn func() (interface{}, error)) (interface{}, error) {
	var result interface{}
	var lastErr error

	for attempt := 0; attempt <= cfg.MaxRetries; attempt++ {
		res, err := fn()
		if err == nil {
			return res, nil
		}

		result = res
		lastErr = err

		if !cfg.Retryable(err) {
			return result, err
		}

		if attempt < cfg.MaxRetries {
			delay := cfg.BaseDelay * time.Duration(1<<attempt)
			if delay > cfg.MaxDelay {
				delay = cfg.MaxDelay
			}

			if cfg.Jitter {
				jitter := time.Duration(rand.Float64() * float64(delay) * 0.5)
				delay = delay - jitter/2 + jitter
			}

			select {
			case <-ctx.Done():
				return result, ctx.Err()
			case <-time.After(delay):
			}
		}
	}

	return result, fmt.Errorf("max retries exceeded: %w", lastErr)
}

// TimeoutConfig holds timeout configuration
type TimeoutConfig struct {
	Timeout time.Duration
}

// WithTimeout wraps a function with a timeout
func WithTimeout(ctx context.Context, cfg TimeoutConfig, fn func(context.Context) error) error {
	if cfg.Timeout <= 0 {
		return fn(ctx)
	}

	ctx, cancel := context.WithTimeout(ctx, cfg.Timeout)
	defer cancel()

	done := make(chan error, 1)
	go func() {
		done <- fn(ctx)
	}()

	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

// WithTimeoutResult wraps a function with a timeout and returns a result
func WithTimeoutResult(ctx context.Context, cfg TimeoutConfig, fn func(context.Context) (interface{}, error)) (interface{}, error) {
	var result interface{}
	if cfg.Timeout <= 0 {
		return fn(ctx)
	}

	ctx, cancel := context.WithTimeout(ctx, cfg.Timeout)
	defer cancel()

	done := make(chan RetryResult, 1)

	go func() {
		res, err := fn(ctx)
		done <- RetryResult{Result: res, Error: err}
	}()

	select {
	case res := <-done:
		return res.Result, res.Error
	case <-ctx.Done():
		return result, ctx.Err()
	}
}

// RateLimiterConfig holds rate limiter configuration
type RateLimiterConfig struct {
	RequestsPerSecond float64
	Burst             int
}

// TokenBucketRateLimiter implements a token bucket rate limiter
type TokenBucketRateLimiter struct {
	rate       float64
	burst      int
	tokens     float64
	lastRefill time.Time
}

// NewTokenBucketRateLimiter creates a new token bucket rate limiter
func NewTokenBucketRateLimiter(cfg RateLimiterConfig) *TokenBucketRateLimiter {
	if cfg.RequestsPerSecond <= 0 {
		cfg.RequestsPerSecond = 100
	}
	if cfg.Burst <= 0 {
		cfg.Burst = 100
	}

	return &TokenBucketRateLimiter{
		rate:       cfg.RequestsPerSecond,
		burst:      cfg.Burst,
		tokens:     float64(cfg.Burst),
		lastRefill: time.Now(),
	}
}

// Allow checks if a request is allowed
func (r *TokenBucketRateLimiter) Allow() bool {
	r.refill()
	if r.tokens >= 1 {
		r.tokens--
		return true
	}
	return false
}

// AllowN checks if n requests are allowed
func (r *TokenBucketRateLimiter) AllowN(n int) bool {
	r.refill()
	if r.tokens >= float64(n) {
		r.tokens -= float64(n)
		return true
	}
	return false
}

func (r *TokenBucketRateLimiter) refill() {
	now := time.Now()
	elapsed := now.Sub(r.lastRefill).Seconds()
	r.tokens = math.Min(float64(r.burst), r.tokens+elapsed*r.rate)
	r.lastRefill = now
}

// Wait waits until a request is allowed
func (r *TokenBucketRateLimiter) Wait(ctx context.Context) error {
	for {
		if r.Allow() {
			return nil
		}

		// Calculate wait time
		waitTime := time.Duration((1 - r.tokens) / r.rate * float64(time.Second))
		if waitTime < time.Millisecond {
			waitTime = time.Millisecond
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(waitTime):
		}
	}
}

// BulkheadConfig holds bulkhead configuration
type BulkheadConfig struct {
	MaxConcurrent int
	MaxQueue      int
}

// Bulkhead implements a bulkhead pattern for limiting concurrent executions
type Bulkhead struct {
	semaphore chan struct{}
	queue     chan func()
	mu        sync.RWMutex
	closed    bool
}

// NewBulkhead creates a new bulkhead
func NewBulkhead(cfg BulkheadConfig) *Bulkhead {
	if cfg.MaxConcurrent <= 0 {
		cfg.MaxConcurrent = 100
	}
	if cfg.MaxQueue <= 0 {
		cfg.MaxQueue = 1000
	}

	b := &Bulkhead{
		semaphore: make(chan struct{}, cfg.MaxConcurrent),
		queue:     make(chan func(), cfg.MaxQueue),
	}

	// Start worker goroutines
	for i := 0; i < cfg.MaxConcurrent; i++ {
		go b.worker()
	}

	return b
}

func (b *Bulkhead) worker() {
	for fn := range b.queue {
		b.semaphore <- struct{}{}
		fn()
		<-b.semaphore
	}
}

// Execute executes a function through the bulkhead
func (b *Bulkhead) Execute(ctx context.Context, fn func() error) error {
	done := make(chan error, 1)

	b.mu.RLock()
	if b.closed {
		b.mu.RUnlock()
		return errors.New("bulkhead is closed")
	}
	select {
	case b.queue <- func() { done <- fn() }:
		b.mu.RUnlock()
		return <-done
	case <-ctx.Done():
		b.mu.RUnlock()
		return ctx.Err()
	}
}

// ExecuteWithResult executes a function through the bulkhead and returns a result
func (b *Bulkhead) ExecuteWithResult(ctx context.Context, fn func() (interface{}, error)) (interface{}, error) {
	var result interface{}
	done := make(chan RetryResult, 1)

	b.mu.RLock()
	if b.closed {
		b.mu.RUnlock()
		return result, errors.New("bulkhead is closed")
	}
	select {
	case b.queue <- func() {
		res, err := fn()
		done <- RetryResult{Result: res, Error: err}
	}:
		b.mu.RUnlock()
		res := <-done
		return res.Result, res.Error
	case <-ctx.Done():
		b.mu.RUnlock()
		return result, ctx.Err()
	}
}

// Close closes the bulkhead safely (idempotent, no send-on-closed panic)
func (b *Bulkhead) Close() {
	b.mu.Lock()
	defer b.mu.Unlock()
	if !b.closed {
		b.closed = true
		close(b.queue)
	}
}

// ResilienceMiddleware provides resilience patterns as Fiber middleware
type ResilienceMiddleware struct {
	circuitBreaker *gobreaker.CircuitBreaker
	retryConfig    RetryConfig
	rateLimiter    *TokenBucketRateLimiter
	bulkhead       *Bulkhead
}

// NewResilienceMiddleware creates a new resilience middleware
func NewResilienceMiddleware() *ResilienceMiddleware {
	return &ResilienceMiddleware{
		circuitBreaker: NewCircuitBreaker(CircuitBreakerConfig{
			Name:         "http-middleware",
			MaxRequests:  3,
			Interval:     10 * time.Second,
			Timeout:      30 * time.Second,
			FailureRatio: 0.5,
			MinRequests:  10,
		}),
		retryConfig: DefaultRetryConfig(),
		rateLimiter: NewTokenBucketRateLimiter(RateLimiterConfig{
			RequestsPerSecond: 1000,
			Burst:             100,
		}),
		bulkhead: NewBulkhead(BulkheadConfig{
			MaxConcurrent: 100,
			MaxQueue:      1000,
		}),
	}
}

// Middleware returns the Fiber middleware handler
func (m *ResilienceMiddleware) Middleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Rate limiting
		if !m.rateLimiter.Allow() {
			return c.Status(http.StatusTooManyRequests).JSON(fiber.Map{
				"error": "rate limit exceeded",
			})
		}

		// Execute with circuit breaker
		result, err := ExecuteWithCircuitBreaker(c.Context(), m.circuitBreaker, func() (interface{}, error) {
			return nil, c.Next()
		})

		if err != nil {
			// Check if it's a circuit breaker error
			if errors.Is(err, gobreaker.ErrOpenState) {
				return c.Status(http.StatusServiceUnavailable).JSON(fiber.Map{
					"error": "service temporarily unavailable",
				})
			}
			return err
		}

		_ = result
		return nil
	}
}
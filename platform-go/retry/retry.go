package retry

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

type RetryPolicy interface {
	NextAttempt(ctx context.Context, attempt int, err error) (bool, time.Duration, error)
}

type RetryConfig struct {
	MaxAttempts        int
	InitialInterval    time.Duration
	MaxInterval        time.Duration
	Multiplier         float64
	RandomizationFactor float64
	RetryableErrors    []error
	RetryableStatusCodes []int
}

type ExponentialBackoff struct {
	config RetryConfig
}

func NewExponentialBackoff(config RetryConfig) *ExponentialBackoff {
	if config.MaxAttempts == 0 {
		config.MaxAttempts = 3
	}
	if config.InitialInterval == 0 {
		config.InitialInterval = 100 * time.Millisecond
	}
	if config.MaxInterval == 0 {
		config.MaxInterval = 30 * time.Second
	}
	if config.Multiplier == 0 {
		config.Multiplier = 2.0
	}
	if config.RandomizationFactor == 0 {
		config.RandomizationFactor = 0.5
	}

	return &ExponentialBackoff{config: config}
}

func (r *ExponentialBackoff) NextAttempt(ctx context.Context, attempt int, err error) (bool, time.Duration, error) {
	if attempt >= r.config.MaxAttempts {
		return false, 0, fmt.Errorf("max attempts reached: %w", err)
	}

	if !r.isRetryable(err) {
		return false, 0, fmt.Errorf("non-retryable error: %w", err)
	}

	interval := r.calculateInterval(attempt)
	return true, interval, nil
}

func (r *ExponentialBackoff) isRetryable(err error) bool {
	if err == nil {
		return false
	}

	for _, retryableErr := range r.config.RetryableErrors {
		if errors.Is(err, retryableErr) {
			return true
		}
	}

	return true // Default to retryable
}

func (r *ExponentialBackoff) calculateInterval(attempt int) time.Duration {
	interval := float64(r.config.InitialInterval) * pow(r.config.Multiplier, float64(attempt))
	if interval > float64(r.config.MaxInterval) {
		interval = float64(r.config.MaxInterval)
	}

	// Add jitter
	jitter := interval * r.config.RandomizationFactor * (2*0.5 - 1)
	interval += jitter

	if interval < 0 {
		interval = 0
	}

	return time.Duration(interval)
}

func pow(base, exp float64) float64 {
	result := 1.0
	for i := 0; i < int(exp); i++ {
		result *= base
	}
	return result
}

type FixedIntervalRetry struct {
	config RetryConfig
}

func NewFixedIntervalRetry(config RetryConfig) *FixedIntervalRetry {
	if config.MaxAttempts == 0 {
		config.MaxAttempts = 3
	}
	if config.InitialInterval == 0 {
		config.InitialInterval = time.Second
	}
	return &FixedIntervalRetry{config: config}
}

func (r *FixedIntervalRetry) NextAttempt(ctx context.Context, attempt int, err error) (bool, time.Duration, error) {
	if attempt >= r.config.MaxAttempts {
		return false, 0, fmt.Errorf("max attempts reached: %w", err)
	}

	if !r.isRetryable(err) {
		return false, 0, fmt.Errorf("non-retryable error: %w", err)
	}

	return true, r.config.InitialInterval, nil
}

func (r *FixedIntervalRetry) isRetryable(err error) bool {
	if err == nil {
		return false
	}
	for _, retryableErr := range r.config.RetryableErrors {
		if errors.Is(err, retryableErr) {
			return true
		}
	}
	return true
}

type RetryableError interface {
	error
	Retryable() bool
}

type retryableError struct {
	err       error
	retryable bool
}

func NewRetryableError(err error, retryable bool) error {
	return &retryableError{err: err, retryable: retryable}
}

func (e *retryableError) Error() string {
	return e.err.Error()
}

func (e *retryableError) Unwrap() error {
	return e.err
}

func (e *retryableError) Retryable() bool {
	return e.retryable
}

func IsRetryable(err error) bool {
	var retryable RetryableError
	if errors.As(err, &retryable) {
		return retryable.Retryable()
	}
	return false
}

func WithRetry(ctx context.Context, policy RetryPolicy, fn func(context.Context) error) error {
	for attempt := 0; ; attempt++ {
		err := fn(ctx)
		if err == nil {
			return nil
		}

		retry, interval, retryErr := policy.NextAttempt(ctx, attempt, err)
		if !retry || retryErr != nil {
			return retryErr
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(interval):
			// Continue to next attempt
		}
	}
}

func WithRetryContext(ctx context.Context, policy RetryPolicy, fn func(context.Context) error) error {
	attempt := 0
	var lastErr error

	for {
		err := fn(ctx)
		if err == nil {
			return nil
		}

		lastErr = err

		retry, interval, retryErr := policy.NextAttempt(ctx, attempt, err)
		if !retry || retryErr != nil {
			return fmt.Errorf("retry exhausted after %d attempts: %w", attempt, lastErr)
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(interval):
			attempt++
			continue
		}
	}
}

type CircuitBreaker struct {
	failures     int
	successes    int
	state        CircuitState
	threshold    int
	timeout      time.Duration
	lastFailure  time.Time
	mu           sync.Mutex
}

type CircuitState int

const (
	CircuitClosed CircuitState = iota
	CircuitOpen
	CircuitHalfOpen
)

func NewCircuitBreaker(threshold int, timeout time.Duration) *CircuitBreaker {
	return &CircuitBreaker{
		threshold: threshold,
		timeout:   timeout,
		state:     CircuitClosed,
	}
}

func (cb *CircuitBreaker) Execute(ctx context.Context, fn func() error) error {
	cb.mu.Lock()
	if cb.state == CircuitOpen {
		if time.Since(cb.lastFailure) > cb.timeout {
			cb.state = CircuitHalfOpen
		} else {
			cb.mu.Unlock()
			return fmt.Errorf("circuit breaker is open")
		}
	}
	cb.mu.Unlock()

	err := fn()

	cb.mu.Lock()
	defer cb.mu.Unlock()

	if err != nil {
		cb.failures++
		cb.lastFailure = time.Now()
		if cb.failures >= cb.threshold {
			cb.state = CircuitOpen
		}
		return err
	}

	cb.successes++
	cb.failures = 0
	if cb.state == CircuitHalfOpen {
		cb.state = CircuitClosed
	}
	return nil
}

func (cb *CircuitBreaker) State() CircuitState {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	return cb.state
}

func (cb *CircuitBreaker) Reset() {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	cb.failures = 0
	cb.successes = 0
	cb.state = CircuitClosed
}

type RetryWithCircuitBreaker struct {
	policy         RetryPolicy
	circuitBreaker *CircuitBreaker
}

func NewRetryWithCircuitBreaker(policy RetryPolicy, cb *CircuitBreaker) *RetryWithCircuitBreaker {
	return &RetryWithCircuitBreaker{
		policy:         policy,
		circuitBreaker: cb,
	}
}

func (r *RetryWithCircuitBreaker) Execute(ctx context.Context, fn func() error) error {
	return r.circuitBreaker.Execute(ctx, func() error {
		return WithRetryContext(ctx, r.policy, func(ctx context.Context) error {
			return fn()
		})
	})
}
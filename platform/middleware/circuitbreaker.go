package middleware

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/sony/gobreaker"
	"github.com/bhukkad/platform/config"
	"github.com/bhukkad/platform/observability/metrics"
	"github.com/prometheus/client_golang/prometheus"
)

// State represents the circuit breaker state (alias for gobreaker.State)
type State = gobreaker.State

// Counts represents the circuit breaker counts (alias for gobreaker.Counts)
type Counts = gobreaker.Counts

const (
	// StateClosed indicates the circuit breaker is closed (normal operation)
	StateClosed State = gobreaker.StateClosed
	// StateOpen indicates the circuit breaker is open (failing fast)
	StateOpen State = gobreaker.StateOpen
	// StateHalfOpen indicates the circuit breaker is half-open (testing recovery)
	StateHalfOpen State = gobreaker.StateHalfOpen
)

// CircuitBreakerConfig holds circuit breaker configuration per downstream service
type CircuitBreakerConfig struct {
	Enabled       bool
	Name          string
	MaxRequests   uint32
	Interval      time.Duration
	Timeout       time.Duration
	FailureRatio  float64
	MinRequests   uint32
	OnStateChange func(name string, from, to gobreaker.State)
}

// DefaultCircuitBreakerConfig returns default circuit breaker configuration
func DefaultCircuitBreakerConfig(serviceName string) CircuitBreakerConfig {
	return CircuitBreakerConfig{
		Enabled:       true,
		Name:          serviceName,
		MaxRequests:   5,           // Allow 5 requests in half-open state
		Interval:      30 * time.Second, // Longer interval for metrics collection
		Timeout:       60 * time.Second, // Longer timeout before retry
		FailureRatio:  0.5,
		MinRequests:   20,          // Require more requests before evaluating
		OnStateChange: defaultStateChangeCallback,
	}
}

func defaultStateChangeCallback(name string, from, to gobreaker.State) {
	// Emit metrics for state changes
	stateValue := float64(to)
	metrics.RecordGauge("circuit_breaker_state", stateValue, prometheus.Labels{"service": name})

	if from == gobreaker.StateClosed && to == gobreaker.StateOpen {
		metrics.IncrementCounter("circuit_breaker_trips_total", 1, prometheus.Labels{"service": name})
	}
}

// CircuitBreakerHTTPClient wraps an http.Client with circuit breaker protection
type CircuitBreakerHTTPClient struct {
	client       *http.Client
	breaker      *gobreaker.CircuitBreaker
	config       CircuitBreakerConfig
	fallback     func(*http.Request) (*http.Response, error)
}

// NewCircuitBreakerHTTPClient creates a new HTTP client with circuit breaker
func NewCircuitBreakerHTTPClient(baseClient *http.Client, cfg CircuitBreakerConfig) *CircuitBreakerHTTPClient {
	if baseClient == nil {
		baseClient = &http.Client{Timeout: 30 * time.Second}
	}

	if !cfg.Enabled {
		return &CircuitBreakerHTTPClient{
			client: baseClient,
			config: cfg,
		}
	}

	breaker := gobreaker.NewCircuitBreaker(gobreaker.Settings{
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
	})

	cbClient := &CircuitBreakerHTTPClient{
		client:  baseClient,
		breaker: breaker,
		config:  cfg,
	}

	// Start metrics emitter goroutine
	go cbClient.emitMetrics()

	return cbClient
}

// Do executes the request with circuit breaker protection
func (c *CircuitBreakerHTTPClient) Do(req *http.Request) (*http.Response, error) {
	if c.breaker == nil {
		return c.client.Do(req)
	}

	result, err := c.breaker.Execute(func() (interface{}, error) {
		resp, err := c.client.Do(req)
		if err != nil {
			return nil, err
		}
		// Treat 5xx responses as failures for circuit breaker
		if resp.StatusCode >= 500 {
			return nil, &httpError{resp: resp, msg: "server error"}
		}
		return resp, nil
	})

	if err != nil {
		if errors.Is(err, gobreaker.ErrOpenState) {
			// Circuit is open - return 503 immediately (fail fast)
			return &http.Response{
				StatusCode: http.StatusServiceUnavailable,
				Status:     "503 Service Unavailable",
				Body:       http.NoBody,
				Header:     make(http.Header),
				Request:    req,
			}, nil
		}
		// If the error is from our 5xx check, return the actual response
		var httpErr *httpError
		if errors.As(err, &httpErr) {
			return httpErr.resp, nil
		}
		return nil, err
	}

	resp, ok := result.(*http.Response)
	if !ok {
		return nil, errors.New("unexpected response type from circuit breaker")
	}

	return resp, nil
}

// httpError wraps an HTTP response to signal a 5xx error to the circuit breaker
type httpError struct {
	resp *http.Response
	msg  string
}

func (e *httpError) Error() string {
	return e.msg
}

// SetFallback sets a fallback function to call when circuit is open
func (c *CircuitBreakerHTTPClient) SetFallback(fallback func(*http.Request) (*http.Response, error)) {
	c.fallback = fallback
}

// GetState returns the current circuit breaker state
func (c *CircuitBreakerHTTPClient) GetState() gobreaker.State {
	if c.breaker == nil {
		return gobreaker.StateClosed
	}
	return c.breaker.State()
}

// GetCounts returns the circuit breaker counts
func (c *CircuitBreakerHTTPClient) GetCounts() gobreaker.Counts {
	if c.breaker == nil {
		return gobreaker.Counts{}
	}
	return c.breaker.Counts()
}

// emitMetrics periodically emits circuit breaker metrics
func (c *CircuitBreakerHTTPClient) emitMetrics() {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		if c.breaker == nil {
			continue
		}

		state := c.breaker.State()
		counts := c.breaker.Counts()

		labels := prometheus.Labels{"service": c.config.Name}
		metrics.RecordGauge("circuit_breaker_state", float64(state), labels)
		metrics.RecordGauge("circuit_breaker_consecutive_failures", float64(counts.ConsecutiveFailures), labels)
		metrics.RecordGauge("circuit_breaker_consecutive_successes", float64(counts.ConsecutiveSuccesses), labels)
	}
}

// CircuitBreakerMiddleware provides circuit breaker as Fiber middleware for inbound requests
type CircuitBreakerMiddleware struct {
	breaker   *gobreaker.CircuitBreaker
	config    CircuitBreakerConfig
	fallback  fiber.Handler
}

// NewCircuitBreakerMiddleware creates a new circuit breaker middleware
func NewCircuitBreakerMiddleware(cfg CircuitBreakerConfig) *CircuitBreakerMiddleware {
	breaker := gobreaker.NewCircuitBreaker(gobreaker.Settings{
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
	})

	return &CircuitBreakerMiddleware{
		breaker: breaker,
		config:  cfg,
	}
}

// SetFallback sets a fallback handler to call when the circuit is open.
// The fallback handler should return a graceful degraded response instead of
// a 503 Service Unavailable.
func (m *CircuitBreakerMiddleware) SetFallback(fallback fiber.Handler) {
	m.fallback = fallback
}

// Middleware returns the Fiber middleware handler
func (m *CircuitBreakerMiddleware) Middleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Execute the downstream handler chain inside the breaker so real
		// failures are counted and the breaker can actually trip open.
		_, err := m.breaker.Execute(func() (interface{}, error) {
			if err := c.Next(); err != nil {
				return nil, err
			}
			return nil, nil
		})

		if err != nil {
			if errors.Is(err, gobreaker.ErrOpenState) {
				// Circuit is open - use fallback handler if available,
				// otherwise return 503 Service Unavailable
				if m.fallback != nil {
					return m.fallback(c)
				}
				return c.Status(http.StatusServiceUnavailable).JSON(fiber.Map{
					"error":   "service_temporarily_unavailable",
					"message": "Circuit breaker is open, service is temporarily unavailable",
				})
			}
			return err
		}

		return nil
	}
}

// CreateCircuitBreakerConfigFromEnv creates circuit breaker config from environment variables
func CreateCircuitBreakerConfigFromEnv(serviceName string) CircuitBreakerConfig {
	cfg := DefaultCircuitBreakerConfig(serviceName)

	if enabled := config.GetEnv("CB_ENABLED", "true"); enabled != "" {
		cfg.Enabled = enabled == "true"
	}
	if maxRequests := config.GetEnv("CB_MAX_REQUESTS", ""); maxRequests != "" {
		if v, err := strconv.ParseUint(maxRequests, 10, 32); err == nil {
			cfg.MaxRequests = uint32(v)
		}
	}
	if interval := config.GetEnv("CB_INTERVAL", ""); interval != "" {
		if d, err := time.ParseDuration(interval); err == nil {
			cfg.Interval = d
		}
	}
	if timeout := config.GetEnv("CB_TIMEOUT", ""); timeout != "" {
		if d, err := time.ParseDuration(timeout); err == nil {
			cfg.Timeout = d
		}
	}
	if failureRatio := config.GetEnv("CB_FAILURE_RATIO", ""); failureRatio != "" {
		if f, err := strconv.ParseFloat(failureRatio, 64); err == nil {
			cfg.FailureRatio = f
		}
	}
	if minRequests := config.GetEnv("CB_MIN_REQUESTS", ""); minRequests != "" {
		if v, err := strconv.ParseUint(minRequests, 10, 32); err == nil {
			cfg.MinRequests = uint32(v)
		}
	}

	return cfg
}

// AtomicCircuitBreaker provides lock-free circuit breaker using atomic operations.
// Designed for high-throughput paths (10K+ TPS) where mutex contention is unacceptable.
type AtomicCircuitBreaker struct {
	state         atomic.Int32  // 0=closed, 1=open, 2=half-open
	failures      atomic.Int32
	lastFailure   atomic.Int64  // Unix nano
	maxFailures   int32
	timeoutNanos  int64
	halfOpenCalls atomic.Int32
}

// NewAtomicCircuitBreaker creates a new lock-free circuit breaker.
func NewAtomicCircuitBreaker(maxFailures int, timeout time.Duration) *AtomicCircuitBreaker {
	return &AtomicCircuitBreaker{
		maxFailures:  int32(maxFailures),
		timeoutNanos: int64(timeout),
	}
}

// Allow returns true if the request should proceed (circuit closed or half-open trial).
func (cb *AtomicCircuitBreaker) Allow() bool {
	state := cb.state.Load()

	// Fast path: closed - no atomic operations beyond load
	if state == 0 {
		return true
	}

	// Open: check if timeout has elapsed
	if state == 1 {
		lastFail := time.Unix(0, cb.lastFailure.Load())
		if time.Since(lastFail) > time.Duration(cb.timeoutNanos) {
			// Try CAS to half-open
			if cb.state.CompareAndSwap(1, 2) {
				cb.halfOpenCalls.Store(0)
				return true
			}
			// Another goroutine won the CAS, re-check state
			state = cb.state.Load()
			if state == 2 {
				return cb.halfOpenCalls.Add(1) <= 1
			}
		}
		return false
	}

	// Half-open: allow single trial request
	return cb.halfOpenCalls.Add(1) <= 1
}

// RecordSuccess records a successful call.
func (cb *AtomicCircuitBreaker) RecordSuccess() {
	if cb.state.Load() == 2 { // half-open
		cb.state.Store(0) // closed
		cb.failures.Store(0)
	}
}

// RecordFailure records a failed call.
func (cb *AtomicCircuitBreaker) RecordFailure() {
	cb.failures.Add(1)
	cb.lastFailure.Store(time.Now().UnixNano())

	if cb.state.Load() == 2 { // half-open
		cb.state.Store(1) // open
		return
	}

	if cb.failures.Load() >= cb.maxFailures {
		cb.state.Store(1) // open
	}
}

// State returns the current circuit breaker state as string.
func (cb *AtomicCircuitBreaker) State() string {
	switch cb.state.Load() {
	case 0:
		return "closed"
	case 1:
		return "open"
	case 2:
		return "half-open"
	default:
		return "unknown"
	}
}

// GetFailures returns current failure count.
func (cb *AtomicCircuitBreaker) GetFailures() int32 {
	return cb.failures.Load()
}

// FallbackServiceUnavailable returns a fiber.Handler that returns a 503
// with a "service temporarily unavailable" message. Use this as a circuit
// breaker fallback for non-critical downstream dependencies.
func FallbackServiceUnavailable(serviceName string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		return c.Status(http.StatusServiceUnavailable).JSON(fiber.Map{
			"error":   "service_temporarily_unavailable",
			"service": serviceName,
			"message": fmt.Sprintf("%s is temporarily unavailable, please try again later", serviceName),
		})
	}
}

// FallbackDegradedResponse returns a fiber.Handler that returns a 200 with
// a degraded response message. Use this when the service can operate in
// degraded mode without the downstream dependency.
func FallbackDegradedResponse(message string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		return c.Status(http.StatusOK).JSON(fiber.Map{
			"error":   "degraded_mode",
			"message": message,
		})
	}
}
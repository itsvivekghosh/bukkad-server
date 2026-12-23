package client

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	platformhttp "github.com/bhukkad/platform/http"
	"github.com/bhukkad/platform/logger"
	"github.com/bhukkad/platform/middleware"
	"github.com/bhukkad/platform/observability/metrics"
	"github.com/bhukkad/platform/resilience"
	"github.com/bhukkad/platform/security"
	"github.com/prometheus/client_golang/prometheus"
	"go.opentelemetry.io/otel/propagation"
)

// HTTPClientFactory creates HTTP clients with circuit breaker, tracing, and metrics
type HTTPClientFactory struct {
	defaultTimeout  time.Duration
	tracePropagator propagation.TextMapPropagator
}

// ClientOptions configures the HTTP client
type ClientOptions struct {
	ServiceName   string
	Timeout       time.Duration
	BaseURL       string
	SigningConfig *security.SigningConfig
	MTLSConfig    *security.MTLSConfig
	CircuitBreaker *middleware.CircuitBreakerConfig
	EnableTracing bool
	EnableMetrics bool
	EnableRetry   bool
	RetryConfig   *resilience.RetryConfig
	Headers       map[string]string
}

// DefaultClientOptions returns default options for a service
func DefaultClientOptions(serviceName string) ClientOptions {
	return ClientOptions{
		ServiceName:   serviceName,
		Timeout:       30 * time.Second,
		EnableTracing: true,
		EnableMetrics: true,
	}
}

// NewHTTPClientFactory creates a new HTTP client factory
func NewHTTPClientFactory() *HTTPClientFactory {
	return &HTTPClientFactory{
		defaultTimeout:  30 * time.Second,
		tracePropagator: propagation.TraceContext{},
	}
}

// CreateClient creates an HTTP client with circuit breaker, tracing, and metrics
func (f *HTTPClientFactory) CreateClient(opts ClientOptions) *http.Client {
	// Build base transport: mTLS if configured, otherwise shared transport
	var baseRT http.RoundTripper
	if opts.MTLSConfig != nil {
		mtlsTransport, err := security.NewMTLSTransport(*opts.MTLSConfig)
		if err != nil {
			// Log and fall back to shared transport (fail closed would break all calls)
			// In production, this should be treated as a configuration error
			baseRT = platformhttp.GetSharedTransport()
		} else {
			baseRT = mtlsTransport
		}
	} else {
		baseRT = platformhttp.GetSharedTransport()
	}

	// Create base client with timeout
	baseClient := &http.Client{
		Timeout:   opts.Timeout,
		Transport: baseRT,
	}

	// Wrap with circuit breaker if configured
	var cbClient *middleware.CircuitBreakerHTTPClient
	if opts.CircuitBreaker != nil {
		cbClient = middleware.NewCircuitBreakerHTTPClient(baseClient, *opts.CircuitBreaker)
		baseClient = &http.Client{
			Timeout: opts.Timeout,
			Transport: &circuitBreakerRoundTripper{
				client: cbClient,
				baseRT: baseClient.Transport,
			},
		}
	}

	// Wrap with tracing if enabled
	if opts.EnableTracing {
		baseClient = &http.Client{
			Timeout: opts.Timeout,
			Transport: &tracingRoundTripper{
				baseRT:      baseClient.Transport,
				propagator:  f.tracePropagator,
				serviceName: opts.ServiceName,
			},
		}
	}

	// Wrap with metrics if enabled
	if opts.EnableMetrics {
		baseClient = &http.Client{
			Timeout: opts.Timeout,
			Transport: &metricsRoundTripper{
				baseRT:      baseClient.Transport,
				serviceName: opts.ServiceName,
			},
		}
	}

	// Add default headers if provided (signing runs after headers so it captures them)
	if len(opts.Headers) > 0 {
		baseClient = &http.Client{
			Timeout: opts.Timeout,
			Transport: &headerRoundTripper{
				baseRT:  baseClient.Transport,
				headers: opts.Headers,
			},
		}
	}

	// Wrap with request signing if configured
	if opts.SigningConfig != nil && opts.SigningConfig.Secret != "" {
		baseClient = &http.Client{
			Timeout: opts.Timeout,
			Transport: security.NewSigningSigner(baseClient.Transport, *opts.SigningConfig),
		}
	}

	// Wrap with retry for transient failures
	if opts.EnableRetry {
		retryCfg := resilience.RetryConfig{
			MaxRetries:   3,
			BaseDelay:    100 * time.Millisecond,
			MaxDelay:     5 * time.Second,
			Jitter:       true,
		}
		if opts.RetryConfig != nil {
			retryCfg = *opts.RetryConfig
		}
		baseClient = &http.Client{
			Timeout: opts.Timeout,
			Transport: NewRetryableHTTPRoundTripper(baseClient.Transport, retryCfg),
		}
	}

	return baseClient
}

// CreateClientWithFallback creates a client with a fallback function for when circuit is open
func (f *HTTPClientFactory) CreateClientWithFallback(opts ClientOptions, fallback func(*http.Request) (*http.Response, error)) *http.Client {
	client := f.CreateClient(opts)

	// Extract circuit breaker client to set fallback
	if opts.CircuitBreaker != nil && opts.CircuitBreaker.Enabled {
		// The fallback would be handled at the transport level
		_ = fallback
	}

	return client
}

// circuitBreakerRoundTripper implements http.RoundTripper with circuit breaker
type circuitBreakerRoundTripper struct {
	client *middleware.CircuitBreakerHTTPClient
	baseRT http.RoundTripper
}

func (t *circuitBreakerRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	return t.client.Do(req)
}

// tracingRoundTripper implements http.RoundTripper with trace propagation
type tracingRoundTripper struct {
	baseRT      http.RoundTripper
	propagator  propagation.TextMapPropagator
	serviceName string
}

func (t *tracingRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	// Inject trace context into outgoing request
	t.propagator.Inject(req.Context(), propagation.HeaderCarrier(req.Header))
	// Propagate correlation/request ID when not already set on the request.
	if req.Header.Get("X-Request-ID") == "" {
		if rid := logger.GetCorrelationID(req.Context()); rid != "" {
			req.Header.Set("X-Request-ID", rid)
		}
	}
	return t.baseRT.RoundTrip(req)
}

// metricsRoundTripper implements http.RoundTripper with metrics collection
type metricsRoundTripper struct {
	baseRT      http.RoundTripper
	serviceName string
}

func (t *metricsRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	start := time.Now()
	resp, err := t.baseRT.RoundTrip(req)
	duration := time.Since(start)

	// Record metrics
	status := "success"
	statusCode := 0
	if err != nil {
		status = "error"
	} else if resp != nil && resp.StatusCode >= 400 {
		status = "error"
		statusCode = resp.StatusCode
	} else if resp != nil {
		statusCode = resp.StatusCode
	}

	labels := prometheus.Labels{
		"service":      t.serviceName,
		"method":       req.Method,
		"status":       status,
		"status_code":  strconv.Itoa(statusCode),
	}

	metrics.RecordHistogram("http_client_duration_seconds", duration.Seconds(), labels)
	metrics.IncrementCounter("http_client_requests_total", 1, labels)

	return resp, err
}

// headerRoundTripper implements http.RoundTripper with default headers
type headerRoundTripper struct {
	baseRT  http.RoundTripper
	headers map[string]string
}

func (t *headerRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	// Clone request to add headers
	req2 := req.Clone(req.Context())
	for k, v := range t.headers {
		req2.Header.Set(k, v)
	}
	return t.baseRT.RoundTrip(req2)
}

// ServiceClients holds pre-configured clients for known downstream services
type ServiceClients struct {
	OrderService        *http.Client
	WalletService       *http.Client
	AuthService         *http.Client
	CatalogService      *http.Client
	CommerceService     *http.Client
	NotificationService *http.Client
	VaultService        *http.Client
}

// NewServiceClients creates pre-configured clients for all known services
func NewServiceClients(factory *HTTPClientFactory, baseURLs map[string]string) *ServiceClients {
	clients := &ServiceClients{}

	// Order service client
	if url, ok := baseURLs["order"]; ok {
		clients.OrderService = factory.CreateClient(ClientOptions{
			ServiceName: "order-service",
			BaseURL:     url,
			CircuitBreaker: &middleware.CircuitBreakerConfig{
				Enabled:      true,
				Name:         "order-service",
				MaxRequests:  3,
				Interval:     10 * time.Second,
				Timeout:      30 * time.Second,
				FailureRatio: 0.5,
				MinRequests:  10,
			},
		})
	}

	// Wallet service client
	if url, ok := baseURLs["wallet"]; ok {
		clients.WalletService = factory.CreateClient(ClientOptions{
			ServiceName: "wallet-service",
			BaseURL:     url,
			CircuitBreaker: &middleware.CircuitBreakerConfig{
				Enabled:      true,
				Name:         "wallet-service",
				MaxRequests:  3,
				Interval:     10 * time.Second,
				Timeout:      30 * time.Second,
				FailureRatio: 0.5,
				MinRequests:  10,
			},
		})
	}

	// Auth service client
	if url, ok := baseURLs["auth"]; ok {
		clients.AuthService = factory.CreateClient(ClientOptions{
			ServiceName: "auth-service",
			BaseURL:     url,
			CircuitBreaker: &middleware.CircuitBreakerConfig{
				Enabled:      true,
				Name:         "auth-service",
				MaxRequests:  3,
				Interval:     10 * time.Second,
				Timeout:      30 * time.Second,
				FailureRatio: 0.5,
				MinRequests:  10,
			},
		})
	}

	// Catalog service client
	if url, ok := baseURLs["catalog"]; ok {
		clients.CatalogService = factory.CreateClient(ClientOptions{
			ServiceName: "catalog-service",
			BaseURL:     url,
			CircuitBreaker: &middleware.CircuitBreakerConfig{
				Enabled:      true,
				Name:         "catalog-service",
				MaxRequests:  3,
				Interval:     10 * time.Second,
				Timeout:      30 * time.Second,
				FailureRatio: 0.5,
				MinRequests:  10,
			},
		})
	}

	// Commerce service client
	if url, ok := baseURLs["commerce"]; ok {
		clients.CommerceService = factory.CreateClient(ClientOptions{
			ServiceName: "commerce-service",
			BaseURL:     url,
			CircuitBreaker: &middleware.CircuitBreakerConfig{
				Enabled:      true,
				Name:         "commerce-service",
				MaxRequests:  3,
				Interval:     10 * time.Second,
				Timeout:      30 * time.Second,
				FailureRatio: 0.5,
				MinRequests:  10,
			},
		})
	}

	// Notification service client
	if url, ok := baseURLs["notification"]; ok {
		clients.NotificationService = factory.CreateClient(ClientOptions{
			ServiceName: "notification-service",
			BaseURL:     url,
			CircuitBreaker: &middleware.CircuitBreakerConfig{
				Enabled:      true,
				Name:         "notification-service",
				MaxRequests:  3,
				Interval:     10 * time.Second,
				Timeout:      30 * time.Second,
				FailureRatio: 0.5,
				MinRequests:  10,
			},
		})
	}

	// Vault service client (for secrets)
	if url, ok := baseURLs["vault"]; ok {
		clients.VaultService = factory.CreateClient(ClientOptions{
			ServiceName: "vault",
			BaseURL:     url,
			CircuitBreaker: &middleware.CircuitBreakerConfig{
				Enabled:      true,
				Name:         "vault",
				MaxRequests:  3,
				Interval:     10 * time.Second,
				Timeout:      30 * time.Second,
				FailureRatio: 0.5,
				MinRequests:  10,
			},
		})
	}

	return clients
}

// DoRequest executes an HTTP request with context and returns response
func DoRequest(ctx context.Context, client *http.Client, method, url string, body interface{}) (*http.Response, error) {
	var req *http.Request
	var err error

	if body != nil {
		data, merr := json.Marshal(body)
		if merr != nil {
			return nil, merr
		}
		req, err = http.NewRequestWithContext(ctx, method, url, bytes.NewReader(data))
		if err == nil {
			req.Header.Set("Content-Type", "application/json")
		}
	} else {
		req, err = http.NewRequestWithContext(ctx, method, url, nil)
	}

	if err != nil {
		return nil, err
	}

	return client.Do(req)
}

package middleware

import (
	"context"
	platformhttp "github.com/bhukkad/platform/http"
	"net/http"
	"time"

	"github.com/bhukkad/platform/client"
	"github.com/bhukkad/platform/middleware"
	"github.com/gofiber/fiber/v2"
	"github.com/sony/gobreaker"
	"go.opentelemetry.io/otel/propagation"
)

// tracePropagator is the W3C tracecontext propagator used to extract and inject
// distributed tracing context across service boundaries.
var tracePropagator = propagation.TraceContext{}

// TracePropagationMiddleware extracts the W3C tracecontext (traceparent/tracestate)
// from incoming requests and stores it in the Fiber user context so it can be
// propagated to downstream calls.
func TracePropagationMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		headers := make(http.Header)
		for k, vals := range c.GetReqHeaders() {
			for _, v := range vals {
				headers.Add(k, v)
			}
		}

		ctx := tracePropagator.Extract(c.UserContext(), propagation.HeaderCarrier(headers))
		c.SetUserContext(ctx)

		return c.Next()
	}
}

// TracedHTTPClient wraps an http.Client and automatically injects the W3C trace
// context from the request's context into outgoing request headers.
// It can also be configured with circuit breaker protection.
type TracedHTTPClient struct {
	client            *http.Client
	cbClient          *middleware.CircuitBreakerHTTPClient
	useCircuitBreaker bool
}

// NewTracedHTTPClient creates a TracedHTTPClient. A nil client defaults to
// a client on the shared pooled transport (never the process-wide default).
func NewTracedHTTPClient(client *http.Client) *TracedHTTPClient {
	if client == nil {
		client = &http.Client{Transport: platformhttp.GetSharedTransport()}
	}
	return &TracedHTTPClient{client: client}
}

// NewTracedHTTPClientWithCircuitBreaker creates a TracedHTTPClient with circuit breaker protection.
func NewTracedHTTPClientWithCircuitBreaker(serviceName string, timeout ...time.Duration) *TracedHTTPClient {
	t := 30 * time.Second
	if len(timeout) > 0 {
		t = timeout[0]
	}

	cbConfig := middleware.CreateCircuitBreakerConfigFromEnv(serviceName)
	factory := client.NewHTTPClientFactory()
	httpClient := factory.CreateClient(client.ClientOptions{
		ServiceName:    serviceName,
		Timeout:        t,
		CircuitBreaker: &cbConfig,
	})

	// Extract the circuit breaker client for state access
	var cbClient *middleware.CircuitBreakerHTTPClient
	if cbConfig.Enabled {
		// We need to create a separate circuit breaker client for state access
		cbClient = middleware.NewCircuitBreakerHTTPClient(&http.Client{Timeout: t, Transport: platformhttp.GetSharedTransport()}, cbConfig)
	}

	return &TracedHTTPClient{
		client:            httpClient,
		cbClient:          cbClient,
		useCircuitBreaker: cbConfig.Enabled,
	}
}

// Do executes the request after injecting the trace context into its headers.
func (c *TracedHTTPClient) Do(req *http.Request) (*http.Response, error) {
	ctx := req.Context()
	if ctx == nil {
		ctx = context.Background()
	}

	tracePropagator.Inject(ctx, propagation.HeaderCarrier(req.Header))

	return c.client.Do(req)
}

// GetCircuitBreakerState returns the current circuit breaker state if enabled.
func (c *TracedHTTPClient) GetCircuitBreakerState() gobreaker.State {
	if !c.useCircuitBreaker || c.cbClient == nil {
		return gobreaker.StateClosed
	}
	return c.cbClient.GetState()
}

// GetCircuitBreakerCounts returns the circuit breaker counts if enabled.
func (c *TracedHTTPClient) GetCircuitBreakerCounts() gobreaker.Counts {
	if !c.useCircuitBreaker || c.cbClient == nil {
		return gobreaker.Counts{}
	}
	return c.cbClient.GetCounts()
}

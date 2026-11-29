package proxy

import (
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	"golang.org/x/net/http2"

	"github.com/bhukkad/gateway-go/internal/circuitbreaker"
	"github.com/bhukkad/gateway-go/internal/discovery"
	"github.com/bhukkad/gateway-go/internal/middleware"
	"github.com/bhukkad/gateway-go/internal/ratelimit"
	"github.com/bhukkad/gateway-go/internal/retry"
	"github.com/bhukkad/gateway-go/internal/router"
)

// maxReplayBody bounds how much of an idempotent request body is buffered so
// it can be replayed across retry attempts.
const maxReplayBody = 16 << 20

// Config holds reverse proxy configuration
type Config struct {
	Timeouts              TimeoutConfig
	ServiceDiscovery      *discovery.ServiceDiscovery
	CircuitBreakerManager *circuitbreaker.CircuitBreakerManager
	CircuitBreakerConfig  circuitbreaker.CircuitBreakerConfig
	RateLimiter           *ratelimit.RateLimiter
	Retry                 retry.Policy
	GRPCEnabled           bool
}

// TimeoutConfig holds timeout configuration
type TimeoutConfig struct {
	RequestTimeout      time.Duration
	IdleTimeout         time.Duration
	DialTimeout         time.Duration
	TLSHandshakeTimeout time.Duration
}

// ReverseProxy handles proxying requests to backend services
type ReverseProxy struct {
	config                Config
	transport             *http.Transport
	client                *http.Client
	grpcTransport         *http2.Transport
	grpcClient            *http.Client
	serviceDiscovery      *discovery.ServiceDiscovery
	circuitBreakerManager *circuitbreaker.CircuitBreakerManager
	circuitBreakerConfig  circuitbreaker.CircuitBreakerConfig
	rateLimiter           *ratelimit.RateLimiter
	retry                 retry.Policy
}

// NewReverseProxy creates a new reverse proxy
func NewReverseProxy(config Config) *ReverseProxy {
	transport := &http.Transport{
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 10,
		IdleConnTimeout:     config.Timeouts.IdleTimeout,
		DialContext:         dialContext(config.Timeouts.DialTimeout),
		TLSHandshakeTimeout: config.Timeouts.TLSHandshakeTimeout,
	}

	client := &http.Client{
		Transport: transport,
		Timeout:   config.Timeouts.RequestTimeout,
	}

	// h2c (HTTP/2 over cleartext) transport for gRPC / gRPC-Web upstreams.
	grpcTransport := &http2.Transport{
		AllowHTTP: true,
		DialTLSContext: func(ctx context.Context, network, addr string, _ *tls.Config) (net.Conn, error) {
			var d net.Dialer
			return d.DialContext(ctx, network, addr)
		},
	}
	grpcClient := &http.Client{
		Transport: grpcTransport,
		Timeout:   config.Timeouts.RequestTimeout,
	}

	return &ReverseProxy{
		config:                config,
		transport:             transport,
		client:                client,
		grpcTransport:         grpcTransport,
		grpcClient:            grpcClient,
		serviceDiscovery:      config.ServiceDiscovery,
		circuitBreakerManager: config.CircuitBreakerManager,
		circuitBreakerConfig:  config.CircuitBreakerConfig,
		rateLimiter:           config.RateLimiter,
		retry:                 config.Retry,
	}
}

func dialContext(timeout time.Duration) func(ctx context.Context, network, addr string) (net.Conn, error) {
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		d := net.Dialer{Timeout: timeout}
		return d.DialContext(ctx, network, addr)
	}
}

// IsGRPC reports whether the Content-Type identifies a gRPC or gRPC-Web call.
func IsGRPC(contentType string) bool {
	if i := strings.IndexByte(contentType, ';'); i >= 0 {
		contentType = contentType[:i]
	}
	contentType = strings.ToLower(strings.TrimSpace(contentType))
	switch {
	case contentType == "application/grpc",
		contentType == "application/grpc-web",
		contentType == "application/grpc-web-text",
		strings.HasPrefix(contentType, "application/grpc+"),
		strings.HasPrefix(contentType, "application/grpc-web+"):
		return true
	default:
		return false
	}
}

// ProxyRequest proxies a request to a backend service, retrying idempotent
// methods on transient failures.
func (rp *ReverseProxy) ProxyRequest(ctx context.Context, req *http.Request, route *router.RouteConfig) (*http.Response, error) {
	// Get service URL from service discovery
	serviceURL, err := rp.getServiceURL(route.Service)
	if err != nil {
		return nil, err
	}

	targetURL, err := url.Parse(serviceURL)
	if err != nil {
		return nil, err
	}

	isGRPC := rp.config.GRPCEnabled && IsGRPC(req.Header.Get("Content-Type"))
	scheme := targetURL.Scheme
	if isGRPC {
		// gRPC requires HTTP/2; over cleartext that is h2c, still scheme http.
		scheme = "http"
	}

	// Inject trace context into request headers for distributed tracing
	otel.GetTextMapPropagator().Inject(ctx, propagation.HeaderCarrier(req.Header))

	// Strip hop-by-hop headers before forwarding upstream.
	middleware.SanitizeRequestHeaders(req.Header)

	// Modify request
	req.URL.Scheme = scheme
	req.URL.Host = targetURL.Host
	req.URL.Path = rp.rewritePath(req.URL.Path, route)
	req.Host = targetURL.Host

	// Add headers
	req.Header.Set("X-Forwarded-For", getClientIP(req))
	req.Header.Set("X-Forwarded-Proto", "http")
	req.Header.Set("X-Forwarded-Host", req.Host)

	// Apply request transformations
	if route.Transform != nil {
		rp.applyTransformations(req, route.Transform)
	}

	if err := prepareReplay(req); err != nil {
		return nil, err
	}

	maxRetries := 0
	if rp.retry.Enabled {
		maxRetries = rp.retry.MaxRetries
	}

	attempt := 0
	for {
		resp, callErr := rp.doRequest(req)
		status := 0
		if resp != nil {
			status = resp.StatusCode
		}

		if !retry.Eligible(req.Method, status, callErr, attempt, maxRetries) {
			if resp != nil {
				middleware.SanitizeResponseHeaders(resp.Header)
			}
			return resp, callErr
		}

		// Drain and close before retrying so the connection can be reused.
		if resp != nil {
			_, _ = io.Copy(io.Discard, resp.Body)
			_ = resp.Body.Close()
		}

		delay := retry.Backoff(rp.retry, attempt)
		select {
		case <-req.Context().Done():
			return nil, req.Context().Err()
		case <-time.After(delay):
		}

		if req.GetBody != nil {
			body, berr := req.GetBody()
			if berr != nil {
				return nil, berr
			}
			req.Body = body
		}
		attempt++
	}
}

// doRequest executes req using the HTTP/1.1 client or the h2c client for gRPC.
func (rp *ReverseProxy) doRequest(req *http.Request) (*http.Response, error) {
	client := rp.client
	if rp.grpcClient != nil && rp.config.GRPCEnabled && IsGRPC(req.Header.Get("Content-Type")) {
		client = rp.grpcClient
	}
	return client.Do(req)
}

// prepareReplay buffers the body of idempotent methods so it can be replayed
// across retry attempts. It is a no-op for methods without a body or when the
// body is already replayable.
func prepareReplay(req *http.Request) error {
	switch req.Method {
	case http.MethodPut, http.MethodDelete:
	default:
		return nil
	}
	if req.Body == nil || req.Body == http.NoBody || req.GetBody != nil {
		return nil
	}
	data, err := io.ReadAll(io.LimitReader(req.Body, maxReplayBody+1))
	_ = req.Body.Close()
	if err != nil {
		return err
	}
	if int64(len(data)) > maxReplayBody {
		return errors.New("request body exceeds replay limit")
	}
	req.Body = io.NopCloser(bytes.NewReader(data))
	req.GetBody = func() (io.ReadCloser, error) {
		return io.NopCloser(bytes.NewReader(data)), nil
	}
	req.ContentLength = int64(len(data))
	return nil
}

// getServiceURL gets the service URL from service discovery, preferring
// healthy nodes.
func (rp *ReverseProxy) getServiceURL(serviceName string) (string, error) {
	if rp.serviceDiscovery != nil {
		if healthy := rp.serviceDiscovery.GetHealthyServices(serviceName); len(healthy) > 0 {
			svc := healthy[0]
			return "http://" + net.JoinHostPort(svc.Address, strconv.Itoa(svc.Port)), nil
		}
		if svc, err := rp.serviceDiscovery.GetService(serviceName, "default"); err == nil && svc != nil {
			return "http://" + net.JoinHostPort(svc.Address, strconv.Itoa(svc.Port)), nil
		}
	}
	return "http://" + net.JoinHostPort(serviceName, "8080"), nil
}

// rewritePath rewrites the request path based on route configuration
func (rp *ReverseProxy) rewritePath(path string, route *router.RouteConfig) string {
	if route.Transform == nil || route.Transform.PathRewrite == "" {
		return path
	}

	// Simple path rewriting - replace prefix
	if strings.HasPrefix(path, route.Path) {
		return route.Transform.PathRewrite + strings.TrimPrefix(path, route.Path)
	}

	return path
}

// applyTransformations applies request/response transformations
func (rp *ReverseProxy) applyTransformations(req *http.Request, transform *router.TransformConfig) {
	// Apply request header transformations
	for k, v := range transform.RequestHeaders {
		req.Header.Set(k, v)
	}
}

// getClientIP extracts client IP from request
func getClientIP(req *http.Request) string {
	// Check X-Forwarded-For header
	if xff := req.Header.Get("X-Forwarded-For"); xff != "" {
		ips := strings.Split(xff, ",")
		return strings.TrimSpace(ips[0])
	}

	// Check X-Real-IP header
	if xri := req.Header.Get("X-Real-IP"); xri != "" {
		return xri
	}

	// Fallback to remote address
	ip := req.RemoteAddr
	if idx := strings.LastIndex(req.RemoteAddr, ":"); idx != -1 {
		ip = req.RemoteAddr[:idx]
	}
	return ip
}
package routes

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/bhukkad/gateway/internal/sse"
	"github.com/gofiber/fiber/v2"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/sony/gobreaker"
	"github.com/valyala/fasthttp"
)

var (
	// Route metrics
	routeRequests = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "gateway_route_requests_total",
		Help: "Total requests per route",
	}, []string{"service", "method", "path", "status"})

	routeLatency = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "gateway_route_latency_seconds",
		Help:    "Route latency in seconds",
		Buckets: []float64{.001, .005, .01, .05, .1, .5, 1, 5, 10},
	}, []string{"service", "method", "path"})

	routeRetries = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "gateway_route_retries_total",
		Help: "Total retries per route",
	}, []string{"service", "method", "path"})

	routeErrors = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "gateway_route_errors_total",
		Help: "Total errors per route",
	}, []string{"service", "method", "path", "error_type"})
)

// responseRecorder implements http.ResponseWriter for recording response
type responseRecorder struct {
	http.ResponseWriter
	statusCode int
}

func (r *responseRecorder) WriteHeader(statusCode int) {
	r.statusCode = statusCode
	r.ResponseWriter.WriteHeader(statusCode)
}

func (r *responseRecorder) Write(data []byte) (int, error) {
	return r.ResponseWriter.Write(data)
}

// fasthttpResponseRecorder wraps fasthttp.Response to implement http.ResponseWriter
type fasthttpResponseRecorder struct {
	*fasthttp.Response
	statusCode int
	header     http.Header
}

func (r *fasthttpResponseRecorder) WriteHeader(statusCode int) {
	r.statusCode = statusCode
	r.Response.SetStatusCode(statusCode)
	// Flush headers collected via Header() (ReverseProxy sets upstream
	// headers such as Content-Type on the returned map, not on the
	// underlying fasthttp response).
	if r.header == nil {
		r.header = make(http.Header)
	}
	for k, values := range r.header {
		for _, v := range values {
			r.Response.Header.Set(k, v)
		}
	}
}

func (r *fasthttpResponseRecorder) Write(data []byte) (int, error) {
	// Append, never replace: ReverseProxy streams the upstream body in
	// multiple chunks, and SetBody would keep only the last chunk
	// (corrupting larger JSON responses).
	r.Response.AppendBody(data)
	return len(data), nil
}

func (r *fasthttpResponseRecorder) Header() http.Header {
	if r.header == nil {
		r.header = make(http.Header)
	}
	return r.header
}

// RouteConfig holds configuration for a single route
type RouteConfig struct {
	// Service identification
	Service    string   `json:"service"`     // e.g., "identity-service"
	PathPrefix string   `json:"path_prefix"` // e.g., "/api/v1/auth"
	Upstreams  []string `json:"upstreams"`   // Upstream URLs

	// Path rewriting
	StripPrefix  bool   `json:"strip_prefix"`  // Strip path prefix before forwarding
	RewritePath  string `json:"rewrite_path"`  // Rewrite path template
	RegexRewrite string `json:"regex_rewrite"` // Regex rewrite pattern

	// Timeout and retry
	Timeout       time.Duration `json:"timeout"`        // Request timeout
	IdleTimeout   time.Duration `json:"idle_timeout"`   // Idle connection timeout
	MaxRetries    int           `json:"max_retries"`    // Max retry attempts
	RetryDelay    time.Duration `json:"retry_delay"`    // Base retry delay
	RetryBackoff  float64       `json:"retry_backoff"`  // Exponential backoff multiplier
	RetryStatuses []int         `json:"retry_statuses"` // HTTP statuses to retry
	RetryMethods  []string      `json:"retry_methods"`  // HTTP methods to retry

	// Circuit breaker
	CircuitBreakerEnabled bool          `json:"circuit_breaker_enabled"`
	CBMaxRequests         uint32        `json:"cb_max_requests"`
	CBInterval            time.Duration `json:"cb_interval"`
	CBTimeout             time.Duration `json:"cb_timeout"`
	CBFailureRatio        float64       `json:"cb_failure_ratio"`
	CBMinRequests         uint32        `json:"cb_min_requests"`

	// Rate limiting (per route)
	RateLimitEnabled bool          `json:"rate_limit_enabled"`
	RLRequests       int           `json:"rl_requests"`
	RLWindow         time.Duration `json:"rl_window"`

	// Load balancing
	LBStrategy string `json:"lb_strategy"` // "round_robin", "least_conn", "random"

	// Headers
	AddRequestHeaders     map[string]string `json:"add_request_headers"`
	AddResponseHeaders    map[string]string `json:"add_response_headers"`
	RemoveRequestHeaders  []string          `json:"remove_request_headers"`
	RemoveResponseHeaders []string          `json:"remove_response_headers"`

	// WebSocket/SSE support
	WebSocketEnabled bool `json:"websocket_enabled"`
	SSEEnabled       bool `json:"sse_enabled"`

	// Buffer sizes
	ReadBufferSize  int `json:"read_buffer_size"`
	WriteBufferSize int `json:"write_buffer_size"`

	// TLS/mTLS
	TLSEnabled      bool   `json:"tls_enabled"`
	TLSInsecureSkip bool   `json:"tls_insecure_skip"`
	ClientCertFile  string `json:"client_cert_file"`
	ClientKeyFile   string `json:"client_key_file"`
	CACertFile      string `json:"ca_cert_file"`

	// Feature flags
	RequiredFeatureFlags []string `json:"required_feature_flags"`

	// Metadata
	Tags        []string `json:"tags"`
	Description string   `json:"description"`
}

// upstreamURL returns the upstream URL for a service, allowing operators to
// override it via environment (e.g. local E2E: IDENTITY_SERVICE_URL=http://127.0.0.1:8107).
// Defaults keep the Kubernetes DNS names used in production.
func upstreamURL(envKey, def string) string {
	if v := strings.TrimSpace(os.Getenv(envKey)); v != "" {
		return v
	}
	return def
}

func serviceUpstreams(envKey, def string) []string {
	return []string{upstreamURL(envKey, def)}
}

// DefaultRouteConfigs returns default route configurations for all downstream services
func DefaultRouteConfigs() []RouteConfig {
	return []RouteConfig{
		// Identity Service
		{
			Service:               "identity-service",
			PathPrefix:            "/api/v1/auth",
			Upstreams:             serviceUpstreams("IDENTITY_SERVICE_URL", "http://identity-service:8080"),
			StripPrefix:           false,
			Timeout:               30 * time.Second,
			IdleTimeout:           90 * time.Second,
			MaxRetries:            3,
			RetryDelay:            100 * time.Millisecond,
			RetryBackoff:          2.0,
			RetryStatuses:         []int{500, 502, 503, 504},
			RetryMethods:          []string{"GET", "HEAD", "OPTIONS", "POST"},
			CircuitBreakerEnabled: true,
			CBMaxRequests:         3,
			CBInterval:            10 * time.Second,
			CBTimeout:             30 * time.Second,
			CBFailureRatio:        0.5,
			CBMinRequests:         10,
			RateLimitEnabled:      true,
			RLRequests:            1000,
			RLWindow:              time.Minute,
			LBStrategy:            "round_robin",
			AddRequestHeaders: map[string]string{
				"X-Service-Name": "identity-service",
				"X-Gateway":      "bhukkad-gateway",
			},
			AddResponseHeaders: map[string]string{
				"X-Upstream": "identity-service",
			},
			Tags:        []string{"auth", "identity"},
			Description: "Authentication and identity management",
		},
		{
			Service:               "identity-service",
			PathPrefix:            "/api/v1/users",
			Upstreams:             serviceUpstreams("IDENTITY_SERVICE_URL", "http://identity-service:8080"),
			StripPrefix:           false,
			Timeout:               30 * time.Second,
			MaxRetries:            3,
			RetryDelay:            100 * time.Millisecond,
			RetryBackoff:          2.0,
			RetryStatuses:         []int{500, 502, 503, 504},
			RetryMethods:          []string{"GET", "HEAD", "OPTIONS"},
			CircuitBreakerEnabled: true,
			RateLimitEnabled:      true,
			RLRequests:            500,
			RLWindow:              time.Minute,
			LBStrategy:            "round_robin",
			AddRequestHeaders: map[string]string{
				"X-Service-Name": "identity-service",
			},
			Tags:        []string{"users", "identity"},
			Description: "User management",
		},
		{
			Service:               "identity-service",
			PathPrefix:            "/.well-known/jwks.json",
			Upstreams:             serviceUpstreams("IDENTITY_SERVICE_URL", "http://identity-service:8080"),
			StripPrefix:           false,
			Timeout:               10 * time.Second,
			MaxRetries:            3,
			RetryStatuses:         []int{500, 502, 503, 504},
			RetryMethods:          []string{"GET", "HEAD"},
			CircuitBreakerEnabled: true,
			RateLimitEnabled:      true,
			RLRequests:            2000,
			RLWindow:              time.Minute,
			AddResponseHeaders: map[string]string{
				"Cache-Control": "public, max-age=3600",
				"X-Upstream":    "identity-service",
			},
		Tags:        []string{"jwks", "keys"},
		Description: "JWKS endpoint for JWT verification",
	},
	{
		Service:               "identity-service",
		PathPrefix:            "/api/v1/customers",
		Upstreams:             serviceUpstreams("IDENTITY_SERVICE_URL", "http://identity-service:8080"),
			StripPrefix:           false,
			Timeout:               30 * time.Second,
			MaxRetries:            3,
			RetryDelay:            100 * time.Millisecond,
			RetryBackoff:          2.0,
			RetryStatuses:         []int{500, 502, 503, 504},
			RetryMethods:          []string{"GET", "HEAD", "OPTIONS", "POST", "PUT", "PATCH", "DELETE"},
			CircuitBreakerEnabled: true,
			RateLimitEnabled:      true,
			RLRequests:            1000,
			RLWindow:              time.Minute,
			LBStrategy:            "round_robin",
			AddRequestHeaders: map[string]string{
				"X-Service-Name": "identity-service",
			},
			Tags:        []string{"customers", "identity"},
			Description: "Customer profile, addresses, favorites (identity service)",
		},

		// Customer wallet alias: /api/v1/customers/wallet/* → commerce /api/v1/wallets/*
		{
			Service:       "commerce-service",
			PathPrefix:    "/api/v1/customers/wallet",
			Upstreams:     serviceUpstreams("COMMERCE_SERVICE_URL", "http://commerce-service:8103"),
			RegexRewrite:  `^/api/v1/customers/wallet(/.*)?$`,
			RewritePath:   "/api/v1/wallets$1",
			Timeout:       30 * time.Second,
			MaxRetries:    3,
			RetryDelay:    100 * time.Millisecond,
			RetryBackoff:  2.0,
			RetryStatuses: []int{500, 502, 503, 504},
			RetryMethods:  []string{"GET", "HEAD", "OPTIONS", "POST", "PUT", "DELETE"},
			LBStrategy:    "round_robin",
			Description:   "Customer wallet alias to commerce wallet service",
		},
		// Customer loyalty points alias → engagement
		{
			Service:               "engagement-service",
			PathPrefix:            "/api/v1/customers/loyalty-points",
			Upstreams:             serviceUpstreams("ENGAGEMENT_SERVICE_URL", "http://engagement-service:8104"),
			StripPrefix:           false,
			Timeout:               30 * time.Second,
			MaxRetries:            3,
			RetryStatuses:         []int{500, 502, 503, 504},
			RetryMethods:          []string{"GET", "HEAD", "OPTIONS"},
			CircuitBreakerEnabled: true,
			RateLimitEnabled:      true,
			RLRequests:            2000,
			RLWindow:              time.Minute,
			LBStrategy:            "round_robin",
			AddRequestHeaders: map[string]string{
				"X-Service-Name": "engagement-service",
			},
			Tags:        []string{"loyalty"},
			Description: "Customer loyalty points (engagement service)",
		},
		// Customer support tickets alias → engagement
		{
			Service:       "engagement-service",
			PathPrefix:    "/api/v1/customers/support/tickets",
			Upstreams:     serviceUpstreams("ENGAGEMENT_SERVICE_URL", "http://engagement-service:8104"),
			RegexRewrite:  `^/api/v1/customers/support/tickets(/.*)?$`,
			RewritePath:   "/api/v1/support/tickets$1",
			Timeout:       30 * time.Second,
			MaxRetries:    3,
			RetryDelay:    100 * time.Millisecond,
			RetryBackoff:  2.0,
			RetryStatuses: []int{500, 502, 503, 504},
			RetryMethods:  []string{"GET", "HEAD", "OPTIONS", "POST", "PUT", "DELETE"},
			LBStrategy:    "round_robin",
			Description:   "Customer support tickets alias to engagement service",
		},
		// Membership plans alias: /api/v1/membership-plans → identity /api/v1/home/membership-plans
		{
			Service:       "identity-service",
			PathPrefix:    "/api/v1/membership-plans",
			Upstreams:     serviceUpstreams("IDENTITY_SERVICE_URL", "http://identity-service:8107"),
			RegexRewrite:  `^/api/v1/membership-plans(/.*)?$`,
			RewritePath:   "/api/v1/home/membership-plans$1",
			Timeout:       30 * time.Second,
			MaxRetries:    3,
			RetryDelay:    100 * time.Millisecond,
			RetryBackoff:  2.0,
			RetryStatuses: []int{500, 502, 503, 504},
			RetryMethods:  []string{"GET", "HEAD", "OPTIONS"},
			LBStrategy:    "round_robin",
			Description:   "Membership plans alias to identity home endpoint",
		},
		// Membership status alias: /api/v1/membership/status → identity /api/v1/customers/me/account/membership/status
		{
			Service:       "identity-service",
			PathPrefix:    "/api/v1/membership/status",
			Upstreams:     serviceUpstreams("IDENTITY_SERVICE_URL", "http://identity-service:8107"),
			RegexRewrite:  `^/api/v1/membership/status(/.*)?$`,
			RewritePath:   "/api/v1/customers/me/account/membership/status$1",
			Timeout:       30 * time.Second,
			MaxRetries:    3,
			RetryDelay:    100 * time.Millisecond,
			RetryBackoff:  2.0,
			RetryStatuses: []int{500, 502, 503, 504},
			RetryMethods:  []string{"GET", "HEAD", "OPTIONS"},
			LBStrategy:    "round_robin",
			Description:   "Membership status alias to identity account endpoint",
		},
		// Membership subscribe alias: /api/v1/membership/subscribe → identity /api/v1/customers/me/account/membership/subscribe
		{
			Service:       "identity-service",
			PathPrefix:    "/api/v1/membership/subscribe",
			Upstreams:     serviceUpstreams("IDENTITY_SERVICE_URL", "http://identity-service:8107"),
			RegexRewrite:  `^/api/v1/membership/subscribe(/.*)?$`,
			RewritePath:   "/api/v1/customers/me/account/membership/subscribe$1",
			Timeout:       30 * time.Second,
			MaxRetries:    3,
			RetryDelay:    100 * time.Millisecond,
			RetryBackoff:  2.0,
			RetryStatuses: []int{500, 502, 503, 504},
			RetryMethods:  []string{"POST"},
			LBStrategy:    "round_robin",
			Description:   "Membership subscribe alias to identity account endpoint",
		},
		// Customer membership plans alias: /api/v1/customers/membership/plans → identity /api/v1/home/membership-plans
		{
			Service:       "identity-service",
			PathPrefix:    "/api/v1/customers/membership/plans",
			Upstreams:     serviceUpstreams("IDENTITY_SERVICE_URL", "http://identity-service:8107"),
			RegexRewrite:  `^/api/v1/customers/membership/plans(/.*)?$`,
			RewritePath:   "/api/v1/home/membership-plans$1",
			Timeout:       30 * time.Second,
			MaxRetries:    3,
			RetryDelay:    100 * time.Millisecond,
			RetryBackoff:  2.0,
			RetryStatuses: []int{500, 502, 503, 504},
			RetryMethods:  []string{"GET", "HEAD", "OPTIONS"},
			LBStrategy:    "round_robin",
			Description:   "Customer membership plans alias to identity home endpoint",
		},

		// Service-prefixed aliases (rewrite to canonical upstream paths)
		{
			Service:       "identity-service",
			PathPrefix:    "/api/v1/identity/register",
			Upstreams:     serviceUpstreams("IDENTITY_SERVICE_URL", "http://identity-service:8080"),
			RegexRewrite:  `^/api/v1/identity/register$`,
			RewritePath:   "/api/v1/auth/register",
			Timeout:       30 * time.Second,
			MaxRetries:    3,
			RetryDelay:    100 * time.Millisecond,
			RetryBackoff:  2.0,
			RetryStatuses: []int{500, 502, 503, 504},
			RetryMethods:  []string{"POST"},
			LBStrategy:    "round_robin",
			Description:   "Identity register alias",
		},
		{
			Service:       "identity-service",
			PathPrefix:    "/api/v1/identity/login",
			Upstreams:     serviceUpstreams("IDENTITY_SERVICE_URL", "http://identity-service:8080"),
			RegexRewrite:  `^/api/v1/identity/login$`,
			RewritePath:   "/api/v1/auth/login",
			Timeout:       30 * time.Second,
			MaxRetries:    3,
			RetryDelay:    100 * time.Millisecond,
			RetryBackoff:  2.0,
			RetryStatuses: []int{500, 502, 503, 504},
			RetryMethods:  []string{"POST"},
			LBStrategy:    "round_robin",
			Description:   "Identity login alias",
		},
		{
			Service:       "identity-service",
			PathPrefix:    "/api/v1/identity/mfa/enable",
			Upstreams:     serviceUpstreams("IDENTITY_SERVICE_URL", "http://identity-service:8080"),
			RegexRewrite:  `^/api/v1/identity/mfa/enable$`,
			RewritePath:   "/api/v1/auth/mfa/enable",
			Timeout:       30 * time.Second,
			MaxRetries:    3,
			RetryDelay:    100 * time.Millisecond,
			RetryBackoff:  2.0,
			RetryStatuses: []int{500, 502, 503, 504},
			RetryMethods:  []string{"POST"},
			LBStrategy:    "round_robin",
			Description:   "Identity MFA enable alias",
		},
		{
			Service:       "identity-service",
			PathPrefix:    "/api/v1/identity/mfa/verify",
			Upstreams:     serviceUpstreams("IDENTITY_SERVICE_URL", "http://identity-service:8080"),
			RegexRewrite:  `^/api/v1/identity/mfa/verify$`,
			RewritePath:   "/api/v1/auth/mfa/verify",
			Timeout:       30 * time.Second,
			MaxRetries:    3,
			RetryDelay:    100 * time.Millisecond,
			RetryBackoff:  2.0,
			RetryStatuses: []int{500, 502, 503, 504},
			RetryMethods:  []string{"POST"},
			LBStrategy:    "round_robin",
			Description:   "Identity MFA verify alias",
		},
		{
			Service:       "identity-service",
			PathPrefix:    "/api/v1/identity/mfa/disable",
			Upstreams:     serviceUpstreams("IDENTITY_SERVICE_URL", "http://identity-service:8080"),
			RegexRewrite:  `^/api/v1/identity/mfa/disable$`,
			RewritePath:   "/api/v1/auth/mfa/disable",
			Timeout:       30 * time.Second,
			MaxRetries:    3,
			RetryDelay:    100 * time.Millisecond,
			RetryBackoff:  2.0,
			RetryStatuses: []int{500, 502, 503, 504},
			RetryMethods:  []string{"POST"},
			LBStrategy:    "round_robin",
			Description:   "Identity MFA disable alias",
		},
		{
			Service:       "identity-service",
			PathPrefix:    "/api/v1/identity",
			Upstreams:     serviceUpstreams("IDENTITY_SERVICE_URL", "http://identity-service:8080"),
			RegexRewrite:  `^/api/v1/identity(/.*)$`,
			RewritePath:   "/api/v1$1",
			Timeout:       30 * time.Second,
			MaxRetries:    3,
			RetryDelay:    100 * time.Millisecond,
			RetryBackoff:  2.0,
			RetryStatuses: []int{500, 502, 503, 504},
			RetryMethods:  []string{"GET", "HEAD", "OPTIONS", "POST", "PUT", "DELETE"},
			LBStrategy:    "round_robin",
			Description:   "Identity service-prefixed alias",
		},
		{
			Service:       "catalog-service",
			PathPrefix:    "/api/v1/catalog/menu-items",
			Upstreams:     serviceUpstreams("CATALOG_SERVICE_URL", "http://catalog-service:8080"),
			RegexRewrite:  `^/api/v1/catalog/menu-items(/.*)?$`,
			RewritePath:   "/api/v1/menu/items$1",
			Timeout:       30 * time.Second,
			MaxRetries:    3,
			RetryDelay:    100 * time.Millisecond,
			RetryBackoff:  2.0,
			RetryStatuses: []int{500, 502, 503, 504},
			RetryMethods:  []string{"GET", "HEAD", "OPTIONS"},
			LBStrategy:    "round_robin",
			Description:   "Catalog menu-items alias",
		},
		{
			Service:               "catalog-service",
			PathPrefix:            "/api/v1/menu",
			Upstreams:             serviceUpstreams("CATALOG_SERVICE_URL", "http://catalog-service:8080"),
			StripPrefix:           false,
			Timeout:               30 * time.Second,
			MaxRetries:            3,
			RetryStatuses:         []int{500, 502, 503, 504},
			RetryMethods:          []string{"GET", "HEAD", "OPTIONS"},
			CircuitBreakerEnabled: true,
			RateLimitEnabled:      true,
			RLRequests:            2000,
			RLWindow:              time.Minute,
			LBStrategy:            "round_robin",
			AddRequestHeaders: map[string]string{
				"X-Service-Name": "catalog-service",
			},
			Tags:        []string{"menu"},
			Description: "Catalog menu proxy",
		},

		{
			Service:       "commerce-service",
			PathPrefix:    "/api/v1/commerce",
			Upstreams:     serviceUpstreams("COMMERCE_SERVICE_URL", "http://commerce-service:8103"),
			RegexRewrite:  `^/api/v1/commerce(/.*)$`,
			RewritePath:   "/api/v1$1",
			Timeout:       60 * time.Second,
			MaxRetries:    3,
			RetryDelay:    200 * time.Millisecond,
			RetryBackoff:  2.0,
			RetryStatuses: []int{500, 502, 503, 504},
			RetryMethods:  []string{"GET", "HEAD", "OPTIONS", "POST", "PUT", "PATCH", "DELETE"},
			LBStrategy:    "round_robin",
			Description:   "Commerce service-prefixed alias",
		},

		// Catalog Service
		{
			Service:               "catalog-service",
			PathPrefix:            "/api/v1/catalog",
			Upstreams:             serviceUpstreams("CATALOG_SERVICE_URL", "http://catalog-service:8080"),
			StripPrefix:           false,
			Timeout:               30 * time.Second,
			MaxRetries:            3,
			RetryDelay:            100 * time.Millisecond,
			RetryBackoff:          2.0,
			RetryStatuses:         []int{500, 502, 503, 504},
			RetryMethods:          []string{"GET", "HEAD", "OPTIONS"},
			CircuitBreakerEnabled: true,
			RateLimitEnabled:      true,
			RLRequests:            2000,
			RLWindow:              time.Minute,
			LBStrategy:            "round_robin",
			AddRequestHeaders: map[string]string{
				"X-Service-Name": "catalog-service",
			},
			AddResponseHeaders: map[string]string{
				"X-Upstream": "catalog-service",
			},
			Tags:        []string{"catalog", "menu", "restaurant"},
			Description: "Catalog and menu management",
		},
		{
			Service:               "catalog-service",
			PathPrefix:            "/api/v1/restaurants",
			Upstreams:             serviceUpstreams("CATALOG_SERVICE_URL", "http://catalog-service:8080"),
			StripPrefix:           false,
			Timeout:               30 * time.Second,
			MaxRetries:            3,
			RetryStatuses:         []int{500, 502, 503, 504},
			RetryMethods:          []string{"GET", "HEAD", "OPTIONS"},
			CircuitBreakerEnabled: true,
			RateLimitEnabled:      true,
			RLRequests:            2000,
			RLWindow:              time.Minute,
			LBStrategy:            "round_robin",
			AddRequestHeaders: map[string]string{
				"X-Service-Name": "catalog-service",
			},
			Tags:        []string{"restaurants", "public"},
			Description: "Public restaurant browsing",
		},

		{
			Service:               "catalog-service",
			PathPrefix:            "/api/v1/cuisines",
			Upstreams:             serviceUpstreams("CATALOG_SERVICE_URL", "http://catalog-service:8080"),
			StripPrefix:           false,
			Timeout:               30 * time.Second,
			MaxRetries:            3,
			RetryStatuses:         []int{500, 502, 503, 504},
			RetryMethods:          []string{"GET", "HEAD", "OPTIONS"},
			CircuitBreakerEnabled: true,
			RateLimitEnabled:      true,
			RLRequests:            2000,
			RLWindow:              time.Minute,
			LBStrategy:            "round_robin",
			AddRequestHeaders: map[string]string{
				"X-Service-Name": "catalog-service",
			},
			Tags:        []string{"cuisines", "public"},
			Description: "Public cuisine browsing (catalog service)",
		},

		{
			Service:               "catalog-service",
			PathPrefix:            "/api/v1/search",
			Upstreams:             serviceUpstreams("CATALOG_SERVICE_URL", "http://catalog-service:8080"),
			StripPrefix:           false,
			Timeout:               30 * time.Second,
			MaxRetries:            3,
			RetryStatuses:         []int{500, 502, 503, 504},
			RetryMethods:          []string{"GET", "HEAD", "OPTIONS"},
			CircuitBreakerEnabled: true,
			RateLimitEnabled:      true,
			RLRequests:            2000,
			RLWindow:              time.Minute,
			LBStrategy:            "round_robin",
			AddRequestHeaders: map[string]string{
				"X-Service-Name": "catalog-service",
			},
			Tags:        []string{"search"},
			Description: "Unified search proxy",
		},

		{
			Service:               "catalog-service",
			PathPrefix:            "/api/v1/reviews",
			Upstreams:             serviceUpstreams("CATALOG_SERVICE_URL", "http://catalog-service:8080"),
			StripPrefix:           false,
			Timeout:               30 * time.Second,
			MaxRetries:            3,
			RetryStatuses:         []int{500, 502, 503, 504},
			RetryMethods:          []string{"GET", "HEAD", "OPTIONS"},
			CircuitBreakerEnabled: true,
			RateLimitEnabled:      true,
			RLRequests:            2000,
			RLWindow:              time.Minute,
			LBStrategy:            "round_robin",
			AddRequestHeaders: map[string]string{
				"X-Service-Name": "catalog-service",
			},
			Tags:        []string{"reviews"},
			Description: "Reviews proxy",
		},

		{
			Service:               "catalog-service",
			PathPrefix:            "/api/v1/home",
			Upstreams:             serviceUpstreams("CATALOG_SERVICE_URL", "http://catalog-service:8080"),
			StripPrefix:           false,
			Timeout:               30 * time.Second,
			MaxRetries:            3,
			RetryStatuses:         []int{500, 502, 503, 504},
			RetryMethods:          []string{"GET", "HEAD", "OPTIONS"},
			CircuitBreakerEnabled: true,
			RateLimitEnabled:      true,
			RLRequests:            2000,
			RLWindow:              time.Minute,
			LBStrategy:            "round_robin",
			AddRequestHeaders: map[string]string{
				"X-Service-Name": "catalog-service",
			},
			Tags:        []string{"home"},
			Description: "Home feed proxy",
		},

		{
			Service:               "commerce-service",
			PathPrefix:            "/api/v1/cart",
			Upstreams:             serviceUpstreams("COMMERCE_SERVICE_URL", "http://commerce-service:8103"),
			StripPrefix:           false,
			Timeout:               30 * time.Second,
			MaxRetries:            3,
			RetryStatuses:         []int{500, 502, 503, 504},
			RetryMethods:          []string{"GET", "HEAD", "OPTIONS"},
			CircuitBreakerEnabled: true,
			RateLimitEnabled:      true,
			RLRequests:            2000,
			RLWindow:              time.Minute,
			LBStrategy:            "round_robin",
			AddRequestHeaders: map[string]string{
				"X-Service-Name": "commerce-service",
			},
			Tags:        []string{"cart"},
			Description: "Cart proxy",
		},

		{
			Service:               "commerce-service",
			PathPrefix:            "/api/v1/coupons",
			Upstreams:             serviceUpstreams("COMMERCE_SERVICE_URL", "http://commerce-service:8103"),
			StripPrefix:           false,
			Timeout:               30 * time.Second,
			MaxRetries:            3,
			RetryStatuses:         []int{500, 502, 503, 504},
			RetryMethods:          []string{"GET", "HEAD", "OPTIONS"},
			CircuitBreakerEnabled: true,
			RateLimitEnabled:      true,
			RLRequests:            2000,
			RLWindow:              time.Minute,
			LBStrategy:            "round_robin",
			AddRequestHeaders: map[string]string{
				"X-Service-Name": "commerce-service",
			},
			Tags:        []string{"coupons"},
			Description: "Coupons proxy",
		},

		{
			Service:               "commerce-service",
			PathPrefix:            "/api/v1/wallets",
			Upstreams:             serviceUpstreams("COMMERCE_SERVICE_URL", "http://commerce-service:8103"),
			StripPrefix:           false,
			Timeout:               30 * time.Second,
			MaxRetries:            3,
			RetryStatuses:         []int{500, 502, 503, 504},
			RetryMethods:          []string{"GET", "HEAD", "OPTIONS"},
			CircuitBreakerEnabled: true,
			RateLimitEnabled:      true,
			RLRequests:            2000,
			RLWindow:              time.Minute,
			LBStrategy:            "round_robin",
			AddRequestHeaders: map[string]string{
				"X-Service-Name": "commerce-service",
			},
			Tags:        []string{"wallets"},
			Description: "Wallet proxy",
		},

		{
			Service:               "commerce-service",
			PathPrefix:            "/api/v1/gift-cards",
			Upstreams:             serviceUpstreams("COMMERCE_SERVICE_URL", "http://commerce-service:8103"),
			StripPrefix:           false,
			Timeout:               30 * time.Second,
			MaxRetries:            3,
			RetryStatuses:         []int{500, 502, 503, 504},
			RetryMethods:          []string{"GET", "HEAD", "OPTIONS"},
			CircuitBreakerEnabled: true,
			RateLimitEnabled:      true,
			RLRequests:            2000,
			RLWindow:              time.Minute,
			LBStrategy:            "round_robin",
			AddRequestHeaders: map[string]string{
				"X-Service-Name": "commerce-service",
			},
			Tags:        []string{"gift-cards"},
			Description: "Gift cards proxy",
		},

		{
			Service:               "identity-service",
			PathPrefix:            "/api/v1/membership",
			Upstreams:             serviceUpstreams("IDENTITY_SERVICE_URL", "http://identity-service:8107"),
			StripPrefix:           false,
			Timeout:               30 * time.Second,
			MaxRetries:            3,
			RetryStatuses:         []int{500, 502, 503, 504},
			RetryMethods:          []string{"GET", "HEAD", "OPTIONS"},
			CircuitBreakerEnabled: true,
			RateLimitEnabled:      true,
			RLRequests:            2000,
			RLWindow:              time.Minute,
			LBStrategy:            "round_robin",
			AddRequestHeaders: map[string]string{
				"X-Service-Name": "identity-service",
			},
			Tags:        []string{"membership"},
			Description: "Membership proxy",
		},

		{
			Service:               "engagement-service",
			PathPrefix:            "/api/v1/referrals",
			Upstreams:             serviceUpstreams("ENGAGEMENT_SERVICE_URL", "http://engagement-service:8104"),
			StripPrefix:           false,
			Timeout:               30 * time.Second,
			MaxRetries:            3,
			RetryStatuses:         []int{500, 502, 503, 504},
			RetryMethods:          []string{"GET", "HEAD", "OPTIONS"},
			CircuitBreakerEnabled: true,
			RateLimitEnabled:      true,
			RLRequests:            2000,
			RLWindow:              time.Minute,
			LBStrategy:            "round_robin",
			AddRequestHeaders: map[string]string{
				"X-Service-Name": "engagement-service",
			},
			Tags:        []string{"referrals"},
			Description: "Referrals proxy",
		},

		{
			Service:               "commerce-service",
			PathPrefix:            "/api/v1/delivery",
			Upstreams:             serviceUpstreams("COMMERCE_SERVICE_URL", "http://commerce-service:8103"),
			StripPrefix:           false,
			Timeout:               30 * time.Second,
			MaxRetries:            3,
			RetryStatuses:         []int{500, 502, 503, 504},
			RetryMethods:          []string{"GET", "HEAD", "OPTIONS"},
			CircuitBreakerEnabled: true,
			RateLimitEnabled:      true,
			RLRequests:            2000,
			RLWindow:              time.Minute,
			LBStrategy:            "round_robin",
			AddRequestHeaders: map[string]string{
				"X-Service-Name": "commerce-service",
			},
			Tags:        []string{"delivery"},
			Description: "Delivery rider self-service proxy",
		},

		{
			Service:               "commerce-service",
			PathPrefix:            "/api/v1/subscriptions",
			Upstreams:             serviceUpstreams("COMMERCE_SERVICE_URL", "http://commerce-service:8103"),
			StripPrefix:           false,
			Timeout:               30 * time.Second,
			MaxRetries:            3,
			RetryStatuses:         []int{500, 502, 503, 504},
			RetryMethods:          []string{"GET", "HEAD", "OPTIONS"},
			CircuitBreakerEnabled: true,
			RateLimitEnabled:      true,
			RLRequests:            2000,
			RLWindow:              time.Minute,
			LBStrategy:            "round_robin",
			AddRequestHeaders: map[string]string{
				"X-Service-Name": "commerce-service",
			},
			Tags:        []string{"subscriptions"},
			Description: "Subscriptions proxy",
		},

		{
			Service:               "commerce-service",
			PathPrefix:            "/api/v1/serviceability",
			Upstreams:             serviceUpstreams("COMMERCE_SERVICE_URL", "http://commerce-service:8103"),
			StripPrefix:           false,
			Timeout:               30 * time.Second,
			MaxRetries:            3,
			RetryStatuses:         []int{500, 502, 503, 504},
			RetryMethods:          []string{"GET", "HEAD", "OPTIONS"},
			CircuitBreakerEnabled: true,
			RateLimitEnabled:      true,
			RLRequests:            2000,
			RLWindow:              time.Minute,
			LBStrategy:            "round_robin",
			AddRequestHeaders: map[string]string{
				"X-Service-Name": "commerce-service",
			},
			Tags:        []string{"serviceability"},
			Description: "Serviceability proxy",
		},

		{
			Service:               "commerce-service",
			PathPrefix:            "/api/v1/delivery-truth",
			Upstreams:             serviceUpstreams("COMMERCE_SERVICE_URL", "http://commerce-service:8103"),
			StripPrefix:           false,
			Timeout:               30 * time.Second,
			MaxRetries:            3,
			RetryStatuses:         []int{500, 502, 503, 504},
			RetryMethods:          []string{"GET", "HEAD", "OPTIONS"},
			CircuitBreakerEnabled: true,
			RateLimitEnabled:      true,
			RLRequests:            2000,
			RLWindow:              time.Minute,
			LBStrategy:            "round_robin",
			AddRequestHeaders: map[string]string{
				"X-Service-Name": "commerce-service",
			},
			Tags:        []string{"delivery-truth"},
			Description: "Delivery truth proxy",
		},

		{
			Service:               "commerce-service",
			PathPrefix:            "/api/v1/disputes",
			Upstreams:             serviceUpstreams("COMMERCE_SERVICE_URL", "http://commerce-service:8103"),
			StripPrefix:           false,
			Timeout:               30 * time.Second,
			MaxRetries:            3,
			RetryStatuses:         []int{500, 502, 503, 504},
			RetryMethods:          []string{"GET", "HEAD", "OPTIONS"},
			CircuitBreakerEnabled: true,
			RateLimitEnabled:      true,
			RLRequests:            2000,
			RLWindow:              time.Minute,
			LBStrategy:            "round_robin",
			AddRequestHeaders: map[string]string{
				"X-Service-Name": "commerce-service",
			},
			Tags:        []string{"disputes"},
			Description: "Disputes proxy",
		},

		{
			Service:               "engagement-service",
			PathPrefix:            "/api/v1/social",
			Upstreams:             serviceUpstreams("ENGAGEMENT_SERVICE_URL", "http://engagement-service:8104"),
			StripPrefix:           false,
			Timeout:               30 * time.Second,
			MaxRetries:            3,
			RetryStatuses:         []int{500, 502, 503, 504},
			RetryMethods:          []string{"GET", "HEAD", "OPTIONS"},
			CircuitBreakerEnabled: true,
			RateLimitEnabled:      true,
			RLRequests:            2000,
			RLWindow:              time.Minute,
			LBStrategy:            "round_robin",
			AddRequestHeaders: map[string]string{
				"X-Service-Name": "engagement-service",
			},
			Tags:        []string{"social"},
			Description: "Social proxy",
		},

		{
			Service:               "engagement-service",
			PathPrefix:            "/api/v1/fraud",
			Upstreams:             serviceUpstreams("ENGAGEMENT_SERVICE_URL", "http://engagement-service:8104"),
			StripPrefix:           false,
			Timeout:               30 * time.Second,
			MaxRetries:            3,
			RetryStatuses:         []int{500, 502, 503, 504},
			RetryMethods:          []string{"GET", "HEAD", "OPTIONS"},
			CircuitBreakerEnabled: true,
			RateLimitEnabled:      true,
			RLRequests:            2000,
			RLWindow:              time.Minute,
			LBStrategy:            "round_robin",
			AddRequestHeaders: map[string]string{
				"X-Service-Name": "engagement-service",
			},
			Tags:        []string{"fraud"},
			Description: "Fraud proxy",
		},

		{
			Service:               "engagement-service",
			PathPrefix:            "/api/v1/support",
			Upstreams:             serviceUpstreams("ENGAGEMENT_SERVICE_URL", "http://engagement-service:8104"),
			StripPrefix:           false,
			Timeout:               30 * time.Second,
			MaxRetries:            3,
			RetryStatuses:         []int{500, 502, 503, 504},
			RetryMethods:          []string{"GET", "HEAD", "OPTIONS"},
			CircuitBreakerEnabled: true,
			RateLimitEnabled:      true,
			RLRequests:            2000,
			RLWindow:              time.Minute,
			LBStrategy:            "round_robin",
			AddRequestHeaders: map[string]string{
				"X-Service-Name": "engagement-service",
			},
			Tags:        []string{"support"},
			Description: "Support proxy",
		},

		{
			Service:               "engagement-service",
			PathPrefix:            "/api/v1/live",
			Upstreams:             serviceUpstreams("ENGAGEMENT_SERVICE_URL", "http://engagement-service:8104"),
			StripPrefix:           false,
			Timeout:               30 * time.Second,
			MaxRetries:            3,
			RetryStatuses:         []int{500, 502, 503, 504},
			RetryMethods:          []string{"GET", "HEAD", "OPTIONS"},
			CircuitBreakerEnabled: true,
			RateLimitEnabled:      true,
			RLRequests:            2000,
			RLWindow:              time.Minute,
			LBStrategy:            "round_robin",
			AddRequestHeaders: map[string]string{
				"X-Service-Name": "engagement-service",
			},
			Tags:        []string{"live"},
			Description: "Live streaming proxy",
		},

		{
			Service:               "identity-service",
			PathPrefix:            "/api/v1/platform",
			Upstreams:             serviceUpstreams("IDENTITY_SERVICE_URL", "http://identity-service:8107"),
			StripPrefix:           false,
			Timeout:               30 * time.Second,
			MaxRetries:            3,
			RetryStatuses:         []int{500, 502, 503, 504},
			RetryMethods:          []string{"GET", "HEAD", "OPTIONS"},
			CircuitBreakerEnabled: true,
			RateLimitEnabled:      true,
			RLRequests:            2000,
			RLWindow:              time.Minute,
			LBStrategy:            "round_robin",
			AddRequestHeaders: map[string]string{
				"X-Service-Name": "identity-service",
			},
			Tags:        []string{"platform"},
			Description: "Platform proxy",
		},


		// Commerce Service
		{
			Service:               "commerce-service",
			PathPrefix:            "/api/v1/orders",
			Upstreams:             serviceUpstreams("COMMERCE_SERVICE_URL", "http://commerce-service:8103"),
			StripPrefix:           false,
			Timeout:               60 * time.Second,
			MaxRetries:            3,
			RetryDelay:            200 * time.Millisecond,
			RetryBackoff:          2.0,
			RetryStatuses:         []int{500, 502, 503, 504},
			RetryMethods:          []string{"GET", "HEAD", "OPTIONS", "POST", "PUT", "PATCH"},
			CircuitBreakerEnabled: true,
			CBMaxRequests:         5,
			CBInterval:            15 * time.Second,
			CBTimeout:             60 * time.Second,
			CBFailureRatio:        0.4,
			CBMinRequests:         20,
			RateLimitEnabled:      true,
			RLRequests:            5000,
			RLWindow:              time.Minute,
			LBStrategy:            "round_robin",
			AddRequestHeaders: map[string]string{
				"X-Service-Name": "commerce-service",
			},
			AddResponseHeaders: map[string]string{
				"X-Upstream": "commerce-service",
			},
			Tags:        []string{"orders", "commerce"},
			Description: "Order management and processing",
		},
		{
			Service:               "commerce-service",
			PathPrefix:            "/api/v1/payments",
			Upstreams:             serviceUpstreams("COMMERCE_SERVICE_URL", "http://commerce-service:8103"),
			StripPrefix:           false,
			Timeout:               60 * time.Second,
			MaxRetries:            2,
			RetryDelay:            500 * time.Millisecond,
			RetryBackoff:          2.0,
			RetryStatuses:         []int{500, 502, 503, 504},
			RetryMethods:          []string{"GET", "HEAD", "OPTIONS", "POST"},
			CircuitBreakerEnabled: true,
			CBMaxRequests:         3,
			CBInterval:            10 * time.Second,
			CBTimeout:             30 * time.Second,
			CBFailureRatio:        0.3,
			CBMinRequests:         10,
			RateLimitEnabled:      true,
			RLRequests:            1000,
			RLWindow:              time.Minute,
			LBStrategy:            "round_robin",
			AddRequestHeaders: map[string]string{
				"X-Service-Name": "commerce-service",
			},
			Tags:        []string{"payments", "commerce"},
			Description: "Payment processing",
		},
		{
			Service:               "commerce-service",
			PathPrefix:            "/api/v1/deliveries",
			Upstreams:             serviceUpstreams("COMMERCE_SERVICE_URL", "http://commerce-service:8103"),
			StripPrefix:           false,
			Timeout:               30 * time.Second,
			MaxRetries:            3,
			RetryStatuses:         []int{500, 502, 503, 504},
			RetryMethods:          []string{"GET", "HEAD", "OPTIONS", "POST", "PUT"},
			CircuitBreakerEnabled: true,
			RateLimitEnabled:      true,
			RLRequests:            2000,
			RLWindow:              time.Minute,
			LBStrategy:            "round_robin",
			AddRequestHeaders: map[string]string{
				"X-Service-Name": "commerce-service",
			},
			Tags:        []string{"deliveries", "logistics"},
			Description: "Delivery management",
		},
		{
			Service:               "commerce-service",
			PathPrefix:            "/api/v1/inventory",
			Upstreams:             serviceUpstreams("COMMERCE_SERVICE_URL", "http://commerce-service:8103"),
			StripPrefix:           false,
			Timeout:               10 * time.Second,
			MaxRetries:            3,
			RetryStatuses:         []int{500, 502, 503, 504},
			RetryMethods:          []string{"GET", "HEAD", "OPTIONS", "POST", "PUT"},
			CircuitBreakerEnabled: true,
			RateLimitEnabled:      true,
			RLRequests:            1000,
			RLWindow:              time.Minute,
			LBStrategy:            "round_robin",
			AddRequestHeaders: map[string]string{
				"X-Service-Name": "commerce-service",
			},
			Tags:        []string{"inventory", "stock"},
			Description: "Inventory and stock management",
		},

		// Engagement Service
		{
			Service:               "engagement-service",
			PathPrefix:            "/api/v1/engagement",
			Upstreams:             serviceUpstreams("ENGAGEMENT_SERVICE_URL", "http://engagement-service:8104"),
			StripPrefix:           false,
			RegexRewrite:          `^/api/v1/engagement(/.*)$`,
			RewritePath:           "/api/v1$1",
			Timeout:               30 * time.Second,
			MaxRetries:            3,
			RetryStatuses:         []int{500, 502, 503, 504},
			RetryMethods:          []string{"GET", "HEAD", "OPTIONS", "POST", "PUT"},
			CircuitBreakerEnabled: true,
			RateLimitEnabled:      true,
			RLRequests:            2000,
			RLWindow:              time.Minute,
			LBStrategy:            "round_robin",
			AddRequestHeaders: map[string]string{
				"X-Service-Name": "engagement-service",
			},
			AddResponseHeaders: map[string]string{
				"X-Upstream": "engagement-service",
			},
			SSEEnabled:  true,
			Tags:        []string{"engagement", "social", "chat"},
			Description: "Social engagement, chat, and notifications",
		},
		{
			Service:               "engagement-service",
			PathPrefix:            "/api/v1/live/stream",
			Upstreams:             serviceUpstreams("ENGAGEMENT_SERVICE_URL", "http://engagement-service:8104"),
			StripPrefix:           false,
			Timeout:               0, // No timeout for SSE
			MaxRetries:            0,
			RetryMethods:          []string{"GET"},
			CircuitBreakerEnabled: false,
			RateLimitEnabled:      true,
			RLRequests:            500,
			RLWindow:              time.Minute,
			SSEEnabled:            true,
			LBStrategy:            "round_robin",
			AddRequestHeaders: map[string]string{
				"X-Service-Name": "engagement-service",
			},
			Tags:        []string{"sse", "live", "streaming"},
			Description: "Server-Sent Events for live updates",
		},
		{
			Service:               "notification-service",
			PathPrefix:            "/api/v1/notifications",
			Upstreams:             serviceUpstreams("NOTIFICATION_SERVICE_URL", "http://notification-service:8105"),
			StripPrefix:           false,
			Timeout:               30 * time.Second,
			MaxRetries:            3,
			RetryStatuses:         []int{500, 502, 503, 504},
			RetryMethods:          []string{"GET", "HEAD", "OPTIONS", "POST"},
			CircuitBreakerEnabled: true,
			RateLimitEnabled:      true,
			RLRequests:            1000,
			RLWindow:              time.Minute,
			LBStrategy:            "round_robin",
			AddRequestHeaders: map[string]string{
				"X-Service-Name": "notification-service",
			},
			Tags:        []string{"notifications"},
			Description: "Push notifications and in-app messages",
		},

		{
			Service:               "tenant-service",
			PathPrefix:            "/api/v1/tenants",
			Upstreams:             serviceUpstreams("TENANT_SERVICE_URL", "http://tenant-service:8080"),
			StripPrefix:           false,
			Timeout:               30 * time.Second,
			MaxRetries:            3,
			RetryDelay:            100 * time.Millisecond,
			RetryBackoff:          2.0,
			RetryStatuses:         []int{500, 502, 503, 504},
			RetryMethods:          []string{"GET", "HEAD", "OPTIONS", "POST", "PUT", "PATCH", "DELETE"},
			CircuitBreakerEnabled: true,
			RateLimitEnabled:      true,
			RLRequests:            1000,
			RLWindow:              time.Minute,
			LBStrategy:            "round_robin",
			AddRequestHeaders: map[string]string{
				"X-Service-Name": "tenant-service",
			},
			Tags:        []string{"tenants"},
			Description: "Tenant management (tenant service)",
		},

		// Admin-prefixed surfaces owned by other services. These MUST be
		// listed before the /api/v1/admin catch-all (first match wins):
		// restaurant admin lives in catalog, delivery zones in commerce,
		// promotion campaigns/banners in catalog. Previously they fell
		// through to admin-service, which does not implement them (404).
		{
			Service:               "catalog-service",
			PathPrefix:            "/api/v1/admin/restaurants",
			Upstreams:             serviceUpstreams("CATALOG_SERVICE_URL", "http://catalog-service:8080"),
			StripPrefix:           false,
			Timeout:               30 * time.Second,
			MaxRetries:            3,
			RetryDelay:            100 * time.Millisecond,
			RetryBackoff:          2.0,
			RetryStatuses:         []int{500, 502, 503, 504},
			RetryMethods:          []string{"GET", "HEAD", "OPTIONS", "POST", "PUT", "PATCH", "DELETE"},
			CircuitBreakerEnabled: true,
			RateLimitEnabled:      true,
			RLRequests:            1000,
			RLWindow:              time.Minute,
			LBStrategy:            "round_robin",
			AddRequestHeaders: map[string]string{
				"X-Service-Name": "catalog-service",
			},
			Tags:        []string{"admin", "restaurants"},
			Description: "Admin restaurant management (catalog service)",
		},
		{
			Service:               "commerce-service",
			PathPrefix:            "/api/v1/admin/zones",
			Upstreams:             serviceUpstreams("COMMERCE_SERVICE_URL", "http://commerce-service:8083"),
			StripPrefix:           false,
			Timeout:               30 * time.Second,
			MaxRetries:            3,
			RetryDelay:            100 * time.Millisecond,
			RetryBackoff:          2.0,
			RetryStatuses:         []int{500, 502, 503, 504},
			RetryMethods:          []string{"GET", "HEAD", "OPTIONS", "POST", "PUT", "PATCH", "DELETE"},
			CircuitBreakerEnabled: true,
			RateLimitEnabled:      true,
			RLRequests:            1000,
			RLWindow:              time.Minute,
			LBStrategy:            "round_robin",
			AddRequestHeaders: map[string]string{
				"X-Service-Name": "commerce-service",
			},
			Tags:        []string{"admin", "zones"},
			Description: "Admin delivery zones (commerce service)",
		},
		{
			Service:               "catalog-service",
			PathPrefix:            "/api/v1/admin/promotions",
			Upstreams:             serviceUpstreams("CATALOG_SERVICE_URL", "http://catalog-service:8080"),
			StripPrefix:           false,
			Timeout:               30 * time.Second,
			MaxRetries:            3,
			RetryDelay:            100 * time.Millisecond,
			RetryBackoff:          2.0,
			RetryStatuses:         []int{500, 502, 503, 504},
			RetryMethods:          []string{"GET", "HEAD", "OPTIONS", "POST", "PUT", "PATCH", "DELETE"},
			CircuitBreakerEnabled: true,
			RateLimitEnabled:      true,
			RLRequests:            1000,
			RLWindow:              time.Minute,
			LBStrategy:            "round_robin",
			AddRequestHeaders: map[string]string{
				"X-Service-Name": "catalog-service",
			},
			Tags:        []string{"admin", "promotions"},
			Description: "Admin promotion campaigns and banners (catalog service)",
		},

		// Admin Service
		{
			Service:               "admin-service",
			PathPrefix:            "/api/v1/admin",
			Upstreams:             serviceUpstreams("ADMIN_SERVICE_URL", "http://admin-service:8102"),
			StripPrefix:           false,
			Timeout:               60 * time.Second,
			MaxRetries:            3,
			RetryDelay:            200 * time.Millisecond,
			RetryBackoff:          2.0,
			RetryStatuses:         []int{500, 502, 503, 504},
			RetryMethods:          []string{"GET", "HEAD", "OPTIONS", "POST", "PUT", "PATCH", "DELETE"},
			CircuitBreakerEnabled: true,
			CBMaxRequests:         3,
			CBInterval:            10 * time.Second,
			CBTimeout:             30 * time.Second,
			CBFailureRatio:        0.5,
			CBMinRequests:         10,
			RateLimitEnabled:      true,
			RLRequests:            1000,
			RLWindow:              time.Minute,
			LBStrategy:            "round_robin",
			AddRequestHeaders: map[string]string{
				"X-Service-Name": "admin-service",
			},
			AddResponseHeaders: map[string]string{
				"X-Upstream": "admin-service",
			},
			Tags:        []string{"admin", "management"},
			Description: "Administrative operations",
		},

		// Gateway Service (self)
		{
			Service:               "gateway-service",
			PathPrefix:            "/api/v1/gateway",
			Upstreams:             serviceUpstreams("GATEWAY_SELF_URL", "http://localhost:8090"),
			StripPrefix:           false,
			Timeout:               30 * time.Second,
			MaxRetries:            3,
			RetryStatuses:         []int{500, 502, 503, 504},
			RetryMethods:          []string{"GET", "HEAD", "OPTIONS", "POST", "PUT", "DELETE"},
			CircuitBreakerEnabled: false, // Don't circuit break self
			RateLimitEnabled:      true,
			RLRequests:            1000,
			RLWindow:              time.Minute,
			LBStrategy:            "round_robin",
			AddRequestHeaders: map[string]string{
				"X-Service-Name": "gateway-service",
			},
			Tags:        []string{"gateway", "management"},
			Description: "Gateway self-management",
		},

		// Health checks (passthrough)
		{
			Service:               "health",
			PathPrefix:            "/health",
			Upstreams:             []string{}, // Handled locally
			StripPrefix:           false,
			Timeout:               5 * time.Second,
			MaxRetries:            0,
			RateLimitEnabled:      false,
			CircuitBreakerEnabled: false,
			LBStrategy:            "round_robin",
			Tags:                  []string{"health", "monitoring"},
			Description:           "Health check endpoints",
		},
		{
			Service:               "metrics",
			PathPrefix:            "/metrics",
			Upstreams:             []string{}, // Handled locally
			StripPrefix:           false,
			Timeout:               10 * time.Second,
			MaxRetries:            0,
			RateLimitEnabled:      false,
			CircuitBreakerEnabled: false,
			LBStrategy:            "round_robin",
			Tags:                  []string{"metrics", "monitoring"},
			Description:           "Prometheus metrics endpoint",
		},
	}
}

// RouteTable manages all routes and their proxies
type RouteTable struct {
	routes     []*Route
	proxies    map[string]*httputil.ReverseProxy
	lbCounters sync.Map // string -> *uint64 (lock-free hot path)
	mu         sync.RWMutex
	sseRelay   *sse.DualPoolRelay
}

// lbCounterFor returns (creating if needed) the atomic round-robin counter
// for a service without taking the route-table mutex on the fast path.
func (rt *RouteTable) lbCounterFor(service string) *uint64 {
	if v, ok := rt.lbCounters.Load(service); ok {
		return v.(*uint64)
	}
	var counter uint64
	actual, _ := rt.lbCounters.LoadOrStore(service, &counter)
	return actual.(*uint64)
}

// Route represents a compiled route with its proxy
type Route struct {
	Config       RouteConfig
	Proxy        *httputil.ReverseProxy
	CurrentIndex uint64 // For round-robin
	Breaker      *gobreaker.CircuitBreaker
}

// NewRouteTable creates a new route table
func NewRouteTable(sseRelay *sse.DualPoolRelay) *RouteTable {
	return &RouteTable{
		routes:   make([]*Route, 0),
		proxies:  make(map[string]*httputil.ReverseProxy),
		sseRelay: sseRelay,
	}
}

// LoadConfigs loads route configurations and creates proxies
func (rt *RouteTable) LoadConfigs(configs []RouteConfig) error {
	rt.mu.Lock()
	defer rt.mu.Unlock()

	rt.routes = make([]*Route, 0, len(configs))
	rt.proxies = make(map[string]*httputil.ReverseProxy)

	for _, cfg := range configs {
		route, err := rt.createRoute(cfg)
		if err != nil {
			return err
		}
		rt.routes = append(rt.routes, route)
	}

	// Sort routes by path prefix length (longest first) for correct matching
	sortRoutesByPrefix(rt.routes)

	return nil
}

// createRoute creates a route with its reverse proxy
func (rt *RouteTable) createRoute(cfg RouteConfig) (*Route, error) {
	route := &Route{
		Config: cfg,
	}

	if len(cfg.Upstreams) > 0 {
		// Create reverse proxy with custom director
		target, err := url.Parse(cfg.Upstreams[0])
		if err != nil {
			return nil, err
		}

		proxy := httputil.NewSingleHostReverseProxy(target)
		proxy.Transport = rt.createTransport(cfg)
		proxy.Director = rt.createDirector(cfg)
		proxy.ModifyResponse = rt.createModifyResponse(cfg)
		proxy.ErrorHandler = rt.createErrorHandler(cfg)

		route.Proxy = proxy
		rt.proxies[cfg.Service] = proxy

		// Create circuit breaker if enabled
		if cfg.CircuitBreakerEnabled {
			route.Breaker = gobreaker.NewCircuitBreaker(gobreaker.Settings{
				Name:        cfg.Service,
				MaxRequests: cfg.CBMaxRequests,
				Interval:    cfg.CBInterval,
				Timeout:     cfg.CBTimeout,
				ReadyToTrip: func(counts gobreaker.Counts) bool {
					if counts.Requests < cfg.CBMinRequests {
						return false
					}
					failureRatio := float64(counts.TotalFailures) / float64(counts.Requests)
					return failureRatio >= cfg.CBFailureRatio
				},
				OnStateChange: func(name string, from, to gobreaker.State) {
					// Log state change
				},
			})
		}
	}

	return route, nil
}

// createTransport creates HTTP transport for the route. Idle pools are
// sized for high-TPS proxying (the stdlib default of 2 idle conns/host
// causes constant TCP/TLS churn); override per-host idle pool via
// GATEWAY_MAX_IDLE_CONNS_PER_HOST.
func (rt *RouteTable) createTransport(cfg RouteConfig) *http.Transport {
	maxIdlePerHost := 256
	if v := os.Getenv("GATEWAY_MAX_IDLE_CONNS_PER_HOST"); v != "" {
		if n, err := fmt.Sscanf(v, "%d", &maxIdlePerHost); err != nil || n != 1 || maxIdlePerHost < 1 {
			maxIdlePerHost = 256
		}
	}
	idleTimeout := cfg.IdleTimeout
	if idleTimeout <= 0 {
		idleTimeout = 90 * time.Second
	}
	headerTimeout := cfg.Timeout
	if headerTimeout <= 0 {
		headerTimeout = 30 * time.Second
	}
	t := &http.Transport{
		MaxIdleConns:        1024,
		MaxIdleConnsPerHost: maxIdlePerHost,
		IdleConnTimeout:     idleTimeout,
		ForceAttemptHTTP2:   true,
		DialContext: (&net.Dialer{
			Timeout:   5 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		TLSHandshakeTimeout:   5 * time.Second,
		ResponseHeaderTimeout: headerTimeout,
		ExpectContinueTimeout: time.Second,
		TLSClientConfig: &tls.Config{
			MinVersion: tls.VersionTLS12,
		},
	}

	if cfg.TLSEnabled && cfg.ClientCertFile != "" && cfg.ClientKeyFile != "" {
		cert, err := tls.LoadX509KeyPair(cfg.ClientCertFile, cfg.ClientKeyFile)
		if err == nil {
			t.TLSClientConfig.Certificates = []tls.Certificate{cert}
		}
	}

	if cfg.CACertFile != "" {
		caCert, err := os.ReadFile(cfg.CACertFile)
		if err == nil {
			caPool := x509.NewCertPool()
			caPool.AppendCertsFromPEM(caCert)
			t.TLSClientConfig.RootCAs = caPool
		}
	}

	return t
}

// createDirector creates the request director for the reverse proxy
func (rt *RouteTable) createDirector(cfg RouteConfig) func(*http.Request) {
	// Compile the rewrite regex once (hot path: per-request compilation
	// dominated director cost in benchmarks).
	var rewriteRe *regexp.Regexp
	if cfg.RegexRewrite != "" {
		rewriteRe, _ = regexp.Compile(cfg.RegexRewrite)
	}
	return func(req *http.Request) {
		// Select upstream using load balancing strategy
		upstream := rt.selectUpstream(cfg)
		target, _ := url.Parse(upstream)

		// Build target URL
		path := req.URL.Path
		if cfg.StripPrefix && strings.HasPrefix(path, cfg.PathPrefix) {
			path = strings.TrimPrefix(path, cfg.PathPrefix)
			if path == "" || !strings.HasPrefix(path, "/") {
				path = "/" + path
			}
		}

		if rewriteRe != nil {
			path = rewriteRe.ReplaceAllString(path, cfg.RewritePath)
		} else if cfg.RewritePath != "" {
			path = cfg.RewritePath
		}

		req.URL.Scheme = target.Scheme
		req.URL.Host = target.Host
		req.URL.Path = singleJoiningSlash(target.Path, path)

		// Add request headers
		for k, v := range cfg.AddRequestHeaders {
			req.Header.Set(k, v)
		}

		// Remove request headers
		for _, h := range cfg.RemoveRequestHeaders {
			req.Header.Del(h)
		}

		// Add standard forwarding headers
		req.Header.Set("X-Forwarded-For", req.Header.Get("X-Forwarded-For"))
		req.Header.Set("X-Forwarded-Host", req.Header.Get("Host"))
		req.Header.Set("X-Forwarded-Proto", "https")
		req.Header.Set("X-Request-ID", req.Header.Get("X-Request-ID"))

		req.Host = target.Host
	}
}

// createModifyResponse creates the response modifier
func (rt *RouteTable) createModifyResponse(cfg RouteConfig) func(*http.Response) error {
	return func(resp *http.Response) error {
		// Add response headers
		for k, v := range cfg.AddResponseHeaders {
			resp.Header.Set(k, v)
		}

		// Remove response headers
		for _, h := range cfg.RemoveResponseHeaders {
			resp.Header.Del(h)
		}

		// Add server timing
		resp.Header.Set("Server-Timing", "gateway;dur=0")

		return nil
	}
}

// createErrorHandler creates the error handler for the reverse proxy
func (rt *RouteTable) createErrorHandler(cfg RouteConfig) func(http.ResponseWriter, *http.Request, error) {
	return func(w http.ResponseWriter, req *http.Request, err error) {
		routeErrors.WithLabelValues(cfg.Service, req.Method, req.URL.Path, "proxy_error").Inc()

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadGateway)
		w.Write([]byte(`{"error":"bad gateway","service":"` + cfg.Service + `"}`))
	}
}

// selectUpstream selects an upstream using the configured load balancing strategy
func (rt *RouteTable) selectUpstream(cfg RouteConfig) string {
	if len(cfg.Upstreams) == 1 {
		return cfg.Upstreams[0]
	}

	switch cfg.LBStrategy {
	case "least_conn":
		// For simplicity, use round-robin; implement least_conn with active connection tracking
		fallthrough
	case "random":
		// Use random selection
		n := time.Now().UnixNano() % int64(len(cfg.Upstreams))
		return cfg.Upstreams[n]
	case "round_robin":
		fallthrough
	default:
		// Lock-free counter lookup (sync.Map fast path) — this runs on
		// every proxied request, so a mutex here would serialize the
		// gateway data plane.
		counterPtr := rt.lbCounterFor(cfg.Service)
		counter := atomic.AddUint64(counterPtr, 1)
		return cfg.Upstreams[counter%uint64(len(cfg.Upstreams))]
	}
}

// Match finds the matching route for a request
func (rt *RouteTable) Match(path string) *Route {
	rt.mu.RLock()
	defer rt.mu.RUnlock()

	for _, route := range rt.routes {
		if strings.HasPrefix(path, route.Config.PathPrefix) {
			return route
		}
	}
	return nil
}

// Handle handles a request using the route table
func (rt *RouteTable) Handle(c *fiber.Ctx) error {
	route := rt.Match(c.Path())
	if route == nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "route not found"})
	}

	// Check SSE
	if route.Config.SSEEnabled && rt.sseRelay != nil {
		accept := c.Get("Accept")
		if strings.Contains(accept, "text/event-stream") {
			channel := strings.TrimPrefix(c.Path(), route.Config.PathPrefix)
			if channel == "" {
				channel = "default"
			}
			return rt.sseRelay.SSEHandler(route.Config.Service, channel)(c)
		}
	}

	// Check WebSocket
	if route.Config.WebSocketEnabled {
		// WebSocket upgrade handled by Fiber
	}

	// Execute with circuit breaker if enabled
	if route.Breaker != nil {
		return rt.executeWithBreaker(c, route)
	}

	// Execute directly
	return rt.executeProxy(c, route)
}

// executeWithBreaker executes the proxy with circuit breaker
func (rt *RouteTable) executeWithBreaker(c *fiber.Ctx, route *Route) error {
	ctx := c.UserContext()
	if ctx == nil {
		ctx = context.Background()
	}

	_, err := route.Breaker.Execute(func() (interface{}, error) {
		return nil, rt.executeProxy(c, route)
	})

	if err != nil {
		if errors.Is(err, gobreaker.ErrOpenState) {
			routeErrors.WithLabelValues(route.Config.Service, c.Method(), c.Path(), "circuit_open").Inc()
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
				"error":   "service temporarily unavailable",
				"service": route.Config.Service,
			})
		}
		return err
	}

	return nil
}

// executeProxy executes the reverse proxy
func (rt *RouteTable) executeProxy(c *fiber.Ctx, route *Route) error {
	start := time.Now()
	path := c.Path()
	method := c.Method()
	service := route.Config.Service

	// Use the pre-configured reverse proxy
	if route.Proxy != nil {
		// Convert Fiber context to standard library request/response
		req := c.Request()

		// Create a standard library request.
		// BUG FIX: previously created with an empty URL ("") — the director
		// then forwarded "/" to every upstream, so all proxied API calls
		// returned 404. Carry the original path + query string; the
		// director rewrites scheme/host (and path when configured).
		targetURL := c.Path()
		if qs := string(c.Request().URI().QueryString()); qs != "" {
			targetURL += "?" + qs
		}
		stdReq, err := http.NewRequestWithContext(c.UserContext(), string(req.Header.Method()), targetURL, nil)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to create request"})
		}

		// Copy headers
		req.Header.VisitAll(func(key, value []byte) {
			keyStr := string(key)
			// Skip hop-by-hop headers
			if keyStr == "Connection" || keyStr == "Proxy-Connection" || keyStr == "Keep-Alive" ||
				keyStr == "Transfer-Encoding" || keyStr == "Upgrade" || keyStr == "Host" {
				return
			}
			stdReq.Header.Set(keyStr, string(value))
		})

		// Add forwarding headers
		stdReq.Header.Set("X-Forwarded-For", c.IP())
		stdReq.Header.Set("X-Forwarded-Host", c.Hostname())
		stdReq.Header.Set("X-Forwarded-Proto", c.Protocol())

		// Forward auth headers
		if auth := c.Get("Authorization"); auth != "" {
			stdReq.Header.Set("Authorization", auth)
		}
		if tenantID := c.Get("X-Tenant-ID"); tenantID != "" {
			stdReq.Header.Set("X-Tenant-ID", tenantID)
		}
		if userID := c.Get("X-User-ID"); userID != "" {
			stdReq.Header.Set("X-User-ID", userID)
		}

		// Set body if present
		if len(c.Request().Body()) > 0 {
			stdReq.Body = io.NopCloser(bytes.NewReader(c.Request().Body()))
			stdReq.ContentLength = int64(len(c.Request().Body()))
		}

		// Create a response recorder that wraps the fasthttp response
		rec := &fasthttpResponseRecorder{
			Response:   c.Response(),
			statusCode: 200,
		}

		// Use the reverse proxy
		route.Proxy.ServeHTTP(rec, stdReq)

		// Record metrics
		routeRequests.WithLabelValues(service, method, path, fmt.Sprintf("%d", rec.statusCode)).Inc()
		routeLatency.WithLabelValues(service, method, path).Observe(time.Since(start).Seconds())

		return nil
	}

	// Fallback if no proxy
	routeRequests.WithLabelValues(service, method, path, "503").Inc()
	return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
		"error":   "service temporarily unavailable",
		"service": service,
	})
}

// GetRouteInfo returns information about all routes
func (rt *RouteTable) GetRouteInfo() []RouteInfo {
	rt.mu.RLock()
	defer rt.mu.RUnlock()

	info := make([]RouteInfo, 0, len(rt.routes))
	for _, r := range rt.routes {
		info = append(info, RouteInfo{
			Service:        r.Config.Service,
			PathPrefix:     r.Config.PathPrefix,
			Upstreams:      r.Config.Upstreams,
			Timeout:        r.Config.Timeout,
			MaxRetries:     r.Config.MaxRetries,
			CircuitBreaker: r.Config.CircuitBreakerEnabled,
			RateLimit:      r.Config.RateLimitEnabled,
			SSEEnabled:     r.Config.SSEEnabled,
			Tags:           r.Config.Tags,
			Description:    r.Config.Description,
		})
	}
	return info
}

// RouteInfo holds route information for display
type RouteInfo struct {
	Service        string        `json:"service"`
	PathPrefix     string        `json:"path_prefix"`
	Upstreams      []string      `json:"upstreams"`
	Timeout        time.Duration `json:"timeout"`
	MaxRetries     int           `json:"max_retries"`
	CircuitBreaker bool          `json:"circuit_breaker"`
	RateLimit      bool          `json:"rate_limit"`
	SSEEnabled     bool          `json:"sse_enabled"`
	Tags           []string      `json:"tags"`
	Description    string        `json:"description"`
}

// sortRoutesByPrefix sorts routes by path prefix length (longest first)
func sortRoutesByPrefix(routes []*Route) {
	// Simple bubble sort for small number of routes
	for i := 0; i < len(routes)-1; i++ {
		for j := 0; j < len(routes)-i-1; j++ {
			if len(routes[j].Config.PathPrefix) < len(routes[j+1].Config.PathPrefix) {
				routes[j], routes[j+1] = routes[j+1], routes[j]
			}
		}
	}
}

func singleJoiningSlash(a, b string) string {
	aslash := strings.HasSuffix(a, "/")
	bslash := strings.HasPrefix(b, "/")
	switch {
	case aslash && bslash:
		return a + b[1:]
	case !aslash && !bslash:
		return a + "/" + b
	}
	return a + b
}

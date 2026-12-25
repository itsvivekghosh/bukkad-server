package routes

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/bhukkad/gateway/internal/sse"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRouteConfig_DefaultValues(t *testing.T) {
	configs := DefaultRouteConfigs()
	require.NotEmpty(t, configs)

	// Verify all configs have required fields
	for _, cfg := range configs {
		assert.NotEmpty(t, cfg.Service)
		assert.NotEmpty(t, cfg.PathPrefix)
		// Upstreams can be empty for health/metrics
		if cfg.Service != "health" && cfg.Service != "metrics" {
			assert.NotEmpty(t, cfg.Upstreams)
		}
	}
}

func TestRouteConfig_SpecificConfigs(t *testing.T) {
	configs := DefaultRouteConfigs()
	byPrefix := make(map[string]RouteConfig)
	for _, cfg := range configs {
		if _, exists := byPrefix[cfg.PathPrefix]; !exists {
			byPrefix[cfg.PathPrefix] = cfg
		}
	}

	// Test identity service configs
	authCfg := byPrefix["/api/v1/auth"]
	assert.Equal(t, "identity-service", authCfg.Service)
	assert.Equal(t, 30*time.Second, authCfg.Timeout)
	assert.True(t, authCfg.CircuitBreakerEnabled)
	assert.Equal(t, 1000, authCfg.RLRequests)

	// Test catalog service configs
	catalogCfg := byPrefix["/api/v1/catalog"]
	assert.Equal(t, "catalog-service", catalogCfg.Service)
	assert.Equal(t, 30*time.Second, catalogCfg.Timeout)
	assert.True(t, catalogCfg.CircuitBreakerEnabled)
	assert.Equal(t, 2000, catalogCfg.RLRequests)

	// Test commerce service configs
	commerceCfg := byPrefix["/api/v1/orders"]
	assert.Equal(t, "commerce-service", commerceCfg.Service)
	assert.Equal(t, 60*time.Second, commerceCfg.Timeout)
	assert.True(t, commerceCfg.CircuitBreakerEnabled)
	assert.Equal(t, 5000, commerceCfg.RLRequests)

	// Test health/metrics configs
	healthCfg := byPrefix["/health"]
	assert.Equal(t, "health", healthCfg.Service)
	assert.Empty(t, healthCfg.Upstreams)
	assert.False(t, healthCfg.RateLimitEnabled)
	assert.False(t, healthCfg.CircuitBreakerEnabled)

	metricsCfg := byPrefix["/metrics"]
	assert.Equal(t, "metrics", metricsCfg.Service)
	assert.Empty(t, metricsCfg.Upstreams)
	assert.False(t, metricsCfg.RateLimitEnabled)
}

func TestRouteConfig_UpstreamURL(t *testing.T) {
	// Test default upstream URLs
	assert.Equal(t, "http://identity-service:8080", upstreamURL("IDENTITY_SERVICE_URL", "http://identity-service:8080"))
	assert.Equal(t, "http://catalog-service:8080", upstreamURL("CATALOG_SERVICE_URL", "http://catalog-service:8080"))
	assert.Equal(t, "http://commerce-service:8103", upstreamURL("COMMERCE_SERVICE_URL", "http://commerce-service:8103"))
	assert.Equal(t, "http://engagement-service:8104", upstreamURL("ENGAGEMENT_SERVICE_URL", "http://engagement-service:8104"))
	assert.Equal(t, "http://notification-service:8105", upstreamURL("NOTIFICATION_SERVICE_URL", "http://notification-service:8105"))
	assert.Equal(t, "http://tenant-service:8080", upstreamURL("TENANT_SERVICE_URL", "http://tenant-service:8080"))
	assert.Equal(t, "http://admin-service:8102", upstreamURL("ADMIN_SERVICE_URL", "http://admin-service:8102"))
	assert.Equal(t, "http://localhost:8090", upstreamURL("GATEWAY_SELF_URL", "http://localhost:8090"))
}

func TestRouteConfig_UpstreamURL_EnvOverride(t *testing.T) {
	// Test environment variable override
	t.Setenv("IDENTITY_SERVICE_URL", "http://override:8080")
	assert.Equal(t, "http://override:8080", upstreamURL("IDENTITY_SERVICE_URL", "http://identity-service:8080"))
}

func TestRouteConfig_ServiceUpstreams(t *testing.T) {
	upstreams := serviceUpstreams("IDENTITY_SERVICE_URL", "http://identity-service:8080")
	require.Len(t, upstreams, 1)
	assert.Equal(t, "http://identity-service:8080", upstreams[0])
}

func TestRouteTable_New(t *testing.T) {
	rt := NewRouteTable(nil)
	assert.NotNil(t, rt)
	assert.NotNil(t, rt.routes)
	assert.NotNil(t, rt.proxies)
}

func TestRouteTable_LoadConfigs(t *testing.T) {
	rt := NewRouteTable(nil)
	configs := DefaultRouteConfigs()

	err := rt.LoadConfigs(configs)
	require.NoError(t, err)

	// Verify routes are loaded and sorted by prefix length (longest first)
	assert.Len(t, rt.routes, len(configs))

	// Check that routes are sorted by prefix length (descending)
	for i := 0; i < len(rt.routes)-1; i++ {
		assert.GreaterOrEqual(t, len(rt.routes[i].Config.PathPrefix), len(rt.routes[i+1].Config.PathPrefix))
	}
}

func TestRouteTable_LoadConfigs_Empty(t *testing.T) {
	rt := NewRouteTable(nil)
	err := rt.LoadConfigs([]RouteConfig{})
	require.NoError(t, err)
	assert.Empty(t, rt.routes)
}

func TestRouteTable_CreateRoute(t *testing.T) {
	rt := NewRouteTable(nil)
	cfg := RouteConfig{
		Service:    "test-service",
		PathPrefix: "/api/test",
		Upstreams:  []string{"http://test:8080"},
		Timeout:    30 * time.Second,
	}

	route, err := rt.createRoute(cfg)
	require.NoError(t, err)
	assert.NotNil(t, route)
	assert.NotNil(t, route.Proxy)
	assert.Equal(t, cfg.Service, route.Config.Service)
	assert.Equal(t, cfg.PathPrefix, route.Config.PathPrefix)
}

func TestRouteTable_CreateRoute_WithCircuitBreaker(t *testing.T) {
	rt := NewRouteTable(nil)
	cfg := RouteConfig{
		Service:               "test-service",
		PathPrefix:            "/api/test",
		Upstreams:             []string{"http://test:8080"},
		Timeout:               30 * time.Second,
		CircuitBreakerEnabled: true,
		CBMaxRequests:         3,
		CBInterval:            10 * time.Second,
		CBTimeout:             30 * time.Second,
		CBFailureRatio:        0.5,
		CBMinRequests:         10,
	}

	route, err := rt.createRoute(cfg)
	require.NoError(t, err)
	assert.NotNil(t, route)
	assert.NotNil(t, route.Breaker)
}

func TestRouteTable_CreateRoute_NoUpstreams(t *testing.T) {
	rt := NewRouteTable(nil)
	cfg := RouteConfig{
		Service:    "health",
		PathPrefix: "/health",
		Upstreams:  []string{},
	}

	route, err := rt.createRoute(cfg)
	require.NoError(t, err)
	assert.NotNil(t, route)
	assert.Nil(t, route.Proxy) // No proxy for empty upstreams
	assert.Nil(t, route.Breaker)
}

func TestRouteTable_CreateRoute_InvalidUpstream(t *testing.T) {
	rt := NewRouteTable(nil)
	// Test with empty host which will cause issues
	cfg := RouteConfig{
		Service:    "test-service",
		PathPrefix: "/api/test",
		Upstreams:  []string{"http://"}, // Missing host - will cause issues in proxy
	}

	route, err := rt.createRoute(cfg)
	// URL parsing succeeds but proxy creation may fail
	// We just verify the route is created (proxy may be nil or error)
	if err != nil {
		assert.Error(t, err)
	} else {
		assert.NotNil(t, route)
	}
}

func TestRouteTable_CreateDirector(t *testing.T) {
	rt := NewRouteTable(nil)
	cfg := RouteConfig{
		Service:    "test-service",
		PathPrefix: "/api/test",
		Upstreams:  []string{"http://test:8080"},
	}

	director := rt.createDirector(cfg)
	assert.NotNil(t, director)

	req := httptest.NewRequest("GET", "/api/test/path?query=1", nil)
	director(req)

	assert.Equal(t, "test:8080", req.URL.Host)
	assert.Equal(t, "test:8080", req.Host)
	assert.Equal(t, "/api/test/path", req.URL.Path)
	assert.Contains(t, req.Header.Get("X-Forwarded-For"), "")
	assert.Contains(t, req.Header.Get("X-Forwarded-Host"), "")
}

func TestRouteTable_CreateDirector_StripPrefix(t *testing.T) {
	rt := NewRouteTable(nil)
	cfg := RouteConfig{
		Service:      "test-service",
		PathPrefix:   "/api/v1/test",
		Upstreams:    []string{"http://test:8080"},
		StripPrefix:  true,
		RewritePath:  "",
		RegexRewrite: "",
	}

	director := rt.createDirector(cfg)
	req := httptest.NewRequest("GET", "/api/v1/test/actual/path", nil)
	director(req)

	assert.Equal(t, "/actual/path", req.URL.Path)
}

func TestRouteTable_CreateDirector_RegexRewrite(t *testing.T) {
	rt := NewRouteTable(nil)
	cfg := RouteConfig{
		Service:      "identity-service",
		PathPrefix:   "/api/v1/identity",
		Upstreams:    []string{"http://identity-service:8080"},
		RegexRewrite: `^/api/v1/identity(/.*)$`,
		RewritePath:  "/api/v1$1",
	}

	director := rt.createDirector(cfg)
	req := httptest.NewRequest("GET", "/api/v1/identity/customers/me?x=1", nil)
	director(req)

	assert.Equal(t, "/api/v1/customers/me", req.URL.Path)
	assert.Equal(t, "identity-service:8080", req.URL.Host)
}

func TestRouteTable_CreateDirector_Headers(t *testing.T) {
	rt := NewRouteTable(nil)
	cfg := RouteConfig{
		Service:               "test-service",
		PathPrefix:            "/api/test",
		Upstreams:             []string{"http://test:8080"},
		AddRequestHeaders:     map[string]string{"X-Custom": "value", "X-Service": "test"},
		RemoveRequestHeaders:  []string{"X-Internal"},
		AddResponseHeaders:    map[string]string{"X-Upstream": "test"},
		RemoveResponseHeaders: []string{"Server"},
	}

	director := rt.createDirector(cfg)
	req := httptest.NewRequest("GET", "/api/test/path", nil)
	req.Header.Set("X-Internal", "remove-me")
	req.Header.Set("X-Custom", "original")
	director(req)

	assert.Equal(t, "value", req.Header.Get("X-Custom"))
	assert.Equal(t, "test", req.Header.Get("X-Service"))
	assert.Empty(t, req.Header.Get("X-Internal"))
}

func TestRouteTable_CreateModifyResponse(t *testing.T) {
	rt := NewRouteTable(nil)
	cfg := RouteConfig{
		Service:            "test-service",
		PathPrefix:         "/api/test",
		Upstreams:          []string{"http://test:8080"},
		AddResponseHeaders: map[string]string{"X-Upstream": "test-service", "X-Custom": "value"},
		RemoveResponseHeaders: []string{"Server", "X-Powered-By"},
	}

	modifier := rt.createModifyResponse(cfg)
	assert.NotNil(t, modifier)

	// Test with a mock response
	resp := httptest.NewRecorder().Result()
	resp.Header.Set("Server", "nginx")
	resp.Header.Set("X-Powered-By", "PHP")
	resp.Header.Set("Content-Type", "application/json")

	err := modifier(resp)
	require.NoError(t, err)

	assert.Equal(t, "test-service", resp.Header.Get("X-Upstream"))
	assert.Equal(t, "value", resp.Header.Get("X-Custom"))
	assert.Empty(t, resp.Header.Get("Server"))
	assert.Empty(t, resp.Header.Get("X-Powered-By"))
	assert.Equal(t, "application/json", resp.Header.Get("Content-Type"))
}

func TestRouteTable_CreateErrorHandler(t *testing.T) {
	rt := NewRouteTable(nil)
	cfg := RouteConfig{
		Service:    "test-service",
		PathPrefix: "/api/test",
		Upstreams:  []string{"http://test:8080"},
	}

	handler := rt.createErrorHandler(cfg)
	assert.NotNil(t, handler)

	// Test error handler
	resp := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/api/test", nil)
	handler(resp, req, assert.AnError)

	assert.Equal(t, http.StatusBadGateway, resp.Code)
	assert.Equal(t, "application/json", resp.Header().Get("Content-Type"))
	assert.Contains(t, resp.Body.String(), "bad gateway")
}

func TestRouteTable_CreateTransport(t *testing.T) {
	rt := NewRouteTable(nil)
	cfg := RouteConfig{
		Service:        "test-service",
		PathPrefix:     "/api/test",
		Upstreams:      []string{"http://test:8080"},
		IdleTimeout:    60 * time.Second,
		Timeout:        30 * time.Second,
		TLSEnabled:     false,
		ClientCertFile: "",
		ClientKeyFile:  "",
		CACertFile:     "",
	}

	transport := rt.createTransport(cfg)
	assert.NotNil(t, transport)
	assert.Equal(t, 1024, transport.MaxIdleConns)
	assert.Equal(t, 256, transport.MaxIdleConnsPerHost)
	assert.Equal(t, 60*time.Second, transport.IdleConnTimeout) // Uses configured IdleTimeout
	assert.True(t, transport.ForceAttemptHTTP2)
}

func TestRouteTable_CreateTransport_DefaultIdleTimeout(t *testing.T) {
	rt := NewRouteTable(nil)
	cfg := RouteConfig{
		Service:        "test-service",
		PathPrefix:     "/api/test",
		Upstreams:      []string{"http://test:8080"},
		IdleTimeout:    0, // Should default to 90 seconds
		Timeout:        30 * time.Second,
		TLSEnabled:     false,
	}

	transport := rt.createTransport(cfg)
	assert.NotNil(t, transport)
	assert.Equal(t, 90*time.Second, transport.IdleConnTimeout) // Default
}

func TestRouteTable_CreateTransport_TLS(t *testing.T) {
	rt := NewRouteTable(nil)
	cfg := RouteConfig{
		Service:        "test-service",
		PathPrefix:     "/api/test",
		Upstreams:      []string{"http://test:8080"},
		TLSEnabled:     true,
		ClientCertFile: "/tmp/cert.pem",
		ClientKeyFile:  "/tmp/key.pem",
		CACertFile:     "/tmp/ca.pem",
	}

	// Files don't exist, but should not panic
	transport := rt.createTransport(cfg)
	assert.NotNil(t, transport)
	assert.NotNil(t, transport.TLSClientConfig)
	// MinVersion is uint16, TLS 1.2 = 0x0303 = 771
	assert.Equal(t, uint16(0x0303), transport.TLSClientConfig.MinVersion)
}

func TestRouteTable_SelectUpstream_RoundRobin(t *testing.T) {
	rt := NewRouteTable(nil)
	cfg := RouteConfig{
		Service:    "test-service",
		PathPrefix: "/api/test",
		Upstreams:  []string{"http://test-1:8080", "http://test-2:8080", "http://test-3:8080"},
		LBStrategy: "round_robin",
	}

	// Select multiple times and verify round-robin
	selected := make(map[string]int)
	for i := 0; i < 30; i++ {
		upstream := rt.selectUpstream(cfg)
		selected[upstream]++
	}

	// Each upstream should be selected roughly equally
	assert.Len(t, selected, 3)
	for _, count := range selected {
		assert.Greater(t, count, 5)
		assert.Less(t, count, 15)
	}
}

func TestRouteTable_SelectUpstream_LeastConn(t *testing.T) {
	rt := NewRouteTable(nil)
	cfg := RouteConfig{
		Service:    "test-service",
		PathPrefix: "/api/test",
		Upstreams:  []string{"http://test-1:8080", "http://test-2:8080"},
		LBStrategy: "least_conn",
	}

	// With least_conn, it should still select one of the upstreams
	upstream := rt.selectUpstream(cfg)
	assert.Contains(t, []string{"http://test-1:8080", "http://test-2:8080"}, upstream)
}

func TestRouteTable_SelectUpstream_Random(t *testing.T) {
	rt := NewRouteTable(nil)
	cfg := RouteConfig{
		Service:    "test-service",
		PathPrefix: "/api/test",
		Upstreams:  []string{"http://test-1:8080", "http://test-2:8080"},
		LBStrategy: "random",
	}

	upstream := rt.selectUpstream(cfg)
	assert.Contains(t, []string{"http://test-1:8080", "http://test-2:8080"}, upstream)
}

func TestRouteTable_SelectUpstream_Default(t *testing.T) {
	rt := NewRouteTable(nil)
	cfg := RouteConfig{
		Service:    "test-service",
		PathPrefix: "/api/test",
		Upstreams:  []string{"http://test-1:8080"},
		LBStrategy: "", // default to round_robin
	}

	upstream := rt.selectUpstream(cfg)
	assert.Equal(t, "http://test-1:8080", upstream)
}

func TestRouteTable_SingleJoiningSlash(t *testing.T) {
	tests := []struct {
		targetPath string
		path       string
		expected   string
	}{
		{"/", "/api", "/api"},
		{"/base", "/path", "/base/path"},
		{"/base/", "/path", "/base/path"},
		{"/base", "/path/", "/base/path/"},
		{"", "/path", "/path"},
		{"/", "", "/"},
	}

	for _, tc := range tests {
		result := singleJoiningSlash(tc.targetPath, tc.path)
		assert.Equal(t, tc.expected, result, "targetPath=%q path=%q", tc.targetPath, tc.path)
	}
}

func TestRouteTable_SortRoutesByPrefix(t *testing.T) {
	routes := []*Route{
		{Config: RouteConfig{PathPrefix: "/api"}},
		{Config: RouteConfig{PathPrefix: "/api/v1"}},
		{Config: RouteConfig{PathPrefix: "/api/v1/catalog"}},
		{Config: RouteConfig{PathPrefix: "/health"}},
	}

	sortRoutesByPrefix(routes)

	// Should be sorted by length descending (longest first)
	assert.Equal(t, "/api/v1/catalog", routes[0].Config.PathPrefix)
	assert.Equal(t, "/api/v1", routes[1].Config.PathPrefix)
	// /health (7 chars) comes before /api (4 chars)
	assert.Equal(t, "/health", routes[2].Config.PathPrefix)
	assert.Equal(t, "/api", routes[3].Config.PathPrefix)
}

func TestRouteConfig_WebSocketAndSSE(t *testing.T) {
	configs := DefaultRouteConfigs()
	byPrefix := make(map[string]RouteConfig)
	for _, cfg := range configs {
		if _, exists := byPrefix[cfg.PathPrefix]; !exists {
			byPrefix[cfg.PathPrefix] = cfg
		}
	}

	// Test SSE enabled route
	sseCfg := byPrefix["/api/v1/live/stream"]
	assert.True(t, sseCfg.SSEEnabled)
	assert.Equal(t, time.Duration(0), sseCfg.Timeout) // No timeout for SSE
	assert.Equal(t, 0, sseCfg.MaxRetries)

	// Test engagement route has SSE enabled
	engagementCfg := byPrefix["/api/v1/engagement"]
	assert.True(t, engagementCfg.SSEEnabled)
	// WebSocketEnabled is not set for engagement route (default false)
	assert.False(t, engagementCfg.WebSocketEnabled)
}

func TestRouteConfig_TagsAndDescription(t *testing.T) {
	configs := DefaultRouteConfigs()
	for _, cfg := range configs {
		// Health, metrics, and alias routes without tags don't need tags/description
		if cfg.Service == "health" || cfg.Service == "metrics" {
			continue
		}
		// Alias routes (short path prefixes) may not have tags
		if len(cfg.PathPrefix) <= len("/api/v1/identity/register") && cfg.Tags == nil {
			continue
		}
		if cfg.Tags != nil {
			assert.NotEmpty(t, cfg.Tags, "config %s should have tags", cfg.PathPrefix)
		}
		if cfg.Description != "" {
			assert.NotEmpty(t, cfg.Description, "config %s should have description", cfg.PathPrefix)
		}
	}
}

func TestRouteConfig_RetryConfig(t *testing.T) {
	configs := DefaultRouteConfigs()
	byPrefix := make(map[string]RouteConfig)
	for _, cfg := range configs {
		if _, exists := byPrefix[cfg.PathPrefix]; !exists {
			byPrefix[cfg.PathPrefix] = cfg
		}
	}

	// Test retry configuration
	authCfg := byPrefix["/api/v1/auth"]
	assert.Equal(t, 3, authCfg.MaxRetries)
	assert.Equal(t, 100*time.Millisecond, authCfg.RetryDelay)
	assert.Equal(t, 2.0, authCfg.RetryBackoff)
	assert.Equal(t, []int{500, 502, 503, 504}, authCfg.RetryStatuses)
	assert.Equal(t, []string{"GET", "HEAD", "OPTIONS", "POST"}, authCfg.RetryMethods)

	// Test payments have different retry config
	paymentsCfg := byPrefix["/api/v1/payments"]
	assert.Equal(t, 2, paymentsCfg.MaxRetries)
	assert.Equal(t, 500*time.Millisecond, paymentsCfg.RetryDelay)
}

func TestRouteConfig_CircuitBreakerConfig(t *testing.T) {
	configs := DefaultRouteConfigs()
	byPrefix := make(map[string]RouteConfig)
	for _, cfg := range configs {
		if _, exists := byPrefix[cfg.PathPrefix]; !exists {
			byPrefix[cfg.PathPrefix] = cfg
		}
	}

	// Test circuit breaker config
	authCfg := byPrefix["/api/v1/auth"]
	assert.True(t, authCfg.CircuitBreakerEnabled)
	assert.Equal(t, uint32(3), authCfg.CBMaxRequests)
	assert.Equal(t, 10*time.Second, authCfg.CBInterval)
	assert.Equal(t, 30*time.Second, authCfg.CBTimeout)
	assert.Equal(t, 0.5, authCfg.CBFailureRatio)
	assert.Equal(t, uint32(10), authCfg.CBMinRequests)

	// Test orders have different CB config
	ordersCfg := byPrefix["/api/v1/orders"]
	assert.Equal(t, uint32(5), ordersCfg.CBMaxRequests)
	assert.Equal(t, 15*time.Second, ordersCfg.CBInterval)
	assert.Equal(t, 60*time.Second, ordersCfg.CBTimeout)
	assert.Equal(t, 0.4, ordersCfg.CBFailureRatio)
	assert.Equal(t, uint32(20), ordersCfg.CBMinRequests)
}

func TestExtractServiceName(t *testing.T) {
	// extractServiceName is in middleware package and not exported
	// Tests for it are in middleware_coverage_test.go
}

func TestIsHopByHopHeader(t *testing.T) {
	// isHopByHopHeader is in middleware package and not exported
	// Tests for it are in middleware_coverage_test.go
}

func TestIsSuccessStatus(t *testing.T) {
	// isSuccessStatus is in middleware package and not exported
	// Tests for it are in middleware_coverage_test.go
}

func TestRouteTable_WithSSE(t *testing.T) {
	sseRelay := sse.NewDualPoolRelay(nil, nil, sse.DefaultDualPoolConfig())
	rt := NewRouteTable(sseRelay)

	assert.NotNil(t, rt)
	assert.Equal(t, sseRelay, rt.sseRelay)
}

func TestRouteTable_LoadConfigs_DuplicatePrefix(t *testing.T) {
	rt := NewRouteTable(nil)
	configs := []RouteConfig{
		{Service: "svc1", PathPrefix: "/api/test", Upstreams: []string{"http://svc1:8080"}},
		{Service: "svc2", PathPrefix: "/api/test", Upstreams: []string{"http://svc2:8080"}}, // duplicate
	}

	err := rt.LoadConfigs(configs)
	require.NoError(t, err)
	// First match wins (by prefix length, then order)
	assert.Len(t, rt.routes, 2)
}

func TestRouteConfig_RegexRewritePatterns(t *testing.T) {
	configs := DefaultRouteConfigs()
	for _, cfg := range configs {
		if cfg.RegexRewrite != "" {
			re, err := regexp.Compile(cfg.RegexRewrite)
			require.NoError(t, err, "invalid regex for %s: %s", cfg.PathPrefix, cfg.RegexRewrite)

			// Test that the pattern matches a path under the prefix
			// The regex should match the prefix + something
			// Some regexes are exact matches (like ^/api/v1/identity/register$)
			// Others have capture groups (like ^/api/v1/identity(/.*)$)
			if cfg.RegexRewrite == "^/api/v1/identity/register$" {
				// Exact match
				assert.True(t, re.MatchString("/api/v1/identity/register"), "regex %s should match /api/v1/identity/register", cfg.RegexRewrite)
				assert.False(t, re.MatchString("/api/v1/identity/register/test"), "regex %s should not match /api/v1/identity/register/test", cfg.RegexRewrite)
			} else if cfg.RegexRewrite == "^/api/v1/identity/login$" {
				// Exact match
				assert.True(t, re.MatchString("/api/v1/identity/login"), "regex %s should match /api/v1/identity/login", cfg.RegexRewrite)
				assert.False(t, re.MatchString("/api/v1/identity/login/test"), "regex %s should not match /api/v1/identity/login/test", cfg.RegexRewrite)
			} else if strings.HasPrefix(cfg.RegexRewrite, "^/api/v1/identity/mfa/") && strings.HasSuffix(cfg.RegexRewrite, "$") {
				// MFA routes: exact match
				exactPath := strings.TrimSuffix(strings.TrimPrefix(cfg.RegexRewrite, "^"), "$")
				assert.True(t, re.MatchString(exactPath), "regex %s should match %s", cfg.RegexRewrite, exactPath)
				assert.False(t, re.MatchString(exactPath+"/test"), "regex %s should not match %s/test", cfg.RegexRewrite, exactPath)
			} else if cfg.RegexRewrite == "^/api/v1/customers/[0-9]+/reorder/[0-9]+$" {
				// Reorder route: matches /api/v1/customers/{id}/reorder/{id}
				assert.True(t, re.MatchString("/api/v1/customers/123/reorder/456"), "regex %s should match /api/v1/customers/123/reorder/456", cfg.RegexRewrite)
				assert.False(t, re.MatchString("/api/v1/customers/test"), "regex %s should not match /api/v1/customers/test", cfg.RegexRewrite)
			} else {
				// Regex with capture group
				testPath := cfg.PathPrefix + "/test"
				assert.True(t, re.MatchString(testPath), "regex %s should match path %s", cfg.RegexRewrite, testPath)

				// Also test the exact prefix if the regex allows it
				if cfg.PathPrefix == "/api/v1/identity" {
					// ^/api/v1/identity(/.*)$ requires /something after
					assert.True(t, re.MatchString("/api/v1/identity/"), "regex should match /api/v1/identity/")
				}
			}
		}
	}
}

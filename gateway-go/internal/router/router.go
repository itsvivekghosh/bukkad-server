package router

import (
	"strings"
	"sync"
	"time"

	"github.com/bhukkad/platform-go/v2/errors"
)

// RouteConfig represents a route configuration
type RouteConfig struct {
	ID          string
	Path        string
	Service     string
	Methods     []string
	Timeout     time.Duration
	Retries     int
	RateLimit   *RateLimitConfig
	CircuitBreaker *CircuitBreakerConfig
	Transform   *TransformConfig
	Auth        *AuthConfig
}

// RateLimitConfig represents rate limiting configuration for a route
type RateLimitConfig struct {
	Enabled           bool
	RequestsPerSecond int
	Burst             int
	Window            time.Duration
	KeyGenerator      string
}

// CircuitBreakerConfig represents circuit breaker configuration
type CircuitBreakerConfig struct {
	Enabled          bool
	MaxRequests      uint32
	Interval         time.Duration
	Timeout          time.Duration
	FailureThreshold float64
}

// TransformConfig represents request/response transformation
type TransformConfig struct {
	RequestHeaders  map[string]string
	ResponseHeaders map[string]string
	PathRewrite     string
}

// AuthConfig represents authentication configuration
type AuthConfig struct {
	Required   bool
	Roles      []string
	Scopes     []string
	AllowGuest bool
}

// RouteManager manages route configurations
type RouteManager struct {
	routes map[string]*RouteConfig
	mu     sync.RWMutex
}

// NewRouteManager creates a new route manager
func NewRouteManager(routes []RouteConfig) *RouteManager {
	rm := &RouteManager{
		routes: make(map[string]*RouteConfig),
	}
	for _, route := range routes {
		rm.routes[route.ID] = &route
	}
	return rm
}

// GetRoute returns the route for a given path and method
func (rm *RouteManager) GetRoute(path, method string) *RouteConfig {
	rm.mu.RLock()
	defer rm.mu.RUnlock()

	for _, route := range rm.routes {
		if rm.matchPath(route.Path, path) && rm.methodAllowed(route.Methods, method) {
			return route
		}
	}
	return nil
}

// GetRouteByID returns a route by ID
func (rm *RouteManager) GetRouteByID(id string) *RouteConfig {
	rm.mu.RLock()
	defer rm.mu.RUnlock()
	return rm.routes[id]
}

// GetAllRoutes returns all routes
func (rm *RouteManager) GetAllRoutes() []*RouteConfig {
	rm.mu.RLock()
	defer rm.mu.RUnlock()

	routes := make([]*RouteConfig, 0, len(rm.routes))
	for _, route := range rm.routes {
		routes = append(routes, route)
	}
	return routes
}

// AddRoute adds a new route
func (rm *RouteManager) AddRoute(route RouteConfig) error {
	rm.mu.Lock()
	defer rm.mu.Unlock()

	if _, exists := rm.routes[route.ID]; exists {
		return errors.New("route already exists", "ROUTE_EXISTS")
	}

	rm.routes[route.ID] = &route
	return nil
}

// UpdateRoute updates an existing route
func (rm *RouteManager) UpdateRoute(id string, route RouteConfig) error {
	rm.mu.Lock()
	defer rm.mu.Unlock()

	if _, exists := rm.routes[id]; !exists {
		return errors.New("route not found", "ROUTE_NOT_FOUND")
	}

	route.ID = id
	rm.routes[id] = &route
	return nil
}

// DeleteRoute deletes a route
func (rm *RouteManager) DeleteRoute(id string) error {
	rm.mu.Lock()
	defer rm.mu.Unlock()

	if _, exists := rm.routes[id]; !exists {
		return errors.New("route not found", "ROUTE_NOT_FOUND")
	}

	delete(rm.routes, id)
	return nil
}

// matchPath checks if a path matches a route pattern
func (rm *RouteManager) matchPath(pattern, path string) bool {
	// Simple prefix matching - in production, use a proper path matcher
	if pattern == path {
		return true
	}
	
	// Handle wildcards
	if strings.HasSuffix(pattern, "*") {
		prefix := strings.TrimSuffix(pattern, "*")
		return strings.HasPrefix(path, prefix)
	}
	
	return false
}

// methodAllowed checks if a method is allowed for a route
func (rm *RouteManager) methodAllowed(methods []string, method string) bool {
	for _, m := range methods {
		if m == method || m == "*" {
			return true
		}
	}
	return false
}
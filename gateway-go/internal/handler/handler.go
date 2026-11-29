package handler

import (
	"io"
	"net/http"
	"time"

	"github.com/bhukkad/gateway-go/internal/circuitbreaker"
	"github.com/bhukkad/gateway-go/internal/discovery"
	"github.com/bhukkad/gateway-go/internal/middleware"
	"github.com/bhukkad/gateway-go/internal/proxy"
	"github.com/bhukkad/gateway-go/internal/ratelimit"
	"github.com/bhukkad/gateway-go/internal/router"
	"github.com/bhukkad/platform-go/v2/auth"
	"github.com/bhukkad/platform-go/v2/observability/metrics"
	"github.com/bhukkad/platform-go/v2/observability/tracing"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
)

// GatewayHandlerConfig holds configuration for the gateway handler
type GatewayHandlerConfig struct {
	ReverseProxy     *proxy.ReverseProxy
	RouteManager     *router.RouteManager
	RateLimiter      *ratelimit.RateLimiter
	CircuitBreaker   *circuitbreaker.CircuitBreakerManager
	ServiceDiscovery *discovery.ServiceDiscovery
	AuthService      *auth.AuthService
	Metrics          *metrics.Metrics
	Tracer           *tracing.Tracer
	Logger           *zerolog.Logger
}

// GatewayHandler handles gateway HTTP requests
type GatewayHandler struct {
	reverseProxy     *proxy.ReverseProxy
	routeManager     *router.RouteManager
	rateLimiter      *ratelimit.RateLimiter
	circuitBreaker   *circuitbreaker.CircuitBreakerManager
	serviceDiscovery *discovery.ServiceDiscovery
	authService      *auth.AuthService
	metrics          *metrics.Metrics
	tracer           *tracing.Tracer
	logger           *zerolog.Logger
}

// NewGatewayHandler creates a new gateway handler
func NewGatewayHandler(config GatewayHandlerConfig) *GatewayHandler {
	return &GatewayHandler{
		reverseProxy:     config.ReverseProxy,
		routeManager:     config.RouteManager,
		rateLimiter:      config.RateLimiter,
		circuitBreaker:   config.CircuitBreaker,
		serviceDiscovery: config.ServiceDiscovery,
		authService:      config.AuthService,
		metrics:          config.Metrics,
		tracer:           config.Tracer,
		logger:           config.Logger,
	}
}

// RegisterRoutes registers gateway routes
func (h *GatewayHandler) RegisterRoutes(router *gin.Engine) {
	// Gateway management endpoints
	admin := router.Group("/admin")
	admin.Use(middleware.AuthMiddleware(h.authService))
	admin.GET("/routes", h.ListRoutes)
	admin.POST("/routes", h.AddRoute)
	admin.PUT("/routes/:id", h.UpdateRoute)
	admin.DELETE("/routes/:id", h.DeleteRoute)
	admin.GET("/services", h.ListServices)
	admin.GET("/circuit-breakers", h.GetCircuitBreakers)
	admin.POST("/circuit-breakers/:name/reset", h.ResetCircuitBreaker)

	// Rate limit management
	admin.GET("/rate-limits", h.GetRateLimits)
	admin.DELETE("/rate-limits/:key", h.ResetRateLimit)

	// Service discovery
	admin.GET("/discovery/services", h.ListDiscoveredServices)
	admin.POST("/discovery/refresh", h.RefreshServiceDiscovery)

	// Circuit breaker management
	admin.GET("/circuit-breakers", h.GetCircuitBreakers)
	admin.POST("/circuit-breakers/:name/reset", h.ResetCircuitBreaker)

	// Metrics and monitoring
	admin.GET("/stats", h.GetStats)
}

// ListRoutes returns all configured routes
func (h *GatewayHandler) ListRoutes(c *gin.Context) {
	routes := h.routeManager.GetAllRoutes()
	c.JSON(http.StatusOK, gin.H{"routes": routes})
}

// AddRoute adds a new route
func (h *GatewayHandler) AddRoute(c *gin.Context) {
	var req router.RouteConfig
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.routeManager.AddRoute(req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Route added successfully"})
}

// UpdateRoute updates an existing route
func (h *GatewayHandler) UpdateRoute(c *gin.Context) {
	id := c.Param("id")
	var req router.RouteConfig
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.routeManager.UpdateRoute(id, req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Route updated successfully"})
}

// DeleteRoute deletes a route
func (h *GatewayHandler) DeleteRoute(c *gin.Context) {
	id := c.Param("id")
	if err := h.routeManager.DeleteRoute(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Route deleted successfully"})
}

// ListServices returns all registered services
func (h *GatewayHandler) ListServices(c *gin.Context) {
	services := h.serviceDiscovery.GetAllServices()
	c.JSON(http.StatusOK, gin.H{"services": services})
}

// GetCircuitBreakers returns all circuit breaker states
func (h *GatewayHandler) GetCircuitBreakers(c *gin.Context) {
	states := h.circuitBreaker.GetAllStates()
	c.JSON(http.StatusOK, gin.H{"circuit_breakers": states})
}

// ResetCircuitBreaker resets a circuit breaker
func (h *GatewayHandler) ResetCircuitBreaker(c *gin.Context) {
	c.Param("name")
	h.circuitBreaker.ResetAll() // Note: would need to implement per-name reset
	c.JSON(http.StatusOK, gin.H{"message": "Circuit breaker reset"})
}

// GetRateLimits returns current rate limit status
func (h *GatewayHandler) GetRateLimits(c *gin.Context) {
	// Implementation would return rate limit stats
	c.JSON(http.StatusOK, gin.H{"message": "Rate limit stats"})
}

// ResetRateLimit resets a rate limit for a key
func (h *GatewayHandler) ResetRateLimit(c *gin.Context) {
	c.Param("key")
	// Implementation would reset rate limit for key
	c.JSON(http.StatusOK, gin.H{"message": "Rate limit reset"})
}

// ListDiscoveredServices returns all discovered services
func (h *GatewayHandler) ListDiscoveredServices(c *gin.Context) {
	services := h.serviceDiscovery.GetAllServices()
	c.JSON(http.StatusOK, gin.H{"services": services})
}

// RefreshServiceDiscovery triggers service discovery refresh
func (h *GatewayHandler) RefreshServiceDiscovery(c *gin.Context) {
	if err := h.serviceDiscovery.Refresh(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Service discovery refreshed"})
}

// GetStats returns gateway statistics
func (h *GatewayHandler) GetStats(c *gin.Context) {
	// Get circuit breaker states
	cbStates := h.circuitBreaker.GetAllStates()
	
	// Get service discovery stats
	services := h.serviceDiscovery.GetAllServices()
	
	// Get route count
	routes := h.routeManager.GetAllRoutes()
	
	c.JSON(http.StatusOK, gin.H{
		"circuit_breakers": len(cbStates),
		"services":         len(services),
		"routes":           len(routes),
		"timestamp":        time.Now().UTC(),
	})
}

// ProxyHandler handles proxying requests to backend services
func (h *GatewayHandler) ProxyHandler(c *gin.Context) {
	ctx := c.Request.Context()
	
	// Start tracing
	ctx, span := h.tracer.StartSpan(ctx, "gateway.proxy")
	defer span.End()

	// Get route for this request
	route := h.routeManager.GetRoute(c.Request.URL.Path, c.Request.Method)
	if route == nil {
		h.logger.Warn().
			Str("path", c.Request.URL.Path).
			Str("method", c.Request.Method).
			Msg("No route found for request")
		c.JSON(http.StatusNotFound, gin.H{"error": "Route not found"})
		return
	}

	// Check rate limit
	if !h.rateLimiter.Allow(c.Request.Context(), c.ClientIP()) {
		h.metrics.RecordError("gateway", "rate_limit_exceeded")
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "Rate limit exceeded"})
		return
	}

	// Check circuit breaker
	cb := h.circuitBreaker.GetOrCreate(route.Service, circuitbreaker.DefaultConfig(route.Service))
	if cb.GetState() == circuitbreaker.StateOpen {
		h.metrics.RecordError("gateway", "circuit_breaker_open")
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Service temporarily unavailable"})
		return
	}

	// Execute proxy request
	middleware.SetUpstream(c, route.Service)
	resp, err := h.reverseProxy.ProxyRequest(ctx, c.Request, route)
	if err != nil {
		h.logger.Error().Err(err).Str("service", route.Service).Msg("Proxy request failed")
		h.metrics.RecordError("gateway", "proxy_error")
		c.JSON(http.StatusBadGateway, gin.H{"error": "Bad gateway"})
		return
	}
	defer resp.Body.Close()

	// Copy response headers
	for k, v := range resp.Header {
		for _, vv := range v {
			c.Header(k, vv)
		}
	}

	c.Status(resp.StatusCode)
	
	// Stream response body
	if _, err := io.Copy(c.Writer, resp.Body); err != nil {
		h.logger.Error().Err(err).Msg("Failed to write response body")
	}
}
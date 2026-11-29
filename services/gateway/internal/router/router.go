package router

import (
	"fmt"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"

	"com.bhukkad/gateway/internal/config"
	"com.bhukkad/gateway/internal/handler"
	"com.bhukkad/gateway/internal/middleware"
)

// Router is the gateway router that wires all middleware and routes.
type Router struct {
	app             *fiber.App
	proxy           *UpstreamProxy
	circuitBreakers *CircuitBreakerRegistry
	targetURLs      map[string]string
	mu              sync.RWMutex
}

// NewRouter creates a new gateway router with all middleware and routes.
func NewRouter(cfg *config.GatewayConfig) *Router {
	if cfg == nil {
		cfg = config.NewGatewayConfig()
	}

	app := fiber.New(fiber.Config{
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		IdleTimeout:  cfg.IdleTimeout,
	})

	r := &Router{
		app:             app,
		proxy:           NewUpstreamProxy(cfg),
		circuitBreakers: NewCircuitBreakerRegistry(5, 30*time.Second),
		targetURLs: map[string]string{
			"identity":   "http://localhost:8080",
			"catalog":    "http://localhost:8081",
			"commerce":   "http://localhost:8082",
			"engagement": "http://localhost:8083",
			"admin":      "http://localhost:8084",
		},
	}

	r.setupMiddleware(cfg)
	r.setupRoutes(cfg)

	return r
}

func (r *Router) setupMiddleware(cfg *config.GatewayConfig) {
	// 1. Recover (panic recovery)
	r.app.Use(recoverMiddleware())

	// 2. Request ID
	r.app.Use(requestIDMiddleware())

	// 3. Logger
	r.app.Use(loggerMiddleware())

	// 4. CORS (deduplicated)
	r.app.Use(middleware.NewCORSFilter().Middleware())

	// 5. Transport header hygiene (-40)
	r.app.Use(middleware.NewTransportHeaderHygieneFilter().Middleware())

	// 6. Untrusted header sanitizer (-50)
	r.app.Use(middleware.NewUntrustedHeaderSanitizer().Middleware())

	// 7. Size limit (-25)
	r.app.Use(middleware.NewEdgeSizeLimitFilter(cfg.MaxRequestBytes, cfg.MaxResponseBytes).Middleware())

	// 8. Rate limit (-30)
	r.app.Use(middleware.NewEdgeRateLimitFilter(cfg.RateLimitEnabled, cfg.FailOpenRedis).Middleware())

	// 9. Account lockout (-25)
	r.app.Use(middleware.NewEdgeAccountLockoutFilter(cfg.LockoutEnabled, cfg.LockoutThreshold, cfg.LockoutWindowSecs, cfg.LockoutLockSecs).Middleware())

	// 10. Request validation (with STRICT_DUPLICATE mode)
	r.app.Use(middleware.NewRequestValidationFilter(10, 1000).WithMode(middleware.ValidationModeStrictDuplicate).Middleware())

	// 11. Authorization
	jwtValidator := newJWTValidator()
	r.app.Use(middleware.NewAuthorizationFilter(jwtValidator, cfg.AuthEnabled, cfg.AuthPolicyID, cfg.AuthResourceType).Middleware())

	// 12. API versioning
	r.app.Use(middleware.NewAPIVersioningFilter().Middleware())

	// 13. Secure cookie rewrite
	r.app.Use(middleware.NewSecureCookieRewriteFilter().Middleware())

	// 14. Upstream unavailable mapping
	r.app.Use(middleware.NewUpstreamUnavailableFilter().Middleware())

	// 15. Edge cache (-20)
	r.app.Use(middleware.NewEdgeCacheFilter(cfg.CacheEnabled, cfg.CacheTTLSeconds).Middleware())

	// 15. Feature flags + Kill switch
	flags := middleware.NewEdgeFeatureFlags(30 * time.Second)
	r.app.Use(func(c *fiber.Ctx) error {
		c.Locals("feature-flags", flags)
		return c.Next()
	})
	r.app.Use(middleware.NewEdgeKillSwitchFilter(flags, cfg.MaintenanceRetryAfter).Middleware())

	// 16. SSE consistent hash
	sseCfg := config.NewSSEConfig()
	r.app.Use(middleware.NewConsistentHashSseFilter(sseCfg.RealtimeInstances).Middleware())

	// 17. Security headers
	r.app.Use(securityHeadersMiddleware())
}

func (r *Router) setupRoutes(cfg *config.GatewayConfig) {
	// Build routes from config if provided, otherwise use defaults
	routes := r.buildRouteTable(cfg)

	// Health endpoint (no auth, no rate limit)
	r.app.Get("/health", r.healthHandler)
	r.app.Get("/metrics", r.metricsHandler)

	// Fallback endpoint
	r.app.All("/fallback/:service", handler.NewFallbackHandler().Handle)
	r.app.Get("/fallback/:service", handler.NewFallbackHandler().Handle)

	// Register routes from config
	for _, route := range routes {
		methods := route.Methods
		if len(methods) == 0 {
			methods = []string{fiber.MethodGet}
		}
		for _, method := range methods {
			switch method {
			case fiber.MethodGet:
				r.app.Get(route.Path, r.proxyHandler(route.URI))
			case fiber.MethodPost:
				r.app.Post(route.Path, r.proxyHandler(route.URI))
			case fiber.MethodPut:
				r.app.Put(route.Path, r.proxyHandler(route.URI))
			case fiber.MethodPatch:
				r.app.Patch(route.Path, r.proxyHandler(route.URI))
			case fiber.MethodDelete:
				r.app.Delete(route.Path, r.proxyHandler(route.URI))
			case fiber.MethodOptions:
				r.app.Options(route.Path, r.proxyHandler(route.URI))
			case fiber.MethodHead:
				r.app.Head(route.Path, r.proxyHandler(route.URI))
			case "ALL":
				r.app.All(route.Path, r.proxyHandler(route.URI))
			}
		}
	}

	// Health endpoint (no auth, no rate limit)
	r.app.Get("/health", r.healthHandler)
	r.app.Get("/metrics", r.metricsHandler)

	// Fallback endpoint
	r.app.All("/fallback/:service", handler.NewFallbackHandler().Handle)

	// Unmatched /api/** - 404 with platform envelope
	r.app.All("/api/*", r.unmatchedHandler)

	// Final catch-all - 404
	r.app.All("/*", r.notFoundHandler)
}

// buildRouteTable builds the route table from config, falling back to defaults
func (r *Router) buildRouteTable(cfg *config.GatewayConfig) []config.RouteConfig {
	if len(cfg.Routes) > 0 {
		return cfg.Routes
	}

	// Default routes (fallback)
	return []config.RouteConfig{
		{Name: "identity-auth", Path: "/api/v1/auth/*", Methods: []string{"ALL"}, URI: "identity"},
		{Name: "identity-users", Path: "/api/v1/users/*", Methods: []string{"ALL"}, URI: "identity"},
		{Name: "identity-customers", Path: "/api/v1/customers/*", Methods: []string{"ALL"}, URI: "identity"},
		{Name: "identity-tenants", Path: "/api/v1/tenants/*", Methods: []string{"ALL"}, URI: "identity"},
		{Name: "identity-admin", Path: "/api/v1/admin/*", Methods: []string{"ALL"}, URI: "identity"},
		{Name: "catalog", Path: "/api/v1/catalog/*", Methods: []string{"ALL"}, URI: "catalog"},
		{Name: "restaurants", Path: "/api/v1/restaurants/*", Methods: []string{"ALL"}, URI: "catalog"},
		{Name: "cuisines", Path: "/api/v1/cuisines/*", Methods: []string{"ALL"}, URI: "catalog"},
		{Name: "menu", Path: "/api/v1/menu/*", Methods: []string{"ALL"}, URI: "catalog"},
		{Name: "search", Path: "/api/v1/search/*", Methods: []string{"ALL"}, URI: "catalog"},
		{Name: "reviews", Path: "/api/v1/reviews/*", Methods: []string{"ALL"}, URI: "catalog"},
		{Name: "feed", Path: "/api/v1/feed/*", Methods: []string{"ALL"}, URI: "catalog"},
		{Name: "orders", Path: "/api/v1/orders/*", Methods: []string{"ALL"}, URI: "commerce"},
		{Name: "payments", Path: "/api/v1/payments/*", Methods: []string{"ALL"}, URI: "commerce"},
		{Name: "wallet", Path: "/api/v1/wallet/*", Methods: []string{"ALL"}, URI: "commerce"},
		{Name: "delivery", Path: "/api/v1/delivery/*", Methods: []string{"ALL"}, URI: "commerce"},
		{Name: "subscriptions", Path: "/api/v1/subscriptions/*", Methods: []string{"ALL"}, URI: "commerce"},
		{Name: "carts", Path: "/api/v1/carts/*", Methods: []string{"ALL"}, URI: "commerce"},
		{Name: "coupons", Path: "/api/v1/coupons/*", Methods: []string{"ALL"}, URI: "commerce"},
		{Name: "gift-cards", Path: "/api/v1/gift-cards/*", Methods: []string{"ALL"}, URI: "commerce"},
		{Name: "social", Path: "/api/v1/social/*", Methods: []string{"ALL"}, URI: "engagement"},
		{Name: "posts", Path: "/api/v1/posts/*", Methods: []string{"ALL"}, URI: "engagement"},
		{Name: "chat", Path: "/api/v1/chat/*", Methods: []string{"ALL"}, URI: "engagement"},
		{Name: "notifications", Path: "/api/v1/notifications/*", Methods: []string{"ALL"}, URI: "engagement"},
		{Name: "referral", Path: "/api/v1/referral/*", Methods: []string{"ALL"}, URI: "engagement"},
		{Name: "growth", Path: "/api/v1/growth/*", Methods: []string{"ALL"}, URI: "engagement"},
		{Name: "survey", Path: "/api/v1/survey/*", Methods: []string{"ALL"}, URI: "engagement"},
		{Name: "fraud", Path: "/api/v1/fraud/*", Methods: []string{"ALL"}, URI: "engagement"},
		{Name: "live", Path: "/api/v1/live/*", Methods: []string{"ALL"}, URI: "engagement"},
		{Name: "admin", Path: "/api/v1/admin/*", Methods: []string{"ALL"}, URI: "admin"},
		{Name: "analytics", Path: "/api/v1/analytics/*", Methods: []string{"ALL"}, URI: "admin"},
		{Name: "audit", Path: "/api/v1/audit/*", Methods: []string{"ALL"}, URI: "admin"},
		{Name: "experiments", Path: "/api/v1/experiments/*", Methods: []string{"ALL"}, URI: "admin"},
		{Name: "support", Path: "/api/v1/support/*", Methods: []string{"ALL"}, URI: "admin"},
	}
}

func (r *Router) healthHandler(c *fiber.Ctx) error {
	return c.Status(200).JSON(fiber.Map{"status": "UP", "service": "gateway"})
}

// metricsHandler exposes basic Prometheus-format metrics.
func (r *Router) metricsHandler(c *fiber.Ctx) error {
	c.Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	metrics := "# HELP gateway_up Service up status\n# TYPE gateway_up gauge\ngateway_up 1\n"
	metrics += "# HELP gateway_routes_total Registered routes\n# TYPE gateway_routes_total gauge\n"
	metrics += fmt.Sprintf("gateway_routes_total %d\n", len(r.app.GetRoutes()))
	return c.SendString(metrics)
}

func (r *Router) unmatchedHandler(c *fiber.Ctx) error {
	path := c.Path()
	method := c.Method()
	return handler.NewEdgeApiErrors().Write(c, 404, "ROUTE_NOT_FOUND",
		fmt.Sprintf("no route matches %s %s", method, path))
}

func (r *Router) notFoundHandler(c *fiber.Ctx) error {
	return c.Status(404).JSON(fiber.Map{"status": 404, "code": "NOT_FOUND", "message": "not found"})
}

func (r *Router) proxyHandler(serviceName string) fiber.Handler {
	return r.proxy.ProxyHandler(serviceName)
}

// App returns the Fiber app instance.
func (r *Router) App() *fiber.App {
	return r.app
}

// Helper middleware functions

func recoverMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		defer func() {
			if err := recover(); err != nil {
				c.Status(500).JSON(fiber.Map{"status": 500, "code": "INTERNAL_ERROR", "message": "internal server error"})
			}
		}()
		return c.Next()
	}
}

func requestIDMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		requestID := c.Get("X-Request-ID")
		if requestID == "" {
			requestID = generateRequestID()
			c.Set("X-Request-ID", requestID)
		}
		c.Locals("request-id", requestID)
		return c.Next()
	}
}

func loggerMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		return c.Next()
	}
}

func corsMiddleware(allowedOrigins []string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		origin := c.Get("Origin")
		if len(allowedOrigins) == 0 {
			c.Set("Access-Control-Allow-Origin", "*")
		} else {
			for _, ao := range allowedOrigins {
				if ao == origin || ao == "*" {
					c.Set("Access-Control-Allow-Origin", origin)
					break
				}
			}
		}
		c.Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		c.Set("Access-Control-Allow-Headers", "Authorization, Content-Type, Accept, Origin, X-Requested-With, Idempotency-Key, X-Request-Id")
		c.Set("Access-Control-Expose-Headers", "Trace-Id, ETag, Retry-After")
		c.Set("Access-Control-Max-Age", "3600")

		if c.Method() == fiber.MethodOptions {
			return c.Status(200).SendString("")
		}
		return c.Next()
	}
}

func securityHeadersMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		c.Set("X-Frame-Options", "DENY")
		c.Set("X-Content-Type-Options", "nosniff")
		c.Set("X-XSS-Protection", "1; mode=block")
		c.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Set("Permissions-Policy", "geolocation=(), microphone=(), camera=()")
		c.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		return c.Next()
	}
}

func generateRequestID() string {
	const chars = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	b := make([]byte, 16)
	for i := range b {
		b[i] = chars[i%len(chars)]
	}
	return string(b)
}

// noopValidator is the fallback JWT validator used when auth is disabled
// (no key configured). It accepts all tokens.
type noopValidator struct{}

func (m *noopValidator) ExtractPrincipal(token string) (int64, error) {
	return 0, nil
}

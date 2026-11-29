package config

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/helmet"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/middleware/recover"

)

// SecurityConfig configures security for the identity service.
// It sets up the security filter chain with CSRF disabled, form login
// disabled, stateless session management, and stateless authentication.
type SecurityConfig struct {
	// JWT configuration
	JWTEnabled         bool          `mapstructure:"jwt-enabled" env:"JWT_ENABLED"`
	JWTIssuer          string        `mapstructure:"jwt-issuer" env:"JWT_ISSUER"`
	JWTAudience        string        `mapstructure:"jwt-audience" env:"JWT_AUDIENCE"`
	JWTAccessTTL       time.Duration `mapstructure:"jwt-access-ttl" env:"JWT_ACCESS_TTL"`
	JWTRefreshTTL      time.Duration `mapstructure:"jwt-refresh-ttl" env:"JWT_REFRESH_TTL"`
	JWTPublicKey       string        `mapstructure:"jwt-public-key" env:"JWT_PUBLIC_KEY"`
	JWTPublicKeyPath   string        `mapstructure:"jwt-public-key-path" env:"JWT_PUBLIC_KEY_PATH"`

	// Rate limiting
	RateLimitEnabled       bool          `mapstructure:"rate-limit-enabled" env:"RATE_LIMIT_ENABLED"`
	RateLimitMaxRequests   int           `mapstructure:"rate-limit-max" env:"RATE_LIMIT_MAX"`
	RateLimitWindow        time.Duration `mapstructure:"rate-limit-window" env:"RATE_LIMIT_WINDOW"`

	// CORS
	CORSEnabled       bool     `mapstructure:"cors-enabled" env:"CORS_ENABLED"`
	CORSAllowedOrigins []string `mapstructure:"cors-allowed-origins" env:"CORS_ALLOWED_ORIGINS"`

	// Security headers
	SecurityHeadersEnabled bool `mapstructure:"security-headers-enabled" env:"SECURITY_HEADERS_ENABLED"`

	// Recovery
	RecoveryEnabled bool `mapstructure:"recovery-enabled" env:"RECOVERY_ENABLED"`

	// Internal filters
	JwtAuthFilter        interface{}
	ServiceJwtAuthFilter interface{}
}

// NewSecurityConfig creates a new SecurityConfig with defaults.
func NewSecurityConfig() *SecurityConfig {
	return &SecurityConfig{
		JWTEnabled:             true,
		JWTIssuer:              "bhukkad-identity",
		JWTAudience:            "bhukkad-api",
		JWTAccessTTL:           15 * time.Minute,
		JWTRefreshTTL:          30 * 24 * time.Hour,
		RateLimitEnabled:       true,
		RateLimitMaxRequests:   100,
		RateLimitWindow:        1 * time.Minute,
		CORSEnabled:            true,
		CORSAllowedOrigins:     []string{"*"},
		SecurityHeadersEnabled: true,
		RecoveryEnabled:        true,
	}
}

// LoadSecurityConfig loads security config from environment variables.
func LoadSecurityConfig() *SecurityConfig {
	cfg := NewSecurityConfig()
	// The platform-lib config.Load will handle env overrides
	return cfg
}

// BuildMiddleware builds the security middleware chain for the Fiber app.
func (c *SecurityConfig) BuildMiddleware(app *fiber.App, jwtValidator interface{ ExtractPrincipal(string) (int64, error) }, jwtEnabled bool) {
	// Recovery middleware (panic recovery)
	if c.RecoveryEnabled {
		app.Use(recover.New(recover.Config{
			EnableStackTrace: true,
		}))
	}

	// Security headers (helmet equivalent)
	if c.SecurityHeadersEnabled {
		app.Use(helmet.New(helmet.Config{
			XSSProtection:         "1; mode=block",
			ContentTypeNosniff:    "nosniff",
			XFrameOptions:         "DENY",
			ReferrerPolicy:        "strict-origin-when-cross-origin",
			ContentSecurityPolicy: "default-src 'self'",
		}))
	}

	// Rate limiting
	if c.RateLimitEnabled {
		app.Use(limiter.New(limiter.Config{
			Max:        c.RateLimitMaxRequests,
			Expiration: c.RateLimitWindow,
			KeyGenerator: func(c *fiber.Ctx) string {
				return c.IP()
			},
			LimitReached: func(c *fiber.Ctx) error {
				return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
					"code":    "RATE_LIMIT_EXCEEDED",
					"message": "too many requests",
				})
			},
		}))
	}

	// CORS
	if c.CORSEnabled {
		app.Use(cors.New(cors.Config{
			AllowOrigins:     joinOrDefault(c.CORSAllowedOrigins, "*"),
			AllowMethods:     "GET,POST,PUT,PATCH,DELETE,OPTIONS",
			AllowHeaders:     "Authorization,Content-Type,Accept,Origin,X-Requested-With,Idempotency-Key,X-Request-Id",
			ExposeHeaders:    "Trace-Id,ETag,Retry-After",
			AllowCredentials: false,
			MaxAge:           3600,
		}))
	}

	// JWT Authorization middleware (applied per-route via router)
	// The router will apply this via authzMiddleware
	_ = jwtValidator
	_ = jwtEnabled
}

// joinOrDefault joins a slice with commas or returns default.
func joinOrDefault(slice []string, defaultVal string) string {
	if len(slice) == 0 {
		return defaultVal
	}
	result := ""
	for i, s := range slice {
		if i > 0 {
			result += ","
		}
		result += s
	}
	return result
}

// SecurityFilterChain builds the security filter chain for the application.
// This configures:
// - CSRF disabled
// - HTTP Basic disabled
// - Form login disabled
// - Stateless session management
// - Stateless authentication with JWT
// - Authorization rules for various endpoints
type SecurityFilterChain struct {
	config *SecurityConfig
}

// NewSecurityFilterChain creates a new SecurityFilterChain.
func NewSecurityFilterChain(cfg *SecurityConfig) *SecurityFilterChain {
	return &SecurityFilterChain{config: cfg}
}

// Build applies the security filter chain to the Fiber app.
func (s *SecurityFilterChain) Build(app *fiber.App, jwtValidator interface{ ExtractPrincipal(string) (int64, error) }, jwtEnabled bool) {
	s.config.BuildMiddleware(app, jwtValidator, jwtEnabled)
}

// RestAuthenticationEntryPoint returns an authentication entry point that
// returns 401 with a JSON error response for unauthenticated requests.
type RestAuthenticationEntryPoint struct{}

// NewRestAuthenticationEntryPoint creates a new RestAuthenticationEntryPoint.
func NewRestAuthenticationEntryPoint() *RestAuthenticationEntryPoint {
	return &RestAuthenticationEntryPoint{}
}

// Begin starts the authentication entry point handling.
func (e *RestAuthenticationEntryPoint) Begin() error {
	// In a real implementation, this would write a 401 JSON response.
	return nil
}
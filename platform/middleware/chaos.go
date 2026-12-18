package middleware

import (
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
)

// APIVersionConfig holds configuration for API versioning middleware.
type APIVersionConfig struct {
	// CurrentAPIVersion is the latest supported API version (e.g., "v1", "v2").
	CurrentAPIVersion string
	// DeprecatedVersions lists versions that are deprecated but still supported.
	DeprecatedVersions map[string]DeprecationInfo
	// UnsupportedVersions lists versions that return 410 Gone.
	UnsupportedVersions []string
	// HeaderName is the header used to specify the API version (default: "API-Version").
	HeaderName string
	// DeprecationHeader is the header name for deprecation warnings (default: "Deprecation").
	DeprecationHeader string
	// SunsetHeader is the header name for sunset date (default: "Sunset").
	SunsetHeader string
}

// DeprecationInfo contains deprecation details for an API version.
type DeprecationInfo struct {
	SunsetDate  string    // RFC 7231 sunset date string
	RemovalDate string    // When the version will be removed
	Link        string    // Link to migration guide
}

// APIVersioningMiddleware returns a Fiber middleware that handles API versioning.
// It adds deprecation headers for deprecated versions and returns 410 for
// unsupported versions.
func APIVersioningMiddleware(cfg APIVersionConfig) fiber.Handler {
	if cfg.HeaderName == "" {
		cfg.HeaderName = "API-Version"
	}
	if cfg.DeprecationHeader == "" {
		cfg.DeprecationHeader = "Deprecation"
	}
	if cfg.SunsetHeader == "" {
		cfg.SunsetHeader = "Sunset"
	}

	return func(c *fiber.Ctx) error {
		version := c.Get(cfg.HeaderName)
		if version == "" {
			version = cfg.CurrentAPIVersion
		}

		// Check if version is unsupported
		for _, uv := range cfg.UnsupportedVersions {
			if version == uv {
				c.Set(cfg.DeprecationHeader, fmt.Sprintf("%s; sunset=%s", version, "Thu, 01 Jan 1970 00:00:00 GMT"))
				return c.Status(fiber.StatusGone).JSON(fiber.Map{
					"error":   "API_VERSION_UNSUPPORTED",
					"message": fmt.Sprintf("API version %s is no longer supported", version),
					"current": cfg.CurrentAPIVersion,
				})
			}
		}

		// Check if version is deprecated
		if di, ok := cfg.DeprecatedVersions[version]; ok {
			c.Set(cfg.DeprecationHeader, fmt.Sprintf("%s", version))
			if di.SunsetDate != "" {
				c.Set(cfg.SunsetHeader, di.SunsetDate)
			}
			if di.Link != "" {
				c.Set("Link", fmt.Sprintf("<%s>; rel=\"deprecation\"", di.Link))
			}
		}

		// Set current version header
		c.Set("API-Current-Version", cfg.CurrentAPIVersion)

		return c.Next()
	}
}

// ChaosConfig holds configuration for chaos engineering middleware.
type ChaosConfig struct {
	// LatencyMs adds artificial latency in milliseconds (0 = disabled).
	LatencyMs int
	// ErrorRate is the probability of returning an error (0.0 to 1.0).
	ErrorRate float64
	// ErrorStatus is the HTTP status code to return on injected errors.
	ErrorStatus int
	// LatencyJitterMs adds random jitter to the latency (0 = no jitter).
	LatencyJitterMs int
	// SkipPaths excludes paths from chaos injection.
	SkipPaths map[string]bool
	// Seed for deterministic chaos (0 = random).
	Seed int64
}

// ChaosMiddleware returns a Fiber middleware that injects faults for chaos
// engineering testing. It can add artificial latency and return injected errors.
func ChaosMiddleware(cfg ChaosConfig) fiber.Handler {
	if cfg.ErrorStatus == 0 {
		cfg.ErrorStatus = fiber.StatusInternalServerError
	}
	rng := rand.New(rand.NewSource(cfg.Seed))

	return func(c *fiber.Ctx) error {
		// Skip excluded paths
		if cfg.skipPath(c.Path()) {
			return c.Next()
		}

		// Inject error
		if cfg.ErrorRate > 0 && rng.Float64() < cfg.ErrorRate {
			return c.Status(cfg.ErrorStatus).JSON(fiber.Map{
				"error":   "CHAOS_INJECTED_ERROR",
				"message": "chaos engineering fault injection",
			})
		}

		// Inject latency
		if cfg.LatencyMs > 0 {
			latency := time.Duration(cfg.LatencyMs) * time.Millisecond
			if cfg.LatencyJitterMs > 0 {
				jitter := time.Duration(rng.Intn(cfg.LatencyJitterMs)) * time.Millisecond
				latency += jitter
			}
			time.Sleep(latency)
		}

		return c.Next()
	}
}

func (c *ChaosConfig) skipPath(path string) bool {
	if c.SkipPaths == nil {
		return false
	}
	if c.SkipPaths[path] {
		return true
	}
	// Check prefix matches
	for skipPath := range c.SkipPaths {
		if strings.HasPrefix(path, skipPath) {
			return true
		}
	}
	return false
}
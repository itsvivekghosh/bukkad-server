package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
)

// APIVersionConfig configures API version detection
type APIVersionConfig struct {
	// Header name to extract version from (e.g., "X-API-Version", "Accept-Version")
	HeaderName string
	// Query parameter name to extract version from (e.g., "version", "v")
	QueryParam string
	// URL prefix to extract version from (e.g., "/v1/", "/api/v")
	URLPrefix string
	// Default version if none detected
	DefaultVersion string
	// Supported versions
	SupportedVersions []string
}

// APIVersionMiddleware detects and sets the API version in the context
func APIVersionMiddleware(cfg APIVersionConfig) gin.HandlerFunc {
	if cfg.DefaultVersion == "" {
		cfg.DefaultVersion = "v1"
	}

	return func(c *gin.Context) {
		version := cfg.DefaultVersion

		// 1. Check header
		if cfg.HeaderName != "" {
			if v := c.GetHeader(cfg.HeaderName); v != "" {
				version = v
			}
		}

		// 2. Check query parameter
		if cfg.QueryParam != "" && version == cfg.DefaultVersion {
			if v := c.Query(cfg.QueryParam); v != "" {
				version = v
			}
		}

		// 3. Check URL prefix
		if cfg.URLPrefix != "" && version == cfg.DefaultVersion {
			for _, prefix := range strings.Split(cfg.URLPrefix, ",") {
				prefix = strings.TrimSpace(prefix)
				if strings.HasPrefix(c.Request.URL.Path, prefix) {
					// Extract version from path
					remaining := strings.TrimPrefix(c.Request.URL.Path, prefix)
					if idx := strings.Index(remaining, "/"); idx > 0 {
						version = prefix + remaining[:idx]
					} else {
						version = prefix + remaining
					}
					break
				}
			}
		}

		// Validate version
		if len(cfg.SupportedVersions) > 0 {
			valid := false
			for _, v := range cfg.SupportedVersions {
				if v == version {
					valid = true
					break
				}
			}
			if !valid {
				c.AbortWithStatusJSON(400, gin.H{
					"error":   "Unsupported API version",
					"version": version,
				})
				return
			}
		}

		// Set version in context and header
		c.Set("api_version", version)
		c.Header("X-API-Version", version)
		c.Next()
	}
}
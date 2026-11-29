package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// ValidationConfig configures request validation
type ValidationConfig struct {
	// Maximum request body size
	MaxBodySize int64
	// Allowed content types
	AllowedContentTypes []string
	// Required headers
	RequiredHeaders []string
	// Blocked user agents
	BlockedUserAgents []string
	// Allowed HTTP methods per path
	AllowedMethods map[string][]string
	// Paths to skip validation
	SkipPaths []string
}

// RequestValidationMiddleware validates incoming requests
func RequestValidationMiddleware(cfg ValidationConfig) gin.HandlerFunc {
	if cfg.MaxBodySize <= 0 {
		cfg.MaxBodySize = 10 * 1024 * 1024 // 10MB default
	}

	return func(c *gin.Context) {
		// Skip validation for configured paths
		for _, path := range cfg.SkipPaths {
			if strings.HasPrefix(c.Request.URL.Path, path) {
				c.Next()
				return
			}
		}

		// Check content length
		if c.Request.ContentLength > cfg.MaxBodySize {
			c.AbortWithStatusJSON(http.StatusRequestEntityTooLarge, gin.H{
				"error":   "Request body too large",
				"code":    "PAYLOAD_TOO_LARGE",
				"message": "Request body exceeds maximum allowed size",
			})
			return
		}

		// Check content type
		if len(cfg.AllowedContentTypes) > 0 {
			contentType := c.GetHeader("Content-Type")
			if contentType != "" {
				allowed := false
				for _, ct := range cfg.AllowedContentTypes {
					if strings.HasPrefix(contentType, ct) {
						allowed = true
						break
					}
				}
				if !allowed {
					c.AbortWithStatusJSON(http.StatusUnsupportedMediaType, gin.H{
						"error":   "Unsupported media type",
						"code":    "UNSUPPORTED_MEDIA_TYPE",
						"message": "Content-Type not allowed",
					})
					return
				}
			}
		}

		// Check required headers
		for _, header := range cfg.RequiredHeaders {
			if c.GetHeader(header) == "" {
				c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
					"error":   "Missing required header",
					"code":    "MISSING_HEADER",
					"message": "Required header " + header + " is missing",
				})
				return
			}
		}

		// Check user agent
		userAgent := c.GetHeader("User-Agent")
		for _, blocked := range cfg.BlockedUserAgents {
			if strings.Contains(strings.ToLower(userAgent), strings.ToLower(blocked)) {
				c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
					"error":   "Access denied",
					"code":    "BLOCKED_USER_AGENT",
					"message": "This user agent is not allowed",
				})
				return
			}
		}

		// Check allowed methods for path
		if allowedMethods, ok := cfg.AllowedMethods[c.Request.URL.Path]; ok {
			methodAllowed := false
			for _, method := range allowedMethods {
				if method == c.Request.Method {
					methodAllowed = true
					break
				}
			}
			if !methodAllowed {
				c.AbortWithStatusJSON(http.StatusMethodNotAllowed, gin.H{
					"error":   "Method not allowed",
					"code":    "METHOD_NOT_ALLOWED",
					"message": "HTTP method " + c.Request.Method + " not allowed for this path",
				})
				return
			}
		}

		c.Next()
	}
}
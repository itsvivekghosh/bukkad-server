package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// SecurityHeadersConfig configures the security headers added to every
// response. An empty value for a header disables that header.
type SecurityHeadersConfig struct {
	ContentTypeOptions      string
	FrameOptions            string
	StrictTransportSecurity string
	ContentSecurityPolicy   string
	ReferrerPolicy          string
	PermissionsPolicy       string
}

// SecurityHeadersWithConfig adds the configured security headers to responses.
// Unlike SecurityHeaders, each header can be individually configured or
// disabled by leaving it empty.
func SecurityHeadersWithConfig(cfg SecurityHeadersConfig) gin.HandlerFunc {
	headers := [][2]string{
		{"X-Content-Type-Options", cfg.ContentTypeOptions},
		{"X-Frame-Options", cfg.FrameOptions},
		{"Strict-Transport-Security", cfg.StrictTransportSecurity},
		{"Content-Security-Policy", cfg.ContentSecurityPolicy},
		{"Referrer-Policy", cfg.ReferrerPolicy},
		{"Permissions-Policy", cfg.PermissionsPolicy},
	}

	return func(c *gin.Context) {
		for _, h := range headers {
			if h[1] != "" {
				c.Header(h[0], h[1])
			}
		}
		c.Next()
	}
}

// BodySizeLimit rejects requests whose declared Content-Length exceeds
// maxBytes and wraps the body with a MaxBytesReader so chunked bodies that
// exceed the limit fail while being read.
func BodySizeLimit(maxBytes int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		if maxBytes > 0 {
			if c.Request.ContentLength > maxBytes {
				c.AbortWithStatusJSON(http.StatusRequestEntityTooLarge, gin.H{
					"status":  http.StatusRequestEntityTooLarge,
					"code":    "PAYLOAD_TOO_LARGE",
					"message": "request body exceeds size limit",
				})
				return
			}
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes)
		}
		c.Next()
	}
}

// SetUpstream records the upstream service name for the access log.
func SetUpstream(c *gin.Context, upstream string) {
	if upstream != "" {
		c.Set("upstream", upstream)
	}
}
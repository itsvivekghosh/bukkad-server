package middleware

import (
	"context"
	"encoding/json"
	"net"
	"strings"
	"time"

	"github.com/bhukkad/platform/logger"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// LoggingConfig holds configuration for the logging middleware
type LoggingConfig struct {
	Logger            *logger.Logger
	ServiceName       string
	SkipPaths         []string
	LogRequestBody    bool
	LogResponseBody   bool
	MaxBodySize       int
	SampleRate        float64 // 0.0 to 1.0, 1.0 = log all requests
	MaskRequestBody   bool    // Mask PII in request body
	MaskResponseBody  bool    // Mask PII in response body
	MaskHeaders       bool    // Mask sensitive headers
}

// DefaultLoggingConfig returns default logging configuration
func DefaultLoggingConfig(log *logger.Logger) LoggingConfig {
	return LoggingConfig{
		Logger:           log,
		ServiceName:      log.GetConfig().ServiceName,
		SkipPaths:        []string{"/health", "/health/live", "/health/ready", "/metrics", "/favicon.ico"},
		LogRequestBody:   false,
		LogResponseBody:  false,
		MaxBodySize:      1024 * 10, // 10KB
		SampleRate:       1.0,
		MaskRequestBody:  true,
		MaskResponseBody: true,
		MaskHeaders:      true,
	}
}

// LoggingMiddleware creates a middleware that logs HTTP requests with full context
func LoggingMiddleware(cfg LoggingConfig) fiber.Handler {
	if cfg.Logger == nil {
		panic("logger is required for LoggingMiddleware")
	}
	if cfg.ServiceName == "" {
		cfg.ServiceName = cfg.Logger.GetConfig().ServiceName
	}

	// Pre-compute skip paths for faster matching
	skipPathMap := make(map[string]bool)
	for _, p := range cfg.SkipPaths {
		skipPathMap[p] = true
	}

	return func(c *fiber.Ctx) error {
		// Check if path should be skipped
		path := c.Path()
		if skipPathMap[path] {
			return c.Next()
		}

		// Check skip path prefixes
		for _, skip := range cfg.SkipPaths {
			if strings.HasPrefix(path, skip) {
				return c.Next()
			}
		}

		// Sampling
		if cfg.SampleRate < 1.0 {
			// Simple deterministic sampling based on request ID
			reqID := c.Get("X-Request-ID")
			if reqID == "" {
				reqID = c.IP() + path
			}
			if !shouldSample(reqID, cfg.SampleRate) {
				return c.Next()
			}
		}

		start := time.Now()

		// Extract or generate request ID
		requestID := c.Get("X-Request-ID")
		if requestID == "" {
			requestID = uuid.NewString()
			c.Set("X-Request-ID", requestID)
		}

		// Extract trace ID
		traceID := c.Get("X-Trace-ID")
		if traceID == "" {
			traceID = traceIDFromTraceparent(c.Get("Traceparent"))
		}
		if traceID == "" {
			traceID = uuid.NewString()
		}
		c.Set("X-Trace-ID", traceID)

		// Extract span ID
		spanID := c.Get("X-Span-ID")
		if spanID == "" {
			spanID = uuid.NewString()[:16]
		}
		c.Set("X-Span-ID", spanID)

		// Get client IP (handles proxies)
		clientIP := getClientIP(c)

		// Get server IP
		serverIP := cfg.Logger.GetConfig().ServerIP
		if serverIP == "" || serverIP == "unknown" {
			serverIP = getServerIP()
		}

		// Build enriched context
		ctx := c.UserContext()
		if ctx == nil {
			ctx = context.Background()
		}
		ctx = logger.SetRequestID(ctx, requestID)
		ctx = logger.SetTraceID(ctx, traceID)
		ctx = logger.SetCorrelationID(ctx, requestID)
		ctx = logger.SetService(ctx, cfg.ServiceName)
		ctx = logger.SetOperation(ctx, c.Method()+" "+path)
		ctx = logger.SetClientIP(ctx, clientIP)
		ctx = logger.SetUserID(ctx, c.Get("X-User-ID"))
		ctx = logger.SetTenantID(ctx, c.Get("X-Tenant-ID"))

		// Create HTTP monitoring context
		hm := &logger.HTTPMonitoringContext{
			HTTPVersion:     "HTTP/1.1", // Fiber doesn't expose HTTP/2 easily
			HTTPMethod:      c.Method(),
			HTTPPath:        path,
			HTTPRoute:       c.Route().Path,
			HTTPQueryParams: formatQueryParams(c.Queries()),
			RequestSizeBytes: int64(len(c.Body())),
			ClientIP:        clientIP,
			UserAgent:       c.Get("User-Agent"),
			Referer:         c.Get("Referer"),
			Protocol:        "HTTP/1.1",
			AuthType:        detectAuthType(c),
			TLSVersion:      getTLSVersion(c),
		}
		ctx = logger.SetHTTPMonitoring(ctx, hm)
		
		c.SetUserContext(ctx)

		// Store request start time
		c.Locals("request_start_time", start)
		c.Locals("request_id", requestID)
		c.Locals("trace_id", traceID)
		c.Locals("span_id", spanID)
		c.Locals("client_ip", clientIP)
		c.Locals("server_ip", serverIP)

		// Capture and mask request body if configured
		var reqBody []byte
		var reqBodyMasked any
		if cfg.LogRequestBody && len(c.Body()) > 0 && len(c.Body()) <= cfg.MaxBodySize {
			reqBody = append([]byte(nil), c.Body()...)
			reqBodyMasked = maskBody(reqBody, cfg.MaskRequestBody, cfg.Logger.GetPIIMasker())
		}

		// Capture request headers (masked)
		reqHeaders := captureHeaders(c, cfg.MaskHeaders)

		// Log request start
		reqLog := logger.FromContext(ctx, cfg.Logger)
		reqLog.InfoContext(ctx, "http_request_started",
			"http_method", c.Method(),
			"http_path", path,
			"http_route", c.Route().Path,
			"http_query_params", c.Queries(),
			"http_content_type", c.Get("Content-Type"),
			"http_content_length", len(c.Body()),
			"http_user_agent", c.Get("User-Agent"),
			"http_referer", c.Get("Referer"),
			"http_headers", reqHeaders,
			"http_request_body", reqBodyMasked,
		)

		// Execute next handler
		err := c.Next()

		// Calculate latency
		latency := time.Since(start)
		statusCode := c.Response().StatusCode()

		// Capture and mask response body if configured
		var respBody []byte
		var respBodyMasked any
		if cfg.LogResponseBody && len(c.Response().Body()) > 0 && len(c.Response().Body()) <= cfg.MaxBodySize {
			respBody = append([]byte(nil), c.Response().Body()...)
			respBodyMasked = maskBody(respBody, cfg.MaskResponseBody, cfg.Logger.GetPIIMasker())
		}

		// Capture response headers (masked)
		respHeaders := captureResponseHeaders(c, cfg.MaskHeaders)

		// Determine log level based on status code
		var logLevel string
		var logFunc func(context.Context, string, ...any)
		if statusCode >= 500 {
			logLevel = "error"
			logFunc = reqLog.ErrorContext
		} else if statusCode >= 400 {
			logLevel = "warn"
			logFunc = reqLog.WarnContext
		} else {
			logLevel = "info"
			logFunc = reqLog.InfoContext
		}

		// Log request completion
		logFields := []any{
			"http_method", c.Method(),
			"http_path", path,
			"http_route", c.Route().Path,
			"http_status_code", statusCode,
			"http_latency_ms", latency.Milliseconds(),
			"http_latency_ns", latency.Nanoseconds(),
			"http_response_size_bytes", len(c.Response().Body()),
			"http_log_level", logLevel,
			"http_response_headers", respHeaders,
			"http_response_body", respBodyMasked,
		}

		if err != nil {
			logFields = append(logFields, "error", err.Error())
			// Use structured error logging
			reqLog.ErrorWithStack(ctx, "http_request_failed", err, logFields...)
			return err
		}

		logFunc(ctx, "http_request_completed", logFields...)

		return err
	}
}

// maskBody masks PII in request/response body
func maskBody(body []byte, mask bool, piiMasker *logger.PIIMasker) any {
	if len(body) == 0 {
		return nil
	}

	// Try to parse as JSON first
	var jsonData any
	if err := json.Unmarshal(body, &jsonData); err == nil {
		if mask && piiMasker != nil {
			return piiMasker.MaskValue(jsonData)
		}
		return jsonData
	}

	// If not JSON, return as string (masked if enabled)
	bodyStr := string(body)
	if mask && piiMasker != nil {
		return piiMasker.MaskString(bodyStr)
	}
	return bodyStr
}

// captureHeaders captures request headers with optional masking
func captureHeaders(c *fiber.Ctx, mask bool) map[string]string {
	headers := make(map[string]string)
	sensitiveHeaders := map[string]bool{
		"authorization":        true,
		"cookie":               true,
		"set-cookie":           true,
		"x-api-key":            true,
		"x-auth-token":         true,
		"x-access-token":       true,
		"x-refresh-token":      true,
		"proxy-authorization":  true,
		"www-authenticate":     true,
	}

	c.Request().Header.VisitAll(func(key, value []byte) {
		k := string(key)
		v := string(value)
		if mask && sensitiveHeaders[strings.ToLower(k)] {
			headers[k] = "***MASKED***"
		} else {
			headers[k] = v
		}
	})
	return headers
}

// captureResponseHeaders captures response headers with optional masking
func captureResponseHeaders(c *fiber.Ctx, mask bool) map[string]string {
	headers := make(map[string]string)
	sensitiveHeaders := map[string]bool{
		"set-cookie":      true,
		"www-authenticate": true,
	}

	c.Response().Header.VisitAll(func(key, value []byte) {
		k := string(key)
		v := string(value)
		if mask && sensitiveHeaders[strings.ToLower(k)] {
			headers[k] = "***MASKED***"
		} else {
			headers[k] = v
		}
	})
	return headers
}

// shouldSample determines if a request should be sampled based on hash
func shouldSample(key string, rate float64) bool {
	if rate <= 0 {
		return false
	}
	if rate >= 1.0 {
		return true
	}
	// Simple FNV-1a hash for deterministic sampling
	h := fnv32a(key)
	return float64(h%10000)/10000.0 < rate
}

func fnv32a(s string) uint32 {
	const (
		offset32 = 2166136261
		prime32  = 16777619
	)
	hash := uint32(offset32)
	for i := 0; i < len(s); i++ {
		hash ^= uint32(s[i])
		hash *= prime32
	}
	return hash
}

// getClientIP extracts the real client IP considering proxies
func getClientIP(c *fiber.Ctx) string {
	// Check X-Forwarded-For header (standard for proxies)
	if xff := c.Get("X-Forwarded-For"); xff != "" {
		// X-Forwarded-For can contain multiple IPs, first is the original client
		ips := strings.Split(xff, ",")
		if len(ips) > 0 {
			return strings.TrimSpace(ips[0])
		}
	}

	// Check X-Real-IP header (nginx)
	if xri := c.Get("X-Real-IP"); xri != "" {
		return xri
	}

	// Check CF-Connecting-IP (Cloudflare)
	if cfip := c.Get("CF-Connecting-IP"); cfip != "" {
		return cfip
	}

	// Check True-Client-IP (Akamai/Cloudflare)
	if tcip := c.Get("True-Client-IP"); tcip != "" {
		return tcip
	}

	// Fall back to Fiber's IP method
	return c.IP()
}

// getServerIP attempts to determine the server's IP address
func getServerIP() string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return "unknown"
	}
	for _, addr := range addrs {
		if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
			if ipnet.IP.To4() != nil {
				return ipnet.IP.String()
			}
		}
	}
	return "unknown"
}

// QueryMetricsMiddleware adds query metrics to context for database operations
func QueryMetricsMiddleware(log *logger.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// This middleware provides a helper to track query metrics
		// Actual metrics are recorded by the GORM plugin
		return c.Next()
	}
}

// RequestContextKeys returns the standard context keys used by this middleware
func RequestContextKeys() map[string]string {
	return map[string]string{
		"request_id":   "request_id",
		"trace_id":     "trace_id",
		"span_id":      "span_id",
		"client_ip":    "client_ip",
		"server_ip":    "server_ip",
		"service_name": "service_name",
		"namespace":    "namespace",
		"user_id":      "user_id",
		"tenant_id":    "tenant_id",
	}
}

// formatQueryParams formats query parameters for logging
func formatQueryParams(params map[string]string) string {
	if len(params) == 0 {
		return ""
	}
	var parts []string
	for k, v := range params {
		parts = append(parts, k+"="+v)
	}
	return strings.Join(parts, "&")
}

// detectAuthType detects the authentication type from the request
func detectAuthType(c *fiber.Ctx) string {
	auth := c.Get("Authorization")
	if auth == "" {
		return "none"
	}
	if strings.HasPrefix(auth, "Bearer ") {
		return "bearer"
	}
	if strings.HasPrefix(auth, "Basic ") {
		return "basic"
	}
	if strings.HasPrefix(auth, "ApiKey ") || strings.HasPrefix(auth, "APIKey ") {
		return "apikey"
	}
	if strings.HasPrefix(auth, "OAuth ") {
		return "oauth"
	}
	return "custom"
}

// getTLSVersion extracts TLS version from the request
func getTLSVersion(c *fiber.Ctx) string {
	// Fiber doesn't directly expose TLS version, but we can check if it's HTTPS
	if c.Protocol() == "https" {
		return "TLS 1.2+" // Best guess for modern Go servers
	}
	return ""
}
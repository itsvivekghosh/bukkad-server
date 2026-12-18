package logger

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// HTTPClientLogger provides structured logging for outbound HTTP requests
type HTTPClientLogger struct {
	logger         *Logger
	serviceName    string
	logRequestBody  bool
	logResponseBody bool
	maxBodySize     int
	maskHeaders     bool
	maskBody        bool
}

// HTTPClientLoggerConfig holds configuration for HTTP client logging
type HTTPClientLoggerConfig struct {
	Logger          *Logger
	ServiceName     string
	LogRequestBody  bool
	LogResponseBody bool
	MaxBodySize     int
	MaskHeaders     bool
	MaskBody        bool
}

// DefaultHTTPClientLoggerConfig returns default configuration
func DefaultHTTPClientLoggerConfig(log *Logger) HTTPClientLoggerConfig {
	return HTTPClientLoggerConfig{
		Logger:          log,
		ServiceName:     log.GetConfig().ServiceName,
		LogRequestBody:  false,
		LogResponseBody: false,
		MaxBodySize:     1024 * 10, // 10KB
		MaskHeaders:     true,
		MaskBody:        true,
	}
}

// NewHTTPClientLogger creates a new HTTP client logger
func NewHTTPClientLogger(config HTTPClientLoggerConfig) *HTTPClientLogger {
	return &HTTPClientLogger{
		logger:          config.Logger,
		serviceName:     config.ServiceName,
		logRequestBody:  config.LogRequestBody,
		logResponseBody: config.LogResponseBody,
		maxBodySize:     config.MaxBodySize,
		maskHeaders:     config.MaskHeaders,
		maskBody:        config.MaskBody,
	}
}

// RoundTripFunc is the function signature for HTTP round trip
type RoundTripFunc func(req *http.Request) (*http.Response, error)

// RoundTrip logs the HTTP request and response
func (c *HTTPClientLogger) RoundTrip(req *http.Request) (*http.Response, error) {
	
	// Generate request ID if not present
	requestID := req.Header.Get("X-Request-ID")
	if requestID == "" {
		requestID = generateRequestID()
		req.Header.Set("X-Request-ID", requestID)
	}
	
	// Extract trace ID
	traceID := req.Header.Get("X-Trace-ID")
	if traceID == "" {
		traceID = req.Header.Get("Traceparent")
		if traceID != "" {
			// Extract trace ID from traceparent header
			parts := strings.Split(traceID, "-")
			if len(parts) >= 2 {
				traceID = parts[1]
			}
		}
	}
	if traceID == "" {
		traceID = generateRequestID()
		req.Header.Set("X-Trace-ID", traceID)
	}
	
	// Build context
	ctx := req.Context()
	ctx = SetRequestID(ctx, requestID)
	ctx = SetTraceID(ctx, traceID)
	ctx = SetComponent(ctx, "ext")
	ctx = SetOperation(ctx, "http_client_"+req.Method)
	
	// Capture request body if configured
	var reqBody []byte
	var reqBodyMasked interface{}
	if c.logRequestBody && req.Body != nil {
		reqBody, _ = io.ReadAll(req.Body)
		req.Body = io.NopCloser(strings.NewReader(string(reqBody)))
		if len(reqBody) <= c.maxBodySize {
			if c.maskBody && c.logger.GetPIIMasker() != nil {
				reqBodyMasked = c.logger.GetPIIMasker().MaskString(string(reqBody))
			} else {
				reqBodyMasked = string(reqBody)
			}
		}
	}
	
	// Capture request headers
	reqHeaders := c.captureHeaders(req.Header)
	
	// Log request start
	logFields := map[string]any{
		"http_method":       req.Method,
		"http_url":          req.URL.String(),
		"http_host":         req.URL.Host,
		"http_path":         req.URL.Path,
		"http_query_params": req.URL.Query(),
		"http_headers":      reqHeaders,
		"http_request_body": reqBodyMasked,
		"http_content_type": req.Header.Get("Content-Type"),
		"http_content_length": req.ContentLength,
	}
	
	ctx = SetRequestID(ctx, requestID)
	ctx = SetTraceID(ctx, traceID)
	ctx = SetOperation(ctx, "http_client_"+req.Method)
	c.logger.InfoContext(ctx, "http_client_request_started", logFields)
	
	// Create custom transport that logs response
	transport := &loggingTransport{
		base:           http.DefaultTransport,
		logger:         c.logger,
		ctx:            ctx,
		requestID:      requestID,
		traceID:        traceID,
		start:          time.Now(),
		logResponseBody: c.logResponseBody,
		maxBodySize:     c.maxBodySize,
		maskHeaders:     c.maskHeaders,
		maskBody:        c.maskBody,
		piiMasker:       c.logger.GetPIIMasker(),
	}
	
	client := &http.Client{Transport: transport}
	resp, err := client.Do(req)
	
	if err != nil {
		latency := time.Since(time.Now())
		c.logger.ErrorContext(ctx, "http_client_request_failed",
			"http_method", req.Method,
			"http_url", req.URL.String(),
			"http_latency_ms", latency.Milliseconds(),
			"error", err.Error(),
		)
		return nil, err
	}
	
	return resp, nil
}

// loggingTransport wraps an http.RoundTripper to log responses
type loggingTransport struct {
	base           http.RoundTripper
	logger         *Logger
	ctx            context.Context
	requestID      string
	traceID        string
	start          time.Time
	logResponseBody bool
	maxBodySize     int
	maskHeaders     bool
	maskBody        bool
	piiMasker       *PIIMasker
}

func (t *loggingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	
	resp, err := t.base.RoundTrip(req)
	latency := time.Since(t.start)
	
	ctx := t.ctx
	ctx = SetRequestID(ctx, t.requestID)
	ctx = SetTraceID(ctx, t.traceID)
	
	if err != nil {
		t.logger.ErrorContext(ctx, "http_client_request_failed",
			"http_method", req.Method,
			"http_url", req.URL.String(),
			"http_latency_ms", latency.Milliseconds(),
			"error", err.Error(),
		)
		return nil, err
	}
	
	// Capture response headers
	respHeaders := captureResponseHeaders(resp.Header, t.maskHeaders)
	
	// Capture response body if configured
	var respBody []byte
	var respBodyMasked interface{}
	if t.logResponseBody && resp.Body != nil {
		respBody, _ = io.ReadAll(resp.Body)
		resp.Body = io.NopCloser(strings.NewReader(string(respBody)))
		if len(respBody) <= t.maxBodySize {
			if t.maskBody && t.piiMasker != nil {
				respBodyMasked = t.piiMasker.MaskString(string(respBody))
			} else {
				respBodyMasked = string(respBody)
			}
		}
	}
	
	// Determine log level based on status code
	var logLevel string
	if resp.StatusCode >= 500 {
		logLevel = "error"
	} else if resp.StatusCode >= 400 {
		logLevel = "warn"
	} else {
		logLevel = "info"
	}
	
	// Log response
	logFields := map[string]any{
		"http_method":        req.Method,
		"http_url":           req.URL.String(),
		"http_status_code":   resp.StatusCode,
		"http_latency_ms":    latency.Milliseconds(),
		"http_latency_ns":    latency.Nanoseconds(),
		"http_response_size": len(respBody),
		"http_log_level":     logLevel,
		"http_response_headers": respHeaders,
		"http_response_body":  respBodyMasked,
	}
	
	ctx = SetRequestID(ctx, t.requestID)
	ctx = SetTraceID(ctx, t.traceID)
	ctx = SetComponent(ctx, "ext")
	ctx = SetOperation(ctx, "http_client_"+req.Method)
	
	switch logLevel {
	case "error":
		t.logger.ErrorContext(ctx, "http_client_request_completed", logFields)
	case "warn":
		t.logger.WarnContext(ctx, "http_client_request_completed", logFields)
	default:
		t.logger.InfoContext(ctx, "http_client_request_completed", logFields)
	}
	
	return resp, nil
}

// captureHeaders captures request headers with optional masking
func (c *HTTPClientLogger) captureHeaders(headers http.Header) map[string]string {
	headersMap := make(map[string]string)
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
	
	for k, v := range headers {
		if len(v) > 0 {
			if c.maskHeaders && sensitiveHeaders[strings.ToLower(k)] {
				headersMap[k] = "***MASKED***"
			} else {
				headersMap[k] = v[0]
			}
		}
	}
	return headersMap
}

func captureResponseHeaders(headers http.Header, mask bool) map[string]string {
	headersMap := make(map[string]string)
	sensitiveHeaders := map[string]bool{
		"set-cookie":      true,
		"www-authenticate": true,
	}
	
	for k, v := range headers {
		if len(v) > 0 {
			if mask && sensitiveHeaders[strings.ToLower(k)] {
				headersMap[k] = "***MASKED***"
			} else {
				headersMap[k] = v[0]
			}
		}
	}
	return headersMap
}

func generateRequestID() string {
	return fmt.Sprintf("req-%d-%d", time.Now().UnixNano(), time.Now().Unix()%10000)
}
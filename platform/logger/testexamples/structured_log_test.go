package testexamples

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/bhukkad/platform/logger"
	"github.com/bhukkad/platform/middleware"
	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// captureStdout redirects os.Stdout and returns captured output
func captureStdout(fn func()) string {
	r, w, _ := os.Pipe()
	orig := os.Stdout
	os.Stdout = w
	
	fn()
	
	// Close writer to signal EOF
	_ = w.Close()
	
	// Read all data
	var buf strings.Builder
	tmp := make([]byte, 4096)
	for {
		n, err := r.Read(tmp)
		if n > 0 {
			buf.Write(tmp[:n])
		}
		if err != nil {
			break
		}
	}
	
	os.Stdout = orig
	return buf.String()
}

// splitJSONLines splits concatenated JSON objects into separate lines
func splitJSONLines(output string) []string {
	// Trim whitespace
	output = strings.TrimSpace(output)
	if output == "" {
		return []string{}
	}
	
	// If already has newlines, use them
	if strings.Contains(output, "\n") {
		lines := strings.Split(output, "\n")
		var result []string
		for _, line := range lines {
			line = strings.TrimSpace(line)
			if line != "" {
				result = append(result, line)
			}
		}
		return result
	}
	
	// Otherwise split by "}{" pattern (concatenated JSON objects)
	var result []string
	depth := 0
	start := 0
	inString := false
	escaped := false
	
	for i, ch := range output {
		if escaped {
			escaped = false
			continue
		}
		
		if ch == '\\' && inString {
			escaped = true
			continue
		}
		
		if ch == '"' {
			inString = !inString
			continue
		}
		
		if !inString {
			if ch == '{' {
				if depth == 0 {
					start = i
				}
				depth++
			} else if ch == '}' {
				depth--
				if depth == 0 {
					result = append(result, output[start:i+1])
				}
			}
		}
	}
	
	if len(result) == 0 {
		// Fallback: try simple split
		parts := strings.Split(output, "}{")
		for i, part := range parts {
			if i == 0 {
				part = part + "}"
			} else if i == len(parts)-1 {
				part = "{" + part
			} else {
				part = "{" + part + "}"
			}
			result = append(result, part)
		}
	}
	
	return result
}

func TestStructuredLogOutput_HTTPRequest(t *testing.T) {
	// Create test request
	req := httptest.NewRequest(http.MethodGet, "/api/v1/orders/123?detail=true", nil)
	req.Header.Set("X-Request-ID", "req-abc-123")
	req.Header.Set("X-Trace-ID", "trace-xyz-789")
	req.Header.Set("X-User-ID", "user-456")
	req.Header.Set("X-Tenant-ID", "tenant-789")
	req.Header.Set("User-Agent", "TestClient/1.0")
	req.Header.Set("X-Forwarded-For", "192.168.1.100, 10.0.0.1")

	// Execute request and capture logs (logger and app must be created inside captureStdout)
	output := captureStdout(func() {
		// Create logger with test config (inside capture to use redirected stdout)
		cfg := logger.Config{
			Level:       logger.LevelDebug,
			Format:      "json",
			Output:      "stdout",
			ServiceName: "order-service",
		}
		log := logger.New(cfg)

		// Create Fiber app with logging middleware
		app := fiber.New()
		app.Use(middleware.LoggingMiddleware(middleware.DefaultLoggingConfig(log)))

		app.Get("/api/v1/orders/:id", func(c *fiber.Ctx) error {
			return c.JSON(fiber.Map{
				"id":     c.Params("id"),
				"status": "confirmed",
				"total":  29.99,
			})
		})

		_, _ = app.Test(req, -1)
	})

	// Parse and validate log entries - split by "}{" pattern for concatenated JSON
	lines := splitJSONLines(output)
	require.GreaterOrEqual(t, len(lines), 2, "should have at least request start and completion logs")

	// Parse first log (request started)
	var startLog map[string]any
	err := json.Unmarshal([]byte(lines[0]), &startLog)
	require.NoError(t, err)

	// Verify network context fields
	assert.Equal(t, "com.bhukkad.order-service.service", startLog["namespace"])
	assert.Equal(t, "order-service", startLog["service_name"])
	assert.NotEmpty(t, startLog["server_ip"])
	assert.Equal(t, "192.168.1.100", startLog["client_ip"])

	// Verify HTTP context fields
	assert.Equal(t, "GET", startLog["http_method"])
	assert.Equal(t, "/api/v1/orders/123", startLog["http_path"])
	assert.Equal(t, "req-abc-123", startLog["request_id"])
	assert.Equal(t, "trace-xyz-789", startLog["trace_id"])
	assert.Equal(t, "user-456", startLog["user_id"])
	assert.Equal(t, "tenant-789", startLog["tenant_id"])

	// Verify severity field
	assert.Equal(t, "INFO", startLog["severity"])

	// Parse second log (request completed)
	var completeLog map[string]any
	err = json.Unmarshal([]byte(lines[1]), &completeLog)
	require.NoError(t, err)

	// Verify completion fields
	assert.Equal(t, float64(200), completeLog["http_status_code"])
	assert.Contains(t, completeLog, "http_latency_ms")
	assert.Contains(t, completeLog, "http_latency_ns")
	assert.Contains(t, completeLog, "http_response_size_bytes")
	assert.Equal(t, "info", completeLog["http_log_level"])
	assert.Equal(t, "INFO", completeLog["severity"])

	// Print example output for documentation
	fmt.Println("\n=== Example HTTP Request Start Log ===")
	prettyJSON, _ := json.MarshalIndent(startLog, "", "  ")
	fmt.Println(string(prettyJSON))

	fmt.Println("\n=== Example HTTP Request Complete Log ===")
	prettyJSON, _ = json.MarshalIndent(completeLog, "", "  ")
	fmt.Println(string(prettyJSON))
}

func TestStructuredLogOutput_SQLQuery(t *testing.T) {
	// Create a context with query metrics
	ctx := context.Background()
	ctx = logger.SetTraceID(ctx, "trace-sql-123")
	ctx = logger.SetRequestID(ctx, "req-sql-456")
	ctx = logger.SetService(ctx, "catalog-service")
	ctx = logger.SetOperation(ctx, "GetProductByID")
	ctx = logger.SetClientIP(ctx, "10.0.0.50")

	// Simulate query metrics
	qm := &logger.QueryMetrics{
		QueryConnectTime: 2.5,
		QueryTotalTime:   45.3,
		MaskingTime:      0.12,
		SQLHash:          "a1b2c3d4",
		Summary:          "SELECT * FROM products WHERE id = ? AND tenant_id = ? [params: 2]",
	}
	ctx = logger.SetQueryMetrics(ctx, qm)

	// Capture log output (logger must be created inside captureStdout)
	output := captureStdout(func() {
		// Create logger with test config
		cfg := logger.Config{
			Level:       logger.LevelDebug,
			Format:      "json",
			Output:      "stdout",
			ServiceName: "catalog-service",
		}
		log := logger.New(cfg)

		log.InfoContext(ctx, "sql_query_executed",
			"query_type", "SELECT",
			"table", "products",
			"rows_affected", 1,
			"query_total_time_ms", qm.QueryTotalTime,
			"query_connect_time_ms", qm.QueryConnectTime,
			"masking_time_ms", qm.MaskingTime,
			"sql_hash", qm.SQLHash,
			"summary", qm.Summary,
		)
	})

	// Parse log
	lines := splitJSONLines(output)
	require.Len(t, lines, 1)

	var logEntry map[string]any
	err := json.Unmarshal([]byte(lines[0]), &logEntry)
	require.NoError(t, err)

	// Verify all required fields
	// Network context
	assert.Equal(t, "com.bhukkad.catalog-service.service", logEntry["namespace"])
	assert.Equal(t, "catalog-service", logEntry["service_name"])
	assert.NotEmpty(t, logEntry["server_ip"])
	assert.Equal(t, "10.0.0.50", logEntry["client_ip"])

	// Code context (file, line, function)
	assert.Contains(t, logEntry, "file_name")
	assert.Contains(t, logEntry, "line_number")
	assert.Contains(t, logEntry, "function_name")

	// Performance metrics
	assert.Equal(t, 2.5, logEntry["query_connect_time_ms"])
	assert.Equal(t, 45.3, logEntry["query_total_time_ms"])
	assert.Equal(t, 0.12, logEntry["masking_time_ms"])

	// Database/Query details
	assert.Equal(t, "a1b2c3d4", logEntry["sql_hash"])
	assert.Equal(t, "SELECT * FROM products WHERE id = ? AND tenant_id = ? [params: 2]", logEntry["summary"])

	// Log metadata
	assert.Equal(t, "INFO", logEntry["severity"])

	// Trace context
	assert.Equal(t, "trace-sql-123", logEntry["trace_id"])
	assert.Equal(t, "req-sql-456", logEntry["request_id"])

	// Print example output for documentation
	fmt.Println("\n=== Example SQL Query Log ===")
	prettyJSON, _ := json.MarshalIndent(logEntry, "", "  ")
	fmt.Println(string(prettyJSON))
}

func TestStructuredLogOutput_ErrorWithCodeContext(t *testing.T) {
	ctx := context.Background()
	ctx = logger.SetTraceID(ctx, "trace-err-123")
	ctx = logger.SetRequestID(ctx, "req-err-456")
	ctx = logger.SetService(ctx, "payment-service")
	ctx = logger.SetOperation(ctx, "ProcessPayment")
	ctx = logger.SetClientIP(ctx, "192.168.10.25")

	output := captureStdout(func() {
		cfg := logger.Config{
			Level:       logger.LevelDebug,
			Format:      "json",
			Output:      "stdout",
			ServiceName: "payment-service",
		}
		log := logger.New(cfg)

		log.ErrorContext(ctx, "payment_failed",
			"error", "insufficient_funds",
			"payment_id", "pay-789",
			"amount", 100.00,
			"currency", "USD",
		)
	})

	lines := splitJSONLines(output)
	require.Len(t, lines, 1)

	var logEntry map[string]any
	err := json.Unmarshal([]byte(lines[0]), &logEntry)
	require.NoError(t, err)

	// Verify error-specific fields
	assert.Equal(t, "payment_failed", logEntry["msg"])
	assert.Equal(t, "insufficient_funds", logEntry["error"])
	assert.Equal(t, "pay-789", logEntry["payment_id"])
	assert.Equal(t, 100.00, logEntry["amount"])

	// Verify all required metadata
	assert.Equal(t, "com.bhukkad.payment-service.service", logEntry["namespace"])
	assert.Equal(t, "payment-service", logEntry["service_name"])
	assert.NotEmpty(t, logEntry["server_ip"])
	assert.Equal(t, "192.168.10.25", logEntry["client_ip"])

	// Code context
	assert.Contains(t, logEntry, "file_name")
	assert.Contains(t, logEntry, "line_number")
	assert.Contains(t, logEntry, "function_name")

	// Severity
	assert.Equal(t, "ERROR", logEntry["severity"])

	fmt.Println("\n=== Example Error Log ===")
	prettyJSON, _ := json.MarshalIndent(logEntry, "", "  ")
	fmt.Println(string(prettyJSON))
}

func TestStructuredLogOutput_SlowQueryWarning(t *testing.T) {
	ctx := context.Background()
	ctx = logger.SetTraceID(ctx, "trace-slow-123")
	ctx = logger.SetRequestID(ctx, "req-slow-456")
	ctx = logger.SetService(ctx, "analytics-service")
	ctx = logger.SetOperation(ctx, "GenerateReport")
	ctx = logger.SetClientIP(ctx, "10.10.10.10")

	qm := &logger.QueryMetrics{
		QueryConnectTime: 5.2,
		QueryTotalTime:   2500.7, // Slow query > 1s
		MaskingTime:      0.45,
		SQLHash:          "f0e1d2c3",
		Summary:          "SELECT COUNT(*), SUM(amount) FROM orders WHERE created_at > ? GROUP BY tenant_id [params: 1]",
	}
	ctx = logger.SetQueryMetrics(ctx, qm)

	output := captureStdout(func() {
		cfg := logger.Config{
			Level:       logger.LevelDebug,
			Format:      "json",
			Output:      "stdout",
			ServiceName: "analytics-service",
		}
		log := logger.New(cfg)

		log.WarnContext(ctx, "sql_slow_query",
			"query_type", "SELECT",
			"table", "orders",
			"rows_affected", 10000,
			"query_total_time_ms", qm.QueryTotalTime,
			"query_connect_time_ms", qm.QueryConnectTime,
			"masking_time_ms", qm.MaskingTime,
			"sql_hash", qm.SQLHash,
			"summary", qm.Summary,
		)
	})

	lines := splitJSONLines(output)
	require.Len(t, lines, 1)

	var logEntry map[string]any
	err := json.Unmarshal([]byte(lines[0]), &logEntry)
	require.NoError(t, err)

	// Verify slow query fields
	assert.Equal(t, "sql_slow_query", logEntry["msg"])
	assert.Equal(t, 2500.7, logEntry["query_total_time_ms"])
	assert.Equal(t, "WARN", logEntry["severity"])
	assert.Equal(t, "com.bhukkad.analytics-service.service", logEntry["namespace"])

	fmt.Println("\n=== Example Slow Query Warning Log ===")
	prettyJSON, _ := json.MarshalIndent(logEntry, "", "  ")
	fmt.Println(string(prettyJSON))
}

func TestExampleJSONOutput(t *testing.T) {
	// This test prints a complete example of all log types for documentation
	t.Skip("Run manually to see example output")

	// Example 1: HTTP Request Log
	httpLog := map[string]any{
		"timestamp":          "2026-12-17T10:30:45.123Z",
		"level":              "INFO",
		"severity":           "INFO",
		"msg":                "http_request_completed",
		"method":             "POST",
		"path":               "/api/v1/orders",
		"route":              "/api/v1/orders",
		"status_code":        201,
		"latency_ms":         45,
		"latency_ns":         45234123,
		"response_size_bytes": 256,
		"request_id":         "req-abc-123-def",
		"trace_id":           "trace-xyz-789-uvw",
		"correlation_id":     "req-abc-123-def",
		"client_ip":          "192.168.1.100",
		"server_ip":          "10.0.1.50",
		"namespace":          "com.bhukkad.order-service.service",
		"service_name":       "order-service",
		"user_id":            "user-456",
		"tenant_id":          "tenant-789",
		"file_name":          "/workspace/services/order/internal/handler/order_handler.go",
		"line_number":        87,
		"function_name":      "github.com/bhukkad/order/internal/handler.(*OrderHandler).CreateOrder",
		"log_level":          "info",
	}

	// Example 2: SQL Query Log
	sqlLog := map[string]any{
		"timestamp":             "2026-12-17T10:30:45.168Z",
		"level":                 "DEBUG",
		"severity":              "DEBUG",
		"msg":                   "sql_query_executed",
		"query_type":            "SELECT",
		"table":                 "orders",
		"rows_affected":         1,
		"query_total_time_ms":   12.5,
		"query_connect_time_ms": 1.2,
		"masking_time_ms":       0.05,
		"sql_hash":              "a1b2c3d4",
		"summary":               "SELECT * FROM orders WHERE id = ? AND tenant_id = ? [params: 2]",
		"request_id":            "req-abc-123-def",
		"trace_id":              "trace-xyz-789-uvw",
		"client_ip":             "192.168.1.100",
		"server_ip":             "10.0.1.50",
		"namespace":             "com.bhukkad.order-service.service",
		"service_name":          "order-service",
		"file_name":             "/workspace/services/order/internal/repository/order_repo.go",
		"line_number":           42,
		"function_name":         "github.com/bhukkad/order/internal/repository.(*OrderRepo).GetByID",
	}

	// Example 3: Slow Query Warning
	slowLog := map[string]any{
		"timestamp":             "2026-12-17T10:30:46.001Z",
		"level":                 "WARN",
		"severity":              "WARN",
		"msg":                   "sql_slow_query",
		"query_type":            "SELECT",
		"table":                 "order_items",
		"rows_affected":         50000,
		"query_total_time_ms":   1523.7,
		"query_connect_time_ms": 3.1,
		"masking_time_ms":       0.23,
		"sql_hash":              "f0e1d2c3",
		"summary":               "SELECT * FROM order_items WHERE order_id IN (?) [params: 1]",
		"request_id":            "req-report-999",
		"trace_id":              "trace-report-888",
		"client_ip":             "10.10.10.10",
		"server_ip":             "10.0.1.50",
		"namespace":             "com.bhukkad.analytics-service.service",
		"service_name":          "analytics-service",
		"file_name":             "/workspace/services/analytics/internal/repository/report_repo.go",
		"line_number":           156,
		"function_name":         "github.com/bhukkad/analytics/internal/repository.(*ReportRepo).GetOrderItems",
	}

	// Example 4: Error Log
	errorLog := map[string]any{
		"timestamp":     "2026-12-17T10:30:47.001Z",
		"level":         "ERROR",
		"severity":      "ERROR",
		"msg":           "payment_failed",
		"error":         "insufficient_funds",
		"payment_id":    "pay-789",
		"amount":        100.00,
		"currency":      "USD",
		"request_id":    "req-pay-555",
		"trace_id":      "trace-pay-444",
		"client_ip":     "192.168.10.25",
		"server_ip":     "10.0.1.51",
		"namespace":     "com.bhukkad.payment-service.service",
		"service_name":  "payment-service",
		"file_name":     "/workspace/services/payment/internal/service/payment_service.go",
		"line_number":   203,
		"function_name": "github.com/bhukkad/payment/internal/service.(*PaymentService).ProcessPayment",
	}

	// Print all examples
	examples := []map[string]any{httpLog, sqlLog, slowLog, errorLog}
	titles := []string{
		"=== HTTP Request Complete Log ===",
		"=== SQL Query Log ===",
		"=== Slow Query Warning Log ===",
		"=== Error Log ===",
	}

	for i, ex := range examples {
		fmt.Println("\n" + titles[i])
		prettyJSON, _ := json.MarshalIndent(ex, "", "  ")
		fmt.Println(string(prettyJSON))
	}
}
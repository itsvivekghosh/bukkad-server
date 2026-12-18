package logger

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

// =============================================================================
// TRACE Level Usage Examples
// =============================================================================
//
// The TRACE level is the most verbose logging level, intended for detailed
// diagnostic information that is typically only enabled during deep debugging
// sessions or when investigating specific issues.
//
// When to use TRACE:
// - Detailed function entry/exit tracing
// - Variable value dumps during complex calculations
// - Protocol-level debugging (HTTP headers, SQL parameters, etc.)
// - State machine transitions
// - Cache/memory allocation tracing
// - Lock contention debugging
// - Protocol frame analysis
//
// When NOT to use TRACE:
// - Normal production operations (too verbose)
// - High-frequency code paths (performance impact)
// - Routine business logic logging (use DEBUG/INFO instead)
//
// Enabling TRACE:
// Set log level to "trace" in config or environment variable:
// LOG_LEVEL=trace
//
// Example TRACE log output:
//
// {
//   "timestamp": "2026-12-17T10:30:45.123456789Z",
//   "severity": "TRACE",
//   "msg": "function_entered",
//   "function_name": "github.com/bhukkad/order/internal/service.(*OrderService).CalculateTotal",
//   "file_name": "bhukkad/order/internal/service/order_service.go",
//   "line_number": 42,
//   "trace_id": "abc123",
//   "request_id": "req-456",
//   "namespace": "com.bhukkad.order-service.service",
//   "args": {"order_id": "ord-123", "user_id": "user-456"}
// }
//
// =============================================================================

// ExampleTraceUsage demonstrates how to use TRACE level logging
func ExampleTraceUsage() {
	// Create logger with TRACE level
	log := New(Config{
		Level:       LevelTrace,
		Format:      "json",
		Output:      "stdout",
		ServiceName: "example-service",
	})

	ctx := context.Background()
	ctx = SetRequestID(ctx, "req-trace-123")
	ctx = SetTraceID(ctx, "trace-abc-789")
	ctx = SetComponent(ctx, "trace_example")

	// Example 1: Function entry/exit tracing
	log.TraceContext(ctx, "function_entered",
		"function", "CalculateOrderTotal",
		"order_id", "ord-123",
		"user_id", "user-456",
	)

	// Example 2: Detailed variable tracing
	items := []map[string]any{
		{"product_id": "prod-1", "quantity": 2, "price": 29.99},
		{"product_id": "prod-2", "quantity": 1, "price": 49.99},
	}
	log.TraceContext(ctx, "processing_order_items",
		"order_id", "ord-123",
		"item_count", len(items),
		"items", items,
	)

	// Example 3: Protocol-level debugging
	log.TraceContext(ctx, "http_request_details",
		"method", "POST",
		"url", "https://api.payment.com/v1/charges",
		"headers", map[string]string{
			"Content-Type":  "application/json",
			"Authorization": "Bearer ***MASKED***",
		},
		"body", map[string]any{
			"amount":   10998,
			"currency": "USD",
			"source":   "tok_visa",
		},
	)

	// Example 4: State machine transitions
	log.TraceContext(ctx, "state_transition",
		"entity_type", "order",
		"entity_id", "ord-123",
		"from_state", "pending",
		"to_state", "confirmed",
		"trigger", "payment_confirmed",
	)

	// Example 5: Cache operation tracing
	log.TraceContext(ctx, "cache_operation",
		"operation", "get",
		"cache_type", "redis",
		"key", "order:ord-123",
		"hit", true,
		"latency_ns", 125000,
	)

	// Example 6: Lock contention tracing
	log.TraceContext(ctx, "lock_acquired",
		"lock_name", "order_lock:ord-123",
		"wait_time_ns", 5000000,
		"holder", "goroutine-42",
	)

	// Example 7: SQL query with full parameters
	log.TraceContext(ctx, "sql_query",
		"query", "SELECT * FROM orders WHERE user_id = ? AND status IN (?, ?) ORDER BY created_at DESC LIMIT ?",
		"params", []interface{}{"user-456", "pending", "confirmed", 20},
		"connection_id", "conn-789",
	)

	// Example function exit tracing
	log.TraceContext(ctx, "function_exited",
		"function", "CalculateOrderTotal",
		"duration_ns", 1250000,
		"return_value", map[string]any{
			"subtotal": 109.98,
			"tax":      8.80,
			"total":    118.78,
		},
	)
}

// TraceMiddleware demonstrates TRACE-level middleware for request tracing
func TraceMiddleware(log *Logger) func(ctx context.Context, next func(context.Context) error) error {
	return func(ctx context.Context, next func(context.Context) error) error {
		requestID := GetRequestID(ctx)
		if requestID == "" {
			requestID = fmt.Sprintf("req-%d", time.Now().UnixNano())
			ctx = SetRequestID(ctx, requestID)
		}

		traceID := GetTraceID(ctx)
		if traceID == "" {
			traceID = fmt.Sprintf("trace-%d", time.Now().UnixNano())
			ctx = SetTraceID(ctx, traceID)
		}

		start := time.Now()

		// TRACE: Request received
		log := FromContext(ctx, log)
		log.TraceContext(ctx, "request_received",
			"request_id", requestID,
			"trace_id", GetTraceID(ctx),
			"method", "GET", // would come from request
			"path", "/api/v1/orders", // would come from request
			"remote_addr", "192.168.1.100", // would come from request
			"user_agent", "Mozilla/5.0...", // would come from request
		)

		err := next(ctx)

		latency := time.Since(start)

		// TRACE: Request completed
		log.TraceContext(ctx, "request_completed",
			"request_id", requestID,
			"trace_id", GetTraceID(ctx),
			"latency_ns", latency.Nanoseconds(),
			"status_code", 200, // would come from response
		)

		return err
	}
}

// TraceSQLQuery demonstrates TRACE-level SQL query logging with full parameters
func TraceSQLQuery(ctx context.Context, log *Logger, query string, args []interface{}, duration time.Duration) {
	log.TraceContext(ctx, "sql_query_executed",
		"query", query,
		"parameters", args,
		"duration_ns", duration.Nanoseconds(),
		"rows_affected", 1,
	)
}

// TraceHTTPRequest demonstrates TRACE-level HTTP request/response logging
func TraceHTTPRequest(ctx context.Context, log *Logger, req *http.Request, resp *http.Response, duration time.Duration) {
	// Only log at TRACE level
	if log.GetConfig().Level != LevelTrace {
		return
	}

	log.TraceContext(ctx, "http_request_response",
		"method", req.Method,
		"url", req.URL.String(),
		"request_headers", flattenHeaders(req.Header),
		"response_status", resp.StatusCode,
		"response_headers", flattenHeaders(resp.Header),
		"duration_ns", duration.Nanoseconds(),
	)
}

func flattenHeaders(h http.Header) map[string]string {
	result := make(map[string]string)
	for k, v := range h {
		if len(v) > 0 {
			result[k] = v[0]
		}
	}
	return result
}
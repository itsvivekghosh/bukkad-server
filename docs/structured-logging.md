# Structured Logging Implementation

This document describes the enhanced structured logging implementation that automatically includes the following metadata fields in every log entry:

## Metadata Fields Included

### 1. Network Context
- **server_ip**: Server's IP address (auto-detected)
- **client_ip**: Client's IP address (from request headers: X-Forwarded-For, X-Real-IP, CF-Connecting-IP, True-Client-IP)
- **namespace**: Service name (formatted as `service-name`)
- **service_name**: Same as namespace for compatibility

### 2. Code Context
- **file_name**: Source file name where the log was called
- **line_number**: Line number in the source file
- **function_name**: Function name where the log was called

### 3. Performance Metrics
- **query_connect_time_ms**: Database connection time in milliseconds
- **query_total_time_ms**: Total query execution time in milliseconds
- **masking_time_ms**: Time spent masking sensitive data in milliseconds

### 4. Database/Query Details
- **sql_hash**: FNV-1a 32-bit hash of the SQL query (for deduplication)
- **summary**: Concise summary of the SQL operation (truncated to 200 chars + param count)

### 5. Log Metadata
- **severity**: Log level (DEBUG, INFO, WARN, ERROR)
- **level**: Same as severity (slog standard field)
- **timestamp**: ISO 8601 timestamp (slog standard field)

### 6. Trace Context
- **trace_id**: Distributed trace ID
- **request_id**: Unique request ID
- **correlation_id**: Correlation ID (same as request_id by default)
- **span_id**: Span ID for distributed tracing

### 7. User/Tenant Context
- **user_id**: User ID from context
- **tenant_id**: Tenant ID from context

### 8. HTTP Context (for HTTP logs)
- **method**: HTTP method
- **path**: Request path
- **route**: Matched route pattern
- **status_code**: HTTP status code
- **latency_ms**: Request latency in milliseconds
- **latency_ns**: Request latency in nanoseconds
- **response_size_bytes**: Response body size
- **log_level**: Log level as string (info, warn, error)

---

## Example Structured Log Outputs

### 1. HTTP Request Start Log
```json
{
  "client_ip": "192.168.1.100",
  "content_length": 0,
  "content_type": "",
  "correlation_id": "req-abc-123",
  "file_name": "/workspace/services/order/internal/handler/order_handler.go",
  "function_name": "github.com/bhukkad/order/internal/handler.(*OrderHandler).CreateOrder",
  "level": "INFO",
  "line_number": 87,
  "method": "POST",
  "msg": "http_request_started",
  "namespace": "order-service",
  "operation": "POST /api/v1/orders",
  "path": "/api/v1/orders",
  "query_params": {},
  "referer": "",
  "request_id": "req-abc-123-def",
  "route": "/api/v1/orders",
  "server_ip": "10.0.1.50",
  "service": "order-service",
  "service_name": "order-service",
  "severity": "INFO",
  "source": {
    "file": "/workspace/services/order/internal/handler/order_handler.go",
    "function": "github.com/bhukkad/order/internal/handler.(*OrderHandler).CreateOrder",
    "line": 87
  },
  "tenant_id": "tenant-789",
  "time": "2026-12-17T10:30:45.123Z",
  "trace_id": "trace-xyz-789-uvw",
  "user_agent": "TestClient/1.0",
  "user_id": "user-456"
}
```

### 2. HTTP Request Complete Log
```json
{
  "client_ip": "192.168.1.100",
  "correlation_id": "req-abc-123-def",
  "file_name": "/workspace/services/order/internal/handler/order_handler.go",
  "function_name": "github.com/bhukkad/order/internal/handler.(*OrderHandler).CreateOrder",
  "latency_ms": 45,
  "latency_ns": 45234123,
  "level": "INFO",
  "line_number": 87,
  "log_level": "info",
  "method": "POST",
  "msg": "http_request_completed",
  "namespace": "order-service",
  "operation": "POST /api/v1/orders",
  "path": "/api/v1/orders",
  "request_id": "req-abc-123-def",
  "response_size_bytes": 256,
  "route": "/api/v1/orders",
  "server_ip": "10.0.1.50",
  "service": "order-service",
  "service_name": "order-service",
  "severity": "INFO",
  "source": {
    "file": "/workspace/services/order/internal/handler/order_handler.go",
    "function": "github.com/bhukkad/order/internal/handler.(*OrderHandler).CreateOrder",
    "line": 87
  },
  "status_code": 201,
  "tenant_id": "tenant-789",
  "time": "2026-12-17T10:30:45.168Z",
  "trace_id": "trace-xyz-789-uvw",
  "user_id": "user-456"
}
```

### 3. SQL Query Log
```json
{
  "client_ip": "192.168.1.100",
  "file_name": "/workspace/services/order/internal/repository/order_repo.go",
  "function_name": "github.com/bhukkad/order/internal/repository.(*OrderRepo).GetByID",
  "level": "DEBUG",
  "line_number": 42,
  "masking_time_ms": 0.05,
  "msg": "sql_query_executed",
  "namespace": "order-service",
  "operation": "GetOrderByID",
  "query_connect_time_ms": 1.2,
  "query_total_time_ms": 12.5,
  "query_type": "SELECT",
  "request_id": "req-abc-123-def",
  "rows_affected": 1,
  "server_ip": "10.0.1.50",
  "service": "order-service",
  "service_name": "order-service",
  "severity": "DEBUG",
  "source": {
    "file": "/workspace/services/order/internal/repository/order_repo.go",
    "function": "github.com/bhukkad/order/internal/repository.(*OrderRepo).GetByID",
    "line": 42
  },
  "sql_hash": "a1b2c3d4",
  "summary": "SELECT * FROM orders WHERE id = ? AND tenant_id = ? [params: 2]",
  "table": "orders",
  "time": "2026-12-17T10:30:45.168Z",
  "trace_id": "trace-xyz-789-uvw"
}
```

### 4. Slow Query Warning Log
```json
{
  "client_ip": "10.10.10.10",
  "file_name": "/workspace/services/analytics/internal/repository/report_repo.go",
  "function_name": "github.com/bhukkad/analytics/internal/repository.(*ReportRepo).GetOrderItems",
  "level": "WARN",
  "line_number": 156,
  "masking_time_ms": 0.23,
  "msg": "sql_slow_query",
  "namespace": "analytics-service",
  "operation": "GenerateReport",
  "query_connect_time_ms": 3.1,
  "query_total_time_ms": 1523.7,
  "query_type": "SELECT",
  "request_id": "req-report-999",
  "rows_affected": 50000,
  "server_ip": "10.0.1.50",
  "service": "analytics-service",
  "service_name": "analytics-service",
  "severity": "WARN",
  "source": {
    "file": "/workspace/services/analytics/internal/repository/report_repo.go",
    "function": "github.com/bhukkad/analytics/internal/repository.(*ReportRepo).GetOrderItems",
    "line": 156
  },
  "sql_hash": "f0e1d2c3",
  "summary": "SELECT * FROM order_items WHERE order_id IN (?) [params: 1]",
  "table": "order_items",
  "time": "2026-12-17T10:30:46.001Z",
  "trace_id": "trace-report-888"
}
```

### 5. Error Log
```json
{
  "amount": 100.0,
  "client_ip": "192.168.10.25",
  "currency": "USD",
  "error": "insufficient_funds",
  "file_name": "/workspace/services/payment/internal/service/payment_service.go",
  "function_name": "github.com/bhukkad/payment/internal/service.(*PaymentService).ProcessPayment",
  "level": "ERROR",
  "line_number": 203,
  "msg": "payment_failed",
  "namespace": "payment-service",
  "operation": "ProcessPayment",
  "payment_id": "pay-789",
  "request_id": "req-pay-555",
  "server_ip": "10.0.1.51",
  "service": "payment-service",
  "service_name": "payment-service",
  "severity": "ERROR",
  "source": {
    "file": "/workspace/services/payment/internal/service/payment_service.go",
    "function": "github.com/bhukkad/payment/internal/service.(*PaymentService).ProcessPayment",
    "line": 203
  },
  "time": "2026-12-17T10:30:47.001Z",
  "trace_id": "trace-pay-444"
}
```

---

## Usage

### Basic Logger Setup
```go
import "github.com/bhukkad/platform/logger"

cfg := logger.Config{
    Level:       logger.LevelInfo,
    Format:      "json",
    Output:      "stdout",
    ServiceName: "my-service",
}
log := logger.New(cfg)

// Log with context
ctx := logger.SetTraceID(context.Background(), "trace-123")
ctx = logger.SetRequestID(ctx, "req-456")
ctx = logger.SetService(ctx, "my-service")
ctx = logger.SetOperation(ctx, "CreateOrder")

log.InfoContext(ctx, "order_created", "order_id", "ord-789")
```

### HTTP Middleware
```go
import "github.com/bhukkad/platform/middleware"

app := fiber.New()
app.Use(middleware.LoggingMiddleware(middleware.DefaultLoggingConfig(log)))
```

### GORM SQL Logger Plugin
```go
import "github.com/bhukkad/platform/database/gormx/plugin"

sqlLogger := plugin.NewSQLLoggerPlugin(plugin.DefaultSQLLoggerConfig(log))
db.Use(sqlLogger)
```

### Adding Query Metrics Manually
```go
import "github.com/bhukkad/platform/logger"

qm := &logger.QueryMetrics{
    QueryConnectTime: 2.5,
    QueryTotalTime:   45.3,
    MaskingTime:      0.12,
    SQLHash:          logger.ComputeSQLHash(sql),
    Summary:          logger.FormatQuerySummary(sql, args),
}
ctx = logger.SetQueryMetrics(ctx, qm)
log.InfoContext(ctx, "sql_query_executed", ...)
```

---

## Configuration

### Logger Config
```go
type Config struct {
    Level       Level   // debug, info, warn, error
    Format      string  // json or console
    Output      string  // stdout or stderr
    ServiceName string  // Service name (used as namespace)
    ServerIP    string  // Server IP (auto-detected if empty)
}
```

### Logging Middleware Config
```go
type LoggingConfig struct {
    Logger          *Logger
    ServiceName     string
    SkipPaths       []string
    LogRequestBody  bool
    LogResponseBody bool
    MaxBodySize     int
    SampleRate      float64 // 0.0 to 1.0
}
```

### SQL Logger Plugin Config
```go
type SQLLoggerConfig struct {
    Logger              *Logger
    LogLevel            Level
    SlowQueryThreshold  time.Duration
    SkipTables          map[string]bool
    MaskSensitiveData   bool
    SensitiveColumns    []string
    SampleRate          float64
    IncludeQueryParams  bool
    MaxQueryLength      int
}
```

---

## Files Changed

1. **platform/logger/logger.go** - Enhanced logger with automatic metadata injection
2. **platform/middleware/logging.go** - HTTP middleware for network context capture
3. **platform/database/gormx/plugin/sql_logger.go** - GORM plugin for SQL query logging
4. **platform/logger/testexamples/structured_log_test.go** - Tests and example outputs

---

## Key Features

- ✅ **Automatic metadata injection** - No manual boilerplate needed
- ✅ **Zero-allocation context propagation** - Uses context values efficiently
- ✅ **Sensitive data masking** - Automatically masks passwords, tokens, secrets
- ✅ **Deterministic sampling** - Consistent sampling based on trace ID
- ✅ **Code location capture** - File, line, function via runtime.Callers
- ✅ **SQL query hashing** - FNV-1a hash for query deduplication
- ✅ **Performance metrics** - Connection time, total time, masking time
- ✅ **Structured JSON output** - Consistent format for log aggregation
- ✅ **Backward compatible** - Existing logger API preserved
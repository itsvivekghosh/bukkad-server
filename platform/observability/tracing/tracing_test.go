package tracing

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

func TestInitTracer(t *testing.T) {
	cfg := TracerConfig{
		ServiceName:        "test-service",
		ServiceVersion:     "1.0.0",
		Environment:        "test",
		SampleRate:         1.0,
		EnableStdoutExporter: true,
	}
	
	provider, err := InitTracer(cfg)
	require.NoError(t, err)
	require.NotNil(t, provider)
	
	err = provider.Shutdown(context.Background())
	assert.NoError(t, err)
}

func TestInitTracer_NoExporters(t *testing.T) {
	cfg := TracerConfig{
		ServiceName:        "test-service",
		ServiceVersion:     "1.0.0",
		Environment:        "test",
		SampleRate:         1.0,
		EnableStdoutExporter: false,
		OTLPEndpoint:       "",
	}
	
	provider, err := InitTracer(cfg)
	require.NoError(t, err)
	require.NotNil(t, provider)
	
	err = provider.Shutdown(context.Background())
	assert.NoError(t, err)
}

func TestTracer(t *testing.T) {
	cfg := TracerConfig{
		ServiceName:        "test-tracer",
		ServiceVersion:     "1.0.0",
		Environment:        "test",
		SampleRate:         1.0,
		EnableStdoutExporter: true,
	}
	
	provider, err := InitTracer(cfg)
	require.NoError(t, err)
	defer provider.Shutdown(context.Background())
	
	tracer := Tracer("test-component")
	require.NotNil(t, tracer)
	
	_, span := tracer.Start(context.Background(), "test-span")
	assert.NotNil(t, span)
	assert.True(t, span.SpanContext().IsValid())
	
	span.SetAttributes(attribute.String("test.key", "test.value"))
	span.SetStatus(codes.Ok, "ok")
	span.End()
}

func TestStartSpan(t *testing.T) {
	cfg := TracerConfig{
		ServiceName:        "test-startspan",
		ServiceVersion:     "1.0.0",
		Environment:        "test",
		SampleRate:         1.0,
		EnableStdoutExporter: true,
	}
	
	provider, err := InitTracer(cfg)
	require.NoError(t, err)
	defer provider.Shutdown(context.Background())
	
	_, span := StartSpan(context.Background(), "test-operation")
	require.NotNil(t, span)
	assert.True(t, span.SpanContext().IsValid())
	
	span.End()
}

func TestStartSpan_WithOptions(t *testing.T) {
	cfg := TracerConfig{
		ServiceName:        "test-startspan-opts",
		ServiceVersion:     "1.0.0",
		Environment:        "test",
		SampleRate:         1.0,
		EnableStdoutExporter: true,
	}
	
	provider, err := InitTracer(cfg)
	require.NoError(t, err)
	defer provider.Shutdown(context.Background())
	
	_, span := StartSpan(context.Background(), "test-with-options",
		trace.WithAttributes(attribute.String("custom.key", "custom.value")),
		trace.WithSpanKind(trace.SpanKindClient),
	)
	require.NotNil(t, span)
	
	span.End()
}

func TestAddAttributes(t *testing.T) {
	cfg := TracerConfig{
		ServiceName:        "test-addattrs",
		ServiceVersion:     "1.0.0",
		Environment:        "test",
		SampleRate:         1.0,
		EnableStdoutExporter: true,
	}
	
	provider, err := InitTracer(cfg)
	require.NoError(t, err)
	defer provider.Shutdown(context.Background())
	
	_, span := StartSpan(context.Background(), "test-add-attributes")
	
	AddAttributes(context.Background(), 
		attribute.String("key1", "value1"),
		attribute.Int("key2", 42),
		attribute.Bool("key3", true),
	)
	
	// Attributes are set on span, we can't easily verify without exporting
	// But we can verify no panic
	span.End()
}

func TestAddTenantAttributes(t *testing.T) {
	cfg := TracerConfig{
		ServiceName:        "test-tenantattrs",
		ServiceVersion:     "1.0.0",
		Environment:        "test",
		SampleRate:         1.0,
		EnableStdoutExporter: true,
	}
	
	provider, err := InitTracer(cfg)
	require.NoError(t, err)
	defer provider.Shutdown(context.Background())
	
	// Test with tenant ID in context
	ctx := context.Background()
	ctx = context.WithValue(ctx, "tenant_id", "test-tenant-123")
	
	_, span := StartSpan(ctx, "test-tenant")
	AddTenantAttributes(context.Background())
	span.End()
	
	// Test with user ID in context
	ctx = context.Background()
	ctx = context.WithValue(ctx, "user_id", "user-456")
	
	ctx, span = StartSpan(ctx, "test-user")
	AddTenantAttributes(context.Background())
	span.End()
	
	// Test with trace ID in context
	ctx = context.Background()
	ctx = context.WithValue(ctx, "trace_id", "trace-789")
	
	ctx, span = StartSpan(ctx, "test-trace")
	AddTenantAttributes(context.Background())
	span.End()
}

func TestTracingMiddleware(t *testing.T) {
	cfg := TracerConfig{
		ServiceName:        "test-middleware",
		ServiceVersion:     "1.0.0",
		Environment:        "test",
		SampleRate:         1.0,
		EnableStdoutExporter: true,
	}
	
	provider, err := InitTracer(cfg)
	require.NoError(t, err)
	defer provider.Shutdown(context.Background())
	
	middleware := TracingMiddleware("test-service")
	require.NotNil(t, middleware)
	
	// Create test handler
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})
	
	wrapped := middleware(handler)
	require.NotNil(t, wrapped)
	
	// Test request
	req := httptest.NewRequest(http.MethodGet, "/test/path", nil)
	req.Header.Set("traceparent", "00-0af7651916cd43dd8448eb211c80319c-b7ad6b7169203331-01")
	
	w := httptest.NewRecorder()
	wrapped.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestGRPCClientTracingInterceptor(t *testing.T) {
	interceptor := GRPCClientTracingInterceptor()
	require.NotNil(t, interceptor)
}

func TestGRPCServerTracingInterceptor(t *testing.T) {
	interceptor := GRPCServerTracingInterceptor()
	require.NotNil(t, interceptor)
}


func TestStartRedisSpan(t *testing.T) {
	cfg := TracerConfig{
		ServiceName:        "test-redis",
		ServiceVersion:     "1.0.0",
		Environment:        "test",
		SampleRate:         1.0,
		EnableStdoutExporter: true,
	}
	
	provider, err := InitTracer(cfg)
	require.NoError(t, err)
	defer provider.Shutdown(context.Background())
	
	_, span := StartRedisSpan(context.Background(), "GET")
	require.NotNil(t, span)
	
	// Check attributes
	// We can't easily verify attributes without exporting
	// But we can verify no panic
	span.End()
}

func TestTracerProvider_Shutdown(t *testing.T) {
	cfg := TracerConfig{
		ServiceName:        "test-shutdown",
		ServiceVersion:     "1.0.0",
		Environment:        "test",
		SampleRate:         1.0,
		EnableStdoutExporter: true,
	}
	
	provider, err := InitTracer(cfg)
	require.NoError(t, err)
	
	err = provider.Shutdown(context.Background())
	assert.NoError(t, err)
}

func TestTracerProvider_ShutdownWithTimeout(t *testing.T) {
	cfg := TracerConfig{
		ServiceName:        "test-shutdown-timeout",
		ServiceVersion:     "1.0.0",
		Environment:        "test",
		SampleRate:         1.0,
		EnableStdoutExporter: true,
	}
	
	provider, err := InitTracer(cfg)
	require.NoError(t, err)
	
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	err = provider.Shutdown(ctx)
	assert.NoError(t, err)
}


func TestKafkaHeadersCarrier(t *testing.T) {
	headers := make(map[string]string)
	carrier := kafkaHeadersCarrier{headers: &headers}
	
	// Test Get on nil headers
	assert.Equal(t, "", carrier.Get("test-key"))
	
	// Test Set
	carrier.Set("key", "value")
	assert.Equal(t, "value", (*carrier.headers)["key"])
	
	// Test Keys
	keys := carrier.Keys()
	assert.Contains(t, keys, "key")
}
package tracing_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/bhukkad/platform/tracing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

func TestTracerConfig(t *testing.T) {
	cfg := tracing.TracerConfig{
		ServiceName:        "test-service",
		ServiceVersion:     "1.0.0",
		Environment:        "test",
		OTLPEndpoint:       "localhost:4317",
		SampleRate:         1.0,
		EnableStdoutExporter: true,
	}
	
	require.NotEmpty(t, cfg.ServiceName)
	assert.Equal(t, "1.0.0", cfg.ServiceVersion)
	assert.Equal(t, "test", cfg.Environment)
	assert.Equal(t, "localhost:4317", cfg.OTLPEndpoint)
	assert.Equal(t, 1.0, cfg.SampleRate)
	assert.True(t, cfg.EnableStdoutExporter)
}

func TestInitTracer(t *testing.T) {
	cfg := tracing.TracerConfig{
		ServiceName:        "test-service",
		ServiceVersion:     "1.0.0",
		Environment:        "test",
		SampleRate:         1.0,
		EnableStdoutExporter: true,
	}
	
	provider, err := tracing.InitTracer(cfg)
	require.NoError(t, err)
	require.NotNil(t, provider)
	
	err = provider.Shutdown(context.Background())
	assert.NoError(t, err)
}

func TestInitTracer_NoExporters(t *testing.T) {
	cfg := tracing.TracerConfig{
		ServiceName:        "test-service",
		ServiceVersion:     "1.0.0",
		Environment:        "test",
		SampleRate:         1.0,
		EnableStdoutExporter: false,
		OTLPEndpoint:       "",
	}
	
	provider, err := tracing.InitTracer(cfg)
	require.NoError(t, err)
	require.NotNil(t, provider)
	
	err = provider.Shutdown(context.Background())
	assert.NoError(t, err)
}

func TestTracer(t *testing.T) {
	cfg := tracing.TracerConfig{
		ServiceName:        "test-tracer",
		ServiceVersion:     "1.0.0",
		Environment:        "test",
		SampleRate:         1.0,
		EnableStdoutExporter: true,
	}
	
	provider, err := tracing.InitTracer(cfg)
	require.NoError(t, err)
	defer provider.Shutdown(context.Background())
	
	tracer := tracing.Tracer("test-component")
	require.NotNil(t, tracer)
	
	_, span := tracer.Start(context.Background(), "test-span")
	assert.NotNil(t, span)
	assert.True(t, span.SpanContext().IsValid())
	
	span.SetAttributes(attribute.String("test.key", "test-value"))
	span.SetStatus(codes.Ok, "ok")
	span.End()
}

func TestStartSpan(t *testing.T) {
	cfg := tracing.TracerConfig{
		ServiceName:        "test-startspan",
		ServiceVersion:     "1.0.0",
		Environment:        "test",
		SampleRate:         1.0,
		EnableStdoutExporter: true,
	}
	
	provider, err := tracing.InitTracer(cfg)
	require.NoError(t, err)
	defer provider.Shutdown(context.Background())
	
	_, span := tracing.StartSpan(context.Background(), "test-operation")
	require.NotNil(t, span)
	assert.True(t, span.SpanContext().IsValid())
	
	span.End()
}

func TestStartSpan_WithOptions(t *testing.T) {
	cfg := tracing.TracerConfig{
		ServiceName:        "test-startspan-opts",
		ServiceVersion:     "1.0.0",
		Environment:        "test",
		SampleRate:         1.0,
		EnableStdoutExporter: true,
	}
	
	provider, err := tracing.InitTracer(cfg)
	require.NoError(t, err)
	defer provider.Shutdown(context.Background())
	
	_, span := tracing.StartSpan(context.Background(), "test-with-options",
		trace.WithAttributes(attribute.String("custom.key", "custom.value")),
		trace.WithSpanKind(trace.SpanKindClient),
	)
	require.NotNil(t, span)
	
	span.End()
}

func TestAddAttributes(t *testing.T) {
	cfg := tracing.TracerConfig{
		ServiceName:        "test-addattrs",
		ServiceVersion:     "1.0.0",
		Environment:        "test",
		SampleRate:         1.0,
		EnableStdoutExporter: true,
	}
	
	provider, err := tracing.InitTracer(cfg)
	require.NoError(t, err)
	defer provider.Shutdown(context.Background())
	
	_, span := tracing.StartSpan(context.Background(), "test-add-attributes")
	
	tracing.AddAttributes(context.Background(), 
		attribute.String("key1", "value1"),
		attribute.Int("key2", 42),
		attribute.Bool("key3", true),
	)
	
	span.End()
}

func TestAddTenantAttributes(t *testing.T) {
	cfg := tracing.TracerConfig{
		ServiceName:        "test-tenantattrs",
		ServiceVersion:     "1.0.0",
		Environment:        "test",
		SampleRate:         1.0,
		EnableStdoutExporter: true,
	}
	
	provider, err := tracing.InitTracer(cfg)
	require.NoError(t, err)
	defer provider.Shutdown(context.Background())
	
	ctx := context.Background()
	ctx = context.WithValue(ctx, "tenant_id", "test-tenant-123")
	
	_, span := tracing.StartSpan(ctx, "test-tenant")
	tracing.AddTenantAttributes(ctx)
	span.End()
}

func TestTracingMiddleware(t *testing.T) {
	cfg := tracing.TracerConfig{
		ServiceName:        "test-middleware",
		ServiceVersion:     "1.0.0",
		Environment:        "test",
		SampleRate:         1.0,
		EnableStdoutExporter: true,
	}
	
	provider, err := tracing.InitTracer(cfg)
	require.NoError(t, err)
	defer provider.Shutdown(context.Background())
	
	middleware := tracing.TracingMiddleware("test-service")
	require.NotNil(t, middleware)
	
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})
	
	wrapped := middleware(handler)
	require.NotNil(t, wrapped)
	
	req := httptest.NewRequest(http.MethodGet, "/test/path", nil)
	req.Header.Set("traceparent", "00-0af7651916cd43dd8448eb211c80319c-b7ad6b7169203331-01")
	
	w := httptest.NewRecorder()
	wrapped.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestGRPCClientTracingInterceptor(t *testing.T) {
	interceptor := tracing.GRPCClientTracingInterceptor()
	require.NotNil(t, interceptor)
}

func TestGRPCServerTracingInterceptor(t *testing.T) {
	interceptor := tracing.GRPCServerTracingInterceptor()
	require.NotNil(t, interceptor)
}

func TestInjectKafkaTraceContext(t *testing.T) {
	cfg := tracing.TracerConfig{
		ServiceName:        "test-kafka",
		ServiceVersion:     "1.0.0",
		Environment:        "test",
		SampleRate:         1.0,
		EnableStdoutExporter: true,
	}
	
	provider, err := tracing.InitTracer(cfg)
	require.NoError(t, err)
	defer provider.Shutdown(context.Background())
	
	ctx, span := tracing.StartSpan(context.Background(), "test-kafka")
	headers := make(map[string]string)
	
	tracing.InjectKafkaTraceContext(ctx, headers)
	
	assert.NotEmpty(t, headers)
	span.End()
}

func TestStartRedisSpan(t *testing.T) {
	cfg := tracing.TracerConfig{
		ServiceName:        "test-redis",
		ServiceVersion:     "1.0.0",
		Environment:        "test",
		SampleRate:         1.0,
		EnableStdoutExporter: true,
	}
	
	provider, err := tracing.InitTracer(cfg)
	require.NoError(t, err)
	defer provider.Shutdown(context.Background())
	
	_, span := tracing.StartRedisSpan(context.Background(), "GET")
	require.NotNil(t, span)
	span.End()
}

func TestTracerProvider_Shutdown(t *testing.T) {
	cfg := tracing.TracerConfig{
		ServiceName:        "test-shutdown",
		ServiceVersion:     "1.0.0",
		Environment:        "test",
		SampleRate:         1.0,
		EnableStdoutExporter: true,
	}
	
	provider, err := tracing.InitTracer(cfg)
	require.NoError(t, err)
	
	err = provider.Shutdown(context.Background())
	assert.NoError(t, err)
}

func TestTracerProvider_ShutdownWithTimeout(t *testing.T) {
	cfg := tracing.TracerConfig{
		ServiceName:        "test-shutdown-timeout",
		ServiceVersion:     "1.0.0",
		Environment:        "test",
		SampleRate:         1.0,
		EnableStdoutExporter: true,
	}
	
	provider, err := tracing.InitTracer(cfg)
	require.NoError(t, err)
	
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	err = provider.Shutdown(ctx)
	assert.NoError(t, err)
}



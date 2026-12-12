package tracing

import (
	"context"
	"fmt"
	"net/http"

	"github.com/bhukkad/platform/database/gormx/plugin"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/exporters/stdout/stdouttrace"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.21.0"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

type TracerConfig struct {
	ServiceName          string
	ServiceVersion       string
	Environment          string
	OTLPEndpoint         string
	SampleRate           float64
	EnableStdoutExporter bool
}

type TracerProvider struct {
	provider *sdktrace.TracerProvider
}

func InitTracer(cfg TracerConfig) (*TracerProvider, error) {
	// Default to 5% sampling when unset (0 would disable root sampling
	// entirely); override explicitly for full-fidelity debugging.
	if cfg.SampleRate <= 0 {
		cfg.SampleRate = 0.05
	}
	if cfg.SampleRate > 1 {
		cfg.SampleRate = 1
	}
	var exporters []sdktrace.SpanExporter

	// OTLP HTTP exporter
	if cfg.OTLPEndpoint != "" {
		exporter, err := otlptracehttp.New(context.Background(),
			otlptracehttp.WithEndpoint(cfg.OTLPEndpoint),
			otlptracehttp.WithInsecure(),
		)
		if err != nil {
			return nil, fmt.Errorf("failed to create OTLP exporter: %w", err)
		}
		exporters = append(exporters, exporter)
	}

	// Stdout exporter for development
	if cfg.EnableStdoutExporter {
		exporter, err := stdouttrace.New(stdouttrace.WithPrettyPrint())
		if err != nil {
			return nil, fmt.Errorf("failed to create stdout exporter: %w", err)
		}
		exporters = append(exporters, exporter)
	}

	if len(exporters) == 0 {
		// No exporters - use noop provider
		return &TracerProvider{provider: sdktrace.NewTracerProvider()}, nil
	}

	res, err := resource.New(context.Background(),
		resource.WithAttributes(
			semconv.ServiceName(cfg.ServiceName),
			semconv.ServiceVersion(cfg.ServiceVersion),
			semconv.DeploymentEnvironment(cfg.Environment),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create resource: %w", err)
	}

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporters[0]),
		sdktrace.WithResource(res),
		sdktrace.WithSampler(sdktrace.ParentBased(sdktrace.TraceIDRatioBased(cfg.SampleRate))),
	)

	// Register as global tracer provider
	otel.SetTracerProvider(tp)

	// Set global propagator
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))

	return &TracerProvider{provider: tp}, nil
}

func (tp *TracerProvider) Shutdown(ctx context.Context) error {
	return tp.provider.Shutdown(ctx)
}

// Tracer returns a tracer for the given name
func Tracer(name string) trace.Tracer {
	return otel.Tracer(name)
}

// StartSpan starts a new span with context
func StartSpan(ctx context.Context, name string, opts ...trace.SpanStartOption) (context.Context, trace.Span) {
	return otel.Tracer("").Start(ctx, name, opts...)
}

// AddAttributes adds attributes to the current span
func AddAttributes(ctx context.Context, attrs ...attribute.KeyValue) {
	span := trace.SpanFromContext(ctx)
	if span.SpanContext().IsValid() {
		span.SetAttributes(attrs...)
	}
}

// AddTenantAttributes adds tenant and user attributes to the current span
func AddTenantAttributes(ctx context.Context) {
	span := trace.SpanFromContext(ctx)
	if !span.SpanContext().IsValid() {
		return
	}

	attrs := []attribute.KeyValue{}

	if tenantID := plugin.GetTenantID(ctx); tenantID != uuid.Nil {
		attrs = append(attrs, attribute.String("tenant.id", tenantID.String()))
	}

	if userID := getUserID(ctx); userID != uuid.Nil {
		attrs = append(attrs, attribute.String("user.id", userID.String()))
	}

	if traceID := getTraceID(ctx); traceID != "" {
		attrs = append(attrs, attribute.String("trace.id", traceID))
	}

	if requestID := getRequestID(ctx); requestID != "" {
		attrs = append(attrs, attribute.String("request.id", requestID))
	}

	if len(attrs) > 0 {
		span.SetAttributes(attrs...)
	}
}

func getUserID(ctx context.Context) uuid.UUID {
	if val := ctx.Value("user_id"); val != nil {
		if uid, ok := val.(uuid.UUID); ok {
			return uid
		}
	}
	return uuid.Nil
}

func getTraceID(ctx context.Context) string {
	if val := ctx.Value("trace_id"); val != nil {
		if s, ok := val.(string); ok {
			return s
		}
	}
	return ""
}

func getRequestID(ctx context.Context) string {
	if val := ctx.Value("request_id"); val != nil {
		if s, ok := val.(string); ok {
			return s
		}
	}
	return ""
}

// HTTP Middleware for tracing
func TracingMiddleware(serviceName string) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()

			// Extract trace context from headers
			ctx = otel.GetTextMapPropagator().Extract(ctx, propagation.HeaderCarrier(r.Header))

			// Start span
			ctx, span := StartSpan(ctx, r.Method+" "+r.URL.Path,
				trace.WithAttributes(
					semconv.HTTPMethod(r.Method),
					semconv.HTTPTarget(r.URL.Path),
					semconv.HTTPRoute(r.URL.Path),
					semconv.NetHostName(r.Host),
				),
			)
			defer span.End()

			// Add tenant attributes
			AddTenantAttributes(ctx)

			// Create response writer wrapper to capture status code
			wrapped := &responseWriter{ResponseWriter: w, statusCode: 200}

			// Execute next handler
			next.ServeHTTP(wrapped, r.WithContext(ctx))

			// Record response status
			span.SetAttributes(
				semconv.HTTPStatusCode(wrapped.statusCode),
			)

			if wrapped.statusCode >= 400 {
				span.SetAttributes(attribute.String("error", "true"))
			}
		})
	}
}

type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

// gRPC Client Tracing Interceptor
func GRPCClientTracingInterceptor() grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		// Inject trace context into metadata
		ctx = injectTraceContext(ctx)
		return invoker(ctx, method, req, reply, cc, opts...)
	}
}

func injectTraceContext(ctx context.Context) context.Context {
	md := metadata.New(nil)
	otel.GetTextMapPropagator().Inject(ctx, metadataCarrier{md})
	return metadata.NewOutgoingContext(ctx, md)
}

// gRPC Server Tracing Interceptor
func GRPCServerTracingInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		// Extract trace context from metadata
		ctx = extractTraceContext(ctx)

		// Start span
		ctx, span := StartSpan(ctx, info.FullMethod,
			trace.WithAttributes(
				attribute.String("rpc.system", "grpc"),
				attribute.String("rpc.method", info.FullMethod),
			),
		)
		defer span.End()

		AddTenantAttributes(ctx)

		resp, err := handler(ctx, req)

		if err != nil {
			span.RecordError(err)
			span.SetStatus(codes.Error, err.Error())
		}

		return resp, err
	}
}

func extractTraceContext(ctx context.Context) context.Context {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return ctx
	}
	return otel.GetTextMapPropagator().Extract(ctx, metadataCarrier{md})
}

// Kafka Producer Tracing Helper
func InjectKafkaTraceContext(ctx context.Context, headers map[string]string) {
	otel.GetTextMapPropagator().Inject(ctx, kafkaHeadersCarrier{headers: &headers})
}

type kafkaHeadersCarrier struct {
	headers *map[string]string
}

func (c kafkaHeadersCarrier) Get(key string) string {
	if c.headers == nil {
		return ""
	}
	return (*c.headers)[key]
}

func (c kafkaHeadersCarrier) Set(key, value string) {
	if c.headers == nil {
		*c.headers = make(map[string]string)
	}
	(*c.headers)[key] = value
}

func (c kafkaHeadersCarrier) Keys() []string {
	if c.headers == nil {
		return nil
	}
	keys := make([]string, 0, len(*c.headers))
	for k := range *c.headers {
		keys = append(keys, k)
	}
	return keys
}

// Redis Tracing Helper
func StartRedisSpan(ctx context.Context, operation string) (context.Context, trace.Span) {
	return StartSpan(ctx, "redis."+operation,
		trace.WithAttributes(
			attribute.String("db.system", "redis"),
			attribute.String("db.operation", operation),
		),
	)
}

// metadataCarrier wraps metadata.MD to implement propagation.TextMapCarrier
type metadataCarrier struct {
	metadata.MD
}

func (m metadataCarrier) Get(key string) string {
	values := m.MD.Get(key)
	if len(values) > 0 {
		return string(values[0])
	}
	return ""
}

func (m metadataCarrier) Set(key, value string) {
	m.MD.Set(key, value)
}

func (m metadataCarrier) Keys() []string {
	keys := make([]string, 0, len(m.MD))
	for k := range m.MD {
		keys = append(keys, k)
	}
	return keys
}

// FiberTracingMiddleware returns a Fiber middleware for OpenTelemetry tracing
func FiberTracingMiddleware(serviceName string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.UserContext()

		headers := make(http.Header)
		for k, vals := range c.GetReqHeaders() {
			for _, v := range vals {
				headers.Add(k, v)
			}
		}
		ctx = otel.GetTextMapPropagator().Extract(ctx, propagation.HeaderCarrier(headers))

		ctx, span := StartSpan(ctx, c.Method()+" "+c.Path(),
			trace.WithAttributes(
				semconv.HTTPMethod(c.Method()),
				semconv.HTTPTarget(c.Path()),
				semconv.HTTPRoute(c.Path()),
				semconv.NetHostName(c.Hostname()),
			),
		)
		defer span.End()

		AddTenantAttributes(ctx)

		c.SetUserContext(ctx)

		err := c.Next()

		span.SetAttributes(semconv.HTTPStatusCode(c.Response().StatusCode()))

		if c.Response().StatusCode() >= 400 {
			span.SetAttributes(attribute.String("error", "true"))
		}

		return err
	}
}

// FiberTracePropagationMiddleware extracts W3C tracecontext from incoming requests
func FiberTracePropagationMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		headers := make(http.Header)
		for k, vals := range c.GetReqHeaders() {
			for _, v := range vals {
				headers.Add(k, v)
			}
		}
		ctx := otel.GetTextMapPropagator().Extract(c.UserContext(), propagation.HeaderCarrier(headers))
		c.SetUserContext(ctx)
		return c.Next()
	}
}

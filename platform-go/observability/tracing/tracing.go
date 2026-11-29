package tracing

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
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
)

// Config holds tracing configuration
type Config struct {
	Enabled        bool
	ServiceName    string
	Environment    string
	ExporterType   string // otlp-grpc, otlp-http, stdout
	Endpoint       string
	Insecure       bool
	SampleRate     float64
	BatchTimeout   time.Duration
	MaxExportBatchSize int
}

// DefaultConfig returns default tracing configuration
func DefaultConfig() Config {
	return Config{
		Enabled:            true,
		ServiceName:        "bhukkad-service",
		Environment:        "development",
		ExporterType:       "stdout",
		Endpoint:           "localhost:4317",
		Insecure:           true,
		SampleRate:         0.1,
		BatchTimeout:       5 * time.Second,
		MaxExportBatchSize: 512,
	}
}

// Tracer wraps OpenTelemetry tracer
type Tracer struct {
	tracer     trace.Tracer
	provider   *sdktrace.TracerProvider
	propagator propagation.TextMapPropagator
	config     Config
}

// New creates a new tracer
func New(cfg Config) (*Tracer, error) {
	if !cfg.Enabled {
		return &Tracer{
			tracer:     otel.Tracer("noop"),
			provider:   nil,
			propagator: propagation.NewCompositeTextMapPropagator(propagation.TraceContext{}, propagation.Baggage{}),
			config:     cfg,
		}, nil
	}

	var exporter sdktrace.SpanExporter
	var err error

	switch cfg.ExporterType {
	case "otlp-http":
		exporter, err = otlptracehttp.New(context.Background(),
			otlptracehttp.WithEndpoint(cfg.Endpoint),
			otlptracehttp.WithInsecure(),
		)
	case "stdout":
		exporter, err = stdouttrace.New(stdouttrace.WithPrettyPrint())
	default:
		exporter, err = stdouttrace.New(stdouttrace.WithPrettyPrint())
	}

	if err != nil {
		return nil, fmt.Errorf("create exporter: %w", err)
	}

	// Create resource
	res, err := resource.New(context.Background(),
		resource.WithAttributes(
			semconv.ServiceName(cfg.ServiceName),
			semconv.DeploymentEnvironment(cfg.Environment),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("create resource: %w", err)
	}

	// Create tracer provider
	batcher := sdktrace.NewBatchSpanProcessor(exporter,
		sdktrace.WithBatchTimeout(cfg.BatchTimeout),
		sdktrace.WithMaxExportBatchSize(cfg.MaxExportBatchSize),
	)

	provider := sdktrace.NewTracerProvider(
		sdktrace.WithResource(res),
		sdktrace.WithSpanProcessor(batcher),
		sdktrace.WithSampler(sdktrace.ParentBased(sdktrace.TraceIDRatioBased(cfg.SampleRate))),
	)

	otel.SetTracerProvider(provider)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))

	t := &Tracer{
		tracer:     provider.Tracer(cfg.ServiceName),
		provider:   provider,
		propagator: otel.GetTextMapPropagator(),
		config:     cfg,
	}

	log.Info().
		Str("service", cfg.ServiceName).
		Str("exporter", cfg.ExporterType).
		Float64("sample_rate", cfg.SampleRate).
		Msg("Tracing initialized")

	return t, nil
}

// Tracer returns the OpenTelemetry tracer
func (t *Tracer) Tracer() trace.Tracer {
	return t.tracer
}

// Provider returns the tracer provider
func (t *Tracer) Provider() *sdktrace.TracerProvider {
	return t.provider
}

// Propagator returns the text map propagator
func (t *Tracer) Propagator() propagation.TextMapPropagator {
	return t.propagator
}

// StartSpan starts a new span
func (t *Tracer) StartSpan(ctx context.Context, name string, opts ...trace.SpanStartOption) (context.Context, trace.Span) {
	return t.tracer.Start(ctx, name, opts...)
}

// StartSpanWithAttributes starts a new span with attributes
func (t *Tracer) StartSpanWithAttributes(ctx context.Context, name string, attrs ...attribute.KeyValue) (context.Context, trace.Span) {
	return t.tracer.Start(ctx, name, trace.WithAttributes(attrs...))
}

// GinMiddleware returns a Gin middleware for tracing
func (t *Tracer) GinMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !t.config.Enabled {
			c.Next()
			return
		}

		// Extract trace context from headers
		ctx := t.propagator.Extract(c.Request.Context(), propagation.HeaderCarrier(c.Request.Header))

		// Start span
		spanName := fmt.Sprintf("%s %s", c.Request.Method, c.FullPath())
		if spanName == "" {
			spanName = fmt.Sprintf("%s %s", c.Request.Method, c.Request.URL.Path)
		}

		ctx, span := t.tracer.Start(ctx, spanName,
			trace.WithSpanKind(trace.SpanKindServer),
			trace.WithAttributes(
				semconv.HTTPMethodKey.String(c.Request.Method),
				semconv.HTTPTargetKey.String(c.Request.URL.Path),
				semconv.HTTPSchemeKey.String(c.Request.URL.Scheme),
				attribute.String("http.host", c.Request.Host),
				attribute.String("http.user_agent", c.Request.UserAgent()),
				attribute.String("http.client_ip", c.ClientIP()),
			),
		)

		// Inject trace context into response headers
		t.propagator.Inject(ctx, propagation.HeaderCarrier(c.Writer.Header()))

		// Store span in context
		c.Request = c.Request.WithContext(ctx)
		c.Set("otel_span", span)

		c.Next()

		// End span
		status := c.Writer.Status()
		span.SetAttributes(semconv.HTTPStatusCodeKey.Int(status))
		if status >= 400 {
			span.SetAttributes(attribute.String("http.error_type", http.StatusText(status)))
		}
		span.End()
	}
}

// Shutdown shuts down the tracer provider
func (t *Tracer) Shutdown(ctx context.Context) error {
	if t.provider != nil {
		return t.provider.Shutdown(ctx)
	}
	return nil
}

// ============================================================================
// Context Helpers
// ============================================================================

// SpanFromContext extracts a span from context
func SpanFromContext(ctx context.Context) trace.Span {
	return trace.SpanFromContext(ctx)
}

// SetSpanAttributes sets attributes on the current span
func SetSpanAttributes(ctx context.Context, attrs ...attribute.KeyValue) {
	span := trace.SpanFromContext(ctx)
	if span.IsRecording() {
		span.SetAttributes(attrs...)
	}
}

// AddSpanEvent adds an event to the current span
func AddSpanEvent(ctx context.Context, name string, attrs ...attribute.KeyValue) {
	span := trace.SpanFromContext(ctx)
	if span.IsRecording() {
		span.AddEvent(name, trace.WithAttributes(attrs...))
	}
}

// RecordError records an error on the current span
func RecordError(ctx context.Context, err error, attrs ...attribute.KeyValue) {
	span := trace.SpanFromContext(ctx)
	if span.IsRecording() {
		span.RecordError(err, trace.WithAttributes(attrs...))
	}
}

// SetSpanStatus sets the status of the current span
func SetSpanStatus(ctx context.Context, code codes.Code, message string) {
	span := trace.SpanFromContext(ctx)
	if span.IsRecording() {
		span.SetStatus(code, message)
	}
}

// ============================================================================
// HTTP Client Tracing
// ============================================================================

// HTTPClient returns an HTTP client with tracing
func (t *Tracer) HTTPClient() *http.Client {
	return &http.Client{
		Transport: &tracingTransport{
			transport: http.DefaultTransport,
			tracer:    t.tracer,
		},
	}
}

type tracingTransport struct {
	transport http.RoundTripper
	tracer    trace.Tracer
}

func (tr *tracingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	ctx := req.Context()
	spanName := fmt.Sprintf("HTTP %s", req.Method)

	ctx, span := tr.tracer.Start(ctx, spanName,
		trace.WithSpanKind(trace.SpanKindClient),
		trace.WithAttributes(
			semconv.HTTPMethodKey.String(req.Method),
			semconv.HTTPTargetKey.String(req.URL.Path),
			semconv.HTTPSchemeKey.String(req.URL.Scheme),
			attribute.String("http.host", req.Host),
		),
	)

	// Inject trace context into request headers
	otel.GetTextMapPropagator().Inject(ctx, propagation.HeaderCarrier(req.Header))

	// Create new request with tracing context
	req = req.WithContext(ctx)

	resp, err := tr.transport.RoundTrip(req)

	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
	} else {
		span.SetAttributes(semconv.HTTPStatusCodeKey.Int(resp.StatusCode))
		if resp.StatusCode >= 400 {
			span.SetStatus(codes.Error, http.StatusText(resp.StatusCode))
		}
	}

	span.End()
	return resp, err
}

// ============================================================================
// Database Tracing
// ============================================================================

// TraceQuery adds database query tracing
func TraceQuery(ctx context.Context, query string, args ...interface{}) (context.Context, trace.Span) {
	tracer := otel.Tracer("database")
	return tracer.Start(ctx, "DB Query",
		trace.WithSpanKind(trace.SpanKindClient),
		trace.WithAttributes(
			semconv.DBStatementKey.String(query),
			semconv.DBSystemKey.String("postgresql"),
		),
	)
}

// TraceQueryWithName adds database query tracing with custom name
func TraceQueryWithName(ctx context.Context, name, query string) (context.Context, trace.Span) {
	tracer := otel.Tracer("database")
	return tracer.Start(ctx, name,
		trace.WithSpanKind(trace.SpanKindClient),
		trace.WithAttributes(
			semconv.DBStatementKey.String(query),
			semconv.DBSystemKey.String("postgresql"),
		),
	)
}

// ============================================================================
// Redis Tracing
// ============================================================================

// TraceRedis adds Redis command tracing
func TraceRedis(ctx context.Context, cmd string, key string) (context.Context, trace.Span) {
	tracer := otel.Tracer("redis")
	return tracer.Start(ctx, fmt.Sprintf("Redis %s", cmd),
		trace.WithSpanKind(trace.SpanKindClient),
		trace.WithAttributes(
			semconv.DBSystemKey.String("redis"),
			attribute.String("db.redis.key", key),
			semconv.DBOperationKey.String(cmd),
		),
	)
}

// ============================================================================
// Kafka Tracing
// ============================================================================

// TraceKafkaProducer adds Kafka producer tracing
func TraceKafkaProducer(ctx context.Context, topic string) (context.Context, trace.Span) {
	tracer := otel.Tracer("kafka")
	return tracer.Start(ctx, fmt.Sprintf("Kafka Produce %s", topic),
		trace.WithSpanKind(trace.SpanKindProducer),
		trace.WithAttributes(
			semconv.MessagingSystemKey.String("kafka"),
			semconv.MessagingDestinationNameKey.String(topic),
			semconv.MessagingOperationKey.String("publish"),
		),
	)
}

// TraceKafkaConsumer adds Kafka consumer tracing
func TraceKafkaConsumer(ctx context.Context, topic, groupID string) (context.Context, trace.Span) {
	tracer := otel.Tracer("kafka")
	return tracer.Start(ctx, fmt.Sprintf("Kafka Consume %s", topic),
		trace.WithSpanKind(trace.SpanKindConsumer),
		trace.WithAttributes(
			semconv.MessagingSystemKey.String("kafka"),
			semconv.MessagingDestinationNameKey.String(topic),
			semconv.MessagingKafkaConsumerGroupKey.String(groupID),
			semconv.MessagingOperationKey.String("receive"),
		),
	)
}

// ============================================================================
// Context Propagation Helpers
// ============================================================================

// Inject injects trace context into a carrier
func (t *Tracer) Inject(ctx context.Context, carrier propagation.TextMapCarrier) {
	t.propagator.Inject(ctx, carrier)
}

// Extract extracts trace context from a carrier
func (t *Tracer) Extract(ctx context.Context, carrier propagation.TextMapCarrier) context.Context {
	return t.propagator.Extract(ctx, carrier)
}

// HeaderCarrier adapts http.Header for propagation
type HeaderCarrier http.Header

// Get returns the value for a key
func (h HeaderCarrier) Get(key string) string {
	return http.Header(h).Get(key)
}

// Set sets a key-value pair
func (h HeaderCarrier) Set(key, value string) {
	http.Header(h).Set(key, value)
}

// Keys returns all keys
func (h HeaderCarrier) Keys() []string {
	keys := make([]string, 0, len(h))
	for k := range h {
		keys = append(keys, k)
	}
	return keys
}
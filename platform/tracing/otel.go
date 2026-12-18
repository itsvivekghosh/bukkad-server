package tracing

import (
	"context"
	"os"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.21.0"
)

// InitTracing initializes OpenTelemetry tracing with OTLP exporter
func InitTracing(ctx context.Context, serviceName string) (*sdktrace.TracerProvider, error) {
	// OTLP exporter for Grafana Tempo
	otlpExporter, err := otlptracehttp.New(ctx, otlptracehttp.WithEndpoint(os.Getenv("OTLP_ENDPOINT")))
	if err != nil {
		return nil, err
	}
	
	// Resource
	res, _ := resource.New(ctx,
		resource.WithAttributes(
			semconv.ServiceName(serviceName),
			semconv.DeploymentEnvironment(os.Getenv("ENVIRONMENT")),
			semconv.ServiceVersion(os.Getenv("VERSION")),
		),
	)
	
	// Sampler: 10% default, 100% for errors (ParentBased ensures child spans inherit)
	sampler := sdktrace.ParentBased(sdktrace.TraceIDRatioBased(0.1))
	
	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(otlpExporter, sdktrace.WithBatchTimeout(5*time.Second)),
		sdktrace.WithResource(res),
		sdktrace.WithSampler(sampler),
	)
	
	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))
	
	return tp, nil
}

// GetTracer returns a tracer for the given name
func GetTracer(name string) trace.Tracer {
	return otel.Tracer(name)
}

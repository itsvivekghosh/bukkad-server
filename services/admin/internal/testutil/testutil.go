package testutil

import (
	"context"

	"go.opentelemetry.io/otel/trace"
)

// MockTracer is a simple tracer for testing
type MockTracer struct{}

func (m *MockTracer) StartSpan(ctx context.Context, name string) (context.Context, trace.Span) {
	return trace.NewNoopTracerProvider().Tracer("test").Start(ctx, name)
}

// MockSpanEnder adapts a trace.Span to the { End() } shape used by some handlers
type MockSpanEnder struct {
	span trace.Span
}

func (m *MockSpanEnder) End() {
	m.span.End()
}

// MockHandlerTracer is a tracer that returns the { End() } interface
type MockHandlerTracer struct{}

func (m *MockHandlerTracer) StartSpan(ctx context.Context, name string) (interface{}, interface{ End() }) {
	ctx, span := trace.NewNoopTracerProvider().Tracer("test").Start(ctx, name)
	return ctx, &MockSpanEnder{span: span}
}

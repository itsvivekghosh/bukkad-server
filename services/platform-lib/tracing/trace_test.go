package tracing

import (
	"testing"
	"time"
)

func TestSpan(t *testing.T) {
	span := Span{
		TraceID:   "trace-123",
		SpanID:    "span-456",
		Name:      "http.request",
		Start:     time.Now(),
	}

	if span.TraceID != "trace-123" {
		t.Fatalf("expected TraceID trace-123, got %s", span.TraceID)
	}
	if span.SpanID != "span-456" {
		t.Fatalf("expected SpanID span-456, got %s", span.SpanID)
	}
	if span.Name != "http.request" {
		t.Fatalf("expected Name http.request, got %s", span.Name)
	}
	if span.Start.IsZero() {
		t.Fatal("expected non-zero Start")
	}
}

func TestSpan_Empty(t *testing.T) {
	span := Span{}
	if span.TraceID != "" {
		t.Fatalf("expected empty TraceID, got %s", span.TraceID)
	}
	if span.SpanID != "" {
		t.Fatalf("expected empty SpanID, got %s", span.SpanID)
	}
	if span.Name != "" {
		t.Fatalf("expected empty Name, got %s", span.Name)
	}
	if !span.Start.IsZero() {
		t.Fatalf("expected zero Start, got %v", span.Start)
	}
}
package kafka

import (
	"context"
	"testing"

	"github.com/segmentio/kafka-go/compress"
)

func TestKafkaProperties(t *testing.T) {
	props := NewKafkaProperties()
	if props.Brokers == nil || len(props.Brokers) == 0 {
		t.Fatal("expected non-empty brokers")
	}
	if props.ClientID == "" {
		t.Fatal("expected non-empty client ID")
	}
	if props.TopicPrefix == "" {
		t.Fatal("expected non-empty topic prefix")
	}
}

func TestKafkaPlatformProperties(t *testing.T) {
	props := NewKafkaPlatformProperties()
	if props.Properties == nil {
		t.Fatal("expected non-nil properties")
	}
	if props.Topics == nil {
		t.Fatal("expected non-nil topics map")
	}
	if props.DLQ == nil {
		t.Fatal("expected non-nil DLQ properties")
	}
}

func TestDlqProperties(t *testing.T) {
	dlq := NewDlqProperties()
	if !dlq.Enabled {
		t.Fatal("expected DLQ enabled by default")
	}
	if dlq.TopicSuffix != ".dlq" {
		t.Fatalf("expected topic suffix '.dlq', got %s", dlq.TopicSuffix)
	}
}

func TestKafkaPlatformConfig(t *testing.T) {
	props := NewKafkaPlatformProperties()
	props.Topics["default"] = "test-topic"
	config := NewKafkaPlatformConfig(props)
	if config.Writer == nil {
		t.Fatal("expected non-nil writer")
	}
	if config.Reader == nil {
		t.Fatal("expected non-nil reader")
	}
	if config.Props == nil {
		t.Fatal("expected non-nil props")
	}
}

func TestKafkaPlatformEventPublisher(t *testing.T) {
	props := NewKafkaPlatformProperties()
	props.Topics["default"] = "test-topic"
	config := NewKafkaPlatformConfig(props)
	publisher := NewKafkaPlatformEventPublisher(config)
	if publisher == nil {
		t.Fatal("expected non-nil publisher")
	}
	if publisher.props == nil {
		t.Fatal("expected non-nil props")
	}
	if publisher.metrics == nil {
		t.Fatal("expected non-nil metrics")
	}
}

func TestGetCompression(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected compress.Compression
	}{
		{"gzip", "gzip", compress.Gzip},
		{"snappy", "snappy", compress.Snappy},
		{"lz4", "lz4", compress.Lz4},
		{"zstd", "zstd", compress.Zstd},
		{"default", "", compress.Snappy},
		{"unknown", "unknown", compress.Snappy},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := getCompression(tt.input)
			if result != tt.expected {
				t.Fatalf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func TestKafkaConcurrencyGuard(t *testing.T) {
	guard := NewKafkaConcurrencyGuard(1)
	if err := guard.Acquire(context.Background()); err != nil {
		t.Fatalf("failed to acquire: %v", err)
	}
	guard.Release()
	if err := guard.Acquire(context.Background()); err != nil {
		t.Fatalf("failed to acquire after release: %v", err)
	}
	guard.Release()
}

func TestKafkaConcurrencyGuard_Cancelled(t *testing.T) {
	guard := NewKafkaConcurrencyGuard(1)
	if err := guard.Acquire(context.Background()); err != nil {
		t.Fatalf("failed to acquire first slot: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := guard.Acquire(ctx)
	if err == nil {
		t.Fatal("expected error for cancelled context")
	}
	guard.Release()
}

func TestKafkaConcurrencyValidator(t *testing.T) {
	validator := NewKafkaConcurrencyValidator(10)
	if err := validator.Validate(5); err != nil {
		t.Fatalf("expected valid concurrency: %v", err)
	}
	if err := validator.Validate(15); err == nil {
		t.Fatal("expected error for excess concurrency")
	}
}

func TestKafkaConsumerMetrics(t *testing.T) {
	metrics := NewKafkaConsumerMetrics()
	metrics.RecordPublished()
	metrics.RecordConsumed()
	metrics.RecordFailed()
	metrics.SetLag(100)
	metrics.RecordProcessingTime(42)

	published, consumed, failed, lag, processingTime := metrics.GetMetrics()
	if published != 1 {
		t.Fatalf("expected 1 published, got %d", published)
	}
	if consumed != 1 {
		t.Fatalf("expected 1 consumed, got %d", consumed)
	}
	if failed != 1 {
		t.Fatalf("expected 1 failed, got %d", failed)
	}
	if lag != 100 {
		t.Fatalf("expected lag 100, got %d", lag)
	}
	if processingTime != 42 {
		t.Fatalf("expected processing time 42ns, got %dns", processingTime)
	}
}

func TestPoisonEventException(t *testing.T) {
	err := &PoisonEventException{
		Topic:     "test-topic",
		Partition: 0,
		Offset:    123,
		Reason:    "invalid message",
		Retries:   3,
	}
	msg := err.Error()
	if msg == "" {
		t.Fatal("expected non-empty error message")
	}
}

func TestDeadLetterHandler(t *testing.T) {
	brokers := []string{"localhost:9092"}
	dlqProps := NewDlqProperties()
	handler := NewDeadLetterHandler(brokers, dlqProps)
	if handler == nil {
		t.Fatal("expected non-nil handler")
	}
	if handler.dlqWriter == nil {
		t.Fatal("expected non-nil DLQ writer")
	}
}

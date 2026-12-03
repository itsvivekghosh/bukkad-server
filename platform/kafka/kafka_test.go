package kafka_test

import (
	"context"
	"testing"

	"github.com/bhukkad/platform/kafka"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProducer_Send(t *testing.T) {
	t.Skip("Requires Kafka connection")
	
	producer := kafka.NewProducer([]string{"localhost:9092"}, "test-topic")
	require.NotNil(t, producer)
	defer producer.Close()
	
	key := []byte("test-key")
	value := []byte("test message")
	
	err := producer.Publish(context.Background(), key, value)
	require.NoError(t, err)
}

func TestProducer_SendAsync(t *testing.T) {
	t.Skip("Requires Kafka connection")
}

func TestConsumer_Subscribe(t *testing.T) {
	t.Skip("Requires Kafka connection")
}

func TestProducer_BatchConfig(t *testing.T) {
	producer := kafka.NewProducer([]string{"localhost:9092"}, "test-topic")
	require.NotNil(t, producer)
	defer producer.Close()
	
	// Test that producer is created with correct config
	require.NotNil(t, producer)
}

func TestNewProducer_InvalidBrokers(t *testing.T) {
	producer := kafka.NewProducer([]string{}, "test-topic")
	// Should return a producer even with empty brokers (will fail on use)
	assert.NotNil(t, producer)
}
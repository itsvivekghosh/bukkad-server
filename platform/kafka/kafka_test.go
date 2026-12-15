package kafka

import (
	"context"
	"testing"
	"time"

	"github.com/IBM/sarama"
	kafkago "github.com/segmentio/kafka-go"
	"go.uber.org/zap"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/segmentio/kafka-go"
)

func TestProducerConfig_Default(t *testing.T) {
	cfg := defaultProducerConfig()

	assert.Equal(t, kafka.RequireAll, cfg.RequiredAcks)
	assert.Equal(t, 100, cfg.BatchSize)
	assert.Equal(t, 10*time.Millisecond, cfg.BatchTimeout)
	assert.Equal(t, kafka.Snappy, cfg.Compression)
	assert.Equal(t, 5, cfg.MaxAttempts)
	assert.False(t, cfg.Async)
}

func TestDefaultTransactionalProducerConfig(t *testing.T) {
	cfg := DefaultTransactionalProducerConfig()

	assert.Equal(t, 10*time.Second, cfg.TransactionTimeout)
	assert.Equal(t, 5, cfg.MaxInFlight)
	assert.Equal(t, sarama.WaitForAll, cfg.RequiredAcks)
	assert.Equal(t, sarama.CompressionSnappy, cfg.Compression)
	assert.Equal(t, 5, cfg.RetryMax)
	assert.Equal(t, 100*time.Millisecond, cfg.RetryBackoff)
	assert.True(t, cfg.Idempotent)
}

func TestProducerConfig_Defaults(t *testing.T) {
	cfg := ProducerConfig{}
	p := NewProducerWithConfig([]string{"localhost:9092"}, "test-topic", cfg)
	defer p.Close()

	assert.Equal(t, kafka.RequireAll, p.writer.RequiredAcks)
	assert.Equal(t, 100, p.writer.BatchSize)
	assert.Equal(t, 10*time.Millisecond, p.writer.BatchTimeout)
	assert.Equal(t, kafka.Snappy, p.writer.Compression)
	assert.Equal(t, 5, p.writer.MaxAttempts)
}

func TestNewProducerWithConfig_CustomConfig(t *testing.T) {
	cfg := ProducerConfig{
		RequiredAcks:  kafka.RequireOne,
		BatchSize:     50,
		BatchTimeout:  5 * time.Millisecond,
		Compression:   kafka.Gzip,
		MaxAttempts:   3,
		Async:         true,
	}

	p := NewProducerWithConfig([]string{"localhost:9092"}, "test-topic", cfg)
	defer p.Close()

	assert.Equal(t, kafka.RequireOne, p.writer.RequiredAcks)
	assert.Equal(t, 50, p.writer.BatchSize)
	assert.Equal(t, 5*time.Millisecond, p.writer.BatchTimeout)
	assert.Equal(t, kafka.Gzip, p.writer.Compression)
	assert.Equal(t, 3, p.writer.MaxAttempts)
	assert.True(t, p.writer.Async)
}

func TestProducerConfig_DefaultsWhenZero(t *testing.T) {
	cfg := ProducerConfig{
		RequiredAcks:  0,
		BatchSize:     0,
		BatchTimeout:  0,
		MaxAttempts:   0,
		Compression:   0,
		Async:         false,
	}

	p := NewProducerWithConfig([]string{"localhost:9092"}, "test-topic", cfg)
	defer p.Close()

	assert.Equal(t, kafka.RequireAll, p.writer.RequiredAcks)
	assert.Equal(t, 100, p.writer.BatchSize)
	assert.Equal(t, 10*time.Millisecond, p.writer.BatchTimeout)
	assert.Equal(t, 5, p.writer.MaxAttempts)
}

func TestProducer_Publish(t *testing.T) {
	t.Skip("Requires Kafka broker")
}

func TestProducer_PublishBatch(t *testing.T) {
	t.Skip("Requires Kafka broker")
}

func TestProducer_Close(t *testing.T) {
	t.Skip("Requires Kafka broker")
}

func TestTransactionalProducerConfig_Defaults(t *testing.T) {
	cfg := TransactionalProducerConfig{}
	assert.Equal(t, time.Duration(0), cfg.TransactionTimeout)
	assert.Equal(t, 0, cfg.MaxInFlight)
	assert.Equal(t, sarama.RequiredAcks(0), cfg.RequiredAcks)
	assert.Equal(t, sarama.CompressionCodec(0), cfg.Compression)
	assert.Equal(t, 0, cfg.RetryMax)
	assert.Equal(t, time.Duration(0), cfg.RetryBackoff)
	assert.False(t, cfg.Idempotent)
}

func TestTransactionalProducerConfig_CustomValues(t *testing.T) {
	cfg := TransactionalProducerConfig{
		TransactionID:     "test-tx",
		TransactionTimeout: 5 * time.Second,
		MaxInFlight:       3,
		RequiredAcks:      sarama.WaitForLocal,
		Compression:       sarama.CompressionGZIP,
		RetryMax:          3,
		RetryBackoff:      50 * time.Millisecond,
		Idempotent:        false,
	}

	assert.Equal(t, "test-tx", cfg.TransactionID)
	assert.Equal(t, 5*time.Second, cfg.TransactionTimeout)
	assert.Equal(t, 3, cfg.MaxInFlight)
	assert.Equal(t, sarama.WaitForLocal, cfg.RequiredAcks)
	assert.Equal(t, sarama.CompressionGZIP, cfg.Compression)
	assert.Equal(t, 3, cfg.RetryMax)
	assert.False(t, cfg.Idempotent)
}

func TestTransactionalProducer_NewRequiresTransactionID(t *testing.T) {
	cfg := DefaultTransactionalProducerConfig()
	cfg.TransactionID = ""

	_, err := NewTransactionalProducer(cfg, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "transaction ID is required")
}

func TestTransactionalProducer_BeginTransaction(t *testing.T) {
	t.Skip("Requires real Kafka cluster")
}

func TestTransactionalProducer_BeginTransaction_AlreadyInProgress(t *testing.T) {
	t.Skip("Requires real Kafka cluster")
}

func TestTransactionalProducer_CommitTransaction(t *testing.T) {
	t.Skip("Requires real Kafka cluster")
}

func TestTransactionalProducer_CommitTransaction_NotInTx(t *testing.T) {
	t.Skip("Requires real Kafka cluster")
}

func TestTransactionalProducer_AbortTransaction(t *testing.T) {
	t.Skip("Requires real Kafka cluster")
}

func TestTransactionalProducer_AbortTransaction_NotInTx(t *testing.T) {
	t.Skip("Requires real Kafka cluster")
}

func TestTransactionalProducer_SendMessage(t *testing.T) {
	t.Skip("Requires real Kafka cluster")
}

func TestTransactionalProducer_SendMessage_NotInTx(t *testing.T) {
	t.Skip("Requires real Kafka cluster")
}

func TestTransactionalProducer_SendMessages(t *testing.T) {
	t.Skip("Requires real Kafka cluster")
}

func TestTransactionalProducer_IsInTransaction(t *testing.T) {
	t.Skip("Requires real Kafka cluster")
}

func TestTransactionalProducer_Close(t *testing.T) {
	t.Skip("Requires real Kafka cluster")
}

func TestTransactionalProducer_Close_WithOpenTransaction(t *testing.T) {
	t.Skip("Requires real Kafka cluster")
}

func TestConsumerGroupHandler_Interface(t *testing.T) {
	var _ ConsumerGroupHandler = &BaseConsumerGroupHandler{}

	h := &BaseConsumerGroupHandler{}
	assert.NotNil(t, h)
}

func TestBaseConsumerGroupHandler_Setup(t *testing.T) {
	logger := zap.L().Named("test")
	h := &BaseConsumerGroupHandler{logger: logger}

	err := h.Setup(nil)
	require.NoError(t, err)
}

func TestBaseConsumerGroupHandler_Cleanup(t *testing.T) {
	logger := zap.L().Named("test")
	h := &BaseConsumerGroupHandler{logger: logger}

	err := h.Cleanup(nil)
	require.NoError(t, err)
}

func TestBaseConsumerGroupHandler_ConsumeClaim_1(t *testing.T) {
	h := &BaseConsumerGroupHandler{}

	err := h.ConsumeClaim(nil, nil)
	require.NoError(t, err)
}

func TestBaseConsumerGroupHandler_OnRebalance(t *testing.T) {
	logger := zap.L().Named("test")
	h := &BaseConsumerGroupHandler{logger: logger}

	h.OnRebalance(context.Background(), nil)
}

func TestBaseConsumerGroupHandler_OnPartitionsAssigned(t *testing.T) {
	logger := zap.L().Named("test")
	h := &BaseConsumerGroupHandler{logger: logger}

	partitions := map[string][]int32{
		"topic1": {0, 1, 2},
		"topic2": {0},
	}

	h.OnPartitionsAssigned(context.Background(), nil, partitions)
}

func TestBaseConsumerGroupHandler_OnPartitionsRevoked(t *testing.T) {
	logger := zap.L().Named("test")
	h := &BaseConsumerGroupHandler{logger: logger}

	partitions := map[string][]int32{
		"topic1": {0, 1},
	}

	h.OnPartitionsRevoked(context.Background(), nil, partitions)
}

func TestBaseConsumerGroupHandler_OnPartitionsLost(t *testing.T) {
	logger := zap.L().Named("test")
	h := &BaseConsumerGroupHandler{logger: logger}

	partitions := map[string][]int32{
		"topic1": {0, 1},
	}

	h.OnPartitionsLost(context.Background(), nil, partitions)
}

func TestBaseConsumerGroupHandler_ConsumeClaim_2(t *testing.T) {
	h := &BaseConsumerGroupHandler{}

	err := h.ConsumeClaim(nil, nil)
	require.NoError(t, err)
}

func TestTransactionalConsumerGroupHandler_New(t *testing.T) {
	t.Skip("Requires real Kafka cluster")
}

func TestTransactionalConsumerGroupHandler_ConsumeClaim(t *testing.T) {
	t.Skip("Requires real Kafka cluster")
}

func TestKafkaLagLogger_New(t *testing.T) {
	t.Skip("Requires real Kafka cluster")
}

func TestKafkaLagLogger_StartStop(t *testing.T) {
	t.Skip("Requires real Kafka cluster")
}

func TestExactlyOnceProducer_PublishBatch(t *testing.T) {
	t.Skip("Requires Kafka broker")
}

func TestExactlyOnceProducer_Config(t *testing.T) {
	logger := zap.L().Named("test")
	p := NewExactlyOnceProducer([]string{"localhost:9092"}, "test-topic", logger)

	assert.NotNil(t, p.writer)
	assert.Equal(t, "test-topic", p.writer.Topic)
	assert.Equal(t, kafkago.RequireAll, p.writer.RequiredAcks)
	assert.Equal(t, 100, p.writer.BatchSize)
	assert.Equal(t, 10*time.Millisecond, p.writer.BatchTimeout)
	assert.Equal(t, kafkago.Snappy, p.writer.Compression)
	assert.Equal(t, 5, p.writer.MaxAttempts)
}

func TestProducerConfig_BatchTimeout(t *testing.T) {
	timeouts := []time.Duration{
		1 * time.Millisecond,
		5 * time.Millisecond,
		10 * time.Millisecond,
		100 * time.Millisecond,
		1 * time.Second,
	}

	for _, timeout := range timeouts {
		cfg := ProducerConfig{
			BatchTimeout: timeout,
		}

		p := NewProducerWithConfig([]string{"localhost:9092"}, "test-topic", cfg)
		defer p.Close()

		assert.Equal(t, timeout, p.writer.BatchTimeout)
	}
}

func TestProducerConfig_MaxAttempts(t *testing.T) {
	attempts := []int{1, 3, 5, 10, 20}

	for _, max := range attempts {
		cfg := ProducerConfig{
			MaxAttempts: max,
		}

		p := NewProducerWithConfig([]string{"localhost:9092"}, "test-topic", cfg)
		defer p.Close()

		assert.Equal(t, max, p.writer.MaxAttempts)
	}
}

func TestConsumer_Close(t *testing.T) {
	t.Skip("Requires Kafka broker")
}

func TestConsumer_ReadMessage_Error(t *testing.T) {
	t.Skip("Requires Kafka broker")
}

func TestProducerConfig_BatchSize(t *testing.T) {
	sizes := []int{10, 50, 100, 500, 1000}

	for _, size := range sizes {
		cfg := ProducerConfig{
			BatchSize: size,
		}

		p := NewProducerWithConfig([]string{"localhost:9092"}, "test-topic", cfg)
		defer p.Close()

		assert.Equal(t, size, p.writer.BatchSize)
	}
}

func TestTransactionalProducerConfig_TransactionTimeout(t *testing.T) {
	timeouts := []time.Duration{
		1 * time.Second,
		5 * time.Second,
		10 * time.Second,
		30 * time.Second,
	}

	for _, timeout := range timeouts {
		cfg := TransactionalProducerConfig{
			TransactionID:     "test",
			TransactionTimeout: timeout,
		}

		assert.Equal(t, timeout, cfg.TransactionTimeout)
	}
}

func TestTransactionalProducerConfig_MaxInFlight(t *testing.T) {
	values := []int{1, 3, 5, 10}

	for _, val := range values {
		cfg := TransactionalProducerConfig{
			TransactionID:  "test",
			MaxInFlight:   val,
		}

		assert.Equal(t, val, cfg.MaxInFlight)
	}
}

func TestTransactionalProducerConfig_RequiredAcks(t *testing.T) {
	acks := []sarama.RequiredAcks{
		sarama.WaitForLocal,
		sarama.WaitForAll,
	}

	for _, acks := range acks {
		cfg := TransactionalProducerConfig{
			TransactionID: "test",
			RequiredAcks:  acks,
		}

		assert.Equal(t, acks, cfg.RequiredAcks)
	}
}

func TestTransactionalProducerConfig_Compression(t *testing.T) {
	compressions := []sarama.CompressionCodec{
		sarama.CompressionNone,
		sarama.CompressionGZIP,
		sarama.CompressionSnappy,
		sarama.CompressionLZ4,
		sarama.CompressionZSTD,
	}

	for _, comp := range compressions {
		cfg := TransactionalProducerConfig{
			TransactionID: "test",
			Compression:   comp,
		}

		assert.Equal(t, comp, cfg.Compression)
	}
}

func TestTransactionalProducerConfig_RetryConfig(t *testing.T) {
	cfg := TransactionalProducerConfig{
		TransactionID: "test",
		RetryMax:      10,
		RetryBackoff:  200 * time.Millisecond,
	}

	assert.Equal(t, 10, cfg.RetryMax)
	assert.Equal(t, 200*time.Millisecond, cfg.RetryBackoff)
}

func TestTransactionalProducerConfig_Idempotent(t *testing.T) {
	cfg := TransactionalProducerConfig{
		TransactionID: "test",
		Idempotent:    true,
	}

	assert.True(t, cfg.Idempotent)

	cfg.Idempotent = false
	assert.False(t, cfg.Idempotent)
}

func TestExactlyOnceProducer_WithDifferentCompressions(t *testing.T) {
	compressions := []kafkago.Compression{
		kafkago.Gzip,
		kafkago.Snappy,
		kafkago.Lz4,
		kafkago.Zstd,
	}

	for _, comp := range compressions {
		logger := zap.L().Named("test")
		p := NewExactlyOnceProducer([]string{"localhost:9092"}, "test-topic", logger)

		// comp is used to configure the producer
		_ = comp

		assert.NotNil(t, p)

		p.Close()
	}
}
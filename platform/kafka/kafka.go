package kafka

import (
	"context"
	"time"

	"github.com/segmentio/kafka-go"
)

// ProducerConfig tunes the writer for high-throughput, durable delivery.
type ProducerConfig struct {
	// RequiredAcks controls durability. Defaults to RequireAll (safe).
	RequiredAcks kafka.RequiredAcks
	// BatchSize is the max messages per batch. Defaults to 100.
	BatchSize int
	// BatchTimeout is the max time to wait before flushing a partial batch.
	BatchTimeout time.Duration
	// Compression is the codec (none, gzip, snappy, lz4, zstd).
	Compression kafka.Compression
	// MaxAttempts bounds retries per message (0 = unlimited, not recommended).
	MaxAttempts int
	// Async allows pipelined writes (fire-and-forget at the API level).
	Async bool
}

func defaultProducerConfig() ProducerConfig {
	return ProducerConfig{
		RequiredAcks: kafka.RequireAll,
		BatchSize:    100,
		BatchTimeout: 10 * time.Millisecond,
		Compression:  kafka.Snappy,
		MaxAttempts:  5,
		Async:        false,
	}
}

type Producer struct {
	writer *kafka.Writer
}

// NewProducer creates a durable, batched producer with safe defaults.
func NewProducer(brokers []string, topic string) *Producer {
	return NewProducerWithConfig(brokers, topic, defaultProducerConfig())
}

// NewProducerWithConfig creates a producer with explicit tuning.
func NewProducerWithConfig(brokers []string, topic string, cfg ProducerConfig) *Producer {
	if cfg.RequiredAcks == 0 {
		cfg.RequiredAcks = kafka.RequireAll
	}
	if cfg.BatchSize <= 0 {
		cfg.BatchSize = 100
	}
	if cfg.BatchTimeout <= 0 {
		cfg.BatchTimeout = 10 * time.Millisecond
	}
	if cfg.MaxAttempts <= 0 {
		cfg.MaxAttempts = 5
	}
	if cfg.Compression == 0 {
		cfg.Compression = kafka.Snappy
	}
	return &Producer{
		writer: &kafka.Writer{
			Addr:         kafka.TCP(brokers...),
			Topic:        topic,
			Balancer:     &kafka.LeastBytes{},
			RequiredAcks: cfg.RequiredAcks,
			Async:        cfg.Async,
			BatchSize:    cfg.BatchSize,
			BatchTimeout: cfg.BatchTimeout,
			Compression:  cfg.Compression,
			MaxAttempts:  cfg.MaxAttempts,
			// Bounded write timeout so a stalled broker cannot block forever.
			WriteTimeout: 10 * time.Second,
			ReadTimeout:  10 * time.Second,
		},
	}
}

func (p *Producer) Publish(ctx context.Context, key, value []byte) error {
	return p.writer.WriteMessages(ctx, kafka.Message{
		Key:   key,
		Value: value,
	})
}

// PublishBatch writes multiple messages in one call (more efficient at high TPS).
func (p *Producer) PublishBatch(ctx context.Context, msgs ...kafka.Message) error {
	return p.writer.WriteMessages(ctx, msgs...)
}

func (p *Producer) Close() error {
	return p.writer.Close()
}

type Consumer struct {
	reader *kafka.Reader
}

func NewConsumer(brokers []string, topic, groupID string) *Consumer {
	return &Consumer{
		reader: kafka.NewReader(kafka.ReaderConfig{
			Brokers: brokers,
			Topic:   topic,
			GroupID: groupID,
			MinBytes: 10e3,
			MaxBytes: 10e6,
			// Bounded read/commit behaviour for high throughput.
			CommitInterval: 100 * time.Millisecond,
			MaxWait:        1 * time.Second,
		}),
	}
}

func (c *Consumer) ReadMessage(ctx context.Context) (key, value []byte, err error) {
	msg, err := c.reader.ReadMessage(ctx)
	return msg.Key, msg.Value, err
}

func (c *Consumer) Close() error {
	return c.reader.Close()
}
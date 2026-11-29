package kafka

import (
	"context"
	"fmt"
	"time"

	"github.com/segmentio/kafka-go"
)

// ProducerInterface defines the interface for Kafka producer
type ProducerInterface interface {
	Write(ctx context.Context, key, value []byte) error
	WriteBatch(ctx context.Context, messages ...Message) error
	Close() error
}

// Producer wraps kafka.Writer with additional functionality
type Producer struct {
	writer *kafka.Writer
}

// Ensure Producer implements ProducerInterface
var _ ProducerInterface = (*Producer)(nil)

type KafkaConfig struct {
	Brokers []string
	Topic   string
}

type Message = kafka.Message

func NewProducer(cfg KafkaConfig) (*Producer, error) {
	writer := &kafka.Writer{
		Addr:         kafka.TCP(cfg.Brokers...),
		Topic:        cfg.Topic,
		Balancer:     &kafka.LeastBytes{},
		BatchSize:    100,
		BatchTimeout: 10 * time.Millisecond,
		RequiredAcks: kafka.RequireOne,
		Async:        false,
	}

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	conn, err := kafka.DialLeader(ctx, "tcp", cfg.Brokers[0], cfg.Topic, 0)
	if err != nil {
		return nil, fmt.Errorf("kafka connection test: %w", err)
	}
	conn.Close()

	return &Producer{writer: writer}, nil
}

func (p *Producer) Write(ctx context.Context, key, value []byte) error {
	return p.writer.WriteMessages(ctx, Message{
		Key:   key,
		Value: value,
	})
}

func (p *Producer) WriteBatch(ctx context.Context, messages ...Message) error {
	return p.writer.WriteMessages(ctx, messages...)
}

func (p *Producer) Close() error {
	return p.writer.Close()
}

// ReaderConfig holds configuration for Kafka reader
type ReaderConfig struct {
	Brokers        []string
	GroupID        string
	Topics         []string
	MinBytes       int
	MaxBytes       int
	MaxWait        time.Duration
	CommitInterval time.Duration
	StartOffset    int64
}

type Reader struct {
	reader *kafka.Reader
}

func NewReader(cfg ReaderConfig) *Reader {
	if cfg.MinBytes == 0 {
		cfg.MinBytes = 10e3 // 10KB
	}
	if cfg.MaxBytes == 0 {
		cfg.MaxBytes = 10e6 // 10MB
	}
	if cfg.MaxWait == 0 {
		cfg.MaxWait = time.Second
	}
	if cfg.CommitInterval == 0 {
		cfg.CommitInterval = time.Second
	}
	if cfg.StartOffset == 0 {
		cfg.StartOffset = kafka.LastOffset
	}

	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:        cfg.Brokers,
		GroupID:        cfg.GroupID,
		Topic:          cfg.Topics[0],
		MinBytes:       cfg.MinBytes,
		MaxBytes:       cfg.MaxBytes,
		MaxWait:        cfg.MaxWait,
		CommitInterval: cfg.CommitInterval,
		StartOffset:    cfg.StartOffset,
	})

	return &Reader{reader: reader}
}

func (r *Reader) FetchMessage(ctx context.Context) (Message, error) {
	return r.reader.FetchMessage(ctx)
}

func (r *Reader) CommitMessages(ctx context.Context, msgs ...Message) error {
	return r.reader.CommitMessages(ctx, msgs...)
}

func (r *Reader) Close() error {
	return r.reader.Close()
}

func (r *Reader) Config() *kafka.ReaderConfig {
	cfg := r.reader.Config()
	return &cfg
}
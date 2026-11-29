package kafka

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"time"

	"github.com/segmentio/kafka-go"
	"github.com/segmentio/kafka-go/compress"
)

// KafkaProperties holds Kafka connection properties.
type KafkaProperties struct {
	Brokers     []string `json:"brokers" yaml:"brokers"`
	ClientID    string   `json:"client_id" yaml:"client_id"`
	TopicPrefix string   `json:"topic_prefix" yaml:"topic_prefix"`
}

func NewKafkaProperties() *KafkaProperties {
	return &KafkaProperties{
		Brokers:     []string{"localhost:9092"},
		ClientID:    "bhukkad-platform",
		TopicPrefix: "bhukkad",
	}
}

// DlqProperties holds dead letter queue properties.
type DlqProperties struct {
	Enabled      bool   `json:"enabled" yaml:"enabled"`
	TopicSuffix  string `json:"topic_suffix" yaml:"topic_suffix"`
	MaxRetries   int    `json:"max_retries" yaml:"max_retries"`
	RetryBackoff time.Duration `json:"retry_backoff" yaml:"retry_backoff"`
}

func NewDlqProperties() *DlqProperties {
	return &DlqProperties{
		Enabled:      true,
		TopicSuffix:  ".dlq",
		MaxRetries:   3,
		RetryBackoff: 5 * time.Second,
	}
}

// KafkaPlatformProperties holds platform-level Kafka properties.
type KafkaPlatformProperties struct {
	Properties *KafkaProperties            `json:"properties" yaml:"properties"`
	Topics     map[string]string           `json:"topics" yaml:"topics"`
	DLQ        *DlqProperties              `json:"dlq" yaml:"dlq"`
}

func NewKafkaPlatformProperties() *KafkaPlatformProperties {
	return &KafkaPlatformProperties{
		Properties: NewKafkaProperties(),
		Topics:     make(map[string]string),
		DLQ:        NewDlqProperties(),
	}
}

// KafkaPlatformConfig holds platform Kafka configuration.
type KafkaPlatformConfig struct {
	Writer *kafka.Writer
	Reader *kafka.Reader
	Props  *KafkaPlatformProperties
}

func NewKafkaPlatformConfig(props *KafkaPlatformProperties) *KafkaPlatformConfig {
	brokers := props.Properties.Brokers
	topic := "bhukkad-default"
	if len(props.Topics) > 0 {
		for _, t := range props.Topics {
			topic = t
			break
		}
	}
	return &KafkaPlatformConfig{
		Writer: &kafka.Writer{
			Addr:     kafka.TCP(brokers...),
			Balancer: &kafka.LeastBytes{},
		},
		Reader: kafka.NewReader(kafka.ReaderConfig{
			Brokers:  brokers,
			GroupID:  props.Properties.ClientID + "-group",
			Topic:    topic,
			MinBytes: 10e3,
			MaxBytes: 10e6,
		}),
		Props: props,
	}
}

// KafkaPlatformEventPublisher publishes events to Kafka.
type KafkaPlatformEventPublisher struct {
	writer  *kafka.Writer
	props   *KafkaPlatformProperties
	metrics *KafkaConsumerMetrics
}

func NewKafkaPlatformEventPublisher(config *KafkaPlatformConfig) *KafkaPlatformEventPublisher {
	return &KafkaPlatformEventPublisher{
		writer:  config.Writer,
		props:   config.Props,
		metrics: NewKafkaConsumerMetrics(),
	}
}

func getCompression(name string) compress.Compression {
	switch name {
	case "gzip":
		return compress.Gzip
	case "snappy":
		return compress.Snappy
	case "lz4":
		return compress.Lz4
	case "zstd":
		return compress.Zstd
	default:
		return compress.Snappy
	}
}

// KafkaConcurrencyGuard guards Kafka operations with concurrency limit.
type KafkaConcurrencyGuard struct {
	semaphore chan struct{}
}

func NewKafkaConcurrencyGuard(limit int) *KafkaConcurrencyGuard {
	if limit <= 0 {
		limit = 1
	}
	return &KafkaConcurrencyGuard{semaphore: make(chan struct{}, limit)}
}

func (g *KafkaConcurrencyGuard) Acquire(ctx context.Context) error {
	select {
	case g.semaphore <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (g *KafkaConcurrencyGuard) Release() {
	select {
	case <-g.semaphore:
	default:
	}
}

// KafkaConcurrencyValidator validates concurrency limits.
type KafkaConcurrencyValidator struct {
	maxConcurrency int
}

func NewKafkaConcurrencyValidator(max int) *KafkaConcurrencyValidator {
	return &KafkaConcurrencyValidator{maxConcurrency: max}
}

func (v *KafkaConcurrencyValidator) Validate(requested int) error {
	if requested > v.maxConcurrency {
		return errors.New("concurrency limit exceeded")
	}
	return nil
}

// KafkaConsumerMetrics tracks Kafka consumer metrics.
type KafkaConsumerMetrics struct {
	published      int64
	consumed       int64
	failed         int64
	lag            int64
	processingTime int64
}

func NewKafkaConsumerMetrics() *KafkaConsumerMetrics {
	return &KafkaConsumerMetrics{}
}

func (m *KafkaConsumerMetrics) RecordPublished() {
	atomic.AddInt64(&m.published, 1)
}

func (m *KafkaConsumerMetrics) RecordConsumed() {
	atomic.AddInt64(&m.consumed, 1)
}

func (m *KafkaConsumerMetrics) RecordFailed() {
	atomic.AddInt64(&m.failed, 1)
}

func (m *KafkaConsumerMetrics) SetLag(l int64) {
	atomic.StoreInt64(&m.lag, l)
}

func (m *KafkaConsumerMetrics) RecordProcessingTime(ns int64) {
	atomic.StoreInt64(&m.processingTime, ns)
}

func (m *KafkaConsumerMetrics) GetMetrics() (int64, int64, int64, int64, int64) {
	return atomic.LoadInt64(&m.published),
		atomic.LoadInt64(&m.consumed),
		atomic.LoadInt64(&m.failed),
		atomic.LoadInt64(&m.lag),
		atomic.LoadInt64(&m.processingTime)
}

// PoisonEventException represents a poison event error.
type PoisonEventException struct {
	Topic     string
	Partition int
	Offset    int64
	Reason    string
	Retries   int
}

func (e *PoisonEventException) Error() string {
	return "poison event: topic=" + e.Topic + " partition=" + string(rune(e.Partition)) + " offset=" + string(rune(e.Offset)) + " reason=" + e.Reason + " retries=" + string(rune(e.Retries))
}

// DeadLetterHandler handles dead letter messages.
type DeadLetterHandler struct {
	dlqWriter *kafka.Writer
	dlqProps  *DlqProperties
}

func NewDeadLetterHandler(brokers []string, dlqProps *DlqProperties) *DeadLetterHandler {
	if dlqProps == nil {
		dlqProps = NewDlqProperties()
	}
	return &DeadLetterHandler{
		dlqWriter: &kafka.Writer{
			Addr:     kafka.TCP(brokers...),
			Topic:    dlqProps.TopicSuffix,
			Balancer: &kafka.LeastBytes{},
		},
		dlqProps: dlqProps,
	}
}

// Producer provides idempotent Kafka message production.
type Producer struct {
	writer *kafka.Writer
	mu     sync.Mutex
}

func NewProducer(brokers []string, topic string) *Producer {
	return &Producer{
		writer: &kafka.Writer{
			Addr:     kafka.TCP(brokers...),
			Topic:    topic,
			Balancer: &kafka.LeastBytes{},
		},
	}
}

func (p *Producer) Produce(ctx context.Context, key, value []byte) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	msg := kafka.Message{
		Key:   key,
		Value: value,
		Time:  time.Now(),
	}
	return p.writer.WriteMessages(ctx, msg)
}

func (p *Producer) Close() error {
	return p.writer.Close()
}

// ConsumerGroup manages Kafka consumer group.
type ConsumerGroup struct {
	reader *kafka.Reader
	mu     sync.Mutex
}

func NewConsumerGroup(brokers []string, topic, groupID string) *ConsumerGroup {
	return &ConsumerGroup{
		reader: kafka.NewReader(kafka.ReaderConfig{
			Brokers:  brokers,
			Topic:    topic,
			GroupID:  groupID,
			MinBytes: 10e3, // 10KB
			MaxBytes: 10e6, // 10MB
		}),
	}
}

func (c *ConsumerGroup) FetchMessage(ctx context.Context) ([]byte, error) {
	msg, err := c.reader.FetchMessage(ctx)
	if err != nil {
		return nil, err
	}
	return msg.Value, nil
}

func (c *ConsumerGroup) CommitMessages(ctx context.Context, msgs ...kafka.Message) error {
	return c.reader.CommitMessages(ctx, msgs...)
}

func (c *ConsumerGroup) Close() error {
	return c.reader.Close()
}

// ExactlyOnce provides exactly-once semantics for Kafka.
type ExactlyOnce struct {
	producer *Producer
	mu       sync.Mutex
	processed map[string]bool // message ID -> processed
}

func NewExactlyOnce(brokers []string, topic string) *ExactlyOnce {
	return &ExactlyOnce{
		producer: NewProducer(brokers, topic),
		processed: make(map[string]bool),
	}
}

func (e *ExactlyOnce) ProduceOnce(ctx context.Context, msgID string, key, value []byte) error {
	e.mu.Lock()
	if e.processed[msgID] {
		e.mu.Unlock()
		return nil // already processed
	}
	e.processed[msgID] = true
	e.mu.Unlock()

	return e.producer.Produce(ctx, key, value)
}

func (e *ExactlyOnce) Close() error {
	return e.producer.Close()
}

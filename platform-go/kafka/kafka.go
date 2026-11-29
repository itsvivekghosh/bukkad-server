package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/segmentio/kafka-go"
	"github.com/rs/zerolog/log"
)

// Producer wraps kafka.Writer with additional functionality
type Producer struct {
	writer  *kafka.Writer
	topic   string
	metrics *ProducerMetrics
	mu      sync.RWMutex
}

// ProducerMetrics holds producer metrics
type ProducerMetrics struct {
	MessagesSent   int64
	MessagesFailed int64
	BytesSent      int64
	mu             sync.RWMutex
}

// ProducerConfig holds Kafka producer configuration
type ProducerConfig struct {
	Brokers          []string
	Topic            string
	Acks             string
	Retries          int
	BatchSize        int
	BatchTimeout     time.Duration
	Compression      string
	MaxMessageBytes  int
	Idempotent       bool
	Async            bool
	RequiredAcks     kafka.RequiredAcks
	CompressionCodec kafka.Compression
}

// DefaultProducerConfig returns default producer configuration
func DefaultProducerConfig() ProducerConfig {
	return ProducerConfig{
		Acks:          "all",
		Retries:       3,
		BatchSize:     16384,
		BatchTimeout:  10 * time.Millisecond,
		Compression:   "snappy",
		MaxMessageBytes: 1000000,
		Idempotent:    true,
		Async:         false,
	}
}

// NewProducer creates a new Kafka producer
func NewProducer(cfg ProducerConfig) (*Producer, error) {
	// Parse compression
	var compression kafka.Compression
	switch cfg.Compression {
	case "gzip":
		compression = kafka.Gzip
	case "snappy":
		compression = kafka.Snappy
	case "lz4":
		compression = kafka.Lz4
	case "zstd":
		compression = kafka.Zstd
	default:
		compression = kafka.Snappy
	}

	// Parse required acks
	var requiredAcks kafka.RequiredAcks
	switch cfg.Acks {
	case "all", "-1":
		requiredAcks = kafka.RequireAll
	case "1":
		requiredAcks = kafka.RequireOne
	case "0":
		requiredAcks = kafka.RequireNone
	default:
		requiredAcks = kafka.RequireAll
	}

	writer := &kafka.Writer{
		Addr:         kafka.TCP(cfg.Brokers...),
		Topic:        cfg.Topic,
		Balancer:     &kafka.LeastBytes{},
		BatchSize:    cfg.BatchSize,
		BatchTimeout: cfg.BatchTimeout,
		RequiredAcks: requiredAcks,
		Async:        cfg.Async,
		Compression:  compression,
		MaxAttempts:  cfg.Retries + 1,
		Logger:       kafka.LoggerFunc(func(s string, args ...interface{}) { log.Debug().Msgf(s, args...) }),
		ErrorLogger:  kafka.LoggerFunc(func(s string, args ...interface{}) { log.Error().Msgf(s, args...) }),
	}

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	conn, err := kafka.DialLeader(ctx, "tcp", cfg.Brokers[0], cfg.Topic, 0)
	if err != nil {
		return nil, fmt.Errorf("kafka connection test: %w", err)
	}
	conn.Close()

	p := &Producer{
		writer: writer,
		topic:  cfg.Topic,
		metrics: &ProducerMetrics{},
	}

	log.Info().
		Strs("brokers", cfg.Brokers).
		Str("topic", cfg.Topic).
		Msg("Kafka producer created successfully")

	return p, nil
}

// Write writes a message to Kafka
func (p *Producer) Write(ctx context.Context, key, value []byte) error {
	p.metrics.mu.Lock()
	defer p.metrics.mu.Unlock()

	err := p.writer.WriteMessages(ctx, kafka.Message{
		Key:   key,
		Value: value,
		Time:  time.Now(),
	})

	if err != nil {
		p.metrics.MessagesFailed++
		return err
	}

	p.metrics.MessagesSent++
	p.metrics.BytesSent += int64(len(value))
	return nil
}

// WriteWithHeaders writes a message with headers
func (p *Producer) WriteWithHeaders(ctx context.Context, key, value []byte, headers []kafka.Header) error {
	p.metrics.mu.Lock()
	defer p.metrics.mu.Unlock()

	err := p.writer.WriteMessages(ctx, kafka.Message{
		Key:     key,
		Value:   value,
		Headers: headers,
		Time:    time.Now(),
	})

	if err != nil {
		p.metrics.MessagesFailed++
		return err
	}

	p.metrics.MessagesSent++
	p.metrics.BytesSent += int64(len(value))
	return nil
}

// WriteJSON writes a JSON-serializable value to Kafka
func (p *Producer) WriteJSON(ctx context.Context, key string, value interface{}) error {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("marshal json: %w", err)
	}
	return p.Write(ctx, []byte(key), data)
}

// WriteBatch writes multiple messages in a batch
func (p *Producer) WriteBatch(ctx context.Context, messages ...kafka.Message) error {
	p.metrics.mu.Lock()
	defer p.metrics.mu.Unlock()

	for i := range messages {
		if messages[i].Time.IsZero() {
			messages[i].Time = time.Now()
		}
		p.metrics.BytesSent += int64(len(messages[i].Value))
	}

	err := p.writer.WriteMessages(ctx, messages...)
	if err != nil {
		p.metrics.MessagesFailed += int64(len(messages))
		return err
	}

	p.metrics.MessagesSent += int64(len(messages))
	return nil
}

// WriteBatchJSON writes multiple JSON-serializable values in a batch
func (p *Producer) WriteBatchJSON(ctx context.Context, messages []KafkaMessage) error {
	kafkaMessages := make([]kafka.Message, len(messages))
	for i, m := range messages {
		data, err := json.Marshal(m.Value)
		if err != nil {
			return fmt.Errorf("marshal message %d: %w", i, err)
		}
		kafkaMessages[i] = kafka.Message{
			Key:   []byte(m.Key),
			Value: data,
			Time:  time.Now(),
		}
		if m.Headers != nil {
			kafkaMessages[i].Headers = m.Headers
		}
	}

	return p.WriteBatch(ctx, kafkaMessages...)
}

// KafkaMessage represents a message for batch writing
type KafkaMessage struct {
	Key     string
	Value   interface{}
	Headers []kafka.Header
}

// GetMetrics returns producer metrics
func (p *Producer) GetMetrics() (sent, failed, bytes int64) {
	p.metrics.mu.RLock()
	defer p.metrics.mu.RUnlock()
	return p.metrics.MessagesSent, p.metrics.MessagesFailed, p.metrics.BytesSent
}

// Close closes the producer
func (p *Producer) Close() error {
	log.Info().
		Int64("messages_sent", p.metrics.MessagesSent).
		Int64("messages_failed", p.metrics.MessagesFailed).
		Int64("bytes_sent", p.metrics.BytesSent).
		Msg("Closing Kafka producer")
	return p.writer.Close()
}

// ============================================================================
// Consumer
// ============================================================================

// ConsumerConfig holds Kafka consumer configuration
type ConsumerConfig struct {
	Brokers          []string
	GroupID          string
	Topic            string
	MinBytes         int
	MaxBytes         int
	MaxWait          time.Duration
	CommitInterval   time.Duration
	StartOffset      int64
	RebalanceTimeout time.Duration
	MaxWaitTime      time.Duration
	MinFetchBytes    int
	MaxFetchBytes    int
}

// DefaultConsumerConfig returns default consumer configuration
func DefaultConsumerConfig() ConsumerConfig {
	return ConsumerConfig{
		MinBytes:         1024,
		MaxBytes:         10 * 1024 * 1024, // 10MB
		MaxWait:          500 * time.Millisecond,
		CommitInterval:   1 * time.Second,
		StartOffset:      kafka.LastOffset,
		RebalanceTimeout: 30 * time.Second,
	}
}

// Consumer wraps kafka.Reader with additional functionality
type Consumer struct {
	reader   *kafka.Reader
	topic    string
	groupID  string
	handlers map[string]MessageHandler
	mu       sync.RWMutex
	running  bool
	stopCh   chan struct{}
	wg       sync.WaitGroup
	metrics  *ConsumerMetrics
}

// ConsumerMetrics holds consumer metrics
type ConsumerMetrics struct {
	MessagesReceived int64
	MessagesProcessed int64
	MessagesFailed   int64
	ProcessingTime   time.Duration
	mu               sync.RWMutex
}

// MessageHandler is a function that handles a Kafka message
type MessageHandler func(ctx context.Context, msg *kafka.Message) error

// NewConsumer creates a new Kafka consumer
func NewConsumer(cfg ConsumerConfig) (*Consumer, error) {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:        cfg.Brokers,
		GroupID:        cfg.GroupID,
		Topic:          cfg.Topic,
		MinBytes:       cfg.MinBytes,
		MaxBytes:       cfg.MaxBytes,
		MaxWait:        cfg.MaxWait,
		CommitInterval: cfg.CommitInterval,
		StartOffset:    cfg.StartOffset,
		RebalanceTimeout: cfg.RebalanceTimeout,
		Logger:         kafka.LoggerFunc(func(s string, args ...interface{}) { log.Debug().Msgf(s, args...) }),
		ErrorLogger:    kafka.LoggerFunc(func(s string, args ...interface{}) { log.Error().Msgf(s, args...) }),
	})

	c := &Consumer{
		reader:   reader,
		topic:    cfg.Topic,
		groupID:  cfg.GroupID,
		handlers: make(map[string]MessageHandler),
		stopCh:   make(chan struct{}),
		metrics:  &ConsumerMetrics{},
	}

	log.Info().
		Strs("brokers", cfg.Brokers).
		Str("topic", cfg.Topic).
		Str("group_id", cfg.GroupID).
		Msg("Kafka consumer created successfully")

	return c, nil
}

// RegisterHandler registers a message handler for a specific event type
func (c *Consumer) RegisterHandler(eventType string, handler MessageHandler) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.handlers[eventType] = handler
}

// RegisterDefaultHandler registers a default handler for all messages
func (c *Consumer) RegisterDefaultHandler(handler MessageHandler) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.handlers["*"] = handler
}

// Start starts the consumer
func (c *Consumer) Start(ctx context.Context) error {
	c.mu.Lock()
	if c.running {
		c.mu.Unlock()
		return fmt.Errorf("consumer already running")
	}
	c.running = true
	c.mu.Unlock()

	c.wg.Add(1)
	go c.run(ctx)

	log.Info().Str("topic", c.topic).Str("group_id", c.groupID).Msg("Kafka consumer started")
	return nil
}

// Stop stops the consumer
func (c *Consumer) Stop() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.running {
		return nil
	}

	close(c.stopCh)
	c.running = false

	c.wg.Wait()

	log.Info().Str("topic", c.topic).Msg("Kafka consumer stopped")
	return c.reader.Close()
}

// run is the main consumer loop
func (c *Consumer) run(ctx context.Context) {
	defer c.wg.Done()

	for {
		select {
		case <-ctx.Done():
			return
		case <-c.stopCh:
			return
		default:
			msg, err := c.reader.FetchMessage(ctx)
			if err != nil {
				if ctx.Err() != nil {
					return
				}
				log.Error().Err(err).Msg("Failed to fetch message")
				time.Sleep(time.Second)
				continue
			}

			start := time.Now()
			c.processMessage(ctx, &msg)
			c.metrics.mu.Lock()
			c.metrics.MessagesReceived++
			c.metrics.ProcessingTime += time.Since(start)
			c.metrics.mu.Unlock()

			if err := c.reader.CommitMessages(ctx, msg); err != nil {
				log.Error().Err(err).Msg("Failed to commit message")
			}
		}
	}
}

// processMessage processes a single message
func (c *Consumer) processMessage(ctx context.Context, msg *kafka.Message) {
	c.mu.RLock()
	handlers := make(map[string]MessageHandler, len(c.handlers))
	for k, v := range c.handlers {
		handlers[k] = v
	}
	c.mu.RUnlock()

	// Try to parse event type from message key or headers
	eventType := string(msg.Key)
	if eventType == "" {
		for _, h := range msg.Headers {
			if h.Key == "event_type" {
				eventType = string(h.Value)
				break
			}
		}
	}

	handler, ok := handlers[eventType]
	if !ok {
		handler, ok = handlers["*"]
	}

	if handler == nil {
		log.Debug().Str("event_type", eventType).Msg("No handler for event type")
		return
	}

	if err := handler(ctx, msg); err != nil {
		c.metrics.mu.Lock()
		c.metrics.MessagesFailed++
		c.metrics.mu.Unlock()
		log.Error().Err(err).Str("event_type", eventType).Msg("Handler error")
	} else {
		c.metrics.mu.Lock()
		c.metrics.MessagesProcessed++
		c.metrics.mu.Unlock()
	}
}

// GetMetrics returns consumer metrics
func (c *Consumer) GetMetrics() (received, processed, failed int64, avgProcessingTime time.Duration) {
	c.metrics.mu.RLock()
	defer c.metrics.mu.RUnlock()

	received = c.metrics.MessagesReceived
	processed = c.metrics.MessagesProcessed
	failed = c.metrics.MessagesFailed

	if processed > 0 {
		avgProcessingTime = c.metrics.ProcessingTime / time.Duration(processed)
	}

	return
}

// ============================================================================
// Admin Client
// ============================================================================

// AdminClient provides administrative operations
type AdminClient struct {
	conn *kafka.Conn
}

// NewAdminClient creates a new admin client
func NewAdminClient(brokers []string) (*AdminClient, error) {
	conn, err := kafka.Dial("tcp", brokers[0])
	if err != nil {
		return nil, fmt.Errorf("dial kafka: %w", err)
	}
	return &AdminClient{conn: conn}, nil
}

// CreateTopic creates a new topic
func (a *AdminClient) CreateTopic(topic string, numPartitions int, replicationFactor int) error {
	controller, err := a.conn.Controller()
	if err != nil {
		return fmt.Errorf("get controller: %w", err)
	}

	conn, err := kafka.Dial("tcp", fmt.Sprintf("%s:%d", controller.Host, controller.Port))
	if err != nil {
		return fmt.Errorf("dial controller: %w", err)
	}
	defer conn.Close()

	topicConfigs := []kafka.TopicConfig{
		{
			Topic:             topic,
			NumPartitions:     numPartitions,
			ReplicationFactor: replicationFactor,
		},
	}

	return conn.CreateTopics(topicConfigs...)
}

// DeleteTopic deletes a topic
func (a *AdminClient) DeleteTopic(topic string) error {
	return a.conn.DeleteTopics(topic)
}

// ListTopics lists all topics
func (a *AdminClient) ListTopics() ([]kafka.Partition, error) {
	return a.conn.ReadPartitions()
}

// DescribeTopic describes a topic
func (a *AdminClient) DescribeTopic(topic string) ([]kafka.Partition, error) {
	return a.conn.ReadPartitions(topic)
}

// Close closes the admin client
func (a *AdminClient) Close() error {
	return a.conn.Close()
}
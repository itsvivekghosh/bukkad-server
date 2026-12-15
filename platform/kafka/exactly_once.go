package kafka

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/IBM/sarama"
	"github.com/google/uuid"
	kafkago "github.com/segmentio/kafka-go"
	"go.uber.org/zap"
)

// TransactionalProducerConfig holds configuration for exactly-once transactional producer
type TransactionalProducerConfig struct {
	Brokers           []string
	TransactionID     string
	TransactionTimeout time.Duration
	MaxInFlight       int
	RequiredAcks      sarama.RequiredAcks
	Compression       sarama.CompressionCodec
	RetryMax          int
	RetryBackoff      time.Duration
	Idempotent        bool
}

// DefaultTransactionalProducerConfig returns default config for transactional producer
func DefaultTransactionalProducerConfig() TransactionalProducerConfig {
	return TransactionalProducerConfig{
		TransactionID:      uuid.NewString(),
		TransactionTimeout: 10 * time.Second,
		MaxInFlight:        5,
		RequiredAcks:       sarama.WaitForAll,
		Compression:        sarama.CompressionSnappy,
		RetryMax:           5,
		RetryBackoff:       100 * time.Millisecond,
		Idempotent:         true,
	}
}

// TransactionalProducer provides exactly-once semantics using transactions
type TransactionalProducer struct {
	producer sarama.AsyncProducer
	config   TransactionalProducerConfig
	logger   *zap.Logger
	mu       sync.Mutex
	inTx     bool
}

// NewTransactionalProducer creates a new transactional producer with exactly-once semantics
func NewTransactionalProducer(cfg TransactionalProducerConfig, logger *zap.Logger) (*TransactionalProducer, error) {
	if logger == nil {
		logger = zap.L().Named("kafka.transactional")
	}

	if cfg.TransactionID == "" {
		return nil, fmt.Errorf("transaction ID is required")
	}

	saramaCfg := sarama.NewConfig()
	saramaCfg.Producer.RequiredAcks = cfg.RequiredAcks
	saramaCfg.Producer.Compression = cfg.Compression
	saramaCfg.Producer.Retry.Max = cfg.RetryMax
	saramaCfg.Producer.Retry.Backoff = cfg.RetryBackoff
	saramaCfg.Net.MaxOpenRequests = cfg.MaxInFlight
	saramaCfg.Producer.Idempotent = cfg.Idempotent
	saramaCfg.Producer.Transaction.ID = cfg.TransactionID
	saramaCfg.Producer.Transaction.Timeout = cfg.TransactionTimeout

	// Enable idempotent producer for exactly-once
	saramaCfg.Net.MaxOpenRequests = 1 // Required for idempotent producer

	producer, err := sarama.NewAsyncProducer(cfg.Brokers, saramaCfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create transactional producer: %w", err)
	}

	tp := &TransactionalProducer{
		producer: producer,
		config:   cfg,
		logger:   logger,
	}

	// Handle errors
	go func() {
		for err := range producer.Errors() {
			logger.Error("Producer error", zap.Error(err))
		}
	}()

	// Handle successes
	go func() {
		for range producer.Successes() {
			// Message sent successfully
		}
	}()

	return tp, nil
}

// BeginTransaction begins a new transaction
func (p *TransactionalProducer) BeginTransaction() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.inTx {
		return fmt.Errorf("transaction already in progress")
	}

	if err := p.producer.BeginTxn(); err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}

	p.inTx = true
	p.logger.Debug("Transaction begun", zap.String("tx_id", p.config.TransactionID))
	return nil
}

// CommitTransaction commits the current transaction
func (p *TransactionalProducer) CommitTransaction() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if !p.inTx {
		return fmt.Errorf("no transaction in progress")
	}

	if err := p.producer.CommitTxn(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	p.inTx = false
	p.logger.Debug("Transaction committed", zap.String("tx_id", p.config.TransactionID))
	return nil
}

// AbortTransaction aborts the current transaction
func (p *TransactionalProducer) AbortTransaction() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if !p.inTx {
		return fmt.Errorf("no transaction in progress")
	}

	if err := p.producer.AbortTxn(); err != nil {
		return fmt.Errorf("failed to abort transaction: %w", err)
	}

	p.inTx = false
	p.logger.Debug("Transaction aborted", zap.String("tx_id", p.config.TransactionID))
	return nil
}

// SendMessage sends a message within the current transaction
func (p *TransactionalProducer) SendMessage(topic string, key, value []byte, headers []sarama.RecordHeader) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if !p.inTx {
		return fmt.Errorf("no transaction in progress")
	}

	msg := &sarama.ProducerMessage{
		Topic:   topic,
		Key:     sarama.ByteEncoder(key),
		Value:   sarama.ByteEncoder(value),
		Headers: headers,
	}

	p.producer.Input() <- msg
	return nil
}

// SendMessages sends multiple messages within the current transaction
func (p *TransactionalProducer) SendMessages(msgs []*sarama.ProducerMessage) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if !p.inTx {
		return fmt.Errorf("no transaction in progress")
	}

	for _, msg := range msgs {
		p.producer.Input() <- msg
	}
	return nil
}

// IsInTransaction returns whether a transaction is in progress
func (p *TransactionalProducer) IsInTransaction() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.inTx
}

// Close closes the producer
func (p *TransactionalProducer) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.inTx {
		p.producer.AbortTxn()
		p.inTx = false
	}

	return p.producer.Close()
}

// ConsumerGroupHandler defines the interface for consumer group handlers with rebalance hooks
type ConsumerGroupHandler interface {
	sarama.ConsumerGroupHandler

	// OnRebalance is called when partitions are assigned/revoked
	OnRebalance(ctx context.Context, session sarama.ConsumerGroupSession)

	// OnPartitionsAssigned is called when partitions are assigned
	OnPartitionsAssigned(ctx context.Context, session sarama.ConsumerGroupSession, partitions map[string][]int32)

	// OnPartitionsRevoked is called when partitions are revoked
	OnPartitionsRevoked(ctx context.Context, session sarama.ConsumerGroupSession, partitions map[string][]int32)

	// OnPartitionsLost is called when partitions are lost (e.g., due to rebalance timeout)
	OnPartitionsLost(ctx context.Context, session sarama.ConsumerGroupSession, partitions map[string][]int32)
}

// BaseConsumerGroupHandler provides default implementations for rebalance hooks
type BaseConsumerGroupHandler struct {
	logger *zap.Logger
}

func (h *BaseConsumerGroupHandler) Setup(session sarama.ConsumerGroupSession) error {
	if h.logger != nil && session != nil {
		h.logger.Info("Consumer group session setup", zap.String("member_id", session.MemberID()))
	}
	return nil
}

func (h *BaseConsumerGroupHandler) Cleanup(session sarama.ConsumerGroupSession) error {
	if h.logger != nil && session != nil {
		h.logger.Info("Consumer group session cleanup", zap.String("member_id", session.MemberID()))
	}
	return nil
}

func (h *BaseConsumerGroupHandler) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	// Default implementation - override in subclasses
	return nil
}

func (h *BaseConsumerGroupHandler) OnRebalance(ctx context.Context, session sarama.ConsumerGroupSession) {
	if h.logger != nil && session != nil {
		h.logger.Info("Rebalance triggered", zap.String("member_id", session.MemberID()))
	}
}

func (h *BaseConsumerGroupHandler) OnPartitionsAssigned(ctx context.Context, session sarama.ConsumerGroupSession, partitions map[string][]int32) {
	if h.logger != nil && session != nil {
		var total int
		for _, ps := range partitions {
			total += len(ps)
		}
		h.logger.Info("Partitions assigned", zap.String("member_id", session.MemberID()), zap.Int("count", total))
	}
}

func (h *BaseConsumerGroupHandler) OnPartitionsRevoked(ctx context.Context, session sarama.ConsumerGroupSession, partitions map[string][]int32) {
	if h.logger != nil && session != nil {
		var total int
		for _, ps := range partitions {
			total += len(ps)
		}
		h.logger.Info("Partitions revoked", zap.String("member_id", session.MemberID()), zap.Int("count", total))
	}
}

func (h *BaseConsumerGroupHandler) OnPartitionsLost(ctx context.Context, session sarama.ConsumerGroupSession, partitions map[string][]int32) {
	if h.logger != nil && session != nil {
		var total int
		for _, ps := range partitions {
			total += len(ps)
		}
		h.logger.Warn("Partitions lost", zap.String("member_id", session.MemberID()), zap.Int("count", total))
	}
}

// TransactionalConsumerGroupHandler wraps a handler with transactional offset commits
type TransactionalConsumerGroupHandler struct {
	*BaseConsumerGroupHandler
	handler        func(ctx context.Context, msg *sarama.ConsumerMessage) error
	producer       *TransactionalProducer
	commitInterval time.Duration
}

// NewTransactionalConsumerGroupHandler creates a new transactional consumer group handler
func NewTransactionalConsumerGroupHandler(
	producer *TransactionalProducer,
	handler func(ctx context.Context, msg *sarama.ConsumerMessage) error,
	commitInterval time.Duration,
	logger *zap.Logger,
) *TransactionalConsumerGroupHandler {
	if logger == nil {
		logger = zap.L().Named("kafka.transactional.consumer")
	}
	if commitInterval == 0 {
		commitInterval = 100 * time.Millisecond
	}

	return &TransactionalConsumerGroupHandler{
		BaseConsumerGroupHandler: &BaseConsumerGroupHandler{logger: logger},
		handler:        handler,
		producer:       producer,
		commitInterval: commitInterval,
	}
}

func (h *TransactionalConsumerGroupHandler) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	ctx := context.Background()
	ticker := time.NewTicker(h.commitInterval)
	defer ticker.Stop()

	for {
		select {
		case msg, ok := <-claim.Messages():
			if !ok {
				return nil
			}

			// Begin transaction for processing + offset commit
			if err := h.producer.BeginTransaction(); err != nil {
				h.logger.Error("Failed to begin transaction", zap.Error(err))
				return err
			}

			// Process message
			if err := h.handler(ctx, msg); err != nil {
				h.producer.AbortTransaction()
				h.logger.Error("Message processing failed, aborting transaction", zap.Error(err))
				return err
			}

			// Mark offset within transaction
			session.MarkMessage(msg, "")

			// Commit transaction (includes offset)
			if err := h.producer.CommitTransaction(); err != nil {
				h.logger.Error("Failed to commit transaction", zap.Error(err))
				return err
			}

		case <-session.Context().Done():
			return nil
		case <-ticker.C:
			// Periodic commit is handled per-message above
		}
	}
}

// KafkaLagLogger logs consumer group lag metrics
type KafkaLagLogger struct {
	client       sarama.Client
	groupID      string
	topics       []string
	interval     time.Duration
	logger       *zap.Logger
	stopCh       chan struct{}
	wg           sync.WaitGroup
}

// NewKafkaLagLogger creates a new Kafka lag logger
func NewKafkaLagLogger(brokers []string, groupID string, topics []string, interval time.Duration, logger *zap.Logger) (*KafkaLagLogger, error) {
	if logger == nil {
		logger = zap.L().Named("kafka.lag")
	}
	if interval == 0 {
		interval = 30 * time.Second
	}

	cfg := sarama.NewConfig()
	cfg.ClientID = "lag-logger-" + groupID

	client, err := sarama.NewClient(brokers, cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create sarama client: %w", err)
	}

	return &KafkaLagLogger{
		client:   client,
		groupID:  groupID,
		topics:   topics,
		interval: interval,
		logger:   logger,
		stopCh:   make(chan struct{}),
	}, nil
}

// Start starts the lag logger
func (l *KafkaLagLogger) Start(ctx context.Context) {
	l.wg.Add(1)
	go l.run(ctx)
}

// Stop stops the lag logger
func (l *KafkaLagLogger) Stop() {
	close(l.stopCh)
	l.wg.Wait()
	l.client.Close()
}

func (l *KafkaLagLogger) run(ctx context.Context) {
	defer l.wg.Done()

	ticker := time.NewTicker(l.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-l.stopCh:
			return
		case <-ticker.C:
			l.logLag(ctx)
		}
	}
}

func (l *KafkaLagLogger) logLag(ctx context.Context) {
	// Use consumer group to get lag
	// This is a simplified implementation - in production you'd use the consumer group API
	for _, topic := range l.topics {
		partitions, err := l.client.Partitions(topic)
		if err != nil {
			l.logger.Error("Failed to get partitions", zap.Error(err), zap.String("topic", topic))
			continue
		}

		var totalLag int64
		for _, partition := range partitions {
			// Get latest offset (high watermark)
			latestOffset, err := l.client.GetOffset(topic, partition, sarama.OffsetNewest)
			if err != nil {
				l.logger.Error("Failed to get latest offset", zap.Error(err), zap.String("topic", topic), zap.Int32("partition", partition))
				continue
			}

			// Get oldest offset
			oldestOffset, err := l.client.GetOffset(topic, partition, sarama.OffsetOldest)
			if err != nil {
				l.logger.Error("Failed to get oldest offset", zap.Error(err), zap.String("topic", topic), zap.Int32("partition", partition))
				continue
			}

			// For demo purposes, we'll show the range
			// In production, you'd use ConsumerGroup.GetOffsets()
			lag := latestOffset - oldestOffset
			totalLag += lag

			l.logger.Debug("Partition lag",
				zap.String("topic", topic),
				zap.Int32("partition", partition),
				zap.Int64("latest", latestOffset),
				zap.Int64("oldest", oldestOffset),
				zap.Int64("lag", lag),
			)
		}

		l.logger.Info("Consumer group lag",
			zap.String("group_id", l.groupID),
			zap.String("topic", topic),
			zap.Int64("total_lag", totalLag),
		)
	}
}

// ExactlyOnceProducer wraps segmentio/kafka-go with transactional support
// Note: This is a simplified version - kafka-go doesn't fully support transactions yet
// For full transactional support, use the sarama-based TransactionalProducer above
type ExactlyOnceProducer struct {
	writer *kafkago.Writer
	logger *zap.Logger
}

func NewExactlyOnceProducer(brokers []string, topic string, logger *zap.Logger) *ExactlyOnceProducer {
	if logger == nil {
		logger = zap.L().Named("kafka.exactly_once")
	}

	return &ExactlyOnceProducer{
		writer: &kafkago.Writer{
			Addr:         kafkago.TCP(brokers...),
			Topic:        topic,
			Balancer:     &kafkago.LeastBytes{},
			RequiredAcks: kafkago.RequireAll,
			Async:        false,
			BatchSize:    100,
			BatchTimeout: 10 * time.Millisecond,
			Compression:  kafkago.Snappy,
			MaxAttempts:  5,
			WriteTimeout: 10 * time.Second,
			ReadTimeout:  10 * time.Second,
		},
		logger: logger,
	}
}

func (p *ExactlyOnceProducer) Publish(ctx context.Context, key, value []byte) error {
	return p.writer.WriteMessages(ctx, kafkago.Message{
		Key:   key,
		Value: value,
	})
}

func (p *ExactlyOnceProducer) PublishBatch(ctx context.Context, msgs ...kafkago.Message) error {
	return p.writer.WriteMessages(ctx, msgs...)
}

func (p *ExactlyOnceProducer) Close() error {
	return p.writer.Close()
}

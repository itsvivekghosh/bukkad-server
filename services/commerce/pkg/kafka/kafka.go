package kafka

import (
	"context"
	"fmt"
	"sync"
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
	writer         *kafka.Writer
	circuitBreaker *CircuitBreaker
}

// Ensure Producer implements ProducerInterface
var _ ProducerInterface = (*Producer)(nil)

// CircuitBreakerState represents the state of the circuit breaker
type CircuitBreakerState int

const (
	CircuitBreakerClosed CircuitBreakerState = iota
	CircuitBreakerOpen
	CircuitBreakerHalfOpen
)

// CircuitBreaker implements a simple circuit breaker pattern
type CircuitBreaker struct {
	mu            sync.RWMutex
	state         CircuitBreakerState
	failures      int
	maxFailures   int
	timeout       time.Duration
	lastFailure   time.Time
	halfOpenCalls int
}

// NewCircuitBreaker creates a new circuit breaker
func NewCircuitBreaker(maxFailures int, timeout time.Duration) *CircuitBreaker {
	return &CircuitBreaker{
		state:     CircuitBreakerClosed,
		maxFailures: maxFailures,
		timeout:   timeout,
	}
}

func (cb *CircuitBreaker) Allow() bool {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	switch cb.state {
	case CircuitBreakerClosed:
		return true
	case CircuitBreakerOpen:
		if time.Since(cb.lastFailure) > cb.timeout {
			cb.state = CircuitBreakerHalfOpen
			cb.halfOpenCalls = 0
			return true
		}
		return false
	case CircuitBreakerHalfOpen:
		cb.halfOpenCalls++
		return cb.halfOpenCalls <= 1 // Allow one trial call
	}
	return false
}

func (cb *CircuitBreaker) RecordSuccess() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	if cb.state == CircuitBreakerHalfOpen {
		cb.state = CircuitBreakerClosed
		cb.failures = 0
	}
}

func (cb *CircuitBreaker) RecordFailure() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.failures++
	cb.lastFailure = time.Now()

	if cb.state == CircuitBreakerHalfOpen {
		cb.state = CircuitBreakerOpen
		return
	}

	if cb.failures >= cb.maxFailures {
		cb.state = CircuitBreakerOpen
	}
}

type KafkaConfig struct {
	Brokers []string
	Topic   string
}

type Message = kafka.Message

func NewProducer(cfg KafkaConfig) (*Producer, error) {
	writer := &kafka.Writer{
		Addr:         kafka.TCP(cfg.Brokers...),
		Topic:        cfg.Topic,
		Balancer:     &kafka.Murmur2Balancer{},      // Key-based partitioning for ordering
		BatchSize:    1000,                           // 10x larger batches for throughput
		BatchBytes:   1024 * 1024,                    // 1MB max batch size
		BatchTimeout: 5 * time.Millisecond,           // Lower latency
		RequiredAcks: kafka.RequireAll,               // All in-sync replicas (durable)
		Async:        false,                          // SYNC - wait for acknowledgment for durability
		Compression:  kafka.Snappy,                   // Compression for network efficiency
		MaxAttempts:  3,                              // Retry on transient failures
		ReadTimeout:  10 * time.Second,               // Read timeout
		WriteTimeout: 10 * time.Second,               // Write timeout
	}

	// Test connection - skip for local development if using localhost
	skipTest := false
	for _, broker := range cfg.Brokers {
		if broker == "localhost:9092" || broker == "127.0.0.1:9092" {
			skipTest = true
			break
		}
	}
	
	if !skipTest {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		conn, err := kafka.DialLeader(ctx, "tcp", cfg.Brokers[0], cfg.Topic, 0)
		if err != nil {
			return nil, fmt.Errorf("kafka connection test: %w", err)
		}
		conn.Close()
	}

	return &Producer{
		writer:         writer,
		circuitBreaker: NewCircuitBreaker(5, 30*time.Second),
	}, nil
}

func (p *Producer) Write(ctx context.Context, key, value []byte) error {
	if !p.circuitBreaker.Allow() {
		return fmt.Errorf("circuit breaker open: kafka writes rejected")
	}
	err := p.writer.WriteMessages(ctx, Message{
		Key:   key,
		Value: value,
	})
	if err != nil {
		p.circuitBreaker.RecordFailure()
		return err
	}
	p.circuitBreaker.RecordSuccess()
	return nil
}

func (p *Producer) WriteBatch(ctx context.Context, messages ...Message) error {
	return p.writer.WriteMessages(ctx, messages...)
}

func (p *Producer) Close() error {
	// Close() will block until all buffered messages are flushed or the context is cancelled
	return p.writer.Close()
}

// CircuitBreakerState returns the current state of the Kafka circuit breaker.
func (p *Producer) CircuitBreakerState() string {
	p.circuitBreaker.mu.RLock()
	defer p.circuitBreaker.mu.RUnlock()

	switch p.circuitBreaker.state {
	case CircuitBreakerClosed:
		return "closed"
	case CircuitBreakerOpen:
		return "open"
	case CircuitBreakerHalfOpen:
		return "half_open"
	}
	return "unknown"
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

// Dial connects to a Kafka broker at the given network address.
func Dial(network, address string) (*kafka.Conn, error) {
	return kafka.Dial(network, address)
}

// DialContext connects to a Kafka broker with context.
func DialContext(ctx context.Context, network, address string) (*kafka.Conn, error) {
	return kafka.DialContext(ctx, network, address)
}

// DialLeader connects to the leader of a specific topic-partition.
func DialLeader(ctx context.Context, network, address string, topic string, partition int) (*kafka.Conn, error) {
	return kafka.DialLeader(ctx, network, address, topic, partition)
}
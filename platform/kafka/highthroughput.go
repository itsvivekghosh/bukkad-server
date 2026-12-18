package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/segmentio/kafka-go"
)

// HighThroughputConfig holds configuration for high-throughput Kafka producer
type HighThroughputConfig struct {
	Brokers        []string
	Topic          string
	PartitionCount int

	// Batch settings for maximum throughput
	BatchSize       int           // Messages per batch (default: 10000)
	BatchBytes      int           // Max batch size in bytes (default: 10MB)
	BatchTimeout    time.Duration // Max time to wait for batch (default: 5ms)
	BatchCompression kafka.Compression

	// Async settings
	Async          bool          // Async writes (default: true)
	RequiredAcks   kafka.RequiredAcks // Acknowledgment level (default: RequireOne)
	MaxAttempts    int           // Retry attempts (default: 3)
	RetryBackoff   time.Duration // Backoff between retries (default: 100ms)

	// Compression
	Compression kafka.Compression // default: Snappy

	// Concurrency
	MaxInFlight int // Max in-flight requests per connection (default: 5)

	// Monitoring
	StatsInterval time.Duration // Stats reporting interval (default: 10s)
}

// HighThroughputProducer is a Kafka producer optimized for millions of messages/minute
type HighThroughputProducer struct {
	writers       []*kafka.Writer
	topic         string
	partitionCount int
	config        HighThroughputConfig

	// Stats
	stats         ProducerStats
	mu            sync.RWMutex

	// Lifecycle
	closeOnce sync.Once
	closed    atomic.Bool
	wg        sync.WaitGroup
}

// ProducerStats tracks producer performance
type ProducerStats struct {
	mu               sync.RWMutex
	MessagesSent     atomic.Int64
	MessagesFailed   atomic.Int64
	BytesSent        atomic.Int64
	BatchesSent      atomic.Int64
	TotalLatency     atomic.Int64 // nanoseconds
	QueueDepth       atomic.Int64
	WriteErrors      atomic.Int64
	RetryCount       atomic.Int64
}

// HighThroughputConsumer consumes messages at high throughput with worker pools
type HighThroughputConsumer struct {
	readers       []*kafka.Reader
	topic         string
	groupID       string
	partitionCount int
	workerPool    *WorkerPool
	handler       MessageHandler
	stats          ConsumerStats
	closed         atomic.Bool
	closeOnce      sync.Once
	wg             sync.WaitGroup
}

// MessageHandler processes consumed messages
type MessageHandler func(ctx context.Context, msg kafka.Message) error

// ConsumerStats tracks consumer performance
type ConsumerStats struct {
	mu               sync.RWMutex
	MessagesReceived atomic.Int64
	MessagesFailed   atomic.Int64
	ProcessingLatency atomic.Int64 // nanoseconds
	Rebalances       atomic.Int64
}

// WorkerPool for concurrent message processing
type WorkerPool struct {
	workers    int
	taskQueue  chan func()
	wg         sync.WaitGroup
	closed     atomic.Bool
}

// NewWorkerPool creates a new worker pool
func NewWorkerPool(workers, queueSize int) *WorkerPool {
	if workers <= 0 {
		workers = 100
	}
	if queueSize <= 0 {
		queueSize = workers * 10
	}

	wp := &WorkerPool{
		workers:   workers,
		taskQueue: make(chan func(), queueSize),
	}

	for i := 0; i < workers; i++ {
		wp.wg.Add(1)
		go func() {
			defer wp.wg.Done()
			for task := range wp.taskQueue {
				task()
			}
		}()
	}
	return wp
}

// Submit submits a task to the worker pool (non-blocking)
func (wp *WorkerPool) Submit(task func()) bool {
	if wp.closed.Load() {
		return false
	}
	select {
	case wp.taskQueue <- task:
		return true
	default:
		return false
	}
}

// SubmitWait submits a task and waits for it to be queued
func (wp *WorkerPool) SubmitWait(ctx context.Context, task func()) error {
	if wp.closed.Load() {
		return fmt.Errorf("worker pool closed")
	}
	select {
	case wp.taskQueue <- task:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Close shuts down the worker pool
func (wp *WorkerPool) Close() {
	if wp.closed.CompareAndSwap(false, true) {
		close(wp.taskQueue)
		wp.wg.Wait()
	}
}

// NewHighThroughputProducer creates a new high-throughput Kafka producer
func NewHighThroughputProducer(cfg HighThroughputConfig) (*HighThroughputProducer, error) {
	if len(cfg.Brokers) == 0 {
		return nil, fmt.Errorf("at least one broker required")
	}
	if cfg.Topic == "" {
		return nil, fmt.Errorf("topic required")
	}

	// Set defaults
	if cfg.BatchSize <= 0 {
		cfg.BatchSize = 10000
	}
	if cfg.BatchBytes <= 0 {
		cfg.BatchBytes = 10 * 1024 * 1024 // 10MB
	}
	if cfg.BatchTimeout <= 0 {
		cfg.BatchTimeout = 5 * time.Millisecond
	}
	if cfg.BatchCompression == 0 {
		cfg.BatchCompression = kafka.Snappy
	}
	if cfg.RequiredAcks == 0 {
		cfg.RequiredAcks = kafka.RequireOne
	}
	if cfg.MaxAttempts <= 0 {
		cfg.MaxAttempts = 3
	}
	if cfg.RetryBackoff <= 0 {
		cfg.RetryBackoff = 100 * time.Millisecond
	}
	if cfg.Compression == 0 {
		cfg.Compression = kafka.Snappy
	}
	if cfg.MaxInFlight <= 0 {
		cfg.MaxInFlight = 5
	}
	if cfg.StatsInterval <= 0 {
		cfg.StatsInterval = 10 * time.Second
	}
	if cfg.PartitionCount <= 0 {
		cfg.PartitionCount = 50 // Default for high throughput
	}

	// Create one writer per partition for maximum parallelism
	writers := make([]*kafka.Writer, cfg.PartitionCount)
	for i := 0; i < cfg.PartitionCount; i++ {
		writers[i] = &kafka.Writer{
			Addr:         kafka.TCP(cfg.Brokers...),
			Topic:        cfg.Topic,
			Balancer:     &kafka.Murmur2Balancer{},
			BatchSize:    cfg.BatchSize,
			BatchBytes:   int64(cfg.BatchBytes),
			BatchTimeout: cfg.BatchTimeout,
			RequiredAcks: cfg.RequiredAcks,
			Async:        cfg.Async,
			Compression:  cfg.Compression,
			MaxAttempts: cfg.MaxAttempts,
			// NOTE: kafka-go v0.4.47 Writer has no RetryBackoff/MaxInFlight
			// fields; cfg.RetryBackoff/cfg.MaxInFlight are retained in our
			// config type for API compatibility but not passed through.
		}
	}

	p := &HighThroughputProducer{
		writers:        writers,
		topic:          cfg.Topic,
		partitionCount: cfg.PartitionCount,
		config:         cfg,
	}

	// Start stats reporter
	if cfg.StatsInterval > 0 {
		p.wg.Add(1)
		go p.reportStats()
	}

	return p, nil
}

// Write writes a single message with key-based partitioning
func (p *HighThroughputProducer) Write(ctx context.Context, key, value []byte) error {
	if p.closed.Load() {
		return fmt.Errorf("producer closed")
	}

	start := time.Now()
	partition := p.getPartition(key)
	writer := p.writers[partition]

	err := writer.WriteMessages(ctx, kafka.Message{
		Key:   key,
		Value: value,
	})

	p.recordWrite(len(value), time.Since(start), err)
	return err
}

// WriteBatch writes multiple messages efficiently
func (p *HighThroughputProducer) WriteBatch(ctx context.Context, messages ...kafka.Message) error {
	if p.closed.Load() {
		return fmt.Errorf("producer closed")
	}

	if len(messages) == 0 {
		return nil
	}

	// Group messages by partition
	partitioned := make([][]kafka.Message, p.partitionCount)
	for _, msg := range messages {
		partition := p.getPartition(msg.Key)
		partitioned[partition] = append(partitioned[partition], msg)
	}

	// Write to each partition in parallel
	var wg sync.WaitGroup
	errChan := make(chan error, p.partitionCount)

	for partition, msgs := range partitioned {
		if len(msgs) == 0 {
			continue
		}

		wg.Add(1)
		go func(partIdx int, msgs []kafka.Message) {
			defer wg.Done()
			start := time.Now()
			writer := p.writers[partIdx]
			err := writer.WriteMessages(ctx, msgs...)
			p.recordBatchWrite(len(msgs), time.Since(start), err)
			if err != nil {
				errChan <- err
			}
		}(partition, msgs)
	}

	wg.Wait()
	close(errChan)

	// Return first error if any
	for err := range errChan {
		return err
	}
	return nil
}

// WriteJSON writes a JSON-serializable value
func (p *HighThroughputProducer) WriteJSON(ctx context.Context, key string, value interface{}) error {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("marshal: %w", err)
	}
	return p.Write(ctx, []byte(key), data)
}

// getPartition determines partition for a key using Murmur2 hash
func (p *HighThroughputProducer) getPartition(key []byte) int {
	if len(key) == 0 {
		// No key - use round-robin via atomic counter
		return int(p.stats.QueueDepth.Add(1)) % p.partitionCount
	}

	// Use Murmur2 hash (same as kafka-go's Murmur2Balancer)
	h := murmur2(key)
	return int(h % uint32(p.partitionCount))
}

// Murmur2 hash (compatible with kafka-go)
func murmur2(data []byte) uint32 {
	const (
		m uint32 = 0x5bd1e995
		r        = 24
	)

	seed := uint32(0x9747b28c)
	n := uint32(len(data))
	h := seed ^ n

	for i := 0; i+4 <= len(data); i += 4 {
		k := uint32(data[i]) | uint32(data[i+1])<<8 | uint32(data[i+2])<<16 | uint32(data[i+3])<<24
		k *= m
		k ^= k >> r
		k *= m
		h *= m
		h ^= k
	}

	switch len(data) & 3 {
	case 3:
		h ^= uint32(data[len(data)-1]) << 16
		fallthrough
	case 2:
		h ^= uint32(data[len(data)-2]) << 8
		fallthrough
	case 1:
		h ^= uint32(data[len(data)-3])
		h *= m
	}

	h ^= h >> 13
	h *= m
	h ^= h >> 15
	h *= m
	h ^= h >> 15

	return h
}

// recordWrite records write statistics
func (p *HighThroughputProducer) recordWrite(bytes int, latency time.Duration, err error) {
	p.stats.MessagesSent.Add(1)
	p.stats.BytesSent.Add(int64(bytes))
	p.stats.TotalLatency.Add(int64(latency))

	if err != nil {
		p.stats.MessagesFailed.Add(1)
		p.stats.WriteErrors.Add(1)
	}
}

// recordBatchWrite records batch write statistics
func (p *HighThroughputProducer) recordBatchWrite(count int, latency time.Duration, err error) {
	p.stats.MessagesSent.Add(int64(count))
	p.stats.BatchesSent.Add(1)
	p.stats.TotalLatency.Add(int64(latency))

	if err != nil {
		p.stats.MessagesFailed.Add(int64(count))
		p.stats.WriteErrors.Add(1)
	}
}

// GetStats returns producer statistics
func (p *HighThroughputProducer) GetStats() (sent, failed, bytes, batches int64, avgLatency time.Duration, queueDepth int64) {
	sent = p.stats.MessagesSent.Load()
	failed = p.stats.MessagesFailed.Load()
	bytes = p.stats.BytesSent.Load()
	batches = p.stats.BatchesSent.Load()
	queueDepth = p.stats.QueueDepth.Load()

	totalLatency := p.stats.TotalLatency.Load()
	if sent > 0 {
		avgLatency = time.Duration(totalLatency / sent)
	}
	return
}

// reportStats periodically logs producer statistics
func (p *HighThroughputProducer) reportStats() {
	defer p.wg.Done()
	ticker := time.NewTicker(p.config.StatsInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			sent, failed, bytes, batches, avgLatency, _ := p.GetStats()
			// Log stats (in production, send to metrics system)
			_ = fmt.Sprintf("Producer Stats: sent=%d failed=%d bytes=%d batches=%d avgLatency=%v",
				sent, failed, bytes, batches, avgLatency)
		}
	}
}

// Close closes the producer
func (p *HighThroughputProducer) Close() error {
	p.closeOnce.Do(func() {
		p.closed.Store(true)
		for _, w := range p.writers {
			w.Close()
		}
		p.wg.Wait()
	})
	return nil
}

// NewHighThroughputConsumer creates a new high-throughput consumer
func NewHighThroughputConsumer(cfg HighThroughputConfig, groupID string, handler MessageHandler) (*HighThroughputConsumer, error) {
	if len(cfg.Brokers) == 0 {
		return nil, fmt.Errorf("at least one broker required")
	}
	if cfg.Topic == "" {
		return nil, fmt.Errorf("topic required")
	}
	if groupID == "" {
		return nil, fmt.Errorf("group ID required")
	}
	if handler == nil {
		return nil, fmt.Errorf("handler required")
	}

	if cfg.PartitionCount <= 0 {
		cfg.PartitionCount = 50
	}

	// Create one reader per partition for maximum parallelism
	readers := make([]*kafka.Reader, cfg.PartitionCount)
	for i := 0; i < cfg.PartitionCount; i++ {
		readers[i] = kafka.NewReader(kafka.ReaderConfig{
			Brokers:        cfg.Brokers,
			GroupID:        groupID,
			Topic:          cfg.Topic,
			Partition:      i,
			MinBytes:       10 * 1024,      // 10KB
			MaxBytes:       10 * 1024 * 1024, // 10MB
			MaxWait:        10 * time.Millisecond,
			CommitInterval: time.Second,
			StartOffset:    kafka.LastOffset,
			RetentionTime:  24 * time.Hour,
		})
	}

	workerPool := NewWorkerPool(100, 1000)

	c := &HighThroughputConsumer{
		readers:        readers,
		topic:          cfg.Topic,
		groupID:        groupID,
		partitionCount: cfg.PartitionCount,
		workerPool:     workerPool,
		handler:        handler,
	}

	// Start consumer for each partition
	for i := 0; i < cfg.PartitionCount; i++ {
		c.wg.Add(1)
		go c.consumePartition(i)
	}

	return c, nil
}

// consumePartition consumes messages from a single partition
func (c *HighThroughputConsumer) consumePartition(partition int) {
	defer c.wg.Done()
	reader := c.readers[partition]

	for {
		if c.closed.Load() {
			return
		}

		msg, err := reader.FetchMessage(context.Background())
		if err != nil {
			if c.closed.Load() {
				return
			}
			continue
		}

		c.stats.MessagesReceived.Add(1)

		// Process in worker pool
		msgCopy := msg
		c.workerPool.SubmitWait(context.Background(), func() {
			start := time.Now()
			err := c.handler(context.Background(), msgCopy)
			c.stats.ProcessingLatency.Add(int64(time.Since(start)))

			if err != nil {
				c.stats.MessagesFailed.Add(1)
				// Log error but continue processing
			}

			// Commit offset
			if commitErr := reader.CommitMessages(context.Background(), msgCopy); commitErr != nil {
				// Log commit error
			}
		})
	}
}

// GetStats returns consumer statistics
func (c *HighThroughputConsumer) GetStats() (received, failed int64, avgLatency time.Duration, rebalances int64) {
	received = c.stats.MessagesReceived.Load()
	failed = c.stats.MessagesFailed.Load()
	rebalances = c.stats.Rebalances.Load()

	totalLatency := c.stats.ProcessingLatency.Load()
	if received > 0 {
		avgLatency = time.Duration(totalLatency / received)
	}
	return
}

// Close closes the consumer
func (c *HighThroughputConsumer) Close() error {
	c.closeOnce.Do(func() {
		c.closed.Store(true)
		c.workerPool.Close()
		for _, r := range c.readers {
			r.Close()
		}
		c.wg.Wait()
	})
	return nil
}

// BatchWriter provides manual batch control for extremely high throughput
type BatchWriter struct {
	producer     *HighThroughputProducer
	batch        []kafka.Message
	batchSize    int
	flushTimeout time.Duration
	mu           sync.Mutex
	flushTimer   *time.Timer
	ctx          context.Context
	cancel       context.CancelFunc
	wg           sync.WaitGroup
}

// NewBatchWriter creates a new batch writer
func NewBatchWriter(producer *HighThroughputProducer, batchSize int, flushTimeout time.Duration) *BatchWriter {
	if batchSize <= 0 {
		batchSize = 1000
	}
	if flushTimeout <= 0 {
		flushTimeout = 10 * time.Millisecond
	}

	ctx, cancel := context.WithCancel(context.Background())

	bw := &BatchWriter{
		producer:     producer,
		batch:        make([]kafka.Message, 0, batchSize),
		batchSize:    batchSize,
		flushTimeout: flushTimeout,
		ctx:          ctx,
		cancel:       cancel,
	}

	// Start flush timer
	bw.startFlushTimer()

	return bw
}

// Add adds a message to the batch
func (bw *BatchWriter) Add(key, value []byte) error {
	bw.mu.Lock()
	defer bw.mu.Unlock()

	if bw.cancel == nil {
		return fmt.Errorf("batch writer closed")
	}

	bw.batch = append(bw.batch, kafka.Message{
		Key:   key,
		Value: value,
	})

	if len(bw.batch) >= bw.batchSize {
		bw.flushLocked()
	}

	return nil
}

// AddJSON adds a JSON-serializable value to the batch
func (bw *BatchWriter) AddJSON(key string, value interface{}) error {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("marshal: %w", err)
	}
	return bw.Add([]byte(key), data)
}

// flushLocked flushes the current batch (must hold lock)
func (bw *BatchWriter) flushLocked() {
	if len(bw.batch) == 0 {
		return
	}

	batch := bw.batch
	bw.batch = make([]kafka.Message, 0, bw.batchSize)

	bw.wg.Add(1)
	go func() {
		defer bw.wg.Done()
		bw.producer.WriteBatch(bw.ctx, batch...)
	}()

	// Reset timer
	if bw.flushTimer != nil {
		bw.flushTimer.Stop()
	}
	bw.startFlushTimer()
}

// startFlushTimer starts the periodic flush timer
func (bw *BatchWriter) startFlushTimer() {
	bw.flushTimer = time.AfterFunc(bw.flushTimeout, func() {
		bw.mu.Lock()
		bw.flushLocked()
		bw.mu.Unlock()
	})
}

// Flush manually flushes the current batch
func (bw *BatchWriter) Flush() error {
	bw.mu.Lock()
	defer bw.mu.Unlock()
	bw.flushLocked()
	return nil
}

// Close closes the batch writer and flushes remaining messages
func (bw *BatchWriter) Close() error {
	bw.cancel()
	bw.wg.Wait()

	bw.mu.Lock()
	defer bw.mu.Unlock()

	if bw.flushTimer != nil {
		bw.flushTimer.Stop()
	}
	if len(bw.batch) > 0 {
		return bw.producer.WriteBatch(context.Background(), bw.batch...)
	}
	return nil
}
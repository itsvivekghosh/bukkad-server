package outbox

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/bhukkad/commerce/internal/observability"
	"github.com/bhukkad/commerce/pkg/database"
	"github.com/bhukkad/commerce/pkg/kafka"
	"github.com/rs/zerolog"
)

// DLQConsumerConfig holds configuration for the DLQ consumer
type DLQConsumerConfig struct {
	Brokers        []string
	GroupID        string
	DLQTopic       string
	MaxRetries     int
	RetryDelay     time.Duration
	BatchSize      int
	ProcessingFunc func(ctx context.Context, event *OutboxEvent) error
}

// DLQConsumer reads failed events from the DLQ topic and attempts to reprocess them
type DLQConsumer struct {
	reader        *kafka.Reader
	producer      *kafka.Producer
	db            *database.Pool
	metrics       *observability.Metrics
	logger        zerolog.Logger
	config        DLQConsumerConfig
	running       bool
	stopCh        chan struct{}
	wg            sync.WaitGroup
	mu            sync.RWMutex
}

// NewDLQConsumer creates a new DLQ consumer
func NewDLQConsumer(db *database.Pool, producer *kafka.Producer, metrics *observability.Metrics, cfg DLQConsumerConfig) *DLQConsumer {
	if cfg.BatchSize == 0 {
		cfg.BatchSize = 10
	}
	if cfg.MaxRetries == 0 {
		cfg.MaxRetries = 3
	}
	if cfg.RetryDelay == 0 {
		cfg.RetryDelay = 30 * time.Second
	}
	if cfg.GroupID == "" {
		cfg.GroupID = "outbox-dlq-consumer"
	}
	if cfg.DLQTopic == "" {
		cfg.DLQTopic = "outbox-dlq"
	}

	logger := zerolog.New(zerolog.ConsoleWriter{Out: zerolog.ConsoleWriter{Out: nil}.Out}).With().Str("component", "dlq_consumer").Logger()

	readerConfig := kafka.ReaderConfig{
		Brokers:        cfg.Brokers,
		GroupID:        cfg.GroupID,
		Topics:         []string{cfg.DLQTopic},
		MinBytes:       10e3,
		MaxBytes:       10e6,
		MaxWait:        time.Second,
		CommitInterval: time.Second,
		StartOffset:    -2, // kafka.FirstOffset (not exported) // Start from beginning for DLQ
	}

	return &DLQConsumer{
		reader:   kafka.NewReader(readerConfig),
		producer: producer,
		db:       db,
		metrics:  metrics,
		logger:   logger,
		config:   cfg,
		stopCh:   make(chan struct{}),
	}
}

// Start begins consuming from the DLQ topic
func (c *DLQConsumer) Start(ctx context.Context) error {
	c.mu.Lock()
	if c.running {
		c.mu.Unlock()
		return fmt.Errorf("DLQ consumer already running")
	}
	c.running = true
	c.mu.Unlock()

	c.logger.Info().Str("topic", c.config.DLQTopic).Msg("Starting DLQ consumer")
	c.wg.Add(1)
	go c.run(ctx)
	return nil
}

// Stop stops the DLQ consumer
func (c *DLQConsumer) Stop() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.running {
		return nil
	}

	close(c.stopCh)
	c.running = false
	c.logger.Info().Msg("Stopping DLQ consumer")
	c.wg.Wait()
	return c.reader.Close()
}

func (c *DLQConsumer) run(ctx context.Context) {
	defer c.wg.Done()

	for {
		select {
		case <-ctx.Done():
			c.logger.Info().Msg("Context cancelled, stopping DLQ consumer")
			return
		case <-c.stopCh:
			c.logger.Info().Msg("Stop signal received, stopping DLQ consumer")
			return
		default:
			if err := c.processBatch(ctx); err != nil {
				c.logger.Error().Err(err).Msg("Failed to process DLQ batch")
				// Brief pause before retrying
				select {
				case <-ctx.Done():
					return
				case <-time.After(5 * time.Second):
				}
			}
		}
	}
}

func (c *DLQConsumer) processBatch(ctx context.Context) error {
	// Fetch messages with a timeout
	fetchCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	msg, err := c.reader.FetchMessage(fetchCtx)
	if err != nil {
		if err == context.DeadlineExceeded || err == context.Canceled {
			return nil // No messages available, continue
		}
		return fmt.Errorf("fetch message: %w", err)
	}

	// Parse the DLQ message
	var dlqEvent map[string]interface{}
	if err := json.Unmarshal(msg.Value, &dlqEvent); err != nil {
		c.logger.Error().Err(err).Msg("Failed to unmarshal DLQ message")
		// Commit anyway to avoid reprocessing unparseable messages
		if commitErr := c.reader.CommitMessages(ctx, msg); commitErr != nil {
			c.logger.Error().Err(commitErr).Msg("Failed to commit bad DLQ message")
		}
		return nil
	}

	// Extract original event
	originalEvent, ok := dlqEvent["original_event"].(map[string]interface{})
	if !ok {
		c.logger.Error().Msg("Invalid DLQ message format: missing original_event")
		if commitErr := c.reader.CommitMessages(ctx, msg); commitErr != nil {
			c.logger.Error().Err(commitErr).Msg("Failed to commit bad DLQ message")
		}
		return nil
	}

	// Extract failure info
	failure, _ := dlqEvent["failure"].(map[string]interface{})
	errorMsg := ""
	if failure != nil {
		if e, ok := failure["error"].(string); ok {
			errorMsg = e
		}
	}

	// Reconstruct OutboxEvent
	event := &OutboxEvent{
		EventType:      getString(originalEvent, "event_type"),
		AggregateType:  getString(originalEvent, "aggregate_type"),
		AggregateID:    getInt64(originalEvent, "aggregate_id"),
		Payload:        getString(originalEvent, "payload"),
		RetryCount:     getInt(originalEvent, "retry_count"),
		LastError:      errorMsg,
		CreatedAt:      getTime(originalEvent, "created_at"),
	}

	// Try to reprocess
	success := false
	for attempt := 0; attempt <= c.config.MaxRetries; attempt++ {
		if attempt > 0 {
			c.logger.Warn().Int("attempt", attempt).Int64("aggregate_id", event.AggregateID).Msg("Retrying DLQ event")
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(c.config.RetryDelay):
			}
		}

		if c.config.ProcessingFunc != nil {
			if err := c.config.ProcessingFunc(ctx, event); err != nil {
				c.logger.Error().Err(err).Int("attempt", attempt).Int64("aggregate_id", event.AggregateID).Msg("DLQ reprocessing failed")
				continue
			}
		} else {
			// Default: republish to original topic
			key := []byte(fmt.Sprintf("%d", event.AggregateID))
			if err := c.producer.Write(ctx, key, []byte(event.Payload)); err != nil {
				c.logger.Error().Err(err).Int("attempt", attempt).Int64("aggregate_id", event.AggregateID).Msg("Failed to republish to original topic")
				continue
			}
		}

		success = true
		break
	}

	// Commit the message regardless of success to avoid infinite reprocessing
	// If failed, it could be sent to a secondary DLQ or alerted
	if commitErr := c.reader.CommitMessages(ctx, msg); commitErr != nil {
		c.logger.Error().Err(commitErr).Msg("Failed to commit DLQ message")
	}

	if success {
		c.logger.Info().Int64("aggregate_id", event.AggregateID).Msg("DLQ event successfully reprocessed")
		if c.metrics != nil {
			c.metrics.RecordTraceSpan("dlq-reprocess", "success")
		}
	} else {
		c.logger.Error().Int64("aggregate_id", event.AggregateID).Str("event_type", event.EventType).Msg("DLQ event failed after all retries - manual intervention required")
		if c.metrics != nil {
			c.metrics.RecordTraceSpan("dlq-reprocess", "failed")
			c.metrics.RecordDLQEvent(c.config.DLQTopic, "max_retries_exceeded")
		}
	}

	return nil
}

// Helper functions to safely extract values from map
func getString(m map[string]interface{}, key string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}

func getInt64(m map[string]interface{}, key string) int64 {
	switch v := m[key].(type) {
	case float64:
		return int64(v)
	case int64:
		return v
	case int:
		return int64(v)
	}
	return 0
}

func getInt(m map[string]interface{}, key string) int {
	switch v := m[key].(type) {
	case float64:
		return int(v)
	case int64:
		return int(v)
	case int:
		return v
	}
	return 0
}

func getTime(m map[string]interface{}, key string) time.Time {
	if v, ok := m[key].(string); ok {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			return t
		}
	}
	return time.Time{}
}
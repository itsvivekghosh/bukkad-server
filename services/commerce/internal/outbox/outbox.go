package outbox

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/bhukkad/commerce/pkg/database"
	"github.com/bhukkad/commerce/pkg/kafka"
	"github.com/rs/zerolog"
)

type OutboxProcessor struct {
	db            *database.Pool
	kafkaProducer *kafka.Producer
	logger        zerolog.Logger
	pollInterval  time.Duration
	batchSize     int
	maxRetries    int
	running       bool
	stopCh        chan struct{}
	mu            sync.RWMutex
}

type OutboxEvent struct {
	ID                  int64      `db:"id"`
	EventType           string     `db:"event_type"`
	AggregateType       string     `db:"aggregate_type"`
	AggregateID         int64      `db:"aggregate_id"`
	Payload             string     `db:"payload"`
	Status              string     `db:"status"`
	RetryCount          int        `db:"retry_count"`
	LastError           string     `db:"last_error"`
	CreatedAt           time.Time  `db:"created_at"`
	PublishedAt         *time.Time `db:"published_at"`
	ProcessingStartedAt *time.Time `db:"processing_started_at"`
}

type OutboxConfig struct {
	PollInterval time.Duration
	BatchSize    int
	MaxRetries   int
}

func NewOutboxProcessor(db *database.Pool, kafkaProducer *kafka.Producer, cfg OutboxConfig) *OutboxProcessor {
	if cfg.PollInterval == 0 {
		cfg.PollInterval = 5 * time.Second
	}
	if cfg.BatchSize == 0 {
		cfg.BatchSize = 100
	}
	if cfg.MaxRetries == 0 {
		cfg.MaxRetries = 5
	}

	logger := zerolog.New(zerolog.ConsoleWriter{Out: zerolog.ConsoleWriter{Out: nil}.Out}).With().Str("component", "outbox_processor").Logger()

	return &OutboxProcessor{
		db:            db,
		kafkaProducer: kafkaProducer,
		logger:        logger,
		pollInterval:  cfg.PollInterval,
		batchSize:     cfg.BatchSize,
		maxRetries:    cfg.MaxRetries,
		stopCh:        make(chan struct{}),
	}
}

func (p *OutboxProcessor) Start(ctx context.Context) error {
	p.mu.Lock()
	if p.running {
		p.mu.Unlock()
		return fmt.Errorf("outbox processor already running")
	}
	p.running = true
	p.mu.Unlock()

	p.logger.Info().Msg("Starting outbox processor")
	go p.run(ctx)
	return nil
}

func (p *OutboxProcessor) Stop() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if !p.running {
		return nil
	}

	close(p.stopCh)
	p.running = false
	p.logger.Info().Msg("Stopping outbox processor")
	return nil
}

func (p *OutboxProcessor) run(ctx context.Context) {
	ticker := time.NewTicker(p.pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			p.logger.Info().Msg("Context cancelled, stopping outbox processor")
			return
		case <-p.stopCh:
			p.logger.Info().Msg("Stop signal received, stopping outbox processor")
			return
		case <-ticker.C:
			if err := p.processBatch(ctx); err != nil {
				p.logger.Error().Err(err).Msg("Failed to process outbox batch")
			}
		}
	}
}

func (p *OutboxProcessor) processBatch(ctx context.Context) error {
	events, err := p.fetchPendingEvents(ctx)
	if err != nil {
		return fmt.Errorf("fetch pending events: %w", err)
	}

	if len(events) == 0 {
		return nil
	}

	p.logger.Debug().Int("count", len(events)).Msg("Processing outbox events")

	// Publish the claimed batch with bounded parallelism (events for the
	// same aggregate may reorder within the batch; downstream consumers
	// are idempotent by aggregate_id/event id).
	sem := make(chan struct{}, 10)
	var wg sync.WaitGroup
	for _, event := range events {
		event := event
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			if err := p.processEvent(ctx, event); err != nil {
				p.logger.Error().Err(err).Int64("event_id", event.ID).Str("event_type", event.EventType).Msg("Failed to process event")
			}
		}()
	}
	wg.Wait()

	return nil
}

func (p *OutboxProcessor) fetchPendingEvents(ctx context.Context) ([]*OutboxEvent, error) {
	// Atomically claim a batch: SKIP LOCKED prevents duplicate processing
	// across replicas; stale PROCESSING rows are reclaimed after 5 minutes.
	query := `
		WITH claimed AS (
			SELECT id FROM outbox_events
			WHERE status = 'PENDING' OR (status = 'PROCESSING' AND processing_started_at < NOW() - INTERVAL '5 minutes')
			ORDER BY created_at
			LIMIT $1
			FOR UPDATE SKIP LOCKED
		)
		UPDATE outbox_events o
		SET status = 'PROCESSING', processing_started_at = NOW(), retry_count = o.retry_count + 1
		FROM claimed
		WHERE o.id = claimed.id
		RETURNING o.id, o.event_type, o.aggregate_type, o.aggregate_id, o.payload, o.status, o.retry_count, o.last_error, o.created_at, o.published_at, o.processing_started_at
	`

	rows, err := p.db.Query(ctx, query, p.batchSize)
	if err != nil {
		return nil, fmt.Errorf("query outbox events: %w", err)
	}
	defer rows.Close()

	var events []*OutboxEvent
	for rows.Next() {
		var e OutboxEvent
		if err := rows.Scan(
			&e.ID, &e.EventType, &e.AggregateType, &e.AggregateID,
			&e.Payload, &e.Status, &e.RetryCount, &e.LastError,
			&e.CreatedAt, &e.PublishedAt, &e.ProcessingStartedAt,
		); err != nil {
			return nil, fmt.Errorf("scan outbox event: %w", err)
		}
		events = append(events, &e)
	}

	return events, rows.Err()
}

func (p *OutboxProcessor) processEvent(ctx context.Context, event *OutboxEvent) error {
	// Row was already claimed (status=PROCESSING, retry_count incremented)
	// atomically by fetchPendingEvents.

	// Parse payload to get key
	var payload map[string]interface{}
	if err := json.Unmarshal([]byte(event.Payload), &payload); err != nil {
		p.markFailed(ctx, event.ID, fmt.Sprintf("unmarshal payload: %v", err))
		return fmt.Errorf("unmarshal payload: %w", err)
	}

	// Use aggregate_id as key for ordering
	key := []byte(fmt.Sprintf("%d", event.AggregateID))

	// Publish to Kafka
	if err := p.kafkaProducer.Write(ctx, key, []byte(event.Payload)); err != nil {
		p.markFailed(ctx, event.ID, err.Error())
		return fmt.Errorf("publish to kafka: %w", err)
	}

	// Mark as published
	publishedAt := time.Now()
	if _, err := p.db.Exec(ctx, `UPDATE outbox_events SET status = 'PUBLISHED', published_at = $2, last_error = NULL WHERE id = $1`, event.ID, publishedAt); err != nil {
		return fmt.Errorf("mark published: %w", err)
	}

	p.logger.Debug().Int64("event_id", event.ID).Str("event_type", event.EventType).Msg("Event published successfully")
	return nil
}

func (p *OutboxProcessor) markFailed(ctx context.Context, eventID int64, errorMsg string) {
	// Retry transient failures (back to PENDING) until maxRetries, then
	// dead-letter as FAILED. retry_count was incremented at claim time.
	maxRetries := p.maxRetries
	if maxRetries <= 0 {
		maxRetries = 5
	}
	if _, err := p.db.Exec(ctx, `UPDATE outbox_events SET status = CASE WHEN retry_count >= $3 THEN 'FAILED' ELSE 'PENDING' END, last_error = $2 WHERE id = $1`, eventID, errorMsg, maxRetries); err != nil {
		p.logger.Error().Err(err).Int64("event_id", eventID).Msg("Failed to mark event as failed")
	}
}

// CreateOutboxEvent creates a new outbox event within a transaction
func CreateOutboxEvent(ctx context.Context, db *database.Pool, eventType, aggregateType string, aggregateID int64, payload interface{}) error {
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal payload: %w", err)
	}

	query := `
		INSERT INTO outbox_events (event_type, aggregate_type, aggregate_id, payload, status, retry_count, created_at)
		VALUES ($1, $2, $3, $4, 'PENDING', 0, NOW())
		RETURNING id
	`

	_, err = db.Exec(ctx, query, eventType, aggregateType, aggregateID, string(payloadBytes))
	if err != nil {
		return fmt.Errorf("insert outbox event: %w", err)
	}

	return nil
}

// Client wraps outbox operations for event publishing.
type Client struct {
	repo Repository
}

// NewClient creates a new outbox client.
func NewClient(repo Repository) *Client {
	return &Client{repo: repo}
}

// Repository defines the interface for outbox event storage.
type Repository interface {
	CreateEvent(ctx context.Context, eventType, aggregateType string, aggregateID int64, payload interface{}) error
}

// SQLRepository implements Repository using SQL.
type SQLRepository struct {
	db *database.Pool
}

// NewSQLRepository creates a new SQL-based outbox repository.
func NewSQLRepository(db *database.Pool) *SQLRepository {
	return &SQLRepository{db: db}
}

// CreateEvent creates a new outbox event.
func (r *SQLRepository) CreateEvent(ctx context.Context, eventType, aggregateType string, aggregateID int64, payload interface{}) error {
	return CreateOutboxEvent(ctx, r.db, eventType, aggregateType, aggregateID, payload)
}

// PublishEvent publishes an event to the outbox.
func (c *Client) PublishEvent(ctx context.Context, eventType, aggregateType string, aggregateID int64, payload interface{}) error {
	return c.repo.CreateEvent(ctx, eventType, aggregateType, aggregateID, payload)
}

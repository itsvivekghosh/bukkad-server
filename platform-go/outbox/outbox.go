package outbox

import (
	"context"
	"encoding/json"
	"time"

	"github.com/bhukkad/platform-go/v2/database"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// OutboxClient defines the interface for enqueueing events to the outbox.
type OutboxClient interface {
	Enqueue(ctx context.Context, aggregateID, aggregateType, eventType string, payload map[string]interface{}) error
}

package outbox

import (
	"context"
	"encoding/json"
	"time"

	"github.com/bhukkad/platform-go/v2/database"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// OutboxClient defines the interface for enqueueing events to the outbox.
type OutboxClient interface {
	Enqueue(ctx context.Context, aggregateID, aggregateType, eventType string, payload map[string]interface{}) error
}

type OutboxEvent struct {
	ID            uuid.UUID       `json:"id" db:"id"`
	AggregateID   string          `json:"aggregate_id" db:"aggregate_id"`
	AggregateType string          `json:"aggregate_type" db:"aggregate_type"`
	EventType     string          `json:"event_type" db:"event_type"`
	Payload       json.RawMessage `json:"payload" db:"payload"`
	Metadata      json.RawMessage `json:"metadata" db:"metadata"`
	CreatedAt     time.Time       `json:"created_at" db:"created_at"`
	ProcessedAt   *time.Time      `json:"processed_at,omitempty" db:"processed_at"`
	RetryCount    int             `json:"retry_count" db:"retry_count"`
	LastError     string          `json:"last_error,omitempty" db:"last_error"`
}

// OutboxClientImpl implements the OutboxClient interface.
type OutboxClientImpl struct {
	repo *OutboxRepository
}

// NewOutboxClient creates a new OutboxClient.
func NewOutboxClient(repo *OutboxRepository) *OutboxClientImpl {
	return &OutboxClientImpl{repo: repo}
}

// Enqueue adds an event to the outbox.
func (c *OutboxClientImpl) Enqueue(ctx context.Context, aggregateID, aggregateType, eventType string, payload map[string]interface{}) error {
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	event := &OutboxEvent{
		ID:            uuid.New(),
		AggregateID:   aggregateID,
		AggregateType: aggregateType,
		EventType:     eventType,
		Payload:       json.RawMessage(payloadBytes),
		Metadata:      json.RawMessage("{}"),
		CreatedAt:     time.Now().UTC(),
		RetryCount:    0,
	}

	return r.Save(ctx, event)
}

type OutboxEvent struct {
	ID            uuid.UUID       `json:"id" db:"id"`
	AggregateID   string          `json:"aggregate_id" db:"aggregate_id"`
	AggregateType string          `json:"aggregate_type" db:"aggregate_type"`
	EventType     string          `json:"event_type" db:"event_type"`
	Payload       json.RawMessage `json:"payload" db:"payload"`
	Metadata      json.RawMessage `json:"metadata" db:"metadata"`
	CreatedAt     time.Time       `json:"created_at" db:"created_at"`
	ProcessedAt   *time.Time      `json:"processed_at,omitempty" db:"processed_at"`
	RetryCount    int             `json:"retry_count" db:"retry_count"`
	LastError     string          `json:"last_error,omitempty" db:"last_error"`

type OutboxRepository struct {
	db *pgxpool.Pool
}

func NewOutboxRepository(db *database.Pool) *OutboxRepository {
	return &OutboxRepository{db: db.Pool}
}

func (r *OutboxRepository) Save(ctx context.Context, event *OutboxEvent) error {
	if event.ID == uuid.Nil {
		event.ID = uuid.New()
	}
	event.CreatedAt = time.Now().UTC()

	query := `
		INSERT INTO outbox_events (id, aggregate_id, aggregate_type, event_type, payload, metadata, created_at, retry_count)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	_, err := r.db.Exec(ctx, query,
		event.ID,
		event.AggregateID,
		event.AggregateType,
		event.EventType,
		event.Payload,
		event.Metadata,
		event.CreatedAt,
		event.RetryCount,
	)
	return err
}

func (r *OutboxRepository) SaveBatch(ctx context.Context, events []*OutboxEvent) error {
	if len(events) == 0 {
		return nil
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	query := `
		INSERT INTO outbox_events (id, aggregate_id, aggregate_type, event_type, payload, metadata, created_at, retry_count)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	for _, event := range events {
		if event.ID == uuid.Nil {
			event.ID = uuid.New()
		}
		event.CreatedAt = time.Now().UTC()
		_, err := tx.Exec(ctx, query,
			event.ID,
			event.AggregateID,
			event.AggregateType,
			event.EventType,
			event.Payload,
			event.Metadata,
			event.CreatedAt,
			event.RetryCount,
		)
		if err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (r *OutboxRepository) GetUnprocessed(ctx context.Context, limit int) ([]*OutboxEvent, error) {
	query := `
		SELECT id, aggregate_id, aggregate_type, event_type, payload, metadata, created_at, processed_at, retry_count, last_error
		FROM outbox_events
		WHERE processed_at IS NULL
		AND retry_count < 5
		ORDER BY created_at ASC
		LIMIT $1
	`
	rows, err := r.db.Query(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []*OutboxEvent
	for rows.Next() {
		var event OutboxEvent
		err := rows.Scan(
			&event.ID,
			&event.AggregateID,
			&event.AggregateType,
			&event.EventType,
			&event.Payload,
			&event.Metadata,
			&event.CreatedAt,
			&event.ProcessedAt,
			&event.RetryCount,
			&event.LastError,
		)
		if err != nil {
			return nil, err
		}
		events = append(events, &event)
	}
	return events, rows.Err()
}

func (r *OutboxRepository) MarkProcessed(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE outbox_events SET processed_at = NOW() WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id)
	return err
}

func (r *OutboxRepository) MarkFailed(ctx context.Context, id uuid.UUID, errMsg string) error {
	query := `
		UPDATE outbox_events 
		SET retry_count = retry_count + 1, last_error = $2
		WHERE id = $1
	`
	_, err := r.db.Exec(ctx, query, id, errMsg)
	return err
}

type OutboxProcessor struct {
	repo       *OutboxRepository
	handler    EventHandler
	batchSize  int
	pollInterval time.Duration
	stopCh     chan struct{}
}

type EventHandler interface {
	Handle(ctx context.Context, event *OutboxEvent) error
}

func NewOutboxProcessor(repo *OutboxRepository, handler EventHandler, batchSize int, pollInterval time.Duration) *OutboxProcessor {
	return &OutboxProcessor{
		repo:         repo,
		handler:      handler,
		batchSize:    batchSize,
		pollInterval: pollInterval,
		stopCh:       make(chan struct{}),
	}
}

func (p *OutboxProcessor) Start(ctx context.Context) {
	ticker := time.NewTicker(p.pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-p.stopCh:
			return
		case <-ticker.C:
			p.processBatch(ctx)
		}
	}
}

func (p *OutboxProcessor) Stop() {
	close(p.stopCh)
}

func (p *OutboxProcessor) processBatch(ctx context.Context) {
	events, err := p.repo.GetUnprocessed(ctx, p.batchSize)
	if err != nil {
		return
	}

	for _, event := range events {
		err := p.handler.Handle(ctx, event)
		if err != nil {
			p.repo.MarkFailed(ctx, event.ID, err.Error())
		} else {
			p.repo.MarkProcessed(ctx, event.ID)
		}
	}
}

func CreateOutboxTable(ctx context.Context, db *pgxpool.Pool) error {
	query := `
		CREATE TABLE IF NOT EXISTS outbox_events (
			id UUID PRIMARY KEY,
			aggregate_id VARCHAR(255) NOT NULL,
			aggregate_type VARCHAR(100) NOT NULL,
			event_type VARCHAR(100) NOT NULL,
			payload JSONB NOT NULL,
			metadata JSONB,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			processed_at TIMESTAMPTZ,
			retry_count INT NOT NULL DEFAULT 0,
			last_error TEXT
		);
		CREATE INDEX IF NOT EXISTS idx_outbox_unprocessed ON outbox_events (created_at) WHERE processed_at IS NULL;
		CREATE INDEX IF NOT EXISTS idx_outbox_aggregate ON outbox_events (aggregate_id, aggregate_type);
	`
	_, err := db.Exec(ctx, query)
	return err
}
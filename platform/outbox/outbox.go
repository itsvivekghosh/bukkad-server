package outbox

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Event represents an outbox event
type Event struct {
	ID            uuid.UUID       `json:"id"`
	AggregateID   string          `json:"aggregate_id"`
	AggregateType string          `json:"aggregate_type"`
	EventType     string          `json:"event_type"`
	Payload       json.RawMessage `json:"payload"`
	CreatedAt     time.Time       `json:"created_at"`
	ProcessedAt   *time.Time      `json:"processed_at,omitempty"`
	RetryCount    int             `json:"retry_count"`
	LastError     string          `json:"last_error,omitempty"`
}

// TableName is the platform outbox table (UUID-keyed; distinct from
// per-service legacy outbox_events tables that use BIGINT identities).
const TableName = "platform_outbox_events"

// SQLRepository is a SQL-based outbox repository
type SQLRepository struct {
	db *sql.DB
}

// NewSQLRepository creates a new SQL outbox repository
func NewSQLRepository(db *sql.DB) *SQLRepository {
	return &SQLRepository{db: db}
}

// Save saves an outbox event
func (r *SQLRepository) Save(ctx context.Context, event *Event) error {
	if event.ID == uuid.Nil {
		event.ID = uuid.New()
	}
	event.CreatedAt = time.Now().UTC()

	payload, err := json.Marshal(event.Payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	query := `
		INSERT INTO platform_outbox_events (id, aggregate_id, aggregate_type, event_type, payload, created_at, retry_count)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err = r.db.ExecContext(ctx, query,
		event.ID, event.AggregateID, event.AggregateType, event.EventType, payload, event.CreatedAt, 0)
	return err
}

// GetPending returns unprocessed events
func (r *SQLRepository) GetPending(ctx context.Context, limit int) ([]*Event, error) {
	query := `
		SELECT id, aggregate_id, aggregate_type, event_type, payload, created_at, processed_at, retry_count, last_error
		FROM platform_outbox_events
		WHERE processed_at IS NULL AND retry_count < 10
		ORDER BY created_at ASC
		LIMIT $1
	`

	rows, err := r.db.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []*Event
	for rows.Next() {
		var event Event
		var payload []byte
		var processedAt sql.NullTime

		err := rows.Scan(
			&event.ID, &event.AggregateID, &event.AggregateType, &event.EventType,
			&payload, &event.CreatedAt, &processedAt, &event.RetryCount, &event.LastError)
		if err != nil {
			return nil, err
		}

		event.Payload = payload
		if processedAt.Valid {
			event.ProcessedAt = &processedAt.Time
		}

		events = append(events, &event)
	}

	return events, rows.Err()
}

// MarkProcessed marks an event as processed
func (r *SQLRepository) MarkProcessed(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE platform_outbox_events SET processed_at = NOW() WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}

// MarkFailed marks an event as failed and increments retry count
func (r *SQLRepository) MarkFailed(ctx context.Context, id uuid.UUID, errMsg string) error {
	query := `UPDATE platform_outbox_events SET retry_count = retry_count + 1, last_error = $2 WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id, errMsg)
	return err
}

// Client is an outbox client
type Client struct {
	repo *SQLRepository
}

// NewClient creates a new outbox client
func NewClient(repo *SQLRepository) *Client {
	return &Client{repo: repo}
}

// Enqueue enqueues an event to the outbox
func (c *Client) Enqueue(ctx context.Context, aggregateID, aggregateType, eventType string, payload map[string]interface{}) error {
	event := &Event{
		AggregateID:   aggregateID,
		AggregateType: aggregateType,
		EventType:     eventType,
		Payload:       toRawMessage(payload),
	}
	return c.repo.Save(ctx, event)
}

// Save saves an event through the client
func (c *Client) Save(ctx context.Context, event *Event) error {
	return c.repo.Save(ctx, event)
}

func toRawMessage(v map[string]interface{}) json.RawMessage {
	data, _ := json.Marshal(v)
	return data
}

// PublisherFunc is a function type for publishing events
type PublisherFunc func(ctx context.Context, e *Event) error

// Publish implements the Publisher interface
func (f PublisherFunc) Publish(ctx context.Context, e *Event) error {
	return f(ctx, e)
}

// Relay processes outbox events and publishes them
type Relay struct {
	client    *Client
	publisher PublisherFunc
	interval  time.Duration
	batchSize int
	maxRetries int
	stopCh    chan struct{}
}

// NewRelay creates a new outbox relay
func NewRelay(client *Client, publisher PublisherFunc, interval time.Duration, batchSize int, maxRetries int) *Relay {
	if batchSize <= 0 {
		batchSize = 100
	}
	if interval <= 0 {
		interval = 100 * time.Millisecond
	}
	if maxRetries <= 0 {
		maxRetries = 5
	}
	return &Relay{
		client:     client,
		publisher:  publisher,
		interval:   interval,
		batchSize:  batchSize,
		maxRetries: maxRetries,
		stopCh:     make(chan struct{}),
	}
}

// Run starts the relay
func (r *Relay) Run(ctx context.Context) {
	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-r.stopCh:
			return
		case <-ticker.C:
			r.processBatch(ctx)
		}
	}
}

// Stop stops the relay
func (r *Relay) Stop() {
	close(r.stopCh)
}

func (r *Relay) processBatch(ctx context.Context) {
	events, err := r.client.repo.GetPending(ctx, r.batchSize)
	if err != nil {
		return
	}

	for _, event := range events {
		if err := r.publisher(ctx, event); err != nil {
			r.client.repo.MarkFailed(ctx, event.ID, err.Error())
			return // Stop on first error, retry next batch
		}
		r.client.repo.MarkProcessed(ctx, event.ID)
	}
}
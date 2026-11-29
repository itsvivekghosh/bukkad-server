package outbox

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"
)

// SQLRepository is a PostgreSQL-backed outbox event repository.
type SQLRepository struct {
	db *sql.DB
}

// NewSQLRepository creates a new SQL-backed outbox repository.
func NewSQLRepository(db *sql.DB) *SQLRepository {
	return &SQLRepository{db: db}
}

// Create inserts an outbox event.
func (r *SQLRepository) Create(ctx context.Context, event *Event) error {
	payload, err := json.Marshal(event.Payload)
	if err != nil {
		return err
	}
	_, err = r.db.ExecContext(ctx, `
		INSERT INTO outbox_events (id, aggregate_id, aggregate_type, event_type, payload, status, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, event.ID, event.AggregateID, event.AggregateType, event.EventType, payload, event.Status, event.CreatedAt)
	return err
}

// GetUnprocessed returns up to limit unprocessed events ordered by creation time.
func (r *SQLRepository) GetUnprocessed(ctx context.Context, limit int) ([]*Event, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, aggregate_id, aggregate_type, event_type, payload, status, created_at, processed_at
		FROM outbox_events
		WHERE status = 'pending'
		ORDER BY created_at ASC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []*Event
	for rows.Next() {
		var e Event
		var payload []byte
		if err := rows.Scan(&e.ID, &e.AggregateID, &e.AggregateType, &e.EventType, &payload, &e.Status, &e.CreatedAt, &e.ProcessedAt); err != nil {
			return nil, err
		}
		if len(payload) > 0 {
			_ = json.Unmarshal(payload, &e.Payload)
		}
		events = append(events, &e)
	}
	return events, rows.Err()
}

// MarkProcessed marks an event as processed.
func (r *SQLRepository) MarkProcessed(ctx context.Context, id string) error {
	now := time.Now()
	_, err := r.db.ExecContext(ctx, `
		UPDATE outbox_events SET status = 'processed', processed_at = $2 WHERE id = $1
	`, id, now)
	return err
}

// MarkFailed marks an event as failed after max retries.
func (r *SQLRepository) MarkFailed(ctx context.Context, id string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE outbox_events SET status = 'failed' WHERE id = $1
	`, id)
	return err
}
package outbox_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"testing"
	"time"

	_ "github.com/lib/pq"
	"github.com/bhukkad/platform/outbox"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSQLRepository_Save(t *testing.T) {
	t.Skip("Requires database connection")
	
	db, err := sql.Open("postgres", "postgres://bhukkad:bhukkad_pass@localhost:5432/bhukkad?sslmode=disable")
	require.NoError(t, err)
	defer db.Close()
	
	// Create outbox_events table if not exists
	_, err = db.ExecContext(context.Background(), `
		CREATE TABLE IF NOT EXISTS outbox_events (
			id UUID PRIMARY KEY,
			aggregate_id VARCHAR(36) NOT NULL,
			aggregate_type VARCHAR(100) NOT NULL,
			event_type VARCHAR(100) NOT NULL,
			payload JSONB NOT NULL,
			created_at TIMESTAMPTZ NOT NULL,
			processed_at TIMESTAMPTZ,
			retry_count INT DEFAULT 0,
			last_error TEXT
		)
	`)
	require.NoError(t, err)
	
	repo := outbox.NewSQLRepository(db)
	
	event := &outbox.Event{
		AggregateID:   "test-agg-1",
		AggregateType: "order",
		EventType:     "order.created",
		Payload:       json.RawMessage(`{"order_id": 123}`),
	}
	
	err = repo.Save(context.Background(), event)
	require.NoError(t, err)
	assert.NotEqual(t, uuid.Nil, event.ID)
	assert.NotZero(t, event.CreatedAt)
}

func TestSQLRepository_GetPending(t *testing.T) {
	t.Skip("Requires database connection")
	
	db, err := sql.Open("postgres", "postgres://bhukkad:bhukkad_pass@localhost:5432/bhukkad?sslmode=disable")
	require.NoError(t, err)
	defer db.Close()
	
	repo := outbox.NewSQLRepository(db)
	
	events, err := repo.GetPending(context.Background(), 10)
	require.NoError(t, err)
	
	// Should return empty or some events
	assert.NotNil(t, events)
}

func TestSQLRepository_MarkProcessed(t *testing.T) {
	t.Skip("Requires database connection")
}

func TestSQLRepository_MarkFailed(t *testing.T) {
	t.Skip("Requires database connection")
}

func TestClient_Enqueue(t *testing.T) {
	t.Skip("Requires database connection")
}

func TestNewRelay(t *testing.T) {
	repo := outbox.NewSQLRepository(nil) // nil for test
	client := outbox.NewClient(repo)
	
	publisher := outbox.PublisherFunc(func(ctx context.Context, e *outbox.Event) error {
		return nil
	})
	
	relay := outbox.NewRelay(client, publisher, 100*time.Millisecond, 10, 5)
	require.NotNil(t, relay)
	// Note: batchSize, interval, maxRetries are unexported fields
	// We can't directly test them but we can test the relay works
	
	relay.Stop()
	// Should not panic
}

func TestRelay_Stop(t *testing.T) {
	repo := outbox.NewSQLRepository(nil)
	client := outbox.NewClient(repo)
	publisher := outbox.PublisherFunc(func(ctx context.Context, e *outbox.Event) error { return nil })
	relay := outbox.NewRelay(client, publisher, 100*time.Millisecond, 10, 5)
	
	relay.Stop()
	// Should not panic
}

func TestEvent_JSONSerialization(t *testing.T) {
	event := &outbox.Event{
		ID:            uuid.New(),
		AggregateID:   "test-123",
		AggregateType: "order",
		EventType:     "order.created",
		Payload:       json.RawMessage(`{"key": "value"}`),
		CreatedAt:     time.Now(),
		RetryCount:    0,
	}
	
	data, err := json.Marshal(event)
	require.NoError(t, err)
	
	var unmarshaled outbox.Event
	err = json.Unmarshal(data, &unmarshaled)
	require.NoError(t, err)
	
	assert.Equal(t, event.ID, unmarshaled.ID)
	assert.Equal(t, event.AggregateID, unmarshaled.AggregateID)
	assert.Equal(t, event.EventType, unmarshaled.EventType)
}
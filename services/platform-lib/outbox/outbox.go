package outbox

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"
)

// Event represents an outbox event.
type Event struct {
	ID          string                 `json:"id"`
	AggregateID string                 `json:"aggregate_id"`
	AggregateType string               `json:"aggregate_type"`
	EventType   string                 `json:"event_type"`
	Payload     map[string]interface{} `json:"payload"`
	CreatedAt   time.Time              `json:"created_at"`
	ProcessedAt *time.Time             `json:"processed_at,omitempty"`
	Status      string                 `json:"status"`
}

// Repository provides outbox event persistence.
type Repository interface {
	Create(ctx context.Context, event *Event) error
	GetUnprocessed(ctx context.Context, limit int) ([]*Event, error)
	MarkProcessed(ctx context.Context, id string) error
}

// Client provides outbox event publishing.
type Client struct {
	repo Repository
	mu   sync.Mutex
}

// NewClient creates a new outbox client.
func NewClient(repo Repository) *Client {
	return &Client{repo: repo}
}

// Enqueue publishes an event to the outbox.
func (c *Client) Enqueue(ctx context.Context, aggregateID, aggregateType, eventType string, payload map[string]interface{}) error {
	event := &Event{
		ID:          generateID(),
		AggregateID: aggregateID,
		AggregateType: aggregateType,
		EventType:   eventType,
		Payload:     payload,
		CreatedAt:   time.Now(),
		Status:      "pending",
	}
	return c.repo.Create(ctx, event)
}

// GetUnprocessed returns unprocessed events.
func (c *Client) GetUnprocessed(ctx context.Context, limit int) ([]*Event, error) {
	return c.repo.GetUnprocessed(ctx, limit)
}

// MarkProcessed marks an event as processed.
func (c *Client) MarkProcessed(ctx context.Context, id string) error {
	return c.repo.MarkProcessed(ctx, id)
}

// MarshalPayload marshals a payload to JSON.
func MarshalPayload(payload interface{}) (map[string]interface{}, error) {
	data, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	var result map[string]interface{}
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}
	return result, nil
}

func generateID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}
package cdc

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/bhukkad/platform/kafka"
	"github.com/bhukkad/platform/outbox"
)

// MaxwellEvent represents a Maxwell CDC event
type MaxwellEvent struct {
	Database string                 `json:"database"`
	Table    string                 `json:"table"`
	Type     string                 `json:"type"` // insert, update, delete
	TS       int64                  `json:"ts"`
	XID      int64                  `json:"xid"`
	Commit   bool                   `json:"commit"`
	Data     map[string]interface{} `json:"data"`
	Old      map[string]interface{} `json:"old,omitempty"`
}

// MaxwellConfig holds Maxwell CDC configuration
type MaxwellConfig struct {
	KafkaBrokers       []string
	MaxwellTopic       string
	ConsumerGroup      string
	OutboxDB           *sql.DB
	MaxwellOutboxTable string
	Handler            func(ctx context.Context, event *MaxwellEvent) error
	MaxRetries         int
	RetryInterval      time.Duration
	BatchSize          int
}

// DefaultMaxwellConfig returns default Maxwell CDC configuration
func DefaultMaxwellConfig() MaxwellConfig {
	return MaxwellConfig{
		MaxwellTopic:       "maxwell",
		ConsumerGroup:      "maxwell-cdc-consumer",
		MaxwellOutboxTable: "outbox_events",
		MaxRetries:         3,
		RetryInterval:      5 * time.Second,
		BatchSize:          100,
	}
}

// MaxwellConsumer consumes Maxwell CDC events from Kafka
type MaxwellConsumer struct {
	config  MaxwellConfig
	consumer *kafka.Consumer
	outbox  *outbox.Client
	stopCh  chan struct{}
	doneCh  chan struct{}
	logger  *slog.Logger
}

// NewMaxwellConsumer creates a new Maxwell CDC consumer
func NewMaxwellConsumer(cfg MaxwellConfig, logger *slog.Logger) (*MaxwellConsumer, error) {
	if logger == nil {
		logger = slog.Default()
	}

	consumer := kafka.NewConsumer(cfg.KafkaBrokers, cfg.MaxwellTopic, cfg.ConsumerGroup)

	var outboxClient *outbox.Client
	if cfg.OutboxDB != nil {
		outboxClient = outbox.NewClient(outbox.NewSQLRepository(cfg.OutboxDB))
	}

	return &MaxwellConsumer{
		config:   cfg,
		consumer: consumer,
		outbox:   outboxClient,
		stopCh:   make(chan struct{}),
		doneCh:   make(chan struct{}),
		logger:   logger,
	}, nil
}

// Run starts consuming Maxwell events
func (c *MaxwellConsumer) Run(ctx context.Context) error {
	defer close(c.doneCh)

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-c.stopCh:
			return nil
		default:
			_, value, err := c.consumer.ReadMessage(ctx)
			if err != nil {
				if err == context.Canceled {
					return nil
				}
				c.logger.Error("failed to read message", "error", err)
				continue
			}

			if err := c.processMessage(ctx, value); err != nil {
				c.logger.Error("failed to process message", "error", err)
				// Continue processing other messages
			}
		}
	}
}

// Stop stops the consumer
func (c *MaxwellConsumer) Stop() {
	close(c.stopCh)
	<-c.doneCh
	c.consumer.Close()
}

// processMessage processes a single Maxwell event
func (c *MaxwellConsumer) processMessage(ctx context.Context, value []byte) error {
	var maxwellEvent MaxwellEvent
	if err := json.Unmarshal(value, &maxwellEvent); err != nil {
		return fmt.Errorf("failed to unmarshal Maxwell event: %w", err)
	}

	// Only process committed events
	if !maxwellEvent.Commit {
		return nil
	}

	// Convert to outbox event for reliable processing
	if c.outbox != nil {
		eventType := fmt.Sprintf("%s.%s.%s", maxwellEvent.Database, maxwellEvent.Table, maxwellEvent.Type)
		payload := map[string]interface{}{
			"database":   maxwellEvent.Database,
			"table":      maxwellEvent.Table,
			"type":       maxwellEvent.Type,
			"timestamp":  maxwellEvent.TS,
			"xid":        maxwellEvent.XID,
			"data":       maxwellEvent.Data,
			"old":        maxwellEvent.Old,
		}

		// Use table name as aggregate type, primary key as aggregate ID
		aggregateID := c.extractAggregateID(maxwellEvent)
		aggregateType := maxwellEvent.Table

		if err := c.outbox.Enqueue(ctx, aggregateID, aggregateType, eventType, payload); err != nil {
			return fmt.Errorf("failed to enqueue outbox event: %w", err)
		}
	}

	// Call custom handler if provided
	if c.config.Handler != nil {
		return c.config.Handler(ctx, &maxwellEvent)
	}

	return nil
}

// extractAggregateID extracts the primary key value from the event data
func (c *MaxwellConsumer) extractAggregateID(event MaxwellEvent) string {
	// Try common primary key field names
	for _, pk := range []string{"id", "ID", "uuid", "UUID", "pk", "PK"} {
		if val, ok := event.Data[pk]; ok {
			return fmt.Sprintf("%v", val)
		}
	}
	// Fallback to xid
	return fmt.Sprintf("%d", event.XID)
}

// TableRouter routes Maxwell events to different handlers based on table
type TableRouter struct {
	handlers map[string]func(ctx context.Context, event *MaxwellEvent) error
	defaultH func(ctx context.Context, event *MaxwellEvent) error
}

// NewTableRouter creates a new table router
func NewTableRouter(defaultHandler func(ctx context.Context, event *MaxwellEvent) error) *TableRouter {
	return &TableRouter{
		handlers: make(map[string]func(ctx context.Context, event *MaxwellEvent) error),
		defaultH: defaultHandler,
	}
}

// Register registers a handler for a specific table (format: database.table)
func (r *TableRouter) Register(database, table string, handler func(ctx context.Context, event *MaxwellEvent) error) {
	key := database + "." + table
	r.handlers[key] = handler
}

// Route routes an event to the appropriate handler
func (r *TableRouter) Route(ctx context.Context, event *MaxwellEvent) error {
	key := event.Database + "." + event.Table
	if handler, ok := r.handlers[key]; ok {
		return handler(ctx, event)
	}
	if r.defaultH != nil {
		return r.defaultH(ctx, event)
	}
	return nil
}

// SchemaTracker tracks schema changes from Maxwell
type SchemaTracker struct {
	schemas map[string]TableSchema
}

// TableSchema represents a table schema
type TableSchema struct {
	Database string   `json:"database"`
	Table    string   `json:"table"`
	Columns  []string `json:"columns"`
	PK       []string `json:"pk"`
}

// NewSchemaTracker creates a new schema tracker
func NewSchemaTracker() *SchemaTracker {
	return &SchemaTracker{
		schemas: make(map[string]TableSchema),
	}
}

// TrackSchema tracks a schema from a Maxwell bootstrap or schema event
func (s *SchemaTracker) TrackSchema(event *MaxwellEvent) {
	if event.Type == "bootstrap" || event.Type == "schema" {
		// Maxwell schema events have database, table, columns, pk in data
		key := event.Database + "." + event.Table
		schema := TableSchema{
			Database: event.Database,
			Table:    event.Table,
		}
		if cols, ok := event.Data["columns"].([]interface{}); ok {
			for _, c := range cols {
				if col, ok := c.(string); ok {
					schema.Columns = append(schema.Columns, col)
				}
			}
		}
		if pk, ok := event.Data["pk"].([]interface{}); ok {
			for _, p := range pk {
				if col, ok := p.(string); ok {
					schema.PK = append(schema.PK, col)
				}
			}
		}
		s.schemas[key] = schema
	}
}

// GetSchema returns the schema for a table
func (s *SchemaTracker) GetSchema(database, table string) (TableSchema, bool) {
	key := database + "." + table
	schema, ok := s.schemas[key]
	return schema, ok
}
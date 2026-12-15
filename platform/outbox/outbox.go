package outbox

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"sync"
	"sync/atomic"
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
	ClaimedAt     *time.Time      `json:"claimed_at,omitempty"`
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

// GetPending claims a batch of unprocessed events using SELECT ... FOR
// UPDATE SKIP LOCKED inside a short transaction, stamping claimed_at so
// concurrent relays never process the same event twice. Stale claims
// (older than 30s, e.g. after a crash) become eligible again.
func (r *SQLRepository) GetPending(ctx context.Context, limit int) ([]*Event, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	query := `
		SELECT id, aggregate_id, aggregate_type, event_type, payload, created_at, processed_at, claimed_at, retry_count, last_error
		FROM platform_outbox_events
		WHERE processed_at IS NULL AND retry_count < 10
		  AND (claimed_at IS NULL OR claimed_at < NOW() - INTERVAL '30 seconds')
		ORDER BY created_at ASC
		FOR UPDATE SKIP LOCKED
		LIMIT $1
	`

	rows, err := tx.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, err
	}

	var events []*Event
	var ids []string
	placeholders := make([]string, 0, limit)
	for rows.Next() {
		var event Event
		var payload []byte
		var processedAt, claimedAt sql.NullTime

		err := rows.Scan(
			&event.ID, &event.AggregateID, &event.AggregateType, &event.EventType,
			&payload, &event.CreatedAt, &processedAt, &claimedAt, &event.RetryCount, &event.LastError)
		if err != nil {
			rows.Close()
			return nil, err
		}

		event.Payload = payload
		if processedAt.Valid {
			event.ProcessedAt = &processedAt.Time
		}
		if claimedAt.Valid {
			event.ClaimedAt = &claimedAt.Time
		}
		events = append(events, &event)
		ids = append(ids, event.ID.String())
		placeholders = append(placeholders, fmt.Sprintf("$%d", len(ids)))
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	if len(ids) > 0 {
		updateQuery := `UPDATE platform_outbox_events SET claimed_at = NOW() WHERE id IN (` + joinComma(placeholders) + `)`
		args := make([]interface{}, len(ids))
		for i, id := range ids {
			args[i] = id
		}
		if _, err := tx.ExecContext(ctx, updateQuery, args...); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return events, nil
}

// GetPendingForPartition claims events for a specific partition (for parallel relays).
func (r *SQLRepository) GetPendingForPartition(ctx context.Context, limit int, partitionID, partitionCount int) ([]*Event, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// Partition by hash of aggregate_id
	query := `
		SELECT id, aggregate_id, aggregate_type, event_type, payload, created_at, processed_at, claimed_at, retry_count, last_error
		FROM platform_outbox_events
		WHERE processed_at IS NULL AND retry_count < 10
		  AND (claimed_at IS NULL OR claimed_at < NOW() - INTERVAL '30 seconds')
		  AND (hashtext(aggregate_id) % $2) = $3
		ORDER BY created_at ASC
		FOR UPDATE SKIP LOCKED
		LIMIT $1
	`

	rows, err := tx.QueryContext(ctx, query, limit, partitionCount, partitionID)
	if err != nil {
		return nil, err
	}

	var events []*Event
	var ids []string
	placeholders := make([]string, 0, limit)
	for rows.Next() {
		var event Event
		var payload []byte
		var processedAt, claimedAt sql.NullTime

		err := rows.Scan(
			&event.ID, &event.AggregateID, &event.AggregateType, &event.EventType,
			&payload, &event.CreatedAt, &processedAt, &claimedAt, &event.RetryCount, &event.LastError)
		if err != nil {
			rows.Close()
			return nil, err
		}

		event.Payload = payload
		if processedAt.Valid {
			event.ProcessedAt = &processedAt.Time
		}
		if claimedAt.Valid {
			event.ClaimedAt = &claimedAt.Time
		}
		events = append(events, &event)
		ids = append(ids, event.ID.String())
		placeholders = append(placeholders, fmt.Sprintf("$%d", len(ids)))
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	if len(ids) > 0 {
		updateQuery := `UPDATE platform_outbox_events SET claimed_at = NOW() WHERE id IN (` + joinComma(placeholders) + `)`
		args := make([]interface{}, len(ids))
		for i, id := range ids {
			args[i] = id
		}
		if _, err := tx.ExecContext(ctx, updateQuery, args...); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return events, nil
}

func joinComma(parts []string) string {
	out := ""
	for i, s := range parts {
		if i > 0 {
			out += ","
		}
		out += s
	}
	return out
}

// MarkProcessed marks an event as processed
func (r *SQLRepository) MarkProcessed(ctx context.Context, id uuid.UUID) error {
	if r == nil || r.db == nil {
		return nil
	}
	query := `UPDATE platform_outbox_events SET processed_at = NOW(), claimed_at = NULL WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}

// MarkFailed marks an event as failed and increments retry count
func (r *SQLRepository) MarkFailed(ctx context.Context, id uuid.UUID, errMsg string) error {
	if r == nil || r.db == nil {
		return nil
	}
	query := `UPDATE platform_outbox_events SET retry_count = retry_count + 1, last_error = $2, claimed_at = NULL WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id, errMsg)
	return err
}

// MarkDead dead-letters an event that exhausted retries: terminally
// processed with DEAD status so operators can inspect/replay it manually.
func (r *SQLRepository) MarkDead(ctx context.Context, id uuid.UUID, errMsg string) error {
	if r == nil || r.db == nil {
		return nil
	}
	query := `UPDATE platform_outbox_events SET processed_at = NOW(), claimed_at = NULL, last_error = $2, status = 'DEAD' WHERE id = $1`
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

// WorkerPool provides a fixed-size worker pool for concurrent task execution.
type WorkerPool struct {
	workers    int
	taskQueue  chan func()
	wg         sync.WaitGroup
	closed     atomic.Bool
}

// NewWorkerPool creates a new worker pool with the given number of workers and queue size.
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

// Submit submits a task to the worker pool (non-blocking if queue has space).
func (wp *WorkerPool) Submit(task func()) bool {
	if wp.closed.Load() {
		return false
	}
	select {
	case wp.taskQueue <- task:
		return true
	default:
		return false // Queue full
	}
}

// SubmitWait submits a task and waits for it to be queued (blocks if queue full).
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

// Close shuts down the worker pool gracefully.
func (wp *WorkerPool) Close() {
	if wp.closed.CompareAndSwap(false, true) {
		close(wp.taskQueue)
		wp.wg.Wait()
	}
}

// ScaledOutboxRelay replaces the old Relay with worker pool and partition support.
type ScaledOutboxRelay struct {
	client         *Client
	publisher      PublisherFunc
	interval       time.Duration
	batchSize      int
	maxRetries     int
	workerPool     *WorkerPool
	partitionID    int
	partitionCount int
	stopCh         chan struct{}
	wg             sync.WaitGroup
}

// NewScaledOutboxRelay creates a new scaled outbox relay.
func NewScaledOutboxRelay(client *Client, publisher PublisherFunc, interval time.Duration, batchSize, maxRetries, workers, partitionID, partitionCount int) *ScaledOutboxRelay {
	if batchSize <= 0 {
		batchSize = 1000
	}
	if interval <= 0 {
		interval = 10 * time.Millisecond
	}
	if maxRetries <= 0 {
		maxRetries = 5
	}
	if workers <= 0 {
		workers = 100
	}
	if partitionCount <= 0 {
		partitionCount = 1
	}

	return &ScaledOutboxRelay{
		client:         client,
		publisher:      publisher,
		interval:       interval,
		batchSize:      batchSize,
		maxRetries:     maxRetries,
		workerPool:     NewWorkerPool(workers, workers*10),
		partitionID:    partitionID,
		partitionCount: partitionCount,
		stopCh:         make(chan struct{}),
	}
}

// Run starts the relay.
func (r *ScaledOutboxRelay) Run(ctx context.Context) {
	r.wg.Add(1)
	defer r.wg.Done()

	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			r.workerPool.Close()
			return
		case <-r.stopCh:
			r.workerPool.Close()
			return
		case <-ticker.C:
			r.processBatch(ctx)
		}
	}
}

// Stop stops the relay gracefully.
func (r *ScaledOutboxRelay) Stop() {
	close(r.stopCh)
	r.wg.Wait()
}

// processBatch fetches and processes a batch of events.
func (r *ScaledOutboxRelay) processBatch(ctx context.Context) {
	events, err := r.client.repo.GetPendingForPartition(ctx, r.batchSize, r.partitionID, r.partitionCount)
	if err != nil || len(events) == 0 {
		return
	}

	// Submit all events to worker pool
	for _, event := range events {
		event := event
		if err := r.workerPool.SubmitWait(ctx, func() {
			r.processEvent(ctx, event)
		}); err != nil {
			// Queue full or context cancelled - event will be picked up in next batch
			break
		}
	}
}

func (r *ScaledOutboxRelay) processEvent(ctx context.Context, event *Event) {
	// Poison events that exhausted retries are dead-lettered
	if r.maxRetries > 0 && event.RetryCount >= r.maxRetries {
		_ = r.client.repo.MarkDead(ctx, event.ID, "max retries exceeded")
		return
	}
	if err := r.publisher(ctx, event); err != nil {
		_ = r.client.repo.MarkFailed(ctx, event.ID, err.Error())
		return
	}
	_ = r.client.repo.MarkProcessed(ctx, event.ID)
}

// Relay processes outbox events and publishes them (legacy, kept for compatibility)
type Relay struct {
	client     *Client
	publisher  PublisherFunc
	interval   time.Duration
	batchSize  int
	maxRetries int
	stopCh     chan struct{}
}

// NewRelay creates a new outbox relay (legacy)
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

// Run starts the relay (legacy)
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

// Stop stops the relay (legacy)
func (r *Relay) Stop() {
	close(r.stopCh)
}

// relayWorkers bounds concurrent publishes per batch (legacy).
const relayWorkers = 10

func (r *Relay) processBatch(ctx context.Context) {
	events, err := r.client.repo.GetPending(ctx, r.batchSize)
	if err != nil {
		return
	}

	sem := make(chan struct{}, relayWorkers)
	var wg sync.WaitGroup
	for _, event := range events {
		event := event
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			r.processEvent(ctx, event)
		}()
	}
	wg.Wait()
}

func (r *Relay) processEvent(ctx context.Context, event *Event) {
	if r.maxRetries > 0 && event.RetryCount >= r.maxRetries {
		_ = r.client.repo.MarkDead(ctx, event.ID, "max retries exceeded")
		return
	}
	if err := r.publisher(ctx, event); err != nil {
		_ = r.client.repo.MarkFailed(ctx, event.ID, err.Error())
		return
	}
	_ = r.client.repo.MarkProcessed(ctx, event.ID)
}

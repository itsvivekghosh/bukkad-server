package saga

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/bhukkad/commerce/internal/service/delivery"
	"github.com/bhukkad/commerce/internal/service/order"
	"github.com/bhukkad/commerce/internal/service/payment"
	"github.com/bhukkad/commerce/pkg/database"
	"github.com/bhukkad/commerce/pkg/kafka"
)

// BatchedSagaOrchestrator wraps SagaOrchestrator with batched persistence
type BatchedSagaOrchestrator struct {
	*SagaOrchestrator

	// Batched persistence
	pendingUpdates chan *SagaInstance
	flushInterval  time.Duration
	batchSize      int
	wg             sync.WaitGroup
	stopCh         chan struct{}
	mu             sync.Mutex
	closed         bool
}

// NewBatchedSagaOrchestrator creates orchestrator with batched persistence
func NewBatchedSagaOrchestrator(
	db *database.Pool,
	kafkaProducer *kafka.Producer,
	orderSvc *order.Service,
	paymentSvc *payment.Service,
	deliverySvc *delivery.Service,
	flushInterval time.Duration,
	batchSize int,
) *BatchedSagaOrchestrator {
	if flushInterval <= 0 {
		flushInterval = 100 * time.Millisecond
	}
	if batchSize <= 0 {
		batchSize = 100
	}

	base := NewSagaOrchestrator(db, kafkaProducer, orderSvc, paymentSvc, deliverySvc)

	b := &BatchedSagaOrchestrator{
		SagaOrchestrator: base,
		pendingUpdates:   make(chan *SagaInstance, batchSize*2),
		flushInterval:    flushInterval,
		batchSize:        batchSize,
		stopCh:           make(chan struct{}),
	}

	b.wg.Add(1)
	go b.flushLoop()

	return b
}

func (b *BatchedSagaOrchestrator) flushLoop() {
	defer b.wg.Done()

	ticker := time.NewTicker(b.flushInterval)
	defer ticker.Stop()

	batch := make([]*SagaInstance, 0, b.batchSize)

	for {
		select {
		case instance := <-b.pendingUpdates:
			batch = append(batch, instance)
			if len(batch) >= b.batchSize {
				b.flushBatch(batch)
				batch = batch[:0]
			}
		case <-ticker.C:
			if len(batch) > 0 {
				b.flushBatch(batch)
				batch = batch[:0]
			}
		case <-b.stopCh:
			if len(batch) > 0 {
				b.flushBatch(batch)
			}
			return
		}
	}
}

func (b *BatchedSagaOrchestrator) flushBatch(batch []*SagaInstance) {
	if len(batch) == 0 {
		return
	}

	ctx := context.Background()
	tx, err := b.db.Begin(ctx)
	if err != nil {
		// Log error, re-queue
		for _, inst := range batch {
			select {
			case b.pendingUpdates <- inst:
			default:
				// Channel full, log error
			}
		}
		return
	}
	defer tx.Rollback(ctx)

	for _, inst := range batch {
		payloadBytes, _ := json.Marshal(inst.Payload)
		query := `
			UPDATE saga_instances 
			SET current_step = $2, status = $3, payload = $4, updated_at = NOW()
			WHERE id = $1
		`
		if _, err := tx.Exec(ctx, query, inst.ID, inst.CurrentStep, inst.Status, string(payloadBytes)); err != nil {
			// Log error, could re-queue
		}
	}

	if err := tx.Commit(ctx); err != nil {
		// Re-queue failed batch
		for _, inst := range batch {
			select {
			case b.pendingUpdates <- inst:
			default:
			}
		}
	}
}

// updateSagaInstance overrides the base method to use batched updates
func (b *BatchedSagaOrchestrator) updateSagaInstance(ctx context.Context, instance *SagaInstance) error {
	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		return b.SagaOrchestrator.updateSagaInstance(ctx, instance)
	}
	b.mu.Unlock()

	select {
	case b.pendingUpdates <- instance:
		return nil
	default:
		// Channel full, fall back to synchronous
		return b.SagaOrchestrator.updateSagaInstance(ctx, instance)
	}
}

func (b *BatchedSagaOrchestrator) Stop() {
	b.mu.Lock()
	b.closed = true
	b.mu.Unlock()

	close(b.stopCh)
	b.wg.Wait()
}
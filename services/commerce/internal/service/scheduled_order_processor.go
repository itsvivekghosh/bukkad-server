package service

import (
	"context"
	"fmt"
	"time"

	"github.com/bhukkad/commerce/internal/entity"
	"github.com/bhukkad/commerce/internal/repository"
)

// ---- Scheduled Order Processing (SCHEDULED -> PLACED) ----

type ScheduledOrderProcessor struct {
	orderRepo       repository.OrderRepository
	eventPublisher  *OrderEventPublisher
	etaService      *OrderEtaService
	transactFunc    func(ctx context.Context, fn func(context.Context) error) error
}

func NewScheduledOrderProcessor(
	orderRepo repository.OrderRepository,
	eventPublisher *OrderEventPublisher,
	etaService *OrderEtaService,
) *ScheduledOrderProcessor {
	return &ScheduledOrderProcessor{
		orderRepo:      orderRepo,
		eventPublisher: eventPublisher,
		etaService:     etaService,
	}
}

const ScheduledBatchSize = 100

func (p *ScheduledOrderProcessor) DispatchDueOrders(ctx context.Context) error {
	totalProcessed := 0
	iterations := 0
	maxIterations := 10

	for iterations < maxIterations {
		batchProcessed := p.dispatchNextBatch(ctx)
		if batchProcessed == 0 {
			break
		}
		totalProcessed += batchProcessed
		time.Sleep(50 * time.Millisecond)
		if batchProcessed < ScheduledBatchSize {
			break
		}
		iterations++
	}

	if totalProcessed > 0 {
		fmt.Printf("Scheduled order dispatch completed | processed=%d\n", totalProcessed)
	}
	return nil
}

func (p *ScheduledOrderProcessor) dispatchNextBatch(ctx context.Context) int {
	now := time.Now()
	due, err := p.orderRepo.FindByStatusAndScheduledAtLessThanEqual(ctx, string(entity.StatusAwaitingPayment), now, 0, ScheduledBatchSize)
	if err != nil {
		fmt.Printf("Failed to fetch due scheduled orders: %v\n", err)
		return 0
	}

	for _, candidate := range due {
		orderID := candidate.ID
		if err := p.dispatchOne(ctx, orderID); err != nil {
			fmt.Printf("Failed to dispatch scheduled order %d: %v\n", orderID, err)
		}
	}
	return len(due)
}

func (p *ScheduledOrderProcessor) dispatchOne(ctx context.Context, orderID int64) error {
	return p.transactFunc(ctx, func(ctx context.Context) error {
		order, err := p.orderRepo.FindByID(ctx, orderID)
		if err != nil || order == nil {
			return nil // idempotent no-op
		}
		if order.Status != string(entity.StatusAwaitingPayment) {
			return nil // already moved on — idempotent no-op
		}
		previous := order.Status
		order.Status = string(entity.StatusPlaced)
		order.ScheduledAt = nil
		if err := p.orderRepo.UpdateStatus(ctx, orderID, order.Status); err != nil {
			return err
		}
		p.eventPublisher.OrderStatusChanged(ctx, orderID, order.Status)
		fmt.Printf("Scheduled order dispatched | orderId=%d | orderNumber=%s | from=%s\n",
			order.ID, order.OrderNumber, previous)
		return nil
	})
}

// SetTransactionFunc sets the transaction wrapper (wired by main.go).
func (p *ScheduledOrderProcessor) SetTransactionFunc(f func(ctx context.Context, fn func(context.Context) error) error) {
	p.transactFunc = f
}
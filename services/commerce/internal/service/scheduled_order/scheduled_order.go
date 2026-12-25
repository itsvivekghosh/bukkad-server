package scheduled_order

import (
	"context"
	"errors"
	"fmt"
	"time"

	order_domain "github.com/bhukkad/commerce/internal/domain/order"
	order_repo "github.com/bhukkad/commerce/internal/repository/order"
	"github.com/bhukkad/commerce/internal/service/order"
	"github.com/google/uuid"
)

// Service processes scheduled orders at their scheduled time.
type Service struct {
	orderRepo order_repo.RepositoryInterface
	orderSvc  *order.Service
	ticker    *time.Ticker
	stopCh    chan struct{}
	running   bool
}

// NewService creates a new scheduled order processor.
func NewService(repo order_repo.RepositoryInterface, orderSvc *order.Service) *Service {
	return &Service{
		orderRepo: repo,
		orderSvc:  orderSvc,
		stopCh:    make(chan struct{}),
	}
}

// Start begins polling for due scheduled orders.
func (s *Service) Start(ctx context.Context, interval time.Duration) {
	s.running = true
	s.ticker = time.NewTicker(interval)

	go s.pollLoop(ctx)
}

// Stop stops the scheduled order processor.
func (s *Service) Stop() {
	close(s.stopCh)
	if s.ticker != nil {
		s.ticker.Stop()
	}
	s.running = false
}

// pollLoop continuously checks for due scheduled orders.
func (s *Service) pollLoop(ctx context.Context) {
	defer s.ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-s.stopCh:
			return
		case <-s.ticker.C:
			if err := s.processDueOrders(ctx); err != nil {
				// Log error but continue polling
				_ = err
			}
		}
	}
}

// processDueOrders finds and processes all due scheduled orders.
func (s *Service) processDueOrders(ctx context.Context) error {
	dueOrders, err := s.orderRepo.GetDueScheduledOrders(ctx)
	if err != nil {
		return fmt.Errorf("get due scheduled orders: %w", err)
	}

	for _, so := range dueOrders {
		if err := s.processScheduledOrder(ctx, so); err != nil {
			// Mark as failed and continue
			_ = s.markAsFailed(ctx, so.ID, err.Error())
			continue
		}
	}

	return nil
}

// processScheduledOrder converts a scheduled order into a regular order.
func (s *Service) processScheduledOrder(ctx context.Context, so *order_domain.ScheduledOrder) error {
	// Convert scheduled order to regular order create request
	req := &order_domain.OrderCreateRequest{
		CustomerID:          so.CustomerID,
		RestaurantID:        so.RestaurantID,
		Items:               so.Items,
		SpecialInstructions: so.SpecialInstructions,
		DeliveryAddressID:   so.DeliveryAddressID,
		FulfillmentType:     so.FulfillmentType,
	}

	// Create the order through the order service
	if _, err := s.orderSvc.CreateOrder(ctx, req); err != nil {
		return fmt.Errorf("create order from scheduled: %w", err)
	}

	// Mark the scheduled order as processed
	if err := s.markAsProcessed(ctx, so.ID); err != nil {
		return fmt.Errorf("mark scheduled order processed: %w", err)
	}

	return nil
}

// markAsProcessed updates the scheduled order status to PROCESSED.
func (s *Service) markAsProcessed(ctx context.Context, id uuid.UUID) error {
	so, err := s.orderRepo.GetScheduledOrder(ctx, id)
	if err != nil {
		return err
	}
	if so == nil {
		return errors.New("scheduled order not found")
	}
	so.Status = "PROCESSED"
	return s.orderRepo.UpdateScheduledOrder(ctx, so)
}

// markAsFailed updates the scheduled order status to FAILED.
func (s *Service) markAsFailed(ctx context.Context, id uuid.UUID, reason string) error {
	so, err := s.orderRepo.GetScheduledOrder(ctx, id)
	if err != nil {
		return err
	}
	if so == nil {
		return errors.New("scheduled order not found")
	}
	so.Status = "FAILED"
	so.SpecialInstructions = reason
	return s.orderRepo.UpdateScheduledOrder(ctx, so)
}

// IsRunning returns whether the processor is currently running.
func (s *Service) IsRunning() bool {
	return s.running
}
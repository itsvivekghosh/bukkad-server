package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/bhukkad/commerce/internal/entity"
	"github.com/bhukkad/commerce/internal/repository"
)

// ---- Order Saga Compensation Service ----

type OrderSagaCompensationService struct {
	orderRepo         repository.OrderRepository
	orderItemRepo     repository.OrderItemRepository
	timelineRepo      repository.OrderTimelineEventRepository
	eventPublisher    *OrderEventPublisher
	transactFunc      func(ctx context.Context, fn func(context.Context) error) error
}

func NewOrderSagaCompensationService(
	orderRepo repository.OrderRepository,
	orderItemRepo repository.OrderItemRepository,
	timelineRepo repository.OrderTimelineEventRepository,
	eventPublisher *OrderEventPublisher,
) *OrderSagaCompensationService {
	return &OrderSagaCompensationService{
		orderRepo:       orderRepo,
		orderItemRepo:   orderItemRepo,
		timelineRepo:    timelineRepo,
		eventPublisher:  eventPublisher,
	}
}

func (s *OrderSagaCompensationService) CompensatePaymentFailed(ctx context.Context, orderID int64, reason string) error {
	return s.transactFunc(ctx, func(ctx context.Context) error {
		order, err := s.orderRepo.FindByID(ctx, orderID)
		if err != nil {
			return errors.New("order not found: " + fmt.Sprint(orderID))
		}
		if order.Status != string(entity.StatusAwaitingPayment) {
			fmt.Printf("ORDER_SAGA_COMPENSATE_SKIP | orderId=%d | status=%s\n", orderID, order.Status)
			return nil // idempotent no-op
		}
		order.Status = string(entity.StatusPaymentFailed)
		order.CancellationReason = truncateReason(reason)
		if err := s.orderRepo.UpdateStatus(ctx, orderID, order.Status); err != nil {
			return err
		}
		lines := s.reservedLines(ctx, orderID)
		s.eventPublisher.StockReleaseRequested(ctx, orderID, lines)
		s.eventPublisher.OrderStatusChanged(ctx, orderID, order.Status)
		fmt.Printf("ORDER_SAGA_COMPENSATED | orderId=%d | reason=%s\n", orderID, reason)
		return nil
	})
}

func (s *OrderSagaCompensationService) ConfirmOnPaymentSettled(ctx context.Context, orderID, paymentID int64) error {
	return s.transactFunc(ctx, func(ctx context.Context) error {
		order, err := s.orderRepo.FindByID(ctx, orderID)
		if err != nil {
			return errors.New("order not found: " + fmt.Sprint(orderID))
		}
		if order.Status == string(entity.StatusConfirmed) {
			fmt.Printf("ORDER_SAGA_CONFIRM_SKIP | orderId=%d | already confirmed\n", orderID)
			return nil
		}
		if order.Status != string(entity.StatusAwaitingPayment) {
			return fmt.Errorf("order %d cannot be confirmed from status %s", orderID, order.Status)
		}
		order.Status = string(entity.StatusConfirmed)
		if err := s.orderRepo.UpdateStatus(ctx, orderID, order.Status); err != nil {
			return err
		}
		timeline := &entity.OrderTimelineEvent{
			OrderID:   orderID,
			EventType: string(entity.StatusConfirmed),
			CreatedAt: time.Now(),
		}
		if err := s.timelineRepo.Create(ctx, timeline); err != nil {
			return err
		}
		s.eventPublisher.OrderStatusChanged(ctx, orderID, order.Status)
		fmt.Printf("ORDER_SAGA_CONFIRMED | orderId=%d | paymentId=%d\n", orderID, paymentID)
		return nil
	})
}

func (s *OrderSagaCompensationService) reservedLines(ctx context.Context, orderID int64) []StockReservationLine {
	items, err := s.orderItemRepo.FindByOrderID(ctx, orderID)
	if err != nil {
		return nil
	}
	lines := make([]StockReservationLine, len(items))
	for i, item := range items {
		lines[i] = StockReservationLine{
			MenuItemID:   item.MenuItemID,
			MenuItemName: item.ItemName,
			Quantity:     item.Quantity,
		}
	}
	return lines
}

func truncateReason(value string) string {
	if strings.TrimSpace(value) == "" {
		return "payment_failed"
	}
	if len(value) <= 200 {
		return value
	}
	return value[:200]
}

// SetTransactionFunc for compensation service.
func (s *OrderSagaCompensationService) SetTransactionFunc(f func(ctx context.Context, fn func(context.Context) error) error) {
	s.transactFunc = f
}
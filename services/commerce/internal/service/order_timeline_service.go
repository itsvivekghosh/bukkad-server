package service

import (
	"context"
	"errors"
	"time"

	"github.com/bhukkad/commerce/internal/entity"
	"github.com/bhukkad/commerce/internal/repository"
)

// ---- Order Timeline Service ----

type OrderTimelineService struct {
	timelineRepo repository.OrderTimelineEventRepository
	orderRepo    repository.OrderRepository
}

func NewOrderTimelineService(
	timelineRepo repository.OrderTimelineEventRepository,
	orderRepo repository.OrderRepository,
) *OrderTimelineService {
	return &OrderTimelineService{
		timelineRepo: timelineRepo,
		orderRepo:    orderRepo,
	}
}

type RecordTimelineEventRequest struct {
	OrderID   int64  `json:"order_id"`
	EventType string `json:"event_type"`
}

type OrderTimelineEventResponse struct {
	ID        int64     `json:"id"`
	OrderID   int64     `json:"order_id"`
	EventType string    `json:"event_type"`
	Status    string    `json:"status,omitempty"`
	Message   string    `json:"message,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

func (s *OrderTimelineService) RecordEvent(ctx context.Context, req RecordTimelineEventRequest) (*OrderTimelineEventResponse, error) {
	exists, err := s.orderRepo.ExistsByID(ctx, req.OrderID)
	if err != nil || !exists {
		return nil, errors.New("order not found")
	}

	event := &entity.OrderTimelineEvent{
		OrderID:   req.OrderID,
		EventType: req.EventType,
		CreatedAt: time.Now(),
	}
	if err := s.timelineRepo.Create(ctx, event); err != nil {
		return nil, err
	}
	return toTimelineResponse(event), nil
}

func (s *OrderTimelineService) GetTimelineForOrder(ctx context.Context, orderID int64) ([]*OrderTimelineEventResponse, error) {
	exists, err := s.orderRepo.ExistsByID(ctx, orderID)
	if err != nil || !exists {
		return nil, errors.New("order not found")
	}
	events, err := s.timelineRepo.FindByOrderIDOrderByCreatedAtAsc(ctx, orderID)
	if err != nil {
		return nil, err
	}
	responses := make([]*OrderTimelineEventResponse, len(events))
	for i, e := range events {
		responses[i] = toTimelineResponse(e)
	}
	return responses, nil
}

func toTimelineResponse(e *entity.OrderTimelineEvent) *OrderTimelineEventResponse {
	return &OrderTimelineEventResponse{
		ID:        e.ID,
		OrderID:   e.OrderID,
		EventType: e.EventType,
		Status:    e.Status,
		Message:   e.Message,
		CreatedAt: e.CreatedAt,
	}
}
package fulfillment

import (
	"context"
	"fmt"
	"time"

	fulfillment_domain "github.com/bhukkad/commerce/internal/domain/fulfillment"
	fulfillment_repo "github.com/bhukkad/commerce/internal/repository/fulfillment"
	"github.com/bhukkad/commerce/pkg/kafka"
	"github.com/bhukkad/commerce/pkg/redis"
)

type Service struct {
	repo  *fulfillment_repo.Repository
	kafka *kafka.Producer
	redis *redis.Client
}

func NewService(repo *fulfillment_repo.Repository, kafkaProducer *kafka.Producer, redisClient *redis.Client) *Service {
	return &Service{repo: repo, kafka: kafkaProducer, redis: redisClient}
}

func (s *Service) CreateFulfillment(ctx context.Context, req *fulfillment_domain.FulfillmentCreateRequest) (*fulfillment_domain.FulfillmentResponse, error) {
	f := &fulfillment_domain.Fulfillment{
		OrderID:       req.OrderID,
		CustomerID:    req.CustomerID,
		RestaurantID:  req.RestaurantID,
		Status:        fulfillment_domain.FulfillmentStatusPending,
		Type:          req.Type,
		AgentID:       req.AgentID,
	}

	created, err := s.repo.CreateFulfillment(ctx, f)
	if err != nil {
		return nil, fmt.Errorf("create fulfillment: %w", err)
	}

	if req.DeliveryAddressID != nil {
		addr, err := s.repo.GetDeliveryAddress(ctx, *req.DeliveryAddressID)
		if err == nil && addr != nil {
			created.DeliveryAddress = addr
		}
	}

	event := FulfillmentCreatedEvent{
		FulfillmentID: created.ID,
		OrderID:       created.OrderID,
		CustomerID:    created.CustomerID,
		RestaurantID:  created.RestaurantID,
		Type:          created.Type,
		Status:        created.Status,
	}
	s.publishEvent(ctx, "fulfillment.created", event)

	return &fulfillment_domain.FulfillmentResponse{Fulfillment: created}, nil
}

func (s *Service) GetFulfillment(ctx context.Context, id int64) (*fulfillment_domain.FulfillmentResponse, error) {
	f, err := s.repo.GetFulfillmentByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if f == nil {
		return nil, fmt.Errorf("fulfillment not found")
	}

	resp := &fulfillment_domain.FulfillmentResponse{Fulfillment: f}

	if f.Type == fulfillment_domain.FulfillmentTypeDelivery {
		tracking, _ := s.repo.GetShipmentTrackingByFulfillmentID(ctx, f.ID)
		resp.Tracking = tracking
	}

	return resp, nil
}

func (s *Service) GetFulfillmentByOrderID(ctx context.Context, orderID int64) (*fulfillment_domain.FulfillmentResponse, error) {
	f, err := s.repo.GetFulfillmentByOrderID(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if f == nil {
		return nil, fmt.Errorf("fulfillment not found for order")
	}

	resp := &fulfillment_domain.FulfillmentResponse{Fulfillment: f}

	if f.Type == fulfillment_domain.FulfillmentTypeDelivery {
		tracking, _ := s.repo.GetShipmentTrackingByFulfillmentID(ctx, f.ID)
		resp.Tracking = tracking
	}

	return resp, nil
}

func (s *Service) UpdateFulfillment(ctx context.Context, id int64, req *fulfillment_domain.FulfillmentUpdateRequest) (*fulfillment_domain.FulfillmentResponse, error) {
	f, err := s.repo.GetFulfillmentByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if f == nil {
		return nil, fmt.Errorf("fulfillment not found")
	}

	oldStatus := f.Status

	if req.Status != nil {
		if !s.isValidStatusTransition(f.Status, *req.Status) {
			return nil, fmt.Errorf("invalid status transition from %s to %s", f.Status, *req.Status)
		}
		f.Status = *req.Status

		now := time.Now()
		switch *req.Status {
		case fulfillment_domain.FulfillmentStatusAssigned:
			f.AssignedAt = &now
		case fulfillment_domain.FulfillmentStatusPickedUp:
			f.PickedUpAt = &now
		case fulfillment_domain.FulfillmentStatusDelivered:
			f.DeliveredAt = &now
		}
	}

	if req.AgentID != nil {
		f.AgentID = req.AgentID
	}

	if err := s.repo.UpdateFulfillment(ctx, f); err != nil {
		return nil, fmt.Errorf("update fulfillment: %w", err)
	}

	if req.Status != nil && oldStatus != *req.Status {
		event := FulfillmentStatusChangedEvent{
			FulfillmentID: f.ID,
			OrderID:       f.OrderID,
			OldStatus:     oldStatus,
			NewStatus:     *req.Status,
		}
		s.publishEvent(ctx, "fulfillment.status_changed", event)
	}

	return s.GetFulfillment(ctx, id)
}

func (s *Service) AssignAgent(ctx context.Context, fulfillmentID int64, agentID int64) (*fulfillment_domain.FulfillmentResponse, error) {
	return s.UpdateFulfillment(ctx, fulfillmentID, &fulfillment_domain.FulfillmentUpdateRequest{
		Status:  ptr(fulfillment_domain.FulfillmentStatusAssigned),
		AgentID: &agentID,
	})
}

func (s *Service) MarkPickedUp(ctx context.Context, fulfillmentID int64) (*fulfillment_domain.FulfillmentResponse, error) {
	return s.UpdateFulfillment(ctx, fulfillmentID, &fulfillment_domain.FulfillmentUpdateRequest{
		Status: ptr(fulfillment_domain.FulfillmentStatusPickedUp),
	})
}

func (s *Service) MarkDelivered(ctx context.Context, fulfillmentID int64) (*fulfillment_domain.FulfillmentResponse, error) {
	return s.UpdateFulfillment(ctx, fulfillmentID, &fulfillment_domain.FulfillmentUpdateRequest{
		Status: ptr(fulfillment_domain.FulfillmentStatusDelivered),
	})
}

func (s *Service) CancelFulfillment(ctx context.Context, fulfillmentID int64, reason string) error {
	f, err := s.repo.GetFulfillmentByID(ctx, fulfillmentID)
	if err != nil {
		return err
	}
	if f == nil {
		return fmt.Errorf("fulfillment not found")
	}

	if !f.CanCancel() {
		return fmt.Errorf("cannot cancel fulfillment in status %s", f.Status)
	}

	f.Status = fulfillment_domain.FulfillmentStatusCancelled
	if err := s.repo.UpdateFulfillment(ctx, f); err != nil {
		return fmt.Errorf("cancel fulfillment: %w", err)
	}

	event := FulfillmentCancelledEvent{
		FulfillmentID: f.ID,
		OrderID:       f.OrderID,
		Reason:        reason,
	}
	s.publishEvent(ctx, "fulfillment.cancelled", event)

	return nil
}

func (s *Service) ListFulfillments(ctx context.Context, filter fulfillment_repo.FulfillmentFilter) ([]*fulfillment_domain.Fulfillment, error) {
	return s.repo.ListFulfillments(ctx, filter)
}

func (s *Service) CreateDeliveryAddress(ctx context.Context, req *fulfillment_domain.DeliveryAddress) (*fulfillment_domain.DeliveryAddress, error) {
	if req.IsDefault {
		s.repo.UpdateDefaultAddress(ctx, req.CustomerID, req.ID)
	}
	return s.repo.CreateDeliveryAddress(ctx, req)
}

func (s *Service) GetDeliveryAddress(ctx context.Context, id int64) (*fulfillment_domain.DeliveryAddress, error) {
	return s.repo.GetDeliveryAddress(ctx, id)
}

func (s *Service) ListDeliveryAddresses(ctx context.Context, customerID int64) ([]*fulfillment_domain.DeliveryAddress, error) {
	return s.repo.ListDeliveryAddresses(ctx, customerID)
}

func (s *Service) CreateShipmentTracking(ctx context.Context, req *fulfillment_domain.ShipmentTrackingCreateRequest) (*fulfillment_domain.ShipmentTracking, error) {
	t := &fulfillment_domain.ShipmentTracking{
		FulfillmentID:  req.FulfillmentID,
		TrackingNumber: req.TrackingNumber,
		Carrier:        req.Carrier,
		Status:         "CREATED",
	}
	return s.repo.CreateShipmentTracking(ctx, t)
}

func (s *Service) GetShipmentTracking(ctx context.Context, id int64) (*fulfillment_domain.ShipmentTracking, error) {
	return s.repo.GetShipmentTracking(ctx, id)
}

func (s *Service) UpdateShipmentTracking(ctx context.Context, id int64, req *fulfillment_domain.ShipmentTrackingUpdateRequest) (*fulfillment_domain.ShipmentTracking, error) {
	t, err := s.repo.GetShipmentTracking(ctx, id)
	if err != nil {
		return nil, err
	}
	if t == nil {
		return nil, fmt.Errorf("tracking not found")
	}

	if req.Status != "" {
		t.Status = req.Status
		if err := s.repo.UpdateShipmentTracking(ctx, t); err != nil {
			return nil, err
		}

		event := TrackingUpdatedEvent{
			TrackingID:    t.ID,
			FulfillmentID: t.FulfillmentID,
			Status:        t.Status,
			TrackingNumber: t.TrackingNumber,
		}
		s.publishEvent(ctx, "tracking.updated", event)
	}

	if req.Event.Status != "" {
		event := &fulfillment_domain.TrackingEvent{
			TrackingID:  t.ID,
			Status:      req.Event.Status,
			Location:    req.Event.Location,
			Description: req.Event.Description,
			Timestamp:   time.Now(),
		}
		s.repo.CreateTrackingEvent(ctx, event)
	}

	return s.repo.GetShipmentTracking(ctx, id)
}

func (s *Service) AddTrackingEvent(ctx context.Context, trackingID int64, req *fulfillment_domain.TrackingEventRequest) (*fulfillment_domain.TrackingEvent, error) {
	event := &fulfillment_domain.TrackingEvent{
		TrackingID:  trackingID,
		Status:      req.Status,
		Location:    req.Location,
		Description: req.Description,
		Timestamp:   time.Now(),
	}
	return s.repo.CreateTrackingEvent(ctx, event)
}

func (s *Service) isValidStatusTransition(from, to fulfillment_domain.FulfillmentStatus) bool {
	validTransitions := map[fulfillment_domain.FulfillmentStatus][]fulfillment_domain.FulfillmentStatus{
		fulfillment_domain.FulfillmentStatusPending:   {fulfillment_domain.FulfillmentStatusAssigned, fulfillment_domain.FulfillmentStatusCancelled},
		fulfillment_domain.FulfillmentStatusAssigned:  {fulfillment_domain.FulfillmentStatusPickedUp, fulfillment_domain.FulfillmentStatusCancelled},
		fulfillment_domain.FulfillmentStatusPickedUp:  {fulfillment_domain.FulfillmentStatusInTransit, fulfillment_domain.FulfillmentStatusDelivered},
		fulfillment_domain.FulfillmentStatusInTransit: {fulfillment_domain.FulfillmentStatusDelivered, fulfillment_domain.FulfillmentStatusFailed},
		fulfillment_domain.FulfillmentStatusDelivered: {},
		fulfillment_domain.FulfillmentStatusFailed:    {},
		fulfillment_domain.FulfillmentStatusCancelled: {},
	}

	allowed := validTransitions[from]
	for _, status := range allowed {
		if status == to {
			return true
		}
	}
	return false
}

func (s *Service) publishEvent(ctx context.Context, eventType string, payload interface{}) {
	// Best effort event publishing
}

type FulfillmentCreatedEvent struct {
	FulfillmentID int64                          `json:"fulfillment_id"`
	OrderID       int64                          `json:"order_id"`
	CustomerID    int64                          `json:"customer_id"`
	RestaurantID  int64                          `json:"restaurant_id"`
	Type          fulfillment_domain.FulfillmentType `json:"type"`
	Status        fulfillment_domain.FulfillmentStatus `json:"status"`
}

type FulfillmentStatusChangedEvent struct {
	FulfillmentID int64                          `json:"fulfillment_id"`
	OrderID       int64                          `json:"order_id"`
	OldStatus     fulfillment_domain.FulfillmentStatus `json:"old_status"`
	NewStatus     fulfillment_domain.FulfillmentStatus `json:"new_status"`
}

type FulfillmentCancelledEvent struct {
	FulfillmentID int64  `json:"fulfillment_id"`
	OrderID       int64  `json:"order_id"`
	Reason        string `json:"reason"`
}

type TrackingUpdatedEvent struct {
	TrackingID     int64  `json:"tracking_id"`
	FulfillmentID  int64  `json:"fulfillment_id"`
	Status         string `json:"status"`
	TrackingNumber string `json:"tracking_number"`
}

func ptr[T any](v T) *T {
	return &v
}
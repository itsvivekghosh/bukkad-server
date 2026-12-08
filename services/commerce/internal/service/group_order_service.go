package service

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/bhukkad/commerce/internal/entity"
	"github.com/bhukkad/commerce/internal/repository"
)

// ---- Group Order Service ----

type GroupOrderService struct {
	groupOrderRepo repository.GroupOrderRepository
	mu             sync.Mutex
	members        map[int64][]int64
}

func NewGroupOrderService(groupOrderRepo repository.GroupOrderRepository) *GroupOrderService {
	return &GroupOrderService{groupOrderRepo: groupOrderRepo, members: make(map[int64][]int64)}
}

type CreateGroupOrderRequest struct {
	HostUserID    int64  `json:"host_user_id"`
	Title         string `json:"title,omitempty"`
	RestaurantID  int64  `json:"restaurant_id"`
}

type GroupOrderResponse struct {
	ID          int64     `json:"id"`
	HostUserID  int64     `json:"host_user_id"`
	Title       string    `json:"title,omitempty"`
	Status      string    `json:"status"`
	RestaurantID int64    `json:"restaurant_id"`
	PlacedAt    *time.Time `json:"placed_at,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

func (s *GroupOrderService) CreateGroupOrder(ctx context.Context, req CreateGroupOrderRequest) (*GroupOrderResponse, error) {
	if req.HostUserID <= 0 {
		return nil, errors.New("host user ID is required")
	}
	if req.RestaurantID <= 0 {
		return nil, errors.New("restaurant ID is required")
	}
	order := &entity.GroupOrder{
		HostUserID:   req.HostUserID,
		Title:        req.Title,
		Status:       entity.GroupOrderStatusOpen,
		RestaurantID: req.RestaurantID,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	if err := s.groupOrderRepo.Create(ctx, order); err != nil {
		return nil, fmt.Errorf("failed to create group order: %w", err)
	}
	return groupOrderResponse(order), nil
}

func (s *GroupOrderService) PlaceGroupOrder(ctx context.Context, orderID int64) (*GroupOrderResponse, error) {
	order, err := s.groupOrderRepo.FindByID(ctx, orderID)
	if err != nil {
		return nil, errors.New("group order not found")
	}
	if order.Status != entity.GroupOrderStatusOpen {
		return nil, errors.New("group order is not open")
	}
	now := time.Now()
	order.PlacedAt = &now
	order.Status = entity.GroupOrderStatusPlaced
	order.UpdatedAt = now
	if err := s.groupOrderRepo.Update(ctx, order); err != nil {
		return nil, err
	}
	return groupOrderResponse(order), nil
}

// GetGroupOrder returns a group order by ID.
func (s *GroupOrderService) GetGroupOrder(ctx context.Context, id int64) (*GroupOrderResponse, error) {
	order, err := s.groupOrderRepo.FindByID(ctx, id)
	if err != nil {
		return nil, errors.New("group order not found")
	}
	return groupOrderResponse(order), nil
}

// JoinGroupOrder adds a participant to a group order.
func (s *GroupOrderService) JoinGroupOrder(ctx context.Context, orderID int64, userID int64) error {
	order, err := s.groupOrderRepo.FindByID(ctx, orderID)
	if err != nil {
		return errors.New("group order not found")
	}
	if order.Status != entity.GroupOrderStatusOpen {
		return errors.New("group order is not open")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, m := range s.members[orderID] {
		if m == userID {
			return nil // already a member
		}
	}
	s.members[orderID] = append(s.members[orderID], userID)
	return nil
}

// GetGroupOrderMembers returns the member user IDs for a group order.
func (s *GroupOrderService) GetGroupOrderMembers(ctx context.Context, orderID int64) []int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]int64, len(s.members[orderID]))
	copy(out, s.members[orderID])
	return out
}

func groupOrderResponse(o *entity.GroupOrder) *GroupOrderResponse {
	return &GroupOrderResponse{
		ID:          o.ID,
		HostUserID:  o.HostUserID,
		Title:       o.Title,
		Status:      o.Status,
		RestaurantID: o.RestaurantID,
		PlacedAt:    o.PlacedAt,
		CreatedAt:   o.CreatedAt,
	}
}
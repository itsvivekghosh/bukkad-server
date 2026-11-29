package service

import (
	"context"
	"errors"
	"sort"
)

// OrderQueryService provides read-side order queries.
type OrderQueryService struct {
	repo OrderQueryRepo
}

// OrderQueryRepo is the minimal read repo.
type OrderQueryRepo interface {
	FindByCustomer(ctx context.Context, customerID int64, offset, limit int) ([]*OrderView, error)
	FindByID(ctx context.Context, id int64) (*OrderView, error)
}

// OrderView is a read projection.
type OrderView struct {
	ID         int64
	CustomerID int64
	RestaurantID int64
	Status     string
	Total      float64
}

// NewOrderQueryService creates an order query service.
func NewOrderQueryService(repo OrderQueryRepo) *OrderQueryService {
	return &OrderQueryService{repo: repo}
}

// ListByCustomer returns orders for a customer.
func (s *OrderQueryService) ListByCustomer(ctx context.Context, customerID int64, offset, limit int) ([]*OrderView, error) {
	return s.repo.FindByCustomer(ctx, customerID, offset, limit)
}

// GetByID returns an order by ID.
func (s *OrderQueryService) GetByID(ctx context.Context, id int64) (*OrderView, error) {
	return s.repo.FindByID(ctx, id)
}

// SortByTotalDesc sorts orders by total descending.
func (s *OrderQueryService) SortByTotalDesc(orders []*OrderView) []*OrderView {
	out := make([]*OrderView, len(orders))
	copy(out, orders)
	sort.SliceStable(out, func(i, j int) bool { return out[i].Total > out[j].Total })
	return out
}

var _ = errors.New
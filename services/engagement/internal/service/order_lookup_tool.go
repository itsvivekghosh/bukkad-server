package service

import (
	"context"
	"errors"
	"fmt"
)

// OrderLookupTool looks up orders by ID for the support bot.
type OrderLookupTool struct {
	repo OrderLookupRepository
}

// OrderLookupRepository is the minimal order lookup interface.
type OrderLookupRepository interface {
	FindOrderByID(ctx context.Context, orderID int64) (*OrderSummary, error)
}

// OrderSummary is a minimal order projection.
type OrderSummary struct {
	ID       int64
	Status   string
	Customer string
	Total    float64
}

// NewOrderLookupTool creates an order lookup tool.
func NewOrderLookupTool(repo OrderLookupRepository) *OrderLookupTool {
	return &OrderLookupTool{repo: repo}
}

// ErrOrderNotFound is returned when an order is not found.
var ErrOrderNotFound = errors.New("order not found")

// Lookup returns an order summary by ID.
func (t *OrderLookupTool) Lookup(ctx context.Context, orderID int64) (*OrderSummary, error) {
	o, err := t.repo.FindOrderByID(ctx, orderID)
	if err != nil {
		return nil, ErrOrderNotFound
	}
	return o, nil
}

// Describe returns a human-readable description.
func (t *OrderLookupTool) Describe(o *OrderSummary) string {
	if o == nil {
		return "no order"
	}
	return fmt.Sprintf("order %d: status=%s total=%.2f", o.ID, o.Status, o.Total)
}
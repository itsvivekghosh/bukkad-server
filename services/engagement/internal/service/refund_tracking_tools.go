package service

import (
	"context"
	"errors"
	"fmt"
)

// RefundTool processes refund requests for the support bot.
type RefundTool struct {
	payment PaymentRefundPort
}

// PaymentRefundPort is the minimal payment refund interface.
type PaymentRefundPort interface {
	Refund(ctx context.Context, orderID int64, amount float64) (string, error)
}

// NewRefundTool creates a refund tool.
func NewRefundTool(payment PaymentRefundPort) *RefundTool {
	return &RefundTool{payment: payment}
}

// ErrRefundNotAllowed is returned when a refund cannot be processed.
var ErrRefundNotAllowed = errors.New("refund not allowed")

// Process refunds an order up to the order total.
func (t *RefundTool) Process(ctx context.Context, orderID int64, amount, orderTotal float64) (string, error) {
	if amount <= 0 {
		return "", ErrRefundNotAllowed
	}
	if amount > orderTotal {
		return "", ErrRefundNotAllowed
	}
	return t.payment.Refund(ctx, orderID, amount)
}

// OrderTrackingTool tracks order status for the support bot.
type OrderTrackingTool struct {
	repo OrderLookupRepository
}

// NewOrderTrackingTool creates a tracking tool.
func NewOrderTrackingTool(repo OrderLookupRepository) *OrderTrackingTool {
	return &OrderTrackingTool{repo: repo}
}

// Track returns the current status of an order.
func (t *OrderTrackingTool) Track(ctx context.Context, orderID int64) (string, error) {
	o, err := t.repo.FindOrderByID(ctx, orderID)
	if err != nil {
		return "", ErrOrderNotFound
	}
	return fmt.Sprintf("order %d is %s", o.ID, o.Status), nil
}
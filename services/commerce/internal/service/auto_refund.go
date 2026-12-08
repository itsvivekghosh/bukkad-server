package service

import (
	"context"
	"errors"
	"sync"
	"time"
)

// AutoRefundService processes automatic refunds for failed/cancelled orders.
type AutoRefundService struct {
	mu      sync.Mutex
	refunds map[int64]*AutoRefund
	policies map[string]RefundPolicy
}

// RefundPolicy defines auto-refund rules.
type RefundPolicy struct {
	OrderStatus   string
	RefundPercent float64
	MaxRefund     float64
}

// AutoRefund represents an auto-refund record.
type AutoRefund struct {
	ID        int64
	OrderID   int64
	Amount    float64
	Reason    string
	Status    string
	CreatedAt time.Time
}

// NewAutoRefundService creates an auto-refund service.
func NewAutoRefundService() *AutoRefundService {
	return &AutoRefundService{refunds: make(map[int64]*AutoRefund), policies: make(map[string]RefundPolicy)}
}

// AddPolicy registers a refund policy.
func (s *AutoRefundService) AddPolicy(name string, p RefundPolicy) error {
	if p.RefundPercent < 0 || p.RefundPercent > 1 {
		return errors.New("refund percent must be 0..1")
	}
	s.mu.Lock()
	s.policies[name] = p
	s.mu.Unlock()
	return nil
}

// Process creates an auto-refund for an order.
func (s *AutoRefundService) Process(ctx context.Context, orderID int64, orderTotal float64, policyName string) (*AutoRefund, error) {
	p, ok := s.policies[policyName]
	if !ok {
		return nil, errors.New("policy not found")
	}
	amount := orderTotal * p.RefundPercent
	if p.MaxRefund > 0 && amount > p.MaxRefund {
		amount = p.MaxRefund
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	r := &AutoRefund{ID: orderID, OrderID: orderID, Amount: amount, Reason: "auto", Status: "PROCESSED", CreatedAt: time.Now()}
	s.refunds[orderID] = r
	return r, nil
}

// GetByOrderID returns the auto-refund for an order.
func (s *AutoRefundService) GetByOrderID(ctx context.Context, orderID int64) (*AutoRefund, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.refunds[orderID]
	if !ok {
		return nil, errors.New("refund not found")
	}
	return r, nil
}
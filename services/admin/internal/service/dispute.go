package service

import (
	"context"
	"errors"
	"sync"
	"time"
)

// DisputeService manages payment disputes.
type DisputeService struct {
	mu       sync.RWMutex
	disputes map[int64]*Dispute
	nextID   int64
}

// Dispute represents a payment dispute.
type Dispute struct {
	ID        int64
	OrderID   int64
	Amount    float64
	Reason    string
	Status    string
	OpenedAt  time.Time
	ResolvedAt *time.Time
}

// NewDisputeService creates a dispute service.
func NewDisputeService() *DisputeService {
	return &DisputeService{disputes: make(map[int64]*Dispute)}
}

// File files a new dispute.
func (s *DisputeService) File(ctx context.Context, orderID int64, amount float64, reason string) (*Dispute, error) {
	if orderID <= 0 {
		return nil, errors.New("order id required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextID++
	d := &Dispute{ID: s.nextID, OrderID: orderID, Amount: amount, Reason: reason, Status: "OPEN", OpenedAt: time.Now()}
	s.disputes[d.ID] = d
	return d, nil
}

// Resolve resolves a dispute.
func (s *DisputeService) Resolve(ctx context.Context, id int64, outcome string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	d, ok := s.disputes[id]
	if !ok {
		return errors.New("dispute not found")
	}
	if d.Status != "OPEN" {
		return errors.New("dispute already resolved")
	}
	d.Status = outcome
	now := time.Now()
	d.ResolvedAt = &now
	return nil
}

// GetByID returns a dispute.
func (s *DisputeService) GetByID(ctx context.Context, id int64) (*Dispute, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	d, ok := s.disputes[id]
	if !ok {
		return nil, errors.New("dispute not found")
	}
	return d, nil
}

// ListByStatus lists disputes by status.
func (s *DisputeService) ListByStatus(ctx context.Context, status string) []*Dispute {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []*Dispute
	for _, d := range s.disputes {
		if status == "" || d.Status == status {
			out = append(out, d)
		}
	}
	return out
}
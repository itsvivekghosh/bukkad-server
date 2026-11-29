package service

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

// OrderInvoiceService generates invoices for orders.
type OrderInvoiceService struct {
	mu       sync.RWMutex
	invoices map[int64]*Invoice
	counter  int64
}

// Invoice represents an order invoice.
type Invoice struct {
	ID        int64
	OrderID   int64
	Number    string
	Amount    float64
	Tax       float64
	Total     float64
	Items     []InvoiceItem
	Status    string
	IssuedAt  time.Time
	PaidAt    *time.Time
}

// InvoiceItem represents a line item in an invoice.
type InvoiceItem struct {
	ID          int64
	Name        string
	Quantity    int
	UnitPrice   float64
	Total       float64
	TaxRate     float64
	TaxAmount   float64
}

// NewOrderInvoiceService creates a new OrderInvoiceService.
func NewOrderInvoiceService() *OrderInvoiceService {
	return &OrderInvoiceService{invoices: make(map[int64]*Invoice)}
}

// Generate creates an invoice for an order.
func (s *OrderInvoiceService) Generate(ctx context.Context, orderID int64, items []InvoiceItem, taxRate float64) (*Invoice, error) {
	if len(items) == 0 {
		return nil, errors.New("no items to invoice")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.counter++
	inv := &Invoice{
		ID:       s.counter,
		OrderID:  orderID,
		Number:   fmt.Sprintf("INV-%d-%d", time.Now().Year(), s.counter),
		Items:    items,
		Status:   "ISSUED",
		IssuedAt: time.Now(),
	}
	subtotal := 0.0
	for i := range items {
		items[i].Total = items[i].UnitPrice * float64(items[i].Quantity)
		items[i].TaxAmount = items[i].Total * taxRate
		subtotal += items[i].Total + items[i].TaxAmount
	}
	inv.Amount = subtotal
	inv.Tax = subtotal * taxRate
	inv.Total = subtotal + inv.Tax
	s.invoices[inv.ID] = inv
	return inv, nil
}

// GetByID returns an invoice by ID.
func (s *OrderInvoiceService) GetByID(ctx context.Context, id int64) (*Invoice, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	inv, ok := s.invoices[id]
	if !ok {
		return nil, errors.New("invoice not found")
	}
	return inv, nil
}

// GetByOrderID returns an invoice by order ID.
func (s *OrderInvoiceService) GetByOrderID(ctx context.Context, orderID int64) (*Invoice, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, inv := range s.invoices {
		if inv.OrderID == orderID {
			return inv, nil
		}
	}
	return nil, errors.New("invoice not found for order")
}

// MarkPaid marks an invoice as paid.
func (s *OrderInvoiceService) MarkPaid(ctx context.Context, id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	inv, ok := s.invoices[id]
	if !ok {
		return errors.New("invoice not found")
	}
	now := time.Now()
	inv.PaidAt = &now
	inv.Status = "PAID"
	return nil
}
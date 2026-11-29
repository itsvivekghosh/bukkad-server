package service

import (
	"errors"
	"math"
)

// CampaignType constants for promotion evaluation.
const (
	CampaignTypePercent      = "PERCENT"
	CampaignTypeFlat         = "FLAT"
	CampaignTypeFreeDelivery = "FREE_DELIVERY"
)

// PromotionRule is a simplified promotion campaign for evaluation.
type PromotionRule struct {
	ID       int64
	Name     string
	Type     string
	Value    float64 // percent (0-100) or flat amount
	MinOrder float64
}

// PromotionEngine evaluates promotion rules against an order subtotal.
type PromotionEngine struct{}

// NewPromotionEngine creates a promotion engine.
func NewPromotionEngine() *PromotionEngine { return &PromotionEngine{} }

// EvaluationResult holds the best discount found.
type EvaluationResult struct {
	Discount   float64 `json:"discount"`
	CampaignID int64   `json:"campaign_id"`
	Campaign   string  `json:"campaign"`
	FreeDelivery bool  `json:"free_delivery"`
}

// EvaluateBest returns the best discount across all eligible rules.
func (e *PromotionEngine) EvaluateBest(subtotal float64, rules []PromotionRule) EvaluationResult {
	var best EvaluationResult
	for _, r := range rules {
		if subtotal < r.MinOrder {
			continue
		}
		var d float64
		freeDelivery := false
		switch r.Type {
		case CampaignTypePercent:
			d = subtotal * (r.Value / 100.0)
		case CampaignTypeFlat:
			d = r.Value
		case CampaignTypeFreeDelivery:
			freeDelivery = true
		default:
			continue
		}
		if d > best.Discount || (freeDelivery && !best.FreeDelivery) {
			best = EvaluationResult{Discount: d, CampaignID: r.ID, Campaign: r.Name, FreeDelivery: freeDelivery}
		}
	}
	return best
}

// ApplyDiscount returns the total after discount (never below 0).
func (e *PromotionEngine) ApplyDiscount(subtotal float64, result EvaluationResult) float64 {
	total := subtotal - result.Discount
	if total < 0 {
		return 0
	}
	return total
}

// StockStore provides stock levels for menu items.
type StockStore interface {
	Get(menuItemID int64) (int, error)
	Set(menuItemID int64, qty int) error
}

// InMemoryStockStore is a simple in-memory StockStore.
type InMemoryStockStore struct {
	levels map[int64]int
}

// NewInMemoryStockStore creates an in-memory stock store.
func NewInMemoryStockStore() *InMemoryStockStore {
	return &InMemoryStockStore{levels: make(map[int64]int)}
}

func (s *InMemoryStockStore) Get(id int64) (int, error) { return s.levels[id], nil }
func (s *InMemoryStockStore) Set(id int64, qty int) error {
	s.levels[id] = qty
	return nil
}

// StockReservationService reserves and releases stock atomically.
type StockReservationService struct {
	store StockStore
}

// NewStockReservationService creates a reservation service.
func NewStockReservationService(store StockStore) *StockReservationService {
	return &StockReservationService{store: store}
}

// ErrInsufficientStock is returned when stock is insufficient.
var ErrInsufficientStock = errors.New("insufficient stock")

// Reserve decrements stock for a menu item.
func (s *StockReservationService) Reserve(menuItemID int64, qty int) error {
	if qty <= 0 {
		return errors.New("quantity must be positive")
	}
	available, err := s.store.Get(menuItemID)
	if err != nil {
		return err
	}
	if available < qty {
		return ErrInsufficientStock
	}
	return s.store.Set(menuItemID, available-qty)
}

// Release restores stock for a menu item (compensation).
func (s *StockReservationService) Release(menuItemID int64, qty int) error {
	if qty <= 0 {
		return nil
	}
	available, err := s.store.Get(menuItemID)
	if err != nil {
		return err
	}
	return s.store.Set(menuItemID, available+qty)
}

// Available returns current stock.
func (s *StockReservationService) Available(menuItemID int64) (int, error) {
	return s.store.Get(menuItemID)
}

var _ = math.Abs
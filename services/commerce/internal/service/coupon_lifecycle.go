package service

import (
	"context"
	"errors"
	"strings"
	"time"
)

// CouponType constants.
const (
	CouponTypePercent = "PERCENT"
	CouponTypeFlat    = "FLAT"
)

// Coupon represents a discount coupon.
type Coupon struct {
	Code        string
	Type        string
	Value       float64
	MinOrder    float64
	MaxUses     int
	UsedCount   int
	ExpiresAt   time.Time
	IsActive    bool
}

// CouponService validates and applies coupons.
type CouponService struct {
	mu      chan struct{}
	coupons map[string]*Coupon
}

// NewCouponService creates a coupon service.
func NewCouponService() *CouponService {
	return &CouponService{coupons: make(map[string]*Coupon)}
}

// AddCoupon registers a coupon.
func (s *CouponService) AddCoupon(c *Coupon) {
	s.coupons[strings.ToUpper(c.Code)] = c
}

// ErrCouponInvalid is returned for invalid coupons.
var ErrCouponInvalid = errors.New("coupon invalid")

// Validate checks a coupon code against an order subtotal.
func (s *CouponService) Validate(ctx context.Context, code string, subtotal float64) (*Coupon, error) {
	c, ok := s.coupons[strings.ToUpper(code)]
	if !ok || !c.IsActive {
		return nil, ErrCouponInvalid
	}
	if !c.ExpiresAt.IsZero() && time.Now().After(c.ExpiresAt) {
		return nil, ErrCouponInvalid
	}
	if c.MaxUses > 0 && c.UsedCount >= c.MaxUses {
		return nil, ErrCouponInvalid
	}
	if subtotal < c.MinOrder {
		return nil, ErrCouponInvalid
	}
	return c, nil
}

// Discount computes the discount amount for a coupon.
func (s *CouponService) Discount(c *Coupon, subtotal float64) float64 {
	switch c.Type {
	case CouponTypePercent:
		return subtotal * (c.Value / 100.0)
	case CouponTypeFlat:
		return c.Value
	}
	return 0
}

// Redeem marks a coupon used.
func (s *CouponService) Redeem(ctx context.Context, code string) {
	if c, ok := s.coupons[strings.ToUpper(code)]; ok {
		c.UsedCount++
	}
}

// OrderLifecycleService manages order status transitions.
type OrderLifecycleService struct{}

// NewOrderLifecycleService creates a lifecycle service.
func NewOrderLifecycleService() *OrderLifecycleService { return &OrderLifecycleService{} }

// allowed transitions.
var transitions = map[string][]string{
	"CREATED":    {"CONFIRMED", "CANCELLED"},
	"CONFIRMED":  {"PREPARING", "CANCELLED"},
	"PREPARING":  {"READY", "CANCELLED"},
	"READY":      {"OUT_FOR_DELIVERY"},
	"OUT_FOR_DELIVERY": {"DELIVERED"},
	"DELIVERED":  {},
	"CANCELLED":  {},
}

// CanTransition reports whether from->to is allowed.
func (l *OrderLifecycleService) CanTransition(from, to string) bool {
	for _, s := range transitions[from] {
		if s == to {
			return true
		}
	}
	return false
}

// NextStatuses returns the allowed next statuses.
func (l *OrderLifecycleService) NextStatuses(from string) []string {
	return transitions[from]
}
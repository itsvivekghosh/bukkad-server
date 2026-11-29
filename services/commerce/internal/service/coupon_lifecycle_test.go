package service

import (
	"context"
	"testing"
	"time"
)

func TestCouponService(t *testing.T) {
	s := NewCouponService()
	s.AddCoupon(&Coupon{Code: "SAVE10", Type: CouponTypePercent, Value: 10, MinOrder: 100, MaxUses: 2, IsActive: true})
	s.AddCoupon(&Coupon{Code: "FLAT50", Type: CouponTypeFlat, Value: 50, MinOrder: 200, IsActive: true})

	if _, err := s.Validate(context.Background(), "SAVE10", 50); err == nil {
		t.Fatal("expected invalid below min order")
	}
	c, err := s.Validate(context.Background(), "save10", 150)
	if err != nil {
		t.Fatalf("validate: %v", err)
	}
	if d := s.Discount(c, 150); d != 15 {
		t.Fatalf("expected 15 discount, got %v", d)
	}
	s.Redeem(context.Background(), "SAVE10")
	s.Redeem(context.Background(), "SAVE10")
	if _, err := s.Validate(context.Background(), "SAVE10", 150); err == nil {
		t.Fatal("expected invalid after max uses")
	}
}

func TestOrderLifecycle(t *testing.T) {
	l := NewOrderLifecycleService()
	if !l.CanTransition("CREATED", "CONFIRMED") {
		t.Fatal("CREATED->CONFIRMED should be allowed")
	}
	if l.CanTransition("CREATED", "DELIVERED") {
		t.Fatal("CREATED->DELIVERED should be rejected")
	}
	if !l.CanTransition("OUT_FOR_DELIVERY", "DELIVERED") {
		t.Fatal("OUT_FOR_DELIVERY->DELIVERED should be allowed")
	}
	if l.CanTransition("CANCELLED", "DELIVERED") {
		t.Fatal("CANCELLED->DELIVERED should be rejected")
	}
}

var _ = time.Now
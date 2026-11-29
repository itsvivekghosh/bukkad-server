package service

import (
	"context"
	"testing"
)

func TestTenantBillingWebhook(t *testing.T) {
	h := NewTenantBillingWebhookHandler()
	ev, err := h.Handle(context.Background(), 1, "invoice.paid", 99.99)
	if err != nil {
		t.Fatal(err)
	}
	if ev.TenantID != 1 || ev.Amount != 99.99 {
		t.Fatalf("unexpected event %+v", ev)
	}
	if h.Count() != 1 {
		t.Fatalf("expected 1, got %d", h.Count())
	}
	if _, err := h.Handle(context.Background(), 0, "x", 1); err == nil {
		t.Fatal("expected error for missing tenant")
	}
}

func TestDisputeService(t *testing.T) {
	s := NewDisputeService()
	d, err := s.File(context.Background(), 1, 50, "fraud")
	if err != nil {
		t.Fatal(err)
	}
	if d.Status != "OPEN" {
		t.Fatalf("expected OPEN, got %s", d.Status)
	}
	if err := s.Resolve(context.Background(), d.ID, "WON"); err != nil {
		t.Fatal(err)
	}
	if d.Status != "WON" {
		t.Fatalf("expected WON, got %s", d.Status)
	}
	if err := s.Resolve(context.Background(), d.ID, "LOST"); err == nil {
		t.Fatal("expected error resolving resolved dispute")
	}
}
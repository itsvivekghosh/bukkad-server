package service

import (
	"context"
	"testing"
)

func TestSupportBot(t *testing.T) {
	bot := NewSupportBotService(NewStaticKnowledgeSourceProvider(
		"refunds are processed within 5 business days",
		"delivery takes 30 minutes",
	))
	ans := bot.Answer(context.Background(), "how long for refunds")
	if ans == "" {
		t.Fatal("expected answer")
	}
	if ans != "refunds are processed within 5 business days" {
		t.Fatalf("unexpected answer %q", ans)
	}
	if a := bot.Answer(context.Background(), "xyz unknown"); a == "" {
		t.Fatal("expected fallback answer")
	}
}

func TestLoyaltyReconciliation(t *testing.T) {
	s := NewLoyaltyReconciliationService()
	if d, ok := s.Reconcile(100, 100); !ok || d != 0 {
		t.Fatalf("expected balanced, got delta=%d ok=%v", d, ok)
	}
	if d, ok := s.Reconcile(100, 90); ok || d != 10 {
		t.Fatalf("expected delta 10, got delta=%d ok=%v", d, ok)
	}
}
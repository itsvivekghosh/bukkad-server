package service

import (
	"testing"
	"time"
)

func TestDataRetention(t *testing.T) {
	s := NewDataRetentionService()
	old := time.Now().Add(-100 * 24 * time.Hour)
	recent := time.Now()
	policy := RetentionPolicy{Entity: "audit", MaxAgeDays: 90}
	if !s.IsExpired(old, policy) {
		t.Fatal("old record should be expired")
	}
	if s.IsExpired(recent, policy) {
		t.Fatal("recent record should not be expired")
	}
	records := map[string]time.Time{"audit": old, "user": recent}
	policies := map[string]RetentionPolicy{"audit": policy}
	eligible := s.EligibleForDeletion(records, policies)
	if len(eligible) != 1 || eligible[0] != "audit" {
		t.Fatalf("expected [audit], got %v", eligible)
	}
}
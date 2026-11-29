package service

import "testing"

func TestFeatureFlag(t *testing.T) {
	s := NewFeatureFlagService()
	s.Set("new_checkout", true)
	if !s.IsEnabled("new_checkout", 50) {
		t.Fatal("expected enabled (full rollout)")
	}
	s.Set("dark_launch", true)
	s.SetRollout("dark_launch", 30)
	if !s.IsEnabled("dark_launch", 10) {
		t.Fatal("bucket 10 < 30 should be enabled")
	}
	if s.IsEnabled("dark_launch", 50) {
		t.Fatal("bucket 50 >= 30 should be disabled")
	}
	s.Set("off_flag", false)
	if s.IsEnabled("off_flag", 0) {
		t.Fatal("disabled flag should be false")
	}
	if len(s.List()) != 3 {
		t.Fatalf("expected 3 flags, got %d", len(s.List()))
	}
}
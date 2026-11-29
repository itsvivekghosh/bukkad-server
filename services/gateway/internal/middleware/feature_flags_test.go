package middleware

import (
	"testing"
	"time"
)

func TestFeatureFlagsRollout(t *testing.T) {
	f := NewEdgeFeatureFlags(time.Minute)
	if !f.IsRouteEnabled("new_ui", 1) {
		t.Fatal("default should be enabled")
	}
	f.SetFlag("new_ui", false)
	if f.IsRouteEnabled("new_ui", 1) {
		t.Fatal("flag should be disabled")
	}
	f.SetFlag("new_ui", true)

	// rollout without override
	f.SetRollout("dark_launch", 30)
	if !f.IsRouteEnabled("dark_launch", 10) {
		t.Fatal("bucket 10 < 30 should be enabled")
	}
	if f.IsRouteEnabled("dark_launch", 50) {
		t.Fatal("bucket 50 >= 30 should be disabled")
	}
}
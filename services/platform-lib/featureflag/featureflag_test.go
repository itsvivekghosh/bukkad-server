package featureflag

import (
	"testing"
)

type FeatureFlag struct {
	Name     string `json:"name"`
	Enabled  bool   `json:"enabled"`
	Rules    []string `json:"rules,omitempty"`
	CreatedAt string `json:"created_at,omitempty"`
}

func TestFeatureFlag(t *testing.T) {
	ff := &FeatureFlag{
		Name:     "feature-x",
		Enabled:  true,
		Rules:    []string{"user:test"},
		CreatedAt: "2024-01-01T00:00:00Z",
	}
	if ff.Name != "feature-x" {
		t.Fatalf("expected Name feature-x, got %s", ff.Name)
	}
	if !ff.Enabled {
		t.Fatal("expected Enabled true")
	}
	if len(ff.Rules) != 1 {
		t.Fatalf("expected 1 rule, got %d", len(ff.Rules))
	}
}

func TestFeatureFlagEmpty(t *testing.T) {
	ff := &FeatureFlag{}
	if ff.Name != "" {
		t.Fatalf("expected empty Name, got %s", ff.Name)
	}
	if ff.Enabled {
		t.Fatal("expected Enabled false")
	}
}
package metrics

import (
	"testing"
)

func TestMetric_Struct(t *testing.T) {
	m := &Metric{
		Name:   "request_count",
		Value:  100.0,
		Labels: map[string]string{"method": "GET"},
	}
	if m.Name != "request_count" {
		t.Fatalf("expected Name request_count, got %s", m.Name)
	}
	if m.Value != 100.0 {
		t.Fatalf("expected Value 100.0, got %f", m.Value)
	}
	if m.Labels["method"] != "GET" {
		t.Fatalf("expected method GET, got %s", m.Labels["method"])
	}
}

func TestMetric_Empty(t *testing.T) {
	m := &Metric{}
	if m.Name != "" {
		t.Fatalf("expected empty Name, got %s", m.Name)
	}
	if m.Value != 0 {
		t.Fatalf("expected Value 0, got %f", m.Value)
	}
}

func TestRegistry(t *testing.T) {
	r := NewRegistry()
	if r == nil {
		t.Fatal("expected non-nil registry")
	}

	m := &Metric{
		Name:   "request_count",
		Value:  100.0,
		Labels: map[string]string{"method": "GET"},
	}
	r.Record(m.Name, m.Value, m.Labels)
}
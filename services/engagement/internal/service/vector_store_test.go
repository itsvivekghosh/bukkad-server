package service

import "testing"

func TestInMemoryVectorStore(t *testing.T) {
	s := NewInMemoryVectorStore()
	s.Add(VectorRecord{ID: "a", Vector: []float64{1, 0, 0}})
	s.Add(VectorRecord{ID: "b", Vector: []float64{0, 1, 0}})
	s.Add(VectorRecord{ID: "c", Vector: []float64{0.9, 0.1, 0}})
	res := s.Search([]float64{1, 0, 0}, 2)
	if len(res) != 2 {
		t.Fatalf("expected 2, got %d", len(res))
	}
	if res[0].ID != "a" {
		t.Fatalf("expected nearest a, got %s", res[0].ID)
	}
	if s.Count() != 3 {
		t.Fatalf("expected 3, got %d", s.Count())
	}
}

func TestCosine(t *testing.T) {
	if c := cosine([]float64{1, 0}, []float64{1, 0}); c < 0.99 {
		t.Fatalf("expected ~1, got %v", c)
	}
	if c := cosine([]float64{1, 0}, []float64{0, 1}); c != 0 {
		t.Fatalf("expected 0, got %v", c)
	}
	if c := cosine([]float64{}, []float64{1}); c != 0 {
		t.Fatalf("expected 0 for empty, got %v", c)
	}
}
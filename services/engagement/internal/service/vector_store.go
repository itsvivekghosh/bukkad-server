package service

import (
	"math"
	"sync"
)

// VectorRecord is an embedding with metadata.
type VectorRecord struct {
	ID       string
	Vector   []float64
	Metadata map[string]string
}

// InMemoryVectorStore is a simple cosine-similarity vector store.
type InMemoryVectorStore struct {
	mu      sync.RWMutex
	records []VectorRecord
}

// NewInMemoryVectorStore creates a vector store.
func NewInMemoryVectorStore() *InMemoryVectorStore { return &InMemoryVectorStore{} }

// Add inserts a record.
func (s *InMemoryVectorStore) Add(r VectorRecord) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.records = append(s.records, r)
}

// Search returns the top-k records by cosine similarity to the query vector.
func (s *InMemoryVectorStore) Search(query []float64, k int) []VectorRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	type scored struct {
		r     VectorRecord
		score float64
	}
	var list []scored
	for _, r := range s.records {
		list = append(list, scored{r: r, score: cosine(query, r.Vector)})
	}
	// simple insertion sort desc
	for i := 1; i < len(list); i++ {
		for j := i; j > 0 && list[j].score > list[j-1].score; j-- {
			list[j], list[j-1] = list[j-1], list[j]
		}
	}
	out := make([]VectorRecord, 0, k)
	for i := 0; i < len(list) && i < k; i++ {
		out = append(out, list[i].r)
	}
	return out
}

// Count returns the number of records.
func (s *InMemoryVectorStore) Count() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.records)
}

func cosine(a, b []float64) float64 {
	if len(a) != len(b) || len(a) == 0 {
		return 0
	}
	var dot, na, nb float64
	for i := range a {
		dot += a[i] * b[i]
		na += a[i] * a[i]
		nb += b[i] * b[i]
	}
	if na == 0 || nb == 0 {
		return 0
	}
	return dot / (math.Sqrt(na) * math.Sqrt(nb))
}
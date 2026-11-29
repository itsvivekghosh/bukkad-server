package service

import (
	"context"
	"math"
	"strings"
	"sync"
)

// EmbeddingProvider generates vector embeddings for text.
type EmbeddingProvider interface {
	Embed(ctx context.Context, text string) ([]float64, error)
}

// SimpleEmbeddingProvider produces a deterministic bag-of-words embedding.
type SimpleEmbeddingProvider struct {
	dim int
}

// NewSimpleEmbeddingProvider creates a provider with the given dimension.
func NewSimpleEmbeddingProvider(dim int) *SimpleEmbeddingProvider {
	if dim <= 0 {
		dim = 16
	}
	return &SimpleEmbeddingProvider{dim: dim}
}

// Embed produces a normalized bag-of-words vector.
func (p *SimpleEmbeddingProvider) Embed(_ context.Context, text string) ([]float64, error) {
	vec := make([]float64, p.dim)
	for _, w := range strings.Fields(strings.ToLower(text)) {
		h := 0
		for _, c := range w {
			h = (h*31 + int(c)) & 0x7fffffff
		}
		vec[h%p.dim] += 1
	}
	// normalize
	var norm float64
	for _, v := range vec {
		norm += v * v
	}
	norm = math.Sqrt(norm)
	if norm > 0 {
		for i := range vec {
			vec[i] /= norm
		}
	}
	return vec, nil
}

// PgVectorStore is an in-memory vector store with cosine search.
type PgVectorStore struct {
	mu      sync.RWMutex
	records []VectorRecord
}

// NewPgVectorStore creates a vector store.
func NewPgVectorStore() *PgVectorStore { return &PgVectorStore{} }

// Add inserts a record.
func (s *PgVectorStore) Add(r VectorRecord) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.records = append(s.records, r)
}

// Search returns top-k by cosine similarity.
func (s *PgVectorStore) Search(query []float64, k int) []VectorRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	type scored struct {
		r VectorRecord
		s float64
	}
	var list []scored
	for _, r := range s.records {
		list = append(list, scored{r, cosine(query, r.Vector)})
	}
	for i := 1; i < len(list); i++ {
		for j := i; j > 0 && list[j].s > list[j-1].s; j-- {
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
func (s *PgVectorStore) Count() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.records)
}
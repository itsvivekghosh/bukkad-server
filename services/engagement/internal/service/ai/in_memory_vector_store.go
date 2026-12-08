package ai

import (
	"context"
	"math"
	"sync"
)

// InMemoryVectorStore implements VectorStore using in-memory storage
type InMemoryVectorStore struct {
	mu       sync.RWMutex
	documents map[string]VectorDocument
}

func NewInMemoryVectorStore() *InMemoryVectorStore {
	return &InMemoryVectorStore{
		documents: make(map[string]VectorDocument),
	}
}

func (s *InMemoryVectorStore) Add(ctx context.Context, docs []VectorDocument) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, doc := range docs {
		s.documents[doc.ID] = doc
	}
	return nil
}

func (s *InMemoryVectorStore) Search(ctx context.Context, queryEmbedding []float32, topK int, filter map[string]interface{}) ([]VectorDocument, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	type scoredDoc struct {
		doc   VectorDocument
		score float32
	}

	var results []scoredDoc
	for _, doc := range s.documents {
		// Apply filter
		if filter != nil {
			match := true
			for k, v := range filter {
				if doc.Metadata[k] != v {
					match = false
					break
				}
			}
			if !match {
				continue
			}
		}

		if len(doc.Embedding) == 0 || len(queryEmbedding) == 0 {
			continue
		}

		score := cosineSimilarity(doc.Embedding, queryEmbedding)
		results = append(results, scoredDoc{doc: doc, score: score})
	}

	// Sort by score descending
	for i := 0; i < len(results)-1; i++ {
		for j := i + 1; j < len(results); j++ {
			if results[j].score > results[i].score {
				results[i], results[j] = results[j], results[i]
			}
		}
	}

	if topK > 0 && len(results) > topK {
		results = results[:topK]
	}

	output := make([]VectorDocument, len(results))
	for i, r := range results {
		output[i] = r.doc
	}
	return output, nil
}

func (s *InMemoryVectorStore) Delete(ctx context.Context, ids []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, id := range ids {
		delete(s.documents, id)
	}
	return nil
}

func (s *InMemoryVectorStore) Get(ctx context.Context, id string) (*VectorDocument, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	doc, ok := s.documents[id]
	if !ok {
		return nil, nil
	}
	return &doc, nil
}

func (s *InMemoryVectorStore) Close() error {
	return nil
}

func cosineSimilarity(a, b []float32) float32 {
	if len(a) != len(b) {
		return 0
	}
	var dot, normA, normB float32
	for i := range a {
		dot += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}
	if normA == 0 || normB == 0 {
		return 0
	}
	return dot / (float32(math.Sqrt(float64(normA))) * float32(math.Sqrt(float64(normB))))
}
package ai

import (
	"context"
)

// VectorDocument represents a document in the vector store
type VectorDocument struct {
	ID       string                 `json:"id"`
	Content  string                 `json:"content"`
	Metadata map[string]interface{} `json:"metadata"`
	Embedding []float32             `json:"embedding,omitempty"`
}

// VectorStore defines the interface for vector storage and search
type VectorStore interface {
	Add(ctx context.Context, docs []VectorDocument) error
	Search(ctx context.Context, queryEmbedding []float32, topK int, filter map[string]interface{}) ([]VectorDocument, error)
	Delete(ctx context.Context, ids []string) error
	Get(ctx context.Context, id string) (*VectorDocument, error)
	Close() error
}

// SearchResult represents a search result with score
type SearchResult struct {
	Document VectorDocument `json:"document"`
	Score    float32        `json:"score"`
}
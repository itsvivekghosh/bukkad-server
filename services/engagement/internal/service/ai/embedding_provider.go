package ai

import (
	"context"
)

// EmbeddingProvider defines the interface for generating embeddings
type EmbeddingProvider interface {
	Embed(ctx context.Context, texts []string) ([][]float32, error)
	EmbedSingle(ctx context.Context, text string) ([]float32, error)
	Dimension() int
}

// SimpleEmbeddingProvider generates simple embeddings (for testing/dev)
// In production, this would call an external API like OpenAI, Cohere, etc.
type SimpleEmbeddingProvider struct {
	dimension int
}

func NewSimpleEmbeddingProvider(dimension int) *SimpleEmbeddingProvider {
	if dimension <= 0 {
		dimension = 384 // Default dimension
	}
	return &SimpleEmbeddingProvider{dimension: dimension}
}

func (p *SimpleEmbeddingProvider) Embed(ctx context.Context, texts []string) ([][]float32, error) {
	results := make([][]float32, len(texts))
	for i, text := range texts {
		results[i] = p.embedText(text)
	}
	return results, nil
}

func (p *SimpleEmbeddingProvider) EmbedSingle(ctx context.Context, text string) ([]float32, error) {
	return p.embedText(text), nil
}

func (p *SimpleEmbeddingProvider) Dimension() int {
	return p.dimension
}

func (p *SimpleEmbeddingProvider) embedText(text string) []float32 {
	// Simple deterministic embedding based on character frequencies
	// This is NOT a real embedding - replace with actual embedding model in production
	embedding := make([]float32, p.dimension)
	
	// Hash the text into the embedding space
	for i, r := range text {
		idx := i % p.dimension
		embedding[idx] += float32(r) / 1000.0
	}
	
	// Add some position-based features
	for i := 0; i < len(text) && i < p.dimension; i++ {
		embedding[i] += float32(text[i]) / 255.0
	}
	
	// Normalize
	var norm float32
	for _, v := range embedding {
		norm += v * v
	}
	if norm > 0 {
		norm = float32(1.0 / (norm + 1e-8))
		for i := range embedding {
			embedding[i] *= norm
		}
	}
	
	return embedding
}
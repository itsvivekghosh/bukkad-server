package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// HTTPEmbeddingProvider generates embeddings via an OpenAI-compatible API.
type HTTPEmbeddingProvider struct {
	endpoint string
	apiKey   string
	model    string
	client   *http.Client
}

// NewHTTPEmbeddingProvider creates an HTTPEmbeddingProvider.
func NewHTTPEmbeddingProvider(endpoint, apiKey, model string) *HTTPEmbeddingProvider {
	if model == "" {
		model = "text-embedding-3-small"
	}
	return &HTTPEmbeddingProvider{
		endpoint: endpoint,
		apiKey:   apiKey,
		model:    model,
		client:   &http.Client{Timeout: 15 * time.Second},
	}
}

// Embed calls the embedding API and returns the vector.
func (p *HTTPEmbeddingProvider) Embed(ctx context.Context, text string) ([]float64, error) {
	if p.endpoint == "" {
		// fallback to simple provider
		return NewSimpleEmbeddingProvider(64).Embed(ctx, text)
	}
	body := map[string]interface{}{
		"input": text,
		"model": p.model,
	}
	data, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.endpoint, bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if p.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+p.apiKey)
	}
	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("embedding request failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("embedding API returned status %d", resp.StatusCode)
	}
	var result struct {
		Data []struct {
			Embedding []float64 `json:"embedding"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	if len(result.Data) == 0 {
		return nil, fmt.Errorf("no embedding returned")
	}
	return result.Data[0].Embedding, nil
}

// Ensure HTTPEmbeddingProvider satisfies EmbeddingProvider.
var _ EmbeddingProvider = (*HTTPEmbeddingProvider)(nil)

var _ = io.Discard
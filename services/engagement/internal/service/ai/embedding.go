package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	platformhttp "github.com/bhukkad/platform/http"
	"io"
	"math/rand"
	"net/http"
	"sort"
	"time"
)

// MockEmbeddingProvider is a mock implementation for development/testing.
type MockEmbeddingProvider struct {
	dimension int
}

func NewMockEmbeddingProvider(dimension int) *MockEmbeddingProvider {
	return &MockEmbeddingProvider{dimension: dimension}
}

func (m *MockEmbeddingProvider) Embed(ctx context.Context, text string) ([]float32, error) {
	if text == "" {
		return nil, errors.New("empty text")
	}

	// Generate deterministic pseudo-random embedding based on text hash
	hash := 0
	for _, c := range text {
		hash = hash*31 + int(c)
	}

	r := rand.New(rand.NewSource(int64(hash)))
	embedding := make([]float32, m.dimension)
	for i := 0; i < m.dimension; i++ {
		embedding[i] = r.Float32()*2 - 1 // -1 to 1
	}

	// Normalize
	var norm float32
	for _, v := range embedding {
		norm += v * v
	}
	if norm > 0 {
		norm = 1.0 / float32(len(embedding)) // simplified normalization
		for i := range embedding {
			embedding[i] *= norm
		}
	}

	return embedding, nil
}

func (m *MockEmbeddingProvider) EmbedBatch(ctx context.Context, texts []string) ([][]float32, error) {
	results := make([][]float32, len(texts))
	for i, text := range texts {
		emb, err := m.Embed(ctx, text)
		if err != nil {
			return nil, err
		}
		results[i] = emb
	}
	return results, nil
}

func (m *MockEmbeddingProvider) Dimension() int {
	return m.dimension
}

// OpenAIEmbeddingProvider calls the OpenAI embeddings API.
type OpenAIEmbeddingProvider struct {
	apiKey string
	model  string
	apiURL string
	client *http.Client
}

func NewOpenAIEmbeddingProvider(apiKey, model string) *OpenAIEmbeddingProvider {
	if model == "" {
		model = "text-embedding-3-small"
	}
	return &OpenAIEmbeddingProvider{
		apiKey: apiKey,
		model:  model,
		apiURL: "https://api.openai.com/v1/embeddings",
		client: &http.Client{Timeout: 30 * time.Second, Transport: platformhttp.GetSharedTransport()},
	}
}

type openAIEmbeddingRequest struct {
	Input []string `json:"input"`
	Model string   `json:"model"`
}

type openAIEmbeddingResponse struct {
	Data []struct {
		Index     int       `json:"index"`
		Embedding []float32 `json:"embedding"`
	} `json:"data"`
}

func (o *OpenAIEmbeddingProvider) Embed(ctx context.Context, text string) ([]float32, error) {
	results, err := o.EmbedBatch(ctx, []string{text})
	if err != nil {
		return nil, err
	}
	if len(results) != 1 {
		return nil, errors.New("unexpected embedding response")
	}
	return results[0], nil
}

func (o *OpenAIEmbeddingProvider) EmbedBatch(ctx context.Context, texts []string) ([][]float32, error) {
	if o.apiKey == "" {
		return nil, errors.New("OpenAI API key is required")
	}
	for _, text := range texts {
		if text == "" {
			return nil, errors.New("empty text")
		}
	}
	payload, err := json.Marshal(openAIEmbeddingRequest{Input: texts, Model: o.model})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, o.apiURL, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+o.apiKey)
	req.Header.Set("Content-Type", "application/json")
	client := o.client
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second, Transport: platformhttp.GetSharedTransport()}
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("OpenAI embeddings request: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("OpenAI embeddings status %d: %s", resp.StatusCode, string(body))
	}
	var decoded openAIEmbeddingResponse
	if err := json.Unmarshal(body, &decoded); err != nil {
		return nil, fmt.Errorf("decode OpenAI embeddings: %w", err)
	}
	sort.Slice(decoded.Data, func(i, j int) bool { return decoded.Data[i].Index < decoded.Data[j].Index })
	results := make([][]float32, 0, len(decoded.Data))
	for _, item := range decoded.Data {
		results = append(results, item.Embedding)
	}
	if len(results) != len(texts) {
		return nil, fmt.Errorf("expected %d embeddings, got %d", len(texts), len(results))
	}
	return results, nil
}

func (o *OpenAIEmbeddingProvider) Dimension() int {
	switch o.model {
	case "text-embedding-3-large":
		return 3072
	default:
		return 1536
	}
}

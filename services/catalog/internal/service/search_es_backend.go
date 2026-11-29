package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// SearchBackend is the interface for a search index backend.
type SearchBackend interface {
	Index(ctx context.Context, doc SearchDocument) error
	Delete(ctx context.Context, id string) error
	Search(ctx context.Context, query string, limit int) ([]SearchDocument, error)
}

// ESBasicAuth holds Elasticsearch basic auth credentials.
type ESBasicAuth struct {
	Username string
	Password string
}

// ElasticsearchBackend implements SearchBackend against Elasticsearch.
type ElasticsearchBackend struct {
	url    string
	auth   *ESBasicAuth
	client *http.Client
	index  string
}

// NewElasticsearchBackend creates an ElasticsearchBackend.
func NewElasticsearchBackend(url, index string, auth *ESBasicAuth) *ElasticsearchBackend {
	if index == "" {
		index = "restaurants"
	}
	return &ElasticsearchBackend{
		url:    strings.TrimRight(url, "/"),
		auth:   auth,
		index:  index,
		client: &http.Client{Timeout: 10 * time.Second},
	}
}

// Index indexes a document.
func (b *ElasticsearchBackend) Index(ctx context.Context, doc SearchDocument) error {
	data, _ := json.Marshal(doc)
	url := fmt.Sprintf("%s/%s/_doc/%s", b.url, b.index, doc.ID)
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, url, strings.NewReader(string(data)))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if b.auth != nil {
		req.SetBasicAuth(b.auth.Username, b.auth.Password)
	}
	resp, err := b.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	if resp.StatusCode >= 300 {
		return fmt.Errorf("es index returned status %d", resp.StatusCode)
	}
	return nil
}

// Delete removes a document.
func (b *ElasticsearchBackend) Delete(ctx context.Context, id string) error {
	url := fmt.Sprintf("%s/%s/_doc/%s", b.url, b.index, id)
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, url, nil)
	if err != nil {
		return err
	}
	if b.auth != nil {
		req.SetBasicAuth(b.auth.Username, b.auth.Password)
	}
	resp, err := b.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	return nil
}

// Search searches the index.
func (b *ElasticsearchBackend) Search(ctx context.Context, query string, limit int) ([]SearchDocument, error) {
	body := map[string]interface{}{
		"size": limit,
		"query": map[string]interface{}{
			"multi_match": map[string]interface{}{
				"query":  query,
				"fields": []string{"name", "cuisine", "city"},
			},
		},
	}
	data, _ := json.Marshal(body)
	url := fmt.Sprintf("%s/%s/_search", b.url, b.index)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, strings.NewReader(string(data)))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if b.auth != nil {
		req.SetBasicAuth(b.auth.Username, b.auth.Password)
	}
	resp, err := b.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("es search returned status %d", resp.StatusCode)
	}
	var result struct {
		Hits struct {
			Hits []struct {
				Source SearchDocument `json:"_source"`
			} `json:"hits"`
		} `json:"hits"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	out := make([]SearchDocument, len(result.Hits.Hits))
	for i, h := range result.Hits.Hits {
		out[i] = h.Source
	}
	return out, nil
}
package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHTTPEmbeddingProvider_Embed(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"embedding":[0.1,0.2,0.3]}]}`))
	}))
	defer srv.Close()

	p := NewHTTPEmbeddingProvider(srv.URL, "key", "text-embedding-3-small")
	vec, err := p.Embed(context.Background(), "hello")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(vec) != 3 || vec[0] != 0.1 {
		t.Fatalf("unexpected vector: %v", vec)
	}
}

func TestHTTPEmbeddingProvider_Fallback(t *testing.T) {
	// no endpoint -> fallback to simple provider
	p := NewHTTPEmbeddingProvider("", "", "")
	vec, err := p.Embed(context.Background(), "hello world")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(vec) != 64 {
		t.Fatalf("expected 64 dims, got %d", len(vec))
	}
}

func TestHTTPEmbeddingProvider_ErrorStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	p := NewHTTPEmbeddingProvider(srv.URL, "", "")
	if _, err := p.Embed(context.Background(), "x"); err == nil {
		t.Fatal("expected error for 500")
	}
}
package service

import (
	"context"
	"strings"
	"testing"
)

func TestKnowledgeChunk(t *testing.T) {
	s := NewKnowledgeIngestionService(NewInMemoryVectorStore())
	chunks := s.Chunk("abcdefghij", 4)
	if len(chunks) != 3 {
		t.Fatalf("expected 3 chunks, got %d", len(chunks))
	}
	if chunks[0] != "abcd" {
		t.Fatalf("unexpected chunk %q", chunks[0])
	}
}

func TestKnowledgeIngest(t *testing.T) {
	store := NewInMemoryVectorStore()
	s := NewKnowledgeIngestionService(store)
	n, err := s.Ingest(context.Background(), "doc1", "the quick brown fox jumps over the lazy dog")
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("expected 1 chunk, got %d", n)
	}
	if store.Count() != 1 {
		t.Fatalf("expected 1 stored, got %d", store.Count())
	}
	res := store.Search(simpleEmbed("quick fox"), 1)
	if len(res) != 1 || !strings.Contains(res[0].Metadata["source"], "doc1") {
		t.Fatalf("unexpected search result %+v", res)
	}
}
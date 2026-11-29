package service

import (
	"context"
	"strings"
)

// KnowledgeChunk is a document chunk with an embedding.
type KnowledgeChunk struct {
	ID       string
	Text     string
	Vector   []float64
	Source   string
}

// KnowledgeIngestionService splits documents into chunks and stores them.
type KnowledgeIngestionService struct {
	store *InMemoryVectorStore
}

// NewKnowledgeIngestionService creates an ingestion service backed by a vector store.
func NewKnowledgeIngestionService(store *InMemoryVectorStore) *KnowledgeIngestionService {
	return &KnowledgeIngestionService{store: store}
}

// Chunk splits text into chunks of approximately size characters.
func (s *KnowledgeIngestionService) Chunk(text string, size int) []string {
	if size <= 0 {
		size = 500
	}
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	var chunks []string
	runes := []rune(text)
	for len(runes) > 0 {
		end := size
		if end > len(runes) {
			end = len(runes)
		}
		chunks = append(chunks, string(runes[:end]))
		runes = runes[end:]
	}
	return chunks
}

// Ingest chunks a document, embeds each chunk (simple bag-of-words hash), and stores.
func (s *KnowledgeIngestionService) Ingest(ctx context.Context, source, text string) (int, error) {
	chunks := s.Chunk(text, 500)
	for i, ch := range chunks {
		vec := simpleEmbed(ch)
		s.store.Add(VectorRecord{
			ID:       source + ":" + itoa(i),
			Vector:   vec,
			Metadata: map[string]string{"source": source},
		})
	}
	return len(chunks), nil
}

// simpleEmbed produces a deterministic 16-dim embedding from text (bag-of-words hash).
func simpleEmbed(text string) []float64 {
	vec := make([]float64, 16)
	for _, w := range strings.Fields(strings.ToLower(text)) {
		h := 0
		for _, c := range w {
			h = (h*31 + int(c)) & 0x7fffffff
		}
		vec[h%16] += 1
	}
	return vec
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	d := ""
	for n > 0 {
		d = string(rune('0'+n%10)) + d
		n /= 10
	}
	return d
}
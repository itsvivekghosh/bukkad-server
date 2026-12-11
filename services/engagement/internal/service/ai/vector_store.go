package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/jackc/pgx/v5/pgxpool"
)

// InMemoryVectorStore is an in-memory implementation for development/testing.
type InMemoryVectorStore struct {
	mu        sync.RWMutex
	vectors   map[string]VectorRecord
	dimension int
}

func NewInMemoryVectorStore(dimension int) *InMemoryVectorStore {
	return &InMemoryVectorStore{
		vectors:   make(map[string]VectorRecord),
		dimension: dimension,
	}
}

func (s *InMemoryVectorStore) Upsert(ctx context.Context, vectors []VectorRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, v := range vectors {
		if len(v.Vector) != s.dimension {
			return errors.New("vector dimension mismatch")
		}
		s.vectors[v.ID] = v
	}
	return nil
}

func (s *InMemoryVectorStore) Query(ctx context.Context, queryVector []float32, topK int, filter map[string]string) ([]ScoredVector, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if len(queryVector) != s.dimension {
		return nil, errors.New("query vector dimension mismatch")
	}

	results := make([]ScoredVector, 0, len(s.vectors))
	for _, record := range s.vectors {
		match := true
		for k, v := range filter {
			if fmt.Sprint(record.Metadata[k]) != v {
				match = false
				break
			}
		}
		if !match {
			continue
		}
		results = append(results, ScoredVector{VectorRecord: record, Score: cosineSimilarity(queryVector, record.Vector)})
	}

	sort.Slice(results, func(i, j int) bool { return results[i].Score > results[j].Score })
	if topK > 0 && len(results) > topK {
		results = results[:topK]
	}
	return results, nil
}

func (s *InMemoryVectorStore) Delete(ctx context.Context, ids []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, id := range ids {
		delete(s.vectors, id)
	}
	return nil
}

func cosineSimilarity(a, b []float32) float32 {
	if len(a) != len(b) {
		return 0
	}
	var dot, normA, normB float64
	for i := range a {
		dot += float64(a[i]) * float64(b[i])
		normA += float64(a[i]) * float64(a[i])
		normB += float64(b[i]) * float64(b[i])
	}
	if normA == 0 || normB == 0 {
		return 0
	}
	return float32(dot / (math.Sqrt(normA) * math.Sqrt(normB)))
}

// PGVectorStore persists vectors in Postgres via the pgvector extension.
type PGVectorStore struct {
	pool      *pgxpool.Pool
	connStr   string
	dimension int
	once      sync.Once
	initErr   error
}

func NewPGVectorStore(connString string, dimension int) *PGVectorStore {
	return &PGVectorStore{connStr: connString, dimension: dimension}
}

func NewPGVectorStoreWithPool(pool *pgxpool.Pool, dimension int) *PGVectorStore {
	return &PGVectorStore{pool: pool, dimension: dimension}
}

func (p *PGVectorStore) db(ctx context.Context) (*pgxpool.Pool, error) {
	p.once.Do(func() {
		if p.pool != nil {
			return
		}
		if p.connStr == "" {
			p.initErr = errors.New("pgvector connection pool/DSN is required")
			return
		}
		pool, err := pgxpool.New(ctx, p.connStr)
		if err != nil {
			p.initErr = err
			return
		}
		p.pool = pool
	})
	if p.initErr != nil {
		return nil, p.initErr
	}
	if p.pool == nil {
		return nil, errors.New("pgvector pool not available")
	}
	if p.dimension <= 0 {
		return nil, errors.New("vector dimension must be positive")
	}
	createSQL := fmt.Sprintf(`
		CREATE EXTENSION IF NOT EXISTS vector;
		CREATE TABLE IF NOT EXISTS ai_vector_documents (
			id TEXT PRIMARY KEY,
			embedding vector(%d) NOT NULL,
			metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);`, p.dimension)
	if _, err := p.pool.Exec(ctx, createSQL); err != nil {
		return nil, err
	}
	return p.pool, nil
}

func formatVector(vector []float32) string {
	parts := make([]string, len(vector))
	for i, v := range vector {
		parts[i] = strconv.FormatFloat(float64(v), 'f', -1, 32)
	}
	return "[" + strings.Join(parts, ",") + "]"
}

func (p *PGVectorStore) Upsert(ctx context.Context, vectors []VectorRecord) error {
	db, err := p.db(ctx)
	if err != nil {
		return err
	}
	for _, vector := range vectors {
		if len(vector.Vector) != p.dimension {
			return errors.New("vector dimension mismatch")
		}
		metadata, err := json.Marshal(vector.Metadata)
		if err != nil {
			return err
		}
		if _, err := db.Exec(ctx, `
			INSERT INTO ai_vector_documents (id, embedding, metadata, updated_at)
			VALUES ($1, $2::vector, $3::jsonb, NOW())
			ON CONFLICT (id) DO UPDATE SET embedding = EXCLUDED.embedding, metadata = EXCLUDED.metadata, updated_at = NOW()`,
			vector.ID, formatVector(vector.Vector), metadata); err != nil {
			return err
		}
	}
	return nil
}

func (p *PGVectorStore) Query(ctx context.Context, queryVector []float32, topK int, filter map[string]string) ([]ScoredVector, error) {
	db, err := p.db(ctx)
	if err != nil {
		return nil, err
	}
	if len(queryVector) != p.dimension {
		return nil, errors.New("query vector dimension mismatch")
	}
	if topK <= 0 {
		topK = 10
	}
	query := `
		SELECT id, metadata, 1 - (embedding <=> $1::vector) AS score
		FROM ai_vector_documents`
	args := []interface{}{formatVector(queryVector)}
	for key, value := range filter {
		args = append(args, key)
		keyArg := len(args)
		args = append(args, value)
		query += fmt.Sprintf(" AND metadata->>$%d = $%d", keyArg, len(args))
	}
	query += ` ORDER BY embedding <=> $1::vector LIMIT $` + strconv.Itoa(len(args)+1)
	args = append(args, topK)

	rows, err := db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	results := make([]ScoredVector, 0)
	for rows.Next() {
		var id string
		var metadataJSON []byte
		var score float64
		if err := rows.Scan(&id, &metadataJSON, &score); err != nil {
			return nil, err
		}
		metadata := map[string]interface{}{}
		if len(metadataJSON) > 0 {
			_ = json.Unmarshal(metadataJSON, &metadata)
		}
		results = append(results, ScoredVector{VectorRecord: VectorRecord{ID: id, Metadata: metadata}, Score: float32(score)})
	}
	return results, rows.Err()
}

func (p *PGVectorStore) Delete(ctx context.Context, ids []string) error {
	db, err := p.db(ctx)
	if err != nil {
		return err
	}
	for _, id := range ids {
		if _, err := db.Exec(ctx, `DELETE FROM ai_vector_documents WHERE id = $1`, id); err != nil {
			return err
		}
	}
	return nil
}

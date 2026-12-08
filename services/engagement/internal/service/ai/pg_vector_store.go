package ai

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pgvector/pgvector-go"
)

type PgVectorStore struct {
	db *pgxpool.Pool
}

func NewPgVectorStore(db *pgxpool.Pool) *PgVectorStore {
	return &PgVectorStore{db: db}
}

func (s *PgVectorStore) Add(ctx context.Context, docs []VectorDocument) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	for _, doc := range docs {
		metadataJSON, _ := json.Marshal(doc.Metadata)
		embedding := pgvector.NewVector(doc.Embedding)
		_, err = tx.Exec(ctx, `
			INSERT INTO knowledge_vectors (id, content, metadata, embedding)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (id) DO UPDATE SET content = $2, metadata = $3, embedding = $4`,
			doc.ID, doc.Content, metadataJSON, embedding)
		if err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (s *PgVectorStore) Search(ctx context.Context, queryEmbedding []float32, topK int, filter map[string]interface{}) ([]VectorDocument, error) {
	embedding := pgvector.NewVector(queryEmbedding)
	
	query := `
		SELECT id, content, metadata, embedding, 1 - (embedding <=> $1) as similarity
		FROM knowledge_vectors`
	
	args := []interface{}{embedding}
	argIndex := 2
	
	if filter != nil && len(filter) > 0 {
		query += " WHERE "
		conditions := []string{}
		for k, v := range filter {
			conditions = append(conditions, fmt.Sprintf("metadata->>'%s' = $%d", k, argIndex))
			args = append(args, v)
			argIndex++
		}
		for i, c := range conditions {
			if i > 0 {
				query += " AND "
			}
			query += c
		}
	}
	
	query += " ORDER BY embedding <=> $1 LIMIT $2"
	args = append(args, topK)
	
	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	var results []VectorDocument
	for rows.Next() {
		var doc VectorDocument
		var metadataJSON []byte
		var emb pgvector.Vector
		var similarity float32
		err := rows.Scan(&doc.ID, &doc.Content, &metadataJSON, &emb, &similarity)
		if err != nil {
			return nil, err
		}
		doc.Metadata = make(map[string]interface{})
		_ = json.Unmarshal(metadataJSON, &doc.Metadata)
		doc.Embedding = emb.Slice()
		results = append(results, doc)
	}
	return results, nil
}

func (s *PgVectorStore) Delete(ctx context.Context, ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	placeholders := make([]string, len(ids))
	args := make([]interface{}, len(ids))
	for i, id := range ids {
		placeholders[i] = fmt.Sprintf("$%d", i+1)
		args[i] = id
	}
	query := fmt.Sprintf("DELETE FROM knowledge_vectors WHERE id IN (%s)", joinPlaceholders(placeholders))
	_, err := s.db.Exec(ctx, query, args...)
	return err
}

func (s *PgVectorStore) Get(ctx context.Context, id string) (*VectorDocument, error) {
	var doc VectorDocument
	var metadataJSON []byte
	var embedding pgvector.Vector
	err := s.db.QueryRow(ctx, `
		SELECT id, content, metadata, embedding
		FROM knowledge_vectors WHERE id = $1`, id).Scan(&doc.ID, &doc.Content, &metadataJSON, &embedding)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	doc.Metadata = make(map[string]interface{})
	_ = json.Unmarshal(metadataJSON, &doc.Metadata)
	doc.Embedding = embedding.Slice()
	return &doc, nil
}

func (s *PgVectorStore) Close() error {
	return nil
}

func joinPlaceholders(placeholders []string) string {
	result := ""
	for i, p := range placeholders {
		if i > 0 {
			result += ","
		}
		result += p
	}
	return result
}
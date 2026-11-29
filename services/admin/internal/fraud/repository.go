package fraud

import (
	"context"
	"database/sql"
	"errors"
	"time"

	apperror "com.bhukkad/platform-lib/error"
)

// FraudScore represents a fraud scoring result.
type FraudScore struct {
	ID        int64     `json:"id"`
	EntityID  string    `json:"entity_id"`
	EntityType string   `json:"entity_type"`
	Score     float64   `json:"score"`
	Level     string    `json:"level"`
	CreatedAt time.Time `json:"created_at"`
}

// FraudRepository is the interface for fraud data access.
type FraudRepository interface {
	Create(ctx context.Context, score *FraudScore) error
	GetByID(ctx context.Context, id int64) (*FraudScore, error)
	GetByEntity(ctx context.Context, entityID, entityType string) (*FraudScore, error)
}

type fraudRepository struct {
	db *sql.DB
}

func NewFraudRepository(db *sql.DB) FraudRepository {
	return &fraudRepository{db: db}
}

func (r *fraudRepository) Create(ctx context.Context, score *FraudScore) error {
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO fraud_scores (entity_id, entity_type, score, level, created_at)
		VALUES ($1, $2, $3, $4, now())
		RETURNING id, created_at
	`, score.EntityID, score.EntityType, score.Score, score.Level).Scan(&score.ID, &score.CreatedAt)
	return err
}

func (r *fraudRepository) GetByID(ctx context.Context, id int64) (*FraudScore, error) {
	var s FraudScore
	err := r.db.QueryRowContext(ctx, `
		SELECT id, entity_id, entity_type, score, level, created_at
		FROM fraud_scores
		WHERE id = $1
	`, id).Scan(&s.ID, &s.EntityID, &s.EntityType, &s.Score, &s.Level, &s.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, apperror.NewResourceNotFoundException("fraud score")
		}
		return nil, err
	}
	return &s, nil
}

func (r *fraudRepository) GetByEntity(ctx context.Context, entityID, entityType string) (*FraudScore, error) {
	var s FraudScore
	err := r.db.QueryRowContext(ctx, `
		SELECT id, entity_id, entity_type, score, level, created_at
		FROM fraud_scores
		WHERE entity_id = $1 AND entity_type = $2
		ORDER BY created_at DESC
		LIMIT 1
	`, entityID, entityType).Scan(&s.ID, &s.EntityID, &s.EntityType, &s.Score, &s.Level, &s.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, apperror.NewResourceNotFoundException("fraud score")
		}
		return nil, err
	}
	return &s, nil
}

var errFraudNotFound = errors.New("fraud score not found")

package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type TOTPRepository struct {
	db *pgxpool.Pool
}

func NewTOTPRepository(db *pgxpool.Pool) *TOTPRepository {
	return &TOTPRepository{db: db}
}

func (r *TOTPRepository) StoreSecret(ctx context.Context, userID, secret string) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO totp_secrets (user_id, secret, created_at)
		VALUES ($1, $2, $3)
		ON CONFLICT (user_id) DO UPDATE SET secret = $2, created_at = $3`,
		userID, secret, time.Now())
	return err
}

func (r *TOTPRepository) GetSecret(ctx context.Context, userID string) (string, error) {
	var secret string
	err := r.db.QueryRow(ctx, `
		SELECT secret FROM totp_secrets WHERE user_id = $1`, userID).
		Scan(&secret)
	return secret, err
}

func (r *TOTPRepository) DeleteSecret(ctx context.Context, userID string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM totp_secrets WHERE user_id = $1`, userID)
	return err
}

func (r *TOTPRepository) Exists(ctx context.Context, userID string) (bool, error) {
	var exists bool
	err := r.db.QueryRow(ctx, `
		SELECT EXISTS(SELECT 1 FROM totp_secrets WHERE user_id = $1)`, userID).
		Scan(&exists)
	return exists, err
}
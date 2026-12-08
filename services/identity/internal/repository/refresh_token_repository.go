package repository

import (
	"context"
	"time"

	"github.com/bhukkad/identity/internal/model"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RefreshTokenRepository struct {
	db *pgxpool.Pool
}

func NewRefreshTokenRepository(db *pgxpool.Pool) *RefreshTokenRepository {
	return &RefreshTokenRepository{db: db}
}

func (r *RefreshTokenRepository) Create(ctx context.Context, token *model.RefreshToken) error {
	token.ID = uuid.New()
	token.CreatedAt = time.Now()
	token.UpdatedAt = time.Now()

	_, err := r.db.Exec(ctx,
		`INSERT INTO refresh_tokens (id, user_id, token, expires_at, revoked, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		token.ID, token.UserID, token.Token, token.ExpiresAt, token.Revoked, token.CreatedAt, token.UpdatedAt)
	return err
}

func (r *RefreshTokenRepository) GetByToken(ctx context.Context, tokenString string) (*model.RefreshToken, error) {
	var token model.RefreshToken
	err := r.db.QueryRow(ctx,
		`SELECT id, user_id, token, expires_at, revoked, created_at, updated_at
		 FROM refresh_tokens WHERE token = $1`, tokenString).
		Scan(&token.ID, &token.UserID, &token.Token, &token.ExpiresAt, &token.Revoked, &token.CreatedAt, &token.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &token, nil
}

func (r *RefreshTokenRepository) Revoke(ctx context.Context, tokenString string) error {
	_, err := r.db.Exec(ctx,
		`UPDATE refresh_tokens SET revoked = true, updated_at = NOW() WHERE token = $1`, tokenString)
	return err
}

func (r *RefreshTokenRepository) RevokeAllForUser(ctx context.Context, userID uuid.UUID) error {
	_, err := r.db.Exec(ctx,
		`UPDATE refresh_tokens SET revoked = true, updated_at = NOW() WHERE user_id = $1`, userID)
	return err
}

func (r *RefreshTokenRepository) DeleteExpired(ctx context.Context) (int64, error) {
	result, err := r.db.Exec(ctx,
		`DELETE FROM refresh_tokens WHERE expires_at < NOW()`)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected(), nil
}

func (r *RefreshTokenRepository) DeleteRevoked(ctx context.Context, olderThan time.Time) (int64, error) {
	result, err := r.db.Exec(ctx,
		`DELETE FROM refresh_tokens WHERE revoked = true AND updated_at < $1`, olderThan)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected(), nil
}

func (r *RefreshTokenRepository) Cleanup(ctx context.Context) (int64, error) {
	expired, err := r.DeleteExpired(ctx)
	if err != nil {
		return 0, err
	}
	revoked, err := r.DeleteRevoked(ctx, time.Now().Add(-7*24*time.Hour))
	if err != nil {
		return expired, err
	}
	return expired + revoked, nil
}

package repository

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"time"

	"github.com/bhukkad/identity/internal/model"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ApiKeyRepository struct {
	db *pgxpool.Pool
}

func NewApiKeyRepository(db *pgxpool.Pool) *ApiKeyRepository {
	return &ApiKeyRepository{db: db}
}

func (r *ApiKeyRepository) Create(ctx context.Context, key *model.ApiKey) (string, error) {
	key.ID = uuid.New()
	key.CreatedAt = time.Now()
	key.UpdatedAt = time.Now()

	// Generate the actual API key (only returned once)
	rawKey := generateApiKey()
	key.KeyHash = hashApiKey(rawKey)
	key.KeyPrefix = rawKey[:8] // Store first 8 chars for identification

	_, err := r.db.Exec(ctx,
		`INSERT INTO api_keys (id, user_id, name, key_hash, key_prefix, scopes, expires_at, is_active, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
		key.ID, key.UserID, key.Name, key.KeyHash, key.KeyPrefix, key.Scopes, key.ExpiresAt, key.IsActive, key.CreatedAt, key.UpdatedAt)
	if err != nil {
		return "", err
	}
	return rawKey, nil
}

func (r *ApiKeyRepository) GetByPrefix(ctx context.Context, prefix string) (*model.ApiKey, error) {
	var key model.ApiKey
	err := r.db.QueryRow(ctx,
		`SELECT id, user_id, name, key_hash, key_prefix, scopes, expires_at, is_active, last_used_at, created_at, updated_at
		 FROM api_keys WHERE key_prefix = $1`, prefix).
		Scan(&key.ID, &key.UserID, &key.Name, &key.KeyHash, &key.KeyPrefix, &key.Scopes, &key.ExpiresAt, &key.IsActive, &key.LastUsedAt, &key.CreatedAt, &key.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &key, nil
}

func (r *ApiKeyRepository) ValidateScope(ctx context.Context, prefix string, requiredScopes []string) (*model.ApiKey, error) {
	key, err := r.GetByPrefix(ctx, prefix)
	if err != nil {
		return nil, err
	}

	if !key.IsActive {
		return nil, model.ErrApiKeyInactive
	}

	if key.ExpiresAt != nil && key.ExpiresAt.Before(time.Now()) {
		return nil, model.ErrApiKeyExpired
	}

	// Check scopes
	if !hasAllScopes(key.Scopes, requiredScopes) {
		return nil, model.ErrInsufficientScopes
	}

	return key, nil
}

func (r *ApiKeyRepository) UpdateLastUsed(ctx context.Context, prefix string) error {
	_, err := r.db.Exec(ctx,
		`UPDATE api_keys SET last_used_at = NOW(), updated_at = NOW() WHERE key_prefix = $1`, prefix)
	return err
}

func (r *ApiKeyRepository) Revoke(ctx context.Context, prefix string) error {
	_, err := r.db.Exec(ctx,
		`UPDATE api_keys SET is_active = false, updated_at = NOW() WHERE key_prefix = $1`, prefix)
	return err
}

func (r *ApiKeyRepository) ListByUser(ctx context.Context, userID uuid.UUID) ([]*model.ApiKey, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, user_id, name, key_hash, key_prefix, scopes, expires_at, is_active, last_used_at, created_at, updated_at
		 FROM api_keys WHERE user_id = $1 ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var keys []*model.ApiKey
	for rows.Next() {
		var key model.ApiKey
		if err := rows.Scan(&key.ID, &key.UserID, &key.Name, &key.KeyHash, &key.KeyPrefix, &key.Scopes, &key.ExpiresAt, &key.IsActive, &key.LastUsedAt, &key.CreatedAt, &key.UpdatedAt); err != nil {
			continue
		}
		keys = append(keys, &key)
	}
	return keys, nil
}

func generateApiKey() string {
	b := make([]byte, 32)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func hashApiKey(key string) string {
	// Simple hash - in production use bcrypt or argon2
	// For now, just return the key as-is (would be hashed in real implementation)
	return key // Placeholder - should use proper hashing
}

func hasAllScopes(keyScopes, requiredScopes []string) bool {
	scopeSet := make(map[string]bool)
	for _, s := range keyScopes {
		scopeSet[s] = true
	}
	for _, req := range requiredScopes {
		if !scopeSet[req] {
			return false
		}
	}
	return true
}

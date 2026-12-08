package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/bhukkad/admin/internal/entity"
	"github.com/bhukkad/platform/database"
	"github.com/google/uuid"
)

const apiKeyColumns = `id, name, key_hash, prefix, permissions, expires_at, last_used_at, created_at, updated_at`

type ApiKeyRepository struct {
	db *database.Pool
}

func NewApiKeyRepository(db *database.Pool) *ApiKeyRepository {
	return &ApiKeyRepository{db: db}
}

func scanApiKey(row interface{ Scan(...interface{}) error }) (*entity.ApiKey, error) {
	var key entity.ApiKey
	var permissionsJSON []byte
	err := row.Scan(
		&key.ID, &key.Name, &key.KeyHash, &key.Prefix, &permissionsJSON,
		&key.ExpiresAt, &key.LastUsedAt, &key.CreatedAt, &key.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if len(permissionsJSON) > 0 {
		json.Unmarshal(permissionsJSON, &key.Permissions)
	}
	return &key, nil
}

func (r *ApiKeyRepository) CreateApiKey(ctx context.Context, key *entity.ApiKey) error {
	permissionsJSON, _ := json.Marshal(key.Permissions)
	query := `INSERT INTO api_keys (` + apiKeyColumns + `) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`
	_, err := r.db.Exec(ctx, query,
		key.ID, key.Name, key.KeyHash, key.Prefix, permissionsJSON,
		key.ExpiresAt, key.LastUsedAt, key.CreatedAt, key.UpdatedAt,
	)
	return err
}

func (r *ApiKeyRepository) GetApiKeyByPrefix(ctx context.Context, prefix string) (*entity.ApiKey, error) {
	query := `SELECT ` + apiKeyColumns + ` FROM api_keys WHERE prefix = $1 AND (expires_at IS NULL OR expires_at > NOW())`
	return scanApiKey(r.db.QueryRow(ctx, query, prefix))
}

func (r *ApiKeyRepository) GetApiKeyByID(ctx context.Context, id uuid.UUID) (*entity.ApiKey, error) {
	query := `SELECT ` + apiKeyColumns + ` FROM api_keys WHERE id = $1`
	return scanApiKey(r.db.QueryRow(ctx, query, id))
}

func (r *ApiKeyRepository) ListApiKeys(ctx context.Context, name string, page, pageSize int) ([]*entity.ApiKey, int64, error) {
	page, pageSize = normalizePagination(page, pageSize)

	where := []string{"1=1"}
	args := []interface{}{}
	argCount := 0

	if name != "" {
		argCount++
		where = append(where, fmt.Sprintf("name ILIKE $%d", argCount))
		args = append(args, "%"+name+"%")
	}

	whereClause := strings.Join(where, " AND ")

	var total int64
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM api_keys WHERE %s`, whereClause)
	if err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := fmt.Sprintf(
		`SELECT `+apiKeyColumns+` FROM api_keys WHERE %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d`,
		whereClause, argCount+1, argCount+2,
	)
	args = append(args, pageSize, (page-1)*pageSize)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var keys []*entity.ApiKey
	for rows.Next() {
		key, err := scanApiKey(rows)
		if err != nil {
			return nil, 0, err
		}
		keys = append(keys, key)
	}
	return keys, total, rows.Err()
}

func (r *ApiKeyRepository) UpdateApiKey(ctx context.Context, key *entity.ApiKey) error {
	permissionsJSON, _ := json.Marshal(key.Permissions)
	query := `UPDATE api_keys SET name = $2, permissions = $3, expires_at = $4, updated_at = $5 WHERE id = $1`
	_, err := r.db.Exec(ctx, query,
		key.ID, key.Name, permissionsJSON, key.ExpiresAt, key.UpdatedAt,
	)
	return err
}

func (r *ApiKeyRepository) UpdateLastUsed(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE api_keys SET last_used_at = $1, updated_at = $1 WHERE id = $2`
	now := time.Now()
	_, err := r.db.Exec(ctx, query, now, id)
	return err
}

func (r *ApiKeyRepository) DeleteApiKey(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM api_keys WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id)
	return err
}

func (r *ApiKeyRepository) ValidateApiKey(ctx context.Context, keyHash string) (*entity.ApiKey, error) {
	query := `SELECT ` + apiKeyColumns + ` FROM api_keys WHERE key_hash = $1 AND (expires_at IS NULL OR expires_at > NOW())`
	return scanApiKey(r.db.QueryRow(ctx, query, keyHash))
}

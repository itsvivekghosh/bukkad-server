package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/bhukkad/admin/internal/model"
	"github.com/google/uuid"
)

const adminUserColumns = `id, email, username, password_hash, first_name, last_name, role, permissions, is_active, last_login_at, created_at, updated_at`

func scanAdminUser(row interface{ Scan(...interface{}) error }) (*model.AdminUser, error) {
	var u model.AdminUser
	// permissions may be TEXT[] (shared/legacy DB) or JSONB (fresh admin DB);
	// scan generically and normalize instead of assuming []byte JSON.
	var permissionsRaw interface{}
	if err := row.Scan(
		&u.ID, &u.Email, &u.Username, &u.PasswordHash, &u.FirstName, &u.LastName,
		&u.Role, &permissionsRaw, &u.IsActive, &u.LastLoginAt, &u.CreatedAt, &u.UpdatedAt,
	); err != nil {
		return nil, err
	}
	switch v := permissionsRaw.(type) {
	case nil:
		// leave empty
	case []interface{}:
		for _, e := range v {
			if s, ok := e.(string); ok {
				u.Permissions = append(u.Permissions, s)
			}
		}
	case []string:
		u.Permissions = v
	case []byte:
		if len(v) > 0 {
			if err := json.Unmarshal(v, &u.Permissions); err != nil {
				return nil, err
			}
		}
	case string:
		if v != "" {
			if err := json.Unmarshal([]byte(v), &u.Permissions); err != nil {
				return nil, err
			}
		}
	default:
		return nil, fmt.Errorf("unsupported permissions column type %T", v)
	}
	return &u, nil
}

// ListAdminUsers returns a filtered, paginated list of admin users.
func (r *AdminRepository) ListAdminUsers(ctx context.Context, filter model.AdminUserFilter) ([]*model.AdminUser, int64, error) {
	page, pageSize := normalizePagination(filter.Page, filter.PageSize)

	where := []string{"1=1"}
	args := []interface{}{}
	argCount := 0

	if filter.Query != "" {
		argCount++
		where = append(where, fmt.Sprintf("(email ILIKE $%d OR username ILIKE $%d OR first_name ILIKE $%d OR last_name ILIKE $%d)", argCount, argCount, argCount, argCount))
		args = append(args, "%"+filter.Query+"%")
	}
	if filter.Role != nil && *filter.Role != "" {
		argCount++
		where = append(where, fmt.Sprintf("role = $%d", argCount))
		args = append(args, *filter.Role)
	}
	if filter.IsActive != nil {
		argCount++
		where = append(where, fmt.Sprintf("is_active = $%d", argCount))
		args = append(args, *filter.IsActive)
	}

	whereClause := strings.Join(where, " AND ")

	var total int64
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM admin_users WHERE `+whereClause, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := fmt.Sprintf(
		`SELECT %s FROM admin_users WHERE %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d`,
		adminUserColumns, whereClause, argCount+1, argCount+2,
	)
	args = append(args, pageSize, (page-1)*pageSize)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var users []*model.AdminUser
	for rows.Next() {
		u, err := scanAdminUser(rows)
		if err != nil {
			return nil, 0, err
		}
		users = append(users, u)
	}
	return users, total, rows.Err()
}

// UpdateAdminUserLogin updates the last-login timestamp for an admin user.
func (r *AdminRepository) UpdateAdminUserLogin(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE admin_users SET last_login_at = NOW(), updated_at = NOW() WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id)
	return err
}

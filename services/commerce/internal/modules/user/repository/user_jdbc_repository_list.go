package repository

import (
	"context"
	"fmt"
	"strings"

	"github.com/bhukkad/commerce/internal/modules/user/entity"
	"github.com/bhukkad/commerce/pkg/pagination"
)

// List retrieves users with filtering and pagination.
func (r *UserJDBCRepository) List(ctx context.Context, filter UserFilter) ([]*entity.User, pagination.PageResponse, error) {
	whereClause := "WHERE deleted_at IS NULL"
	args := []interface{}{}
	argIndex := 1

	if filter.Email != "" {
		whereClause += fmt.Sprintf(" AND email ILIKE $%d", argIndex)
		args = append(args, "%"+filter.Email+"%")
		argIndex++
	}
	if filter.Phone != "" {
		whereClause += fmt.Sprintf(" AND phone = $%d", argIndex)
		args = append(args, filter.Phone)
		argIndex++
	}
	if filter.FirstName != "" {
		whereClause += fmt.Sprintf(" AND first_name ILIKE $%d", argIndex)
		args = append(args, "%"+filter.FirstName+"%")
		argIndex++
	}
	if filter.LastName != "" {
		whereClause += fmt.Sprintf(" AND last_name ILIKE $%d", argIndex)
		args = append(args, "%"+filter.LastName+"%")
		argIndex++
	}
	if filter.IsActive != nil {
		whereClause += fmt.Sprintf(" AND is_active = $%d", argIndex)
		args = append(args, *filter.IsActive)
		argIndex++
	}
	if filter.IsVerified != nil {
		whereClause += fmt.Sprintf(" AND is_verified = $%d", argIndex)
		args = append(args, *filter.IsVerified)
		argIndex++
	}

	// Count total
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM users %s", whereClause)
	var total int64
	if err := r.client.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, pagination.PageResponse{}, err
	}

	// Apply pagination
	page := filter.Page
	if page < 1 {
		page = 1
	}
	size := filter.Size
	if size < 1 || size > 100 {
		size = 20
	}
	offset := (page - 1) * size

	// Build order by
	orderBy := "ORDER BY created_at DESC"
	if len(filter.Sort) > 0 {
		orderParts := make([]string, len(filter.Sort))
		for i, s := range filter.Sort {
			parts := strings.Split(s, ":")
			if len(parts) == 2 && parts[1] == "desc" {
				orderParts[i] = parts[0] + " DESC"
			} else {
				orderParts[i] = parts[0] + " ASC"
			}
		}
		orderBy = "ORDER BY " + strings.Join(orderParts, ", ")
	}

	// Select query
	selectQuery := fmt.Sprintf(`
		SELECT id, email, phone, password_hash, first_name, last_name, avatar_url, date_of_birth, gender, is_active, is_verified, last_login_at, created_at, updated_at
		FROM users %s %s LIMIT $%d OFFSET $%d
	`, whereClause, orderBy, argIndex, argIndex+1)

	args = append(args, size, offset)

	rows, err := r.client.Query(ctx, selectQuery, args...)
	if err != nil {
		return nil, pagination.PageResponse{}, err
	}
	defer rows.Close()

	var users []*entity.User
	for rows.Next() {
		user, err := r.scanUserRow(rows)
		if err != nil {
			return nil, pagination.PageResponse{}, err
		}
		users = append(users, user)
	}

	pageResp := pagination.NewPageResponse(page, size, total)
	return users, pageResp, nil
}
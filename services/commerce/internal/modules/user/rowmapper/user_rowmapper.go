package rowmapper

import (
	"database/sql"

	"github.com/bhukkad/commerce/internal/modules/user/entity"
)

// UserRowMapper maps database rows to User entities.
type UserRowMapper struct{}

// MapRow maps a single row to a User entity.
func (m *UserRowMapper) MapRow(row *sql.Row) (entity.User, error) {
	var user entity.User
	err := row.Scan(
		&user.ID,
		&user.Email,
		&user.Phone,
		&user.PasswordHash,
		&user.FirstName,
		&user.LastName,
		&user.AvatarURL,
		&user.DateOfBirth,
		&user.Gender,
		&user.IsActive,
		&user.IsVerified,
		&user.LastLoginAt,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	return user, err
}

// scanUserFromRows scans a user from sql.Rows.
func (m *UserRowMapper) scanUserFromRows(rows *sql.Rows) (entity.User, error) {
	var user entity.User
	err := rows.Scan(
		&user.ID,
		&user.Email,
		&user.Phone,
		&user.PasswordHash,
		&user.FirstName,
		&user.LastName,
		&user.AvatarURL,
		&user.DateOfBirth,
		&user.Gender,
		&user.IsActive,
		&user.IsVerified,
		&user.LastLoginAt,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	return user, err
}

// MapRows maps multiple rows to User entities.
func (m *UserRowMapper) MapRows(rows *sql.Rows) ([]entity.User, error) {
	var users []entity.User
	for rows.Next() {
		user, err := m.scanUserFromRows(rows)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, rows.Err()
}
package repository

import (
	"github.com/bhukkad/commerce/internal/modules/user/entity"
	"github.com/jackc/pgx/v5"
)

// scanUser scans a user from a row scanner.
func (r *UserJDBCRepository) scanUser(scanner interface{ Scan(...interface{}) error }) (*entity.User, error) {
	var user entity.User
	err := scanner.Scan(
		&user.ID, &user.Email, &user.Phone, &user.PasswordHash,
		&user.FirstName, &user.LastName, &user.AvatarURL, &user.DateOfBirth,
		&user.Gender, &user.IsActive, &user.IsVerified, &user.LastLoginAt,
		&user.CreatedAt, &user.UpdatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &user, err
}

// scanUserRow scans a user from pgx.Rows.
func (r *UserJDBCRepository) scanUserRow(rows pgx.Rows) (*entity.User, error) {
	var user entity.User
	err := rows.Scan(
		&user.ID, &user.Email, &user.Phone, &user.PasswordHash,
		&user.FirstName, &user.LastName, &user.AvatarURL, &user.DateOfBirth,
		&user.Gender, &user.IsActive, &user.IsVerified, &user.LastLoginAt,
		&user.CreatedAt, &user.UpdatedAt,
	)
	return &user, err
}

// scanAddress scans an address from a row scanner.
func (r *UserJDBCRepository) scanAddress(scanner interface{ Scan(...interface{}) error }) (*entity.UserAddress, error) {
	var address entity.UserAddress
	err := scanner.Scan(
		&address.ID, &address.UserID, &address.Type, &address.Label,
		&address.AddressLine1, &address.AddressLine2, &address.City, &address.State,
		&address.Country, &address.PostalCode, &address.Latitude, &address.Longitude,
		&address.IsDefault, &address.CreatedAt, &address.UpdatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &address, err
}

// scanAddressRow scans an address from pgx.Rows.
func (r *UserJDBCRepository) scanAddressRow(rows pgx.Rows) (*entity.UserAddress, error) {
	var address entity.UserAddress
	err := rows.Scan(
		&address.ID, &address.UserID, &address.Type, &address.Label,
		&address.AddressLine1, &address.AddressLine2, &address.City, &address.State,
		&address.Country, &address.PostalCode, &address.Latitude, &address.Longitude,
		&address.IsDefault, &address.CreatedAt, &address.UpdatedAt,
	)
	return &address, err
}
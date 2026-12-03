package repository

import (
	"context"

	"github.com/bhukkad/commerce/internal/modules/user/entity"
)

// CreateAddress creates a user address.
func (r *UserJDBCRepository) CreateAddress(ctx context.Context, address *entity.UserAddress) error {
	query := `
		INSERT INTO user_addresses (user_id, type, label, address_line1, address_line2, city, state, country, postal_code, latitude, longitude, is_default)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		RETURNING id, created_at, updated_at
	`
	return r.client.QueryRow(ctx, query,
		address.UserID, address.Type, address.Label, address.AddressLine1, address.AddressLine2,
		address.City, address.State, address.Country, address.PostalCode, address.Latitude, address.Longitude, address.IsDefault,
	).Scan(&address.ID, &address.CreatedAt, &address.UpdatedAt)
}

// GetAddress retrieves a user address.
func (r *UserJDBCRepository) GetAddress(ctx context.Context, id uint64) (*entity.UserAddress, error) {
	query := `SELECT id, user_id, type, label, address_line1, address_line2, city, state, country, postal_code, latitude, longitude, is_default, created_at, updated_at FROM user_addresses WHERE id = $1`
	return r.scanAddress(r.client.QueryRow(ctx, query, id))
}

// GetAddressesByUserID retrieves all addresses for a user.
func (r *UserJDBCRepository) GetAddressesByUserID(ctx context.Context, userID uint64) ([]*entity.UserAddress, error) {
	query := `SELECT id, user_id, type, label, address_line1, address_line2, city, state, country, postal_code, latitude, longitude, is_default, created_at, updated_at FROM user_addresses WHERE user_id = $1 ORDER BY is_default DESC, created_at ASC`
	rows, err := r.client.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var addresses []*entity.UserAddress
	for rows.Next() {
		address, err := r.scanAddressRow(rows)
		if err != nil {
			return nil, err
		}
		addresses = append(addresses, address)
	}
	return addresses, nil
}

// UpdateAddress updates a user address.
func (r *UserJDBCRepository) UpdateAddress(ctx context.Context, address *entity.UserAddress) error {
	query := `
		UPDATE user_addresses SET type = $2, label = $3, address_line1 = $4, address_line2 = $5, city = $6, state = $7, country = $8, postal_code = $9, latitude = $10, longitude = $11, is_default = $12, updated_at = NOW()
		WHERE id = $1
	`
	_, err := r.client.Exec(ctx, query,
		address.ID, address.Type, address.Label, address.AddressLine1, address.AddressLine2,
		address.City, address.State, address.Country, address.PostalCode, address.Latitude, address.Longitude, address.IsDefault,
	)
	return err
}

// DeleteAddress deletes a user address.
func (r *UserJDBCRepository) DeleteAddress(ctx context.Context, id uint64) error {
	query := `DELETE FROM user_addresses WHERE id = $1`
	_, err := r.client.Exec(ctx, query, id)
	return err
}

// SetDefaultAddress sets an address as default for a user.
func (r *UserJDBCRepository) SetDefaultAddress(ctx context.Context, userID, addressID uint64) error {
	tx, err := r.client.BeginTx(ctx)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			tx.Rollback(ctx)
		}
	}()

	// Reset all addresses for user
	_, err = tx.Exec(ctx, `UPDATE user_addresses SET is_default = false WHERE user_id = $1`, userID)
	if err != nil {
		return err
	}

	// Set new default
	_, err = tx.Exec(ctx, `UPDATE user_addresses SET is_default = true WHERE id = $1 AND user_id = $2`, addressID, userID)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}
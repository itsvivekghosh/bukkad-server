package repository

import (
	"context"

	"github.com/bhukkad/commerce/internal/modules/user/entity"
	"github.com/jackc/pgx/v5"
)

// CreateProfile creates a user profile.
func (r *UserJDBCRepository) CreateProfile(ctx context.Context, profile *entity.UserProfile) error {
	query := `
		INSERT INTO user_profiles (user_id, bio, address, city, state, country, postal_code, latitude, longitude, preferences)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING created_at, updated_at
	`
	return r.client.QueryRow(ctx, query,
		profile.UserID, profile.Bio, profile.Address, profile.City, profile.State,
		profile.Country, profile.PostalCode, profile.Latitude, profile.Longitude, profile.Preferences,
	).Scan(&profile.CreatedAt, &profile.UpdatedAt)
}

// GetProfile retrieves a user profile.
func (r *UserJDBCRepository) GetProfile(ctx context.Context, userID uint64) (*entity.UserProfile, error) {
	query := `SELECT user_id, bio, address, city, state, country, postal_code, latitude, longitude, preferences, created_at, updated_at FROM user_profiles WHERE user_id = $1`
	var profile entity.UserProfile
	err := r.client.QueryRow(ctx, query, userID).Scan(
		&profile.UserID, &profile.Bio, &profile.Address, &profile.City, &profile.State,
		&profile.Country, &profile.PostalCode, &profile.Latitude, &profile.Longitude,
		&profile.Preferences, &profile.CreatedAt, &profile.UpdatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &profile, err
}

// UpdateProfile updates a user profile.
func (r *UserJDBCRepository) UpdateProfile(ctx context.Context, profile *entity.UserProfile) error {
	query := `
		UPDATE user_profiles SET bio = $2, address = $3, city = $4, state = $5, country = $6, postal_code = $7, latitude = $8, longitude = $9, preferences = $10, updated_at = NOW()
		WHERE user_id = $1
	`
	_, err := r.client.Exec(ctx, query,
		profile.UserID, profile.Bio, profile.Address, profile.City, profile.State,
		profile.Country, profile.PostalCode, profile.Latitude, profile.Longitude, profile.Preferences,
	)
	return err
}

// DeleteProfile deletes a user profile.
func (r *UserJDBCRepository) DeleteProfile(ctx context.Context, userID uint64) error {
	query := `DELETE FROM user_profiles WHERE user_id = $1`
	_, err := r.client.Exec(ctx, query, userID)
	return err
}
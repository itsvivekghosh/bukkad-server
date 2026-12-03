package rowmapper

import (
	"database/sql"

	"github.com/bhukkad/commerce/internal/modules/user/entity"
)

// UserProfileRowMapper maps database rows to UserProfile entities.
type UserProfileRowMapper struct{}

// MapRow maps a single row to a UserProfile entity.
func (m *UserProfileRowMapper) MapRow(row *sql.Row) (entity.UserProfile, error) {
	var profile entity.UserProfile
	err := row.Scan(
		&profile.UserID,
		&profile.Bio,
		&profile.Address,
		&profile.City,
		&profile.State,
		&profile.Country,
		&profile.PostalCode,
		&profile.Latitude,
		&profile.Longitude,
		&profile.Preferences,
		&profile.CreatedAt,
		&profile.UpdatedAt,
	)
	return profile, err
}

// scanProfileFromRows scans a profile from sql.Rows.
func (m *UserProfileRowMapper) scanProfileFromRows(rows *sql.Rows) (entity.UserProfile, error) {
	var profile entity.UserProfile
	err := rows.Scan(
		&profile.UserID,
		&profile.Bio,
		&profile.Address,
		&profile.City,
		&profile.State,
		&profile.Country,
		&profile.PostalCode,
		&profile.Latitude,
		&profile.Longitude,
		&profile.Preferences,
		&profile.CreatedAt,
		&profile.UpdatedAt,
	)
	return profile, err
}

// MapRows maps multiple rows to UserProfile entities.
func (m *UserProfileRowMapper) MapRows(rows *sql.Rows) ([]entity.UserProfile, error) {
	var profiles []entity.UserProfile
	for rows.Next() {
		profile, err := m.scanProfileFromRows(rows)
		if err != nil {
			return nil, err
		}
		profiles = append(profiles, profile)
	}
	return profiles, rows.Err()
}
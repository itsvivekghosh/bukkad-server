package rowmapper

import (
	"database/sql"

	"github.com/bhukkad/commerce/internal/modules/user/entity"
)

// UserAddressRowMapper maps database rows to UserAddress entities.
type UserAddressRowMapper struct{}

// MapRow maps a single row to a UserAddress entity.
func (m *UserAddressRowMapper) MapRow(row *sql.Row) (entity.UserAddress, error) {
	var address entity.UserAddress
	err := row.Scan(
		&address.ID,
		&address.UserID,
		&address.Type,
		&address.Label,
		&address.AddressLine1,
		&address.AddressLine2,
		&address.City,
		&address.State,
		&address.Country,
		&address.PostalCode,
		&address.Latitude,
		&address.Longitude,
		&address.IsDefault,
		&address.CreatedAt,
		&address.UpdatedAt,
	)
	return address, err
}

// scanAddressFromRows scans an address from sql.Rows.
func (m *UserAddressRowMapper) scanAddressFromRows(rows *sql.Rows) (entity.UserAddress, error) {
	var address entity.UserAddress
	err := rows.Scan(
		&address.ID,
		&address.UserID,
		&address.Type,
		&address.Label,
		&address.AddressLine1,
		&address.AddressLine2,
		&address.City,
		&address.State,
		&address.Country,
		&address.PostalCode,
		&address.Latitude,
		&address.Longitude,
		&address.IsDefault,
		&address.CreatedAt,
		&address.UpdatedAt,
	)
	return address, err
}

// MapRows maps multiple rows to UserAddress entities.
func (m *UserAddressRowMapper) MapRows(rows *sql.Rows) ([]entity.UserAddress, error) {
	var addresses []entity.UserAddress
	for rows.Next() {
		address, err := m.scanAddressFromRows(rows)
		if err != nil {
			return nil, err
		}
		addresses = append(addresses, address)
	}
	return addresses, rows.Err()
}
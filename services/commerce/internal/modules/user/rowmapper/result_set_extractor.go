package rowmapper

import (
	"database/sql"

	"github.com/bhukkad/commerce/internal/modules/user/entity"
)

// ResultSetExtractor extracts data from a ResultSet.
// This is similar to Spring's ResultSetExtractor.
type ResultSetExtractor[T any] interface {
	ExtractData(rows *sql.Rows) (T, error)
}

// UserListExtractor extracts a list of users from a result set.
type UserListExtractor struct {
	mapper *UserRowMapper
}

// NewUserListExtractor creates a new UserListExtractor.
func NewUserListExtractor() *UserListExtractor {
	return &UserListExtractor{mapper: &UserRowMapper{}}
}

// ExtractData extracts a list of users from the result set.
func (e *UserListExtractor) ExtractData(rows *sql.Rows) ([]entity.User, error) {
	return e.mapper.MapRows(rows)
}

// SingleUserExtractor extracts a single user from a result set.
type SingleUserExtractor struct {
	mapper *UserRowMapper
}

// NewSingleUserExtractor creates a new SingleUserExtractor.
func NewSingleUserExtractor() *SingleUserExtractor {
	return &SingleUserExtractor{mapper: &UserRowMapper{}}
}

// ExtractData extracts a single user from the result set.
func (e *SingleUserExtractor) ExtractData(rows *sql.Rows) (entity.User, error) {
	if rows.Next() {
		return e.mapper.scanUserFromRows(rows)
	}
	return entity.User{}, sql.ErrNoRows
}

// UserProfileExtractor extracts a user profile from a result set.
type UserProfileExtractor struct {
	mapper *UserProfileRowMapper
}

// NewUserProfileExtractor creates a new UserProfileExtractor.
func NewUserProfileExtractor() *UserProfileExtractor {
	return &UserProfileExtractor{mapper: &UserProfileRowMapper{}}
}

// ExtractData extracts a user profile from the result set.
func (e *UserProfileExtractor) ExtractData(rows *sql.Rows) (entity.UserProfile, error) {
	if rows.Next() {
		return e.mapper.scanProfileFromRows(rows)
	}
	return entity.UserProfile{}, sql.ErrNoRows
}

// UserAddressListExtractor extracts a list of user addresses from a result set.
type UserAddressListExtractor struct {
	mapper *UserAddressRowMapper
}

// NewUserAddressListExtractor creates a new UserAddressListExtractor.
func NewUserAddressListExtractor() *UserAddressListExtractor {
	return &UserAddressListExtractor{mapper: &UserAddressRowMapper{}}
}

// ExtractData extracts a list of user addresses from the result set.
func (e *UserAddressListExtractor) ExtractData(rows *sql.Rows) ([]entity.UserAddress, error) {
	return e.mapper.MapRows(rows)
}

// SingleUserAddressExtractor extracts a single user address from a result set.
type SingleUserAddressExtractor struct {
	mapper *UserAddressRowMapper
}

// NewSingleUserAddressExtractor creates a new SingleUserAddressExtractor.
func NewSingleUserAddressExtractor() *SingleUserAddressExtractor {
	return &SingleUserAddressExtractor{mapper: &UserAddressRowMapper{}}
}

// ExtractData extracts a single user address from the result set.
func (e *SingleUserAddressExtractor) ExtractData(rows *sql.Rows) (entity.UserAddress, error) {
	if rows.Next() {
		return e.mapper.scanAddressFromRows(rows)
	}
	return entity.UserAddress{}, sql.ErrNoRows
}
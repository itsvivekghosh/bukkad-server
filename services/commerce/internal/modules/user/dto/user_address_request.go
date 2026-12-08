package dto

import (
	"github.com/bhukkad/commerce/internal/modules/user/entity"
)

// CreateUserAddressRequest represents the request to create a user address.
type CreateUserAddressRequest struct {
	UserID       uint64  `json:"user_id" validate:"required"`
	Type         string  `json:"type" validate:"required,oneof=home work other"`
	Label        string  `json:"label,omitempty" validate:"omitempty,max=50"`
	AddressLine1 string  `json:"address_line1" validate:"required,max=255"`
	AddressLine2 string  `json:"address_line2,omitempty" validate:"omitempty,max=255"`
	City         string  `json:"city" validate:"required,max=100"`
	State        string  `json:"state" validate:"required,max=100"`
	Country      string  `json:"country" validate:"required,max=100"`
	PostalCode   string  `json:"postal_code" validate:"required,max=20"`
	Latitude     float64 `json:"latitude,omitempty"`
	Longitude    float64 `json:"longitude,omitempty"`
	IsDefault    bool    `json:"is_default"`
}

// UpdateUserAddressRequest represents the request to update a user address.
type UpdateUserAddressRequest struct {
	Type         *string  `json:"type,omitempty" validate:"omitempty,oneof=home work other"`
	Label        *string  `json:"label,omitempty" validate:"omitempty,max=50"`
	AddressLine1 *string  `json:"address_line1,omitempty" validate:"omitempty,max=255"`
	AddressLine2 *string  `json:"address_line2,omitempty" validate:"omitempty,max=255"`
	City         *string  `json:"city,omitempty" validate:"omitempty,max=100"`
	State        *string  `json:"state,omitempty" validate:"omitempty,max=100"`
	Country      *string  `json:"country,omitempty" validate:"omitempty,max=100"`
	PostalCode   *string  `json:"postal_code,omitempty" validate:"omitempty,max=20"`
	Latitude     *float64 `json:"latitude,omitempty"`
	Longitude    *float64 `json:"longitude,omitempty"`
	IsDefault    *bool    `json:"is_default,omitempty"`
}

// ToUserAddressEntity converts CreateUserAddressRequest to UserAddress entity.
func (r *CreateUserAddressRequest) ToUserAddressEntity() *entity.UserAddress {
	return &entity.UserAddress{
		UserID:       r.UserID,
		Type:         r.Type,
		Label:        r.Label,
		AddressLine1: r.AddressLine1,
		AddressLine2: r.AddressLine2,
		City:         r.City,
		State:        r.State,
		Country:      r.Country,
		PostalCode:   r.PostalCode,
		Latitude:     r.Latitude,
		Longitude:    r.Longitude,
		IsDefault:    r.IsDefault,
	}
}
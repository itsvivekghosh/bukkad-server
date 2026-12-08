package dto

import (
	"time"

	"github.com/bhukkad/commerce/internal/modules/user/entity"
)

// UserAddressResponse represents the user address response.
type UserAddressResponse struct {
	ID           uint64    `json:"id"`
	UserID       uint64    `json:"user_id"`
	Type         string    `json:"type"`
	Label        string    `json:"label,omitempty"`
	AddressLine1 string    `json:"address_line1"`
	AddressLine2 string    `json:"address_line2,omitempty"`
	City         string    `json:"city"`
	State        string    `json:"state"`
	Country      string    `json:"country"`
	PostalCode   string    `json:"postal_code"`
	Latitude     float64   `json:"latitude,omitempty"`
	Longitude    float64   `json:"longitude,omitempty"`
	IsDefault    bool      `json:"is_default"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// ToUserAddressResponse converts UserAddress entity to UserAddressResponse.
func ToUserAddressResponse(address *entity.UserAddress) *UserAddressResponse {
	if address == nil {
		return nil
	}
	return &UserAddressResponse{
		ID:           address.ID,
		UserID:       address.UserID,
		Type:         address.Type,
		Label:        address.Label,
		AddressLine1: address.AddressLine1,
		AddressLine2: address.AddressLine2,
		City:         address.City,
		State:        address.State,
		Country:      address.Country,
		PostalCode:   address.PostalCode,
		Latitude:     address.Latitude,
		Longitude:    address.Longitude,
		IsDefault:    address.IsDefault,
		CreatedAt:    address.CreatedAt,
		UpdatedAt:    address.UpdatedAt,
	}
}

// ToUserAddressResponses converts a slice of UserAddress entities to UserAddressResponses.
func ToUserAddressResponses(addresses []*entity.UserAddress) []*UserAddressResponse {
	if addresses == nil {
		return nil
	}
	responses := make([]*UserAddressResponse, len(addresses))
	for i, address := range addresses {
		responses[i] = ToUserAddressResponse(address)
	}
	return responses
}
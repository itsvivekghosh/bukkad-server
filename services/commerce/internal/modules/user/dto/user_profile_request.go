package dto

import (
	"github.com/bhukkad/commerce/internal/modules/user/entity"
)

// CreateUserProfileRequest represents the request to create a user profile.
type CreateUserProfileRequest struct {
	UserID      uint64  `json:"user_id" validate:"required"`
	Bio         string  `json:"bio,omitempty" validate:"omitempty,max=1000"`
	Address     string  `json:"address,omitempty" validate:"omitempty,max=500"`
	City        string  `json:"city,omitempty" validate:"omitempty,max=100"`
	State       string  `json:"state,omitempty" validate:"omitempty,max=100"`
	Country     string  `json:"country,omitempty" validate:"omitempty,max=100"`
	PostalCode  string  `json:"postal_code,omitempty" validate:"omitempty,max=20"`
	Latitude    float64 `json:"latitude,omitempty"`
	Longitude   float64 `json:"longitude,omitempty"`
	Preferences string  `json:"preferences,omitempty" validate:"omitempty,json"`
}

// UpdateUserProfileRequest represents the request to update a user profile.
type UpdateUserProfileRequest struct {
	Bio         *string  `json:"bio,omitempty" validate:"omitempty,max=1000"`
	Address     *string  `json:"address,omitempty" validate:"omitempty,max=500"`
	City        *string  `json:"city,omitempty" validate:"omitempty,max=100"`
	State       *string  `json:"state,omitempty" validate:"omitempty,max=100"`
	Country     *string  `json:"country,omitempty" validate:"omitempty,max=100"`
	PostalCode  *string  `json:"postal_code,omitempty" validate:"omitempty,max=20"`
	Latitude    *float64 `json:"latitude,omitempty"`
	Longitude   *float64 `json:"longitude,omitempty"`
	Preferences *string  `json:"preferences,omitempty" validate:"omitempty,json"`
}

// ToUserProfileEntity converts CreateUserProfileRequest to UserProfile entity.
func (r *CreateUserProfileRequest) ToUserProfileEntity() *entity.UserProfile {
	return &entity.UserProfile{
		UserID:      r.UserID,
		Bio:         r.Bio,
		Address:     r.Address,
		City:        r.City,
		State:       r.State,
		Country:     r.Country,
		PostalCode:  r.PostalCode,
		Latitude:    r.Latitude,
		Longitude:   r.Longitude,
		Preferences: r.Preferences,
	}
}
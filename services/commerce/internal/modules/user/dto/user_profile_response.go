package dto

import (
	"time"

	"github.com/bhukkad/commerce/internal/modules/user/entity"
)

// UserProfileResponse represents the user profile response.
type UserProfileResponse struct {
	UserID      uint64    `json:"user_id"`
	Bio         string    `json:"bio,omitempty"`
	Address     string    `json:"address,omitempty"`
	City        string    `json:"city,omitempty"`
	State       string    `json:"state,omitempty"`
	Country     string    `json:"country,omitempty"`
	PostalCode  string    `json:"postal_code,omitempty"`
	Latitude    float64   `json:"latitude,omitempty"`
	Longitude   float64   `json:"longitude,omitempty"`
	Preferences string    `json:"preferences,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// ToUserProfileResponse converts UserProfile entity to UserProfileResponse.
func ToUserProfileResponse(profile *entity.UserProfile) *UserProfileResponse {
	if profile == nil {
		return nil
	}
	return &UserProfileResponse{
		UserID:      profile.UserID,
		Bio:         profile.Bio,
		Address:     profile.Address,
		City:        profile.City,
		State:       profile.State,
		Country:     profile.Country,
		PostalCode:  profile.PostalCode,
		Latitude:    profile.Latitude,
		Longitude:   profile.Longitude,
		Preferences: profile.Preferences,
		CreatedAt:   profile.CreatedAt,
		UpdatedAt:   profile.UpdatedAt,
	}
}
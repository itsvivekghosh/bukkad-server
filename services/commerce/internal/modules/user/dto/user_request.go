package dto

import (
	"time"

	"github.com/bhukkad/commerce/internal/modules/user/entity"
)

// CreateUserRequest represents the request to create a user.
type CreateUserRequest struct {
	Email           string     `json:"email" validate:"required,email,max=255"`
	Phone           string     `json:"phone,omitempty" validate:"omitempty,max=20"`
	Password        string     `json:"password" validate:"required,min=8,max=128"`
	FirstName       string     `json:"first_name" validate:"required,max=100"`
	LastName        string     `json:"last_name" validate:"required,max=100"`
	DateOfBirth     *time.Time `json:"date_of_birth,omitempty"`
	Gender          string     `json:"gender,omitempty" validate:"omitempty,oneof=male female other"`
	AvatarURL       string     `json:"avatar_url,omitempty" validate:"omitempty,url,max=500"`
}

// UpdateUserRequest represents the request to update a user.
type UpdateUserRequest struct {
	FirstName  *string     `json:"first_name,omitempty" validate:"omitempty,max=100"`
	LastName   *string     `json:"last_name,omitempty" validate:"omitempty,max=100"`
	AvatarURL  *string     `json:"avatar_url,omitempty" validate:"omitempty,url,max=500"`
	DateOfBirth *time.Time `json:"date_of_birth,omitempty"`
	Gender     *string     `json:"gender,omitempty" validate:"omitempty,oneof=male female other"`
	IsActive   *bool       `json:"is_active,omitempty"`
}

// UserFilter represents filter parameters for user queries.
type UserFilter struct {
	Email     string `query:"email"`
	Phone     string `query:"phone"`
	FirstName string `query:"first_name"`
	LastName  string `query:"last_name"`
	IsActive  *bool  `query:"is_active"`
	IsVerified *bool `query:"is_verified"`
	Page      int    `query:"page" validate:"omitempty,min=1"`
	Size      int    `query:"size" validate:"omitempty,min=1,max=100"`
	Sort      string `query:"sort"`
}

// ToUserEntity converts CreateUserRequest to User entity.
func (r *CreateUserRequest) ToUserEntity(passwordHash string) *entity.User {
	return &entity.User{
		Email:        r.Email,
		Phone:        r.Phone,
		PasswordHash: passwordHash,
		FirstName:    r.FirstName,
		LastName:     r.LastName,
		DateOfBirth:  r.DateOfBirth,
		Gender:       r.Gender,
		AvatarURL:    r.AvatarURL,
		IsActive:     true,
		IsVerified:   false,
	}
}
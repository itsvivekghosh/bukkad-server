package service

import (
	"context"

	"github.com/bhukkad/commerce/internal/modules/user/dto"
	"github.com/bhukkad/commerce/pkg/pagination"
)

// UserService defines the interface for user business logic.
type UserService interface {
	// User operations
	CreateUser(ctx context.Context, req *dto.CreateUserRequest) (*dto.UserResponse, error)
	GetUser(ctx context.Context, id uint64) (*dto.UserResponse, error)
	GetUserByEmail(ctx context.Context, email string) (*dto.UserResponse, error)
	UpdateUser(ctx context.Context, id uint64, req *dto.UpdateUserRequest) (*dto.UserResponse, error)
	DeleteUser(ctx context.Context, id uint64) error
	ListUsers(ctx context.Context, filter dto.UserFilter) ([]*dto.UserResponse, pagination.PageResponse, error)

	// Profile operations
	CreateProfile(ctx context.Context, req *dto.CreateUserProfileRequest) (*dto.UserProfileResponse, error)
	GetProfile(ctx context.Context, userID uint64) (*dto.UserProfileResponse, error)
	UpdateProfile(ctx context.Context, userID uint64, req *dto.UpdateUserProfileRequest) (*dto.UserProfileResponse, error)
	DeleteProfile(ctx context.Context, userID uint64) error

	// Address operations
	CreateAddress(ctx context.Context, req *dto.CreateUserAddressRequest) (*dto.UserAddressResponse, error)
	GetAddress(ctx context.Context, id uint64) (*dto.UserAddressResponse, error)
	GetAddresses(ctx context.Context, userID uint64) ([]*dto.UserAddressResponse, error)
	UpdateAddress(ctx context.Context, id uint64, req *dto.UpdateUserAddressRequest) (*dto.UserAddressResponse, error)
	DeleteAddress(ctx context.Context, id uint64) error
	SetDefaultAddress(ctx context.Context, userID, addressID uint64) error

	// Auth operations
	Login(ctx context.Context, req *dto.LoginRequest) (*dto.LoginResponse, error)
	RefreshToken(ctx context.Context, refreshToken string) (*dto.TokenResponse, error)
	ChangePassword(ctx context.Context, userID uint64, req *dto.ChangePasswordRequest) error
	VerifyEmail(ctx context.Context, userID uint64) error
	RequestPasswordReset(ctx context.Context, email string) error
	ResetPassword(ctx context.Context, token, newPassword string) error
}
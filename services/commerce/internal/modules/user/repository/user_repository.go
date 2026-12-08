package repository

import (
	"context"

	"github.com/bhukkad/commerce/internal/modules/user/entity"
	"github.com/bhukkad/commerce/pkg/pagination"
)

// UserRepository defines the interface for user data access.
type UserRepository interface {
	// User operations
	Create(ctx context.Context, user *entity.User) error
	GetByID(ctx context.Context, id uint64) (*entity.User, error)
	GetByEmail(ctx context.Context, email string) (*entity.User, error)
	GetByPhone(ctx context.Context, phone string) (*entity.User, error)
	Update(ctx context.Context, user *entity.User) error
	Delete(ctx context.Context, id uint64) error
	ExistsByEmail(ctx context.Context, email string) (bool, error)
	ExistsByPhone(ctx context.Context, phone string) (bool, error)
	List(ctx context.Context, filter UserFilter) ([]*entity.User, pagination.PageResponse, error)

	// Profile operations
	CreateProfile(ctx context.Context, profile *entity.UserProfile) error
	GetProfile(ctx context.Context, userID uint64) (*entity.UserProfile, error)
	UpdateProfile(ctx context.Context, profile *entity.UserProfile) error
	DeleteProfile(ctx context.Context, userID uint64) error

	// Address operations
	CreateAddress(ctx context.Context, address *entity.UserAddress) error
	GetAddress(ctx context.Context, id uint64) (*entity.UserAddress, error)
	GetAddressesByUserID(ctx context.Context, userID uint64) ([]*entity.UserAddress, error)
	UpdateAddress(ctx context.Context, address *entity.UserAddress) error
	DeleteAddress(ctx context.Context, id uint64) error
	SetDefaultAddress(ctx context.Context, userID, addressID uint64) error
}

// UserFilter represents filter parameters for user queries.
type UserFilter struct {
	Email      string
	Phone      string
	FirstName  string
	LastName   string
	IsActive   *bool
	IsVerified *bool
	Page       int
	Size       int
	Sort       []string
}
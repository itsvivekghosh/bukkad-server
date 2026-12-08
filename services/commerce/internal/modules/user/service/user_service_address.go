package service

import (
	"context"

	"github.com/bhukkad/commerce/internal/modules/user/dto"
	"github.com/bhukkad/commerce/pkg/exception"
)

// CreateAddress creates a user address.
func (s *userServiceImpl) CreateAddress(ctx context.Context, req *dto.CreateUserAddressRequest) (*dto.UserAddressResponse, error) {
	// Verify user exists
	user, err := s.repo.GetByID(ctx, req.UserID)
	if err != nil {
		return nil, exception.Wrap(err, exception.ErrCodeInternal, "failed to get user")
	}
	if user == nil {
		return nil, exception.New(exception.ErrCodeUserNotFound, "user not found")
	}

	// If this is the first address or marked as default, handle default logic
	addresses, err := s.repo.GetAddressesByUserID(ctx, req.UserID)
	if err != nil {
		return nil, exception.Wrap(err, exception.ErrCodeInternal, "failed to get addresses")
	}

	address := req.ToUserAddressEntity()
	// If no addresses exist or this is marked default, set as default
	if len(addresses) == 0 || req.IsDefault {
		address.IsDefault = true
	}

	if err := s.repo.CreateAddress(ctx, address); err != nil {
		return nil, exception.Wrap(err, exception.ErrCodeInternal, "failed to create address")
	}

	// If this is default, ensure others are not default
	if address.IsDefault && len(addresses) > 0 {
		if err := s.repo.SetDefaultAddress(ctx, req.UserID, address.ID); err != nil {
			return nil, exception.Wrap(err, exception.ErrCodeInternal, "failed to set default address")
		}
	}

	return dto.ToUserAddressResponse(address), nil
}

// GetAddress retrieves a user address.
func (s *userServiceImpl) GetAddress(ctx context.Context, id uint64) (*dto.UserAddressResponse, error) {
	address, err := s.repo.GetAddress(ctx, id)
	if err != nil {
		return nil, exception.Wrap(err, exception.ErrCodeInternal, "failed to get address")
	}
	if address == nil {
		return nil, exception.New(exception.ErrCodeNotFound, "address not found")
	}
	return dto.ToUserAddressResponse(address), nil
}

// GetAddresses retrieves all addresses for a user.
func (s *userServiceImpl) GetAddresses(ctx context.Context, userID uint64) ([]*dto.UserAddressResponse, error) {
	addresses, err := s.repo.GetAddressesByUserID(ctx, userID)
	if err != nil {
		return nil, exception.Wrap(err, exception.ErrCodeInternal, "failed to get addresses")
	}
	return dto.ToUserAddressResponses(addresses), nil
}
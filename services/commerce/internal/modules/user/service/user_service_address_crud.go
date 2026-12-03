package service

import (
	"context"

	"github.com/bhukkad/commerce/internal/modules/user/dto"
	"github.com/bhukkad/commerce/pkg/exception"
)

// UpdateAddress updates a user address.
func (s *userServiceImpl) UpdateAddress(ctx context.Context, id uint64, req *dto.UpdateUserAddressRequest) (*dto.UserAddressResponse, error) {
	address, err := s.repo.GetAddress(ctx, id)
	if err != nil {
		return nil, exception.Wrap(err, exception.ErrCodeInternal, "failed to get address")
	}
	if address == nil {
		return nil, exception.New(exception.ErrCodeNotFound, "address not found")
	}

	// Apply updates
	if req.Type != nil {
		address.Type = *req.Type
	}
	if req.Label != nil {
		address.Label = *req.Label
	}
	if req.AddressLine1 != nil {
		address.AddressLine1 = *req.AddressLine1
	}
	if req.AddressLine2 != nil {
		address.AddressLine2 = *req.AddressLine2
	}
	if req.City != nil {
		address.City = *req.City
	}
	if req.State != nil {
		address.State = *req.State
	}
	if req.Country != nil {
		address.Country = *req.Country
	}
	if req.PostalCode != nil {
		address.PostalCode = *req.PostalCode
	}
	if req.Latitude != nil {
		address.Latitude = *req.Latitude
	}
	if req.Longitude != nil {
		address.Longitude = *req.Longitude
	}
	if req.IsDefault != nil {
		address.IsDefault = *req.IsDefault
	}

	if err := s.repo.UpdateAddress(ctx, address); err != nil {
		return nil, exception.Wrap(err, exception.ErrCodeInternal, "failed to update address")
	}

	// If this is set as default, ensure others are not default
	if address.IsDefault {
		if err := s.repo.SetDefaultAddress(ctx, address.UserID, address.ID); err != nil {
			return nil, exception.Wrap(err, exception.ErrCodeInternal, "failed to set default address")
		}
	}

	return dto.ToUserAddressResponse(address), nil
}

// DeleteAddress deletes a user address.
func (s *userServiceImpl) DeleteAddress(ctx context.Context, id uint64) error {
	if err := s.repo.DeleteAddress(ctx, id); err != nil {
		return exception.Wrap(err, exception.ErrCodeInternal, "failed to delete address")
	}
	return nil
}

// SetDefaultAddress sets an address as default for a user.
func (s *userServiceImpl) SetDefaultAddress(ctx context.Context, userID, addressID uint64) error {
	if err := s.repo.SetDefaultAddress(ctx, userID, addressID); err != nil {
		return exception.Wrap(err, exception.ErrCodeInternal, "failed to set default address")
	}
	return nil
}
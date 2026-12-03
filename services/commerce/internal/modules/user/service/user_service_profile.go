package service

import (
	"context"

	"github.com/bhukkad/commerce/internal/modules/user/dto"
	"github.com/bhukkad/commerce/pkg/exception"
)

// CreateProfile creates a user profile.
func (s *userServiceImpl) CreateProfile(ctx context.Context, req *dto.CreateUserProfileRequest) (*dto.UserProfileResponse, error) {
	// Verify user exists
	user, err := s.repo.GetByID(ctx, req.UserID)
	if err != nil {
		return nil, exception.Wrap(err, exception.ErrCodeInternal, "failed to get user")
	}
	if user == nil {
		return nil, exception.New(exception.ErrCodeUserNotFound, "user not found")
	}

	profile := req.ToUserProfileEntity()
	if err := s.repo.CreateProfile(ctx, profile); err != nil {
		return nil, exception.Wrap(err, exception.ErrCodeInternal, "failed to create profile")
	}

	return dto.ToUserProfileResponse(profile), nil
}

// GetProfile retrieves a user profile.
func (s *userServiceImpl) GetProfile(ctx context.Context, userID uint64) (*dto.UserProfileResponse, error) {
	profile, err := s.repo.GetProfile(ctx, userID)
	if err != nil {
		return nil, exception.Wrap(err, exception.ErrCodeInternal, "failed to get profile")
	}
	if profile == nil {
		return nil, exception.New(exception.ErrCodeNotFound, "profile not found")
	}
	return dto.ToUserProfileResponse(profile), nil
}

// UpdateProfile updates a user profile.
func (s *userServiceImpl) UpdateProfile(ctx context.Context, userID uint64, req *dto.UpdateUserProfileRequest) (*dto.UserProfileResponse, error) {
	profile, err := s.repo.GetProfile(ctx, userID)
	if err != nil {
		return nil, exception.Wrap(err, exception.ErrCodeInternal, "failed to get profile")
	}
	if profile == nil {
		return nil, exception.New(exception.ErrCodeNotFound, "profile not found")
	}

	// Apply updates
	if req.Bio != nil {
		profile.Bio = *req.Bio
	}
	if req.Address != nil {
		profile.Address = *req.Address
	}
	if req.City != nil {
		profile.City = *req.City
	}
	if req.State != nil {
		profile.State = *req.State
	}
	if req.Country != nil {
		profile.Country = *req.Country
	}
	if req.PostalCode != nil {
		profile.PostalCode = *req.PostalCode
	}
	if req.Latitude != nil {
		profile.Latitude = *req.Latitude
	}
	if req.Longitude != nil {
		profile.Longitude = *req.Longitude
	}
	if req.Preferences != nil {
		profile.Preferences = *req.Preferences
	}

	if err := s.repo.UpdateProfile(ctx, profile); err != nil {
		return nil, exception.Wrap(err, exception.ErrCodeInternal, "failed to update profile")
	}

	return dto.ToUserProfileResponse(profile), nil
}

// DeleteProfile deletes a user profile.
func (s *userServiceImpl) DeleteProfile(ctx context.Context, userID uint64) error {
	if err := s.repo.DeleteProfile(ctx, userID); err != nil {
		return exception.Wrap(err, exception.ErrCodeInternal, "failed to delete profile")
	}
	return nil
}
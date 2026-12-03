package repository

import (
	"context"

	"github.com/bhukkad/commerce/internal/modules/user/entity"
	"gorm.io/gorm"
)

// CreateProfile creates a user profile.
func (r *UserGORMRepository) CreateProfile(ctx context.Context, profile *entity.UserProfile) error {
	return r.client.Create(ctx, profile)
}

// GetProfile retrieves a user profile.
func (r *UserGORMRepository) GetProfile(ctx context.Context, userID uint64) (*entity.UserProfile, error) {
	var profile entity.UserProfile
	err := r.client.First(ctx, &profile, userID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &profile, nil
}

// UpdateProfile updates a user profile.
func (r *UserGORMRepository) UpdateProfile(ctx context.Context, profile *entity.UserProfile) error {
	return r.client.Save(ctx, profile)
}

// DeleteProfile deletes a user profile.
func (r *UserGORMRepository) DeleteProfile(ctx context.Context, userID uint64) error {
	return r.client.Delete(ctx, &entity.UserProfile{}, userID)
}
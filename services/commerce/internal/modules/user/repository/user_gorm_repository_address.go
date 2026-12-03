package repository

import (
	"context"

	"github.com/bhukkad/commerce/internal/modules/user/entity"
	"gorm.io/gorm"
)

// CreateAddress creates a user address.
func (r *UserGORMRepository) CreateAddress(ctx context.Context, address *entity.UserAddress) error {
	return r.client.Create(ctx, address)
}

// GetAddress retrieves a user address.
func (r *UserGORMRepository) GetAddress(ctx context.Context, id uint64) (*entity.UserAddress, error) {
	var address entity.UserAddress
	err := r.client.First(ctx, &address, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &address, nil
}

// GetAddressesByUserID retrieves all addresses for a user.
func (r *UserGORMRepository) GetAddressesByUserID(ctx context.Context, userID uint64) ([]*entity.UserAddress, error) {
	var addresses []*entity.UserAddress
	err := r.client.WithContext(ctx).Where("user_id = ?", userID).Order("is_default DESC, created_at ASC").Find(&addresses).Error
	return addresses, err
}

// UpdateAddress updates a user address.
func (r *UserGORMRepository) UpdateAddress(ctx context.Context, address *entity.UserAddress) error {
	return r.client.Save(ctx, address)
}

// DeleteAddress deletes a user address.
func (r *UserGORMRepository) DeleteAddress(ctx context.Context, id uint64) error {
	return r.client.Delete(ctx, &entity.UserAddress{}, id)
}

// SetDefaultAddress sets an address as default for a user.
func (r *UserGORMRepository) SetDefaultAddress(ctx context.Context, userID, addressID uint64) error {
	return r.client.Transaction(ctx, func(tx *gorm.DB) error {
		// Reset all addresses for user
		if err := tx.WithContext(ctx).Model(&entity.UserAddress{}).Where("user_id = ?", userID).Update("is_default", false).Error; err != nil {
			return err
		}
		// Set new default
		return tx.WithContext(ctx).Model(&entity.UserAddress{}).Where("id = ? AND user_id = ?", addressID, userID).Update("is_default", true).Error
	})
}
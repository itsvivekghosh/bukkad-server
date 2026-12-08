package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/bhukkad/auth/internal/domain/entity"
	"gorm.io/gorm"
)

type mfaRepository struct {
	db *gorm.DB
}

func NewMFARepository(db *gorm.DB) MFARepository {
	return &mfaRepository{db: db}
}

func (r *mfaRepository) Create(ctx context.Context, device *entity.MFADevice) error {
	return r.db.WithContext(ctx).Create(device).Error
}

func (r *mfaRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.MFADevice, error) {
	var device entity.MFADevice
	err := r.db.WithContext(ctx).First(&device, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &device, nil
}

func (r *mfaRepository) GetByUserID(ctx context.Context, userID uuid.UUID) ([]*entity.MFADevice, error) {
	var devices []*entity.MFADevice
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Find(&devices).Error
	return devices, err
}

func (r *mfaRepository) Update(ctx context.Context, device *entity.MFADevice) error {
	return r.db.WithContext(ctx).Save(device).Error
}

func (r *mfaRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&entity.MFADevice{}, "id = ?", id).Error
}

func (r *mfaRepository) DeleteByUserID(ctx context.Context, userID uuid.UUID) error {
	return r.db.WithContext(ctx).Where("user_id = ?", userID).Delete(&entity.MFADevice{}).Error
}
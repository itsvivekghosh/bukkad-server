package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/bhukkad/tenant/internal/domain/entity"
	"gorm.io/gorm"
)

type featureFlagRepository struct {
	db *gorm.DB
}

func NewFeatureFlagRepository(db *gorm.DB) FeatureFlagRepository {
	return &featureFlagRepository{db: db}
}

func (r *featureFlagRepository) Create(ctx context.Context, flag *entity.FeatureFlag) error {
	return r.db.WithContext(ctx).Create(flag).Error
}

func (r *featureFlagRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.FeatureFlag, error) {
	var flag entity.FeatureFlag
	err := r.db.WithContext(ctx).First(&flag, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &flag, nil
}

func (r *featureFlagRepository) GetByKey(ctx context.Context, tenantID uuid.UUID, key string) (*entity.FeatureFlag, error) {
	var flag entity.FeatureFlag
	err := r.db.WithContext(ctx).
		Where("tenant_id = ? AND key = ?", tenantID, key).
		First(&flag).Error
	if err != nil {
		return nil, err
	}
	return &flag, nil
}

func (r *featureFlagRepository) GetByTenant(ctx context.Context, tenantID uuid.UUID) ([]*entity.FeatureFlag, error) {
	var flags []*entity.FeatureFlag
	err := r.db.WithContext(ctx).
		Where("tenant_id = ?", tenantID).
		Find(&flags).Error
	return flags, err
}

func (r *featureFlagRepository) Update(ctx context.Context, flag *entity.FeatureFlag) error {
	return r.db.WithContext(ctx).Save(flag).Error
}

func (r *featureFlagRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&entity.FeatureFlag{}, "id = ?", id).Error
}

func (r *featureFlagRepository) BulkUpdate(ctx context.Context, tenantID uuid.UUID, flags map[string]*entity.FeatureFlag) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Delete removed flags
		existingFlags := make(map[string]*entity.FeatureFlag)
		var existing []*entity.FeatureFlag
		if err := tx.Where("tenant_id = ?", tenantID).Find(&existing).Error; err != nil {
			return err
		}
		for _, f := range existing {
			existingFlags[f.Key] = f
		}

		for key := range existingFlags {
			if _, exists := flags[key]; !exists {
				if err := tx.Delete(&entity.FeatureFlag{}, "id = ?", existingFlags[key].ID).Error; err != nil {
					return err
				}
			}
		}

		for key, flag := range flags {
			flag.TenantID = tenantID
			flag.Key = key
			if existingFlag, exists := existingFlags[key]; exists {
				flag.ID = existingFlag.ID
				if err := tx.Save(flag).Error; err != nil {
					return err
				}
			} else {
				if err := tx.Create(flag).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
}
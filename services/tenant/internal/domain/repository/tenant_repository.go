package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/bhukkad/tenant/internal/domain/entity"
	"gorm.io/gorm"
)

type tenantRepository struct {
	db *gorm.DB
}

func NewTenantRepository(db *gorm.DB) TenantRepository {
	return &tenantRepository{db: db}
}

func (r *tenantRepository) Create(ctx context.Context, tenant *entity.Tenant) error {
	return r.db.WithContext(ctx).Create(tenant).Error
}

func (r *tenantRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.Tenant, error) {
	var tenant entity.Tenant
	err := r.db.WithContext(ctx).First(&tenant, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &tenant, nil
}

func (r *tenantRepository) GetBySlug(ctx context.Context, slug string) (*entity.Tenant, error) {
	var tenant entity.Tenant
	err := r.db.WithContext(ctx).Where("slug = ?", slug).First(&tenant).Error
	if err != nil {
		return nil, err
	}
	return &tenant, nil
}

func (r *tenantRepository) GetByDomain(ctx context.Context, domain string) (*entity.Tenant, error) {
	var tenant entity.Tenant
	err := r.db.WithContext(ctx).Where("domain = ?", domain).First(&tenant).Error
	if err != nil {
		return nil, err
	}
	return &tenant, nil
}

func (r *tenantRepository) Update(ctx context.Context, tenant *entity.Tenant) error {
	return r.db.WithContext(ctx).Save(tenant).Error
}

func (r *tenantRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&entity.Tenant{}, "id = ?", id).Error
}

func (r *tenantRepository) List(ctx context.Context, limit, offset int) ([]*entity.Tenant, error) {
	var tenants []*entity.Tenant
	err := r.db.WithContext(ctx).
		Limit(limit).
		Offset(offset).
		Order("created_at DESC").
		Find(&tenants).Error
	return tenants, err
}

func (r *tenantRepository) GetByOwnerID(ctx context.Context, ownerID uuid.UUID) ([]*entity.Tenant, error) {
	var tenants []*entity.Tenant
	err := r.db.WithContext(ctx).
		Where("owner_id = ?", ownerID).
		Order("created_at DESC").
		Find(&tenants).Error
	return tenants, err
}

func (r *tenantRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status string) error {
	return r.db.WithContext(ctx).
		Model(&entity.Tenant{}).
		Where("id = ?", id).
		Update("status", status).Error
}

func (r *tenantRepository) UpdateSettings(ctx context.Context, id uuid.UUID, settings map[string]string) error {
	return r.db.WithContext(ctx).
		Model(&entity.Tenant{}).
		Where("id = ?", id).
		Update("settings", settings).Error
}

func (r *tenantRepository) UpdateFeatureFlags(ctx context.Context, id uuid.UUID, flags map[string]string) error {
	return r.db.WithContext(ctx).
		Model(&entity.Tenant{}).
		Where("id = ?", id).
		Update("feature_flags", flags).Error
}
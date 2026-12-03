package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/bhukkad/tenant/internal/domain/entity"
	"gorm.io/gorm"
)

type domainVerificationRepository struct {
	db *gorm.DB
}

func NewDomainVerificationRepository(db *gorm.DB) DomainVerificationRepository {
	return &domainVerificationRepository{db: db}
}

func (r *domainVerificationRepository) Create(ctx context.Context, verification *entity.DomainVerification) error {
	return r.db.WithContext(ctx).Create(verification).Error
}

func (r *domainVerificationRepository) GetByDomain(ctx context.Context, domain string) (*entity.DomainVerification, error) {
	var verification entity.DomainVerification
	err := r.db.WithContext(ctx).Where("domain = ?", domain).First(&verification).Error
	if err != nil {
		return nil, err
	}
	return &verification, nil
}

func (r *domainVerificationRepository) GetByToken(ctx context.Context, token string) (*entity.DomainVerification, error) {
	var verification entity.DomainVerification
	err := r.db.WithContext(ctx).Where("verification_token = ?", token).First(&verification).Error
	if err != nil {
		return nil, err
	}
	return &verification, nil
}

func (r *domainVerificationRepository) Update(ctx context.Context, verification *entity.DomainVerification) error {
	return r.db.WithContext(ctx).Save(verification).Error
}

func (r *domainVerificationRepository) Delete(ctx context.Context, domain string) error {
	return r.db.WithContext(ctx).Where("domain = ?", domain).Delete(&entity.DomainVerification{}).Error
}

func (r *domainVerificationRepository) ListByTenant(ctx context.Context, tenantID uuid.UUID) ([]*entity.DomainVerification, error) {
	var verifications []*entity.DomainVerification
	err := r.db.WithContext(ctx).
		Where("tenant_id = ?", tenantID).
		Order("created_at DESC").
		Find(&verifications).Error
	return verifications, err
}
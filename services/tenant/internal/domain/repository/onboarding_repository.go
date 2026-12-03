package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/bhukkad/tenant/internal/domain/entity"
	"gorm.io/gorm"
)

type onboardingRepository struct {
	db *gorm.DB
}

func NewOnboardingRepository(db *gorm.DB) OnboardingRepository {
	return &onboardingRepository{db: db}
}

func (r *onboardingRepository) CreateSession(ctx context.Context, session *entity.OnboardingSession) error {
	return r.db.WithContext(ctx).Create(session).Error
}

func (r *onboardingRepository) GetSession(ctx context.Context, sessionID string) (*entity.OnboardingSession, error) {
	var session entity.OnboardingSession
	err := r.db.WithContext(ctx).
		Preload("Steps").
		Where("session_id = ?", sessionID).
		First(&session).Error
	if err != nil {
		return nil, err
	}
	return &session, nil
}

func (r *onboardingRepository) UpdateSession(ctx context.Context, session *entity.OnboardingSession) error {
	return r.db.WithContext(ctx).Save(session).Error
}

func (r *onboardingRepository) GetSessionByTenantID(ctx context.Context, tenantID uuid.UUID) (*entity.OnboardingSession, error) {
	var session entity.OnboardingSession
	err := r.db.WithContext(ctx).
		Preload("Steps").
		Where("tenant_id = ?", tenantID).
		Order("created_at DESC").
		First(&session).Error
	if err != nil {
		return nil, err
	}
	return &session, nil
}
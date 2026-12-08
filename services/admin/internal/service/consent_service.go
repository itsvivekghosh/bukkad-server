package service

import (
	"context"
	"fmt"
	"time"

	"github.com/bhukkad/admin/internal/entity"
	"github.com/bhukkad/admin/internal/model"
	"github.com/bhukkad/admin/internal/repository"
	"github.com/bhukkad/platform/database"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type ConsentService struct {
	db           *database.Pool
	consentRepo  *repository.ConsentRepository
	logger       *zap.Logger
}

func NewConsentService(
	db *database.Pool,
	consentRepo *repository.ConsentRepository,
	logger *zap.Logger,
) *ConsentService {
	return &ConsentService{
		db:          db,
		consentRepo: consentRepo,
		logger:      logger,
	}
}

func (s *ConsentService) CreateConsent(ctx context.Context, userID uuid.UUID, req *model.UserConsentRequest) (*entity.ConsentRecord, error) {
	existing, err := s.consentRepo.GetConsentByUserAndPurpose(ctx, userID, req.Purpose)
	if err == nil && existing != nil {
		existing.Consented = req.Consented
		existing.ConsentedAt = req.ConsentedAt
		existing.ExpiresAt = req.ExpiresAt
		existing.LegalBasis = req.LegalBasis
		existing.WithdrawnAt = nil
		existing.UpdatedAt = time.Now()
		if err := s.consentRepo.UpdateConsent(ctx, existing); err != nil {
			return nil, err
		}
		return existing, nil
	}

	cr := &entity.ConsentRecord{
		ID:          uuid.New(),
		UserID:      userID,
		Purpose:     req.Purpose,
		Consented:   req.Consented,
		ConsentedAt: req.ConsentedAt,
		ExpiresAt:   req.ExpiresAt,
		LegalBasis:  req.LegalBasis,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.consentRepo.CreateConsent(ctx, cr); err != nil {
		return nil, err
	}
	return cr, nil
}

func (s *ConsentService) GetUserConsents(ctx context.Context, userID uuid.UUID) ([]*entity.ConsentRecord, error) {
	return s.consentRepo.GetConsentsByUser(ctx, userID)
}

func (s *ConsentService) GetConsent(ctx context.Context, userID uuid.UUID, purpose string) (*entity.ConsentRecord, error) {
	return s.consentRepo.GetConsentByUserAndPurpose(ctx, userID, purpose)
}

func (s *ConsentService) UpdateConsent(ctx context.Context, userID uuid.UUID, req *model.UserConsentRequest) (*entity.ConsentRecord, error) {
	cr, err := s.consentRepo.GetConsentByUserAndPurpose(ctx, userID, req.Purpose)
	if err != nil {
		return nil, err
	}
	if cr == nil {
		return nil, fmt.Errorf("consent not found")
	}

	cr.Consented = req.Consented
	cr.ConsentedAt = req.ConsentedAt
	cr.ExpiresAt = req.ExpiresAt
	cr.LegalBasis = req.LegalBasis
	cr.UpdatedAt = time.Now()

	if err := s.consentRepo.UpdateConsent(ctx, cr); err != nil {
		return nil, err
	}
	return cr, nil
}

func (s *ConsentService) WithdrawConsent(ctx context.Context, userID uuid.UUID, purpose string) error {
	return s.consentRepo.WithdrawConsent(ctx, userID, purpose)
}

func (s *ConsentService) CheckConsentSatisfied(ctx context.Context, userID uuid.UUID, purpose string) (bool, error) {
	return s.consentRepo.CheckConsentSatisfied(ctx, userID, purpose)
}

func (s *ConsentService) ListConsents(ctx context.Context, userID *uuid.UUID, purpose string, page, pageSize int) ([]*entity.ConsentRecord, int64, error) {
	return s.consentRepo.ListConsents(ctx, userID, purpose, page, pageSize)
}

package service

import (
	"context"

	"github.com/bhukkad/identity/internal/model"
	"github.com/bhukkad/identity/internal/repository"
)

type ComplianceService struct {
	complianceRepo *repository.ComplianceRepository
}

func NewComplianceService(complianceRepo *repository.ComplianceRepository) *ComplianceService {
	return &ComplianceService{complianceRepo: complianceRepo}
}

func (s *ComplianceService) ListConsents(ctx context.Context, userID string) ([]*model.UserConsent, error) {
	return s.complianceRepo.ListConsents(ctx, userID)
}

func (s *ComplianceService) UpdateConsent(ctx context.Context, userID, purpose string, req *model.UpdateConsentRequest) error {
	return s.complianceRepo.UpdateConsent(ctx, userID, purpose, req.Consented, req.ExpiresAt, req.LegalBasis)
}

func (s *ComplianceService) DeleteConsent(ctx context.Context, userID, purpose string) error {
	return s.complianceRepo.DeleteConsent(ctx, userID, purpose)
}

func (s *ComplianceService) CheckConsentSatisfied(ctx context.Context, userID, purpose string) (bool, error) {
	return s.complianceRepo.CheckConsentSatisfied(ctx, userID, purpose)
}

func (s *ComplianceService) ExportCompliance(ctx context.Context, userID string) ([][]string, error) {
	return s.complianceRepo.ExportCompliance(ctx, userID)
}
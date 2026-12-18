package service

import (
	"context"
	"time"

	"github.com/bhukkad/identity/internal/model"
	"github.com/bhukkad/identity/internal/repository"
	"github.com/google/uuid"
)

type AffiliateService struct {
	affiliateRepo *repository.AffiliateRepository
}

func NewAffiliateService(affiliateRepo *repository.AffiliateRepository) *AffiliateService {
	return &AffiliateService{affiliateRepo: affiliateRepo}
}

func (s *AffiliateService) ListAffiliateCodes(ctx context.Context) ([]*model.AffiliateCode, error) {
	return s.affiliateRepo.ListAffiliateCodes(ctx)
}

func (s *AffiliateService) CreateAffiliateCode(ctx context.Context, req *model.CreateAffiliateCodeRequest) (*model.AffiliateCode, error) {
	if req.UserID == uuid.Nil || req.Code == "" {
		return nil, ErrInvalidRequest
	}

	code := &model.AffiliateCode{
		ID:             uuid.New(),
		UserID:         req.UserID,
		Code:           req.Code,
		Name:           req.Name,
		CommissionRate: req.CommissionRate,
		IsActive:       true,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	if _, err := s.affiliateRepo.CreateAffiliateCode(ctx, code); err != nil {
		return nil, err
	}
	return code, nil
}

func (s *AffiliateService) UpdateAffiliateCode(ctx context.Context, id string, req *model.UpdateAffiliateCodeRequest) error {
	return s.affiliateRepo.UpdateAffiliateCode(ctx, id, req.Name, req.CommissionRate, req.IsActive)
}

func (s *AffiliateService) DeleteAffiliateCode(ctx context.Context, id string) error {
	return s.affiliateRepo.DeleteAffiliateCode(ctx, id)
}

func (s *AffiliateService) GetAffiliateCodeStats(ctx context.Context, id string) (int, float64, error) {
	return s.affiliateRepo.GetAffiliateCodeStats(ctx, id)
}

func (s *AffiliateService) TrackAffiliate(ctx context.Context, req *model.TrackAffiliateRequest) error {
	if req.Code == "" || req.ReferredUserID == uuid.Nil {
		return ErrInvalidRequest
	}
	return s.affiliateRepo.TrackAffiliate(ctx, req.Code, req.ReferredUserID)
}

func (s *AffiliateService) GetAffiliateCodeByCode(ctx context.Context, code string) (*model.AffiliateCode, error) {
	return s.affiliateRepo.GetAffiliateCodeByCode(ctx, code)
}

var ErrInvalidRequest = &model.Error{Code: "INVALID_REQUEST", Message: "invalid request"}

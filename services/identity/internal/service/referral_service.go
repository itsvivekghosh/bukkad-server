package service

import (
	"context"

	"github.com/bhukkad/identity/internal/model"
	"github.com/bhukkad/identity/internal/repository"
	"github.com/google/uuid"
)

type ReferralService struct {
	affiliateRepo *repository.AffiliateRepository
}

func NewReferralService(affiliateRepo *repository.AffiliateRepository) *ReferralService {
	return &ReferralService{affiliateRepo: affiliateRepo}
}

func (s *ReferralService) InitializeNewCustomer(ctx context.Context, userID uuid.UUID, referralCode string) error {
	if referralCode == "" {
		return nil // No referral code provided
	}

	// Validate referral code
	_, err := s.affiliateRepo.GetAffiliateCodeByCode(ctx, referralCode)
	if err != nil {
		return err // Invalid referral code
	}

	// Create referral record
	err = s.affiliateRepo.TrackAffiliate(ctx, referralCode, int64(userID.ID()))
	if err != nil {
		return err
	}

	// Optionally: credit the new customer with a welcome bonus
	// This would be implemented based on business rules

	return nil
}

func (s *ReferralService) GetReferralStats(ctx context.Context, userID uuid.UUID) (*model.ReferralStats, error) {
	code, err := s.affiliateRepo.GetAffiliateCodeByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	return &model.ReferralStats{
		Code:             code.Code,
		TotalReferrals:   code.TotalReferrals,
		TotalEarnings:    code.TotalEarnings,
	}, nil
}

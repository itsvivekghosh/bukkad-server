package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"com.bhukkad/identity/internal/entity"
	"com.bhukkad/identity/internal/repository"
)

var (
	ErrInvalidReferralCode = errors.New("invalid referral code")
	ErrSelfReferral        = errors.New("cannot use own referral code")
	ErrReferralLimitReached = errors.New("referral limit reached")
	ErrReferralAlreadyUsed = errors.New("referral code already used")
	ErrReferralExpired     = errors.New("referral code expired")
)

// ReferralService handles referral business logic.
type ReferralService struct {
	customerRepo       repository.CustomerRepository
	affiliateCodeRepo  repository.AffiliateCodeRepository
	affiliateReferralRepo repository.AffiliateReferralRepository
}

func NewReferralService(
	customerRepo repository.CustomerRepository,
	affiliateCodeRepo repository.AffiliateCodeRepository,
	affiliateReferralRepo repository.AffiliateReferralRepository,
) *ReferralService {
	return &ReferralService{
		customerRepo:        customerRepo,
		affiliateCodeRepo:   affiliateCodeRepo,
		affiliateReferralRepo: affiliateReferralRepo,
	}
}

// ValidateReferralCode validates a referral code during registration.
func (s *ReferralService) ValidateReferralCode(ctx context.Context, code string, referrerID int64) (*entity.AffiliateCode, error) {
	if code == "" {
		return nil, nil // No code provided, not an error
	}

	affiliateCode, err := s.affiliateCodeRepo.FindByCode(ctx, code)
	if err != nil {
		return nil, ErrInvalidReferralCode
	}

	if !affiliateCode.IsActive {
		return nil, ErrInvalidReferralCode
	}

	if affiliateCode.ReferredByID != nil && *affiliateCode.ReferredByID == referrerID {
		return nil, ErrSelfReferral
	}

	// Check if expired (if applicable)
	if affiliateCode.ExpiresAt != nil && time.Now().UTC().After(*affiliateCode.ExpiresAt) {
		return nil, ErrReferralExpired
	}

	// Check usage limits
	if affiliateCode.MaxUses > 0 {
		referrals, err := s.affiliateReferralRepo.FindByAffiliateCode(ctx, code)
		if err == nil && len(referrals) >= affiliateCode.MaxUses {
			return nil, ErrReferralLimitReached
		}
	}

	return affiliateCode, nil
}

// ProcessReferral processes a successful referral after user registration.
func (s *ReferralService) ProcessReferral(ctx context.Context, referrerID int64, referredUserID int64, code string) error {
	affiliateCode, err := s.ValidateReferralCode(ctx, code, referrerID)
	if err != nil {
		return err
	}
	if affiliateCode == nil {
		return nil // No code or invalid
	}

	// Check if already referred
	existing, err := s.affiliateReferralRepo.FindByReferredUserID(ctx, referredUserID)
	if err == nil && existing != nil {
		return ErrReferralAlreadyUsed
	}

	// Create referral record
	referral := &entity.AffiliateReferral{
		AffiliateCode:   affiliateCode.Code,
		ReferredByID:    referrerID,
		ReferredUserID:  referredUserID,
		RewardAmount:    affiliateCode.RewardAmount,
		CreatedAt:       time.Now().UTC(),
	}

	if err := s.affiliateReferralRepo.Create(ctx, referral); err != nil {
		return fmt.Errorf("failed to create referral: %w", err)
	}

	// Update referrer's loyalty points
	referrer, err := s.customerRepo.FindByID(ctx, referrerID)
	if err == nil {
		referrer.LoyaltyPoints += int(affiliateCode.RewardAmount * 100) // Convert to points
		referrer.UpdatedAt = time.Now().UTC()
		s.customerRepo.Update(ctx, referrer)
	}

	return nil
}

// GetReferralStats returns referral statistics for a user.
func (s *ReferralService) GetReferralStats(ctx context.Context, userID int64) (*ReferralStats, error) {
	customer, err := s.customerRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	referrals, err := s.affiliateReferralRepo.FindByAffiliateCode(ctx, customer.ReferralCode)
	if err != nil {
		referrals = []*entity.AffiliateReferral{} // Empty if no referral code
	}

	totalReward := float64(0)
	for _, r := range referrals {
		totalReward += r.RewardAmount
	}

	return &ReferralStats{
		ReferralCode:     customer.ReferralCode,
		TotalReferrals:   len(referrals),
		TotalRewards:     totalReward,
		LoyaltyPoints:    customer.LoyaltyPoints,
		Referrals:        referrals,
	}, nil
}

// ReferralStats represents referral statistics.
type ReferralStats struct {
	ReferralCode     string                     `json:"referral_code"`
	TotalReferrals   int                        `json:"total_referrals"`
	TotalRewards     float64                    `json:"total_rewards"`
	LoyaltyPoints    int                        `json:"loyalty_points"`
	Referrals        []*entity.AffiliateReferral `json:"referrals,omitempty"`
}

// AffiliateCodeManagementService manages affiliate codes for partners/influencers.
type AffiliateCodeManagementService struct {
	repo repository.AffiliateCodeRepository
}

func NewAffiliateCodeManagementService(repo repository.AffiliateCodeRepository) *AffiliateCodeManagementService {
	return &AffiliateCodeManagementService{repo: repo}
}

// CreateAffiliateCode creates a new affiliate code.
func (s *AffiliateCodeManagementService) CreateAffiliateCode(ctx context.Context, req CreateAffiliateCodeRequest) (*entity.AffiliateCode, error) {
	code := generateAffiliateCode()
	
	affiliateCode := &entity.AffiliateCode{
		Code:           code,
		Name:           req.Name,
		Channel:        req.Channel,
		RewardAmount:   req.RewardAmount,
		MaxUses:        req.MaxUses,
		IsActive:       true,
		CreatedAt:      time.Now().UTC(),
		UpdatedAt:      time.Now().UTC(),
	}

	if req.ExpiresAt != nil {
		affiliateCode.ExpiresAt = req.ExpiresAt
	}

	if err := s.repo.Create(ctx, affiliateCode); err != nil {
		return nil, fmt.Errorf("failed to create affiliate code: %w", err)
	}

	return affiliateCode, nil
}

// UpdateAffiliateCode updates an affiliate code.
func (s *AffiliateCodeManagementService) UpdateAffiliateCode(ctx context.Context, code string, req UpdateAffiliateCodeRequest) (*entity.AffiliateCode, error) {
	ac, err := s.repo.FindByCode(ctx, code)
	if err != nil {
		return nil, err
	}

	if req.Name != nil {
		ac.Name = *req.Name
	}
	if req.Channel != nil {
		ac.Channel = *req.Channel
	}
	if req.RewardAmount != nil {
		ac.RewardAmount = *req.RewardAmount
	}
	if req.MaxUses != nil {
		ac.MaxUses = *req.MaxUses
	}
	if req.IsActive != nil {
		ac.IsActive = *req.IsActive
	}
	if req.ExpiresAt != nil {
		ac.ExpiresAt = req.ExpiresAt
	}

	ac.UpdatedAt = time.Now().UTC()

	if err := s.repo.Update(ctx, ac); err != nil {
		return nil, fmt.Errorf("failed to update affiliate code: %w", err)
	}

	return ac, nil
}

// ListAffiliateCodes lists affiliate codes with optional filters.
func (s *AffiliateCodeManagementService) ListAffiliateCodes(ctx context.Context, channel string) ([]*entity.AffiliateCode, error) {
	if channel != "" {
		return s.repo.FindByChannel(ctx, channel)
	}
	// For simplicity, return empty - would need ListAll in repo
	return []*entity.AffiliateCode{}, nil
}

// DeactivateAffiliateCode deactivates an affiliate code.
func (s *AffiliateCodeManagementService) DeactivateAffiliateCode(ctx context.Context, code string) error {
	ac, err := s.repo.FindByCode(ctx, code)
	if err != nil {
		return err
	}
	ac.IsActive = false
	ac.UpdatedAt = time.Now().UTC()
	return s.repo.Update(ctx, ac)
}

// Request/Response types
type CreateAffiliateCodeRequest struct {
	Name         string      `json:"name"`
	Channel      string      `json:"channel"`
	RewardAmount float64     `json:"reward_amount"`
	MaxUses      int         `json:"max_uses"`
	ExpiresAt    *time.Time  `json:"expires_at,omitempty"`
}

type UpdateAffiliateCodeRequest struct {
	Name         *string     `json:"name,omitempty"`
	Channel      *string     `json:"channel,omitempty"`
	RewardAmount *float64    `json:"reward_amount,omitempty"`
	MaxUses      *int        `json:"max_uses,omitempty"`
	IsActive     *bool       `json:"is_active,omitempty"`
	ExpiresAt    *time.Time  `json:"expires_at,omitempty"`
}

func generateAffiliateCode() string {
	// Simple implementation - in production use a more sophisticated approach
	return "REF" + fmt.Sprintf("%d", time.Now().UnixNano())
}
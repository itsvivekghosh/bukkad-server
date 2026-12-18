package service

import (
	"context"
	"fmt"
	"time"

	"github.com/bhukkad/engagement/internal/repository"
	"github.com/google/uuid"
)

type ReferralTrackingService struct {
	referralRepo ReferralTrackingRepositoryInterface
	loyaltyRepo  LoyaltyRepositoryInterface
	db           DBPoolInterface
}

func NewReferralTrackingService(
	referralRepo ReferralTrackingRepositoryInterface,
	loyaltyRepo LoyaltyRepositoryInterface,
	db DBPoolInterface,
) *ReferralTrackingService {
	return &ReferralTrackingService{
		referralRepo: referralRepo,
		loyaltyRepo:  loyaltyRepo,
		db:           db,
	}
}

func (rts *ReferralTrackingService) TrackReferral(ctx context.Context, referrerID, referredID, code string) error {
	// Check if referral already exists for this referred user
	existing, err := rts.referralRepo.GetByReferredID(ctx, referredID)
	if err == nil && existing != nil {
		return fmt.Errorf("user already has a referral")
	}
	
	tracking := &repository.ReferralTracking{
		ID:              uuid.New().String(),
		ReferrerUserID:  referrerID,
		ReferredUserID:  referredID,
		ReferralCode:    code,
		Status:          "PENDING",
		BonusAwarded:    0,
		CreatedAt:       time.Now(),
	}
	
	return rts.referralRepo.Create(ctx, tracking)
}

func (rts *ReferralTrackingService) CompleteReferral(ctx context.Context, referredID string, orderAmount float64) error {
	tracking, err := rts.referralRepo.GetByReferredID(ctx, referredID)
	if err != nil {
		return err
	}
	
	if tracking.Status != "PENDING" {
		return fmt.Errorf("referral already processed")
	}
	
	// Calculate bonus (e.g., 10% of order amount, max 500 points)
	bonus := int(orderAmount * 0.1)
	if bonus > 500 {
		bonus = 500
	}
	if bonus < 100 {
		bonus = 100 // Minimum bonus
	}
	
	now := time.Now()
	err = rts.referralRepo.UpdateStatus(ctx, tracking.ID, "COMPLETED", &now, bonus)
	if err != nil {
		return err
	}
	
	// Award bonus to referrer
	_, err = rts.loyaltyRepo.AddPoints(ctx, tracking.ReferrerUserID, bonus)
	if err != nil {
		return err
	}
	
	// Also award welcome bonus to referred user
	_, err = rts.loyaltyRepo.AddPoints(ctx, referredID, 100)
	
	return err
}

func (rts *ReferralTrackingService) GetReferralStats(ctx context.Context, userID string) (map[string]interface{}, error) {
	trackings, err := rts.referralRepo.GetByReferrerID(ctx, userID)
	if err != nil {
		return nil, err
	}
	
	totalReferrals := len(trackings)
	completed := 0
	totalBonus := 0
	pending := 0
	
	for _, t := range trackings {
		if t.Status == "COMPLETED" {
			completed++
			totalBonus += t.BonusAwarded
		} else if t.Status == "PENDING" {
			pending++
		}
	}
	
	return map[string]interface{}{
		"total_referrals":    totalReferrals,
		"completed":          completed,
		"pending":            pending,
		"total_bonus_earned": totalBonus,
	}, nil
}

func (rts *ReferralTrackingService) GetReferredUsers(ctx context.Context, userID string) ([]*repository.ReferralTracking, error) {
	return rts.referralRepo.GetByReferrerID(ctx, userID)
}

func (rts *ReferralTrackingService) ExpireOldReferrals(ctx context.Context, olderThan time.Duration) (int64, error) {
	cutoff := time.Now().Add(-olderThan)
	result, err := rts.db.Exec(ctx, `
		UPDATE referral_trackings SET status = 'EXPIRED' 
		WHERE status = 'PENDING' AND created_at < $1`, cutoff)
	return result.RowsAffected(), err
}

func (rts *ReferralTrackingService) GetLeaderboard(ctx context.Context, limit int) ([]*repository.ReferralLeaderboardEntry, error) {
	return rts.referralRepo.GetLeaderboard(ctx, limit)
}
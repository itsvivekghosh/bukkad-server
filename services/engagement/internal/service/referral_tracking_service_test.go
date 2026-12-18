package service

import (
	"context"
	"testing"

	"github.com/bhukkad/engagement/internal/repository"
	"github.com/bhukkad/engagement/internal/service/testutil"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestReferralTrackingService_New(t *testing.T) {
	mockReferralRepo := new(repository.MockReferralTrackingRepository)
	mockLoyaltyRepo := new(repository.MockLoyaltyRepository)
	mockDB := new(testutil.MockDBPool)

	service := NewReferralTrackingService(mockReferralRepo, mockLoyaltyRepo, mockDB)
	require.NotNil(t, service)
}

func TestReferralTrackingService_TrackReferral_New(t *testing.T) {
	mockReferralRepo := new(repository.MockReferralTrackingRepository)
	mockLoyaltyRepo := new(repository.MockLoyaltyRepository)
	mockDB := new(testutil.MockDBPool)

	service := NewReferralTrackingService(mockReferralRepo, mockLoyaltyRepo, mockDB)
	ctx := context.Background()

	mockReferralRepo.On("GetByReferredID", ctx, "referred-1").Return(nil, assert.AnError)
	mockReferralRepo.On("Create", ctx, mock.MatchedBy(func(rt *repository.ReferralTracking) bool {
		return rt.ReferrerUserID == "referrer-1" && rt.ReferredUserID == "referred-1" && rt.ReferralCode == "CODE123"
	})).Return(nil)

	err := service.TrackReferral(ctx, "referrer-1", "referred-1", "CODE123")
	require.NoError(t, err)

	mockReferralRepo.AssertExpectations(t)
}

func TestReferralTrackingService_TrackReferral_AlreadyExists(t *testing.T) {
	mockReferralRepo := new(repository.MockReferralTrackingRepository)
	mockLoyaltyRepo := new(repository.MockLoyaltyRepository)
	mockDB := new(testutil.MockDBPool)

	service := NewReferralTrackingService(mockReferralRepo, mockLoyaltyRepo, mockDB)
	ctx := context.Background()

	existing := &repository.ReferralTracking{
		ID:             uuid.New().String(),
		ReferrerUserID: "referrer-1",
		ReferredUserID: "referred-1",
		ReferralCode:   "CODE123",
		Status:         "PENDING",
	}
	mockReferralRepo.On("GetByReferredID", ctx, "referred-1").Return(existing, nil)

	err := service.TrackReferral(ctx, "referrer-1", "referred-1", "CODE123")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "user already has a referral")

	mockReferralRepo.AssertExpectations(t)
}

func TestReferralTrackingService_CompleteReferral(t *testing.T) {
	mockReferralRepo := new(repository.MockReferralTrackingRepository)
	mockLoyaltyRepo := new(repository.MockLoyaltyRepository)
	mockDB := new(testutil.MockDBPool)

	service := NewReferralTrackingService(mockReferralRepo, mockLoyaltyRepo, mockDB)
	ctx := context.Background()

	mockReferralRepo.On("GetByReferredID", ctx, "referred-1").Return(&repository.ReferralTracking{
		ID:             "tracking-1",
		ReferrerUserID: "referrer-1",
		ReferredUserID: "referred-1",
		ReferralCode:   "CODE123",
		Status:         "PENDING",
	}, nil)

	mockReferralRepo.On("UpdateStatus", ctx, "tracking-1", "COMPLETED", mock.AnythingOfType("*time.Time"), 100).Return(nil)
	mockLoyaltyRepo.On("AddPoints", ctx, "referrer-1", 100).Return(100, nil)
	mockLoyaltyRepo.On("AddPoints", ctx, "referred-1", 100).Return(100, nil)

	err := service.CompleteReferral(ctx, "referred-1", 100)
	require.NoError(t, err)

	mockReferralRepo.AssertExpectations(t)
	mockLoyaltyRepo.AssertExpectations(t)
}

func TestReferralTrackingService_CompleteReferral_NotFound(t *testing.T) {
	mockReferralRepo := new(repository.MockReferralTrackingRepository)
	mockLoyaltyRepo := new(repository.MockLoyaltyRepository)
	mockDB := new(testutil.MockDBPool)

	service := NewReferralTrackingService(mockReferralRepo, mockLoyaltyRepo, mockDB)
	ctx := context.Background()

	mockReferralRepo.On("GetByReferredID", ctx, "referred-1").Return(nil, assert.AnError)

	err := service.CompleteReferral(ctx, "referred-1", 100)
	require.Error(t, err)

	mockReferralRepo.AssertExpectations(t)
}

func TestReferralTrackingService_GetReferralStats(t *testing.T) {
	mockReferralRepo := new(repository.MockReferralTrackingRepository)
	mockLoyaltyRepo := new(repository.MockLoyaltyRepository)
	mockDB := new(testutil.MockDBPool)

	service := NewReferralTrackingService(mockReferralRepo, mockLoyaltyRepo, mockDB)
	ctx := context.Background()

	mockReferralRepo.On("GetByReferrerID", ctx, "referrer-1").Return([]*repository.ReferralTracking{
		{ID: "1", ReferrerUserID: "referrer-1", ReferredUserID: "referred-1", Status: "COMPLETED", BonusAwarded: 100},
		{ID: "2", ReferrerUserID: "referrer-1", ReferredUserID: "referred-2", Status: "PENDING", BonusAwarded: 0},
	}, nil)

	stats, err := service.GetReferralStats(ctx, "referrer-1")
	require.NoError(t, err)
	assert.Equal(t, 2, stats["total_referrals"])
	assert.Equal(t, 1, stats["completed"])
	assert.Equal(t, 100, stats["total_bonus_earned"])

	mockReferralRepo.AssertExpectations(t)
}

func TestReferralTrackingService_GetLeaderboard(t *testing.T) {
	mockReferralRepo := new(repository.MockReferralTrackingRepository)
	mockLoyaltyRepo := new(repository.MockLoyaltyRepository)
	mockDB := new(testutil.MockDBPool)

	service := NewReferralTrackingService(mockReferralRepo, mockLoyaltyRepo, mockDB)
	ctx := context.Background()

	mockReferralRepo.On("GetLeaderboard", ctx, 10).Return([]*repository.ReferralLeaderboardEntry{
		{ReferrerUserID: "referrer-1", ReferralsCount: 5, BonusAwarded: 500},
		{ReferrerUserID: "referrer-2", ReferralsCount: 3, BonusAwarded: 300},
	}, nil)

	leaderboard, err := service.GetLeaderboard(ctx, 10)
	require.NoError(t, err)
	assert.Len(t, leaderboard, 2)
	assert.Equal(t, "referrer-1", leaderboard[0].ReferrerUserID)

	mockReferralRepo.AssertExpectations(t)
}
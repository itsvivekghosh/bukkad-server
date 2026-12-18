package service

import (
	"context"
	"testing"

	"github.com/bhukkad/engagement/internal/repository"
	"github.com/bhukkad/engagement/internal/service/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestLoyaltyReconciliationService_New(t *testing.T) {
	mockLoyaltyRepo := new(repository.MockLoyaltyRepository)
	mockReconRepo := new(repository.MockLoyaltyReconciliationRepository)
	mockDB := new(testutil.MockDBPool)

	service := NewLoyaltyReconciliationService(mockLoyaltyRepo, mockReconRepo, mockDB)
	require.NotNil(t, service)
}

func TestLoyaltyReconciliationService_ReconcileUser_Matched(t *testing.T) {
	mockLoyaltyRepo := new(repository.MockLoyaltyRepository)
	mockReconRepo := new(repository.MockLoyaltyReconciliationRepository)
	mockDB := new(testutil.MockDBPool)

	service := NewLoyaltyReconciliationService(mockLoyaltyRepo, mockReconRepo, mockDB)
	ctx := context.Background()

	mockLoyaltyRepo.On("GetPoints", ctx, "user-1").Return(1000, nil)
	mockDB.On("QueryRow", ctx, mock.MatchedBy(func(q string) bool { return testutil.Contains(q, "orders") }), mock.Anything).Return(&testutil.MockRow{IntVal: 800})
	mockDB.On("QueryRow", ctx, mock.MatchedBy(func(q string) bool { return testutil.Contains(q, "referral_codes") }), mock.Anything).Return(&testutil.MockRow{IntVal: 200})
	mockDB.On("QueryRow", ctx, mock.MatchedBy(func(q string) bool { return testutil.Contains(q, "loyalty_transactions") && testutil.Contains(q, "PROMOTION") }), mock.Anything).Return(&testutil.MockRow{IntVal: 0})
	mockDB.On("QueryRow", ctx, mock.MatchedBy(func(q string) bool { return testutil.Contains(q, "loyalty_transactions") && testutil.Contains(q, "REDEEM") }), mock.Anything).Return(&testutil.MockRow{IntVal: 0})
	// Expected = 800 + 200 + 0 - 0 = 1000, matches actual

	reconciliation, err := service.ReconcileUser(ctx, "user-1")
	require.NoError(t, err)
	assert.Equal(t, "MATCHED", reconciliation.Status)
	assert.Equal(t, 0, reconciliation.Difference)
	// Should not create reconciliation record for matched

	mockLoyaltyRepo.AssertExpectations(t)
	mockReconRepo.AssertExpectations(t)
}

func TestLoyaltyReconciliationService_ReconcileUser_Discrepancy(t *testing.T) {
	mockLoyaltyRepo := new(repository.MockLoyaltyRepository)
	mockReconRepo := new(repository.MockLoyaltyReconciliationRepository)
	mockDB := new(testutil.MockDBPool)

	service := NewLoyaltyReconciliationService(mockLoyaltyRepo, mockReconRepo, mockDB)
	ctx := context.Background()

	mockLoyaltyRepo.On("GetPoints", ctx, "user-1").Return(900, nil) // Actual is 900, expected is 1000
	mockDB.On("QueryRow", ctx, mock.MatchedBy(func(q string) bool { return testutil.Contains(q, "orders") }), mock.Anything).Return(&testutil.MockRow{IntVal: 800})
	mockDB.On("QueryRow", ctx, mock.MatchedBy(func(q string) bool { return testutil.Contains(q, "referral_codes") }), mock.Anything).Return(&testutil.MockRow{IntVal: 200})
	mockDB.On("QueryRow", ctx, mock.MatchedBy(func(q string) bool { return testutil.Contains(q, "loyalty_transactions") && testutil.Contains(q, "PROMOTION") }), mock.Anything).Return(&testutil.MockRow{IntVal: 0})
	mockDB.On("QueryRow", ctx, mock.MatchedBy(func(q string) bool { return testutil.Contains(q, "loyalty_transactions") && testutil.Contains(q, "REDEEM") }), mock.Anything).Return(&testutil.MockRow{IntVal: 0})
	// Expected = 1000, actual = 900, diff = 100

	mockReconRepo.On("Create", ctx, mock.MatchedBy(func(lr *repository.LoyaltyReconciliation) bool {
		return lr.UserID == "user-1" && lr.Difference == 100 && lr.Status == "DISCREPANCY"
	})).Return(nil)

	reconciliation, err := service.ReconcileUser(ctx, "user-1")
	require.NoError(t, err)
	assert.Equal(t, "DISCREPANCY", reconciliation.Status)
	assert.Equal(t, 100, reconciliation.Difference)

	mockLoyaltyRepo.AssertExpectations(t)
	mockReconRepo.AssertExpectations(t)
}

func TestLoyaltyReconciliationService_ReconcileUser_NoLoyaltyRecord(t *testing.T) {
	mockLoyaltyRepo := new(repository.MockLoyaltyRepository)
	mockReconRepo := new(repository.MockLoyaltyReconciliationRepository)
	mockDB := new(testutil.MockDBPool)

	service := NewLoyaltyReconciliationService(mockLoyaltyRepo, mockReconRepo, mockDB)
	ctx := context.Background()

	mockLoyaltyRepo.On("GetPoints", ctx, "user-1").Return(0, assert.AnError) // No record
	mockDB.On("QueryRow", ctx, mock.MatchedBy(func(q string) bool { return testutil.Contains(q, "orders") }), mock.Anything).Return(&testutil.MockRow{IntVal: 500})
	mockDB.On("QueryRow", ctx, mock.MatchedBy(func(q string) bool { return testutil.Contains(q, "referral_codes") }), mock.Anything).Return(&testutil.MockRow{IntVal: 0})
	mockDB.On("QueryRow", ctx, mock.MatchedBy(func(q string) bool { return testutil.Contains(q, "loyalty_transactions") && testutil.Contains(q, "PROMOTION") }), mock.Anything).Return(&testutil.MockRow{IntVal: 0})
	mockDB.On("QueryRow", ctx, mock.MatchedBy(func(q string) bool { return testutil.Contains(q, "loyalty_transactions") && testutil.Contains(q, "REDEEM") }), mock.Anything).Return(&testutil.MockRow{IntVal: 0})
	// Expected = 500, actual = 0

	mockReconRepo.On("Create", ctx, mock.MatchedBy(func(lr *repository.LoyaltyReconciliation) bool {
		return lr.UserID == "user-1" && lr.ExpectedPoints == 500 && lr.ActualPoints == 0
	})).Return(nil)

	reconciliation, err := service.ReconcileUser(ctx, "user-1")
	require.NoError(t, err)
	assert.Equal(t, "DISCREPANCY", reconciliation.Status)
	assert.Equal(t, 500, reconciliation.Difference)

	mockLoyaltyRepo.AssertExpectations(t)
	mockReconRepo.AssertExpectations(t)
}

func TestLoyaltyReconciliationService_ReconcileUser_DBError(t *testing.T) {
	mockLoyaltyRepo := new(repository.MockLoyaltyRepository)
	mockReconRepo := new(repository.MockLoyaltyReconciliationRepository)
	mockDB := new(testutil.MockDBPool)

	service := NewLoyaltyReconciliationService(mockLoyaltyRepo, mockReconRepo, mockDB)
	ctx := context.Background()

	mockLoyaltyRepo.On("GetPoints", ctx, "user-1").Return(1000, nil)
	mockDB.On("QueryRow", ctx, mock.Anything, mock.Anything).Return(&testutil.MockRow{Err: assert.AnError})

	_, err := service.ReconcileUser(ctx, "user-1")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to calculate expected points")

	mockLoyaltyRepo.AssertExpectations(t)
}
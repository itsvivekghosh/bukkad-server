package service

import (
	"context"
	"fmt"
	"time"

	"github.com/bhukkad/engagement/internal/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type LoyaltyReconciliationService struct {
	loyaltyRepo      *repository.LoyaltyRepository
	reconciliationRepo *repository.LoyaltyReconciliationRepository
	db               *pgxpool.Pool
}

func NewLoyaltyReconciliationService(
	loyaltyRepo *repository.LoyaltyRepository,
	reconciliationRepo *repository.LoyaltyReconciliationRepository,
	db *pgxpool.Pool,
) *LoyaltyReconciliationService {
	return &LoyaltyReconciliationService{
		loyaltyRepo:        loyaltyRepo,
		reconciliationRepo: reconciliationRepo,
		db:                 db,
	}
}

func (lrs *LoyaltyReconciliationService) ReconcileUser(ctx context.Context, userID string) (*repository.LoyaltyReconciliation, error) {
	// Get current points from loyalty table
	currentPoints, err := lrs.loyaltyRepo.GetPoints(ctx, userID)
	if err != nil {
		// No loyalty record, create one with 0 points
		currentPoints = 0
	}
	
	// Calculate expected points from order history, referrals, etc.
	expectedPoints, err := lrs.calculateExpectedPoints(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate expected points: %w", err)
	}
	
	difference := expectedPoints - currentPoints
	status := "MATCHED"
	if difference != 0 {
		status = "DISCREPANCY"
	}
	
	reconciliation := &repository.LoyaltyReconciliation{
		ID:             uuid.New().String(),
		UserID:         userID,
		ExpectedPoints: expectedPoints,
		ActualPoints:   currentPoints,
		Difference:     difference,
		Status:         status,
		CreatedAt:      time.Now(),
	}
	
	if difference != 0 {
		// Store discrepancy for review
		err = lrs.reconciliationRepo.Create(ctx, reconciliation)
		if err != nil {
			return nil, fmt.Errorf("failed to store reconciliation: %w", err)
		}
	}
	
	return reconciliation, nil
}

func (lrs *LoyaltyReconciliationService) calculateExpectedPoints(ctx context.Context, userID string) (int, error) {
	var totalPoints int
	
	// Points from orders (1 point per 1 currency unit spent)
	err := lrs.db.QueryRow(ctx, `
		SELECT COALESCE(SUM(total_amount), 0) FROM orders 
		WHERE user_id = $1 AND status IN ('DELIVERED', 'COMPLETED')`, userID).Scan(&totalPoints)
	if err != nil {
		return 0, err
	}
	
	// Points from referrals (100 points per successful referral)
	var referralPoints int
	err = lrs.db.QueryRow(ctx, `
		SELECT COALESCE(SUM(bonus_earned), 0) FROM referral_codes WHERE user_id = $1`, userID).Scan(&referralPoints)
	if err != nil {
		referralPoints = 0
	}
	
	// Points from promotions/campaigns
	var promoPoints int
	err = lrs.db.QueryRow(ctx, `
		SELECT COALESCE(SUM(points), 0) FROM loyalty_transactions 
		WHERE user_id = $1 AND type IN ('PROMOTION', 'BONUS', 'CAMPAIGN')`, userID).Scan(&promoPoints)
	if err != nil {
		promoPoints = 0
	}
	
	// Subtract redeemed points
	var redeemedPoints int
	err = lrs.db.QueryRow(ctx, `
		SELECT COALESCE(SUM(points), 0) FROM loyalty_transactions 
		WHERE user_id = $1 AND type = 'REDEEM'`, userID).Scan(&redeemedPoints)
	if err != nil {
		redeemedPoints = 0
	}
	
	expectedPoints := totalPoints + referralPoints + promoPoints - redeemedPoints
	if expectedPoints < 0 {
		expectedPoints = 0
	}
	
	return expectedPoints, nil
}

func (lrs *LoyaltyReconciliationService) ReconcileAll(ctx context.Context, batchSize int) (int, error) {
	// Get all users with loyalty points
	rows, err := lrs.db.Query(ctx, `SELECT user_id FROM loyalty_points LIMIT $1`, batchSize)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	
	reconciled := 0
	for rows.Next() {
		var userID string
		if err := rows.Scan(&userID); err != nil {
			continue
		}
		
		_, err := lrs.ReconcileUser(ctx, userID)
		if err == nil {
			reconciled++
		}
	}
	
	return reconciled, nil
}

func (lrs *LoyaltyReconciliationService) GetDiscrepancies(ctx context.Context, limit int) ([]*repository.LoyaltyReconciliation, error) {
	return lrs.reconciliationRepo.GetByStatus(ctx, "DISCREPANCY", limit)
}

func (lrs *LoyaltyReconciliationService) ResolveDiscrepancy(ctx context.Context, reconciliationID string, action string) error {
	rec, err := lrs.reconciliationRepo.GetByID(ctx, reconciliationID)
	if err != nil {
		return err
	}
	
	switch action {
	case "ADJUST_TO_EXPECTED":
		err = lrs.loyaltyRepo.SetPoints(ctx, rec.UserID, rec.ExpectedPoints)
	case "ADJUST_TO_ACTUAL":
		// Keep actual points, just mark as resolved
		err = nil
	case "IGNORE":
		err = nil
	default:
		return fmt.Errorf("invalid action: %s", action)
	}
	
	if err != nil {
		return err
	}
	
	now := time.Now()
	return lrs.reconciliationRepo.UpdateStatus(ctx, reconciliationID, "RESOLVED", &now)
}
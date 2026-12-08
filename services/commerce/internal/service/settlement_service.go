package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/bhukkad/commerce/internal/entity"
	"github.com/bhukkad/commerce/internal/repository"
)

// ---- Settlement Service ----

type SettlementService struct {
	runRepo           repository.SettlementRunRepository
	settlementRepo    repository.RestaurantSettlementRepository
	commissionService *entity.CommissionTierService
}

func NewSettlementService(
	runRepo repository.SettlementRunRepository,
	settlementRepo repository.RestaurantSettlementRepository,
) *SettlementService {
	return &SettlementService{
		runRepo:           runRepo,
		settlementRepo:    settlementRepo,
		commissionService: entity.NewCommissionTierService(),
	}
}

type RunSettlementRequest struct {
	RunDate    string   `json:"run_date"`
	RestaurantID int64   `json:"restaurant_id"`
	OrderCount int      `json:"order_count"`
	GrossAmount float64 `json:"gross_amount"`
}

type SettlementResult struct {
	Run        *entity.SettlementRun     `json:"run"`
	Settlement *entity.RestaurantSettlement `json:"settlement"`
}

func (s *SettlementService) Run(ctx context.Context, req RunSettlementRequest) (*SettlementResult, error) {
	if req.OrderCount < 0 || req.GrossAmount < 0 {
		return nil, errors.New("invalid settlement inputs")
	}
	run := &entity.SettlementRun{
		RunDate:   req.RunDate,
		Status:    "RUNNING",
		TotalAmount: 0,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := s.runRepo.Create(ctx, run); err != nil {
		return nil, fmt.Errorf("failed to create settlement run: %w", err)
	}

	commissionPct := s.commissionService.CommissionFor(req.OrderCount)
	commission := roundToTwoDecimals(req.GrossAmount * commissionPct / 100.0)
	settlement := &entity.RestaurantSettlement{
		SettlementRunID: run.ID,
		RestaurantID:    req.RestaurantID,
		OrderCount:      req.OrderCount,
		GrossAmount:     req.GrossAmount,
		Commission:      commission,
		NetAmount:       roundToTwoDecimals(req.GrossAmount - commission),
		Status:          "PENDING",
	}
	if err := s.settlementRepo.Create(ctx, settlement); err != nil {
		return nil, fmt.Errorf("failed to create restaurant settlement: %w", err)
	}

	run.TotalAmount = settlement.NetAmount
	run.Status = "COMPLETED"
	run.UpdatedAt = time.Now()
	if err := s.runRepo.Update(ctx, run); err != nil {
		return nil, fmt.Errorf("failed to update settlement run: %w", err)
	}

	return &SettlementResult{Run: run, Settlement: settlement}, nil
}

// GetRun returns a settlement run by ID.
func (s *SettlementService) GetRun(ctx context.Context, id int64) (*entity.SettlementRun, error) {
	return s.runRepo.FindByID(ctx, id)
}

// ListRuns returns settlement runs within a date range.
func (s *SettlementService) ListRuns(ctx context.Context, from, to string) ([]*entity.SettlementRun, error) {
	return s.runRepo.FindByDateRange(ctx, from, to)
}

// ListRunsByStatus returns settlement runs by status.
func (s *SettlementService) ListRunsByStatus(ctx context.Context, status string) ([]*entity.SettlementRun, error) {
	return s.runRepo.FindByStatus(ctx, status)
}

// CancelRun cancels a settlement run.
func (s *SettlementService) CancelRun(ctx context.Context, id int64) error {
	run, err := s.runRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if run.Status != "RUNNING" && run.Status != "PENDING" {
		return errors.New("can only cancel running or pending runs")
	}
	run.Status = "CANCELLED"
	return s.runRepo.Update(ctx, run)
}

// GetSettlement returns a restaurant settlement by ID.
func (s *SettlementService) GetSettlement(ctx context.Context, id int64) (*entity.RestaurantSettlement, error) {
	return s.settlementRepo.FindByID(ctx, id)
}

// ListSettlementsByRun returns all settlements for a settlement run.
func (s *SettlementService) ListSettlementsByRun(ctx context.Context, runID int64) ([]*entity.RestaurantSettlement, error) {
	return s.settlementRepo.FindByRunID(ctx, runID)
}

// ListSettlementsByRestaurant returns settlements for a restaurant.
func (s *SettlementService) ListSettlementsByRestaurant(ctx context.Context, restaurantID int64, offset, limit int) ([]*entity.RestaurantSettlement, error) {
	return s.settlementRepo.FindByRestaurantID(ctx, restaurantID, offset, limit)
}

// ListSettlementsByDateRange returns settlements within a date range.
func (s *SettlementService) ListSettlementsByDateRange(ctx context.Context, from, to string) ([]*entity.RestaurantSettlement, error) {
	return s.settlementRepo.FindByDateRange(ctx, from, to)
}

// UpdateSettlementStatus updates the status of a restaurant settlement.
func (s *SettlementService) UpdateSettlementStatus(ctx context.Context, id int64, status string) error {
	settlement, err := s.settlementRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	settlement.Status = status
	return s.settlementRepo.Update(ctx, settlement)
}

// GetSettlementSummary returns a summary of settlements for a run.
func (s *SettlementService) GetSettlementSummary(ctx context.Context, runID int64) (map[string]interface{}, error) {
	settlements, err := s.settlementRepo.FindByRunID(ctx, runID)
	if err != nil {
		return nil, err
	}
	totalGross := 0.0
	totalCommission := 0.0
	totalNet := 0.0
	for _, s := range settlements {
		totalGross += s.GrossAmount
		totalCommission += s.Commission
		totalNet += s.NetAmount
	}
	return map[string]interface{}{
		"total_gross":     totalGross,
		"total_commission": totalCommission,
		"total_net":        totalNet,
		"restaurant_count": len(settlements),
	}, nil
}
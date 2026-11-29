package service

import (
	"context"
	"errors"

	"com.bhukkad/admin/internal/entity"
	"com.bhukkad/admin/internal/repository"
)

// AdminQueryService handles admin query business logic.
type AdminQueryService struct {
	repo repository.AdminQueryRepository
}

// NewAdminQueryService creates a new AdminQueryService.
func NewAdminQueryService(repo repository.AdminQueryRepository) *AdminQueryService {
	return &AdminQueryService{repo: repo}
}

// AuditTrail returns audit events for a given entity.
func (s *AdminQueryService) AuditTrail(ctx context.Context, entityType string, entityID int64) ([]*entity.AuditEvent, error) {
	if entityType == "" {
		return nil, errors.New("entity type is required")
	}
	return s.repo.AuditTrail(ctx, entityType, entityID)
}

// FraudAlerts returns fraud alerts, optionally filtered by status.
func (s *AdminQueryService) FraudAlerts(ctx context.Context, status *string) ([]*entity.FraudEvent, error) {
	return s.repo.FraudAlerts(ctx, status)
}

// FlagFraud flags a customer for fraud.
func (s *AdminQueryService) FlagFraud(ctx context.Context, customerID int64, rule, severity string) (*entity.FraudEvent, error) {
	if customerID <= 0 {
		return nil, errors.New("customer ID is required")
	}
	if rule == "" {
		return nil, errors.New("rule is required")
	}
	if severity == "" {
		severity = "HIGH"
	}
	return s.repo.FlagFraud(ctx, customerID, rule, severity)
}

// RestaurantStats returns restaurant order statistics.
func (s *AdminQueryService) RestaurantStats(ctx context.Context) ([]*entity.RestaurantOrderStat, error) {
	return s.repo.RestaurantStats(ctx)
}

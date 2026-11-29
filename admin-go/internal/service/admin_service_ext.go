package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/bhukkad/admin-go/internal/model"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (s *AdminService) invalidateConfigCache(key string) {
	s.configCacheMu.Lock()
	delete(s.configCache, key)
	s.configCacheMu.Unlock()
}

// ListAdminUsers returns a filtered, paginated list of admin users.
func (s *AdminService) ListAdminUsers(ctx context.Context, filter model.AdminUserFilter) ([]*model.AdminUser, int64, error) {
	return s.adminRepo.ListAdminUsers(ctx, filter)
}

// SetConfigValue creates or updates a system config key and refreshes the
// in-memory cache. Every mutation is audit logged.
func (s *AdminService) SetConfigValue(ctx context.Context, adminID uuid.UUID, key, value, configType, category, description string, isPublic, isEditable bool) (*model.SystemConfig, error) {
	existing, err := s.configRepo.GetConfig(ctx, key)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}

	now := time.Now().UTC()
	if existing == nil {
		cfg := &model.SystemConfig{
			ID:          uuid.New(),
			Key:         key,
			Value:       value,
			Type:        configType,
			Category:    category,
			Description: description,
			IsPublic:    isPublic,
			IsEditable:  isEditable,
			CreatedAt:   now,
			UpdatedAt:   now,
		}
		if err := s.configRepo.CreateConfig(ctx, cfg); err != nil {
			return nil, err
		}
		s.invalidateConfigCache(key)
		s.publishAuditLog(ctx, adminID, model.AuditActionCreate, "system_config", key, nil, map[string]interface{}{
			"key":   key,
			"value": value,
		})
		return cfg, nil
	}

	oldValue := existing.Value
	existing.Value = value
	if configType != "" {
		existing.Type = configType
	}
	if category != "" {
		existing.Category = category
	}
	if description != "" {
		existing.Description = description
	}
	existing.IsPublic = isPublic
	existing.IsEditable = isEditable
	existing.UpdatedAt = now

	if err := s.configRepo.UpdateConfig(ctx, existing); err != nil {
		return nil, err
	}
	s.invalidateConfigCache(key)
	s.publishAuditLog(ctx, adminID, model.AuditActionUpdate, "system_config", key, map[string]interface{}{
		"value": oldValue,
	}, map[string]interface{}{
		"value": value,
	})
	return existing, nil
}

// EvaluateFeatureFlag resolves a feature flag for the given subject using
// targeting rules and percentage rollout.
func (s *AdminService) EvaluateFeatureFlag(ctx context.Context, key string, userID *uuid.UUID, role, email string) (bool, error) {
	flag, err := s.featureFlagRepo.GetFeatureFlag(ctx, key)
	if err != nil {
		return false, err
	}
	if flag == nil {
		return false, nil
	}
	return EvaluateFeatureFlag(flag, userID, role, email), nil
}

// GetSystemHealthSummary aggregates the latest system health samples.
func (s *AdminService) GetSystemHealthSummary(ctx context.Context) (*model.SystemHealthSummary, error) {
	samples, err := s.analyticsRepo.GetSystemHealth(ctx)
	if err != nil {
		return nil, err
	}
	return AggregateSystemHealth(samples), nil
}

// GetRestaurantPerformances returns paginated restaurant performance records.
func (s *AdminService) GetRestaurantPerformances(ctx context.Context, filter model.RestaurantPerformanceFilter) ([]*model.RestaurantPerformance, int64, error) {
	return s.analyticsRepo.GetRestaurantPerformances(ctx, filter)
}

// GetRevenueSummary returns a revenue roll-up with derived metrics for the
// inclusive [from, to] window.
func (s *AdminService) GetRevenueSummary(ctx context.Context, from, to time.Time) (*model.RevenueAggregate, error) {
	agg, err := s.analyticsRepo.GetRevenueAggregate(ctx, from, to)
	if err != nil {
		return nil, err
	}
	return AggregateRevenue(agg), nil
}

// ReviewRestaurantModeration records an approve/reject/suspend decision,
// stamping the reviewer and review time and auditing the change.
func (s *AdminService) ReviewRestaurantModeration(ctx context.Context, adminID, restaurantID uuid.UUID, status, reason, notes string) (*model.RestaurantModeration, error) {
	switch status {
	case model.ModerationStatusApproved, model.ModerationStatusRejected, model.ModerationStatusSuspended:
	default:
		return nil, fmt.Errorf("invalid moderation status: %s", status)
	}

	existing, err := s.moderationRepo.GetRestaurantModeration(ctx, restaurantID)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	if existing == nil {
		mod := &model.RestaurantModeration{
			ID:           uuid.New(),
			RestaurantID: restaurantID,
			Status:       status,
			Reason:       reason,
			ModeratorID:  adminID,
			ReviewedAt:   &now,
			Notes:        notes,
			CreatedAt:    now,
			UpdatedAt:    now,
		}
		if err := s.moderationRepo.CreateRestaurantModeration(ctx, mod); err != nil {
			return nil, err
		}
		s.publishAuditLog(ctx, adminID, model.AuditActionCreate, "restaurant_moderation", restaurantID.String(), nil, map[string]interface{}{
			"status": status,
		})
		return mod, nil
	}

	oldStatus := existing.Status
	existing.Status = status
	existing.Reason = reason
	existing.ModeratorID = adminID
	existing.ReviewedAt = &now
	existing.Notes = notes
	existing.UpdatedAt = now

	if err := s.moderationRepo.UpdateRestaurantModeration(ctx, existing); err != nil {
		return nil, err
	}
	s.publishAuditLog(ctx, adminID, model.AuditActionUpdate, "restaurant_moderation", restaurantID.String(), map[string]interface{}{
		"status": oldStatus,
	}, map[string]interface{}{
		"status": status,
	})
	return existing, nil
}

// ApplyUserModeration records a warn/suspend/ban/delete action against a user.
func (s *AdminService) ApplyUserModeration(ctx context.Context, adminID, userID uuid.UUID, action, reason string, expiresAt *time.Time) (*model.UserModeration, error) {
	switch action {
	case model.ModerationActionWarn, model.ModerationActionSuspend, model.ModerationActionBan, model.ModerationActionDelete:
	default:
		return nil, fmt.Errorf("invalid moderation action: %s", action)
	}

	now := time.Now().UTC()
	mod := &model.UserModeration{
		ID:          uuid.New(),
		UserID:      userID,
		Action:      action,
		Reason:      reason,
		ModeratorID: adminID,
		ExpiresAt:   expiresAt,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.moderationRepo.CreateUserModeration(ctx, mod); err != nil {
		return nil, err
	}
	s.publishAuditLog(ctx, adminID, model.AuditActionCreate, "user_moderation", userID.String(), nil, map[string]interface{}{
		"action": action,
		"reason": reason,
	})
	return mod, nil
}

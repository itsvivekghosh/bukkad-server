package service

import (
	"context"
	"fmt"
	"time"

	"github.com/bhukkad/admin/internal/model"
	"github.com/bhukkad/admin/internal/repository"
	"github.com/bhukkad/platform/database"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type DataRetentionService struct {
	db            *database.Pool
	gdprRepo      *repository.GDPRRepository
	logger        *zap.Logger
}

func NewDataRetentionService(
	db *database.Pool,
	gdprRepo *repository.GDPRRepository,
	logger *zap.Logger,
) *DataRetentionService {
	return &DataRetentionService{
		db:       db,
		gdprRepo: gdprRepo,
		logger:   logger,
	}
}

func (s *DataRetentionService) CreateRetentionPolicy(ctx context.Context, policy *model.GDPRRetentionPolicy) error {
	policy.ID = uuid.New()
	policy.CreatedAt = time.Now()
	policy.UpdatedAt = time.Now()
	return s.gdprRepo.CreateRetentionPolicy(ctx, policy)
}

func (s *DataRetentionService) GetRetentionPolicy(ctx context.Context, id uuid.UUID) (*model.GDPRRetentionPolicy, error) {
	return s.gdprRepo.GetRetentionPolicy(ctx, id)
}

func (s *DataRetentionService) ListRetentionPolicies(ctx context.Context, filter model.DataRetentionPolicyFilter) ([]*model.GDPRRetentionPolicy, int64, error) {
	return s.gdprRepo.ListRetentionPolicies(ctx, filter)
}

func (s *DataRetentionService) UpdateRetentionPolicy(ctx context.Context, policy *model.GDPRRetentionPolicy) error {
	policy.UpdatedAt = time.Now()
	return s.gdprRepo.UpdateRetentionPolicy(ctx, policy)
}

func (s *DataRetentionService) DeleteRetentionPolicy(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM gdpr_retention_policies WHERE id = $1`
	_, err := s.db.Exec(ctx, query, id)
	return err
}

func (s *DataRetentionService) ApplyRetentionPolicies(ctx context.Context) error {
	policies, _, err := s.gdprRepo.ListRetentionPolicies(ctx, model.DataRetentionPolicyFilter{
		IsActive: boolPtr(true),
		Page:     1,
		PageSize: 100,
	})
	if err != nil {
		return err
	}

	for _, policy := range policies {
		if err := s.applyPolicy(ctx, policy); err != nil {
			s.logger.Warn("failed to apply retention policy", zap.Error(err), zap.String("policy_id", policy.ID.String()))
		}
	}
	return nil
}

func (s *DataRetentionService) applyPolicy(ctx context.Context, policy *model.GDPRRetentionPolicy) error {
	cutoff := time.Now().AddDate(0, 0, -policy.RetentionDays)

	var query string
	switch policy.EntityType {
	case "orders":
		query = `DELETE FROM orders WHERE created_at < $1 AND status IN ('completed', 'cancelled', 'refunded')`
	case "reviews":
		query = `DELETE FROM reviews WHERE created_at < $1`
	case "analytics_events":
		query = `DELETE FROM analytics_events WHERE created_at < $1`
	case "audit_logs":
		query = `DELETE FROM audit_logs WHERE created_at < $1`
	case "support_tickets":
		query = `DELETE FROM support_tickets WHERE created_at < $1 AND status IN ('resolved', 'closed')`
	case "disputes":
		query = `DELETE FROM disputes WHERE created_at < $1 AND status IN ('resolved', 'closed')`
	case "gdpr_requests":
		query = `DELETE FROM gdpr_requests WHERE created_at < $1 AND status IN ('completed', 'rejected', 'expired')`
	case "data_export_jobs":
		query = `DELETE FROM data_export_jobs WHERE created_at < $1 AND status IN ('completed', 'failed')`
	default:
		return fmt.Errorf("unknown entity type: %s", policy.EntityType)
	}

	result, err := s.db.Exec(ctx, query, cutoff)
	if err != nil {
		return err
	}

	rowsAffected := result.RowsAffected()
	s.logger.Info("applied retention policy",
		zap.String("policy_id", policy.ID.String()),
		zap.String("entity_type", policy.EntityType),
		zap.Int64("rows_deleted", rowsAffected),
		zap.Time("cutoff", cutoff),
	)
	return nil
}

func (s *DataRetentionService) GetRetentionStats(ctx context.Context) ([]*model.RetentionStats, error) {
	query := `
		SELECT 
			entity_type,
			COUNT(*) as total_records,
			MIN(created_at) as oldest_record,
			MAX(created_at) as newest_record
		FROM (
			SELECT 'orders' as entity_type, created_at FROM orders
			UNION ALL
			SELECT 'reviews', created_at FROM reviews
			UNION ALL
			SELECT 'analytics_events', created_at FROM analytics_events
			UNION ALL
			SELECT 'audit_logs', created_at FROM audit_logs
			UNION ALL
			SELECT 'support_tickets', created_at FROM support_tickets
			UNION ALL
			SELECT 'disputes', created_at FROM disputes
		) t
		GROUP BY entity_type
	`

	rows, err := s.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stats []*model.RetentionStats
	for rows.Next() {
		var s model.RetentionStats
		if err := rows.Scan(&s.EntityType, &s.TotalRecords, &s.OldestRecord, &s.NewestRecord); err != nil {
			return nil, err
		}
		stats = append(stats, &s)
	}
	return stats, rows.Err()
}

func boolPtr(b bool) *bool {
	return &b
}

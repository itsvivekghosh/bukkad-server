package service

import (
	"context"
	"fmt"
	"time"

	"github.com/bhukkad/admin/internal/model"
	"github.com/bhukkad/admin/internal/repository"
	"github.com/bhukkad/platform/database"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

type TenantMeteringService struct {
	db               *database.Pool
	meteringRepo     *repository.TenantMeteringRepository
	redisClient      *redis.Client
	logger           *zap.Logger
}

func NewTenantMeteringService(
	db *database.Pool,
	meteringRepo *repository.TenantMeteringRepository,
	redisClient *redis.Client,
	logger *zap.Logger,
) *TenantMeteringService {
	return &TenantMeteringService{
		db:           db,
		meteringRepo: meteringRepo,
		redisClient:  redisClient,
		logger:       logger,
	}
}

func (s *TenantMeteringService) RecordMeteringEvent(ctx context.Context, req *model.TenantMeteringRecordRequest) error {
	record := &model.TenantMeteringRecord{
		ID:        uuid.New(),
		TenantID:  req.TenantID,
		Metric:    req.Metric,
		Count:     req.Count,
		Timestamp: time.Now(),
		CreatedAt: time.Now(),
	}

	if err := s.meteringRepo.CreateMeteringRecord(ctx, record); err != nil {
		return err
	}

	if s.redisClient != nil {
		s.incrementRedisCounter(ctx, req.TenantID, req.Metric, req.Count)
	}

	return nil
}

func (s *TenantMeteringService) GetMeteringRecord(ctx context.Context, id uuid.UUID) (*model.TenantMeteringRecord, error) {
	return s.meteringRepo.GetMeteringRecord(ctx, id)
}

func (s *TenantMeteringService) ListMeteringRecords(ctx context.Context, filter model.TenantMeteringFilter) ([]*model.TenantMeteringRecord, int64, error) {
	return s.meteringRepo.ListMeteringRecords(ctx, filter)
}

func (s *TenantMeteringService) CheckAndConsumeQuota(ctx context.Context, req *model.TenantQuotaCheckRequest) (*model.TenantQuotaCheckResponse, error) {
	if s.redisClient == nil {
		return s.meteringRepo.CheckAndConsumeQuota(ctx, req)
	}

	key := s.quotaKey(req.TenantID, req.Metric)
	windowSec := req.WindowMs / 1000

	current, err := s.redisClient.Get(ctx, key).Int64()
	if err == redis.Nil {
		current = 0
	} else if err != nil {
		return nil, err
	}

	// Default to consuming 1 unit
	consumeCount := int64(1)
	remaining := req.Limit - current
	allowed := remaining >= consumeCount

	if allowed {
		pipe := s.redisClient.Pipeline()
		pipe.IncrBy(ctx, key, consumeCount)
		pipe.Expire(ctx, key, time.Duration(windowSec)*time.Second)
		_, err = pipe.Exec(ctx)
		if err != nil {
			return nil, err
		}
		current += consumeCount
		remaining -= consumeCount
	}

	resetAt := time.Now().Add(time.Duration(windowSec) * time.Second).UnixMilli()

	return &model.TenantQuotaCheckResponse{
		Allowed:   allowed,
		Current:   current,
		Limit:     req.Limit,
		Remaining: remaining,
		WindowMs:  req.WindowMs,
		ResetAt:   resetAt,
	}, nil
}

func (s *TenantMeteringService) GetTenantUsage(ctx context.Context, tenantID uuid.UUID, metric model.MeteringMetric, window time.Duration) (int64, error) {
	if s.redisClient != nil {
		key := s.quotaKey(tenantID, metric)
		val, err := s.redisClient.Get(ctx, key).Int64()
		if err == redis.Nil {
			return 0, nil
		}
		if err != nil {
			return 0, err
		}
		return val, nil
	}

	since := time.Now().Add(-window)
	filter := model.TenantMeteringFilter{
		TenantID: &tenantID,
		Metric:   &metric,
	}
	records, _, err := s.meteringRepo.ListMeteringRecords(ctx, filter)
	if err != nil {
		return 0, err
	}

	var total int64
	for _, r := range records {
		if r.Timestamp.After(since) {
			total += r.Count
		}
	}
	return total, nil
}

func (s *TenantMeteringService) GetAggregatedUsage(ctx context.Context, tenantID uuid.UUID, window time.Duration) (map[model.MeteringMetric]int64, error) {
	metrics := []model.MeteringMetric{
		model.MeteringMetricAPICalls,
		model.MeteringMetricOrders,
		model.MeteringMetricRevenue,
	}

	usage := make(map[model.MeteringMetric]int64)
	for _, metric := range metrics {
		count, err := s.GetTenantUsage(ctx, tenantID, metric, window)
		if err != nil {
			return nil, err
		}
		usage[metric] = count
	}
	return usage, nil
}

func (s *TenantMeteringService) quotaKey(tenantID uuid.UUID, metric model.MeteringMetric) string {
	return fmt.Sprintf("tenant_metering:%s:%s", tenantID.String(), metric)
}

func (s *TenantMeteringService) incrementRedisCounter(ctx context.Context, tenantID uuid.UUID, metric model.MeteringMetric, count int64) {
	key := s.quotaKey(tenantID, metric)
	s.redisClient.IncrBy(ctx, key, count)
	s.redisClient.Expire(ctx, key, 24*time.Hour)
}

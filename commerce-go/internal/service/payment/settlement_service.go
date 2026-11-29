package payment

import (
	"context"
	"fmt"
	"time"

	payment_domain "github.com/bhukkad/commerce-go/internal/domain/payment"
	payment_repo "github.com/bhukkad/commerce-go/internal/repository/payment"
	"github.com/bhukkad/commerce-go/pkg/kafka"
	"github.com/bhukkad/commerce-go/pkg/redis"
	"github.com/shopspring/decimal"
)

type SettlementService struct {
	repo  *payment_repo.Repository
	kafka *kafka.Producer
	redis *redis.Client
}

func NewSettlementService(repo *payment_repo.Repository, kafkaProducer *kafka.Producer, redisClient *redis.Client) *SettlementService {
	return &SettlementService{repo: repo, kafka: kafkaProducer, redis: redisClient}
}

func (s *SettlementService) CreateRun(ctx context.Context, runDate time.Time) (*payment_domain.SettlementRun, error) {
	run := &payment_domain.SettlementRun{
		RunDate:  runDate,
		Status:   "PENDING",
		TotalAmount: decimal.Zero,
	}
	return s.repo.CreateSettlementRun(ctx, run)
}

func (s *SettlementService) GetRun(ctx context.Context, id int64) (*payment_domain.SettlementRun, error) {
	return s.repo.GetSettlementRun(ctx, id)
}

func (s *SettlementService) ListRuns(ctx context.Context, limit, offset int) ([]*payment_domain.SettlementRun, error) {
	return s.repo.ListSettlementRuns(ctx, limit, offset)
}

func (s *SettlementService) ProcessRun(ctx context.Context, runID int64) error {
	run, err := s.repo.GetSettlementRun(ctx, runID)
	if err != nil {
		return err
	}
	if run == nil {
		return fmt.Errorf("settlement run not found")
	}

	run.Status = "PROCESSING"
	if err := s.repo.UpdateSettlementRun(ctx, run); err != nil {
		return err
	}

	run.Status = "COMPLETED"
	run.TotalAmount = decimal.Zero
	return s.repo.UpdateSettlementRun(ctx, run)
}

func (s *SettlementService) CreateRestaurantSettlement(ctx context.Context, settlement *payment_domain.RestaurantSettlement) (*payment_domain.RestaurantSettlement, error) {
	return s.repo.CreateRestaurantSettlement(ctx, settlement)
}

func (s *SettlementService) GetRestaurantSettlements(ctx context.Context, runID int64) ([]*payment_domain.RestaurantSettlement, error) {
	return s.repo.GetRestaurantSettlements(ctx, runID)
}

func (s *SettlementService) ListSettlementRuns(ctx context.Context, limit, offset int) ([]*payment_domain.SettlementRun, error) {
	return s.repo.ListSettlementRuns(ctx, limit, offset)
}

func (s *SettlementService) GetSettlementRun(ctx context.Context, id int64) (*payment_domain.SettlementRun, error) {
	return s.repo.GetSettlementRun(ctx, id)
}

func (s *SettlementService) ProcessSettlementRun(ctx context.Context, runID int64) error {
	run, err := s.repo.GetSettlementRun(ctx, runID)
	if err != nil {
		return err
	}
	if run == nil {
		return fmt.Errorf("settlement run not found")
	}

	run.Status = "PROCESSING"
	if err := s.repo.UpdateSettlementRun(ctx, run); err != nil {
		return err
	}

	run.Status = "COMPLETED"
	run.TotalAmount = decimal.Zero
	return s.repo.UpdateSettlementRun(ctx, run)
}
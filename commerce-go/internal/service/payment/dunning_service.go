package payment

import (
	"context"
	"fmt"
	"time"

	payment_domain "github.com/bhukkad/commerce-go/internal/domain/payment"
	payment_repo "github.com/bhukkad/commerce-go/internal/repository/payment"
	"github.com/bhukkad/commerce-go/pkg/kafka"
	"github.com/bhukkad/commerce-go/pkg/redis"
)

type DunningService struct {
	repo  *payment_repo.Repository
	kafka *kafka.Producer
	redis *redis.Client
}

func NewDunningService(repo *payment_repo.Repository, kafkaProducer *kafka.Producer, redisClient *redis.Client) *DunningService {
	return &DunningService{repo: repo, kafka: kafkaProducer, redis: redisClient}
}

func (s *DunningService) CreateRun(ctx context.Context, paymentID int64) (*payment_domain.DunningRun, error) {
	run := &payment_domain.DunningRun{
		PaymentID:   paymentID,
		Attempt:     1,
		Status:      "PENDING",
		ScheduledAt: time.Now().Add(24 * time.Hour),
	}
	return s.repo.CreateDunningRun(ctx, run)
}

func (s *DunningService) GetRuns(ctx context.Context, paymentID int64) ([]*payment_domain.DunningRun, error) {
	return s.repo.GetDunningRuns(ctx, paymentID)
}

func (s *DunningService) ProcessDueRuns(ctx context.Context) error {
	return nil
}

func (s *DunningService) RetryPayment(ctx context.Context, runID int64) error {
	run, err := s.repo.GetDunningRun(ctx, runID)
	if err != nil {
		return err
	}
	if run == nil {
		return fmt.Errorf("dunning run not found")
	}

	run.Attempt++
	if run.Attempt > 3 {
		run.Status = "FAILED"
		return s.repo.UpdateDunningRun(ctx, run)
	}

	run.Status = "PENDING"
	run.ScheduledAt = time.Now().Add(24 * time.Hour * time.Duration(run.Attempt))
	return s.repo.UpdateDunningRun(ctx, run)
}

func (s *DunningService) ListDunningRuns(ctx context.Context, paymentID int64) ([]*payment_domain.DunningRun, error) {
	return s.repo.GetDunningRuns(ctx, paymentID)
}

func (s *DunningService) GetDunningRun(ctx context.Context, id int64) (*payment_domain.DunningRun, error) {
	return s.repo.GetDunningRun(ctx, id)
}

func (s *DunningService) RetryDunningRun(ctx context.Context, runID int64) error {
	return s.RetryPayment(ctx, runID)
}
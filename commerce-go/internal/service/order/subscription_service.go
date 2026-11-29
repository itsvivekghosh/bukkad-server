package order

import (
	"context"
	"fmt"

	order_domain "github.com/bhukkad/commerce-go/internal/domain/order"
	order_repo "github.com/bhukkad/commerce-go/internal/repository/order"
	"github.com/bhukkad/commerce-go/pkg/kafka"
	"github.com/bhukkad/commerce-go/pkg/redis"
)

type SubscriptionService struct {
	repo  *order_repo.Repository
	kafka *kafka.Producer
	redis *redis.Client
}

func NewSubscriptionService(repo *order_repo.Repository, kafkaProducer *kafka.Producer, redisClient *redis.Client) *SubscriptionService {
	return &SubscriptionService{repo: repo, kafka: kafkaProducer, redis: redisClient}
}

func (s *SubscriptionService) CreatePlan(ctx context.Context, p *order_domain.SubscriptionPlan) (*order_domain.SubscriptionPlan, error) {
	return s.repo.CreateSubscriptionPlan(ctx, p)
}

func (s *SubscriptionService) GetPlan(ctx context.Context, id int64) (*order_domain.SubscriptionPlan, error) {
	return s.repo.GetSubscriptionPlan(ctx, id)
}

func (s *SubscriptionService) ListPlans(ctx context.Context, userID int64) ([]*order_domain.SubscriptionPlan, error) {
	return s.repo.ListSubscriptionPlans(ctx, userID)
}

func (s *SubscriptionService) UpdatePlan(ctx context.Context, p *order_domain.SubscriptionPlan) error {
	return s.repo.UpdateSubscriptionPlan(ctx, p)
}

func (s *SubscriptionService) PausePlan(ctx context.Context, id int64) error {
	p, err := s.repo.GetSubscriptionPlan(ctx, id)
	if err != nil {
		return err
	}
	if p == nil {
		return fmt.Errorf("plan not found")
	}

	p.Status = "PAUSED"
	return s.repo.UpdateSubscriptionPlan(ctx, p)
}

func (s *SubscriptionService) ResumePlan(ctx context.Context, id int64) error {
	p, err := s.repo.GetSubscriptionPlan(ctx, id)
	if err != nil {
		return err
	}
	if p == nil {
		return fmt.Errorf("plan not found")
	}

	p.Status = "ACTIVE"
	return s.repo.UpdateSubscriptionPlan(ctx, p)
}

func (s *SubscriptionService) CancelPlan(ctx context.Context, id int64) error {
	p, err := s.repo.GetSubscriptionPlan(ctx, id)
	if err != nil {
		return err
	}
	if p == nil {
		return fmt.Errorf("plan not found")
	}

	p.Status = "CANCELLED"
	return s.repo.UpdateSubscriptionPlan(ctx, p)
}

func (s *SubscriptionService) CreateDelivery(ctx context.Context, d *order_domain.SubscriptionDelivery) (*order_domain.SubscriptionDelivery, error) {
	return s.repo.CreateSubscriptionDelivery(ctx, d)
}

func (s *SubscriptionService) GetDeliveries(ctx context.Context, planID int64) ([]*order_domain.SubscriptionDelivery, error) {
	return s.repo.GetSubscriptionDeliveries(ctx, planID)
}

func (s *SubscriptionService) UpdateDelivery(ctx context.Context, d *order_domain.SubscriptionDelivery) error {
	return s.repo.UpdateSubscriptionDelivery(ctx, d)
}

func (s *SubscriptionService) ProcessDueDeliveries(ctx context.Context) error {
	return nil
}
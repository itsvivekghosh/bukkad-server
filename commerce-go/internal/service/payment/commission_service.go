package payment

import (
	"context"
	"fmt"

	payment_domain "github.com/bhukkad/commerce-go/internal/domain/payment"
	payment_repo "github.com/bhukkad/commerce-go/internal/repository/payment"
	"github.com/bhukkad/commerce-go/pkg/kafka"
	"github.com/bhukkad/commerce-go/pkg/redis"
)

type CommissionTierService struct {
	repo  *payment_repo.Repository
	kafka *kafka.Producer
	redis *redis.Client
}

func NewCommissionTierService(repo *payment_repo.Repository, kafkaProducer *kafka.Producer, redisClient *redis.Client) *CommissionTierService {
	return &CommissionTierService{repo: repo, kafka: kafkaProducer, redis: redisClient}
}

func (s *CommissionTierService) CreateTier(ctx context.Context, c *payment_domain.CommissionTier) (*payment_domain.CommissionTier, error) {
	return s.repo.CreateCommissionTier(ctx, c)
}

func (s *CommissionTierService) GetTiers(ctx context.Context) ([]*payment_domain.CommissionTier, error) {
	return s.repo.GetCommissionTiers(ctx)
}

func (s *CommissionTierService) GetApplicableTier(ctx context.Context, orderCount int) (*payment_domain.CommissionTier, error) {
	tiers, err := s.repo.GetCommissionTiers(ctx)
	if err != nil {
		return nil, err
	}

	for _, tier := range tiers {
		if orderCount >= tier.MinOrderCount && (tier.MaxOrderCount == nil || orderCount <= *tier.MaxOrderCount) {
			return tier, nil
		}
	}
	return nil, fmt.Errorf("no applicable commission tier found")
}

func (s *CommissionTierService) GetApplicableCommissionTier(ctx context.Context, orderCount int) (*payment_domain.CommissionTier, error) {
	return s.GetApplicableTier(ctx, orderCount)
}
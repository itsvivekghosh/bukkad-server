package delivery

import (
	"context"

	delivery_domain "github.com/bhukkad/commerce-go/internal/domain/delivery"
	delivery_repo "github.com/bhukkad/commerce-go/internal/repository/delivery"
	"github.com/bhukkad/commerce-go/pkg/kafka"
	"github.com/bhukkad/commerce-go/pkg/redis"
)

type ZoneSurgeService struct {
	repo  *delivery_repo.Repository
	kafka *kafka.Producer
	redis *redis.Client
}

func NewZoneSurgeService(repo *delivery_repo.Repository, kafkaProducer *kafka.Producer, redisClient *redis.Client) *ZoneSurgeService {
	return &ZoneSurgeService{repo: repo, kafka: kafkaProducer, redis: redisClient}
}

func (s *ZoneSurgeService) Create(ctx context.Context, rule *delivery_domain.ZoneSurgeRule) (*delivery_domain.ZoneSurgeRule, error) {
	return s.repo.CreateZoneSurgeRule(ctx, rule)
}

func (s *ZoneSurgeService) GetByZone(ctx context.Context, zoneID int64) ([]*delivery_domain.ZoneSurgeRule, error) {
	return s.repo.GetZoneSurgeRules(ctx, zoneID)
}

func (s *ZoneSurgeService) Update(ctx context.Context, rule *delivery_domain.ZoneSurgeRule) error {
	return s.repo.UpdateZoneSurgeRule(ctx, rule)
}
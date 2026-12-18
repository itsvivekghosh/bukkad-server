package delivery

import (
	"context"

	delivery_domain "github.com/bhukkad/commerce/internal/domain/delivery"
	delivery_repo "github.com/bhukkad/commerce/internal/repository/delivery"
	"github.com/bhukkad/commerce/pkg/kafka"
	"github.com/bhukkad/commerce/pkg/redis"
)

type CityConfigService struct {
	repo  *delivery_repo.Repository
	kafka *kafka.Producer
	redis *redis.Client
}

func NewCityConfigService(repo *delivery_repo.Repository, kafkaProducer *kafka.Producer, redisClient *redis.Client) *CityConfigService {
	return &CityConfigService{repo: repo, kafka: kafkaProducer, redis: redisClient}
}

func (s *CityConfigService) Create(ctx context.Context, c *delivery_domain.CityConfig) (*delivery_domain.CityConfig, error) {
	return s.repo.CreateCityConfig(ctx, c)
}

func (s *CityConfigService) Get(ctx context.Context, id int64) (*delivery_domain.CityConfig, error) {
	return s.repo.GetCityConfig(ctx, id)
}

func (s *CityConfigService) List(ctx context.Context) ([]*delivery_domain.CityConfig, error) {
	return s.repo.ListCityConfigs(ctx)
}

func (s *CityConfigService) Delete(ctx context.Context, id int64) error {
	return s.repo.DeleteCityConfig(ctx, id)
}
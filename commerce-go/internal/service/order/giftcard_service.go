package order

import (
	"context"
	"fmt"
	"time"

	order_domain "github.com/bhukkad/commerce-go/internal/domain/order"
	order_repo "github.com/bhukkad/commerce-go/internal/repository/order"
	"github.com/bhukkad/commerce-go/pkg/kafka"
	"github.com/bhukkad/commerce-go/pkg/redis"
	"github.com/shopspring/decimal"
)

type GiftCardService struct {
	repo  *order_repo.Repository
	kafka *kafka.Producer
	redis *redis.Client
}

func NewGiftCardService(repo *order_repo.Repository, kafkaProducer *kafka.Producer, redisClient *redis.Client) *GiftCardService {
	return &GiftCardService{repo: repo, kafka: kafkaProducer, redis: redisClient}
}

func (s *GiftCardService) CreateGiftCard(ctx context.Context, g *order_domain.GiftCard) (*order_domain.GiftCard, error) {
	if g.Code == "" {
		g.Code = s.generateCode()
	}
	return s.repo.CreateGiftCard(ctx, g)
}

func (s *GiftCardService) GetGiftCard(ctx context.Context, code string) (*order_domain.GiftCard, error) {
	return s.repo.GetGiftCardByCode(ctx, code)
}

func (s *GiftCardService) RedeemGiftCard(ctx context.Context, code string, customerID int64) (*order_domain.GiftCard, error) {
	return s.repo.RedeemGiftCard(ctx, code, customerID)
}

func (s *GiftCardService) GetBalance(ctx context.Context, code string) (*decimal.Decimal, error) {
	gc, err := s.repo.GetGiftCardByCode(ctx, code)
	if err != nil {
		return nil, err
	}
	if gc == nil {
		return nil, fmt.Errorf("gift card not found")
	}
	return &gc.Balance, nil
}

func (s *GiftCardService) CreateGiftOrder(ctx context.Context, g *order_domain.GiftOrder) (*order_domain.GiftOrder, error) {
	return s.repo.CreateGiftOrder(ctx, g)
}

func (s *GiftCardService) generateCode() string {
	return fmt.Sprintf("GC-%d", time.Now().UnixNano())
}
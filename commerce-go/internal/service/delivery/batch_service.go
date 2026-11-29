package delivery

import (
	"context"
	"fmt"

	delivery_domain "github.com/bhukkad/commerce-go/internal/domain/delivery"
	delivery_repo "github.com/bhukkad/commerce-go/internal/repository/delivery"
	"github.com/bhukkad/commerce-go/pkg/kafka"
	"github.com/bhukkad/commerce-go/pkg/redis"
)

type BatchService struct {
	repo  *delivery_repo.Repository
	kafka *kafka.Producer
	redis *redis.Client
}

func NewBatchService(repo *delivery_repo.Repository, kafkaProducer *kafka.Producer, redisClient *redis.Client) *BatchService {
	return &BatchService{repo: repo, kafka: kafkaProducer, redis: redisClient}
}

func (s *BatchService) Create(ctx context.Context, agentID int64) (*delivery_domain.RiderDeliveryBatch, error) {
	batch := &delivery_domain.RiderDeliveryBatch{
		AgentID: agentID,
		Status:  delivery_domain.BatchStatusCreated,
	}
	return s.repo.CreateBatch(ctx, batch)
}

func (s *BatchService) Get(ctx context.Context, id int64) (*delivery_domain.RiderDeliveryBatch, error) {
	return s.repo.GetBatch(ctx, id)
}

func (s *BatchService) AddOrder(ctx context.Context, batchID, orderID int64) error {
	return s.repo.AddOrderToBatch(ctx, batchID, orderID)
}

func (s *BatchService) UpdateStatus(ctx context.Context, batchID int64, status delivery_domain.BatchStatus) error {
	return s.repo.UpdateBatchStatus(ctx, batchID, status)
}

func (s *BatchService) AutoBatchOrders(ctx context.Context, agentID int64, orderIDs []int64) error {
	if len(orderIDs) == 0 {
		return fmt.Errorf("no orders to batch")
	}

	batch, err := s.Create(ctx, agentID)
	if err != nil {
		return err
	}

	for _, orderID := range orderIDs {
		if err := s.AddOrder(ctx, batch.ID, orderID); err != nil {
			return err
		}
	}

	return s.UpdateStatus(ctx, batch.ID, delivery_domain.BatchStatusActive)
}
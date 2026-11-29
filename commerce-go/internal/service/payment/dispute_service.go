package payment

import (
	"context"
	"fmt"

	payment_domain "github.com/bhukkad/commerce-go/internal/domain/payment"
	payment_repo "github.com/bhukkad/commerce-go/internal/repository/payment"
	"github.com/bhukkad/commerce-go/pkg/kafka"
	"github.com/bhukkad/commerce-go/pkg/redis"
)

type DisputeService struct {
	repo  *payment_repo.Repository
	kafka *kafka.Producer
	redis *redis.Client
}

func NewDisputeService(repo *payment_repo.Repository, kafkaProducer *kafka.Producer, redisClient *redis.Client) *DisputeService {
	return &DisputeService{repo: repo, kafka: kafkaProducer, redis: redisClient}
}

func (s *DisputeService) CreateDispute(ctx context.Context, d *payment_domain.Dispute) (*payment_domain.Dispute, error) {
	return s.repo.CreateDispute(ctx, d)
}

func (s *DisputeService) GetDispute(ctx context.Context, id int64) (*payment_domain.Dispute, error) {
	return s.repo.GetDispute(ctx, id)
}

func (s *DisputeService) UpdateDispute(ctx context.Context, d *payment_domain.Dispute) error {
	return s.repo.UpdateDispute(ctx, d)
}

func (s *DisputeService) ListDisputes(ctx context.Context, customerID int64, limit, offset int) ([]*payment_domain.Dispute, error) {
	return s.repo.ListDisputes(ctx, customerID, limit, offset)
}

func (s *DisputeService) ResolveDispute(ctx context.Context, disputeID int64, resolution string, adminID int64) error {
	d, err := s.repo.GetDispute(ctx, disputeID)
	if err != nil {
		return err
	}
	if d == nil {
		return fmt.Errorf("dispute not found")
	}

	d.Status = "RESOLVED"
	d.Resolution = resolution
	return s.repo.UpdateDispute(ctx, d)
}

func (s *DisputeService) RejectDispute(ctx context.Context, disputeID int64, reason string, adminID int64) error {
	d, err := s.repo.GetDispute(ctx, disputeID)
	if err != nil {
		return err
	}
	if d == nil {
		return fmt.Errorf("dispute not found")
	}

	d.Status = "REJECTED"
	d.Resolution = reason
	return s.repo.UpdateDispute(ctx, d)
}
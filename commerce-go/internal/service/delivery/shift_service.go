package delivery

import (
	"context"
	"fmt"
	"time"

	delivery_domain "github.com/bhukkad/commerce-go/internal/domain/delivery"
	delivery_repo "github.com/bhukkad/commerce-go/internal/repository/delivery"
	"github.com/bhukkad/commerce-go/pkg/kafka"
	"github.com/bhukkad/commerce-go/pkg/redis"
)

type ShiftService struct {
	repo  *delivery_repo.Repository
	kafka *kafka.Producer
	redis *redis.Client
}

func NewShiftService(repo *delivery_repo.Repository, kafkaProducer *kafka.Producer, redisClient *redis.Client) *ShiftService {
	return &ShiftService{repo: repo, kafka: kafkaProducer, redis: redisClient}
}

func (s *ShiftService) StartShift(ctx context.Context, agentID int64) (*delivery_domain.AgentShift, error) {
	activeShift, err := s.repo.GetAgentActiveShift(ctx, agentID)
	if err != nil {
		return nil, err
	}
	if activeShift != nil {
		return nil, fmt.Errorf("agent already has an active shift")
	}

	shift := &delivery_domain.AgentShift{
		AgentID:   agentID,
		StartTime: time.Now(),
		Status:    "ACTIVE",
	}
	return s.repo.CreateAgentShift(ctx, shift)
}

func (s *ShiftService) EndShift(ctx context.Context, agentID int64) error {
	shift, err := s.repo.GetAgentActiveShift(ctx, agentID)
	if err != nil {
		return err
	}
	if shift == nil {
		return fmt.Errorf("no active shift found")
	}

	now := time.Now()
	shift.EndTime = &now
	shift.Status = "COMPLETED"
	return s.repo.UpdateAgentShift(ctx, shift)
}

func (s *ShiftService) GetShift(ctx context.Context, id int64) (*delivery_domain.AgentShift, error) {
	return s.repo.GetAgentShift(ctx, id)
}

func (s *ShiftService) GetAgentShifts(ctx context.Context, agentID int64, limit, offset int) ([]*delivery_domain.AgentShift, error) {
	return s.repo.GetAgentShifts(ctx, agentID, limit, offset)
}

func (s *ShiftService) GetAgentActiveShift(ctx context.Context, agentID int64) (*delivery_domain.AgentShift, error) {
	return s.repo.GetAgentActiveShift(ctx, agentID)
}
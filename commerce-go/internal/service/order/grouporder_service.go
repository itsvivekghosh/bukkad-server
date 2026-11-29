package order

import (
	"context"
	"fmt"
	"time"

	order_domain "github.com/bhukkad/commerce-go/internal/domain/order"
	order_repo "github.com/bhukkad/commerce-go/internal/repository/order"
	"github.com/bhukkad/commerce-go/pkg/kafka"
	"github.com/bhukkad/commerce-go/pkg/redis"
)

type GroupOrderService struct {
	repo  *order_repo.Repository
	kafka *kafka.Producer
	redis *redis.Client
}

func NewGroupOrderService(repo *order_repo.Repository, kafkaProducer *kafka.Producer, redisClient *redis.Client) *GroupOrderService {
	return &GroupOrderService{repo: repo, kafka: kafkaProducer, redis: redisClient}
}

func (s *GroupOrderService) CreateGroupOrder(ctx context.Context, g *order_domain.GroupOrder) (*order_domain.GroupOrder, error) {
	return s.repo.CreateGroupOrder(ctx, g)
}

func (s *GroupOrderService) GetGroupOrder(ctx context.Context, id int64) (*order_domain.GroupOrder, error) {
	return s.repo.GetGroupOrder(ctx, id)
}

func (s *GroupOrderService) UpdateGroupOrder(ctx context.Context, g *order_domain.GroupOrder) error {
	return s.repo.UpdateGroupOrder(ctx, g)
}

func (s *GroupOrderService) AddMember(ctx context.Context, m *order_domain.GroupOrderMember) (*order_domain.GroupOrderMember, error) {
	go_, err := s.repo.GetGroupOrder(ctx, m.GroupOrderID)
	if err != nil {
		return nil, err
	}
	if go_ == nil {
		return nil, fmt.Errorf("group order not found")
	}
	if go_.Status != "OPEN" {
		return nil, fmt.Errorf("group order is not open for joining")
	}

	return s.repo.CreateGroupOrderMember(ctx, m)
}

func (s *GroupOrderService) GetMembers(ctx context.Context, groupOrderID int64) ([]*order_domain.GroupOrderMember, error) {
	return s.repo.GetGroupOrderMembers(ctx, groupOrderID)
}

func (s *GroupOrderService) UpdateMember(ctx context.Context, m *order_domain.GroupOrderMember) error {
	return s.repo.UpdateGroupOrderMember(ctx, m)
}

func (s *GroupOrderService) PlaceGroupOrder(ctx context.Context, groupOrderID int64) error {
	g, err := s.repo.GetGroupOrder(ctx, groupOrderID)
	if err != nil {
		return err
	}
	if g == nil {
		return fmt.Errorf("group order not found")
	}

	members, err := s.repo.GetGroupOrderMembers(ctx, groupOrderID)
	if err != nil {
		return err
	}

	if len(members) < 2 {
		return fmt.Errorf("group order requires at least 2 members")
	}

	for _, m := range members {
		if !m.Paid {
			return fmt.Errorf("not all members have paid")
		}
	}

	now := time.Now()
	g.Status = "PLACED"
	g.PlacedAt = &now
	return s.repo.UpdateGroupOrder(ctx, g)
}

func (s *GroupOrderService) CancelGroupOrder(ctx context.Context, groupOrderID int64) error {
	g, err := s.repo.GetGroupOrder(ctx, groupOrderID)
	if err != nil {
		return err
	}
	if g == nil {
		return fmt.Errorf("group order not found")
	}

	g.Status = "CANCELLED"
	return s.repo.UpdateGroupOrder(ctx, g)
}
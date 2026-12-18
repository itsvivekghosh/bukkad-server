package payment

import (
	"context"
	"fmt"
	"time"

	payment_domain "github.com/bhukkad/commerce/internal/domain/payment"
	payment_repo "github.com/bhukkad/commerce/internal/repository/payment"
	"github.com/bhukkad/commerce/pkg/kafka"
	"github.com/bhukkad/commerce/pkg/redis"
	"github.com/shopspring/decimal"
)

type SettlementService struct {
	repo  *payment_repo.Repository
	kafka *kafka.Producer
	redis *redis.Client
}

func NewSettlementService(repo *payment_repo.Repository, kafkaProducer *kafka.Producer, redisClient *redis.Client) *SettlementService {
	return &SettlementService{repo: repo, kafka: kafkaProducer, redis: redisClient}
}

func (s *SettlementService) CreateRun(ctx context.Context, runDate time.Time) (*payment_domain.SettlementRun, error) {
	run := &payment_domain.SettlementRun{
		RunDate:     runDate,
		Status:      "PENDING",
		TotalAmount: decimal.Zero,
	}
	return s.repo.CreateSettlementRun(ctx, run)
}

func (s *SettlementService) GetRun(ctx context.Context, id int64) (*payment_domain.SettlementRun, error) {
	return s.repo.GetSettlementRun(ctx, id)
}

func (s *SettlementService) ListRuns(ctx context.Context, limit, offset int) ([]*payment_domain.SettlementRun, error) {
	return s.repo.ListSettlementRuns(ctx, limit, offset)
}

func (s *SettlementService) ProcessRun(ctx context.Context, runID int64) error {
	return s.ProcessSettlementRun(ctx, runID)
}

// commissionPctForCount returns the active tier percentage for an order
// count, or zero when no tier matches.
func commissionPctForCount(tiers []*payment_domain.CommissionTier, orderCount int) decimal.Decimal {
	for _, t := range tiers {
		if t == nil || !t.Active {
			continue
		}
		if orderCount < t.MinOrderCount {
			continue
		}
		if t.MaxOrderCount != nil && orderCount > *t.MaxOrderCount {
			continue
		}
		return t.CommissionPct
	}
	return decimal.Zero
}

func (s *SettlementService) CreateRestaurantSettlement(ctx context.Context, settlement *payment_domain.RestaurantSettlement) (*payment_domain.RestaurantSettlement, error) {
	return s.repo.CreateRestaurantSettlement(ctx, settlement)
}

func (s *SettlementService) GetRestaurantSettlements(ctx context.Context, runID int64) ([]*payment_domain.RestaurantSettlement, error) {
	return s.repo.GetRestaurantSettlements(ctx, runID)
}

func (s *SettlementService) ListSettlementRuns(ctx context.Context, limit, offset int) ([]*payment_domain.SettlementRun, error) {
	return s.repo.ListSettlementRuns(ctx, limit, offset)
}

func (s *SettlementService) GetSettlementRun(ctx context.Context, id int64) (*payment_domain.SettlementRun, error) {
	return s.repo.GetSettlementRun(ctx, id)
}

func (s *SettlementService) ProcessSettlementRun(ctx context.Context, runID int64) error {
	run, err := s.repo.GetSettlementRun(ctx, runID)
	if err != nil {
		return err
	}
	if run == nil {
		return fmt.Errorf("settlement run not found")
	}

	run.Status = "PROCESSING"
	if err := s.repo.UpdateSettlementRun(ctx, run); err != nil {
		return err
	}
	fail := func(err error) error {
		run.Status = "FAILED"
		_ = s.repo.UpdateSettlementRun(ctx, run)
		return err
	}

	// Idempotency: skip re-aggregation when settlements already exist.
	existing, err := s.repo.GetRestaurantSettlements(ctx, runID)
	if err != nil {
		return fail(err)
	}
	totalGross := decimal.Zero
	if len(existing) > 0 {
		for _, st := range existing {
			if st != nil {
				totalGross = totalGross.Add(st.GrossAmount)
			}
		}
	} else {
		aggs, err := s.repo.AggregateOrdersByRestaurant(ctx, run.RunDate)
		if err != nil {
			return fail(err)
		}
		tiers, err := s.repo.GetCommissionTiers(ctx)
		if err != nil {
			return fail(err)
		}
		for _, agg := range aggs {
			pct := commissionPctForCount(tiers, agg.OrderCount)
			commission := agg.GrossAmount.Mul(pct).Div(decimal.NewFromInt(100))
			settlement := &payment_domain.RestaurantSettlement{
				SettlementRunID: runID,
				RestaurantID:    agg.RestaurantID,
				RestaurantUUID:  agg.RestaurantUUID,
				OrderCount:      agg.OrderCount,
				GrossAmount:     agg.GrossAmount,
				Commission:      commission,
				NetAmount:       agg.GrossAmount.Sub(commission),
				Status:          "PENDING",
			}
			if _, err := s.repo.CreateRestaurantSettlement(ctx, settlement); err != nil {
				return fail(err)
			}
			totalGross = totalGross.Add(agg.GrossAmount)
		}
	}

	run.Status = "COMPLETED"
	run.TotalAmount = totalGross
	return s.repo.UpdateSettlementRun(ctx, run)
}

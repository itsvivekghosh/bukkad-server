package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/bhukkad/commerce/internal/entity"
	"github.com/bhukkad/commerce/internal/repository"
)

// ---- Dunning Service ----

type DunningService struct {
	dunningRepo repository.DunningRunRepository
}

func NewDunningService(dunningRepo repository.DunningRunRepository) *DunningService {
	return &DunningService{dunningRepo: dunningRepo}
}

type ScheduleRetryRequest struct {
	PaymentID    int64     `json:"payment_id"`
	Attempt      int       `json:"attempt"`
	ScheduledAt  time.Time `json:"scheduled_at"`
}

func (s *DunningService) ScheduleRetry(ctx context.Context, req ScheduleRetryRequest) (*entity.DunningRun, error) {
	run := &entity.DunningRun{
		PaymentID:   req.PaymentID,
		Attempt:     req.Attempt,
		Status:      entity.DunningRunStatusScheduled,
		ScheduledAt: req.ScheduledAt,
		CreatedAt:   time.Now(),
	}
	if err := s.dunningRepo.Create(ctx, run); err != nil {
		return nil, fmt.Errorf("failed to schedule dunning retry: %w", err)
	}
	return run, nil
}

func (s *DunningService) Pending(ctx context.Context) ([]*entity.DunningRun, error) {
	return s.dunningRepo.FindByStatus(ctx, entity.DunningRunStatusScheduled)
}

// GetByID returns a dunning run by ID.
func (s *DunningService) GetByID(ctx context.Context, id int64) (*entity.DunningRun, error) {
	return s.dunningRepo.FindByID(ctx, id)
}

// GetByPaymentID returns all dunning runs for a payment.
func (s *DunningService) GetByPaymentID(ctx context.Context, paymentID int64) ([]*entity.DunningRun, error) {
	return s.dunningRepo.FindByPaymentID(ctx, paymentID)
}

// Cancel cancels a scheduled dunning run.
func (s *DunningService) Cancel(ctx context.Context, id int64) error {
	run, err := s.dunningRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if run.Status != entity.DunningRunStatusScheduled {
		return errors.New("can only cancel scheduled runs")
	}
	run.Status = "CANCELLED"
	return s.dunningRepo.Update(ctx, run)
}

// Retry triggers an immediate retry for a failed dunning run.
func (s *DunningService) Retry(ctx context.Context, id int64) (*entity.DunningRun, error) {
	run, err := s.dunningRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if run.Status == entity.DunningRunStatusScheduled {
		return nil, errors.New("run is already scheduled")
	}
	run.Status = entity.DunningRunStatusScheduled
	run.Attempt++
	run.ScheduledAt = time.Now()
	if err := s.dunningRepo.Update(ctx, run); err != nil {
		return nil, err
	}
	return run, nil
}

// GetScheduledBefore returns all scheduled runs before a given time.
func (s *DunningService) GetScheduledBefore(ctx context.Context, before time.Time) ([]*entity.DunningRun, error) {
	return s.dunningRepo.FindByStatusAndScheduledBefore(ctx, entity.DunningRunStatusScheduled, time.Now())
}

// ProcessDue processes all dunning runs that are due.
func (s *DunningService) ProcessDue(ctx context.Context) (int, error) {
	runs, err := s.dunningRepo.FindByStatusAndScheduledBefore(ctx, entity.DunningRunStatusScheduled, time.Now())
	if err != nil {
		return 0, err
	}
	processed := 0
	for _, run := range runs {
		// In a real implementation, this would trigger the actual payment retry
		run.Status = "PROCESSING"
		if err := s.dunningRepo.Update(ctx, run); err != nil {
			continue
		}
		processed++
	}
	return len(runs), nil
}
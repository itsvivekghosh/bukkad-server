package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/bhukkad/commerce/internal/entity"
)

// ============================================================================
// PAYMENT REFUND SERVICE
// ============================================================================

// PaymentRefundService handles payment refunds.
type PaymentRefundService struct {
	paymentRepo PaymentRepository
}

// PaymentRepository provides payment data access.
type PaymentRepository interface {
	Create(ctx context.Context, payment *entity.Payment) error
	FindByID(ctx context.Context, id int64) (*entity.Payment, error)
	FindByOrderID(ctx context.Context, orderID int64) (*entity.Payment, error)
	UpdateStatus(ctx context.Context, id int64, status string, gatewayRef string) error
}

// NewPaymentRefundService creates a new PaymentRefundService.
func NewPaymentRefundService(paymentRepo PaymentRepository) *PaymentRefundService {
	return &PaymentRefundService{paymentRepo: paymentRepo}
}

// RefundRequest represents a refund request.
type RefundRequest struct {
	PaymentID int64   `json:"payment_id"`
	Amount    float64 `json:"amount"`
	Reason    string  `json:"reason"`
}

// RefundResponse represents a refund response.
type RefundResponse struct {
	PaymentID  int64     `json:"payment_id"`
	Amount     float64   `json:"amount"`
	Status     string    `json:"status"`
	RefundedAt time.Time `json:"refunded_at"`
}

// Refund processes a payment refund.
func (s *PaymentRefundService) Refund(ctx context.Context, req RefundRequest) (*RefundResponse, error) {
	payment, err := s.paymentRepo.FindByID(ctx, req.PaymentID)
	if err != nil {
		return nil, errors.New("payment not found")
	}
	if payment.Status != string(entity.PaymentStatusSuccess) {
		return nil, errors.New("only successful payments can be refunded")
	}
	if req.Amount <= 0 {
		return nil, errors.New("refund amount must be positive")
	}
	if req.Amount > payment.Amount {
		return nil, errors.New("refund amount exceeds payment amount")
	}

	// Process refund
	payment.Status = string(entity.PaymentStatusRefunded)
	if err := s.paymentRepo.UpdateStatus(ctx, payment.ID, payment.Status, payment.GatewayRef); err != nil {
		return nil, fmt.Errorf("failed to process refund: %w", err)
	}

	return &RefundResponse{
		PaymentID:   payment.ID,
		Amount:      req.Amount,
		Status:      payment.Status,
		RefundedAt:  time.Now(),
	}, nil
}
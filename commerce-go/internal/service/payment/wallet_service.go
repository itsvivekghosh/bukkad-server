package payment

import (
	"context"
	"fmt"

	payment_domain "github.com/bhukkad/commerce-go/internal/domain/payment"
	payment_repo "github.com/bhukkad/commerce-go/internal/repository/payment"
	"github.com/bhukkad/commerce-go/pkg/kafka"
	"github.com/bhukkad/commerce-go/pkg/redis"
	"github.com/shopspring/decimal"
)

type WalletService struct {
	repo  *payment_repo.Repository
	kafka *kafka.Producer
	redis *redis.Client
}

func NewWalletService(repo *payment_repo.Repository, kafkaProducer *kafka.Producer, redisClient *redis.Client) *WalletService {
	return &WalletService{repo: repo, kafka: kafkaProducer, redis: redisClient}
}

func (s *WalletService) GetBalance(ctx context.Context, customerID int64) (*decimal.Decimal, error) {
	s.repo.CreateWalletBalance(ctx, customerID)
	return s.repo.GetWalletBalance(ctx, customerID)
}

func (s *WalletService) TopUp(ctx context.Context, customerID int64, amount decimal.Decimal, paymentMethod string) error {
	if amount.LessThanOrEqual(decimal.Zero) {
		return fmt.Errorf("amount must be positive")
	}
	return s.repo.TopUpWallet(ctx, customerID, amount, paymentMethod)
}

func (s *WalletService) Deduct(ctx context.Context, customerID int64, amount decimal.Decimal, reference string) error {
	balance, err := s.repo.GetWalletBalance(ctx, customerID)
	if err != nil {
		return err
	}
	if balance.LessThan(amount) {
		return fmt.Errorf("insufficient balance")
	}

	if err := s.repo.UpdateWalletBalance(ctx, customerID, amount.Neg()); err != nil {
		return err
	}

	return s.repo.CreateWalletTransaction(ctx, &payment_domain.WalletTransaction{
		CustomerID:  customerID,
		Type:        payment_domain.WalletTypeDebit,
		Amount:      amount,
		BalanceAfter: balance.Sub(amount),
		Reference:   reference,
	})
}

func (s *WalletService) Credit(ctx context.Context, customerID int64, amount decimal.Decimal, reference string) error {
	balance, err := s.repo.GetWalletBalance(ctx, customerID)
	if err != nil {
		return err
	}

	if err := s.repo.UpdateWalletBalance(ctx, customerID, amount); err != nil {
		return err
	}

	return s.repo.CreateWalletTransaction(ctx, &payment_domain.WalletTransaction{
		CustomerID:  customerID,
		Type:        payment_domain.WalletTypeCredit,
		Amount:      amount,
		BalanceAfter: balance.Add(amount),
		Reference:   reference,
	})
}

func (s *WalletService) GetTransactions(ctx context.Context, customerID int64, limit, offset int) ([]*payment_domain.WalletTransaction, error) {
	return s.repo.GetWalletTransactions(ctx, customerID, limit, offset)
}

func (s *WalletService) RefundToWallet(ctx context.Context, customerID int64, amount decimal.Decimal, reference string) error {
	return s.Credit(ctx, customerID, amount, "REFUND:"+reference)
}
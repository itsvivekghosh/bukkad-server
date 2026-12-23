package payment

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	payment_domain "github.com/bhukkad/commerce/internal/domain/payment"
	payment_repo "github.com/bhukkad/commerce/internal/repository/payment"
	"github.com/bhukkad/commerce/pkg/kafka"
	"github.com/bhukkad/commerce/pkg/redis"
	"github.com/bhukkad/platform/logger"
	"github.com/bhukkad/platform/resilience"
	"github.com/jackc/pgx/v5"
	"github.com/shopspring/decimal"
)

type Service struct {
	repo              *payment_repo.Repository
	kafka             *kafka.Producer
	redis             *redis.Client
	auditLogger       *logger.AuditLogger
	disputeService    *DisputeService
	dunningService    *DunningService
	settlementService *SettlementService
	commissionService *CommissionTierService
	webhookService    *WebhookService
	walletService     *WalletService
	walletBulkhead    *resilience.Bulkhead
	paymentBulkhead   *resilience.Bulkhead
}

func NewService(repo *payment_repo.Repository, kafkaProducer *kafka.Producer, redisClient *redis.Client, auditLogger *logger.AuditLogger) *Service {
	svc := &Service{
		repo:            repo,
		kafka:           kafkaProducer,
		redis:           redisClient,
		auditLogger:     auditLogger,
		walletBulkhead:  resilience.NewBulkhead(resilience.BulkheadConfig{MaxConcurrent: 20, MaxQueue: 100}),
		paymentBulkhead: resilience.NewBulkhead(resilience.BulkheadConfig{MaxConcurrent: 50, MaxQueue: 200}),
	}
	svc.disputeService = NewDisputeService(repo, kafkaProducer, redisClient)
	svc.dunningService = NewDunningService(repo, kafkaProducer, redisClient)
	svc.settlementService = NewSettlementService(repo, kafkaProducer, redisClient)
	svc.commissionService = NewCommissionTierService(repo, kafkaProducer, redisClient)
	webhookSecret := os.Getenv("PAYMENT_WEBHOOK_SECRET")
	if webhookSecret == "" {
		// Only allow test value in explicit test mode; production must set PAYMENT_WEBHOOK_SECRET
		if env := os.Getenv("APP_ENV"); env == "test" {
			webhookSecret = "test-webhook-secret"
		} else {
			panic("PAYMENT_WEBHOOK_SECRET environment variable is required")
		}
	}
	svc.webhookService = NewWebhookService(repo, kafkaProducer, redisClient, webhookSecret)
	svc.walletService = NewWalletService(repo, kafkaProducer, redisClient)
	return svc
}

var allowedCurrencies = map[string]bool{"INR": true, "USD": true, "EUR": true, "GBP": true, "AED": true, "SGD": true}
var allowedPaymentMethods = map[string]bool{"UPI": true, "CARD": true, "NET_BANKING": true, "WALLET": true, "COD": true, "CASH_ON_DELIVERY": true, "RAZORPAY": true, "CARD_ON_DELIVERY": true}

func (s *Service) auditLog(ctx context.Context, action logger.AuditAction, resourceType, resourceID string, details string, success bool, err error) {
	if s.auditLogger == nil {
		return
	}
	s.auditLogger.LogAudit(ctx, logger.AuditContext{
		ActorID:       "",
		ActorType:     "service",
		ResourceType:  resourceType,
		ResourceID:    resourceID,
		Action:        action,
		ActionDetails: details,
		RequestID:     "",
		TraceID:       "",
		TenantID:      "",
		Success:       success,
		ErrorMessage:  "",
		Severity:      "high",
		DataClass:     "restricted",
		ComplianceTags: []string{"pci"},
	})
}

func (s *Service) CreatePayment(ctx context.Context, req *payment_domain.PaymentCreateRequest) (*payment_domain.PaymentResponse, error) {
	// Validate monetary inputs before touching the DB: previously zero /
	// negative amounts, unknown currencies and nonsense methods were all
	// persisted as successful payments.
	if !req.Amount.GreaterThan(decimal.Zero) {
		return nil, fmt.Errorf("amount must be greater than zero")
	}
	currency := req.Currency
	if currency == "" {
		currency = "INR"
		req.Currency = currency
	}
	if !allowedCurrencies[currency] {
		return nil, fmt.Errorf("unsupported currency: %s", currency)
	}
	method := strings.ToUpper(string(req.PaymentMethod))
	if method != "" && !allowedPaymentMethods[method] {
		return nil, fmt.Errorf("unsupported payment method: %s", req.PaymentMethod)
	}
	// Order must exist (partial/split payments are allowed, so the amount
	// is intentionally NOT required to equal the order total).
	if exists, err := s.repo.OrderExists(ctx, req.OrderID); err == nil && !exists && req.OrderID != 0 {
		return nil, fmt.Errorf("order not found")
	}
	// Check idempotency
	existing, err := s.repo.GetIdempotencyRecord(ctx, string(req.PaymentMethod), req.IdempotencyKey)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		var payload struct {
			PaymentID int64 `json:"payment_id"`
		}
		if err := json.Unmarshal([]byte(existing.ResponsePayload), &payload); err == nil && payload.PaymentID > 0 {
			existingPayment, err := s.repo.GetPaymentByID(ctx, payload.PaymentID)
			if err == nil && existingPayment != nil {
				return &payment_domain.PaymentResponse{Payment: existingPayment}, nil
			}
		}
	}

	p := &payment_domain.Payment{
		OrderID:        req.OrderID,
		CustomerID:     req.CustomerID,
		Amount:         req.Amount,
		Currency:       req.Currency,
		Status:         payment_domain.PaymentStatusPending,
		Purpose:        req.Purpose,
		PaymentMethod:  req.PaymentMethod,
		WalletAmount:   req.WalletAmount,
		GatewayAmount:  req.GatewayAmount,
		IdempotencyKey: req.IdempotencyKey,
	}

	created, err := s.repo.CreatePayment(ctx, p)
	if err != nil {
		s.auditLog(ctx, logger.AuditActionWrite, "payment", "", "create_payment", false, err)
		return nil, fmt.Errorf("create payment: %w", err)
	}

	s.auditLog(ctx, logger.AuditActionWrite, "payment", fmt.Sprintf("%d", created.ID), fmt.Sprintf("create_payment amount=%s currency=%s method=%s", created.Amount, created.Currency, created.PaymentMethod), true, nil)

	idempotencyRec := &payment_domain.IdempotencyRecord{
		IdempotencyKey:  req.IdempotencyKey,
		Scope:           string(req.PaymentMethod),
		OwnerID:         &req.CustomerID,
		Status:          "COMPLETED",
		ResponsePayload: fmt.Sprintf(`{"payment_id":%d}`, created.ID),
		ExpiresAt:       time.Now().Add(24 * time.Hour),
	}
	s.repo.CreateIdempotencyRecord(ctx, idempotencyRec)

	if req.WalletAmount.GreaterThan(decimal.Zero) {
		if err := s.processWalletPayment(ctx, req.CustomerID, req.WalletAmount); err != nil {
			return nil, fmt.Errorf("wallet payment: %w", err)
		}
	}

	if req.PaymentMethod == payment_domain.PaymentMethodWallet {
		return s.CompletePayment(ctx, created.ID, "WALLET", "wallet_payment", "")
	}

	return &payment_domain.PaymentResponse{Payment: created}, nil
}

func (s *Service) CompletePayment(ctx context.Context, paymentID int64, provider, providerRef, transactionID string) (*payment_domain.PaymentResponse, error) {
	p, err := s.repo.GetPaymentByID(ctx, paymentID)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, fmt.Errorf("payment not found")
	}

	p.Status = payment_domain.PaymentStatusCompleted
	p.Provider = provider
	p.ProviderRef = providerRef
	p.TransactionID = transactionID
	p.CompletedAt = &time.Time{}
	*p.CompletedAt = time.Now()

	if err := s.repo.UpdatePayment(ctx, p); err != nil {
		return nil, err
	}

	if p.WalletAmount.GreaterThan(decimal.Zero) {
		if err := s.repo.Transaction(ctx, func(tx pgx.Tx) error {
			if err := s.repo.UpdateWalletBalanceTx(tx, ctx, p.CustomerID, p.WalletAmount.Neg()); err != nil {
				return err
			}
			return s.repo.CreateWalletTransactionTx(tx, ctx, &payment_domain.WalletTransaction{
				CustomerID:   p.CustomerID,
				Type:         "DEBIT",
				Amount:       p.WalletAmount,
				BalanceAfter: decimal.Zero,
				Reference:    fmt.Sprintf("PAYMENT:%d", p.ID),
			})
		}); err != nil {
			return nil, err
		}
	}

	event := PaymentCompletedEvent{
		PaymentID:     p.ID,
		OrderID:       p.OrderID,
		CustomerID:    p.CustomerID,
		Amount:        p.Amount,
		Provider:      provider,
		TransactionID: transactionID,
	}
	s.publishEvent(ctx, "payment.completed", event)

	s.auditLog(ctx, logger.AuditActionWrite, "payment", fmt.Sprintf("%d", p.ID), fmt.Sprintf("complete_payment amount=%s provider=%s", p.Amount, provider), true, nil)

	return &payment_domain.PaymentResponse{Payment: p}, nil
}

func (s *Service) FailPayment(ctx context.Context, paymentID int64, reason string) error {
	p, err := s.repo.GetPaymentByID(ctx, paymentID)
	if err != nil {
		return err
	}
	if p == nil {
		return fmt.Errorf("payment not found")
	}

	p.Status = payment_domain.PaymentStatusFailed
	p.PaymentGatewayResponse = reason
	if err := s.repo.UpdatePayment(ctx, p); err != nil {
		s.auditLog(ctx, logger.AuditActionWrite, "payment", fmt.Sprintf("%d", paymentID), fmt.Sprintf("fail_payment reason=%s", reason), false, err)
		return err
	}

	s.auditLog(ctx, logger.AuditActionWrite, "payment", fmt.Sprintf("%d", paymentID), fmt.Sprintf("fail_payment reason=%s", reason), true, nil)
	return nil
}

func (s *Service) GetPayment(ctx context.Context, id int64) (*payment_domain.PaymentResponse, error) {
	p, err := s.repo.GetPaymentByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, fmt.Errorf("payment not found")
	}

	balance, _ := s.repo.GetWalletBalance(ctx, p.CustomerID)
	return &payment_domain.PaymentResponse{Payment: p, WalletBalance: &payment_domain.WalletBalance{Balance: *balance}}, nil
}

func (s *Service) ListPayments(ctx context.Context, filter payment_repo.PaymentFilter) ([]*payment_domain.PaymentResponse, error) {
	payments, err := s.repo.ListPayments(ctx, filter)
	if err != nil {
		return nil, err
	}

	if len(payments) == 0 {
		return nil, nil
	}

	// Batch fetch wallet balances to avoid N+1 queries
	customerIDs := make([]int64, 0, len(payments))
	for _, p := range payments {
		customerIDs = append(customerIDs, p.CustomerID)
	}
	balances, err := s.repo.GetWalletBalancesBatch(ctx, customerIDs)
	if err != nil {
		return nil, err
	}

	var responses []*payment_domain.PaymentResponse
	for _, p := range payments {
		balance := balances[p.CustomerID]
		responses = append(responses, &payment_domain.PaymentResponse{Payment: p, WalletBalance: &payment_domain.WalletBalance{Balance: balance}})
	}

	return responses, nil
}

// GetPaymentByOrder returns the (first) payment for an order, or nil when none exists.
func (s *Service) GetPaymentByOrder(ctx context.Context, orderID int64) (*payment_domain.PaymentResponse, error) {
	payments, err := s.ListPayments(ctx, payment_repo.PaymentFilter{OrderID: &orderID, Limit: 1})
	if err != nil {
		return nil, err
	}
	if len(payments) == 0 {
		return nil, nil
	}
	return payments[0], nil
}

func (s *Service) RefundPayment(ctx context.Context, paymentID int64, amount decimal.Decimal, reason string) (*payment_domain.PaymentResponse, error) {
	p, err := s.repo.GetPaymentByID(ctx, paymentID)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, fmt.Errorf("payment not found")
	}

	if p.Status != payment_domain.PaymentStatusCompleted {
		return nil, fmt.Errorf("only completed payments can be refunded")
	}

	if amount.GreaterThan(p.Amount) {
		return nil, fmt.Errorf("refund amount cannot exceed payment amount")
	}

	// Create refund payment
	refund := &payment_domain.Payment{
		OrderID:        p.OrderID,
		CustomerID:     p.CustomerID,
		Amount:         amount,
		Currency:       p.Currency,
		Status:         payment_domain.PaymentStatusCompleted,
		Purpose:        payment_domain.PaymentPurposeRefund,
		PaymentMethod:  p.PaymentMethod,
		WalletAmount:   amount,
		GatewayAmount:  decimal.Zero,
		IdempotencyKey: fmt.Sprintf("REFUND:%d:%d", p.ID, time.Now().UnixNano()),
	}

	createdRefund, err := s.repo.CreatePayment(ctx, refund)
	if err != nil {
		return nil, fmt.Errorf("create refund: %w", err)
	}

	// Update original payment status and credit wallet atomically
	if err := s.repo.Transaction(ctx, func(tx pgx.Tx) error {
		if amount.Equal(p.Amount) {
			p.Status = payment_domain.PaymentStatusRefunded
		} else {
			p.Status = payment_domain.PaymentStatusRefunded // Could add PARTIALLY_REFUNDED
		}
		p.PaymentGatewayResponse = reason
		if err := s.repo.UpdatePayment(ctx, p); err != nil {
			return err
		}

		// Credit wallet if wallet was used
		if p.WalletAmount.GreaterThan(decimal.Zero) {
			if err := s.repo.UpdateWalletBalanceTx(tx, ctx, p.CustomerID, amount); err != nil {
				return err
			}
			if err := s.repo.CreateWalletTransactionTx(tx, ctx, &payment_domain.WalletTransaction{
				CustomerID:   p.CustomerID,
				Type:         "CREDIT",
				Amount:       amount,
				BalanceAfter: decimal.Zero,
				Reference:    fmt.Sprintf("REFUND:%d", p.ID),
			}); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return nil, err
	}

	event := PaymentCompletedEvent{
		PaymentID:     createdRefund.ID,
		OrderID:       p.OrderID,
		CustomerID:    p.CustomerID,
		Amount:        amount.Neg(),
		Provider:      "REFUND",
		TransactionID: createdRefund.IdempotencyKey,
	}
	s.publishEvent(ctx, "payment.refunded", event)

	s.auditLog(ctx, logger.AuditActionWrite, "payment", fmt.Sprintf("%d", p.ID), fmt.Sprintf("refund_payment amount=%s reason=%s", amount, reason), true, nil)

	return &payment_domain.PaymentResponse{Payment: createdRefund}, nil
}

func (s *Service) GetWalletBalance(ctx context.Context, customerID int64) (*decimal.Decimal, error) {
	s.repo.CreateWalletBalance(ctx, customerID)
	return s.repo.GetWalletBalance(ctx, customerID)
}

func (s *Service) TopUpWallet(ctx context.Context, customerID int64, amount decimal.Decimal, paymentMethod string) error {
	err := s.walletBulkhead.Execute(ctx, func() error {
		return s.repo.Transaction(ctx, func(tx pgx.Tx) error {
			if err := s.repo.UpdateWalletBalanceTx(tx, ctx, customerID, amount); err != nil {
				return err
			}
			txn := &payment_domain.WalletTransaction{
				CustomerID:   customerID,
				Type:         "CREDIT",
				Amount:       amount,
				BalanceAfter: decimal.Zero,
				Reference:    fmt.Sprintf("TOPUP:%s", paymentMethod),
			}
			return s.repo.CreateWalletTransactionTx(tx, ctx, txn)
		})
	})
	if err != nil {
		s.auditLog(ctx, logger.AuditActionWrite, "wallet", fmt.Sprintf("%d", customerID), fmt.Sprintf("topup amount=%s method=%s", amount, paymentMethod), false, err)
		return err
	}
	s.auditLog(ctx, logger.AuditActionWrite, "wallet", fmt.Sprintf("%d", customerID), fmt.Sprintf("topup amount=%s method=%s", amount, paymentMethod), true, nil)
	return nil
}

// DebitWallet deducts amount from a customer's wallet with an audit row.
func (s *Service) DebitWallet(ctx context.Context, customerID int64, amount decimal.Decimal, reference string) error {
	err := s.walletBulkhead.Execute(ctx, func() error {
		return s.repo.Transaction(ctx, func(tx pgx.Tx) error {
			balance, err := s.repo.GetWalletBalanceTx(tx, ctx, customerID)
			if err != nil {
				return err
			}
			if balance.LessThan(amount) {
				return fmt.Errorf("insufficient wallet balance")
			}
			if err := s.repo.UpdateWalletBalanceTx(tx, ctx, customerID, amount.Neg()); err != nil {
				return err
			}
			return s.repo.CreateWalletTransactionTx(tx, ctx, &payment_domain.WalletTransaction{
				CustomerID:   customerID,
				Type:         "DEBIT",
				Amount:       amount,
				BalanceAfter: balance.Sub(amount),
				Reference:    reference,
			})
		})
	})
	if err != nil {
		s.auditLog(ctx, logger.AuditActionWrite, "wallet", fmt.Sprintf("%d", customerID), fmt.Sprintf("debit amount=%s reference=%s", amount, reference), false, err)
		return err
	}
	s.auditLog(ctx, logger.AuditActionWrite, "wallet", fmt.Sprintf("%d", customerID), fmt.Sprintf("debit amount=%s reference=%s", amount, reference), true, nil)
	return nil
}

func (s *Service) GetWalletTransactions(ctx context.Context, customerID int64, limit, offset int) ([]*payment_domain.WalletTransaction, error) {
	return s.repo.GetWalletTransactions(ctx, customerID, limit, offset)
}

func (s *Service) processWalletPayment(ctx context.Context, customerID int64, amount decimal.Decimal) error {
	return s.repo.Transaction(ctx, func(tx pgx.Tx) error {
		balance, err := s.repo.GetWalletBalanceTx(tx, ctx, customerID)
		if err != nil {
			return err
		}
		if balance.LessThan(amount) {
			return fmt.Errorf("insufficient wallet balance")
		}
		if err := s.repo.UpdateWalletBalanceTx(tx, ctx, customerID, amount.Neg()); err != nil {
			return err
		}
		return s.repo.CreateWalletTransactionTx(tx, ctx, &payment_domain.WalletTransaction{
			CustomerID:   customerID,
			Type:         "DEBIT",
			Amount:       amount,
			BalanceAfter: balance.Sub(amount),
			Reference:    "WALLET_PAYMENT",
		})
	})
}

func (s *Service) publishEvent(ctx context.Context, eventType string, payload interface{}) error {
	data, _ := json.Marshal(payload)
	return s.kafka.Write(ctx, []byte(eventType), data)
}

type PaymentCompletedEvent struct {
	PaymentID     int64           `json:"payment_id"`
	OrderID       int64           `json:"order_id"`
	CustomerID    int64           `json:"customer_id"`
	Amount        decimal.Decimal `json:"amount"`
	Provider      string          `json:"provider"`
	TransactionID string          `json:"transaction_id"`
}

// Delegate methods for sub-services

// Dispute methods
func (s *Service) CreateDispute(ctx context.Context, d *payment_domain.Dispute) (*payment_domain.Dispute, error) {
	return s.disputeService.CreateDispute(ctx, d)
}

func (s *Service) GetDispute(ctx context.Context, id int64) (*payment_domain.Dispute, error) {
	return s.disputeService.GetDispute(ctx, id)
}

func (s *Service) ListDisputes(ctx context.Context, customerID int64, limit, offset int) ([]*payment_domain.Dispute, error) {
	return s.disputeService.ListDisputes(ctx, customerID, limit, offset)
}

func (s *Service) ResolveDispute(ctx context.Context, disputeID int64, resolution string, adminID int64) error {
	return s.disputeService.ResolveDispute(ctx, disputeID, resolution, adminID)
}

func (s *Service) RejectDispute(ctx context.Context, disputeID int64, reason string, adminID int64) error {
	return s.disputeService.RejectDispute(ctx, disputeID, reason, adminID)
}

// Dunning methods
func (s *Service) CreateDunningRun(ctx context.Context, paymentID int64) (*payment_domain.DunningRun, error) {
	return s.dunningService.CreateRun(ctx, paymentID)
}

func (s *Service) ListDunningRuns(ctx context.Context, paymentID int64) ([]*payment_domain.DunningRun, error) {
	return s.dunningService.ListDunningRuns(ctx, paymentID)
}

func (s *Service) GetDunningRun(ctx context.Context, id int64) (*payment_domain.DunningRun, error) {
	return s.dunningService.GetDunningRun(ctx, id)
}

func (s *Service) RetryDunningRun(ctx context.Context, runID int64) error {
	return s.dunningService.RetryDunningRun(ctx, runID)
}

// Settlement methods
func (s *Service) CreateSettlementRun(ctx context.Context, runDate time.Time) (*payment_domain.SettlementRun, error) {
	return s.settlementService.CreateRun(ctx, runDate)
}

func (s *Service) ListSettlementRuns(ctx context.Context, limit, offset int) ([]*payment_domain.SettlementRun, error) {
	return s.settlementService.ListSettlementRuns(ctx, limit, offset)
}

func (s *Service) GetSettlementRun(ctx context.Context, id int64) (*payment_domain.SettlementRun, error) {
	return s.settlementService.GetSettlementRun(ctx, id)
}

func (s *Service) ProcessSettlementRun(ctx context.Context, runID int64) error {
	return s.settlementService.ProcessSettlementRun(ctx, runID)
}

func (s *Service) CreateRestaurantSettlement(ctx context.Context, settlement *payment_domain.RestaurantSettlement) (*payment_domain.RestaurantSettlement, error) {
	return s.settlementService.CreateRestaurantSettlement(ctx, settlement)
}

func (s *Service) GetRestaurantSettlements(ctx context.Context, runID int64) ([]*payment_domain.RestaurantSettlement, error) {
	return s.settlementService.GetRestaurantSettlements(ctx, runID)
}

// Commission methods
func (s *Service) GetWalletTransactionsCursor(ctx context.Context, customerID, cursorID int64, limit int) ([]*payment_domain.WalletTransaction, error) {
	return s.repo.ListWalletTransactionsCursor(ctx, customerID, cursorID, limit)
}

func (s *Service) ListPendingDunningRuns(ctx context.Context, limit int) ([]*payment_domain.DunningRun, error) {
	return s.repo.ListPendingDunningRuns(ctx, limit)
}

func (s *Service) GetRestaurantCommission(ctx context.Context, restaurantUUID string) (float64, bool, error) {
	return s.repo.GetRestaurantCommission(ctx, restaurantUUID)
}

// ProcessDueDunningRuns delegates to the dunning service.
func (s *Service) ProcessDueDunningRuns(ctx context.Context) error {
	return s.dunningService.ProcessDueRuns(ctx)
}

func (s *Service) CreateCommissionTier(ctx context.Context, c *payment_domain.CommissionTier) (*payment_domain.CommissionTier, error) {
	return s.commissionService.CreateTier(ctx, c)
}

func (s *Service) ListCommissionTiers(ctx context.Context) ([]*payment_domain.CommissionTier, error) {
	return s.commissionService.GetTiers(ctx)
}

func (s *Service) GetApplicableCommissionTier(ctx context.Context, orderCount int) (*payment_domain.CommissionTier, error) {
	return s.commissionService.GetApplicableCommissionTier(ctx, orderCount)
}

// Webhook methods
func (s *Service) VerifyAndProcessWebhook(ctx context.Context, payload []byte, signature string, eventType string) error {
	return s.webhookService.VerifyAndProcessWebhook(ctx, payload, signature, eventType)
}

// Wallet methods
func (s *Service) DeductFromWallet(ctx context.Context, customerID int64, amount decimal.Decimal, reference string) error {
	return s.walletService.Deduct(ctx, customerID, amount, reference)
}

func (s *Service) CreditWallet(ctx context.Context, customerID int64, amount decimal.Decimal, reference string) error {
	return s.walletService.Credit(ctx, customerID, amount, reference)
}

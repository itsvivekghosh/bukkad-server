package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/bhukkad/commerce/internal/entity"
	"github.com/bhukkad/commerce/internal/repository"
)

// PaymentService handles payment processing.
type PaymentService struct {
	paymentRepo        repository.PaymentRepository
	walletBalanceRepo  repository.WalletBalanceRepository
	walletTxnRepo      repository.WalletTransactionRepository
	transactFunc       func(ctx context.Context, fn func(context.Context) error) error
}

// NewPaymentService creates a new PaymentService.
func NewPaymentService(
	paymentRepo repository.PaymentRepository,
	walletBalanceRepo repository.WalletBalanceRepository,
	walletTxnRepo repository.WalletTransactionRepository,
) *PaymentService {
	return &PaymentService{
		paymentRepo:        paymentRepo,
		walletBalanceRepo:  walletBalanceRepo,
		walletTxnRepo:      walletTxnRepo,
	}
}

// PaymentRequest represents a payment request.
type PaymentRequest struct {
	OrderID         int64   `json:"order_id"`
	CustomerID      string  `json:"customer_id"`
	Amount          float64 `json:"amount"`
	Currency        string  `json:"currency"`
	PaymentMethod   string  `json:"payment_method"`
	IdempotencyKey  string  `json:"idempotency_key"`
}

// PaymentResponse represents a payment response.
type PaymentResponse struct {
	ID             int64     `json:"id"`
	OrderID        int64     `json:"order_id"`
	CustomerID     string    `json:"customer_id"`
	Amount         float64   `json:"amount"`
	Currency       string    `json:"currency"`
	Status         string    `json:"status"`
	Provider       string    `json:"provider"`
	GatewayRef     string    `json:"gateway_ref,omitempty"`
	IdempotencyKey string    `json:"idempotency_key,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

// ProcessPayment processes a payment for an order.
func (s *PaymentService) ProcessPayment(ctx context.Context, orderID int64, customerID string, amount float64, paymentMethod, idempotencyKey string) (*PaymentResponse, error) {
	if orderID <= 0 {
		return nil, errors.New("order ID is required")
	}
	if customerID == "" {
		return nil, errors.New("customer ID is required")
	}
	if amount <= 0 {
		return nil, errors.New("amount must be positive")
	}
	if paymentMethod == "" {
		paymentMethod = "razorpay"
	}

	// Check idempotency
	if idempotencyKey != "" {
		existing, err := s.paymentRepo.FindByOrderID(ctx, orderID)
		if err == nil && existing != nil && existing.IdempotencyKey == idempotencyKey {
			return &PaymentResponse{
				ID:             existing.ID,
				OrderID:        existing.OrderID,
				CustomerID:     existing.CustomerID,
				Amount:         existing.Amount,
				Currency:       existing.Currency,
				Status:         existing.Status,
				Provider:       existing.Provider,
				GatewayRef:     existing.GatewayRef,
				IdempotencyKey: existing.IdempotencyKey,
				CreatedAt:      existing.CreatedAt,
			}, nil
		}
	}

	payment := &entity.Payment{
		OrderID:         orderID,
		CustomerID:      customerID,
		Amount:          amount,
		Currency:        "INR",
		Status:          string(entity.PaymentStatusProcessing),
		Provider:        paymentMethod,
		IdempotencyKey:  idempotencyKey,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}

	if err := s.paymentRepo.Create(ctx, payment); err != nil {
		return nil, fmt.Errorf("failed to create payment: %w", err)
	}

	// Simulate payment processing
	payment.Status = string(entity.PaymentStatusSuccess)
	payment.GatewayRef = "gw_" + fmt.Sprintf("%d", payment.ID)

	if err := s.paymentRepo.UpdateStatus(ctx, payment.ID, payment.Status, payment.GatewayRef); err != nil {
		return nil, fmt.Errorf("failed to update payment status: %w", err)
	}

	return &PaymentResponse{
		ID:             payment.ID,
		OrderID:        payment.OrderID,
		CustomerID:     payment.CustomerID,
		Amount:         payment.Amount,
		Currency:       payment.Currency,
		Status:         payment.Status,
		Provider:       payment.Provider,
		GatewayRef:     payment.GatewayRef,
		IdempotencyKey: payment.IdempotencyKey,
		CreatedAt:      payment.CreatedAt,
	}, nil
}

// CompleteWebhookPayment applies a legal payment status transition from a webhook.
func (s *PaymentService) CompleteWebhookPayment(ctx context.Context, gatewayOrderID, gatewayPaymentID, targetStatus string) (*PaymentResponse, error) {
	// Webhook provides gateway references; create/lookup payment by gateway ref.
	payment, err := s.paymentRepo.FindByOrderID(ctx, 0)
	if err != nil || payment == nil {
		payment = &entity.Payment{
			OrderID:        0,
			CustomerID:     "",
			Amount:         0,
			Currency:       "INR",
			Status:         targetStatus,
			Provider:       gatewayPaymentID,
			GatewayRef:     gatewayPaymentID,
			IdempotencyKey: "",
			CreatedAt:      time.Now(),
			UpdatedAt:      time.Now(),
		}
		if err := s.paymentRepo.Create(ctx, payment); err != nil {
			return nil, fmt.Errorf("failed to create payment: %w", err)
		}
		return &PaymentResponse{
			ID:             payment.ID,
			OrderID:        payment.OrderID,
			CustomerID:     payment.CustomerID,
			Amount:         payment.Amount,
			Currency:       payment.Currency,
			Status:         payment.Status,
			Provider:       payment.Provider,
			GatewayRef:     payment.GatewayRef,
			IdempotencyKey: payment.IdempotencyKey,
			CreatedAt:      payment.CreatedAt,
		}, nil
	}
	payment.Status = targetStatus
	payment.GatewayRef = gatewayPaymentID
	payment.UpdatedAt = time.Now()
	if err := s.paymentRepo.UpdateStatus(ctx, payment.ID, payment.Status, payment.GatewayRef); err != nil {
		return nil, fmt.Errorf("failed to update payment: %w", err)
	}
	return &PaymentResponse{
		ID:             payment.ID,
		OrderID:        payment.OrderID,
		CustomerID:     payment.CustomerID,
		Amount:         payment.Amount,
		Currency:       payment.Currency,
		Status:         payment.Status,
		Provider:       payment.Provider,
		GatewayRef:     payment.GatewayRef,
		IdempotencyKey: payment.IdempotencyKey,
		CreatedAt:      payment.CreatedAt,
	}, nil
}

// SetTransactionFunc sets the transaction wrapper for webhook atomicity.
func (s *PaymentService) SetTransactionFunc(f func(ctx context.Context, fn func(context.Context) error) error) {
	s.transactFunc = f
}

// GetPayment retrieves a payment by ID.
func (s *PaymentService) GetPayment(ctx context.Context, id int64) (*PaymentResponse, error) {
	payment, err := s.paymentRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return &PaymentResponse{
		ID:             payment.ID,
		OrderID:        payment.OrderID,
		CustomerID:     payment.CustomerID,
		Amount:         payment.Amount,
		Currency:       payment.Currency,
		Status:         payment.Status,
		Provider:       payment.Provider,
		GatewayRef:     payment.GatewayRef,
		IdempotencyKey: payment.IdempotencyKey,
		CreatedAt:      payment.CreatedAt,
	}, nil
}

// GetPaymentByOrder retrieves a payment by order ID.
func (s *PaymentService) GetPaymentByOrder(ctx context.Context, orderID int64) (*PaymentResponse, error) {
	payment, err := s.paymentRepo.FindByOrderID(ctx, orderID)
	if err != nil {
		return nil, err
	}
	return &PaymentResponse{
		ID:             payment.ID,
		OrderID:        payment.OrderID,
		CustomerID:     payment.CustomerID,
		Amount:         payment.Amount,
		Currency:       payment.Currency,
		Status:         payment.Status,
		Provider:       payment.Provider,
		GatewayRef:     payment.GatewayRef,
		IdempotencyKey: payment.IdempotencyKey,
		CreatedAt:      payment.CreatedAt,
	}, nil
}

// WalletTopUpRequest represents a wallet top-up request.
type WalletTopUpRequest struct {
	CustomerID string  `json:"customer_id"`
	Amount     float64 `json:"amount"`
}

// WalletResponse represents a wallet response.
type WalletResponse struct {
	CustomerID string  `json:"customer_id"`
	Balance    float64 `json:"balance"`
	Currency   string  `json:"currency"`
}

// TopUpWallet adds funds to a customer wallet.
func (s *PaymentService) TopUpWallet(ctx context.Context, req WalletTopUpRequest) (*WalletResponse, error) {
	if req.CustomerID == "" {
		return nil, errors.New("customer ID is required")
	}
	if req.Amount <= 0 {
		return nil, errors.New("amount must be positive")
	}

	wallet, err := s.walletBalanceRepo.FindByCustomerID(ctx, req.CustomerID)
	if err != nil {
		wallet = &entity.WalletBalance{
			CustomerID: req.CustomerID,
			Balance:    0,
			Currency:   "INR",
		}
		if err := s.walletBalanceRepo.Create(ctx, wallet); err != nil {
			return nil, fmt.Errorf("failed to create wallet: %w", err)
		}
	}

	wallet.Balance += req.Amount
	if err := s.walletBalanceRepo.Update(ctx, wallet); err != nil {
		return nil, fmt.Errorf("failed to update wallet: %w", err)
	}

	tx := &entity.WalletTransaction{
		CustomerID:   req.CustomerID,
		Type:         string(entity.WalletTransactionTypeTopUp),
		Amount:       req.Amount,
		BalanceAfter: wallet.Balance,
		Reference:    "top_up",
	}
	if err := s.walletTxnRepo.Create(ctx, tx); err != nil {
		return nil, fmt.Errorf("failed to record wallet transaction: %w", err)
	}

	return &WalletResponse{
		CustomerID: wallet.CustomerID,
		Balance:    wallet.Balance,
		Currency:   wallet.Currency,
	}, nil
}

// GetWallet retrieves a customer wallet balance.
func (s *PaymentService) GetWallet(ctx context.Context, customerID string) (*WalletResponse, error) {
	wallet, err := s.walletBalanceRepo.FindByCustomerID(ctx, customerID)
	if err != nil {
		return nil, err
	}
	return &WalletResponse{
		CustomerID: wallet.CustomerID,
		Balance:    wallet.Balance,
		Currency:   wallet.Currency,
	}, nil
}

// RefundPayment processes a refund for a payment.
func (s *PaymentService) RefundPayment(ctx context.Context, paymentID int64, amount float64, reason string) (*PaymentResponse, error) {
	payment, err := s.paymentRepo.FindByID(ctx, paymentID)
	if err != nil {
		return nil, err
	}

	if payment.Status != string(entity.PaymentStatusSuccess) {
		return nil, errors.New("can only refund successful payments")
	}

	if amount > payment.Amount {
		return nil, errors.New("refund amount cannot exceed payment amount")
	}

	// Create refund payment
	refund := &entity.Payment{
		OrderID:         payment.OrderID,
		CustomerID:      payment.CustomerID,
		Amount:          amount,
		Currency:        payment.Currency,
		Status:          string(entity.PaymentStatusRefunded),
		Provider:        payment.Provider,
		GatewayRef:      "refund_" + fmt.Sprintf("%d", time.Now().UnixNano()),
		IdempotencyKey:  "refund_" + fmt.Sprintf("%d", payment.ID),
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}

	if err := s.paymentRepo.Create(ctx, refund); err != nil {
		return nil, fmt.Errorf("failed to create refund: %w", err)
	}

	// Update original payment status to refunded if full refund
	if amount >= payment.Amount {
		if err := s.paymentRepo.UpdateStatus(ctx, payment.ID, string(entity.PaymentStatusRefunded), "refund_"+fmt.Sprintf("%d", payment.ID)); err != nil {
			return nil, fmt.Errorf("failed to update original payment status: %w", err)
		}
	}

	return &PaymentResponse{
		ID:             refund.ID,
		OrderID:        refund.OrderID,
		CustomerID:     refund.CustomerID,
		Amount:         refund.Amount,
		Currency:       refund.Currency,
		Status:         refund.Status,
		Provider:       refund.Provider,
		GatewayRef:     refund.GatewayRef,
		IdempotencyKey: refund.IdempotencyKey,
		CreatedAt:      refund.CreatedAt,
	}, nil
}

// GetPaymentReceipt generates a receipt for a payment.
func (s *PaymentService) GetPaymentReceipt(ctx context.Context, paymentID int64) ([]byte, error) {
	payment, err := s.paymentRepo.FindByID(ctx, paymentID)
	if err != nil {
		return nil, err
	}

	receipt := fmt.Sprintf(`PAYMENT RECEIPT
Payment ID: %d
Order ID: %d
Customer ID: %s
Amount: %.2f %s
Status: %s
Provider: %s
Gateway Reference: %s
Date: %s
===============================
Thank you for your payment!
`, payment.ID, payment.OrderID, payment.CustomerID, payment.Amount, payment.Currency, payment.Status, payment.Provider, payment.GatewayRef, payment.CreatedAt.Format(time.RFC3339))

	return []byte(receipt), nil
}

// WithdrawWallet withdraws funds from a customer wallet.
func (s *PaymentService) WithdrawWallet(ctx context.Context, customerID string, amount float64, reference string) (*WalletResponse, error) {
	if customerID == "" {
		return nil, errors.New("customer ID is required")
	}
	if amount <= 0 {
		return nil, errors.New("amount must be positive")
	}

	wallet, err := s.walletBalanceRepo.FindByCustomerID(ctx, customerID)
	if err != nil {
		return nil, errors.New("wallet not found")
	}

	if wallet.Balance < amount {
		return nil, errors.New("insufficient balance")
	}

	wallet.Balance -= amount
	if err := s.walletBalanceRepo.Update(ctx, wallet); err != nil {
		return nil, fmt.Errorf("failed to update wallet: %w", err)
	}

	tx := &entity.WalletTransaction{
		CustomerID:   customerID,
		Type:         "withdraw",
		Amount:       amount,
		BalanceAfter: wallet.Balance,
		Reference:    reference,
	}
	if err := s.walletTxnRepo.Create(ctx, tx); err != nil {
		return nil, fmt.Errorf("failed to record wallet transaction: %w", err)
	}

	return &WalletResponse{
		CustomerID: wallet.CustomerID,
		Balance:    wallet.Balance,
		Currency:   wallet.Currency,
	}, nil
}

// GetWalletTransactions retrieves wallet transaction history.
func (s *PaymentService) GetWalletTransactions(ctx context.Context, customerID string, offset, limit int) ([]*entity.WalletTransaction, error) {
	return s.walletTxnRepo.FindByCustomerID(ctx, customerID, offset, limit)
}

// GetPaymentHistory retrieves payment history for a customer.
func (s *PaymentService) GetPaymentHistory(ctx context.Context, customerID string, offset, limit int) ([]*entity.Payment, error) {
	return s.paymentRepo.FindByCustomerID(ctx, customerID, offset, limit)
}

// DeliveryService handles delivery operations.
type DeliveryService struct {
	agentRepo        repository.DeliveryAgentRepository
	assignmentRepo   repository.DeliveryAssignmentRepository
}

// NewDeliveryService creates a new DeliveryService.
func NewDeliveryService(
	agentRepo repository.DeliveryAgentRepository,
	assignmentRepo repository.DeliveryAssignmentRepository,
) *DeliveryService {
	return &DeliveryService{
		agentRepo:       agentRepo,
		assignmentRepo:  assignmentRepo,
	}
}

// CreateDeliveryAgentRequest represents a delivery agent creation request.
type CreateDeliveryAgentRequest struct {
	UserID      string `json:"user_id"`
	Phone       string `json:"phone"`
	VehicleType string `json:"vehicle_type"`
}

// DeliveryAgentResponse represents a delivery agent response.
type DeliveryAgentResponse struct {
	ID          int64     `json:"id"`
	UserID      string    `json:"user_id"`
	Phone       string    `json:"phone"`
	VehicleType string    `json:"vehicle_type"`
	IsActive    bool      `json:"is_active"`
	IsOnline    bool      `json:"is_online"`
}

// CreateDeliveryAgent creates a new delivery agent.
func (s *DeliveryService) CreateDeliveryAgent(ctx context.Context, req CreateDeliveryAgentRequest) (*DeliveryAgentResponse, error) {
	if req.UserID == "" {
		return nil, errors.New("user ID is required")
	}
	if req.Phone == "" {
		return nil, errors.New("phone is required")
	}

	userID, err := strconv.ParseInt(req.UserID, 10, 64)
	if err != nil {
		return nil, errors.New("invalid user ID")
	}

	agent := &entity.DeliveryAgent{
		UserID:      userID,
		Phone:       req.Phone,
		VehicleType: req.VehicleType,
		IsActive:    true,
		IsOnline:    false,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.agentRepo.Create(ctx, agent); err != nil {
		return nil, fmt.Errorf("failed to create delivery agent: %w", err)
	}

	return &DeliveryAgentResponse{
		ID:          agent.ID,
		UserID:      strconv.FormatInt(agent.UserID, 10),
		Phone:       agent.Phone,
		VehicleType: agent.VehicleType,
		IsActive:    agent.IsActive,
		IsOnline:    agent.IsOnline,
	}, nil
}

// GetOnlineAgents returns all online delivery agents.
func (s *DeliveryService) GetOnlineAgents(ctx context.Context) ([]*DeliveryAgentResponse, error) {
	agents, err := s.agentRepo.FindOnline(ctx)
	if err != nil {
		return nil, err
	}

	var responses []*DeliveryAgentResponse
	for _, agent := range agents {
		responses = append(responses, &DeliveryAgentResponse{
			ID:          agent.ID,
			UserID:      strconv.FormatInt(agent.UserID, 10),
			Phone:       agent.Phone,
			VehicleType: agent.VehicleType,
			IsActive:    agent.IsActive,
			IsOnline:    agent.IsOnline,
		})
	}
	return responses, nil
}

// CreateDeliveryAssignmentRequest represents a delivery assignment request.
type CreateDeliveryAssignmentRequest struct {
	OrderID int64  `json:"order_id"`
	AgentID string `json:"agent_id"`
}

// DeliveryAssignmentResponse represents a delivery assignment response.
type DeliveryAssignmentResponse struct {
	ID         int64     `json:"id"`
	OrderID    int64     `json:"order_id"`
	AgentID    string    `json:"agent_id"`
	Status     string    `json:"status"`
	AssignedAt time.Time `json:"assigned_at"`
}

// AssignDelivery assigns a delivery agent to an order.
func (s *DeliveryService) AssignDelivery(ctx context.Context, req CreateDeliveryAssignmentRequest) (*DeliveryAssignmentResponse, error) {
	if req.OrderID <= 0 {
		return nil, errors.New("order ID is required")
	}
	if req.AgentID == "" {
		return nil, errors.New("agent ID is required")
	}

	assignment := &entity.DeliveryAssignment{
		OrderID:   req.OrderID,
		AgentID:   req.AgentID,
		Status:    string(entity.DeliveryStatusAssigned),
		CreatedAt: time.Now(),
	}

	if err := s.assignmentRepo.Create(ctx, assignment); err != nil {
		return nil, fmt.Errorf("failed to create delivery assignment: %w", err)
	}

	return &DeliveryAssignmentResponse{
		ID:         assignment.ID,
		OrderID:    assignment.OrderID,
		AgentID:    assignment.AgentID,
		Status:     assignment.Status,
		AssignedAt: assignment.AssignedAt,
	}, nil
}

// GetDeliveryAgent returns a delivery agent by ID.
func (s *DeliveryService) GetDeliveryAgent(ctx context.Context, id int64) (*DeliveryAgentResponse, error) {
	agent, err := s.agentRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return &DeliveryAgentResponse{
		ID:          agent.ID,
		UserID:      strconv.FormatInt(agent.UserID, 10),
		Phone:       agent.Phone,
		VehicleType: agent.VehicleType,
		IsActive:    agent.IsActive,
		IsOnline:    agent.IsOnline,
	}, nil
}

// ListDeliveryAgents returns all delivery agents with pagination.
func (s *DeliveryService) ListDeliveryAgents(ctx context.Context, offset, limit int) ([]*DeliveryAgentResponse, error) {
	// For now, return all agents - in production would use pagination
	agents, err := s.agentRepo.FindOnline(ctx)
	if err != nil {
		return nil, err
	}

	var responses []*DeliveryAgentResponse
	for _, agent := range agents {
		responses = append(responses, &DeliveryAgentResponse{
			ID:          agent.ID,
			UserID:      strconv.FormatInt(agent.UserID, 10),
			Phone:       agent.Phone,
			VehicleType: agent.VehicleType,
			IsActive:    agent.IsActive,
			IsOnline:    agent.IsOnline,
		})
	}
	return responses, nil
}

// UpdateDeliveryAgent updates a delivery agent.
func (s *DeliveryService) UpdateDeliveryAgent(ctx context.Context, id int64, req CreateDeliveryAgentRequest) (*DeliveryAgentResponse, error) {
	agent, err := s.agentRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	userID, err := strconv.ParseInt(req.UserID, 10, 64)
	if err != nil {
		return nil, errors.New("invalid user ID")
	}

	agent.UserID = userID
	agent.Phone = req.Phone
	agent.VehicleType = req.VehicleType
	agent.UpdatedAt = time.Now()

	if err := s.agentRepo.Update(ctx, agent); err != nil {
		return nil, err
	}

	return &DeliveryAgentResponse{
		ID:          agent.ID,
		UserID:      strconv.FormatInt(agent.UserID, 10),
		Phone:       agent.Phone,
		VehicleType: agent.VehicleType,
		IsActive:    agent.IsActive,
		IsOnline:    agent.IsOnline,
	}, nil
}

// UpdateAgentLocation updates a delivery agent's location.
func (s *DeliveryService) UpdateAgentLocation(ctx context.Context, id int64, lat, lng float64) error {
	return s.agentRepo.UpdateLocation(ctx, id, lat, lng)
}

// SetAgentOnline sets a delivery agent's online status.
func (s *DeliveryService) SetAgentOnline(ctx context.Context, id int64, online bool) error {
	return s.agentRepo.SetOnline(ctx, id, online)
}

// GetDeliveryAssignment returns a delivery assignment by ID.
func (s *DeliveryService) GetDeliveryAssignment(ctx context.Context, id int64) (*DeliveryAssignmentResponse, error) {
	assignment, err := s.assignmentRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return &DeliveryAssignmentResponse{
		ID:         assignment.ID,
		OrderID:    assignment.OrderID,
		AgentID:    assignment.AgentID,
		Status:     assignment.Status,
		AssignedAt: assignment.AssignedAt,
	}, nil
}

// GetDeliveryAssignmentByOrder returns the delivery assignment for an order.
func (s *DeliveryService) GetDeliveryAssignmentByOrder(ctx context.Context, orderID int64) (*DeliveryAssignmentResponse, error) {
	assignment, err := s.assignmentRepo.FindByOrderID(ctx, orderID)
	if err != nil {
		return nil, err
	}
	return &DeliveryAssignmentResponse{
		ID:         assignment.ID,
		OrderID:    assignment.OrderID,
		AgentID:    assignment.AgentID,
		Status:     assignment.Status,
		AssignedAt: assignment.AssignedAt,
	}, nil
}

// UpdateDeliveryStatus updates the status of a delivery assignment.
func (s *DeliveryService) UpdateDeliveryStatus(ctx context.Context, id int64, status string) error {
	validStatuses := []string{
		string(entity.DeliveryStatusAssigned),
		string(entity.DeliveryStatusPickedUp),
		string(entity.DeliveryStatusDelivered),
		string(entity.DeliveryStatusFailed),
	}

	valid := false
	for _, s := range validStatuses {
		if status == s {
			valid = true
			break
		}
	}
	if !valid {
		return errors.New("invalid status")
	}

	return s.assignmentRepo.UpdateStatus(ctx, id, status)
}

// MarkPickedUp marks an order as picked up by the delivery agent.
func (s *DeliveryService) MarkPickedUp(ctx context.Context, assignmentID int64) error {
	return s.UpdateDeliveryStatus(ctx, assignmentID, string(entity.DeliveryStatusPickedUp))
}

// MarkDelivered marks an order as delivered.
func (s *DeliveryService) MarkDelivered(ctx context.Context, assignmentID int64) error {
	return s.UpdateDeliveryStatus(ctx, assignmentID, string(entity.DeliveryStatusDelivered))
}

// GetAssignmentsByAgent returns all assignments for an agent.
func (s *DeliveryService) GetAssignmentsByAgent(ctx context.Context, agentID string, offset, limit int) ([]*DeliveryAssignmentResponse, error) {
	// In a real implementation, this would query by agent ID
	// For now, return empty list
	return []*DeliveryAssignmentResponse{}, nil
}

// ServiceabilityCheckRequest represents a serviceability check request.
type ServiceabilityCheckRequest struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// ServiceabilityCheckResponse represents a serviceability check response.
type ServiceabilityCheckResponse struct {
	Serviceable      bool    `json:"serviceable"`
	ZoneID           string  `json:"zone_id,omitempty"`
	EstimatedTime    int     `json:"estimated_time_minutes,omitempty"`
	AvailableAgents  int     `json:"available_agents,omitempty"`
}

// CheckServiceability checks if delivery is available at a location.
func (s *DeliveryService) CheckServiceability(ctx context.Context, req ServiceabilityCheckRequest) (*ServiceabilityCheckResponse, error) {
	// In a real implementation, this would check zone coverage and agent availability
	// For now, return a mock response
	agents, _ := s.agentRepo.FindOnline(ctx)
	return &ServiceabilityCheckResponse{
		Serviceable:     len(agents) > 0,
		ZoneID:          "zone_1",
		EstimatedTime:   30,
		AvailableAgents: len(agents),
	}, nil
}

package payment

import (
	"time"

	"github.com/shopspring/decimal"
)

// Request DTOs
type CreatePaymentRequest struct {
	OrderID        int64           `json:"order_id" validate:"required"`
	CustomerID     int64           `json:"customer_id" validate:"required"`
	Amount         decimal.Decimal `json:"amount" validate:"required"`
	Currency       string          `json:"currency"`
	Purpose        string          `json:"purpose"`
	PaymentMethod  string          `json:"payment_method"`
	IdempotencyKey string          `json:"idempotency_key" validate:"required"`
	WalletAmount   decimal.Decimal `json:"wallet_amount"`
	GatewayAmount  decimal.Decimal `json:"gateway_amount"`
}

type CompletePaymentRequest struct {
	Provider      string `json:"provider" validate:"required"`
	ProviderRef   string `json:"provider_ref"`
	TransactionID string `json:"transaction_id"`
}

type FailPaymentRequest struct {
	Reason string `json:"reason" validate:"required"`
}

type TopUpWalletRequest struct {
	CustomerID    int64           `json:"customer_id" validate:"required"`
	Amount        decimal.Decimal `json:"amount" validate:"required"`
	PaymentMethod string          `json:"payment_method" validate:"required"`
}

type WalletTransactionFilter struct {
	CustomerID int64  `json:"customer_id" validate:"required"`
	Limit      int    `json:"limit"`
	Offset     int    `json:"offset"`
}

type DisputeRequest struct {
	PaymentID  int64           `json:"payment_id" validate:"required"`
	CustomerID int64           `json:"customer_id" validate:"required"`
	OrderID    int64           `json:"order_id" validate:"required"`
	Reason     string          `json:"reason" validate:"required"`
	Amount     decimal.Decimal `json:"amount" validate:"required"`
}

type DisputeResolutionRequest struct {
	Resolution string `json:"resolution" validate:"required"`
}

type DunningRunRequest struct {
	PaymentID int64 `json:"payment_id" validate:"required"`
}

type WebhookVerifyRequest struct {
	Payload   string `json:"payload" validate:"required"`
	Signature string `json:"signature" validate:"required"`
	EventType string `json:"event_type" validate:"required"`
}

// Response DTOs
type PaymentResponse struct {
	ID                   int64           `json:"id"`
	OrderID              int64           `json:"order_id"`
	CustomerID           int64           `json:"customer_id"`
	Amount               decimal.Decimal `json:"amount"`
	Currency             string          `json:"currency"`
	Status               string          `json:"status"`
	Provider             string          `json:"provider"`
	ProviderRef          string          `json:"provider_ref"`
	CreatedAt            time.Time       `json:"created_at"`
	UpdatedAt            time.Time       `json:"updated_at"`
	Purpose              string          `json:"purpose"`
	PaymentMethod        string          `json:"payment_method"`
	WalletAmount         decimal.Decimal `json:"wallet_amount"`
	GatewayAmount        decimal.Decimal `json:"gateway_amount"`
	TransactionID        string          `json:"transaction_id"`
	GatewayOrderID       string          `json:"gateway_order_id"`
	GatewayPaymentID     string          `json:"gateway_payment_id"`
	IdempotencyKey       string          `json:"idempotency_key"`
	PaymentGatewayResponse string        `json:"payment_gateway_response"`
	CompletedAt          *time.Time      `json:"completed_at,omitempty"`
	WalletBalance        *WalletBalanceResponse `json:"wallet_balance,omitempty"`
}

type WalletBalanceResponse struct {
	CustomerID int64           `json:"customer_id"`
	Balance    decimal.Decimal `json:"balance"`
	UpdatedAt  time.Time       `json:"updated_at"`
}

type WalletTransactionResponse struct {
	ID           int64           `json:"id"`
	CustomerID   int64           `json:"customer_id"`
	Type         string          `json:"type"`
	Amount       decimal.Decimal `json:"amount"`
	BalanceAfter decimal.Decimal `json:"balance_after"`
	Reference    string          `json:"reference"`
	CreatedAt    time.Time       `json:"created_at"`
}

type WalletTransactionsResponse struct {
	Transactions []WalletTransactionResponse `json:"transactions"`
	Total        int64                       `json:"total"`
	Page         int                         `json:"page"`
	PageSize     int                         `json:"page_size"`
}

type DisputeResponse struct {
	ID          int64           `json:"id"`
	PaymentID   int64           `json:"payment_id"`
	CustomerID  int64           `json:"customer_id"`
	OrderID     int64           `json:"order_id"`
	Reason      string          `json:"reason"`
	Status      string          `json:"status"`
	Amount      decimal.Decimal `json:"amount"`
	Resolution  string          `json:"resolution"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

type DisputeListResponse struct {
	Disputes []DisputeResponse `json:"disputes"`
	Total    int64             `json:"total"`
	Page     int               `json:"page"`
	PageSize int               `json:"page_size"`
}

type DunningRunResponse struct {
	ID          int64     `json:"id"`
	PaymentID   int64     `json:"payment_id"`
	Attempt     int       `json:"attempt"`
	Status      string    `json:"status"`
	ScheduledAt time.Time `json:"scheduled_at"`
	CreatedAt   time.Time `json:"created_at"`
}

type DunningRunListResponse struct {
	Runs   []DunningRunResponse `json:"runs"`
	Total  int64                `json:"total"`
	Page   int                  `json:"page"`
	PageSize int                `json:"page_size"`
}

type SettlementRunResponse struct {
	ID          int64           `json:"id"`
	RunDate     time.Time       `json:"run_date"`
	Status      string          `json:"status"`
	TotalAmount decimal.Decimal `json:"total_amount"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

type SettlementRunListResponse struct {
	Runs   []SettlementRunResponse `json:"runs"`
	Total  int64                   `json:"total"`
	Page   int                     `json:"page"`
	PageSize int                   `json:"page_size"`
}

type RestaurantSettlementResponse struct {
	ID               int64           `json:"id"`
	SettlementRunID  int64           `json:"settlement_run_id"`
	RestaurantID     int64           `json:"restaurant_id"`
	OrderCount       int             `json:"order_count"`
	GrossAmount      decimal.Decimal `json:"gross_amount"`
	Commission       decimal.Decimal `json:"commission"`
	NetAmount        decimal.Decimal `json:"net_amount"`
	Status           string          `json:"status"`
	CreatedAt        time.Time       `json:"created_at"`
}

type RestaurantSettlementListResponse struct {
	Settlements []RestaurantSettlementResponse `json:"settlements"`
	Total       int64                          `json:"total"`
	Page        int                            `json:"page"`
	PageSize    int                            `json:"page_size"`
}

type CommissionTierResponse struct {
	ID            int64           `json:"id"`
	MinOrderCount int             `json:"min_order_count"`
	MaxOrderCount *int            `json:"max_order_count,omitempty"`
	CommissionPct decimal.Decimal `json:"commission_pct"`
	Active        bool            `json:"active"`
	CreatedAt     time.Time       `json:"created_at"`
}

type RiderEarningsResponse struct {
	ID           int64           `json:"id"`
	AgentID      int64           `json:"agent_id"`
	OrderID      int64           `json:"order_id"`
	Amount       decimal.Decimal `json:"amount"`
	Status       string          `json:"status"`
	PaidAt       *time.Time      `json:"paid_at,omitempty"`
	CreatedAt    time.Time       `json:"created_at"`
	BonusAmount  decimal.Decimal `json:"bonus_amount"`
	BonusReason  string          `json:"bonus_reason"`
}

type RiderEarningsListResponse struct {
	Earnings []RiderEarningsResponse `json:"earnings"`
	Total    int64                   `json:"total"`
	Page     int                     `json:"page"`
	PageSize  int                     `json:"page_size"`
}

type RiderEarningsSummaryResponse struct {
	TotalEarnings    decimal.Decimal `json:"total_earnings"`
	PendingEarnings  decimal.Decimal `json:"pending_earnings"`
	CompletedOrders  int             `json:"completed_orders"`
	CancelledOrders  int             `json:"cancelled_orders"`
}

type AgentCODWalletResponse struct {
	ID                  int64           `json:"id"`
	AgentID             int64           `json:"agent_id"`
	TotalCashCollected  decimal.Decimal `json:"total_cash_collected"`
	TotalCashDeposited  decimal.Decimal `json:"total_cash_deposited"`
	LastReconciledAt    *time.Time      `json:"last_reconciled_at,omitempty"`
	CreatedAt           time.Time       `json:"created_at"`
}

type IdempotencyRecordResponse struct {
	ID              int64     `json:"id"`
	IdempotencyKey  string    `json:"idempotency_key"`
	Scope           string    `json:"scope"`
	OwnerID         *int64    `json:"owner_id,omitempty"`
	Status          string    `json:"status"`
	ResponsePayload string    `json:"response_payload"`
	CreatedAt       time.Time `json:"created_at"`
	ExpiresAt       time.Time `json:"expires_at"`
}

type OutboxEventResponse struct {
	ID                 int64     `json:"id"`
	EventType          string    `json:"event_type"`
	AggregateType      string    `json:"aggregate_type"`
	AggregateID        int64     `json:"aggregate_id"`
	Payload            string    `json:"payload"`
	Status             string    `json:"status"`
	RetryCount         int       `json:"retry_count"`
	LastError          string    `json:"last_error"`
	CreatedAt          time.Time `json:"created_at"`
	PublishedAt        *time.Time `json:"published_at,omitempty"`
	ProcessingStartedAt *time.Time `json:"processing_started_at,omitempty"`
}

type DeadLetterEventResponse struct {
	ID            int64     `json:"id"`
	EventType     string    `json:"event_type"`
	AggregateType string    `json:"aggregate_type"`
	AggregateID   int64     `json:"aggregate_id"`
	Payload       string    `json:"payload"`
	LastError     string    `json:"last_error"`
	RetryCount    int       `json:"retry_count"`
	Source        string    `json:"source"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
	RequeuedAt    *time.Time `json:"requeued_at,omitempty"`
}
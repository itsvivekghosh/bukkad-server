package payment

import (
	"time"

	"github.com/shopspring/decimal"
)

type PaymentStatus string

const (
	PaymentStatusPending    = "PENDING"
	PaymentStatusProcessing = "PROCESSING"
	PaymentStatusCompleted  = "COMPLETED"
	PaymentStatusFailed     = "FAILED"
	PaymentStatusRefunded   = "REFUNDED"
	PaymentStatusCancelled  = "CANCELLED"
)

type PaymentMethod string

const (
	PaymentMethodUPI        = "UPI"
	PaymentMethodCard       = "CARD"
	PaymentMethodNetBanking = "NET_BANKING"
	PaymentMethodWallet     = "WALLET"
	PaymentMethodCOD        = "COD"
)

type PaymentPurpose string

const (
	PaymentPurposeOrder    = "ORDER"
	PaymentPurposeWallet   = "WALLET_TOPUP"
	PaymentPurposeRefund   = "REFUND"
	PaymentPurposeDelivery = "DELIVERY"
)

type Payment struct {
	ID                     int64           `json:"id" db:"id"`
	OrderID                int64           `json:"order_id" db:"order_id"`
	CustomerID             int64           `json:"customer_id" db:"customer_id"`
	Amount                 decimal.Decimal `json:"amount" db:"amount"`
	Currency               string          `json:"currency" db:"currency"`
	Status                 PaymentStatus   `json:"status" db:"status"`
	Provider               string          `json:"provider" db:"provider"`
	ProviderRef            string          `json:"provider_ref" db:"provider_ref"`
	CreatedAt              time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt              time.Time       `json:"updated_at" db:"updated_at"`
	Purpose                PaymentPurpose  `json:"purpose" db:"purpose"`
	PaymentMethod          PaymentMethod   `json:"payment_method" db:"payment_method"`
	WalletAmount           decimal.Decimal `json:"wallet_amount" db:"wallet_amount"`
	GatewayAmount          decimal.Decimal `json:"gateway_amount" db:"gateway_amount"`
	TransactionID          string          `json:"transaction_id" db:"transaction_id"`
	GatewayOrderID         string          `json:"gateway_order_id" db:"gateway_order_id"`
	GatewayPaymentID       string          `json:"gateway_payment_id" db:"gateway_payment_id"`
	IdempotencyKey         string          `json:"idempotency_key" db:"idempotency_key"`
	PaymentGatewayResponse string          `json:"payment_gateway_response" db:"payment_gateway_response"`
	CompletedAt            *time.Time      `json:"completed_at,omitempty" db:"completed_at"`
}

type WalletBalance struct {
	ID         int64           `json:"id" db:"id"`
	CustomerID int64           `json:"customer_id" db:"customer_id"`
	Balance    decimal.Decimal `json:"balance" db:"balance"`
	UpdatedAt  time.Time       `json:"updated_at" db:"updated_at"`
}

type WalletTransaction struct {
	ID           int64           `json:"id" db:"id"`
	CustomerID   int64           `json:"customer_id" db:"customer_id"`
	Type         string          `json:"type" db:"type"`
	Amount       decimal.Decimal `json:"amount" db:"amount"`
	BalanceAfter decimal.Decimal `json:"balance_after" db:"balance_after"`
	Reference    string          `json:"reference" db:"reference"`
	CreatedAt    time.Time       `json:"created_at" db:"created_at"`
}

type WalletTransactionType string

const (
	WalletTypeCredit  = "CREDIT"
	WalletTypeDebit   = "DEBIT"
	WalletTypeRefund  = "REFUND"
	WalletTypeTopup   = "TOPUP"
	WalletTypePayment = "PAYMENT"
)

type Dispute struct {
	ID         int64           `json:"id" db:"id"`
	PaymentID  int64           `json:"payment_id" db:"payment_id"`
	CustomerID int64           `json:"customer_id" db:"customer_id"`
	OrderID    int64           `json:"order_id" db:"order_id"`
	Reason     string          `json:"reason" db:"reason"`
	Status     string          `json:"status" db:"status"`
	Amount     decimal.Decimal `json:"amount" db:"amount"`
	Resolution string          `json:"resolution" db:"resolution"`
	CreatedAt  time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time       `json:"updated_at" db:"updated_at"`
}

type DunningRun struct {
	ID          int64     `json:"id" db:"id"`
	PaymentID   int64     `json:"payment_id" db:"payment_id"`
	Attempt     int       `json:"attempt" db:"attempt"`
	Status      string    `json:"status" db:"status"`
	ScheduledAt time.Time `json:"scheduled_at" db:"scheduled_at"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

type SettlementRun struct {
	ID          int64           `json:"id" db:"id"`
	RunDate     time.Time       `json:"run_date" db:"run_date"`
	Status      string          `json:"status" db:"status"`
	TotalAmount decimal.Decimal `json:"total_amount" db:"total_amount"`
	CreatedAt   time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at" db:"updated_at"`
}

type RestaurantSettlement struct {
	ID              int64           `json:"id" db:"id"`
	SettlementRunID int64           `json:"settlement_run_id" db:"settlement_run_id"`
	RestaurantID    int64           `json:"restaurant_id" db:"restaurant_id"`
	RestaurantUUID  *string         `json:"restaurant_uuid,omitempty" db:"restaurant_uuid"`
	OrderCount      int             `json:"order_count" db:"order_count"`
	GrossAmount     decimal.Decimal `json:"gross_amount" db:"gross_amount"`
	Commission      decimal.Decimal `json:"commission" db:"commission"`
	NetAmount       decimal.Decimal `json:"net_amount" db:"net_amount"`
	Status          string          `json:"status" db:"status"`
	CreatedAt       time.Time       `json:"created_at" db:"created_at"`
}

type AgentCODWallet struct {
	ID                 int64           `json:"id" db:"id"`
	AgentID            int64           `json:"agent_id" db:"agent_id"`
	TotalCashCollected decimal.Decimal `json:"total_cash_collected" db:"total_cash_collected"`
	TotalCashDeposited decimal.Decimal `json:"total_cash_deposited" db:"total_cash_deposited"`
	LastReconciledAt   *time.Time      `json:"last_reconciled_at,omitempty" db:"last_reconciled_at"`
	CreatedAt          time.Time       `json:"created_at" db:"created_at"`
}

type RiderEarnings struct {
	ID          int64           `json:"id" db:"id"`
	AgentID     int64           `json:"agent_id" db:"agent_id"`
	OrderID     int64           `json:"order_id" db:"order_id"`
	Amount      decimal.Decimal `json:"amount" db:"amount"`
	Status      string          `json:"status" db:"status"`
	PaidAt      *time.Time      `json:"paid_at,omitempty" db:"paid_at"`
	CreatedAt   time.Time       `json:"created_at" db:"created_at"`
	BonusAmount decimal.Decimal `json:"bonus_amount" db:"bonus_amount"`
	BonusReason string          `json:"bonus_reason" db:"bonus_reason"`
}

type CommissionTier struct {
	ID            int64           `json:"id" db:"id"`
	MinOrderCount int             `json:"min_order_count" db:"min_order_count"`
	MaxOrderCount *int            `json:"max_order_count,omitempty" db:"max_order_count"`
	CommissionPct decimal.Decimal `json:"commission_pct" db:"commission_pct"`
	Active        bool            `json:"active" db:"active"`
	CreatedAt     time.Time       `json:"created_at" db:"created_at"`
}

type IdempotencyRecord struct {
	ID              int64     `json:"id" db:"id"`
	IdempotencyKey  string    `json:"idempotency_key" db:"idempotency_key"`
	Scope           string    `json:"scope" db:"scope"`
	OwnerID         *int64    `json:"owner_id,omitempty" db:"owner_id"`
	Status          string    `json:"status" db:"status"`
	ResponsePayload string    `json:"response_payload" db:"response_payload"`
	CreatedAt       time.Time `json:"created_at" db:"created_at"`
	ExpiresAt       time.Time `json:"expires_at" db:"expires_at"`
}

type OutboxEvent struct {
	ID                  int64      `json:"id" db:"id"`
	EventType           string     `json:"event_type" db:"event_type"`
	AggregateType       string     `json:"aggregate_type" db:"aggregate_type"`
	AggregateID         int64      `json:"aggregate_id" db:"aggregate_id"`
	Payload             string     `json:"payload" db:"payload"`
	Status              string     `json:"status" db:"status"`
	RetryCount          int        `json:"retry_count" db:"retry_count"`
	LastError           string     `json:"last_error" db:"last_error"`
	CreatedAt           time.Time  `json:"created_at" db:"created_at"`
	PublishedAt         *time.Time `json:"published_at,omitempty" db:"published_at"`
	ProcessingStartedAt *time.Time `json:"processing_started_at,omitempty" db:"processing_started_at"`
}

type DeadLetterEvent struct {
	ID            int64      `json:"id" db:"id"`
	EventType     string     `json:"event_type" db:"event_type"`
	AggregateType string     `json:"aggregate_type" db:"aggregate_type"`
	AggregateID   int64      `json:"aggregate_id" db:"aggregate_id"`
	Payload       string     `json:"payload" db:"payload"`
	LastError     string     `json:"last_error" db:"last_error"`
	RetryCount    int        `json:"retry_count" db:"retry_count"`
	Source        string     `json:"source" db:"source"`
	Status        string     `json:"status" db:"status"`
	CreatedAt     time.Time  `json:"created_at" db:"created_at"`
	RequeuedAt    *time.Time `json:"requeued_at,omitempty" db:"requeued_at"`
}

type SagaInstance struct {
	ID          int64     `json:"id" db:"id"`
	SagaType    string    `json:"saga_type" db:"saga_type"`
	SagaID      string    `json:"saga_id" db:"saga_id"`
	CurrentStep string    `json:"current_step" db:"current_step"`
	Status      string    `json:"status" db:"status"`
	Payload     string    `json:"payload" db:"payload"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

type SagaStep struct {
	ID                  int64     `json:"id" db:"id"`
	SagaInstanceID      int64     `json:"saga_instance_id" db:"saga_instance_id"`
	StepOrder           int       `json:"step_order" db:"step_order"`
	StepName            string    `json:"step_name" db:"step_name"`
	Status              string    `json:"status" db:"status"`
	Payload             string    `json:"payload" db:"payload"`
	CompensationPayload string    `json:"compensation_payload" db:"compensation_payload"`
	ErrorMessage        string    `json:"error_message" db:"error_message"`
	CreatedAt           time.Time `json:"created_at" db:"created_at"`
	UpdatedAt           time.Time `json:"updated_at" db:"updated_at"`
}

type PaymentCreateRequest struct {
	OrderID        int64           `json:"order_id" validate:"required"`
	CustomerID     int64           `json:"customer_id" validate:"required"`
	Amount         decimal.Decimal `json:"amount" validate:"required"`
	Currency       string          `json:"currency"`
	Purpose        PaymentPurpose  `json:"purpose"`
	PaymentMethod  PaymentMethod   `json:"payment_method"`
	IdempotencyKey string          `json:"idempotency_key" validate:"required"`
	WalletAmount   decimal.Decimal `json:"wallet_amount"`
	GatewayAmount  decimal.Decimal `json:"gateway_amount"`
}

type PaymentResponse struct {
	*Payment
	WalletBalance *WalletBalance `json:"wallet_balance,omitempty"`
}

func NewDecimalFromString(s string) decimal.Decimal {
	d, _ := decimal.NewFromString(s)
	return d
}

package model

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// Admin role names.
const (
	RoleSuperAdmin = "super_admin"
	RoleAdmin      = "admin"
	RoleModerator  = "moderator"
	RoleSupport    = "support"
)

// PermissionWildcard grants every permission when present in a user's set.
const PermissionWildcard = "*"

// Audit log actions.
const (
	AuditActionCreate = "create"
	AuditActionUpdate = "update"
	AuditActionDelete = "delete"
	AuditActionView   = "view"
	AuditActionExport = "export"
)

// Restaurant moderation statuses.
const (
	ModerationStatusPending   = "pending"
	ModerationStatusApproved  = "approved"
	ModerationStatusRejected  = "rejected"
	ModerationStatusSuspended = "suspended"
)

// User moderation actions.
const (
	ModerationActionWarn    = "warn"
	ModerationActionSuspend = "suspend"
	ModerationActionBan     = "ban"
	ModerationActionDelete  = "delete"
)

// Dispute types (ported from Dispute.DisputeType).
const (
	DisputeTypeOrderNotReceived = "ORDER_NOT_RECEIVED"
	DisputeTypeWrongOrder       = "WRONG_ORDER"
	DisputeTypeLateDelivery     = "LATE_DELIVERY"
	DisputeTypeFoodQuality      = "FOOD_QUALITY"
	DisputeTypePaymentIssue     = "PAYMENT_ISSUE"
	DisputeTypeOther            = "OTHER"
)

// Dispute statuses (ported from Dispute.DisputeStatus).
const (
	DisputeStatusOpen           = "OPEN"
	DisputeStatusUnderReview    = "UNDER_REVIEW"
	DisputeStatusAutoResolved   = "AUTO_RESOLVED"
	DisputeStatusManualResolved = "MANUAL_RESOLVED"
	DisputeStatusClosed         = "CLOSED"
)

// Dispute resolutions (ported from Dispute.DisputeResolution).
const (
	DisputeResolutionFullRefund    = "FULL_REFUND"
	DisputeResolutionPartialRefund = "PARTIAL_REFUND"
	DisputeResolutionNoRefund      = "NO_REFUND"
	DisputeResolutionCreditIssued  = "CREDIT_ISSUED"
	DisputeResolutionEscalated     = "ESCALATED"
)

// Support ticket statuses (ported from SupportTicket.TicketStatus).
const (
	TicketStatusOpen       = "OPEN"
	TicketStatusInProgress = "IN_PROGRESS"
	TicketStatusResolved   = "RESOLVED"
	TicketStatusClosed     = "CLOSED"
)

// Support ticket priorities (ported from SupportTicket.TicketPriority).
const (
	TicketPriorityLow    = "LOW"
	TicketPriorityMedium = "MEDIUM"
	TicketPriorityHigh   = "HIGH"
)

// AdminRole represents a named role with its default permission set.
type AdminRole struct {
	ID          uuid.UUID `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	Description string    `json:"description" db:"description"`
	Permissions []string  `json:"permissions" db:"permissions"`
	IsActive    bool      `json:"is_active" db:"is_active"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// Permission represents a granular access permission (resource:action).
type Permission struct {
	ID          uuid.UUID `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	Resource    string    `json:"resource" db:"resource"`
	Action      string    `json:"action" db:"action"`
	Description string    `json:"description" db:"description"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

// Dispute represents a customer dispute against an order.
type Dispute struct {
	ID                 uuid.UUID       `json:"id" db:"id"`
	OrderID            string          `json:"order_id" db:"order_id"`
	CustomerID         uuid.UUID       `json:"customer_id" db:"customer_id"`
	Type               string          `json:"type" db:"type"`
	Status             string          `json:"status" db:"status"`
	CustomerEvidence   string          `json:"customer_evidence" db:"customer_evidence"`
	RiderEvidence      string          `json:"rider_evidence,omitempty" db:"rider_evidence"`
	RestaurantEvidence string          `json:"restaurant_evidence,omitempty" db:"restaurant_evidence"`
	ResolutionNotes    string          `json:"resolution_notes,omitempty" db:"resolution_notes"`
	Resolution         string          `json:"resolution,omitempty" db:"resolution"`
	RefundAmount       decimal.Decimal `json:"refund_amount" db:"refund_amount"`
	ResolvedByID       *uuid.UUID      `json:"resolved_by_id,omitempty" db:"resolved_by_id"`
	ResolvedAt         *time.Time      `json:"resolved_at,omitempty" db:"resolved_at"`
	CreatedAt          time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt          time.Time       `json:"updated_at" db:"updated_at"`
}

// DisputeEvidence is a piece of evidence attached to a dispute.
type DisputeEvidence struct {
	ID          uuid.UUID `json:"id" db:"id"`
	DisputeID   uuid.UUID `json:"dispute_id" db:"dispute_id"`
	SubmittedBy uuid.UUID `json:"submitted_by" db:"submitted_by"`
	Party       string    `json:"party" db:"party"` // customer, rider, restaurant
	Content     string    `json:"content" db:"content"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

// SupportTicket represents a customer support ticket.
type SupportTicket struct {
	ID              uuid.UUID `json:"id" db:"id"`
	TicketNumber    string    `json:"ticket_number" db:"ticket_number"`
	CustomerID      uuid.UUID `json:"customer_id" db:"customer_id"`
	OrderID         *string   `json:"order_id,omitempty" db:"order_id"`
	Category        string    `json:"category" db:"category"`
	Subject         string    `json:"subject" db:"subject"`
	Description     string    `json:"description,omitempty" db:"description"`
	Status          string    `json:"status" db:"status"`
	Priority        string    `json:"priority" db:"priority"`
	ResolutionNotes string    `json:"resolution_notes,omitempty" db:"resolution_notes"`
	CreatedAt       time.Time `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time `json:"updated_at" db:"updated_at"`
}

// OrderDetail is the subset of order data the admin service needs for dispute
// auto-resolution and refund clamping.
type OrderDetail struct {
	OrderID             string          `json:"order_id"`
	CustomerID          *uuid.UUID      `json:"customer_id,omitempty"`
	Status              string          `json:"status"`
	TotalAmount         decimal.Decimal `json:"total_amount"`
	DeliveredAt         *time.Time      `json:"delivered_at,omitempty"`
	EstimatedDeliveryAt *time.Time      `json:"estimated_delivery_at,omitempty"`
}

// SystemHealthSummary aggregates a set of system health samples.
type SystemHealthSummary struct {
	OverallStatus     string    `json:"overall_status"`
	Healthy           int       `json:"healthy"`
	Degraded          int       `json:"degraded"`
	Down              int       `json:"down"`
	Total             int       `json:"total"`
	AvgResponseTimeMs int       `json:"avg_response_time_ms"`
	AvgErrorRate      float64   `json:"avg_error_rate"`
	GeneratedAt       time.Time `json:"generated_at"`
}

// RevenueAggregate is a roll-up of revenue metrics for a period.
type RevenueAggregate struct {
	TotalRevenue  decimal.Decimal `json:"total_revenue"`
	TotalOrders   int             `json:"total_orders"`
	NewUsers      int             `json:"new_users"`
	ActiveUsers   int             `json:"active_users"`
	AvgOrderValue decimal.Decimal `json:"avg_order_value"`
	RetentionRate decimal.Decimal `json:"retention_rate"`
}

// FeatureFlagRules holds optional targeting rules stored as JSON on a flag.
type FeatureFlagRules struct {
	UserIDs      []string `json:"user_ids,omitempty"`
	Roles        []string `json:"roles,omitempty"`
	EmailDomains []string `json:"email_domains,omitempty"`
}

// FeatureFlagRolloutStatus represents the rollout status of a feature flag
type FeatureFlagRolloutStatus struct {
	Key            string           `json:"key"`
	Enabled        bool             `json:"enabled"`
	RolloutPct     int              `json:"rollout_pct"`
	ExposureCounts map[string]int64 `json:"exposure_counts"`
}

// DisputeRequest is the payload to file a new dispute.
type DisputeRequest struct {
	OrderID          string     `json:"order_id,omitempty"`
	CustomerID       *uuid.UUID `json:"customer_id,omitempty"`
	Type             string     `json:"type" binding:"required"`
	CustomerEvidence string     `json:"customer_evidence" binding:"required"`
}

// DisputeResolveRequest is the payload to manually resolve a dispute.
type DisputeResolveRequest struct {
	Resolution   string           `json:"resolution" binding:"required"`
	RefundAmount *decimal.Decimal `json:"refund_amount,omitempty"`
	Notes        string           `json:"notes,omitempty"`
}

// SupportTicketRequest is the payload to create a support ticket.
type SupportTicketRequest struct {
	OrderID     *string `json:"order_id,omitempty"`
	Category    string  `json:"category" binding:"required"`
	Subject     string  `json:"subject" binding:"required"`
	Description string  `json:"description,omitempty"`
	Priority    string  `json:"priority,omitempty"`
}

// SupportTicketUpdateRequest is the payload to update a ticket's status.
type SupportTicketUpdateRequest struct {
	Status          string `json:"status" binding:"required"`
	ResolutionNotes string `json:"resolution_notes,omitempty"`
}

// DisputeFilter narrows dispute listings.
type DisputeFilter struct {
	Status     *string
	Type       *string
	CustomerID *uuid.UUID
	Page       int
	PageSize   int
}

// SupportTicketFilter narrows support ticket listings.
type SupportTicketFilter struct {
	Status     *string
	Priority   *string
	CustomerID *uuid.UUID
	Page       int
	PageSize   int
}

// AdminUserFilter narrows admin user listings.
type AdminUserFilter struct {
	Role     *string
	IsActive *bool
	Query    string
	Page     int
	PageSize int
}

// RestaurantPerformanceFilter narrows restaurant performance listings.
type RestaurantPerformanceFilter struct {
	RestaurantID *uuid.UUID
	Period       *string
	Page         int
	PageSize     int
}

// ============================================================================
// Experiment Assignment Models
// ============================================================================

// ExperimentProperties represents experiment configuration
type ExperimentProperties struct {
	Enabled     bool                         `json:"enabled" db:"enabled"`
	Experiments map[string]*ExperimentConfig `json:"experiments" db:"experiments"`
}

// ExperimentConfig represents a single experiment configuration
type ExperimentConfig struct {
	Enabled  bool                `json:"enabled" db:"enabled"`
	Variants []ExperimentVariant `json:"variants" db:"variants"`
}

// ExperimentVariant represents a variant in an experiment
type ExperimentVariant struct {
	Name   string `json:"name" db:"name"`
	Weight int    `json:"weight" db:"weight"`
}

// ExperimentExposure represents an experiment exposure record
type ExperimentExposure struct {
	ID            uuid.UUID `json:"id" db:"id"`
	ExperimentKey string    `json:"experiment_key" db:"experiment_key"`
	UserID        uuid.UUID `json:"user_id" db:"user_id"`
	Variant       string    `json:"variant" db:"variant"`
	Bucket        int       `json:"bucket" db:"bucket"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
}

// Experiment represents an experiment configuration
type Experiment struct {
	ID          uuid.UUID           `json:"id" db:"id"`
	Key         string              `json:"key" db:"key"`
	Name        string              `json:"name" db:"name"`
	Description string              `json:"description,omitempty" db:"description"`
	Status      string              `json:"status" db:"status"` // ACTIVE, INACTIVE, DRAFT
	Variants    []ExperimentVariant `json:"variants" db:"variants"`
	StartDate   *time.Time          `json:"start_date,omitempty" db:"start_date"`
	EndDate     *time.Time          `json:"end_date,omitempty" db:"end_date"`
	CreatedAt   time.Time           `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time           `json:"updated_at" db:"updated_at"`
}

func (e *Experiment) ToResponse() *ExperimentResponse {
	return &ExperimentResponse{
		ID:          e.ID,
		Key:         e.Key,
		Name:        e.Name,
		Description: e.Description,
		Status:      e.Status,
		Variants:    e.Variants,
		StartDate:   e.StartDate,
		EndDate:     e.EndDate,
		CreatedAt:   e.CreatedAt,
		UpdatedAt:   e.UpdatedAt,
	}
}

// ExperimentAssignmentRequest represents a request to assign a user to an experiment
type ExperimentAssignmentRequest struct {
	ExperimentKey string    `json:"experiment_key" binding:"required"`
	UserID        uuid.UUID `json:"user_id" binding:"required"`
}

// ExperimentAssignmentResponse represents the response from an experiment assignment
type ExperimentAssignmentResponse struct {
	ExperimentKey string `json:"experiment_key"`
	UserID        string `json:"user_id"`
	Variant       string `json:"variant"`
	Assigned      bool   `json:"assigned"`
}

// ExperimentExposureCountsResponse represents exposure counts for an experiment
type ExperimentExposureCountsResponse struct {
	ExperimentKey string           `json:"experiment_key"`
	Counts        map[string]int64 `json:"counts"`
}

// ExperimentResponse represents an experiment
type ExperimentResponse struct {
	ID          uuid.UUID           `json:"id"`
	Key         string              `json:"key"`
	Name        string              `json:"name"`
	Description string              `json:"description,omitempty"`
	Status      string              `json:"status"`
	Variants    []ExperimentVariant `json:"variants"`
	StartDate   *time.Time          `json:"start_date,omitempty"`
	EndDate     *time.Time          `json:"end_date,omitempty"`
	CreatedAt   time.Time           `json:"created_at"`
	UpdatedAt   time.Time           `json:"updated_at"`
}

// ExperimentFilter narrows experiment listings.
type ExperimentFilter struct {
	Status   *string
	Page     int
	PageSize int
}

// ExperimentCreateRequest represents a request to create an experiment
type ExperimentCreateRequest struct {
	Key         string              `json:"key" binding:"required"`
	Name        string              `json:"name" binding:"required"`
	Description string              `json:"description,omitempty"`
	Variants    []ExperimentVariant `json:"variants" binding:"required"`
	StartDate   *string             `json:"start_date,omitempty"` // RFC3339
	EndDate     *string             `json:"end_date,omitempty"`   // RFC3339
}

// ExperimentUpdateRequest represents a request to update an experiment
type ExperimentUpdateRequest struct {
	ID          uuid.UUID           `json:"id" binding:"required"`
	Name        *string             `json:"name,omitempty"`
	Description *string             `json:"description,omitempty"`
	Status      *string             `json:"status,omitempty"`
	Variants    []ExperimentVariant `json:"variants,omitempty"`
	StartDate   *string             `json:"start_date,omitempty"` // RFC3339
	EndDate     *string             `json:"end_date,omitempty"`   // RFC3339
}

// ExperimentAssignmentFilter narrows experiment assignment listings.
type ExperimentAssignmentFilter struct {
	ExperimentKey *string
	UserID        *uuid.UUID
	Variant       *string
	Page          int
	PageSize      int
}

// ============================================================================
// Tenant Metering Models
// ============================================================================

// MeteringMetric represents a metering metric type
type MeteringMetric string

const (
	MeteringMetricAPICalls       MeteringMetric = "api_calls"
	MeteringMetricOrders         MeteringMetric = "orders"
	MeteringMetricRevenue        MeteringMetric = "revenue"
	MeteringMetricAPICallsHourly MeteringMetric = "api_calls_hourly"
)

// TenantMeteringRecord represents a metering record
type TenantMeteringRecord struct {
	ID        uuid.UUID      `json:"id" db:"id"`
	TenantID  uuid.UUID      `json:"tenant_id" db:"tenant_id"`
	Metric    MeteringMetric `json:"metric" db:"metric"`
	Count     int64          `json:"count" db:"count"`
	Timestamp time.Time      `json:"timestamp" db:"timestamp"`
	CreatedAt time.Time      `json:"created_at" db:"created_at"`
}

// TenantMeteringRecordRequest represents a request to record a metering event
type TenantMeteringRecordRequest struct {
	TenantID uuid.UUID      `json:"tenant_id" binding:"required"`
	Metric   MeteringMetric `json:"metric" binding:"required"`
	Count    int64          `json:"count" binding:"required,min=1"`
}

// TenantQuotaCheckRequest represents a request to check/consume quota
type TenantQuotaCheckRequest struct {
	TenantID uuid.UUID      `json:"tenant_id" binding:"required"`
	Metric   MeteringMetric `json:"metric" binding:"required"`
	Limit    int64          `json:"limit" binding:"required,min=1"`
	WindowMs int64          `json:"window_ms" binding:"required,min=1000"`
}

// TenantQuotaCheckResponse represents the response from a quota check
type TenantQuotaCheckResponse struct {
	Allowed   bool  `json:"allowed"`
	Current   int64 `json:"current"`
	Limit     int64 `json:"limit"`
	Remaining int64 `json:"remaining"`
	WindowMs  int64 `json:"window_ms"`
	ResetAt   int64 `json:"reset_at"`
}

// TenantMeteringFilter narrows tenant metering listings.
type TenantMeteringFilter struct {
	TenantID *uuid.UUID
	Metric   *MeteringMetric
	Page     int
	PageSize int
}

// ============================================================================
// Migration Callbacks Models
// ============================================================================

// MigrationCallbackEvent represents a Flyway migration callback event
type MigrationCallbackEvent string

const (
	MigrationCallbackEventBeforeMigrate     MigrationCallbackEvent = "BEFORE_MIGRATE"
	MigrationCallbackEventAfterMigrate      MigrationCallbackEvent = "AFTER_MIGRATE"
	MigrationCallbackEventBeforeEachMigrate MigrationCallbackEvent = "BEFORE_EACH_MIGRATE"
	MigrationCallbackEventAfterEachMigrate  MigrationCallbackEvent = "AFTER_EACH_MIGRATE"
	MigrationCallbackEventBeforeUndo        MigrationCallbackEvent = "BEFORE_UNDO"
	MigrationCallbackEventAfterUndo         MigrationCallbackEvent = "AFTER_UNDO"
)

// MigrationCallbackPayload represents the payload for a migration callback
type MigrationCallbackPayload struct {
	ID             uuid.UUID              `json:"id" db:"id"`
	Event          MigrationCallbackEvent `json:"event"`
	Target         string                 `json:"target"`
	MigrationCount int                    `json:"migration_count,omitempty"`
	Migration      string                 `json:"migration,omitempty"`
	Version        string                 `json:"version,omitempty"`
	Timestamp      time.Time              `json:"timestamp"`
	CreatedAt      time.Time              `json:"created_at" db:"created_at"`
}

// MigrationCallbackConfig represents configuration for migration callbacks
type MigrationCallbackConfig struct {
	Enabled    bool     `json:"enabled" db:"enabled"`
	WebhookURL string   `json:"webhook_url" db:"webhook_url"`
	Events     []string `json:"events" db:"events"`
	Secret     string   `json:"secret,omitempty" db:"secret"`
}

// MigrationCallbackFilter narrows migration callback listings.
type MigrationCallbackFilter struct {
	Event    *string
	Page     int
	PageSize int
}

// ============================================================================
// DLQ Models (already defined above, keeping for reference)
// ============================================================================

// DLQStatus represents the status of a dead letter queue entry.
type DLQStatus string

const (
	DLQStatusPending   DLQStatus = "PENDING"
	DLQStatusRetrying  DLQStatus = "RETRYING"
	DLQStatusFailed    DLQStatus = "FAILED"
	DLQStatusResolved  DLQStatus = "RESOLVED"
	DLQStatusDiscarded DLQStatus = "DISCARDED"
)

// DLQEntry represents a dead letter queue entry.
type DLQEntry struct {
	ID              uuid.UUID  `json:"id" db:"id"`
	QueueName       string     `json:"queue_name" db:"queue_name"`
	MessageID       string     `json:"message_id" db:"message_id"`
	Payload         string     `json:"payload" db:"payload"`
	Headers         string     `json:"headers,omitempty" db:"headers"` // JSON encoded headers
	ErrorMessage    string     `json:"error_message" db:"error_message"`
	ErrorCode       string     `json:"error_code,omitempty" db:"error_code"`
	RetryCount      int        `json:"retry_count" db:"retry_count"`
	MaxRetries      int        `json:"max_retries" db:"max_retries"`
	Status          DLQStatus  `json:"status" db:"status"`
	LastError       string     `json:"last_error,omitempty" db:"last_error"`
	NextRetryAt     *time.Time `json:"next_retry_at,omitempty" db:"next_retry_at"`
	OriginalQueue   string     `json:"original_queue,omitempty" db:"original_queue"`
	OriginalMessage string     `json:"original_message,omitempty" db:"original_message"`
	CreatedAt       time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at" db:"updated_at"`
	ResolvedAt      *time.Time `json:"resolved_at,omitempty" db:"resolved_at"`
	ResolvedBy      *uuid.UUID `json:"resolved_by,omitempty" db:"resolved_by"`
	ResolutionNotes string     `json:"resolution_notes,omitempty" db:"resolution_notes"`
}

// DLQFilter narrows DLQ entry listings.
type DLQFilter struct {
	QueueName *string
	Status    *DLQStatus
	Page      int
	PageSize  int
}

// DLQRetryRequest represents a request to retry a DLQ entry.
type DLQRetryRequest struct {
	MaxRetries *int `json:"max_retries,omitempty"`
}

// DLQResolveRequest represents a request to resolve a DLQ entry.
type DLQResolveRequest struct {
	Action     string `json:"action" binding:"required"` // retry, discard, resolve
	Notes      string `json:"notes,omitempty"`
	MaxRetries *int   `json:"max_retries,omitempty"`
}

// ============================================================================
// GDPR Data Export/Retention Models
// ============================================================================

// GDPRRequestType represents the type of GDPR request.
type GDPRRequestType string

const (
	GDPRRequestTypeAccess        GDPRRequestType = "ACCESS"
	GDPRRequestTypeRectification GDPRRequestType = "RECTIFICATION"
	GDPRRequestTypeErasure       GDPRRequestType = "ERASURE"
	GDPRRequestTypePortability   GDPRRequestType = "PORTABILITY"
	GDPRRequestTypeRestriction   GDPRRequestType = "RESTRICTION"
	GDPRRequestTypeObjection     GDPRRequestType = "OBJECTION"
)

// GDPRRequestStatus represents the status of a GDPR request.
type GDPRRequestStatus string

const (
	GDPRRequestStatusPending    GDPRRequestStatus = "PENDING"
	GDPRRequestStatusProcessing GDPRRequestStatus = "PROCESSING"
	GDPRRequestStatusCompleted  GDPRRequestStatus = "COMPLETED"
	GDPRRequestStatusRejected   GDPRRequestStatus = "REJECTED"
	GDPRRequestStatusExpired    GDPRRequestStatus = "EXPIRED"
)

// GDPRRequest represents a GDPR data subject request.
type GDPRRequest struct {
	ID              uuid.UUID         `json:"id" db:"id"`
	RequestType     GDPRRequestType   `json:"request_type" db:"request_type"`
	CustomerID      uuid.UUID         `json:"customer_id" db:"customer_id"`
	Email           string            `json:"email" db:"email"`
	Status          GDPRRequestStatus `json:"status" db:"status"`
	RequestedAt     time.Time         `json:"requested_at" db:"requested_at"`
	ProcessedAt     *time.Time        `json:"processed_at,omitempty" db:"processed_at"`
	CompletedAt     *time.Time        `json:"completed_at,omitempty" db:"completed_at"`
	DataProvided    string            `json:"data_provided,omitempty" db:"data_provided"` // JSON
	Notes           string            `json:"notes,omitempty" db:"notes"`
	RejectionReason string            `json:"rejection_reason,omitempty" db:"rejection_reason"`
	CreatedAt       time.Time         `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time         `json:"updated_at" db:"updated_at"`
}

// GDPRRetentionPolicy represents a data retention policy.
type GDPRRetentionPolicy struct {
	ID            uuid.UUID `json:"id" db:"id"`
	EntityType    string    `json:"entity_type" db:"entity_type"` // user, order, review, etc.
	RetentionDays int       `json:"retention_days" db:"retention_days"`
	Description   string    `json:"description,omitempty" db:"description"`
	IsActive      bool      `json:"is_active" db:"is_active"`
	CreatedBy     uuid.UUID `json:"created_by" db:"created_by"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time `json:"updated_at" db:"updated_at"`
}

// DataExportJob represents a data export job.
type DataExportJob struct {
	ID            uuid.UUID  `json:"id" db:"id"`
	GDPRRequestID *uuid.UUID `json:"gdpr_request_id,omitempty" db:"gdpr_request_id"`
	EntityType    string     `json:"entity_type" db:"entity_type"`
	Format        string     `json:"format" db:"format"` // JSON, CSV, XML
	Status        string     `json:"status" db:"status"` // pending, processing, completed, failed
	FilePath      string     `json:"file_path,omitempty" db:"file_path"`
	FileSize      int64      `json:"file_size" db:"file_size"`
	RecordCount   int        `json:"record_count" db:"record_count"`
	ErrorMessage  string     `json:"error_message,omitempty" db:"error_message"`
	StartedAt     *time.Time `json:"started_at,omitempty" db:"started_at"`
	CompletedAt   *time.Time `json:"completed_at,omitempty" db:"completed_at"`
	CreatedAt     time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at" db:"updated_at"`
}

// GDPRRequestFilter narrows GDPR request listings.
type GDPRRequestFilter struct {
	RequestType *GDPRRequestType
	Status      *GDPRRequestStatus
	CustomerID  *uuid.UUID
	Page        int
	PageSize    int
}

// DataRetentionPolicyFilter narrows retention policy listings.
type DataRetentionPolicyFilter struct {
	EntityType *string
	IsActive   *bool
	Page       int
	PageSize   int
}

// DataExportJobFilter narrows data export job listings.
type DataExportJobFilter struct {
	EntityType *string
	Status     *string
	Page       int
	PageSize   int
}

// RestaurantPerformanceFilter narrows restaurant performance listings.

// ==================== ANALYTICS & FRAUD TYPES ====================

type OperationsDashboard struct {
	TotalOrders   int64   `json:"total_orders"`
	TotalRevenue  float64 `json:"total_revenue"`
	ActiveUsers   int64   `json:"active_users"`
	AvgOrderValue float64 `json:"avg_order_value"`
	RetentionRate float64 `json:"retention_rate"`
}

type FraudSummary struct {
	TotalEvents   int64   `json:"total_events"`
	PendingReview int64   `json:"pending_review"`
	ResolvedToday int64   `json:"resolved_today"`
	FraudRate     float64 `json:"fraud_rate"`
}

type AdminFraudEventFilter struct {
	Status   *string
	Page     int
	PageSize int
}

type FraudEvent struct {
	ID         uuid.UUID `json:"id"`
	OrderID    string    `json:"order_id"`
	CustomerID uuid.UUID `json:"customer_id"`
	Reason     string    `json:"reason"`
	Status     string    `json:"status"`
	Amount     float64   `json:"amount"`
	CreatedAt  time.Time `json:"created_at"`
}

type FraudDashboard struct {
	TotalEvents   int64   `json:"total_events"`
	OpenCases     int64   `json:"open_cases"`
	ResolvedCases int64   `json:"resolved_cases"`
	TotalAmount   float64 `json:"total_amount"`
}

type AdminFraudReviewQueueFilter struct {
	Page     int
	PageSize int
}

type FraudReviewQueueItem struct {
	ID         uuid.UUID `json:"id"`
	EventID    uuid.UUID `json:"event_id"`
	OrderID    string    `json:"order_id"`
	CustomerID uuid.UUID `json:"customer_id"`
	Reason     string    `json:"reason"`
	Amount     float64   `json:"amount"`
	Priority   string    `json:"priority"`
	CreatedAt  time.Time `json:"created_at"`
}

// ==================== REVENUE & GROWTH TYPES ====================

type RevenueFilter struct {
	Period *string
	Page   int
	Size   int
}

type RevenueData struct {
	TotalRevenue  decimal.Decimal `json:"total_revenue"`
	TotalOrders   int64           `json:"total_orders"`
	AvgOrderValue decimal.Decimal `json:"avg_order_value"`
}

type AdminGrowthFilter struct {
	Page     int
	PageSize int
}

type RestaurantGrowth struct {
	RestaurantID uuid.UUID `json:"restaurant_id"`
	Name         string    `json:"name"`
	OrderCount   int64     `json:"order_count"`
	Revenue      float64   `json:"revenue"`
	GrowthRate   float64   `json:"growth_rate"`
}

// RestaurantModerationFilter narrows restaurant moderation listings.
type RestaurantModerationFilter struct {
	RestaurantID *uuid.UUID
	Status       *string
	Page         int
	PageSize     int
}

// UserModerationFilter narrows user moderation listings.
type UserModerationFilter struct {
	UserID *uuid.UUID
	Status *string
	Page   int
	Size   int
}

// PaymentExportFilter narrows payment export queries.
type PaymentExportFilter struct {
	DateFrom *time.Time
	DateTo   *time.Time
	Page     int
	Size     int
}

// RestaurantExportFilter narrows restaurant export queries.
type RestaurantExportFilter struct {
	DateFrom *time.Time
	DateTo   *time.Time
	Page     int
	Size     int
}

// RiderExportFilter narrows rider export queries.
type RiderExportFilter struct {
	DateFrom *time.Time
	DateTo   *time.Time
	Page     int
	Size     int
}

// ==================== MISSING MODELS FOR GAP ANALYSIS ====================

// FraudAlertRequest represents a request to create a fraud alert
type FraudAlertRequest struct {
	OrderID     string    `json:"order_id" binding:"required"`
	CustomerID  uuid.UUID `json:"customer_id" binding:"required"`
	Reason      string    `json:"reason" binding:"required"`
	Amount      float64   `json:"amount" binding:"required"`
	Description string    `json:"description,omitempty"`
}

// APIKeyRequest represents a request to create an API key
type APIKeyRequest struct {
	Name        string     `json:"name" binding:"required"`
	Permissions []string   `json:"permissions"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
}

// APIKey represents an API key
type APIKey struct {
	ID           uuid.UUID  `json:"id" db:"id"`
	Name         string     `json:"name" db:"name"`
	KeyHash      string     `json:"-" db:"key_hash"`
	PlaintextKey string     `json:"key,omitempty" db:"-"`
	Prefix       string     `json:"prefix" db:"prefix"`
	Permissions  []string   `json:"permissions" db:"permissions"`
	ExpiresAt    *time.Time `json:"expires_at,omitempty" db:"expires_at"`
	LastUsedAt   *time.Time `json:"last_used_at,omitempty" db:"last_used_at"`
	CreatedAt    time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at" db:"updated_at"`
}

// APIKeyFilter narrows API key listings
type APIKeyFilter struct {
	Name     *string
	Page     int
	PageSize int
}

// ExportRequest represents a request to create an export
type ExportRequest struct {
	Type     string     `json:"type" binding:"required"` // payments, restaurants, riders
	DateFrom *time.Time `json:"date_from,omitempty"`
	DateTo   *time.Time `json:"date_to,omitempty"`
	Format   string     `json:"format,omitempty"` // csv, json
	Email    string     `json:"email,omitempty"`  // send to email when complete
	Page     int        `json:"page,omitempty"`
	PageSize int        `json:"page_size,omitempty"`
}

// FraudReviewActionRequest represents a request to review a fraud event
type FraudReviewActionRequest struct {
	Action string `json:"action" binding:"required"` // approve, reject, escalate
	Reason string `json:"reason" binding:"required"`
}

// DLQReprocessRequest represents a request to reprocess a DLQ entry
type DLQReprocessRequest struct {
	EntryID    uuid.UUID `json:"entry_id" binding:"required"`
	MaxRetries *int      `json:"max_retries,omitempty"`
}

// DLQBatchReprocessRequest represents a request to batch reprocess DLQ entries
type DLQBatchReprocessRequest struct {
	QueueName  string      `json:"queue_name" binding:"required"`
	MaxEntries int         `json:"max_entries" binding:"required,min=1,max=1000"`
	MaxRetries *int        `json:"max_retries,omitempty"`
	EntryIDs   []uuid.UUID `json:"entry_ids,omitempty"`
}

// DLQSkipRequest represents a request to skip a DLQ entry
type DLQSkipRequest struct {
	EntryID uuid.UUID `json:"entry_id" binding:"required"`
	Reason  string    `json:"reason,omitempty"`
}

// ComplianceAuditFilter narrows compliance audit log listings
type ComplianceAuditFilter struct {
	UserID   *uuid.UUID
	Action   *string
	Resource *string
	DateFrom *time.Time
	DateTo   *time.Time
	Page     int
	PageSize int
}

// UserConsentRequest represents a request to create a user consent
type UserConsentRequest struct {
	Purpose     string     `json:"purpose" binding:"required"`
	Consented   bool       `json:"consented" binding:"required"`
	ConsentedAt time.Time  `json:"consented_at" binding:"required"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
	LegalBasis  string     `json:"legal_basis,omitempty"`
}

// UserConsentDeleteRequest represents a request to delete a user consent
type UserConsentDeleteRequest struct {
	Purpose string `json:"purpose" binding:"required"`
}

// SupportTicketStatusUpdateRequest represents a request to update a ticket's status
type SupportTicketStatusUpdateRequest struct {
	Status          string `json:"status" binding:"required"`
	ResolutionNotes string `json:"resolution_notes,omitempty"`
}

// ==================== MISSING MODELS FOR SERVICE METHODS ====================

// FraudAlert represents a fraud alert
type FraudAlert struct {
	ID          uuid.UUID `json:"id" db:"id"`
	OrderID     string    `json:"order_id" db:"order_id"`
	CustomerID  uuid.UUID `json:"customer_id" db:"customer_id"`
	Reason      string    `json:"reason" db:"reason"`
	Amount      float64   `json:"amount" db:"amount"`
	Description string    `json:"description,omitempty" db:"description"`
	Status      string    `json:"status" db:"status"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// RestaurantStats represents restaurant statistics
type RestaurantStats struct {
	TotalRestaurants     int64   `json:"total_restaurants"`
	ActiveRestaurants    int64   `json:"active_restaurants"`
	PendingModeration    int64   `json:"pending_moderation"`
	SuspendedRestaurants int64   `json:"suspended_restaurants"`
	AvgRating            float64 `json:"avg_rating"`
	TotalRevenue         float64 `json:"total_revenue"`
}

// GrowthFraudSummary represents growth fraud summary
type GrowthFraudSummary struct {
	TotalFraudEvents int64            `json:"total_fraud_events"`
	PendingReview    int64            `json:"pending_review"`
	ResolvedToday    int64            `json:"resolved_today"`
	FraudRate        float64          `json:"fraud_rate"`
	TopFraudTypes    []FraudTypeCount `json:"top_fraud_types"`
}

type FraudTypeCount struct {
	Type  string `json:"type"`
	Count int64  `json:"count"`
}

// Dashboard represents admin dashboard
type Dashboard struct {
	TotalOrders   int64   `json:"total_orders"`
	TotalRevenue  float64 `json:"total_revenue"`
	ActiveUsers   int64   `json:"active_users"`
	AvgOrderValue float64 `json:"avg_order_value"`
	RetentionRate float64 `json:"retention_rate"`
	NewUsersToday int64   `json:"new_users_today"`
	OrdersToday   int64   `json:"orders_today"`
	RevenueToday  float64 `json:"revenue_today"`
}

// ExportJob represents an export job
type ExportJob struct {
	ID          uuid.UUID  `json:"id" db:"id"`
	Type        string     `json:"type" db:"type"`
	Status      string     `json:"status" db:"status"`
	FilePath    string     `json:"file_path,omitempty" db:"file_path"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty" db:"completed_at"`
}

// ChurnUser represents a high-risk churn user
type ChurnUser struct {
	UserID      uuid.UUID  `json:"user_id"`
	Email       string     `json:"email"`
	RiskScore   float64    `json:"risk_score"`
	RiskLevel   string     `json:"risk_level"`
	LastOrderAt *time.Time `json:"last_order_at,omitempty"`
	TotalOrders int64      `json:"total_orders"`
	TotalSpent  float64    `json:"total_spent"`
}

// ChurnSummary represents a summary of churn metrics
type ChurnSummary struct {
	CriticalCount int64   `json:"critical_count"`
	HighCount     int64   `json:"high_count"`
	MediumCount   int64   `json:"medium_count"`
	LowCount      int64   `json:"low_count"`
	AvgScore      float64 `json:"avg_score"`
	TotalUsers    int64   `json:"total_users"`
}

// ExperimentExposuresResponse represents experiment exposures response
type ExperimentExposuresResponse struct {
	ExperimentKey  string           `json:"experiment_key"`
	Counts         map[string]int64 `json:"counts"`
	TotalExposures int64            `json:"total_exposures"`
}

// FraudScore represents a fraud score
type FraudScore struct {
	UserID       uuid.UUID `json:"user_id"`
	Score        float64   `json:"score"`
	RiskLevel    string    `json:"risk_level"`
	Factors      []string  `json:"factors"`
	CalculatedAt time.Time `json:"calculated_at"`
}

// FraudTrends represents fraud trends over time
type FraudTrends struct {
	Points []FraudTrendPoint `json:"points"`
}

type FraudTrendPoint struct {
	Date        string  `json:"date"`
	TotalEvents int64   `json:"total_events"`
	Pending     int64   `json:"pending"`
	Resolved    int64   `json:"resolved"`
	Rejected    int64   `json:"rejected"`
	TotalAmount float64 `json:"total_amount"`
}

// CustomerFraudSummary represents fraud summary per customer
type CustomerFraudSummary struct {
	CustomerID  uuid.UUID `json:"customer_id"`
	TotalEvents int64     `json:"total_events"`
	Pending     int64     `json:"pending"`
	Resolved    int64     `json:"resolved"`
	TotalAmount float64   `json:"total_amount"`
	LastEvent   time.Time `json:"last_event"`
}

// FraudHeatmap represents fraud heatmap by hour and day
type FraudHeatmap struct {
	Data map[string]map[int]int64 `json:"data"`
}

// ComplianceAuditLog represents a compliance audit log
type ComplianceAuditLog struct {
	ID        uuid.UUID `json:"id" db:"id"`
	UserID    uuid.UUID `json:"user_id" db:"user_id"`
	Action    string    `json:"action" db:"action"`
	Resource  string    `json:"resource" db:"resource"`
	Details   string    `json:"details,omitempty" db:"details"`
	IPAddress string    `json:"ip_address,omitempty" db:"ip_address"`
	UserAgent string    `json:"user_agent,omitempty" db:"user_agent"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// UserConsent represents a user consent
type UserConsent struct {
	ID          uuid.UUID  `json:"id" db:"id"`
	UserID      uuid.UUID  `json:"user_id" db:"user_id"`
	Purpose     string     `json:"purpose" db:"purpose"`
	Consented   bool       `json:"consented" db:"consented"`
	ConsentedAt time.Time  `json:"consented_at" db:"consented_at"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty" db:"expires_at"`
	LegalBasis  string     `json:"legal_basis,omitempty" db:"legal_basis"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at" db:"updated_at"`
}

// RetentionStats represents data retention statistics
type RetentionStats struct {
	EntityType   string    `json:"entity_type"`
	TotalRecords int64     `json:"total_records"`
	OldestRecord time.Time `json:"oldest_record"`
	NewestRecord time.Time `json:"newest_record"`
}

// ==================== PROMOTION MODELS ====================

// PromotionRequest represents a request to create/update a promotion
type PromotionRequest struct {
	Name        string     `json:"name" binding:"required"`
	Description string     `json:"description,omitempty"`
	Type        string     `json:"type" binding:"required"` // percentage, flat, free_delivery
	Value       float64    `json:"value" binding:"required"`
	MinOrder    float64    `json:"min_order,omitempty"`
	MaxDiscount float64    `json:"max_discount,omitempty"`
	StartDate   *time.Time `json:"start_date,omitempty"`
	EndDate     *time.Time `json:"end_date,omitempty"`
	IsActive    bool       `json:"is_active"`
}

// Promotion represents a promotion
type Promotion struct {
	ID          uuid.UUID  `json:"id" db:"id"`
	Name        string     `json:"name" db:"name"`
	Description string     `json:"description,omitempty" db:"description"`
	Type        string     `json:"type" db:"type"`
	Value       float64    `json:"value" db:"value"`
	MinOrder    float64    `json:"min_order" db:"min_order"`
	MaxDiscount float64    `json:"max_discount" db:"max_discount"`
	StartDate   *time.Time `json:"start_date,omitempty" db:"start_date"`
	EndDate     *time.Time `json:"end_date,omitempty" db:"end_date"`
	Status      string     `json:"status" db:"status"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at" db:"updated_at"`
}

// AdminOrder is a lightweight order view for admin listing (orders table is
// owned by commerce and shared in the same database).
type AdminOrder struct {
	ID           int64     `json:"id" db:"id"`
	CustomerID   int64     `json:"customer_id" db:"customer_id"`
	RestaurantID int64     `json:"restaurant_id" db:"restaurant_id"`
	TotalAmount  float64   `json:"total_amount" db:"total_amount"`
	Status       string    `json:"status" db:"status"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}

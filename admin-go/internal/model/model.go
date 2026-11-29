package model

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// AdminUser represents an admin user
type AdminUser struct {
	ID           uuid.UUID `json:"id" db:"id"`
	Email        string    `json:"email" db:"email"`
	Username     string    `json:"username" db:"username"`
	PasswordHash string    `json:"-" db:"password_hash"`
	FirstName    string    `json:"first_name" db:"first_name"`
	LastName     string    `json:"last_name" db:"last_name"`
	Role         string    `json:"role" db:"role"` // super_admin, admin, moderator, support
	Permissions  []string  `json:"permissions" db:"permissions"`
	IsActive     bool      `json:"is_active" db:"is_active"`
	LastLoginAt  *time.Time `json:"last_login_at,omitempty" db:"last_login_at"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

// AuditLog represents an audit log entry
type AuditLog struct {
	ID          uuid.UUID `json:"id" db:"id"`
	AdminUserID uuid.UUID `json:"admin_user_id" db:"admin_user_id"`
	Action      string    `json:"action" db:"action"` // create, update, delete, view, export
	EntityType  string    `json:"entity_type" db:"entity_type"`
	EntityID    string    `json:"entity_id" db:"entity_id"`
	OldValues   string    `json:"old_values,omitempty" db:"old_values"` // JSON
	NewValues   string    `json:"new_values,omitempty" db:"new_values"` // JSON
	IPAddress   string    `json:"ip_address" db:"ip_address"`
	UserAgent   string    `json:"user_agent" db:"user_agent"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

// SystemConfig represents a system configuration
type SystemConfig struct {
	ID          uuid.UUID `json:"id" db:"id"`
	Key         string    `json:"key" db:"key"`
	Value       string    `json:"value" db:"value"`
	Type        string    `json:"type" db:"type"` // string, int, bool, json, decimal
	Category    string    `json:"category" db:"category"`
	Description string    `json:"description" db:"description"`
	IsPublic    bool      `json:"is_public" db:"is_public"`
	IsEditable  bool      `json:"is_editable" db:"is_editable"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// FeatureFlag represents a feature flag
type FeatureFlag struct {
	ID          uuid.UUID `json:"id" db:"id"`
	Key         string    `json:"key" db:"key"`
	Name        string    `json:"name" db:"name"`
	Description string    `json:"description" db:"description"`
	Enabled     bool      `json:"enabled" db:"enabled"`
	Rules       string    `json:"rules,omitempty" db:"rules"` // JSON rules for targeting
	RolloutPct  int       `json:"rollout_pct" db:"rollout_pct"` // 0-100
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
	CreatedBy   uuid.UUID `json:"created_by" db:"created_by"`
}

// RestaurantModeration represents restaurant moderation status
type RestaurantModeration struct {
	ID            uuid.UUID `json:"id" db:"id"`
	RestaurantID  uuid.UUID `json:"restaurant_id" db:"restaurant_id"`
	Status        string    `json:"status" db:"status"` // pending, approved, rejected, suspended
	Reason        string    `json:"reason,omitempty" db:"reason"`
	ModeratorID   uuid.UUID `json:"moderator_id" db:"moderator_id"`
	ReviewedAt    *time.Time `json:"reviewed_at,omitempty" db:"reviewed_at"`
	Notes         string    `json:"notes,omitempty" db:"notes"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time `json:"updated_at" db:"updated_at"`
}

// UserModeration represents user moderation status
type UserModeration struct {
	ID          uuid.UUID `json:"id" db:"id"`
	UserID      uuid.UUID `json:"user_id" db:"user_id"`
	Action      string    `json:"action" db:"action"` // warn, suspend, ban, delete
	Reason      string    `json:"reason" db:"reason"`
	ModeratorID uuid.UUID `json:"moderator_id" db:"moderator_id"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty" db:"expires_at"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// AnalyticsEvent represents an analytics event
type AnalyticsEvent struct {
	ID        uuid.UUID `json:"id" db:"id"`
	EventType string    `json:"event_type" db:"event_type"`
	UserID    *uuid.UUID `json:"user_id,omitempty" db:"user_id"`
	SessionID string    `json:"session_id,omitempty" db:"session_id"`
	Properties string   `json:"properties,omitempty" db:"properties"` // JSON
	Timestamp time.Time `json:"timestamp" db:"timestamp"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// RevenueReport represents a revenue report
type RevenueReport struct {
	ID            uuid.UUID `json:"id" db:"id"`
	Period        string    `json:"period" db:"period"` // daily, weekly, monthly
	PeriodStart   time.Time `json:"period_start" db:"period_start"`
	PeriodEnd     time.Time `json:"period_end" db:"period_end"`
	TotalOrders   int       `json:"total_orders" db:"total_orders"`
	TotalRevenue  decimal.Decimal `json:"total_revenue" db:"total_revenue"`
	AvgOrderValue decimal.Decimal `json:"avg_order_value" db:"avg_order_value"`
	NewUsers      int       `json:"new_users" db:"new_users"`
	ActiveUsers   int       `json:"active_users" db:"active_users"`
	RetentionRate decimal.Decimal `json:"retention_rate" db:"retention_rate"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time `json:"updated_at" db:"updated_at"`
}

// RestaurantPerformance represents restaurant performance metrics
type RestaurantPerformance struct {
	ID              uuid.UUID `json:"id" db:"id"`
	RestaurantID    uuid.UUID `json:"restaurant_id" db:"restaurant_id"`
	Period          string    `json:"period" db:"period"` // daily, weekly, monthly
	PeriodStart     time.Time `json:"period_start" db:"period_start"`
	PeriodEnd       time.Time `json:"period_end" db:"period_end"`
	TotalOrders     int       `json:"total_orders" db:"total_orders"`
	TotalRevenue    decimal.Decimal `json:"total_revenue" db:"total_revenue"`
	AvgOrderValue   decimal.Decimal `json:"avg_order_value" db:"avg_order_value"`
	AvgRating       decimal.Decimal `json:"avg_rating" db:"avg_rating"`
	ReviewCount     int       `json:"review_count" db:"review_count"`
	PrepTimeAvg     int       `json:"prep_time_avg" db:"prep_time_avg"` // minutes
	DeliveryTimeAvg int       `json:"delivery_time_avg" db:"delivery_time_avg"` // minutes
	CreatedAt       time.Time `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time `json:"updated_at" db:"updated_at"`
}

// SystemHealth represents system health metrics
type SystemHealth struct {
	ID             uuid.UUID `json:"id" db:"id"`
	Service        string    `json:"service" db:"service"`
	Status         string    `json:"status" db:"status"` // healthy, degraded, down
	CPUUsage       float64   `json:"cpu_usage" db:"cpu_usage"`
	MemoryUsage    float64   `json:"memory_usage" db:"memory_usage"`
	DiskUsage      float64   `json:"disk_usage" db:"disk_usage"`
	ResponseTimeMs int       `json:"response_time_ms" db:"response_time_ms"`
	ErrorRate      float64   `json:"error_rate" db:"error_rate"`
	Timestamp      time.Time `json:"timestamp" db:"timestamp"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
}

// AdminSearchFilter represents filters for admin search
type AdminSearchFilter struct {
	Query       string
	EntityTypes []string
	UserID      *uuid.UUID
	Status      *string
	DateFrom    *time.Time
	DateTo      *time.Time
	Page        int
	PageSize    int
	SortBy      string
	SortOrder   string
}
package entity

import (
	"time"

	"github.com/google/uuid"
)

// Address represents a customer delivery/billing address.
type Address struct {
	ID          int64     `json:"id" db:"id"`
	CustomerID  int64     `json:"customer_id" db:"customer_id"`
	Label       string    `json:"label" db:"label"`
	Line1       string    `json:"line1" db:"line1"`
	Line2       string    `json:"line2,omitempty" db:"line2"`
	City        string    `json:"city" db:"city"`
	State       string    `json:"state,omitempty" db:"state"`
	ZipCode     string    `json:"zip_code,omitempty" db:"zip_code"`
	Country     string    `json:"country,omitempty" db:"country"`
	Landmark    string    `json:"landmark,omitempty" db:"landmark"`
	Type        AddressType `json:"type" db:"type"`
	Latitude    float64   `json:"latitude,omitempty" db:"latitude"`
	Longitude   float64   `json:"longitude,omitempty" db:"longitude"`
	IsDefault   bool      `json:"is_default" db:"is_default"`
	TenantID    uuid.UUID `json:"tenant_id,omitempty" db:"tenant_id"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// AddressType is the type of an address.
type AddressType string

const (
	AddressTypeHome  AddressType = "HOME"
	AddressTypeWork  AddressType = "WORK"
	AddressTypeOther AddressType = "OTHER"
)

// Tenant represents a white-label B2B tenant.
type Tenant struct {
	ID         int64     `json:"id" db:"id"`
	Name       string    `json:"name" db:"name"`
	Domain     string    `json:"domain" db:"domain"`
	BrandName  string    `json:"brand_name" db:"brand_name"`
	LogoURL    string    `json:"logo_url,omitempty" db:"logo_url"`
	ThemeColor string    `json:"theme_color,omitempty" db:"theme_color"`
	Currency   string    `json:"currency" db:"currency"`
	IsActive   bool      `json:"is_active" db:"is_active"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time `json:"updated_at" db:"updated_at"`
}

// MembershipPlan represents a subscription plan.
type MembershipPlan struct {
	ID                    int64     `json:"id" db:"id"`
	Name                  string    `json:"name" db:"name"`
	Description           string    `json:"description,omitempty" db:"description"`
	PricePerMonth         float64   `json:"price_per_month" db:"price_per_month"`
	FreeDelivery          bool      `json:"free_delivery" db:"free_delivery"`
	DiscountPercent       float64   `json:"discount_percent" db:"discount_percent"`
	IsActive              bool      `json:"is_active" db:"is_active"`
	TierLevel             int       `json:"tier_level" db:"tier_level"`
	MaxDiscountPercent    float64   `json:"max_discount_percent" db:"max_discount_percent"`
	ReferralBonusPercent  float64   `json:"referral_bonus_percent" db:"referral_bonus_percent"`
	ReferralMaxPerMonth   int       `json:"referral_max_per_month" db:"referral_max_per_month"`
	CreatedAt             time.Time `json:"created_at" db:"created_at"`
	UpdatedAt             time.Time `json:"updated_at" db:"updated_at"`
}

// CustomerMembership links a customer to a membership plan.
type CustomerMembership struct {
	ID             int64     `json:"id" db:"id"`
	CustomerID     int64     `json:"customer_id" db:"customer_id"`
	MembershipPlan int64     `json:"membership_plan" db:"membership_plan"`
	StartedAt      time.Time `json:"started_at" db:"started_at"`
	ExpiresAt      time.Time `json:"expires_at" db:"expires_at"`
	IsActive       bool      `json:"is_active" db:"is_active"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time `json:"updated_at" db:"updated_at"`
}

// DeviceToken represents a push notification device token.
type DeviceToken struct {
	ID        int64     `json:"id" db:"id"`
	UserID    int64     `json:"user_id" db:"user_id"`
	Token     string    `json:"token" db:"token"`
	Platform  string    `json:"platform" db:"platform"`
	IsActive  bool      `json:"is_active" db:"is_active"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// RefreshTokenEntity is a server-side refresh token session row.
type RefreshTokenEntity struct {
	ID        int64      `json:"id" db:"id"`
	UserID    int64      `json:"user_id" db:"user_id"`
	TokenHash string     `json:"-" db:"token_hash"`
	FamilyID  string     `json:"family_id" db:"family_id"`
	ExpiresAt time.Time  `json:"expires_at" db:"expires_at"`
	RevokedAt *time.Time `json:"revoked_at,omitempty" db:"revoked_at"`
	CreatedAt time.Time  `json:"created_at" db:"created_at"`
	UserAgent string     `json:"user_agent,omitempty" db:"user_agent"`
	DeviceID  string     `json:"device_id,omitempty" db:"device_id"`
}

// IsActiveAt returns true while unrevoked and within the expiry window.
func (r *RefreshTokenEntity) IsActiveAt(now time.Time) bool {
	if r.RevokedAt != nil {
		return false
	}
	if r.ExpiresAt.IsZero() {
		return false
	}
	return r.ExpiresAt.After(now)
}

// AffiliateCode is a registrable influencer/affiliate code.
type AffiliateCode struct {
	ID             int64      `json:"id" db:"id"`
	Code           string     `json:"code" db:"code"`
	Name           string     `json:"name" db:"name"`
	Channel        string     `json:"channel" db:"channel"`
	RewardAmount   float64    `json:"reward_amount" db:"reward_amount"`
	ReferredByID   *int64     `json:"referred_by_id,omitempty" db:"referred_by_id"`
	ExpiresAt      *time.Time `json:"expires_at,omitempty" db:"expires_at"`
	MaxUses        int        `json:"max_uses" db:"max_uses"`
	IsActive       bool       `json:"is_active" db:"is_active"`
	CreatedAt      time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at" db:"updated_at"`
}

// AffiliateReferral records a signup attributed to an affiliate code.
type AffiliateReferral struct {
	ID              int64     `json:"id" db:"id"`
	AffiliateCode   string    `json:"affiliate_code" db:"affiliate_code"`
	ReferredByID    int64     `json:"referred_by_id" db:"referred_by_id"`
	ReferredUserID  int64     `json:"referred_user_id" db:"referred_user_id"`
	RewardAmount    float64   `json:"reward_amount" db:"reward_amount"`
	CreatedAt       time.Time `json:"created_at" db:"created_at"`
}

// ApiKey represents an API key for programmatic access.
type ApiKey struct {
	ID        int64      `json:"id" db:"id"`
	UserID    int64      `json:"user_id" db:"user_id"`
	KeyHash   string     `json:"-" db:"key_hash"`
	Prefix    string     `json:"prefix" db:"prefix"`
	Name      string     `json:"name" db:"name"`
	Scopes    string     `json:"scopes" db:"scopes"`
	IsActive  bool       `json:"is_active" db:"is_active"`
	ExpiresAt *time.Time `json:"expires_at,omitempty" db:"expires_at"`
	RevokedAt *time.Time `json:"revoked_at,omitempty" db:"revoked_at"`
	CreatedAt time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt time.Time  `json:"updated_at" db:"updated_at"`
}

// ConsentRecord records a customer consent decision.
type ConsentRecord struct {
	ID          int64     `json:"id" db:"id"`
	UserID      int64     `json:"user_id" db:"user_id"`
	ConsentType string    `json:"consent_type" db:"consent_type"`
	Granted     bool      `json:"granted" db:"granted"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// FavoriteRestaurant is a customer's favorited restaurant.
type FavoriteRestaurant struct {
	ID            int64     `json:"id" db:"id"`
	CustomerID    int64     `json:"customer_id" db:"customer_id"`
	RestaurantID  int64     `json:"restaurant_id" db:"restaurant_id"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
}

// RestaurantOwner links a user to a restaurant they own.
type RestaurantOwner struct {
	ID           int64     `json:"id" db:"id"`
	UserID       int64     `json:"user_id" db:"user_id"`
	RestaurantID int64     `json:"restaurant_id" db:"restaurant_id"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

// DeliveryAgent represents a delivery partner.
type DeliveryAgent struct {
	ID          int64     `json:"id" db:"id"`
	UserID      int64     `json:"user_id" db:"user_id"`
	PhoneNumber string    `json:"phone_number" db:"phone_number"`
	VehicleType string    `json:"vehicle_type,omitempty" db:"vehicle_type"`
	IsActive    bool      `json:"is_active" db:"is_active"`
	IsOnline    bool      `json:"is_online" db:"is_online"`
	CurrentLat  float64   `json:"current_lat,omitempty" db:"current_lat"`
	CurrentLng  float64   `json:"current_lng,omitempty" db:"current_lng"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// CustomerNotificationPreference holds a customer's notification settings.
type CustomerNotificationPreference struct {
	ID            int64     `json:"id" db:"id"`
	CustomerID    int64     `json:"customer_id" db:"customer_id"`
	EmailEnabled  bool      `json:"email_enabled" db:"email_enabled"`
	SMSEnabled    bool      `json:"sms_enabled" db:"sms_enabled"`
	PushEnabled   bool      `json:"push_enabled" db:"push_enabled"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time `json:"updated_at" db:"updated_at"`
}

// PasswordResetTokenEntity represents a password reset token.
type PasswordResetTokenEntity struct {
	ID        int64     `json:"id" db:"id"`
	UserID    int64     `json:"user_id" db:"user_id"`
	TokenHash string    `json:"-" db:"token_hash"`
	Used      bool      `json:"used" db:"used"`
	ExpiresAt time.Time `json:"expires_at" db:"expires_at"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// AuditEvent represents an audit log entry.
type AuditEvent struct {
	ID        int64     `json:"id" db:"id"`
	ActorID   string    `json:"actor_id" db:"actor_id"`
	Action    string    `json:"action" db:"action"`
	Resource  string    `json:"resource" db:"resource"`
	ResourceID string   `json:"resource_id,omitempty" db:"resource_id"`
	Details   string    `json:"details,omitempty" db:"details"`
	IPAddress string    `json:"ip_address,omitempty" db:"ip_address"`
	UserAgent string    `json:"user_agent,omitempty" db:"user_agent"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// FraudEvent represents a fraud detection event.
type FraudEvent struct {
	ID             int64     `json:"id" db:"id"`
	CustomerID     int64     `json:"customer_id" db:"customer_id"`
	ActorID        string    `json:"actor_id" db:"actor_id"`
	Action         string    `json:"action" db:"action"`
	RiskScore      float64   `json:"risk_score" db:"risk_score"`
	RiskLevel      string    `json:"risk_level" db:"risk_level"`
	TriggeredRules []string  `json:"triggered_rules" db:"triggered_rules"`
	IPAddress      string    `json:"ip_address,omitempty" db:"ip_address"`
	UserAgent      string    `json:"user_agent,omitempty" db:"user_agent"`
	DeviceID       string    `json:"device_id,omitempty" db:"device_id"`
	Metadata       string    `json:"metadata,omitempty" db:"metadata"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
}
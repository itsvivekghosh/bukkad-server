package model

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

// ErrAddressNotFound is returned when an address does not exist (or does
// not belong to the requesting user). Handlers map it to 404 instead of
// leaking the underlying pgx.ErrNoRows as a 500.
var ErrAddressNotFound = errors.New("address not found")

type CreateAffiliateCodeRequest struct {
	UserID          uuid.UUID `json:"user_id" validate:"required"`
	Code            string    `json:"code" validate:"required"`
	Name            string    `json:"name" validate:"required"`
	CommissionRate  float64   `json:"commission_rate" validate:"required,gt=0"`
	Description     string    `json:"description"`
	DiscountType    string    `json:"discount_type" validate:"required,oneof=percentage fixed"`
	DiscountValue   float64   `json:"discount_value" validate:"required,gt=0"`
	MaxUsage        int       `json:"max_usage" validate:"omitempty,gte=1"`
	ExpiresAt       time.Time `json:"expires_at,omitempty"`
	IsActive        bool      `json:"is_active"`
	ApplicableRoles []string  `json:"applicable_roles,omitempty"`
}

type UpdateAffiliateCodeRequest struct {
	Name           *string  `json:"name,omitempty"`
	CommissionRate *float64 `json:"commission_rate,omitempty"`
	IsActive       *bool    `json:"is_active,omitempty"`
}

type TrackAffiliateRequest struct {
	Code           string    `json:"code" validate:"required"`
	ReferredUserID uuid.UUID `json:"referred_user_id" validate:"required"`
}

type AffiliateCode struct {
	ID             uuid.UUID  `json:"id"`
	UserID         uuid.UUID  `json:"user_id"`
	Code           string     `json:"code"`
	Name           string     `json:"name"`
	Description    string     `json:"description"`
	CommissionRate float64    `json:"commission_rate"`
	DiscountType   string     `json:"discount_type"`
	DiscountValue  float64    `json:"discount_value"`
	MaxUsage       int        `json:"max_usage"`
	UsageCount     int        `json:"usage_count"`
	IsActive       bool       `json:"is_active"`
	TotalReferrals int        `json:"total_referrals"`
	TotalEarnings  float64    `json:"total_earnings"`
	ExpiresAt      *time.Time `json:"expires_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

type AffiliateCodeStats struct {
	Code        string  `json:"code"`
	UsageCount  int     `json:"usage_count"`
	TotalAmount float64 `json:"total_amount"`
	MaxUsage    int     `json:"max_usage"`
	IsActive    bool    `json:"is_active"`
}

type ReferralStats struct {
	Code           string  `json:"code"`
	TotalReferrals int     `json:"total_referrals"`
	TotalEarnings  float64 `json:"total_earnings"`
}

type User struct {
	BigIntID int64     `json:"id" gorm:"column:id;primaryKey;autoIncrement"`
	ID       uuid.UUID `json:"id_uuid" gorm:"column:id_uuid;type:uuid;uniqueIndex;not null"`
	Email    string    `json:"email"`
	FirstName string   `json:"first_name"`
	LastName string    `json:"last_name"`
	Phone    string    `json:"phone"`
	PasswordHash string `json:"-"`
	IsActive bool      `json:"is_active"`
	IsVerified bool    `json:"is_verified"`
	MFAEnabled bool    `json:"mfa_enabled"`
	Roles    []string  `json:"roles"`
	Permissions []string `json:"permissions"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type UserDetails struct {
	User         *User  `json:"user"`
	PasswordHash string `json:"-"`
}

type Tenant struct {
	ID          uuid.UUID       `json:"id"`
	Name        string          `json:"name"`
	Slug        string          `json:"slug"`
	OwnerID     uuid.UUID       `json:"owner_id"`
	Domain      string          `json:"domain"`
	TenantID    string          `json:"tenant_id"`
	Status      string          `json:"status"`
	Verified    bool            `json:"verified"`
	Features    map[string]bool `json:"features"`
	Description string          `json:"description"`
	Enabled     bool            `json:"enabled"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

type CreateTenantRequest struct {
	Name        string `json:"name" validate:"required"`
	Domain      string `json:"domain" validate:"required"`
	Description string `json:"description"`
	Enabled     bool   `json:"enabled"`
}

type UpdateTenantRequest struct {
	Name        *string `json:"name,omitempty"`
	Domain      *string `json:"domain,omitempty"`
	Description *string `json:"description,omitempty"`
	Enabled     *bool   `json:"enabled,omitempty"`
}

type UserConsent struct {
	ID          uuid.UUID  `json:"id"`
	UserID      uuid.UUID  `json:"user_id"`
	Purpose     string     `json:"purpose"`
	Consented   bool       `json:"consented"`
	ConsentedAt time.Time  `json:"consented_at"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
	LegalBasis  string     `json:"legal_basis"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type UpdateConsentRequest struct {
	Purpose    string     `json:"purpose" validate:"required"`
	Consented  bool       `json:"consented"`
	ExpiresAt  *time.Time `json:"expires_at,omitempty"`
	LegalBasis string     `json:"legal_basis"`
}

type Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *Error) Error() string {
	return e.Message
}

type JWTKeyStatus struct {
	KID      string `json:"kid"`
	Alg      string `json:"alg"`
	Active   bool   `json:"active"`
	Rotation string `json:"rotation"`
}

type TenantFeature struct {
	TenantID  string    `json:"tenant_id"`
	Flag      string    `json:"flag"`
	Enabled   bool      `json:"enabled"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type MembershipPlan struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Price       int64    `json:"price"`
	Currency    string   `json:"currency"`
	Features    []string `json:"features"`
}

func GenerateSlug(name string) string {
	slug := ""
	for _, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			if r >= 'A' && r <= 'Z' {
				slug += string(r + 32) // lowercase
			} else {
				slug += string(r)
			}
		} else if r == ' ' || r == '-' || r == '_' {
			slug += "-"
		}
	}
	// Remove consecutive dashes
	result := ""
	prevDash := false
	for _, r := range slug {
		if r == '-' {
			if !prevDash {
				result += "-"
				prevDash = true
			}
		} else {
			result += string(r)
			prevDash = false
		}
	}
	// Trim leading/trailing dashes
	result = strings.Trim(result, "-")
	return result
}

type TotpStatus struct {
	Enabled              bool `json:"enabled"`
	BackupCodesRemaining int  `json:"backup_codes_remaining"`
}

type RefreshToken struct {
	ID        uuid.UUID `json:"id"`
	UserID    int64     `json:"user_id"`
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
	Revoked   bool      `json:"revoked"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func GenerateRefreshToken() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func NowUTC() time.Time {
	return time.Now().UTC()
}

const RFC3339Milli = "2006-01-02T15:04:05.000Z07:00"

type ApiKey struct {
	ID         uuid.UUID  `json:"id"`
	UserID     uuid.UUID  `json:"user_id"`
	Name       string     `json:"name"`
	KeyHash    string     `json:"-"`
	KeyPrefix  string     `json:"key_prefix"`
	Scopes     []string   `json:"scopes"`
	ExpiresAt  *time.Time `json:"expires_at,omitempty"`
	IsActive   bool       `json:"is_active"`
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

type CreateApiKeyRequest struct {
	UserID    uuid.UUID  `json:"user_id" validate:"required"`
	Name      string     `json:"name" validate:"required"`
	Scopes    []string   `json:"scopes" validate:"required,min=1"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

type CreateAddressRequest struct {
	AddressLine1 string `json:"address_line1" validate:"required"`
	AddressLine2 string `json:"address_line2"`
	City         string `json:"city" validate:"required"`
	State        string `json:"state" validate:"required"`
	PostalCode   string `json:"postal_code" validate:"required"`
	Country      string `json:"country" validate:"required"`
	IsDefault    bool   `json:"is_default"`
	Type         string `json:"type"` // home, work, etc.
}

type UpdateAddressRequest struct {
	AddressLine1 string `json:"address_line1"`
	AddressLine2 string `json:"address_line2"`
	City         string `json:"city"`
	State        string `json:"state"`
	PostalCode   string `json:"postal_code"`
	Country      string `json:"country"`
	IsDefault    *bool  `json:"is_default"`
}

type NotificationPreferences struct {
	UserID           string    `json:"user_id"`
	PushEnabled      bool      `json:"push_enabled"`
	EmailEnabled     bool      `json:"email_enabled"`
	SMSEnabled       bool      `json:"sms_enabled"`
	MarketingEnabled bool      `json:"marketing_enabled"`
	OrderUpdates     bool      `json:"order_updates"`
	Promotions       bool      `json:"promotions"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type Address struct {
	ID           uuid.UUID `json:"id"`
	UserID       uuid.UUID `json:"user_id"`
	AddressLine1 string    `json:"address_line1"`
	AddressLine2 string    `json:"address_line2"`
	City         string    `json:"city"`
	State        string    `json:"state"`
	PostalCode   string    `json:"postal_code"`
	Country      string    `json:"country"`
	IsDefault    bool      `json:"is_default"`
	Type         string    `json:"type"` // home, work, etc.
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Favorite struct {
	ID           uuid.UUID `json:"id"`
	UserID       uuid.UUID `json:"user_id"`
	RestaurantID uuid.UUID `json:"restaurant_id"`
	CreatedAt    time.Time `json:"created_at"`
}

type DeviceToken struct {
	ID         uuid.UUID  `json:"id"`
	UserID     uuid.UUID  `json:"user_id"`
	Token      string     `json:"token"`
	Platform   string     `json:"platform"` // ios, android, web
	IsActive   bool       `json:"is_active"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
}

var (
	ErrApiKeyInactive         = &Error{Code: "API_KEY_INACTIVE", Message: "API key is inactive"}
	ErrApiKeyExpired          = &Error{Code: "API_KEY_EXPIRED", Message: "API key has expired"}
	ErrInsufficientScopes     = &Error{Code: "INSUFFICIENT_SCOPES", Message: "API key does not have required scopes"}
	ErrInvalidRequest         = &Error{Code: "INVALID_REQUEST", Message: "invalid request"}
	ErrInvalidToken           = &Error{Code: "INVALID_TOKEN", Message: "invalid token"}
	ErrTokenRevoked           = &Error{Code: "TOKEN_REVOKED", Message: "token has been revoked"}
	ErrTokenExpired           = &Error{Code: "TOKEN_EXPIRED", Message: "token has expired"}
	ErrEmailAlreadyRegistered = &Error{Code: "EMAIL_ALREADY_REGISTERED", Message: "email already registered"}
	ErrInvalidTOTPCode        = &Error{Code: "INVALID_TOTP_CODE", Message: "invalid TOTP code"}
	ErrTOTPNotEnrolled        = &Error{Code: "TOTP_NOT_ENROLLED", Message: "TOTP not enrolled"}
	ErrTOTPNotEnabled         = &Error{Code: "TOTP_NOT_ENABLED", Message: "TOTP not enabled"}
	ErrUserNotFound           = &Error{Code: "USER_NOT_FOUND", Message: "user not found"}
)

// UserSubscription represents a user's membership subscription.
type UserSubscription struct {
	ID        uuid.UUID `json:"id"`
	UserID    int64     `json:"user_id"`
	PlanID    string    `json:"plan_id"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

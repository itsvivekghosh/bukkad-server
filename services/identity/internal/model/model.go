package model

import (
	"time"

	"github.com/google/uuid"
)

type CreateAffiliateCodeRequest struct {
	UserID         uuid.UUID `json:"user_id" validate:"required"`
	Code           string    `json:"code" validate:"required"`
	Name           string    `json:"name" validate:"required"`
	CommissionRate float64   `json:"commission_rate" validate:"required,gt=0"`
	Description    string    `json:"description"`
	DiscountType   string    `json:"discount_type" validate:"required,oneof=percentage fixed"`
	DiscountValue  float64   `json:"discount_value" validate:"required,gt=0"`
	MaxUsage       int       `json:"max_usage" validate:"omitempty,gte=1"`
	ExpiresAt      time.Time `json:"expires_at,omitempty"`
	IsActive       bool      `json:"is_active"`
	ApplicableRoles []string `json:"applicable_roles,omitempty"`
}

type UpdateAffiliateCodeRequest struct {
	Name           *string    `json:"name,omitempty"`
	CommissionRate *float64   `json:"commission_rate,omitempty"`
	IsActive       *bool      `json:"is_active,omitempty"`
}

type TrackAffiliateRequest struct {
	Code            string    `json:"code" validate:"required"`
	ReferredUserID  int64     `json:"referred_user_id" validate:"required"`
}

type AffiliateCode struct {
	ID              uuid.UUID  `json:"id"`
	UserID          uuid.UUID  `json:"user_id"`
	Code            string     `json:"code"`
	Name            string     `json:"name"`
	Description     string     `json:"description"`
	CommissionRate  float64    `json:"commission_rate"`
	DiscountType    string     `json:"discount_type"`
	DiscountValue   float64    `json:"discount_value"`
	MaxUsage        int        `json:"max_usage"`
	UsageCount      int        `json:"usage_count"`
	IsActive        bool       `json:"is_active"`
	TotalReferrals  int        `json:"total_referrals"`
	TotalEarnings   float64    `json:"total_earnings"`
	ExpiresAt       *time.Time `json:"expires_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type AffiliateCodeStats struct {
	Code        string  `json:"code"`
	UsageCount  int     `json:"usage_count"`
	TotalAmount float64 `json:"total_amount"`
	MaxUsage    int     `json:"max_usage"`
	IsActive    bool    `json:"is_active"`
}

type User struct {
	ID           uuid.UUID `json:"id"`
	Email        string    `json:"email"`
	FirstName    string    `json:"first_name"`
	LastName     string    `json:"last_name"`
	Phone        string    `json:"phone"`
	IsActive     bool      `json:"is_active"`
	IsVerified   bool      `json:"is_verified"`
	MFAEnabled   bool      `json:"mfa_enabled"`
	Roles        []string  `json:"roles"`
	Permissions  []string  `json:"permissions"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Tenant struct {
	ID        uuid.UUID              `json:"id"`
	Name      string                 `json:"name"`
	Slug      string                 `json:"slug"`
	OwnerID   uuid.UUID              `json:"owner_id"`
	Domain    string                 `json:"domain"`
	TenantID  string                 `json:"tenant_id"`
	Status    string                 `json:"status"`
	Verified  bool                   `json:"verified"`
	Features  map[string]bool        `json:"features"`
	CreatedAt time.Time              `json:"created_at"`
	UpdatedAt time.Time              `json:"updated_at"`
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
	Purpose     string     `json:"purpose" validate:"required"`
	Consented   bool       `json:"consented"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
	LegalBasis  string     `json:"legal_basis"`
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
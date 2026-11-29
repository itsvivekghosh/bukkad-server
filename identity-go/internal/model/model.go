package model

import (
	"time"

	"github.com/bhukkad/platform-go/v2/auth"
	"github.com/google/uuid"
)

// User represents a user in the system
type User struct {
	ID             uuid.UUID       `json:"id" db:"id"`
	Email          string          `json:"email" db:"email"`
	Phone          string          `json:"phone,omitempty" db:"phone"`
	PasswordHash   string          `json:"-" db:"password_hash"`
	FirstName      string          `json:"first_name,omitempty" db:"first_name"`
	LastName       string          `json:"last_name,omitempty" db:"last_name"`
	Roles          []string        `json:"roles,omitempty" db:"roles"`
	Scopes         []string        `json:"scopes,omitempty" db:"scopes"`
	TenantID       uuid.UUID       `json:"tenant_id,omitempty" db:"tenant_id"`
	IsActive       bool            `json:"is_active" db:"is_active"`
	EmailVerified  bool            `json:"email_verified" db:"email_verified"`
	PhoneVerified  bool            `json:"phone_verified" db:"phone_verified"`
	MFAEnabled     bool            `json:"mfa_enabled" db:"mfa_enabled"`
	MFASecret      string          `json:"-" db:"mfa_secret"`
	MFARecoveryCodes JSONSlice    `json:"-" db:"mfa_recovery_codes"`
	LastLoginAt    *time.Time      `json:"last_login_at,omitempty" db:"last_login_at"`
	CreatedAt      time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at" db:"updated_at"`
	DeletedAt      *time.Time      `json:"deleted_at,omitempty" db:"deleted_at"`
}

// MFASecret represents a TOTP secret for a user
type MFASecret struct {
	ID        uuid.UUID  `json:"id" db:"id"`
	UserID    uuid.UUID  `json:"user_id" db:"user_id"`
	Secret    string     `json:"-" db:"secret"`
	Confirmed bool       `json:"confirmed" db:"confirmed"`
	CreatedAt time.Time  `json:"created_at" db:"created_at"`
	ConfirmedAt *time.Time `json:"confirmed_at,omitempty" db:"confirmed_at"`
}

// OAuth2RefreshToken represents an OAuth2 refresh token (extends existing RefreshToken)
type OAuth2RefreshToken struct {
	ID        uuid.UUID  `json:"id" db:"id"`
	ClientID  uuid.UUID  `json:"client_id" db:"client_id"`
	UserID    uuid.UUID  `json:"user_id" db:"user_id"`
	TokenHash string     `json:"-" db:"token_hash"`
	Token     string     `json:"token,omitempty" db:"-"` // Plain token for response
	Scopes    []string   `json:"scopes" db:"scopes"`
	ExpiresAt time.Time  `json:"expires_at" db:"expires_at"`
	RevokedAt *time.Time `json:"revoked_at,omitempty" db:"revoked_at"`
	CreatedAt time.Time  `json:"created_at" db:"created_at"`
	FamilyID  string     `json:"family_id" db:"family_id"`
}

// ApiKeyScope represents a scope for an API key
type ApiKeyScope struct {
	ID        uuid.UUID `json:"id" db:"id"`
	ApiKeyID  uuid.UUID `json:"api_key_id" db:"api_key_id"`
	Scope     string    `json:"scope" db:"scope"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// ToAuthUser converts model.User to auth.User
func (u *User) ToAuthUser() *auth.User {
	return &auth.User{
		ID:            u.ID.String(),
		Email:         u.Email,
		Phone:         u.Phone,
		PasswordHash:  u.PasswordHash,
		FirstName:     u.FirstName,
		LastName:      u.LastName,
		Roles:         u.Roles,
		Scopes:        u.Scopes,
		TenantID:      u.TenantID.String(),
		IsActive:      u.IsActive,
		EmailVerified: u.EmailVerified,
		PhoneVerified: u.PhoneVerified,
		CreatedAt:     u.CreatedAt,
		UpdatedAt:     u.UpdatedAt,
		LastLoginAt:   u.LastLoginAt,
	}
}

// FromAuthUser creates model.User from auth.User
func FromAuthUser(u *auth.User) *User {
	userID, _ := uuid.Parse(u.ID)
	tenantID, _ := uuid.Parse(u.TenantID)
	return &User{
		ID:             userID,
		Email:          u.Email,
		Phone:          u.Phone,
		PasswordHash:   u.PasswordHash,
		FirstName:      u.FirstName,
		LastName:       u.LastName,
		Roles:          u.Roles,
		Scopes:         u.Scopes,
		TenantID:       tenantID,
		IsActive:       u.IsActive,
		EmailVerified:  u.EmailVerified,
		PhoneVerified:  u.PhoneVerified,
		CreatedAt:      u.CreatedAt,
		UpdatedAt:      u.UpdatedAt,
		LastLoginAt:    u.LastLoginAt,
	}
}

// ToAuthUser converts a User to an auth.User.
func ToAuthUser(u *User) *auth.User {
	return &auth.User{
		ID:            u.ID.String(),
		Email:         u.Email,
		Phone:         u.Phone,
		PasswordHash:  u.PasswordHash,
		FirstName:     u.FirstName,
		LastName:      u.LastName,
		Roles:         u.Roles,
		Scopes:        u.Scopes,
		TenantID:      u.TenantID.String(),
		IsActive:      u.IsActive,
		EmailVerified: u.EmailVerified,
		PhoneVerified: u.PhoneVerified,
		CreatedAt:     u.CreatedAt,
		UpdatedAt:     u.UpdatedAt,
		LastLoginAt:   u.LastLoginAt,
	}
}

// Session represents a user session
type Session struct {
	ID           uuid.UUID  `json:"id" db:"id"`
	UserID       uuid.UUID  `json:"user_id" db:"user_id"`
	RefreshToken string     `json:"refresh_token" db:"refresh_token"`
	UserAgent    string     `json:"user_agent,omitempty" db:"user_agent"`
	IP           string     `json:"ip,omitempty" db:"ip"`
	DeviceID     string     `json:"device_id,omitempty" db:"device_id"`
	ExpiresAt    time.Time  `json:"expires_at" db:"expires_at"`
	CreatedAt    time.Time  `json:"created_at" db:"created_at"`
	RevokedAt    *time.Time `json:"revoked_at,omitempty" db:"revoked_at"`
}

// RefreshToken represents a refresh token
type RefreshToken struct {
	ID        uuid.UUID `json:"id" db:"id"`
	UserID    uuid.UUID `json:"user_id" db:"user_id"`
	Token     string    `json:"token" db:"token"`
	ExpiresAt time.Time `json:"expires_at" db:"expires_at"`
	Revoked   bool      `json:"revoked" db:"revoked"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// Consent represents user consent (GDPR)
type Consent struct {
	ID          uuid.UUID `json:"id" db:"id"`
	UserID      uuid.UUID `json:"user_id" db:"user_id"`
	Type        string    `json:"type" db:"type"` // marketing, analytics, necessary
	Granted     bool      `json:"granted" db:"granted"`
	Version     string    `json:"version" db:"version"`
	IPAddress   string    `json:"ip_address,omitempty" db:"ip_address"`
	UserAgent   string    `json:"user_agent,omitempty" db:"user_agent"`
	GrantedAt   time.Time `json:"granted_at" db:"granted_at"`
	RevokedAt   *time.Time `json:"revoked_at,omitempty" db:"revoked_at"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// UserFilter represents user query filters
type UserFilter struct {
	Email      string
	Phone      string
	Roles      []string
	TenantID   *uuid.UUID
	IsActive   *bool
	Page       int
	PageSize   int
	SortBy     string
	SortOrder  string
}
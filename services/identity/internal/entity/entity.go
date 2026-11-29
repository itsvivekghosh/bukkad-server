package entity

import (
	"errors"
	"math/big"
	"time"
)

// Customer represents a customer account.
type Customer struct {
	ID             int64     `json:"id" db:"id"`
	Email          string    `json:"email" db:"email"`
	PasswordHash   string    `json:"-" db:"password_hash"`
	FullName       string    `json:"full_name" db:"full_name"`
	PhoneNumber    string    `json:"phone_number,omitempty" db:"phone_number"`
	Role           string    `json:"role" db:"role"`
	IsActive       bool      `json:"is_active" db:"is_active"`
	EmailVerified  bool      `json:"email_verified" db:"email_verified"`
	ReferralCode   string    `json:"referral_code,omitempty" db:"referral_code"`
	ReferredByID   *int64    `json:"referred_by_id,omitempty" db:"referred_by_id"`
	LoyaltyPoints  int       `json:"loyalty_points" db:"loyalty_points"`
	WalletBalance  float64   `json:"wallet_balance" db:"wallet_balance"`
	ProfileImageURL string   `json:"profile_image_url,omitempty" db:"profile_image_url"`
	TOTPSecret     string    `json:"-" db:"totp_secret"`
	TenantID       *int64    `json:"tenant_id,omitempty" db:"tenant_id"`
	MembershipPlan int64     `json:"membership_plan,omitempty" db:"membership_plan"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time `json:"updated_at" db:"updated_at"`
}

// User represents a user account record (shared across roles).
type User struct {
	ID              int64     `json:"id" db:"id"`
	Email           string    `json:"email" db:"email"`
	PasswordHash    string    `json:"-" db:"password_hash"`
	FirstName       string    `json:"first_name" db:"first_name"`
	LastName        string    `json:"last_name" db:"last_name"`
	PhoneNumber     string    `json:"phone_number,omitempty" db:"phone_number"`
	Role            string    `json:"role" db:"role"`
	IsActive        bool      `json:"is_active" db:"is_active"`
	EmailVerified   bool      `json:"email_verified" db:"email_verified"`
	PhoneVerified   bool      `json:"phone_verified" db:"phone_verified"`
	ProfileCompleted bool      `json:"profile_completed" db:"profile_completed"`
	TOTPEnabled     bool      `json:"totp_enabled" db:"totp_enabled"`
	TOTPConfirmedAt *time.Time `json:"totp_confirmed_at,omitempty" db:"totp_confirmed_at"`
	CreatedAt       time.Time `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time `json:"updated_at" db:"updated_at"`
}

// Admin represents an admin account.
type Admin struct {
	ID           int64     `json:"id" db:"id"`
	Email        string    `json:"email" db:"email"`
	PasswordHash string    `json:"-" db:"password_hash"`
	FullName     string    `json:"full_name" db:"full_name"`
	Role         string    `json:"role" db:"role"`
	IsActive     bool      `json:"is_active" db:"is_active"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

// RefreshToken represents a refresh token session.
type RefreshToken struct {
	ID        string     `json:"id" db:"id"`
	CustomerID int64     `json:"customer_id" db:"customer_id"`
	TokenHash string     `json:"-" db:"token_hash"`
	FamilyID  string     `json:"family_id" db:"family_id"`
	UserAgent string     `json:"user_agent,omitempty" db:"user_agent"`
	DeviceID  string     `json:"device_id,omitempty" db:"device_id"`
	RevokedAt *time.Time `json:"revoked_at,omitempty" db:"revoked_at"`
	ExpiresAt time.Time  `json:"expires_at" db:"expires_at"`
	CreatedAt time.Time  `json:"created_at" db:"created_at"`
}

// NewRefreshToken creates a new refresh token.
func NewRefreshToken(customerID int64, tokenHash string, expiresAt time.Time) *RefreshToken {
	return &RefreshToken{
		ID:        big.NewInt(0).SetBytes([]byte{}).String(), // placeholder, will be set by repo
		CustomerID: customerID,
		TokenHash: tokenHash,
		ExpiresAt: expiresAt,
		CreatedAt: time.Now().UTC(),
	}
}

// IsActiveAt returns true if the token is not revoked and not expired at the given time.
func (r *RefreshToken) IsActiveAt(t time.Time) bool {
	return r.RevokedAt == nil && t.Before(r.ExpiresAt)
}

// PasswordResetToken represents a password reset token.
type PasswordResetToken struct {
	ID        int64     `json:"id" db:"id"`
	UserID    int64     `json:"user_id" db:"user_id"`
	TokenHash string    `json:"-" db:"token_hash"`
	Used      bool      `json:"used" db:"used"`
	ExpiresAt time.Time `json:"expires_at" db:"expires_at"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// RsaSigningKeys represents a set of RSA signing keys for JWT signing with rotation support.
type RsaSigningKeys struct {
	ID          int64     `json:"id" db:"id"`
	KeyID       string    `json:"kid" db:"kid"`
	PrivateKey  string    `json:"-" db:"private_key_pem"`
	PublicKey   string    `json:"public_key_pem" db:"public_key_pem"`
	Algorithm   string    `json:"alg" db:"algorithm"` // RS256, RS512, etc.
	IsActive    bool      `json:"active" db:"is_active"`
	IsCurrent   bool      `json:"current" db:"is_current"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty" db:"expires_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// JWKS represents a JSON Web Key Set for public key distribution.
type JWKS struct {
	Keys []JWK `json:"keys"`
}

// JWK represents a JSON Web Key.
type JWK struct {
	Kty string `json:"kty"` // "RSA"
	Kid string `json:"kid"`
	Use string `json:"use"` // "sig"
	Alg string `json:"alg"` // RS256
	N   string `json:"n"`   // modulus
	E   string `json:"e"`   // exponent
}

// Role constants
const (
	RoleCustomer       = "CUSTOMER"
	RoleRestaurantOwner = "RESTAURANT_OWNER"
	RoleDeliveryAgent  = "DELIVERY_AGENT"
	RoleAdmin          = "ADMIN"
)

// NormalizeRole normalizes the requested role to uppercase and validates it.
func NormalizeRole(requestedRole string) (string, error) {
	if requestedRole == "" || requestedRole == " " {
		return RoleCustomer, nil
	}
	upper := requestedRole
	for i := 0; i < len(upper); i++ {
		if upper[i] >= 'a' && upper[i] <= 'z' {
			upper = upper[:i] + string(upper[i]-'a'+'A') + upper[i+1:]
		}
	}
	switch upper {
	case RoleCustomer, RoleRestaurantOwner, RoleDeliveryAgent:
		return upper, nil
	default:
		return "", ErrUnsupportedRole
	}
}

var ErrUnsupportedRole = errors.New("unsupported self-registration role")
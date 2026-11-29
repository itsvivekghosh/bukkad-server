package model

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// Tenant represents a multi-tenant boundary
type Tenant struct {
	ID          uuid.UUID  `json:"id" db:"id"`
	Name        string     `json:"name" db:"name"`
	Slug        string     `json:"slug" db:"slug"`
	Domain      string     `json:"domain,omitempty" db:"domain"`
	BrandName   string     `json:"brand_name,omitempty" db:"brand_name"`
	Status      string     `json:"status" db:"status"`
	Settings    JSONMap    `json:"settings,omitempty" db:"settings"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at" db:"updated_at"`
	DeletedAt   *time.Time `json:"deleted_at,omitempty" db:"deleted_at"`
}

// TenantStatus constants
const (
	TenantStatusActive   = "ACTIVE"
	TenantStatusInactive = "INACTIVE"
	TenantStatusSuspended = "SUSPENDED"
)

// Device represents a user device (extended with trust info)
type Device struct {
	ID           uuid.UUID  `json:"id" db:"id"`
	UserID       uuid.UUID  `json:"user_id" db:"user_id"`
	DeviceID     string     `json:"device_id" db:"device_id"`
	Name         string     `json:"name,omitempty" db:"name"`
	Platform     string     `json:"platform,omitempty" db:"platform"` // ios, android, web
	PushToken    string     `json:"push_token,omitempty" db:"push_token"`
	LastActiveAt time.Time  `json:"last_active_at" db:"last_active_at"`
	IsTrusted    bool       `json:"is_trusted" db:"is_trusted"`
	TrustedAt    *time.Time `json:"trusted_at,omitempty" db:"trusted_at"`
	CreatedAt    time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at" db:"updated_at"`
}

// ConsentRecord is an immutable audit row for consent changes
type ConsentRecord struct {
	ID         uuid.UUID `json:"id" db:"id"`
	UserID     uuid.UUID `json:"user_id" db:"user_id"`
	ConsentID  *uuid.UUID `json:"consent_id,omitempty" db:"consent_id"`
	Type       string    `json:"type" db:"type"`
	Action     string    `json:"action" db:"action"` // granted, revoked, updated
	Version    string    `json:"version" db:"version"`
	IPAddress  string    `json:"ip_address,omitempty" db:"ip_address"`
	UserAgent  string    `json:"user_agent,omitempty" db:"user_agent"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
}

// MFABackupCode represents a single-use recovery code
type MFABackupCode struct {
	ID        uuid.UUID  `json:"id" db:"id"`
	UserID    uuid.UUID  `json:"user_id" db:"user_id"`
	CodeHash  string     `json:"-" db:"code_hash"`
	UsedAt    *time.Time `json:"used_at,omitempty" db:"used_at"`
	CreatedAt time.Time  `json:"created_at" db:"created_at"`
}

// AccountLockout tracks failed login attempts for a user
type AccountLockout struct {
	ID             uuid.UUID  `json:"id" db:"id"`
	UserID         uuid.UUID  `json:"user_id" db:"user_id"`
	FailedAttempts int        `json:"failed_attempts" db:"failed_attempts"`
	FirstFailedAt  time.Time  `json:"first_failed_at" db:"first_failed_at"`
	LastFailedAt   time.Time  `json:"last_failed_at" db:"last_failed_at"`
	LockedUntil    *time.Time `json:"locked_until,omitempty" db:"locked_until"`
	CreatedAt      time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at" db:"updated_at"`
}

// LoginAudit records a login attempt for security monitoring
type LoginAudit struct {
	ID         uuid.UUID  `json:"id" db:"id"`
	UserID     *uuid.UUID `json:"user_id,omitempty" db:"user_id"`
	Identifier string     `json:"identifier,omitempty" db:"identifier"`
	Success    bool       `json:"success" db:"success"`
	Reason     string     `json:"reason,omitempty" db:"reason"`
	IP         string     `json:"ip,omitempty" db:"ip"`
	UserAgent  string     `json:"user_agent,omitempty" db:"user_agent"`
	DeviceID   string     `json:"device_id,omitempty" db:"device_id"`
	CreatedAt  time.Time  `json:"created_at" db:"created_at"`
}

// ApiKey represents a machine-to-machine credential
type ApiKey struct {
	ID         uuid.UUID  `json:"id" db:"id"`
	UserID     *uuid.UUID `json:"user_id,omitempty" db:"user_id"`
	TenantID   *uuid.UUID `json:"tenant_id,omitempty" db:"tenant_id"`
	Name       string     `json:"name" db:"name"`
	KeyPrefix  string     `json:"key_prefix" db:"key_prefix"`
	KeyHash    string     `json:"-" db:"key_hash"`
	Scopes     JSONSlice  `json:"scopes,omitempty" db:"scopes"`
	IsActive   bool       `json:"is_active" db:"is_active"`
	LastUsedAt *time.Time `json:"last_used_at,omitempty" db:"last_used_at"`
	ExpiresAt  *time.Time `json:"expires_at,omitempty" db:"expires_at"`
	CreatedAt  time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at" db:"updated_at"`
	RevokedAt  *time.Time `json:"revoked_at,omitempty" db:"revoked_at"`
}

// OAuth2Client represents an OAuth2 client application (extended)
type OAuth2Client struct {
	ID           uuid.UUID `json:"id" db:"id"`
	Name         string    `json:"name" db:"name"`
	Secret       string    `json:"-" db:"secret"`
	SecretHash   string    `json:"-" db:"secret_hash"`
	RedirectURIs []string  `json:"redirect_uris" db:"redirect_uris"`
	Scopes       []string  `json:"scopes" db:"scopes"`
	GrantTypes   []string  `json:"grant_types" db:"grant_types"`
	IsActive     bool      `json:"is_active" db:"is_active"`
	IsTrusted    bool      `json:"is_trusted" db:"is_trusted"` // For internal/service clients
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

// OAuth2AuthorizationCode represents an OAuth2 authorization code (extended)
type OAuth2AuthorizationCode struct {
	ID                   uuid.UUID `json:"id" db:"id"`
	ClientID             uuid.UUID `json:"client_id" db:"client_id"`
	UserID               uuid.UUID `json:"user_id" db:"user_id"`
	Code                 string    `json:"code" db:"code"`
	CodeHash             string    `json:"-" db:"code_hash"`
	RedirectURI          string    `json:"redirect_uri" db:"redirect_uri"`
	Scopes               []string  `json:"scopes" db:"scopes"`
	CodeChallenge        string    `json:"code_challenge,omitempty" db:"code_challenge"`         // PKCE
	CodeChallengeMethod  string    `json:"code_challenge_method,omitempty" db:"code_challenge_method"` // PKCE
	ExpiresAt            time.Time `json:"expires_at" db:"expires_at"`
	CreatedAt            time.Time `json:"created_at" db:"created_at"`
}

// OAuth2AccessToken represents an OAuth2 access token (extended)
type OAuth2AccessToken struct {
	ID        uuid.UUID `json:"id" db:"id"`
	ClientID  uuid.UUID `json:"client_id" db:"client_id"`
	UserID    uuid.UUID `json:"user_id" db:"user_id"`
	TokenHash string    `json:"-" db:"token_hash"`
	Token     string    `json:"token,omitempty" db:"-"` // Plain token for response
	Scopes    []string  `json:"scopes" db:"scopes"`
	ExpiresAt time.Time `json:"expires_at" db:"expires_at"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// PasswordResetToken represents a password reset token (extended)
type PasswordResetToken struct {
	ID        uuid.UUID `json:"id" db:"id"`
	UserID    uuid.UUID `json:"user_id" db:"user_id"`
	TokenHash string    `json:"-" db:"token_hash"`
	Token     string    `json:"token,omitempty" db:"-"` // Plain token for response
	ExpiresAt time.Time `json:"expires_at" db:"expires_at"`
	Used      bool      `json:"used" db:"used"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// EmailVerificationToken represents an email verification token (extended)
type EmailVerificationToken struct {
	ID        uuid.UUID `json:"id" db:"id"`
	UserID    uuid.UUID `json:"user_id" db:"user_id"`
	TokenHash string    `json:"-" db:"token_hash"`
	Token     string    `json:"token,omitempty" db:"-"` // Plain token for response
	Email     string    `json:"email" db:"email"`
	ExpiresAt time.Time `json:"expires_at" db:"expires_at"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// PhoneVerificationToken represents a phone verification token (extended)
type PhoneVerificationToken struct {
	ID        uuid.UUID `json:"id" db:"id"`
	UserID    uuid.UUID `json:"user_id" db:"user_id"`
	TokenHash string    `json:"-" db:"token_hash"`
	Token     string    `json:"token,omitempty" db:"-"` // Plain token for response
	Phone     string    `json:"phone" db:"phone"`
	ExpiresAt time.Time `json:"expires_at" db:"expires_at"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// Address represents a saved delivery address
type Address struct {
	ID           uuid.UUID  `json:"id" db:"id"`
	UserID       uuid.UUID  `json:"user_id" db:"user_id"`
	Label        string     `json:"label,omitempty" db:"label"`
	Recipient    string     `json:"recipient" db:"recipient"`
	Phone        string     `json:"phone,omitempty" db:"phone"`
	Line1        string     `json:"line1" db:"line1"`
	Line2        string     `json:"line2,omitempty" db:"line2"`
	Landmark     string     `json:"landmark,omitempty" db:"landmark"`
	City         string     `json:"city" db:"city"`
	State        string     `json:"state" db:"state"`
	Pincode      string     `json:"pincode" db:"pincode"`
	Country      string     `json:"country" db:"country"`
	Latitude     *float64   `json:"latitude,omitempty" db:"latitude"`
	Longitude    *float64   `json:"longitude,omitempty" db:"longitude"`
	IsDefault    bool       `json:"is_default" db:"is_default"`
	CreatedAt    time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at" db:"updated_at"`
}

// MembershipPlan represents a subscription plan offering
type MembershipPlan struct {
	ID                uuid.UUID       `json:"id" db:"id"`
	Code              string          `json:"code" db:"code"`
	Name              string          `json:"name" db:"name"`
	Description       string          `json:"description,omitempty" db:"description"`
	Price             decimal.Decimal `json:"price" db:"price"`
	Currency          string          `json:"currency" db:"currency"`
	BillingPeriod     string          `json:"billing_period" db:"billing_period"`
	Benefits          JSONSlice       `json:"benefits,omitempty" db:"benefits"`
	IsActive          bool            `json:"is_active" db:"is_active"`
	FreeDelivery      bool            `json:"free_delivery" db:"free_delivery"`
	DiscountPercent   decimal.Decimal `json:"discount_percent" db:"discount_percent"`
	TierLevel         int             `json:"tier_level" db:"tier_level"`
	MaxDiscountPercent *decimal.Decimal `json:"max_discount_percent,omitempty" db:"max_discount_percent"`
	ReferralBonusPercent *decimal.Decimal `json:"referral_bonus_percent,omitempty" db:"referral_bonus_percent"`
	ReferralMaxPerMonth int            `json:"referral_max_per_month" db:"referral_max_per_month"`
	CreatedAt         time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt         time.Time       `json:"updated_at" db:"updated_at"`
}

// MembershipStatus constants
const (
	MembershipStatusActive   = "ACTIVE"
	MembershipStatusPaused   = "PAUSED"
	MembershipStatusExpired  = "EXPIRED"
	MembershipStatusCancelled = "CANCELLED"
)

// CustomerMembership represents a user's subscription to a plan
type CustomerMembership struct {
	ID           uuid.UUID  `json:"id" db:"id"`
	CustomerID   uuid.UUID  `json:"customer_id" db:"customer_id"`
	PlanID       uuid.UUID  `json:"plan_id" db:"plan_id"`
	PlanName     string     `json:"plan_name,omitempty" db:"plan_name"`
	PlanCode     string     `json:"plan_code,omitempty" db:"plan_code"`
	Status       string     `json:"status" db:"status"`
	StartedAt    time.Time  `json:"started_at" db:"started_at"`
	ExpiresAt    *time.Time `json:"expires_at,omitempty" db:"expires_at"`
	CancelledAt  *time.Time `json:"cancelled_at,omitempty" db:"cancelled_at"`
	RenewalDate  *time.Time `json:"renewal_date,omitempty" db:"renewal_date"`
	AutoRenew    bool       `json:"auto_renew" db:"auto_renew"`
	CreatedAt    time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at" db:"updated_at"`
}

// FavoriteRestaurant represents a user's saved restaurant
type FavoriteRestaurant struct {
	ID             uuid.UUID `json:"id" db:"id"`
	UserID         uuid.UUID `json:"user_id" db:"user_id"`
	RestaurantID   uuid.UUID `json:"restaurant_id" db:"restaurant_id"`
	RestaurantName string    `json:"restaurant_name,omitempty" db:"restaurant_name"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
}

// AffiliateCode represents a referral code owned by a user
type AffiliateCode struct {
	ID            uuid.UUID       `json:"id" db:"id"`
	UserID        uuid.UUID       `json:"user_id" db:"user_id"`
	Code          string          `json:"code" db:"code"`
	Status        string          `json:"status" db:"status"`
	RewardAmount  decimal.Decimal `json:"reward_amount" db:"reward_amount"`
	ExpiresAt     *time.Time      `json:"expires_at,omitempty" db:"expires_at"`
	CreatedAt     time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at" db:"updated_at"`
}

// Affiliate status constants
const (
	AffiliateStatusActive   = "ACTIVE"
	AffiliateStatusExpired  = "EXPIRED"
	AffiliateStatusDisabled = "DISABLED"
)

// AffiliateReferral represents an attributed referral event
type AffiliateReferral struct {
	ID               uuid.UUID  `json:"id" db:"id"`
	AffiliateCodeID  uuid.UUID  `json:"affiliate_code_id" db:"affiliate_code_id"`
	ReferrerUserID   uuid.UUID  `json:"referrer_user_id" db:"referrer_user_id"`
	ReferredUserID   *uuid.UUID `json:"referred_user_id,omitempty" db:"referred_user_id"`
	ReferredPhone    string     `json:"referred_phone,omitempty" db:"referred_phone"`
	Status           string     `json:"status" db:"status"`
	RewardAmount     decimal.Decimal `json:"reward_amount" db:"reward_amount"`
	ConvertedAt      *time.Time `json:"converted_at,omitempty" db:"converted_at"`
	CreatedAt        time.Time  `json:"created_at" db:"created_at"`
}

// Referral status constants
const (
	ReferralStatusPending   = "PENDING"
	ReferralStatusRegistered = "REGISTERED"
	ReferralStatusConverted = "CONVERTED"
	ReferralStatusRejected  = "REJECTED"
)

// WalletCreditType represents the type of wallet credit
type WalletCreditType string

const (
	WalletCreditTypeReferralBonus    WalletCreditType = "REFERRAL_BONUS"
	WalletCreditTypeRefereeBonus     WalletCreditType = "REFEREE_BONUS"
	WalletCreditTypeAffiliateReward  WalletCreditType = "AFFILIATE_REWARD"
	WalletCreditTypePromoCredit      WalletCreditType = "PROMO_CREDIT"
	WalletCreditTypeRefund           WalletCreditType = "REFUND"
)

// WalletCredit represents a credit in a user's wallet
type WalletCredit struct {
	ID          uuid.UUID        `json:"id" db:"id"`
	UserID      uuid.UUID        `json:"user_id" db:"user_id"`
	Type        WalletCreditType `json:"type" db:"type"`
	Amount      decimal.Decimal  `json:"amount" db:"amount"`
	Description string           `json:"description,omitempty" db:"description"`
	ReferenceID *uuid.UUID       `json:"reference_id,omitempty" db:"reference_id"` // referral ID, affiliate code ID, etc.
	CreatedAt   time.Time        `json:"created_at" db:"created_at"`
}

// WalletCreditFilter narrows wallet credit queries
type WalletCreditFilter struct {
	UserID *uuid.UUID
	Type   WalletCreditType
	Limit  int
	Offset int
}

// NotificationPreference holds per-channel notification opt-ins
type NotificationPreference struct {
	ID        uuid.UUID `json:"id" db:"id"`
	UserID    uuid.UUID `json:"user_id" db:"user_id"`
	Channel   string    `json:"channel" db:"channel"`
	Enabled   bool      `json:"enabled" db:"enabled"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// Verification status constants
const (
	VerificationStatusPending  = "PENDING"
	VerificationStatusVerified = "VERIFIED"
	VerificationStatusExpired  = "EXPIRED"
)

// Filter structs

// AddressFilter narrows address queries
type AddressFilter struct {
	UserID *uuid.UUID
	Limit  int
	Offset int
}

// MembershipFilter narrows membership plan queries
type MembershipFilter struct {
	Active *bool
	Limit  int
	Offset int
}

// FavoriteFilter narrows favourite queries
type FavoriteFilter struct {
	UserID *uuid.UUID
	Limit  int
	Offset int
}

// AffiliateFilter narrows affiliate queries
type AffiliateFilter struct {
	UserID *uuid.UUID
	Code   string
	Status string
	Limit  int
	Offset int
}

// ConsentFilter narrows consent queries
type ConsentFilter struct {
	UserID *uuid.UUID
	Type   string
	Limit  int
	Offset int
}

// ApiKeyFilter narrows API key queries
type ApiKeyFilter struct {
	UserID   *uuid.UUID
	TenantID *uuid.UUID
	IsActive *bool
	Limit    int
	Offset   int
}

// DeviceFilter narrows device queries
type DeviceFilter struct {
	UserID   *uuid.UUID
	Trusted  *bool
	Limit    int
	Offset   int
}

// LockoutFilter narrows lockout queries
type LockoutFilter struct {
	UserID *uuid.UUID
	Limit  int
	Offset int
}

// LoginAuditFilter narrows login audit queries
type LoginAuditFilter struct {
	UserID *uuid.UUID
	Success *bool
	Limit   int
	Offset  int
}

// Request DTOs

// RegisterRequest is the sign-up payload
type RegisterRequest struct {
	Email        string `json:"email" binding:"required,email"`
	Phone        string `json:"phone"`
	Password     string `json:"password" binding:"required,min=8"`
	FirstName    string `json:"first_name"`
	LastName     string `json:"last_name"`
	Role         string `json:"role"` // CUSTOMER, RESTAURANT_OWNER, DELIVERY_AGENT
	ReferralCode string `json:"referral_code"`
}

// LoginRequest is the sign-in payload
type LoginRequest struct {
	Identifier string `json:"identifier" binding:"required"`
	Password   string `json:"password" binding:"required"`
	OTPCode    string `json:"otp_code"`
	DeviceID   string `json:"device_id"`
}

// RefreshRequest wraps a refresh token
type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
	DeviceID     string `json:"device_id"`
}

// AddressRequest is the create/update payload for addresses
type AddressRequest struct {
	Label     string   `json:"label"`
	Recipient string   `json:"recipient" binding:"required"`
	Phone     string   `json:"phone"`
	Line1     string   `json:"line1" binding:"required"`
	Line2     string   `json:"line2"`
	Landmark  string   `json:"landmark"`
	City      string   `json:"city" binding:"required"`
	State     string   `json:"state" binding:"required"`
	Pincode   string   `json:"pincode" binding:"required"`
	Country   string   `json:"country"`
	Latitude  *float64 `json:"latitude"`
	Longitude *float64 `json:"longitude"`
	IsDefault bool     `json:"is_default"`
}

// ChangePasswordRequest is the password rotation payload
type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=8"`
}

// DeviceRegisterRequest registers a push-capable device
type DeviceRegisterRequest struct {
	DeviceID  string `json:"device_id" binding:"required"`
	Name      string `json:"name"`
	Platform  string `json:"platform" binding:"required"`
	PushToken string `json:"push_token"`
}

// ConsentRequest records a consent decision
type ConsentRequest struct {
	Type      string `json:"type" binding:"required"`
	Granted   bool   `json:"granted"`
	Version   string `json:"version" binding:"required"`
	IPAddress string `json:"ip_address"`
	UserAgent string `json:"user_agent"`
}

// ApiKeyRequest creates an API key
type ApiKeyRequest struct {
	Name      string   `json:"name" binding:"required"`
	Scopes    []string `json:"scopes"`
	ExpiresAt *string  `json:"expires_at"` // RFC3339 format
}

// OAuth2ClientRequest creates an OAuth2 client
type OAuth2ClientRequest struct {
	Name         string   `json:"name" binding:"required"`
	RedirectURIs []string `json:"redirect_uris" binding:"required"`
	Scopes       []string `json:"scopes"`
	GrantTypes   []string `json:"grant_types"`
	IsTrusted    bool     `json:"is_trusted"`
}

// TokenRequest for OAuth2 token endpoint
type TokenRequest struct {
	GrantType    string `json:"grant_type" binding:"required"`
	Code         string `json:"code"`
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
	RedirectURI  string `json:"redirect_uri"`
	RefreshToken string `json:"refresh_token"`
	Scope        string `json:"scope"`
}

// ForgotPasswordRequest requests a password reset
type ForgotPasswordRequest struct {
	Email string `json:"email" binding:"required,email"`
}

// ResetPasswordRequest resets password with token
type ResetPasswordRequest struct {
	Token       string `json:"token" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=8"`
}

// VerifyEmailRequest verifies email with password
type VerifyEmailRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// TotpEnrollRequest enrolls in TOTP MFA
type TotpEnrollRequest struct {
	// No fields needed - uses authenticated user
}

// TotpConfirmRequest confirms TOTP enrollment
type TotpConfirmRequest struct {
	Code string `json:"code" binding:"required,len=6"`
}

// TotpVerifyRequest verifies TOTP code at login
type TotpVerifyRequest struct {
	Code string `json:"code" binding:"required,len=6"`
}

// Response DTOs

// LoginResponse is returned after successful authentication
type LoginResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int64  `json:"expires_in"`
	User         *User  `json:"user"`
}

// MFAEnrollResponse returns the TOTP provisioning payload
type MFAEnrollResponse struct {
	Secret     string   `json:"secret"`
	QRCodeURL  string   `json:"qr_code_url"`
	BackupCodes []string `json:"backup_codes,omitempty"`
}

// TokenIntrospectResponse describes an access token
type TokenIntrospectResponse struct {
	Active   bool     `json:"active"`
	UserID   string   `json:"user_id,omitempty"`
	Scopes   []string `json:"scope,omitempty"`
	Exp      int64    `json:"exp,omitempty"`
	ClientID string   `json:"client_id,omitempty"`
}

// UserProfileResponse is the public projection of a user
type UserProfileResponse struct {
	ID            uuid.UUID  `json:"id"`
	Email         string     `json:"email"`
	Phone         string     `json:"phone,omitempty"`
	FirstName     string     `json:"first_name,omitempty"`
	LastName      string     `json:"last_name,omitempty"`
	IsActive      bool       `json:"is_active"`
	EmailVerified bool       `json:"email_verified"`
	PhoneVerified bool       `json:"phone_verified"`
	MFAEnabled    bool       `json:"mfa_enabled"`
	LastLoginAt   *time.Time `json:"last_login_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
}

// ApiKeyResponse returns API key with plain key (only on creation)
type ApiKeyResponse struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Key       string    `json:"key,omitempty"` // Only on creation
	KeyPrefix string    `json:"key_prefix"`
	Scopes    []string  `json:"scopes"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

// DeviceResponse returns device info
type DeviceResponse struct {
	ID           uuid.UUID  `json:"id"`
	DeviceID     string     `json:"device_id"`
	Name         string     `json:"name,omitempty"`
	Platform     string     `json:"platform,omitempty"`
	LastActiveAt time.Time  `json:"last_active_at"`
	IsTrusted    bool       `json:"is_trusted"`
	TrustedAt    *time.Time `json:"trusted_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
}

// ConsentResponse returns consent info
type ConsentResponse struct {
	ID        uuid.UUID  `json:"id"`
	Type      string     `json:"type"`
	Granted   bool       `json:"granted"`
	Version   string     `json:"version"`
	GrantedAt time.Time  `json:"granted_at"`
	RevokedAt *time.Time `json:"revoked_at,omitempty"`
}

// LockoutStatusResponse returns account lockout status
type LockoutStatusResponse struct {
	LockedUntil    *time.Time `json:"locked_until,omitempty"`
	FailedAttempts int        `json:"failed_attempts"`
	IsLocked       bool       `json:"is_locked"`
}

// LoginAuditResponse returns login audit entry
type LoginAuditResponse struct {
	ID         uuid.UUID  `json:"id"`
	UserID     *uuid.UUID `json:"user_id,omitempty"`
	Identifier string     `json:"identifier,omitempty"`
	Success    bool       `json:"success"`
	Reason     string     `json:"reason,omitempty"`
	IP         string     `json:"ip,omitempty"`
	UserAgent  string     `json:"user_agent,omitempty"`
	DeviceID   string     `json:"device_id,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
}

// ReferralInfoResponse returns referral info
type ReferralInfoResponse struct {
	ReferralCode         string  `json:"referral_code"`
	ReferralsCount       int     `json:"referrals_count"`
	ReferralBonusEarned  float64 `json:"referral_bonus_earned"`
}

// OAuth2ClientResponse returns OAuth2 client (without secret)
type OAuth2ClientResponse struct {
	ID           uuid.UUID `json:"id"`
	Name         string    `json:"name"`
	RedirectURIs []string  `json:"redirect_uris"`
	Scopes       []string  `json:"scopes"`
	GrantTypes   []string  `json:"grant_types"`
	IsActive     bool      `json:"is_active"`
	IsTrusted    bool      `json:"is_trusted"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// OAuth2ClientWithSecret returns OAuth2 client with secret (only on creation)
type OAuth2ClientWithSecret struct {
	OAuth2ClientResponse
	Secret string `json:"secret"`
}

// TenantResponse returns tenant info
type TenantResponse struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	Domain    string    `json:"domain,omitempty"`
	BrandName string    `json:"brand_name,omitempty"`
	Status    string    `json:"status"`
	Settings  JSONMap   `json:"settings,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// MembershipPlanResponse returns membership plan
type MembershipPlanResponse struct {
	ID                uuid.UUID       `json:"id"`
	Code              string          `json:"code"`
	Name              string          `json:"name"`
	Description       string          `json:"description,omitempty"`
	Price             decimal.Decimal `json:"price"`
	Currency          string          `json:"currency"`
	BillingPeriod     string          `json:"billing_period"`
	Benefits          JSONSlice       `json:"benefits,omitempty"`
	IsActive          bool            `json:"is_active"`
	FreeDelivery      bool            `json:"free_delivery"`
	DiscountPercent   decimal.Decimal `json:"discount_percent"`
	TierLevel         int             `json:"tier_level"`
	MaxDiscountPercent *decimal.Decimal `json:"max_discount_percent,omitempty"`
	ReferralBonusPercent *decimal.Decimal `json:"referral_bonus_percent,omitempty"`
	ReferralMaxPerMonth int            `json:"referral_max_per_month"`
	CreatedAt         time.Time       `json:"created_at"`
	UpdatedAt         time.Time       `json:"updated_at"`
}

// CustomerMembershipResponse returns customer membership
type CustomerMembershipResponse struct {
	ID          uuid.UUID  `json:"id"`
	PlanID      uuid.UUID  `json:"plan_id"`
	PlanName    string     `json:"plan_name,omitempty"`
	PlanCode    string     `json:"plan_code,omitempty"`
	Status      string     `json:"status"`
	StartedAt   time.Time  `json:"started_at"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
	CancelledAt *time.Time `json:"cancelled_at,omitempty"`
	RenewalDate *time.Time `json:"renewal_date,omitempty"`
	AutoRenew   bool       `json:"auto_renew"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// AddressResponse returns address
type AddressResponse struct {
	ID        uuid.UUID  `json:"id"`
	Label     string     `json:"label,omitempty"`
	Recipient string     `json:"recipient"`
	Phone     string     `json:"phone,omitempty"`
	Line1     string     `json:"line1"`
	Line2     string     `json:"line2,omitempty"`
	Landmark  string     `json:"landmark,omitempty"`
	City      string     `json:"city"`
	State     string     `json:"state"`
	Pincode   string     `json:"pincode"`
	Country   string     `json:"country"`
	Latitude  *float64   `json:"latitude,omitempty"`
	Longitude *float64   `json:"longitude,omitempty"`
	IsDefault bool       `json:"is_default"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

// FavoriteResponse returns favorite restaurant
type FavoriteResponse struct {
	ID           uuid.UUID `json:"id"`
	RestaurantID uuid.UUID `json:"restaurant_id"`
	CreatedAt    time.Time `json:"created_at"`
}

// AffiliateCodeResponse returns affiliate code
type AffiliateCodeResponse struct {
	ID        uuid.UUID  `json:"id"`
	Code      string     `json:"code"`
	Status    string     `json:"status"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

// AffiliateStatsResponse returns affiliate stats
type AffiliateStatsResponse struct {
	ReferralsCount     int     `json:"referrals_count"`
	ReferralBonusEarned float64 `json:"referral_bonus_earned"`
}

// PlatformCitiesResponse returns platform cities
type PlatformCitiesResponse struct {
	Cities []map[string]interface{} `json:"cities"`
	Count  int                       `json:"count"`
}

// DataExportResponse returns data export job
type DataExportResponse struct {
	JobID      string                 `json:"job_id"`
	Status     string                 `json:"status"`
	DownloadURL string                `json:"download_url"`
	Data       map[string]interface{} `json:"data"`
}

// CustomerAccountProfileByIdResponse returns customer profile for admin
type CustomerAccountProfileByIdResponse struct {
	ID            uuid.UUID `json:"id"`
	Email         string    `json:"email"`
	Phone         string    `json:"phone,omitempty"`
	FirstName     string    `json:"first_name"`
	LastName      string    `json:"last_name"`
	Roles         []string  `json:"roles"`
	IsActive      bool      `json:"is_active"`
	EmailVerified bool      `json:"email_verified"`
	PhoneVerified bool      `json:"phone_verified"`
	Membership    *CustomerMembershipResponse `json:"membership,omitempty"`
	Addresses     []*Address    `json:"addresses,omitempty"`
	NotificationPrefs []*NotificationPreference `json:"notification_prefs,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// CustomerAccountMembershipStatusResponse returns membership status
type CustomerAccountMembershipStatusResponse struct {
	HasActiveMembership bool                     `json:"has_active_membership"`
	Membership          *CustomerMembershipResponse `json:"membership,omitempty"`
}

// DataExportResponse returns data export job
// (moved below to avoid duplicate)

type DeviceTokenRequest struct {
	DeviceToken string `json:"device_token" binding:"required"`
	Platform    string `json:"platform" binding:"required"`
	Name        string `json:"name"`
}

type NotificationPreferenceRequest struct {
	Channel string `json:"channel" binding:"required"`
	Enabled bool   `json:"enabled"`
}

// JWKSStatusResponse returns JWKS status
type JWKSStatusResponse struct {
	KeyID             string    `json:"key_id"`
	Algorithm         string    `json:"algorithm"`
	JWKSEndpoint      string    `json:"jwks_endpoint"`
	LastRefreshTimestamp   string    `json:"last_refresh_timestamp"`
	NextRefreshTimestamp   string    `json:"next_refresh_timestamp"`
}

// JWKSRefreshResponse represents JWKS refresh response
type JWKSRefreshResponse struct {
	Refreshed   bool      `json:"refreshed"`
	Timestamp   string    `json:"timestamp"`
	Message     string    `json:"message"`
}

// JWKSResponse returns JWKS
type JWKSResponse struct {
	Keys []map[string]interface{} `json:"keys"`
}
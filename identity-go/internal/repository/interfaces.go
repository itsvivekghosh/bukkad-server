package repository

import (
	"context"

	"github.com/bhukkad/identity-go/internal/model"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// UserRepositoryInterface defines the interface for user repository operations
type UserRepositoryInterface interface {
	CreateUser(ctx context.Context, user *model.User) error
	GetUserByID(ctx context.Context, id uuid.UUID) (*model.User, error)
	GetUserByEmail(ctx context.Context, email string) (*model.User, error)
	GetUserByPhone(ctx context.Context, phone string) (*model.User, error)
	UpdateUser(ctx context.Context, user *model.User) error
	DeleteUser(ctx context.Context, id uuid.UUID) error
	ListUsers(ctx context.Context, filter model.UserFilter) ([]*model.User, int64, error)
	UpdateLastLogin(ctx context.Context, id uuid.UUID) error
	UpdateMFA(ctx context.Context, id uuid.UUID, enabled bool, secret string) error
	UpdateEmailVerified(ctx context.Context, id uuid.UUID, verified bool) error
	UpdatePhoneVerified(ctx context.Context, id uuid.UUID, verified bool) error
	UpdateMFARecoveryCodes(ctx context.Context, id uuid.UUID, codes []string) error
	GetMFARecoveryCodes(ctx context.Context, id uuid.UUID) ([]string, error)
}

// SessionRepositoryInterface defines the interface for session repository operations
type SessionRepositoryInterface interface {
	CreateSession(ctx context.Context, session *model.Session) error
	GetSession(ctx context.Context, refreshToken string) (*model.Session, error)
	RevokeSession(ctx context.Context, refreshToken string) error
	RevokeUserSessions(ctx context.Context, userID uuid.UUID) error
	GetUserSessions(ctx context.Context, userID uuid.UUID) ([]*model.Session, error)
}

// OAuth2ClientRepositoryInterface defines the interface for OAuth2 client repository operations
type OAuth2ClientRepositoryInterface interface {
	CreateClient(ctx context.Context, client *model.OAuth2Client) error
	GetClient(ctx context.Context, clientID uuid.UUID) (*model.OAuth2Client, error)
	GetClientBySecret(ctx context.Context, secret string) (*model.OAuth2Client, error)
	GetClientBySecretHash(ctx context.Context, secretHash string) (*model.OAuth2Client, error)
	UpdateClient(ctx context.Context, client *model.OAuth2Client) error
	DeleteClient(ctx context.Context, clientID uuid.UUID) error
	ListClients(ctx context.Context, limit, offset int) ([]*model.OAuth2Client, int64, error)
}

// OAuth2AuthorizationCodeRepositoryInterface defines the interface for OAuth2 authorization code repository operations
type OAuth2AuthorizationCodeRepositoryInterface interface {
	CreateCode(ctx context.Context, code *model.OAuth2AuthorizationCode) error
	GetCode(ctx context.Context, code string) (*model.OAuth2AuthorizationCode, error)
	GetCodeByHash(ctx context.Context, codeHash string) (*model.OAuth2AuthorizationCode, error)
	DeleteCode(ctx context.Context, code string) error
	DeleteCodeByHash(ctx context.Context, codeHash string) error
}

// OAuth2AccessTokenRepositoryInterface defines the interface for OAuth2 access token repository operations
type OAuth2AccessTokenRepositoryInterface interface {
	CreateToken(ctx context.Context, token *model.OAuth2AccessToken) error
	GetToken(ctx context.Context, tokenHash string) (*model.OAuth2AccessToken, error)
	DeleteToken(ctx context.Context, tokenHash string) error
	DeleteUserTokens(ctx context.Context, userID uuid.UUID) error
	DeleteClientTokens(ctx context.Context, clientID uuid.UUID) error
}

// OAuth2RefreshTokenRepositoryInterface defines the interface for OAuth2 refresh token repository operations
type OAuth2RefreshTokenRepositoryInterface interface {
	CreateToken(ctx context.Context, token *model.OAuth2RefreshToken) error
	GetToken(ctx context.Context, tokenHash string) (*model.OAuth2RefreshToken, error)
	RevokeToken(ctx context.Context, tokenHash string) error
	RevokeFamily(ctx context.Context, familyID string) error
	RevokeUserTokens(ctx context.Context, userID uuid.UUID) error
	GetFamilyTokens(ctx context.Context, familyID string) ([]*model.OAuth2RefreshToken, error)
}

// EmailVerificationRepositoryInterface defines the interface for email verification repository operations
type EmailVerificationRepositoryInterface interface {
	CreateToken(ctx context.Context, token *model.EmailVerificationToken) error
	GetToken(ctx context.Context, tokenHash string) (*model.EmailVerificationToken, error)
	DeleteToken(ctx context.Context, tokenHash string) error
}

// PhoneVerificationRepositoryInterface defines the interface for phone verification repository operations
type PhoneVerificationRepositoryInterface interface {
	CreateToken(ctx context.Context, token *model.PhoneVerificationToken) error
	GetToken(ctx context.Context, tokenHash string) (*model.PhoneVerificationToken, error)
	DeleteToken(ctx context.Context, tokenHash string) error
}

// PasswordResetRepositoryInterface defines the interface for password reset repository operations
type PasswordResetRepositoryInterface interface {
	CreateToken(ctx context.Context, token *model.PasswordResetToken) error
	GetToken(ctx context.Context, tokenHash string) (*model.PasswordResetToken, error)
	DeleteToken(ctx context.Context, tokenHash string) error
	MarkUsed(ctx context.Context, tokenHash string) error
}

// DeviceRepositoryInterface defines the interface for device repository operations
type DeviceRepositoryInterface interface {
	CreateDevice(ctx context.Context, device *model.Device) error
	GetDevice(ctx context.Context, userID uuid.UUID, deviceID string) (*model.Device, error)
	GetDeviceByID(ctx context.Context, id uuid.UUID) (*model.Device, error)
	GetUserDevices(ctx context.Context, userID uuid.UUID) ([]*model.Device, error)
	ListDevices(ctx context.Context, filter model.DeviceFilter) ([]*model.Device, int64, error)
	UpdateDevice(ctx context.Context, device *model.Device) error
	DeleteDevice(ctx context.Context, userID uuid.UUID, deviceID string) error
	TrustDevice(ctx context.Context, userID uuid.UUID, deviceID string) error
	UntrustDevice(ctx context.Context, userID uuid.UUID, deviceID string) error
	GetTrustedDevices(ctx context.Context, userID uuid.UUID) ([]*model.Device, error)
}

// ConsentRepositoryInterface defines the interface for consent repository operations
type ConsentRepositoryInterface interface {
	CreateConsent(ctx context.Context, consent *model.Consent) error
	GetConsent(ctx context.Context, userID uuid.UUID, consentType string) (*model.Consent, error)
	UpdateConsent(ctx context.Context, consent *model.Consent) error
	RevokeConsent(ctx context.Context, userID uuid.UUID, consentType string) error
	GetUserConsents(ctx context.Context, userID uuid.UUID) ([]*model.Consent, error)
}

// ConsentRecordRepositoryInterface defines the interface for consent record repository operations
type ConsentRecordRepositoryInterface interface {
	CreateConsentRecord(ctx context.Context, record *model.ConsentRecord) error
	ListConsentRecords(ctx context.Context, filter model.ConsentFilter) ([]*model.ConsentRecord, int64, error)
}

// MFABackupCodeRepositoryInterface defines the interface for MFA backup code repository operations
type MFABackupCodeRepositoryInterface interface {
	CreateBackupCodes(ctx context.Context, codes []*model.MFABackupCode) error
	GetBackupCode(ctx context.Context, userID uuid.UUID, codeHash string) (*model.MFABackupCode, error)
	ConsumeBackupCode(ctx context.Context, id uuid.UUID) error
	ListBackupCodes(ctx context.Context, userID uuid.UUID) ([]*model.MFABackupCode, error)
	DeleteBackupCodes(ctx context.Context, userID uuid.UUID) error
}

// AccountLockoutRepositoryInterface defines the interface for account lockout repository operations
type AccountLockoutRepositoryInterface interface {
	GetLockout(ctx context.Context, userID uuid.UUID) (*model.AccountLockout, error)
	UpsertLockout(ctx context.Context, lockout *model.AccountLockout) error
	ClearLockout(ctx context.Context, userID uuid.UUID) error
	ListLockouts(ctx context.Context, filter model.LockoutFilter) ([]*model.AccountLockout, int64, error)
}

// LoginAuditRepositoryInterface defines the interface for login audit repository operations
type LoginAuditRepositoryInterface interface {
	CreateLoginAudit(ctx context.Context, audit *model.LoginAudit) error
	ListLoginAudits(ctx context.Context, filter model.LoginAuditFilter) ([]*model.LoginAudit, int64, error)
}

// ApiKeyRepositoryInterface defines the interface for API key repository operations
type ApiKeyRepositoryInterface interface {
	CreateAPIKey(ctx context.Context, key *model.ApiKey) error
	GetAPIKeyByID(ctx context.Context, id uuid.UUID) (*model.ApiKey, error)
	GetAPIKeyByHash(ctx context.Context, hash string) (*model.ApiKey, error)
	GetAPIKeyByPrefix(ctx context.Context, prefix string) (*model.ApiKey, error)
	ListAPIKeys(ctx context.Context, filter model.ApiKeyFilter) ([]*model.ApiKey, int64, error)
	RevokeAPIKey(ctx context.Context, id uuid.UUID) error
	TouchAPIKey(ctx context.Context, id uuid.UUID) error
}

// TenantRepositoryInterface defines the interface for tenant repository operations
type TenantRepositoryInterface interface {
	CreateTenant(ctx context.Context, tenant *model.Tenant) error
	GetTenantByID(ctx context.Context, id uuid.UUID) (*model.Tenant, error)
	GetTenantBySlug(ctx context.Context, slug string) (*model.Tenant, error)
	GetTenantByDomain(ctx context.Context, domain string) (*model.Tenant, error)
	ListTenants(ctx context.Context) ([]*model.Tenant, error)
	UpdateTenant(ctx context.Context, tenant *model.Tenant) error
	DeleteTenant(ctx context.Context, id uuid.UUID) error
}

// AddressRepositoryInterface defines the interface for address repository operations
type AddressRepositoryInterface interface {
	CreateAddress(ctx context.Context, address *model.Address) error
	GetAddressByID(ctx context.Context, id uuid.UUID) (*model.Address, error)
	ListAddresses(ctx context.Context, filter model.AddressFilter) ([]*model.Address, int64, error)
	UpdateAddress(ctx context.Context, address *model.Address) error
	DeleteAddress(ctx context.Context, id uuid.UUID) error
	ClearDefaultAddress(ctx context.Context, userID uuid.UUID) error
}

// MembershipPlanRepositoryInterface defines the interface for membership plan repository operations
type MembershipPlanRepositoryInterface interface {
	CreateMembershipPlan(ctx context.Context, plan *model.MembershipPlan) error
	GetMembershipPlanByID(ctx context.Context, id uuid.UUID) (*model.MembershipPlan, error)
	GetMembershipPlanByCode(ctx context.Context, code string) (*model.MembershipPlan, error)
	ListMembershipPlans(ctx context.Context, filter model.MembershipFilter) ([]*model.MembershipPlan, int64, error)
	UpdateMembershipPlan(ctx context.Context, plan *model.MembershipPlan) error
	DeleteMembershipPlan(ctx context.Context, id uuid.UUID) error
}

// CustomerMembershipRepositoryInterface defines the interface for customer membership repository operations
type CustomerMembershipRepositoryInterface interface {
	CreateMembership(ctx context.Context, membership *model.CustomerMembership) error
	GetMembershipByID(ctx context.Context, id uuid.UUID) (*model.CustomerMembership, error)
	GetActiveMembership(ctx context.Context, customerID uuid.UUID) (*model.CustomerMembership, error)
	ListMemberships(ctx context.Context, customerID uuid.UUID) ([]*model.CustomerMembership, error)
	UpdateMembership(ctx context.Context, membership *model.CustomerMembership) error
	DeleteMembership(ctx context.Context, id uuid.UUID) error
}

// FavoriteRepositoryInterface defines the interface for favorite repository operations
type FavoriteRepositoryInterface interface {
	AddFavorite(ctx context.Context, favorite *model.FavoriteRestaurant) error
	RemoveFavorite(ctx context.Context, userID, restaurantID uuid.UUID) error
	ListFavorites(ctx context.Context, filter model.FavoriteFilter) ([]*model.FavoriteRestaurant, int64, error)
	IsFavorite(ctx context.Context, userID, restaurantID uuid.UUID) (bool, error)
}

// AffiliateCodeRepositoryInterface defines the interface for affiliate code repository operations
type AffiliateCodeRepositoryInterface interface {
	CreateAffiliateCode(ctx context.Context, code *model.AffiliateCode) error
	GetAffiliateCode(ctx context.Context, code string) (*model.AffiliateCode, error)
	GetAffiliateCodeByUser(ctx context.Context, userID uuid.UUID) (*model.AffiliateCode, error)
	ListAffiliateCodes(ctx context.Context, filter model.AffiliateFilter) ([]*model.AffiliateCode, int64, error)
	UpdateAffiliateCode(ctx context.Context, code *model.AffiliateCode) error
	DeleteAffiliateCode(ctx context.Context, id uuid.UUID) error
}

// AffiliateReferralRepositoryInterface defines the interface for affiliate referral repository operations
type AffiliateReferralRepositoryInterface interface {
	CreateAffiliateReferral(ctx context.Context, referral *model.AffiliateReferral) error
	GetAffiliateReferral(ctx context.Context, id uuid.UUID) (*model.AffiliateReferral, error)
	GetReferralByReferredUser(ctx context.Context, userID uuid.UUID) (*model.AffiliateReferral, error)
	ListReferralsByReferrer(ctx context.Context, referrerID uuid.UUID) ([]*model.AffiliateReferral, error)
	UpdateAffiliateReferral(ctx context.Context, referral *model.AffiliateReferral) error
	CountReferralsByReferrer(ctx context.Context, referrerID uuid.UUID) (int64, error)
}

// NotificationPreferenceRepositoryInterface defines the interface for notification preference repository operations
type NotificationPreferenceRepositoryInterface interface {
	UpsertNotificationPreference(ctx context.Context, pref *model.NotificationPreference) error
	ListNotificationPreferences(ctx context.Context, userID uuid.UUID) ([]*model.NotificationPreference, error)
}

// WalletCreditRepositoryInterface defines the interface for wallet credit repository operations
type WalletCreditRepositoryInterface interface {
	CreateWalletCredit(ctx context.Context, credit *model.WalletCredit) error
	GetWalletCreditByID(ctx context.Context, id uuid.UUID) (*model.WalletCredit, error)
	ListWalletCredits(ctx context.Context, filter model.WalletCreditFilter) ([]*model.WalletCredit, int64, error)
	GetTotalCredits(ctx context.Context, userID uuid.UUID, creditType model.WalletCreditType) (decimal.Decimal, error)
}
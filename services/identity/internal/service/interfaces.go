package service

import (
	"context"
	"crypto/rsa"

	"github.com/bhukkad/identity/internal/model"
	"github.com/bhukkad/platform/outbox"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// IdentityServiceInterface defines the interface for IdentityService
type IdentityServiceInterface interface {
	Register(ctx context.Context, req *RegisterRequest) (*RegisterResponse, error)
	Login(ctx context.Context, email, password string) (*RegisterResponse, error)
	GenerateAccessToken(ctx context.Context, userID, email string, roles []string) (string, error)
	GenerateAccessTokenWithBinding(ctx context.Context, userID, email string, roles []string, bindingHash string) (string, error)
	GenerateRefreshToken() (string, error)
	ForgotPassword(ctx context.Context, email string) error
	ResetPassword(ctx context.Context, token, newPassword string) error
	VerifyEmail(ctx context.Context, token string) error
	VerifyTOTP(ctx context.Context, userID, code string) error
	ChangePassword(ctx context.Context, userID, currentPassword, newPassword string) error
	EnrollTOTP(ctx context.Context, userID, email string) (*TotpEnrollmentResponse, error)
	ConfirmTOTP(ctx context.Context, userID, code string) error
	SetJWTService(jwtService *JWTService)
	SetTotpService(totpService *TotpService)
}

// UserServiceInterface defines the interface for UserService
type UserServiceInterface interface {
	ListUsers(ctx context.Context, offset, limit int) ([]*model.User, int, error)
	GetUserByID(ctx context.Context, id string) (*model.User, error)
	VerifyUser(ctx context.Context, id string) error
	ActivateUser(ctx context.Context, id string) error
	DeactivateUser(ctx context.Context, id string) error
	EraseUser(ctx context.Context, id string) error
	CreateAddress(ctx context.Context, userID uuid.UUID, req *model.CreateAddressRequest) (*model.Address, error)
	GetAddresses(ctx context.Context, userID uuid.UUID) ([]*model.Address, error)
	GetAddressByID(ctx context.Context, userID, addressID uuid.UUID) (*model.Address, error)
	UpdateAddress(ctx context.Context, userID, addressID uuid.UUID, req *model.UpdateAddressRequest) (*model.Address, error)
	DeleteAddress(ctx context.Context, userID, addressID uuid.UUID) error
	SetDefaultAddress(ctx context.Context, userID, addressID uuid.UUID) error
	AddFavorite(ctx context.Context, userID, restaurantID uuid.UUID) error
	RemoveFavorite(ctx context.Context, userID, restaurantID uuid.UUID) error
	GetFavorites(ctx context.Context, userID uuid.UUID) ([]*model.Favorite, error)
	IsFavorite(ctx context.Context, userID, restaurantID uuid.UUID) (bool, error)
	CreateDeviceToken(ctx context.Context, userID uuid.UUID, token, platform string) (*model.DeviceToken, error)
	GetDeviceTokens(ctx context.Context, userID uuid.UUID) ([]*model.DeviceToken, error)
	DeactivateDeviceToken(ctx context.Context, userID uuid.UUID, token string) error
	DeleteDeviceToken(ctx context.Context, userID uuid.UUID, token string) error
	GetNotificationPreferences(ctx context.Context, userID uuid.UUID) (*model.NotificationPreferences, error)
	UpdateNotificationPreferences(ctx context.Context, userID uuid.UUID, prefs *model.NotificationPreferences) error
	GetUserDataForExport(ctx context.Context, userID uuid.UUID) (map[string]interface{}, error)
	EraseUserData(ctx context.Context, userID uuid.UUID) error
	UpdateUserProfile(ctx context.Context, userID uuid.UUID, firstName, lastName, phone string) error
	GetUserBigIntID(ctx context.Context, userID uuid.UUID) (int64, error)
}

// RefreshTokenServiceInterface defines the interface for RefreshTokenService
type RefreshTokenServiceInterface interface {
	CreateRefreshToken(ctx context.Context, userID uuid.UUID) (string, error)
	ValidateRefreshToken(ctx context.Context, tokenString string) (*model.RefreshToken, error)
	RevokeRefreshToken(ctx context.Context, tokenString string) error
	RevokeAllForUser(ctx context.Context, userID uuid.UUID) error
	GetAccessEpoch(ctx context.Context, userID uuid.UUID) (int64, error)
	CleanupExpiredTokens(ctx context.Context) (int64, error)
	RotateRefreshToken(ctx context.Context, userID uuid.UUID, newToken string) error
}

// JWTServiceInterface defines the interface for JWTService
type JWTServiceInterface interface {
	RefreshJWTKeys(ctx context.Context) error
	GetJWTKeyStatus(ctx context.Context) (*model.JWTKeyStatus, error)
	GetPublicKey(ctx context.Context) (string, error)
	RotateKeys(ctx context.Context) error
	GetJWKS(ctx context.Context) (map[string]interface{}, error)
	GenerateToken(ctx context.Context, claims jwt.Claims) (string, error)
	ValidateToken(ctx context.Context, tokenString string) (*jwt.Token, error)
}

// TotpServiceInterface defines the interface for TotpService
type TotpServiceInterface interface {
	Enroll(ctx context.Context, userID uuid.UUID) (*TotpEnrollResponse, error)
	Confirm(ctx context.Context, userID uuid.UUID, code string) error
	Verify(ctx context.Context, userID uuid.UUID, code string) error
	Disable(ctx context.Context, userID uuid.UUID) error
	GetStatus(ctx context.Context, userID uuid.UUID) (*model.TotpStatus, error)
	AdminGenerateRecoveryCodes(ctx context.Context, userID uuid.UUID) ([]string, error)
	AdminResetTOTP(ctx context.Context, userID uuid.UUID) error
}

// PlatformServiceInterface defines the interface for PlatformService
type PlatformServiceInterface interface {
	GetPlatformCities(ctx context.Context) ([]string, error)
	CreateCity(ctx context.Context, name string) (string, error)
	DeleteCity(ctx context.Context, id string) error
	GetTenantByDomain(ctx context.Context, domain string) (*model.Tenant, error)
	VerifyTenantDomain(ctx context.Context, tenantID, domain string) (bool, error)
	GetTenantFeature(ctx context.Context, tenantID, flag string) (*model.TenantFeature, error)
	SetTenantFeature(ctx context.Context, tenantID, flag string, enabled bool) (*model.TenantFeature, error)
	CreateTenant(ctx context.Context, req *model.CreateTenantRequest) (*model.Tenant, error)
	GetTenantByID(ctx context.Context, id uuid.UUID) (*model.Tenant, error)
	UpdateTenant(ctx context.Context, id uuid.UUID, req *model.UpdateTenantRequest) (*model.Tenant, error)
	DeleteTenant(ctx context.Context, id uuid.UUID) error
	ListTenants(ctx context.Context) ([]*model.Tenant, error)
	GetMembershipPlans(ctx context.Context) ([]*model.MembershipPlan, error)
	SubscribeMembership(ctx context.Context, userID uuid.UUID, planID string) (*model.UserSubscription, error)
}

// AffiliateServiceInterface defines the interface for AffiliateService
type AffiliateServiceInterface interface {
	ListAffiliateCodes(ctx context.Context) ([]*model.AffiliateCode, error)
	CreateAffiliateCode(ctx context.Context, req *model.CreateAffiliateCodeRequest) (*model.AffiliateCode, error)
	UpdateAffiliateCode(ctx context.Context, id string, req *model.UpdateAffiliateCodeRequest) error
	DeleteAffiliateCode(ctx context.Context, id string) error
	GetAffiliateCodeStats(ctx context.Context, id string) (int, float64, error)
	TrackAffiliate(ctx context.Context, req *model.TrackAffiliateRequest) error
	GetAffiliateCodeByCode(ctx context.Context, code string) (*model.AffiliateCode, error)
}

// ComplianceServiceInterface defines the interface for ComplianceService
type ComplianceServiceInterface interface {
	ListConsents(ctx context.Context, userID string) ([]*model.UserConsent, error)
	UpdateConsent(ctx context.Context, userID, purpose string, req *model.UpdateConsentRequest) error
	DeleteConsent(ctx context.Context, userID, purpose string) error
	CheckConsentSatisfied(ctx context.Context, userID, purpose string) (bool, error)
	ExportCompliance(ctx context.Context, userID string) ([][]string, error)
}

// ReferralServiceInterface defines the interface for ReferralService
type ReferralServiceInterface interface {
	InitializeNewCustomer(ctx context.Context, userID uuid.UUID, referralCode string) error
	GetReferralStats(ctx context.Context, userID uuid.UUID) (*model.ReferralStats, error)
}

// NotificationPreferencesServiceInterface defines the interface for NotificationPreferencesService
type NotificationPreferencesServiceInterface interface {
	GetPreferences(ctx context.Context, userID string) (*model.NotificationPreferences, error)
	UpdatePreferences(ctx context.Context, userID string, req *UpdateNotificationPreferencesRequest) error
}

// IdentityEventPublisherInterface defines the interface for IdentityEventPublisher
type IdentityEventPublisherInterface interface {
	PublishCustomerRegistered(ctx context.Context, userID uuid.UUID, email, firstName, lastName, phone string) error
	PublishCustomerUpdated(ctx context.Context, userID uuid.UUID, changes map[string]interface{}) error
	PublishCustomerDeleted(ctx context.Context, userID uuid.UUID) error
	PublishCustomerVerified(ctx context.Context, userID uuid.UUID, email string) error
	PublishPasswordChanged(ctx context.Context, userID uuid.UUID) error
	PublishMFAEnabled(ctx context.Context, userID uuid.UUID, method string) error
	PublishMFADisabled(ctx context.Context, userID uuid.UUID) error
	PublishReferralTracked(ctx context.Context, affiliateCodeID, referredUserID uuid.UUID) error
	PublishConsentRecorded(ctx context.Context, userID uuid.UUID, purpose string, consented bool) error
	PublishConsentWithdrawn(ctx context.Context, userID uuid.UUID, purpose string) error
	Enqueue(ctx context.Context, aggregateID, aggregateType, eventType string, payload map[string]interface{}) error
	EnqueueEvent(ctx context.Context, event *outbox.Event) error
	EventTypes() []string
}

// RsaSigningKeysInterface defines the interface for RsaSigningKeys
type RsaSigningKeysInterface interface {
	Initialize(ctx context.Context) error
	GetPrivateKey() *rsa.PrivateKey
	GetPublicKey() *rsa.PublicKey
	GetKeyID() string
	GetKeyVersion() int
	GetPublicKeyPEM() (string, error)
	GetJWKS(ctx context.Context) (map[string]interface{}, error)
	RotateKeys(ctx context.Context) error
}

// DevAdminBootstrapInterface defines the interface for DevAdminBootstrap
type DevAdminBootstrapInterface interface {
	Initialize(ctx context.Context) error
}
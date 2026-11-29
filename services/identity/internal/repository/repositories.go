package repository

import (
	"context"
	"errors"
	"time"

	"com.bhukkad/identity/internal/entity"
)

var ErrNotFound = errors.New("not found")

// CustomerRepository provides customer data access.
type CustomerRepository interface {
	Create(ctx context.Context, c *entity.Customer) error
	FindByID(ctx context.Context, id int64) (*entity.Customer, error)
	FindByEmail(ctx context.Context, email string) (*entity.Customer, error)
	FindByEmailAndIsActiveTrue(ctx context.Context, email string) (*entity.Customer, error)
	FindByReferralCode(ctx context.Context, code string) (*entity.Customer, error)
	Update(ctx context.Context, c *entity.Customer) error
	ExistsByEmail(ctx context.Context, email string) (bool, error)
	ExistsByID(ctx context.Context, id int64) (bool, error)
}

// UserRepository provides user data access.
type UserRepository interface {
	Create(ctx context.Context, u *entity.User) error
	FindByID(ctx context.Context, id int64) (*entity.User, error)
	FindByEmail(ctx context.Context, email string) (*entity.User, error)
	Update(ctx context.Context, u *entity.User) error
	ExistsByEmail(ctx context.Context, email string) (bool, error)
	List(ctx context.Context, offset, limit int) ([]*entity.User, error)
}

// AdminRepository provides admin data access.
type AdminRepository interface {
	Create(ctx context.Context, a *entity.Admin) error
	FindByID(ctx context.Context, id int64) (*entity.Admin, error)
	FindByEmail(ctx context.Context, email string) (*entity.Admin, error)
	Update(ctx context.Context, a *entity.Admin) error
	ExistsByEmail(ctx context.Context, email string) (bool, error)
}

// RefreshTokenRepository provides refresh token data access.
type RefreshTokenRepository interface {
	Create(ctx context.Context, rt *entity.RefreshToken) error
	FindByTokenHash(ctx context.Context, hash string) (*entity.RefreshToken, error)
	FindByFamilyID(ctx context.Context, familyID string) ([]*entity.RefreshToken, error)
	FindByCustomerID(ctx context.Context, customerID int64) ([]*entity.RefreshToken, error)
	RevokeIfLive(ctx context.Context, hash string, now time.Time) (int64, error)
	RevokeAllByFamily(ctx context.Context, familyID string, now time.Time) (int64, error)
	RevokeAllByCustomer(ctx context.Context, customerID int64, now time.Time) (int64, error)
}

// PasswordResetTokenRepository provides password reset token data access.
type PasswordResetTokenRepository interface {
	Create(ctx context.Context, prt *entity.PasswordResetToken) error
	FindByTokenHash(ctx context.Context, hash string) (*entity.PasswordResetToken, error)
	MarkUsed(ctx context.Context, hash string) error
	FindValidByHash(ctx context.Context, hash string) (*entity.PasswordResetToken, error)
}

// DeviceTokenRepository provides device token data access.
type DeviceTokenRepository interface {
	Create(ctx context.Context, dt *entity.DeviceToken) error
	FindByID(ctx context.Context, id int64) (*entity.DeviceToken, error)
	FindByUserID(ctx context.Context, userID int64) ([]*entity.DeviceToken, error)
	FindByToken(ctx context.Context, token string) (*entity.DeviceToken, error)
	Update(ctx context.Context, dt *entity.DeviceToken) error
	Delete(ctx context.Context, id int64) error
}

// ApiKeyRepository provides API key data access.
type ApiKeyRepository interface {
	Create(ctx context.Context, ak *entity.ApiKey) error
	FindByID(ctx context.Context, id int64) (*entity.ApiKey, error)
	FindByPrefix(ctx context.Context, prefix string) (*entity.ApiKey, error)
	FindByUserID(ctx context.Context, userID int64) ([]*entity.ApiKey, error)
	Update(ctx context.Context, ak *entity.ApiKey) error
	Revoke(ctx context.Context, id int64) error
}

// AddressRepository provides address data access.
type AddressRepository interface {
	Create(ctx context.Context, a *entity.Address) error
	FindByID(ctx context.Context, id int64) (*entity.Address, error)
	FindByCustomerID(ctx context.Context, customerID int64) ([]*entity.Address, error)
	FindDefaultByCustomerID(ctx context.Context, customerID int64) (*entity.Address, error)
	Update(ctx context.Context, a *entity.Address) error
	Delete(ctx context.Context, id int64) error
}

// FavoriteRestaurantRepository provides favorite restaurant data access.
type FavoriteRestaurantRepository interface {
	Create(ctx context.Context, fr *entity.FavoriteRestaurant) error
	FindByCustomerID(ctx context.Context, customerID int64) ([]*entity.FavoriteRestaurant, error)
	Delete(ctx context.Context, customerID, restaurantID int64) error
	Exists(ctx context.Context, customerID, restaurantID int64) (bool, error)
}

// TenantRepository provides tenant data access.
type TenantRepository interface {
	Create(ctx context.Context, t *entity.Tenant) error
	FindByID(ctx context.Context, id int64) (*entity.Tenant, error)
	FindByDomain(ctx context.Context, domain string) (*entity.Tenant, error)
	List(ctx context.Context, offset, limit int) ([]*entity.Tenant, error)
	Update(ctx context.Context, t *entity.Tenant) error
}

// MembershipPlanRepository provides membership plan data access.
type MembershipPlanRepository interface {
	Create(ctx context.Context, mp *entity.MembershipPlan) error
	FindByID(ctx context.Context, id int64) (*entity.MembershipPlan, error)
	ListActive(ctx context.Context) ([]*entity.MembershipPlan, error)
	Update(ctx context.Context, mp *entity.MembershipPlan) error
}

// CustomerMembershipRepository provides customer membership data access.
type CustomerMembershipRepository interface {
	Create(ctx context.Context, cm *entity.CustomerMembership) error
	FindByCustomerID(ctx context.Context, customerID int64) (*entity.CustomerMembership, error)
	Update(ctx context.Context, cm *entity.CustomerMembership) error
}

// DeviceTokenRepository provides device token data access (duplicate - use DeviceTokenRepository above)
// This is kept for compatibility with existing code.
// type DeviceTokenRepository = DeviceTokenRepository

// ApiKeyRepository provides API key data access (duplicate - use ApiKeyRepository above)
// type ApiKeyRepository = ApiKeyRepository

// ConsentRecordRepository provides consent record data access.
type ConsentRecordRepository interface {
	Create(ctx context.Context, cr *entity.ConsentRecord) error
	FindByUserIDAndType(ctx context.Context, userID int64, consentType string) (*entity.ConsentRecord, error)
	FindByUserID(ctx context.Context, userID int64) ([]*entity.ConsentRecord, error)
	FindByID(ctx context.Context, id int64) (*entity.ConsentRecord, error)
	Update(ctx context.Context, cr *entity.ConsentRecord) error
	Delete(ctx context.Context, id int64) error
	DeleteByUserID(ctx context.Context, userID int64) error
}

// FavoriteRestaurantRepository provides favorite restaurant data access (duplicate - use FavoriteRestaurantRepository above)
// type FavoriteRestaurantRepository = FavoriteRestaurantRepository

// RestaurantOwnerRepository provides restaurant owner data access.
type RestaurantOwnerRepository interface {
	Create(ctx context.Context, ro *entity.RestaurantOwner) error
	FindByUserID(ctx context.Context, userID int64) ([]*entity.RestaurantOwner, error)
	FindByRestaurantID(ctx context.Context, restaurantID int64) ([]*entity.RestaurantOwner, error)
	ExistsByEmail(ctx context.Context, email string) (bool, error)
	Delete(ctx context.Context, userID, restaurantID int64) error
}

// DeliveryAgentRepository provides delivery agent data access.
type DeliveryAgentRepository interface {
	Create(ctx context.Context, da *entity.DeliveryAgent) error
	FindByID(ctx context.Context, id int64) (*entity.DeliveryAgent, error)
	FindByUserID(ctx context.Context, userID int64) (*entity.DeliveryAgent, error)
	FindOnline(ctx context.Context) ([]*entity.DeliveryAgent, error)
	Update(ctx context.Context, da *entity.DeliveryAgent) error
}

// CustomerNotificationPreferenceRepository provides notification preference data access.
type CustomerNotificationPreferenceRepository interface {
	Create(ctx context.Context, cnp *entity.CustomerNotificationPreference) error
	FindByCustomerID(ctx context.Context, customerID int64) (*entity.CustomerNotificationPreference, error)
	Update(ctx context.Context, cnp *entity.CustomerNotificationPreference) error
}

// AffiliateCodeRepository provides affiliate code data access.
type AffiliateCodeRepository interface {
	Create(ctx context.Context, ac *entity.AffiliateCode) error
	FindByID(ctx context.Context, id int64) (*entity.AffiliateCode, error)
	FindByCode(ctx context.Context, code string) (*entity.AffiliateCode, error)
	FindByChannel(ctx context.Context, channel string) ([]*entity.AffiliateCode, error)
	List(ctx context.Context, offset, limit int) ([]*entity.AffiliateCode, error)
	Update(ctx context.Context, ac *entity.AffiliateCode) error
	Delete(ctx context.Context, id int64) error
}

// AffiliateReferralRepository provides affiliate referral data access.
type AffiliateReferralRepository interface {
	Create(ctx context.Context, ar *entity.AffiliateReferral) error
	FindByReferredUserID(ctx context.Context, userID int64) (*entity.AffiliateReferral, error)
	FindByAffiliateCode(ctx context.Context, code string) ([]*entity.AffiliateReferral, error)
}

// ApiKeyRepository provides API key data access (duplicate - already defined above)

// ConsentRecordRepository provides consent record data access (duplicate - already defined above)

// FavoriteRestaurantRepository provides favorite restaurant data access (duplicate - already defined above)

// RestaurantOwnerRepository provides restaurant owner data access (duplicate - already defined above)

// DeliveryAgentRepository provides delivery agent data access (duplicate - already defined above)

// CustomerNotificationPreferenceRepository provides notification preference data access (duplicate - already defined above)

// AffiliateCodeRepository provides affiliate code data access (duplicate - already defined above)

// AffiliateReferralRepository provides affiliate referral data access (duplicate - already defined above)

// AuditEventRepository provides audit event data access.
type AuditEventRepository interface {
	Create(ctx context.Context, event *entity.AuditEvent) error
	FindByID(ctx context.Context, id int64) (*entity.AuditEvent, error)
	FindWithFilter(ctx context.Context, filter interface{}) ([]*entity.AuditEvent, error)
}

// FraudEventRepository provides fraud event data access.
type FraudEventRepository interface {
	Create(ctx context.Context, event *entity.FraudEvent) error
	FindByID(ctx context.Context, id int64) (*entity.FraudEvent, error)
	FindWithFilter(ctx context.Context, filter interface{}) ([]*entity.FraudEvent, error)
}

// RsaSigningKeysRepository provides data access for RSA signing keys.
type RsaSigningKeysRepository interface {
	Create(ctx context.Context, k *entity.RsaSigningKeys) error
	FindByID(ctx context.Context, id int64) (*entity.RsaSigningKeys, error)
	FindByKeyID(ctx context.Context, kid string) (*entity.RsaSigningKeys, error)
	FindCurrent(ctx context.Context) (*entity.RsaSigningKeys, error)
	List(ctx context.Context, limit, offset int) ([]*entity.RsaSigningKeys, error)
	Update(ctx context.Context, k *entity.RsaSigningKeys) error
	Deactivate(ctx context.Context, id int64) error
}
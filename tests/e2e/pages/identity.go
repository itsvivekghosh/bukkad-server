// Identity service Page Object (auth, profile, addresses, MFA, referrals).
package pages

import (
	"context"
	"fmt"

	"bhukkad/e2e/framework"
)

// IdentityPage is the POM for the Identity service (:8107).
type IdentityPage struct{ *BasePage }

func NewIdentityPage(c *framework.HTTPClient) *IdentityPage {
	return &IdentityPage{NewBasePage(c, "identity", "http://127.0.0.1:8107")}
}

// --- Auth ---------------------------------------------------------------

func (p *IdentityPage) Register(_ context.Context, body map[string]interface{}) *framework.Response {
	return p.Exec(p.POST("/api/v1/auth/register").Body(body))
}
func (p *IdentityPage) Login(_ context.Context, body map[string]interface{}) *framework.Response {
	return p.Exec(p.POST("/api/v1/auth/login").Body(body))
}
func (p *IdentityPage) Refresh(_ context.Context, refreshToken string) *framework.Response {
	return p.Exec(p.POST("/api/v1/auth/refresh").Body(map[string]string{"refresh_token": refreshToken}))
}
func (p *IdentityPage) Logout(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/auth/logout"), token))
}
func (p *IdentityPage) ForgotPassword(_ context.Context, email string) *framework.Response {
	return p.Exec(p.POST("/api/v1/auth/forgot-password").Body(map[string]string{"email": email}))
}
func (p *IdentityPage) ResetPassword(_ context.Context, token, pwd string) *framework.Response {
	return p.Exec(p.POST("/api/v1/auth/reset-password").Body(map[string]string{"token": token, "password": pwd}))
}
func (p *IdentityPage) VerifyEmail(_ context.Context, token string) *framework.Response {
	return p.Exec(p.GET("/api/v1/auth/verify-email").Query("token", token))
}
func (p *IdentityPage) ResendVerification(_ context.Context, email string) *framework.Response {
	return p.Exec(p.POST("/api/v1/auth/resend-verification").Body(map[string]string{"email": email}))
}
func (p *IdentityPage) ChangePassword(_ context.Context, token, oldPwd, newPwd string) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/auth/change-password"), token).Body(map[string]string{"old_password": oldPwd, "new_password": newPwd}))
}
func (p *IdentityPage) GetJWKS(_ context.Context) *framework.Response {
	return p.Exec(p.GET("/.well-known/jwks.json"))
}
func (p *IdentityPage) InternalVerify(_ context.Context, email, pwd string) *framework.Response {
	return p.Exec(p.POST("/api/v1/internal/verify").Body(map[string]string{"email": email, "password": pwd}))
}

// Phone / MFA / sessions
func (p *IdentityPage) RegisterPhone(_ context.Context, body map[string]interface{}) *framework.Response {
	return p.Exec(p.POST("/api/v1/auth/register/phone").Body(body))
}
func (p *IdentityPage) VerifyPhone(_ context.Context, phone, otp string) *framework.Response {
	return p.Exec(p.POST("/api/v1/auth/verify-phone").Body(map[string]string{"phone": phone, "otp": otp}))
}
func (p *IdentityPage) SendPhoneLoginOTP(_ context.Context, phone string) *framework.Response {
	return p.Exec(p.POST("/api/v1/auth/send-phone-login-otp").Body(map[string]string{"phone": phone}))
}
func (p *IdentityPage) VerifyPhoneLogin(_ context.Context, phone, otp string) *framework.Response {
	return p.Exec(p.POST("/api/v1/auth/verify-phone-login").Body(map[string]string{"phone": phone, "otp": otp}))
}
func (p *IdentityPage) EnableMFA(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/auth/mfa/enable"), token))
}
func (p *IdentityPage) VerifyMFA(_ context.Context, token, code string) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/auth/mfa/verify"), token).Body(map[string]string{"code": code}))
}
func (p *IdentityPage) DisableMFA(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/auth/mfa/disable"), token))
}
func (p *IdentityPage) ListSessions(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/auth/sessions"), token))
}
func (p *IdentityPage) RevokeSession(_ context.Context, token, id string) *framework.Response {
	return p.Exec(p.Auth(p.DELETE("/api/v1/auth/sessions/"+id), token))
}
func (p *IdentityPage) RevokeAllSessions(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.DELETE("/api/v1/auth/sessions"), token))
}

// --- Profile / account ---------------------------------------------------

func (p *IdentityPage) GetProfile(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/customers/profile"), token))
}
func (p *IdentityPage) UpdateProfile(_ context.Context, token string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.PUT("/api/v1/customers/profile"), token).Body(body))
}
func (p *IdentityPage) GetAccount(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/customers/me/account"), token))
}
func (p *IdentityPage) UpdateAccount(_ context.Context, token string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.PUT("/api/v1/customers/me/account"), token).Body(body))
}
func (p *IdentityPage) CompleteProfile(_ context.Context, token string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/auth/complete-profile"), token).Body(body))
}
func (p *IdentityPage) EncryptionKey(_ context.Context) *framework.Response {
	return p.Exec(p.GET("/api/v1/auth/encryption-key"))
}

// Consents
func (p *IdentityPage) GetConsents(_ context.Context, token, userID string) *framework.Response {
	return p.Exec(p.Auth(p.GET(fmt.Sprintf("/api/v1/customers/%s/consents", userID)), token))
}
func (p *IdentityPage) GrantConsent(_ context.Context, token, userID, purpose string) *framework.Response {
	return p.Exec(p.Auth(p.POST(fmt.Sprintf("/api/v1/customers/%s/consents/%s", userID, purpose)), token))
}
func (p *IdentityPage) RevokeConsent(_ context.Context, token, userID, purpose string) *framework.Response {
	return p.Exec(p.Auth(p.DELETE(fmt.Sprintf("/api/v1/customers/%s/consents/%s", userID, purpose)), token))
}

// --- Addresses -----------------------------------------------------------

func (p *IdentityPage) CreateAddress(_ context.Context, token string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/customers/me/addresses"), token).Body(body))
}
func (p *IdentityPage) ListAddresses(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/customers/me/addresses"), token))
}
func (p *IdentityPage) GetAddress(_ context.Context, token, id string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/customers/addresses/"+id), token))
}
func (p *IdentityPage) UpdateAddress(_ context.Context, token, id string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.PUT("/api/v1/customers/addresses/"+id), token).Body(body))
}
func (p *IdentityPage) DeleteAddress(_ context.Context, token, id string) *framework.Response {
	return p.Exec(p.Auth(p.DELETE("/api/v1/customers/addresses/"+id), token))
}

// --- Favorites / home / referral / membership / platform -----------------

func (p *IdentityPage) ListFavorites(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/customers/favorites"), token))
}
func (p *IdentityPage) AddFavorite(_ context.Context, token, restaurantID string) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/customers/favorites/"+restaurantID), token))
}
func (p *IdentityPage) RemoveFavorite(_ context.Context, token, restaurantID string) *framework.Response {
	return p.Exec(p.Auth(p.DELETE("/api/v1/customers/favorites/"+restaurantID), token))
}
func (p *IdentityPage) HomeFeed(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/home/feed"), token))
}
func (p *IdentityPage) HomeBanners(_ context.Context) *framework.Response {
	return p.Exec(p.GET("/api/v1/home/banners"))
}
func (p *IdentityPage) HomeCampaigns(_ context.Context) *framework.Response {
	return p.Exec(p.GET("/api/v1/home/campaigns"))
}
func (p *IdentityPage) HomeTrending(_ context.Context) *framework.Response {
	return p.Exec(p.GET("/api/v1/home/trending"))
}
func (p *IdentityPage) ApplyReferral(_ context.Context, token, code string) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/referral/apply"), token).Body(map[string]string{"code": code}))
}
func (p *IdentityPage) GenerateReferral(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/referrals/generate"), token))
}
func (p *IdentityPage) ListAffiliates(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/affiliate"), token))
}
func (p *IdentityPage) MembershipPlans(_ context.Context) *framework.Response {
	return p.Exec(p.GET("/api/v1/membership/plans"))
}
func (p *IdentityPage) SubscribeMembership(_ context.Context, token, planID string) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/membership/subscribe"), token).Body(map[string]string{"plan_id": planID}))
}
func (p *IdentityPage) MembershipStatus(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/membership/status"), token))
}
func (p *IdentityPage) ListCities(_ context.Context) *framework.Response {
	return p.Exec(p.GET("/api/v1/platform/cities"))
}
func (p *IdentityPage) CreateCity(_ context.Context, token string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/platform/cities"), token).Body(body))
}
func (p *IdentityPage) ComplianceList(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/compliance"), token))
}
func (p *IdentityPage) ComplianceUser(_ context.Context, token, userID string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/compliance/users/"+userID), token))
}
func (p *IdentityPage) JWTKeys(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/admin/jwt/keys"), token))
}

// TokenOf extracts access_token from an auth response ("" on failure).
func (p *IdentityPage) TokenOf(resp *framework.Response) string {
	return FieldFrom(resp, "access_token", "token", "data.access_token")
}
func (p *IdentityPage) RefreshOf(resp *framework.Response) string {
	return FieldFrom(resp, "refresh_token", "data.refresh_token")
}

package response

// AddressResponse represents an address response.
type AddressResponse struct {
	ID          int64   `json:"id"`
	Label       string  `json:"label"`
	Line1       string  `json:"line1"`
	Line2       string  `json:"line2,omitempty"`
	City        string  `json:"city"`
	State       string  `json:"state,omitempty"`
	ZipCode     string  `json:"zip_code,omitempty"`
	Country     string  `json:"country,omitempty"`
	IsDefault   bool    `json:"is_default"`
	Latitude    float64 `json:"latitude,omitempty"`
	Longitude   float64 `json:"longitude,omitempty"`
}

// AffiliateCodeResponse represents an affiliate code response.
type AffiliateCodeResponse struct {
	ID           int64   `json:"id"`
	Code         string  `json:"code"`
	Name         string  `json:"name"`
	Channel      string  `json:"channel"`
	RewardAmount float64 `json:"reward_amount"`
	MaxUses      int     `json:"max_uses"`
	IsActive     bool    `json:"is_active"`
}

// AffiliateStatsResponse represents affiliate statistics.
type AffiliateStatsResponse struct {
	TotalReferrals   int     `json:"total_referrals"`
	TotalRewards     float64 `json:"total_rewards"`
	LoyaltyPoints    int     `json:"loyalty_points"`
	ReferralCode     string  `json:"referral_code"`
}

// AuthResponse represents an authentication response.
type AuthResponse struct {
	Token        string `json:"token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	UserID       int64  `json:"user_id"`
	Email        string `json:"email"`
	PhoneNumber  string `json:"phone_number,omitempty"`
	FullName     string `json:"full_name"`
	Role         string `json:"role"`

	MFARequired  bool   `json:"mfa_required"`
	MFAToken     string `json:"mfa_token,omitempty"`
	IsNewUser    bool   `json:"is_new_user"`
}

// CustomerProfileResponse represents a customer profile response.
type CustomerProfileResponse struct {
	ID              int64  `json:"id"`
	Email           string `json:"email"`
	FullName        string `json:"full_name"`
	PhoneNumber     string `json:"phone_number,omitempty"`
	ProfileImageURL string `json:"profile_image_url,omitempty"`
	Active          bool   `json:"active"`
	EmailVerified   bool   `json:"email_verified"`
	Role            string `json:"role"`
}

// CustomerResponse represents a customer response.
type CustomerResponse struct {
	ID             int64             `json:"id"`
	Email          string            `json:"email"`
	FullName       string            `json:"full_name"`
	PhoneNumber    string            `json:"phone_number,omitempty"`
	ProfileImageURL string           `json:"profile_image_url,omitempty"`
	Active         bool              `json:"active"`
	EmailVerified  bool              `json:"email_verified"`
	LoyaltyPoints  int               `json:"loyalty_points"`
	WalletBalance  float64           `json:"wallet_balance"`
	Role           string            `json:"role"`
	Addresses      []AddressResponse `json:"addresses,omitempty"`
}

// DeviceTokenResponse represents a device token response.
type DeviceTokenResponse struct {
	ID        int64  `json:"id"`
	Token     string `json:"token"`
	Platform  string `json:"platform"`
	IsActive  bool   `json:"is_active"`
}

// FavoriteRestaurantResponse represents a favorite restaurant response.
type FavoriteRestaurantResponse struct {
	ID            int64 `json:"id"`
	RestaurantID  int64 `json:"restaurant_id"`
	RestaurantName string `json:"restaurant_name,omitempty"`
}

// MembershipPlanResponse represents a membership plan response.
type MembershipPlanResponse struct {
	ID                    int64   `json:"id"`
	Name                  string  `json:"name"`
	Description           string  `json:"description,omitempty"`
	PricePerMonth         float64 `json:"price_per_month"`
	FreeDelivery          bool    `json:"free_delivery"`
	DiscountPercent       float64 `json:"discount_percent"`
	TierLevel             int     `json:"tier_level"`
	MaxDiscountPercent    float64 `json:"max_discount_percent"`
	ReferralBonusPercent  float64 `json:"referral_bonus_percent"`
	ReferralMaxPerMonth   int     `json:"referral_max_per_month"`
	IsActive              bool    `json:"is_active"`
}

// MembershipStatusResponse represents a membership status response.
type MembershipStatusResponse struct {
	PlanID          int64   `json:"plan_id"`
	PlanName        string  `json:"plan_name"`
	FreeDelivery    bool    `json:"free_delivery"`
	DiscountPercent float64 `json:"discount_percent"`
	MaxDiscountPercent float64 `json:"max_discount_percent"`
	ReferralBonusPercent float64 `json:"referral_bonus_percent"`
	ReferralMaxPerMonth int   `json:"referral_max_per_month"`
	ExpiresAt       string  `json:"expires_at,omitempty"`
	IsActive        bool    `json:"is_active"`
}

// PhoneRegisterResponse represents a phone registration response.
type PhoneRegisterResponse struct {
	ID          int64  `json:"id"`
	PhoneNumber string `json:"phone_number"`
	FullName    string `json:"full_name"`
	Role        string `json:"role"`
}

// PhoneSendOtpResponse represents a phone OTP send response.
type PhoneSendOtpResponse struct {
	PhoneNumber string `json:"phone_number"`
	Message     string `json:"message"`
}

// ReferralInfoResponse represents referral information.
type ReferralInfoResponse struct {
	ReferralCode     string  `json:"referral_code"`
	TotalReferrals   int     `json:"total_referrals"`
	TotalRewards     float64 `json:"total_rewards"`
	LoyaltyPoints    int     `json:"loyalty_points"`
}

// TenantResponse represents a tenant response.
type TenantResponse struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	Domain     string `json:"domain"`
	BrandName  string `json:"brand_name"`
	LogoURL    string `json:"logo_url,omitempty"`
	ThemeColor string `json:"theme_color,omitempty"`
	Currency   string `json:"currency"`
	IsActive   bool   `json:"is_active"`
}

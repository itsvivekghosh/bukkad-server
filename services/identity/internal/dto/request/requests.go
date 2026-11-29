package request

// AddressRequest represents an address creation/update request.
type AddressRequest struct {
	Label       string  `json:"label" validate:"required,max=50"`
	Line1       string  `json:"line1" validate:"required,max=200"`
	Line2       string  `json:"line2,omitempty"`
	City        string  `json:"city" validate:"required,max=100"`
	State       string  `json:"state,omitempty"`
	ZipCode     string  `json:"zip_code,omitempty"`
	Country     string  `json:"country,omitempty"`
	IsDefault   bool    `json:"is_default"`
	Latitude    float64 `json:"latitude,omitempty"`
	Longitude   float64 `json:"longitude,omitempty"`
}

// AffiliateCodeRequest represents an affiliate code creation request.
type AffiliateCodeRequest struct {
	Name         string  `json:"name" validate:"required,max=100"`
	Channel      string  `json:"channel" validate:"required,max=50"`
	RewardAmount float64 `json:"reward_amount" validate:"min=0"`
	MaxUses      int     `json:"max_uses,omitempty"`
	ExpiresAt    string  `json:"expires_at,omitempty"`
}

// ChangePasswordRequest represents a password change request.
type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" validate:"required"`
	NewPassword string `json:"new_password" validate:"required,min=6"`
}

// CompleteProfileRequest represents a profile completion request.
type CompleteProfileRequest struct {
	FullName      string `json:"full_name" validate:"required,max=120"`
	PhoneNumber   string `json:"phone_number,omitempty"`
	DateOfBirth   string `json:"date_of_birth,omitempty"`
	Gender        string `json:"gender,omitempty"`
	AddressLine1  string `json:"address_line1,omitempty"`
	AddressLine2  string `json:"address_line2,omitempty"`
	City          string `json:"city,omitempty"`
	State         string `json:"state,omitempty"`
	ZipCode       string `json:"zip_code,omitempty"`
	Country       string `json:"country,omitempty"`
}

// DeviceTokenRequest represents a device token registration request.
type DeviceTokenRequest struct {
	Token    string `json:"token" validate:"required"`
	Platform string `json:"platform" validate:"required,oneof=ios android"`
}

// ForgotPasswordRequest represents a forgot password request.
type ForgotPasswordRequest struct {
	Email string `json:"email" validate:"required,email"`
}

// LoginRequest represents a login request.
type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password,omitempty"`

	EncryptedPassword string `json:"encrypted_password,omitempty"`
}

// OtpResendRequest represents an OTP resend request.
type OtpResendRequest struct {
	Email string `json:"email" validate:"required,email"`
}

// OtpVerifyRequest represents an OTP verify request.
type OtpVerifyRequest struct {
	Email string `json:"email" validate:"required,email"`
	Code  string `json:"code" validate:"required,len=6"`
}

// PhoneRegisterRequest represents a phone registration request.
type PhoneRegisterRequest struct {
	PhoneNumber string `json:"phone_number" validate:"required"`
	FullName    string `json:"full_name" validate:"required,max=120"`
	Password    string `json:"password" validate:"required,min=6"`
}

// PhoneSendOtpRequest represents a phone OTP send request.
type PhoneSendOtpRequest struct {
	PhoneNumber string `json:"phone_number" validate:"required"`
}

// ReferralCodeValidationRequest represents a referral code validation request.
type ReferralCodeValidationRequest struct {
	Code string `json:"code" validate:"required"`
}

// RefreshTokenRequest represents a refresh token request.
type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
	AccessToken  string `json:"access_token,omitempty"`
}

// RegisterRequest represents a registration request.
type RegisterRequest struct {
	FullName      string `json:"full_name" validate:"required,max=120"`
	Email         string `json:"email" validate:"required,email"`
	Password      string `json:"password" validate:"required,min=6"`

	EncryptedPassword string `json:"encrypted_password,omitempty"`

	PhoneNumber    string `json:"phone_number,omitempty"`
	Role           string `json:"role,omitempty"`
	ReferralCode   string `json:"referral_code,omitempty"`
	AffiliateCode  string `json:"affiliate_code,omitempty"`
}

// ResetPasswordRequest represents a password reset request.
type ResetPasswordRequest struct {
	Token       string `json:"token" validate:"required"`
	NewPassword string `json:"new_password" validate:"required,min=6"`
}

// SubscribeMembershipRequest represents a membership subscription request.
type SubscribeMembershipRequest struct {
	PlanID          int64  `json:"plan_id" validate:"required"`
	DurationMonths  int    `json:"duration_months,omitempty"`
}

// TenantRequest represents a tenant creation/update request.
type TenantRequest struct {
	Name       string `json:"name" validate:"required,max=100"`
	Domain     string `json:"domain" validate:"required,max=100"`
	BrandName  string `json:"brand_name,omitempty"`
	LogoURL    string `json:"logo_url,omitempty"`
	ThemeColor string `json:"theme_color,omitempty"`
	Currency   string `json:"currency,omitempty"`
}

// UpdateProfileRequest represents a profile update request.
type UpdateProfileRequest struct {
	FullName       string `json:"full_name,omitempty"`
	PhoneNumber    string `json:"phone_number,omitempty"`
	ProfileImageURL string `json:"profile_image_url,omitempty"`
}

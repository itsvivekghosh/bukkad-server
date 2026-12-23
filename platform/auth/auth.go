package auth

import (
	"context"
	"errors"
	"time"

	"github.com/bhukkad/platform/auth/jwt"
	"github.com/google/uuid"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUserNotFound       = errors.New("user not found")
	ErrUserAlreadyExists  = errors.New("user already exists")
	ErrInvalidToken       = errors.New("invalid token")
	ErrTokenExpired       = errors.New("token expired")
	ErrMFARequired        = errors.New("MFA required")
	ErrInvalidMFACode     = errors.New("invalid MFA code")
)

type AuthService interface {
	Register(ctx context.Context, req *RegisterRequest) (*AuthResponse, error)
	Login(ctx context.Context, req *LoginRequest) (*AuthResponse, error)
	RefreshToken(ctx context.Context, refreshToken string) (*TokenPair, error)
	Logout(ctx context.Context, accessToken string) error
	RevokeAllSessions(ctx context.Context, userID string) error
	VerifyEmail(ctx context.Context, token string) error
	ResendVerification(ctx context.Context, email string) error
	RequestPasswordReset(ctx context.Context, email string) error
	ResetPassword(ctx context.Context, token, newPassword string) error
	EnableMFA(ctx context.Context, userID uuid.UUID) (*MFASetup, error)
	VerifyMFA(ctx context.Context, userID uuid.UUID, code string) error
	DisableMFA(ctx context.Context, userID uuid.UUID, password string) error
}

type RegisterRequest struct {
	Email      string
	Password   string
	FirstName  string
	LastName  string
	Phone      string
	TenantName string
	TenantSlug string
}

type LoginRequest struct {
	Email     string
	Password  string
	MFACode   string
	RememberMe bool
}

type AuthResponse struct {
	User         *UserDTO
	Tenant       *TenantDTO
	AccessToken  string
	RefreshToken string
	ExpiresIn    int64
}

type TokenPair struct {
	AccessToken  string
	RefreshToken string
	ExpiresIn    int64
}

type RefreshTokenRequest struct {
	RefreshToken string
}

type LogoutRequest struct {
	AccessToken string
}

type RevokeAllSessionsRequest struct {
	UserID string
}

type VerifyEmailRequest struct {
	Token string
}

type ResendVerificationRequest struct {
	Email string
}

type RequestPasswordResetRequest struct {
	Email string
}

type ResetPasswordRequest struct {
	Token       string
	NewPassword string
}

type EnableMFARequest struct {
	UserID uuid.UUID
}

type MFASetup struct {
	Secret       string
	QRCode       string
	BackupCodes  []string
}

type VerifyMFARequest struct {
	UserID uuid.UUID
	Code   string
}

type DisableMFARequest struct {
	UserID   uuid.UUID
	Password string
}

type ListSessionsRequest struct {
	UserID string
	Limit  int
	Offset int
}

type ListSessionsResponse struct {
	Sessions []*Session `json:"sessions"`
	Total    int        `json:"total"`
}

type Session struct {
	ID           string
	UserID       string
	TenantID     string
	AccessToken  string
	RefreshToken string
	ExpiresAt    time.Time
	UserAgent    string
	IPAddress    string
	CreatedAt    time.Time
	RevokedAt    *time.Time
}

type UserDTO struct {
	ID        string
	Email     string
	FirstName string
	LastName  string
	Phone     string
	AvatarURL string
	IsActive  bool
	IsVerified bool
	MFAEnabled bool
	Roles     []string
	Permissions []string
}

type TenantDTO struct {
	ID            string
	Name          string
	Slug          string
	Domain        string
	LogoURL       string
	Status        string
	Settings      map[string]string
	FeatureFlags  map[string]string
	TrialEndsAt   *time.Time
	SubscriptionID string
	OwnerID       string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type TokenService interface {
	GenerateTokenPair(ctx context.Context, claims *jwt.Claims) (accessToken, refreshToken string, err error)
	ValidateAccessToken(ctx context.Context, tokenString string) (*jwt.Claims, error)
	ValidateRefreshToken(ctx context.Context, tokenString string) (*jwt.Claims, error)
}

type SessionManager interface {
	CreateSession(ctx context.Context, userID, tenantID uuid.UUID, userAgent, ipAddress string) (*Session, error)
	ValidateSession(ctx context.Context, token string, ipAddress string, userAgent string) (*Session, error)
	RefreshSession(ctx context.Context, refreshToken string) (*Session, error)
	RevokeSession(ctx context.Context, token string) error
	RevokeAllUserSessions(ctx context.Context, userID uuid.UUID) error
	RevokeAllTenantSessions(ctx context.Context, tenantID uuid.UUID) error
	ListSessions(ctx context.Context, userID uuid.UUID) ([]*Session, error)
	GetSession(ctx context.Context, token string) (*Session, error)
}

type Config struct {
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
	SigningKey      string
	Issuer          string
	Audience        string
	BCryptCost      int
}
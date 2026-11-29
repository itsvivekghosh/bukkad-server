package service

import (
	"time"

	"com.bhukkad/identity/internal/repository"
)

// ServiceRegistry holds all services for the identity service.
type ServiceRegistry struct {
	PasswordService     *PasswordService
	JwtService          *JwtService
	TotpService         *TotpService
	RefreshTokenService *RefreshTokenService
	IdentityService     *IdentityService
}

// NewServiceRegistry creates a new service registry with all services initialized.
func NewServiceRegistry(
	customerRepo repository.CustomerRepository,
	userRepo repository.UserRepository,
	adminRepo repository.AdminRepository,
	refreshTokenRepo repository.RefreshTokenRepository,
	passwordResetRepo repository.PasswordResetTokenRepository,
) *ServiceRegistry {

	jwtConfig := JwtConfig{
		Issuer:    "bhukkad-identity",
		Audience:  "bhukkad-api",
		AccessTTL:  15 * time.Minute,
		RefreshTTL: 30 * 24 * time.Hour,
	}
	jwtService, _ := NewJwtService(jwtConfig)

	totpService := NewTotpService(
		"Bhukkad",
		userRepo,
		customerRepo,
		adminRepo,
	)

	refreshTokenService := NewRefreshTokenService(
		nil, // refreshTokenRepo - will be set after
		nil, // passwordResetRepo - will be set after
		30*24*time.Hour,
	)

	identityService := NewIdentityService(
		customerRepo,
		userRepo,
		adminRepo,
		nil, // refreshTokenRepo
		nil, // passwordResetRepo
		NewPasswordService(),
		nil, // jwtService
		nil, // totpService
		nil, // refreshTokenService
	)

	return &ServiceRegistry{
		PasswordService:     NewPasswordService(),
		JwtService:          jwtService,
		TotpService:         totpService,
		RefreshTokenService: refreshTokenService,
		IdentityService:     identityService,
	}
}

// Initialize initializes services that depend on repositories.
func (r *ServiceRegistry) Initialize(
	customerRepo repository.CustomerRepository,
	userRepo repository.UserRepository,
	adminRepo repository.AdminRepository,
	refreshTokenRepo repository.RefreshTokenRepository,
	passwordResetRepo repository.PasswordResetTokenRepository,
) {
	r.PasswordService = NewPasswordService()

	jwtConfig := JwtConfig{
		Issuer:    "bhukkad-identity",
		Audience:  "bhukkad-api",
		AccessTTL:  15 * time.Minute,
		RefreshTTL: 30 * 24 * time.Hour,
	}
	r.JwtService, _ = NewJwtService(jwtConfig)

	r.TotpService = NewTotpService(
		"Bhukkad",
		userRepo,
		customerRepo,
		adminRepo,
	)

	r.RefreshTokenService = NewRefreshTokenService(
		refreshTokenRepo,
		nil, // passwordResetRepo (optional)
		30*24*time.Hour,
	)

	r.IdentityService = NewIdentityService(
		customerRepo,
		userRepo,
		adminRepo,
		refreshTokenRepo,
		nil, // passwordResetRepo (optional)
		NewPasswordService(),
		r.JwtService,
		r.TotpService,
		r.RefreshTokenService,
	)
}
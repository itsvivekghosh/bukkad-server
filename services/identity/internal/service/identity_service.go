package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"com.bhukkad/identity/internal/entity"
	"com.bhukkad/identity/internal/repository"
)

// IdentityService handles all identity-related business logic.
type IdentityService struct {
	customerRepo       repository.CustomerRepository
	userRepo           repository.UserRepository
	adminRepo          repository.AdminRepository
	refreshTokenRepo   repository.RefreshTokenRepository
	passwordResetRepo  repository.PasswordResetTokenRepository
	passwordService    *PasswordService
	jwtService         *JwtService
	totpService        *TotpService
	refreshTokenService *RefreshTokenService
}

func NewIdentityService(
	customerRepo repository.CustomerRepository,
	userRepo repository.UserRepository,
	adminRepo repository.AdminRepository,
	refreshTokenRepo repository.RefreshTokenRepository,
	passwordResetRepo repository.PasswordResetTokenRepository,
	passwordService *PasswordService,
	jwtService *JwtService,
	totpService *TotpService,
	refreshTokenService *RefreshTokenService,
) *IdentityService {
	return &IdentityService{
		customerRepo:        customerRepo,
		userRepo:            userRepo,
		adminRepo:           adminRepo,
		refreshTokenRepo:    refreshTokenRepo,
		passwordResetRepo:   passwordResetRepo,
		passwordService:     passwordService,
		jwtService:          jwtService,
		totpService:         totpService,
		refreshTokenService: refreshTokenService,
	}
}

// LoginResult represents the result of a login or refresh operation.
type LoginResult struct {
	AccessToken  string
	UserID       int64
	FullName     string
	Role         string
	RefreshToken string
}

// Register registers a new customer.
func (s *IdentityService) Register(ctx context.Context, req RegisterRequest) (*RegisterResponse, error) {
	// Check if email already exists
	existing, err := s.customerRepo.FindByEmail(ctx, req.Email)
	if err == nil && existing != nil {
		return nil, ErrEmailAlreadyExists
	}

	// Hash password
	passwordHash, err := s.passwordService.Hash(req.Password)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	role, err := entity.NormalizeRole(req.Role)
	if err != nil {
		return nil, err
	}
	if role == "" {
		role = entity.RoleCustomer
	}

	customer := &entity.Customer{
		Email:          req.Email,
		PhoneNumber:    req.PhoneNumber,
		FullName:       req.FullName,
		PasswordHash:   passwordHash,
		Role:           role,
		IsActive:       true,
		ReferralCode:   generateReferralCode(),
		LoyaltyPoints:  0,
		WalletBalance:  0,
		EmailVerified:  false,
		CreatedAt:      time.Now().UTC(),
		UpdatedAt:      time.Now().UTC(),
	}

	if err := s.customerRepo.Create(ctx, customer); err != nil {
		return nil, fmt.Errorf("failed to create customer: %w", err)
	}

	// For simplicity, we'll skip the user creation here as it requires a UserRepository.Create method
	// In a real implementation, this would be done in a transaction

	// Initialize referral if provided

	// Initialize referral if provided
	if req.ReferralCode != "" {
		// Referral initialization logic would go here
	}

	return &RegisterResponse{
		CustomerID:   customer.ID,
		Email:        customer.Email,
		FullName:     customer.FullName,
		Role:         customer.Role,
		ReferralCode: customer.ReferralCode,
	}, nil
}

// Login authenticates a user and returns access/refresh tokens.
func (s *IdentityService) Login(ctx context.Context, req LoginRequest) (*LoginResult, error) {
	return s.loginWithDetails(ctx, req.Email, req.Password, req.DeviceID, req.UserAgent, req.TOTPCode)
}

func (s *IdentityService) loginWithDetails(ctx context.Context, email, password, deviceID, userAgent, totpCode string) (*LoginResult, error) {
	// Try customer first
	customer, err := s.customerRepo.FindByEmailAndIsActiveTrue(ctx, email)
	if err == nil && customer != nil {
		// Verify password
		valid, err := s.passwordService.Verify(password, customer.PasswordHash)
		if err != nil || !valid {
			return nil, ErrInvalidCredentials
		}

		// Check TOTP if required
		totpRequired, err := s.totpService.IsRequired(ctx, customer.ID)
		if err != nil {
			return nil, err
		}
		if totpRequired {
			if totpCode == "" {
				return nil, ErrTOTPRequired
			}
			valid, err := s.totpService.VerifyLoginCode(ctx, customer.ID, totpCode)
			if err != nil {
				return nil, err
			}
			if !valid {
				return nil, ErrTOTPInvalid
			}
		}

		scope := s.resolveScope(ctx, customer.ID)
		accessToken, err := s.jwtService.IssueAccessToken(customer.ID, customer.Email, scope, customer.Role)
		if err != nil {
			return nil, fmt.Errorf("failed to issue access token: %w", err)
		}

		refreshToken, err := s.refreshTokenService.Issue(ctx, customer.ID, "", "")
		if err != nil {
			return nil, fmt.Errorf("failed to issue refresh token: %w", err)
		}

		return &LoginResult{
			AccessToken:  accessToken,
			UserID:       customer.ID,
			FullName:     customer.FullName,
			Role:         customer.Role,
			RefreshToken: refreshToken,
		}, nil
	}

	// Try admin
	admin, err := s.adminRepo.FindByEmail(ctx, email)
	if err == nil && admin != nil {
		valid, err := s.passwordService.Verify(password, admin.PasswordHash)
		if err != nil || !valid {
			return nil, ErrInvalidCredentials
		}

		// Check if user is active
		user, err := s.userRepo.FindByID(ctx, admin.ID)
		if err != nil || !user.IsActive {
			return nil, ErrAccountDeactivated
		}

		accessToken, err := s.jwtService.IssueAccessToken(admin.ID, admin.Email, "admin", "admin")
		if err != nil {
			return nil, fmt.Errorf("failed to issue access token: %w", err)
		}

		refreshToken, err := s.refreshTokenService.Issue(ctx, admin.ID, "", "")
		if err != nil {
			return nil, fmt.Errorf("failed to issue refresh token: %w", err)
		}

		return &LoginResult{
			AccessToken:  accessToken,
			UserID:       admin.ID,
			FullName:     admin.FullName,
			Role:         "admin",
			RefreshToken: refreshToken,
		}, nil
	}

	return nil, ErrInvalidCredentials
}

// RefreshWithRotation refreshes tokens using rotating refresh token.
func (s *IdentityService) RefreshWithRotation(ctx context.Context, refreshToken, deviceID, userAgent string) (*LoginResult, error) {
	rotation, err := s.refreshTokenService.Rotate(ctx, refreshToken, deviceID, "")
	if err != nil {
		return nil, err
	}

	// Check customer
	customer, err := s.customerRepo.FindByID(ctx, rotation.UserID)
	if err == nil && customer != nil {
		if !customer.IsActive {
			s.refreshTokenService.RevokeAllForCustomer(ctx, customer.ID)
			return nil, ErrAccountDeactivated
		}

		scope := s.resolveScope(ctx, rotation.UserID)
		fullName := customer.FullName
		if fullName == "" {
			fullName = "user"
		}

		accessToken, err := s.jwtService.IssueAccessToken(rotation.UserID, customer.Email, scope, customer.Role)
		if err != nil {
			return nil, fmt.Errorf("failed to issue access token: %w", err)
		}

		return &LoginResult{
			AccessToken:  accessToken,
			UserID:       rotation.UserID,
			FullName:     fullName,
			Role:         customer.Role,
			RefreshToken: rotation.RefreshToken,
		}, nil
	}

	// Try admin
	admin, err := s.adminRepo.FindByID(ctx, rotation.UserID)
	if err == nil && admin != nil {
		user, err := s.userRepo.FindByID(ctx, admin.ID)
		if err != nil || !user.IsActive {
			s.refreshTokenService.RevokeAllForCustomer(ctx, admin.ID)
			return nil, ErrAccountDeactivated
		}

		accessToken, err := s.jwtService.IssueAccessToken(admin.ID, admin.Email, "admin", "admin")
		if err != nil {
			return nil, fmt.Errorf("failed to issue access token: %w", err)
		}

		return &LoginResult{
			AccessToken:  accessToken,
			UserID:       admin.ID,
			FullName:     admin.FullName,
			Role:         "admin",
			RefreshToken: rotation.RefreshToken,
		}, nil
	}

	return nil, ErrInvalidToken
}

// RefreshLegacy handles legacy access token refresh (migration path).
func (s *IdentityService) RefreshLegacy(ctx context.Context, accessToken string) (*LoginResult, error) {
	result := s.jwtService.Introspect(accessToken)
	if !result.Valid || result.UserID == 0 {
		return nil, ErrInvalidToken
	}

	customer, err := s.customerRepo.FindByID(ctx, result.UserID)
	if err != nil {
		return nil, ErrInvalidToken
	}

	if !customer.IsActive {
		return nil, ErrAccountDeactivated
	}

	scope := s.resolveScope(ctx, result.UserID)
	fullName := customer.FullName
	if fullName == "" {
		fullName = "user"
	}

	accessToken, err = s.jwtService.IssueAccessToken(result.UserID, customer.Email, scope, customer.Role)
	if err != nil {
		return nil, fmt.Errorf("failed to issue access token: %w", err)
	}

	refreshToken, err := s.refreshTokenService.Issue(ctx, result.UserID, "", "")
	if err != nil {
		return nil, fmt.Errorf("failed to issue refresh token: %w", err)
	}

	return &LoginResult{
		AccessToken:  accessToken,
		UserID:       result.UserID,
		FullName:     fullName,
		Role:         customer.Role,
		RefreshToken: refreshToken,
	}, nil
}

// Logout revokes refresh tokens.
func (s *IdentityService) Logout(ctx context.Context, refreshToken string, userID int64) error {
	if refreshToken != "" {
		return s.refreshTokenService.Revoke(ctx, refreshToken)
	}
	if userID > 0 {
		_, err := s.refreshTokenService.RevokeAllForCustomer(ctx, userID)
		return err
	}
	return nil
}

// VerifyEmail verifies a customer's email with password proof.
func (s *IdentityService) VerifyEmail(ctx context.Context, email, password string) error {
	customer, err := s.customerRepo.FindByEmailAndIsActiveTrue(ctx, email)
	if err != nil {
		return ErrInvalidCredentials
	}

	valid, err := s.passwordService.Verify(password, customer.PasswordHash)
	if err != nil || !valid {
		return ErrInvalidCredentials
	}

	customer.EmailVerified = true
	customer.UpdatedAt = time.Now().UTC()
	return s.customerRepo.Update(ctx, customer)
}

// ChangePassword changes the password for an authenticated user.
func (s *IdentityService) ChangePassword(ctx context.Context, userID int64, currentPassword, newPassword string) error {
	customer, err := s.customerRepo.FindByID(ctx, userID)
	if err != nil {
		return ErrUserNotFound
	}

	valid, err := s.passwordService.Verify(currentPassword, customer.PasswordHash)
	if err != nil || !valid {
		return ErrPasswordMismatch
	}

	if currentPassword == newPassword {
		return ErrPasswordSame
	}

	newHash, err := s.passwordService.Hash(newPassword)
	if err != nil {
		return fmt.Errorf("failed to hash new password: %w", err)
	}

	customer.PasswordHash = newHash
	customer.UpdatedAt = time.Now().UTC()
	if err := s.customerRepo.Update(ctx, customer); err != nil {
		return err
	}

	// Revoke all refresh tokens (full logout)
	_, err = s.refreshTokenService.RevokeAllForCustomer(ctx, userID)
	return err
}

// ForgotPassword initiates a password reset.
func (s *IdentityService) ForgotPassword(ctx context.Context, email string) error {
	// Always respond with success to prevent enumeration
	customer, err := s.customerRepo.FindByEmailAndIsActiveTrue(ctx, email)
	if err != nil {
		return nil // Silent success
	}

	rawToken := GenerateResetToken()
	hash := SHA256Hex(rawToken)
	expiresAt := time.Now().UTC().Add(30 * time.Minute)

	prt := &entity.PasswordResetToken{
		UserID:    customer.ID,
		TokenHash: hash,
		ExpiresAt: expiresAt,
		Used:      false,
		CreatedAt: time.Now().UTC(),
	}

	return s.passwordResetRepo.Create(ctx, prt)
}

// ResetPassword consumes a reset token and sets a new password.
func (s *IdentityService) ResetPassword(ctx context.Context, rawToken, newPassword string) error {
	if rawToken == "" {
		return ErrResetTokenInvalid
	}

	hash := SHA256Hex(rawToken)
	prt, err := s.passwordResetRepo.FindValidByHash(ctx, hash)
	if err != nil {
		return ErrResetTokenInvalid
	}

	// Mark token as used
	if err := s.passwordResetRepo.MarkUsed(ctx, prt.TokenHash); err != nil {
		return err
	}

	// Update password
	customer, err := s.customerRepo.FindByID(ctx, prt.UserID)
	if err != nil {
		return ErrResetTokenInvalid
	}

	newHash, err := s.passwordService.Hash(newPassword)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	customer.PasswordHash = newHash
	customer.UpdatedAt = time.Now().UTC()
	if err := s.customerRepo.Update(ctx, customer); err != nil {
		return err
	}

	// Revoke all refresh tokens
	_, err = s.refreshTokenService.RevokeAllForCustomer(ctx, prt.UserID)
	return err
}

// TOTP Enrollment
func (s *IdentityService) EnrollTOTP(ctx context.Context, userID int64, email string) (*TotpEnrollmentResponse, error) {
	enrollment, err := s.totpService.Enroll(ctx, userID, email)
	if err != nil {
		return nil, err
	}
	return &TotpEnrollmentResponse{
		OtpauthURI: enrollment.OtpauthURI,
	}, nil
}

// TOTP Confirmation
func (s *IdentityService) ConfirmTOTP(ctx context.Context, userID int64, code string) error {
	return s.totpService.Confirm(ctx, userID, code)
}

// Check if TOTP is required
func (s *IdentityService) IsTOTPRequired(ctx context.Context, userID int64) (bool, error) {
	return s.totpService.IsRequired(ctx, userID)
}

// Verify TOTP code during login
func (s *IdentityService) VerifyTOTPLogin(ctx context.Context, userID int64, code string) (bool, error) {
	return s.totpService.VerifyLoginCode(ctx, userID, code)
}

func (s *IdentityService) resolveScope(ctx context.Context, userID int64) string {
	// For simplicity, return role from user repo
	// In real implementation, this would check roles/permissions
	return "customer"
}

// Request/Response types
type RegisterRequest struct {
	Email        string `json:"email"`
	PhoneNumber  string `json:"phone_number"`
	FullName     string `json:"full_name"`
	Password     string `json:"password"`
	Role         string `json:"role"`
	ReferralCode string `json:"referral_code"`
}

type RegisterResponse struct {
	CustomerID   int64  `json:"customer_id"`
	Email        string `json:"email"`
	FullName     string `json:"full_name"`
	Role         string `json:"role"`
	ReferralCode string `json:"referral_code"`
}

type LoginRequest struct {
	Email     string `json:"email"`
	Password  string `json:"password"`
	DeviceID  string `json:"device_id"`
	UserAgent string `json:"user_agent"`
	TOTPCode  string `json:"totp_code"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token"`
	AccessToken  string `json:"access_token"`
	DeviceID     string `json:"device_id"`
}

type TotpEnrollmentResponse struct {
	OtpauthURI string `json:"otpauth_uri"`
}

type TotpConfirmRequest struct {
	Code string `json:"code"`
}

func generateReferralCode() string {
	b := make([]byte, 4)
	rand.Read(b)
	return "BK" + strings.ToUpper(hex.EncodeToString(b))
}

func generateResetToken() string {
	b := make([]byte, 32)
	rand.Read(b)
	return hex.EncodeToString(b)
}
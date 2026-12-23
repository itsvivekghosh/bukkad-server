package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/bhukkad/identity/internal/model"
	"github.com/bhukkad/identity/internal/repository"
	"github.com/bhukkad/platform/outbox"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

type IdentityService struct {
	userRepo         *repository.UserRepository
	refreshTokenRepo *repository.RefreshTokenRepository
	affiliateRepo    *repository.AffiliateRepository
	outboxClient     *outbox.Client
	db               *pgxpool.Pool
	jwtService       *JWTService
	totpService      *TotpService
}

func NewIdentityService(
	userRepo *repository.UserRepository,
	refreshTokenRepo *repository.RefreshTokenRepository,
	affiliateRepo *repository.AffiliateRepository,
	outboxClient *outbox.Client,
	db *pgxpool.Pool,
) *IdentityService {
	return &IdentityService{
		userRepo:         userRepo,
		refreshTokenRepo: refreshTokenRepo,
		affiliateRepo:    affiliateRepo,
		outboxClient:     outboxClient,
		db:               db,
	}
}

// SetJWTService wires RS256 access-token issuance.
func (s *IdentityService) SetJWTService(jwtService *JWTService) { s.jwtService = jwtService }

// SetTotpService wires RFC 6238 TOTP enrollment/verification.
func (s *IdentityService) SetTotpService(totpService *TotpService) { s.totpService = totpService }

func (s *IdentityService) requireTotp() (*TotpService, error) {
	if s.totpService == nil {
		return nil, fmt.Errorf("TOTP service not configured")
	}
	return s.totpService, nil
}

type RegisterRequest struct {
	Email        string
	Password     string
	FirstName    string
	LastName     string
	Phone        string
	ReferralCode string
}

// UnmarshalJSON accepts the common phone field names (phone, phoneNumber,
// phone_number) so clients using any of them are not silently dropped.
func (r *RegisterRequest) UnmarshalJSON(data []byte) error {
	var raw struct {
		Email        string `json:"email"`
		Password     string `json:"password"`
		FirstName    string `json:"firstName"`
		LastName     string `json:"lastName"`
		Phone        string `json:"phone"`
		PhoneNumber string `json:"phoneNumber"`
		PhoneNumber2 string `json:"phone_number"`
		ReferralCode string `json:"referralCode"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	r.Email = raw.Email
	r.Password = raw.Password
	r.FirstName = raw.FirstName
	r.LastName = raw.LastName
	r.Phone = firstNonEmpty(raw.Phone, raw.PhoneNumber, raw.PhoneNumber2)
	r.ReferralCode = raw.ReferralCode
	return nil
}

func firstNonEmpty(v ...string) string {
	for _, s := range v {
		if s != "" {
			return s
		}
	}
	return ""
}

type RegisterResponse struct {
	User         *model.User
	AccessToken  string
	RefreshToken string
}

var (
	emailRe = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)
	phoneRe = regexp.MustCompile(`^\+?[0-9\s\-()]{7,20}$`)
)

// validateRegistration enforces email format and a minimum password policy
// (>=8 chars, at least one letter and one digit, <=72 bytes for bcrypt).
// Previously any non-empty password (e.g. "123") was accepted.
func validateRegistration(email, password, phone string) error {
	email = strings.TrimSpace(email)
	if !emailRe.MatchString(email) {
		return errors.New("invalid email format")
	}
	if len(password) < 8 || len(password) > 72 {
		return errors.New("password must be between 8 and 72 characters")
	}
	hasLetter, hasDigit, hasUpper, hasLower, hasSymbol := false, false, false, false, false
	for _, r := range password {
		if (r >= 'a' && r <= 'z') {
			hasLetter = true
			hasLower = true
		}
		if (r >= 'A' && r <= 'Z') {
			hasLetter = true
			hasUpper = true
		}
		if r >= '0' && r <= '9' {
			hasDigit = true
		}
		if r >= '!' && r <= '/' || r >= ':' && r <= '@' || r >= '[' && r <= '`' || r >= '{' && r <= '~' {
			hasSymbol = true
		}
	}
	if !hasLetter || !hasDigit {
		return errors.New("password must contain at least one letter and one digit")
	}
	// Optional: warn about weak passwords but don't reject
	if !hasUpper || !hasLower || !hasSymbol {
		// Password meets minimum requirements but could be stronger
	}
	if phone != "" && !phoneRe.MatchString(phone) {
		return errors.New("invalid phone number format")
	}
	return nil
}

func (s *IdentityService) Register(ctx context.Context, req *RegisterRequest) (*RegisterResponse, error) {
	if err := validateRegistration(req.Email, req.Password, req.Phone); err != nil {
		return nil, err
	}
	// Check if user exists
	var exists bool
	err := s.db.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)", req.Email).Scan(&exists)
	if err != nil {
		return nil, fmt.Errorf("failed to check existing user: %w", err)
	}
	if exists {
		return nil, model.ErrEmailAlreadyRegistered
	}

	// Hash password
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// Start transaction
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Insert user
	var userID uuid.UUID
	var userIDBigInt int64
	err = tx.QueryRow(ctx,
		`INSERT INTO users (email, password_hash, first_name, last_name, phone, is_verified, is_active, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, false, true, NOW(), NOW()) RETURNING id, id_uuid`,
		req.Email, string(hash), req.FirstName, req.LastName, req.Phone).Scan(&userIDBigInt, &userID)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// Generate tokens
	accessToken, err := s.generateAccessToken(ctx, userID.String(), req.Email, []string{"customer"})
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	refreshToken, err := s.generateRefreshToken()
	if err != nil {
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	// Store refresh token
	_, err = tx.Exec(ctx,
		`INSERT INTO refresh_tokens (user_id, token, expires_at, revoked, created_at, updated_at)
		 VALUES ($1, $2, $3, false, NOW(), NOW())`,
		userIDBigInt, refreshToken, time.Now().Add(7*24*time.Hour))
	if err != nil {
		return nil, fmt.Errorf("failed to store refresh token: %w", err)
	}

	// Handle referral code if provided
	if req.ReferralCode != "" {
		err = s.processReferral(ctx, tx, req.ReferralCode, userIDBigInt)
		if err != nil {
			// Log error but don't fail registration
			fmt.Printf("referral processing failed: %v\n", err)
		}
	}

	// Commit transaction
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	// Publish CustomerRegistered event to outbox
	eventPayload := map[string]interface{}{
		"user_id":    userID.String(),
		"email":      req.Email,
		"first_name": req.FirstName,
		"last_name":  req.LastName,
		"phone":      req.Phone,
		"created_at": time.Now().UTC().Format(time.RFC3339),
	}
	if err := s.outboxClient.Enqueue(ctx, userID.String(), "customer", "CustomerRegistered", eventPayload); err != nil {
		// Log error but don't fail registration
		fmt.Printf("failed to enqueue CustomerRegistered event: %v\n", err)
	}

	user := &model.User{
		ID:         userID,
		BigIntID:   userIDBigInt,
		Email:      req.Email,
		FirstName:  req.FirstName,
		LastName:   req.LastName,
		Phone:      req.Phone,
		IsActive:   true,
		IsVerified: false,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	return &RegisterResponse{
		User:         user,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (s *IdentityService) processReferral(ctx context.Context, tx pgx.Tx, referralCode string, referredUserID int64) error {
	var affiliateCodeID uuid.UUID
	err := tx.QueryRow(ctx,
		`SELECT id FROM affiliate_codes WHERE code = $1 AND is_active = true`, referralCode).Scan(&affiliateCodeID)
	if err != nil {
		return fmt.Errorf("invalid referral code: %w", err)
	}

	// Create referral record
	_, err = tx.Exec(ctx,
		`INSERT INTO affiliate_referrals (affiliate_code_id, referred_user_id, created_at) VALUES ($1, $2, NOW())`,
		affiliateCodeID, referredUserID)
	if err != nil {
		return fmt.Errorf("failed to create referral record: %w", err)
	}

	// Update affiliate code stats
	_, err = tx.Exec(ctx,
		`UPDATE affiliate_codes SET total_referrals = total_referrals + 1, updated_at = NOW() WHERE id = $1`,
		affiliateCodeID)
	if err != nil {
		return fmt.Errorf("failed to update affiliate stats: %w", err)
	}

	return nil
}

type bindingCtxKey struct{}

// WithBindingHash carries a token-binding hash in ctx so Login/Register
// (which mint tokens internally) issue bound tokens. Set by handlers from
// the X-Device-Fingerprint header; empty hash = no binding claim.
func WithBindingHash(ctx context.Context, h string) context.Context {
	if h == "" {
		return ctx
	}
	return context.WithValue(ctx, bindingCtxKey{}, h)
}

func bindingHashFromCtx(ctx context.Context) string {
	if v, ok := ctx.Value(bindingCtxKey{}).(string); ok {
		return v
	}
	return ""
}

func (s *IdentityService) generateAccessToken(ctx context.Context, userID, email string, roles []string) (string, error) {
	return s.generateAccessTokenWithBinding(ctx, userID, email, roles, bindingHashFromCtx(ctx))
}

func (s *IdentityService) generateAccessTokenWithBinding(ctx context.Context, userID, email string, roles []string, bindingHash string) (string, error) {
	if s.jwtService == nil {
		return "", fmt.Errorf("JWT service not configured")
	}
	if len(roles) == 0 {
		roles = []string{"customer"}
	}
	now := time.Now()
	claims := jwt.MapClaims{
		"sub":   userID,
		"email": email,
		"role":  roles[0],
		"roles": roles,
		"iss":   "bhukkad-auth",
		"aud":   jwt.ClaimStrings{"bhukkad-api"},
		"exp":   now.Add(15 * time.Minute).Unix(),
		"iat":   now.Unix(),
		"jti":   uuid.NewString(),
	}
	if bindingHash != "" {
		claims["metadata"] = map[string]string{"binding": bindingHash}
	}
	return s.jwtService.GenerateToken(ctx, claims)
}

func (s *IdentityService) generateRefreshToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// GenerateAccessToken generates a new access token (public method)
func (s *IdentityService) GenerateAccessToken(ctx context.Context, userID, email string, roles []string) (string, error) {
	return s.generateAccessToken(ctx, userID, email, roles)
}

// GenerateAccessTokenWithBinding generates an access token carrying a device
// binding hash (empty = no binding claim).
func (s *IdentityService) GenerateAccessTokenWithBinding(ctx context.Context, userID, email string, roles []string, bindingHash string) (string, error) {
	return s.generateAccessTokenWithBinding(ctx, userID, email, roles, bindingHash)
}

// GenerateRefreshToken generates a new refresh token (public method)
func (s *IdentityService) GenerateRefreshToken() (string, error) {
	return s.generateRefreshToken()
}

// VerifyTOTP verifies a TOTP code via the RFC 6238 TotpService.
func (s *IdentityService) VerifyTOTP(ctx context.Context, userID, code string) error {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return fmt.Errorf("invalid user ID")
	}
	totpService, err := s.requireTotp()
	if err != nil {
		return err
	}
	return totpService.Verify(ctx, uid, code)
}

// Login authenticates a user and returns tokens
func (s *IdentityService) Login(ctx context.Context, email, password string) (*RegisterResponse, error) {
	user, err := s.userRepo.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	if !user.IsActive {
		return nil, fmt.Errorf("user account is deactivated")
	}

	// Verify password
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	// Generate tokens
	var accessToken, refreshToken string
	accessToken, err = s.generateAccessToken(ctx, user.ID.String(), user.Email, user.Roles)
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	refreshToken, err = s.generateRefreshToken()
	if err != nil {
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	// Store refresh token
	_, err = s.db.Exec(ctx,
		`INSERT INTO refresh_tokens (user_id, token, expires_at, revoked, created_at, updated_at)
		 VALUES ($1, $2, $3, false, NOW(), NOW())`,
		user.BigIntID, refreshToken, time.Now().Add(7*24*time.Hour))
	if err != nil {
		return nil, fmt.Errorf("failed to store refresh token: %w", err)
	}

	// Publish CustomerLoggedIn event
	eventPayload := map[string]interface{}{
		"user_id":      user.ID.String(),
		"email":        user.Email,
		"logged_in_at": time.Now().UTC().Format(time.RFC3339),
	}
	if err := s.outboxClient.Enqueue(ctx, user.ID.String(), "customer", "CustomerLoggedIn", eventPayload); err != nil {
		fmt.Printf("failed to enqueue CustomerLoggedIn event: %v\n", err)
	}

	return &RegisterResponse{
		User: &model.User{
			BigIntID:     user.BigIntID,
			ID:           user.ID,
			Email:        user.Email,
			FirstName:   user.FirstName,
			LastName:    user.LastName,
			Phone:       user.Phone,
			IsActive:    user.IsActive,
			IsVerified:  user.IsVerified,
			MFAEnabled:  user.MFAEnabled,
			Roles:       user.Roles,
			Permissions: user.Permissions,
			CreatedAt:   user.CreatedAt,
			UpdatedAt:   user.UpdatedAt,
		},
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

// ForgotPassword initiates password reset
func (s *IdentityService) ForgotPassword(ctx context.Context, email string) error {
	// Check if user exists (but don't reveal whether user exists)
	user, err := s.userRepo.GetUserByEmail(ctx, email)
	if err != nil {
		// Don't reveal whether user exists
		return nil
	}

	// Generate reset token
	resetToken := model.GenerateRefreshToken()
	expiresAt := time.Now().Add(1 * time.Hour)

	// Store reset token
	_, err = s.db.Exec(ctx,
		`INSERT INTO password_reset_tokens (user_id, token, expires_at, used, created_at)
		 VALUES ($1, $2, $3, false, NOW())`,
		user.BigIntID, resetToken, expiresAt)
	if err != nil {
		return fmt.Errorf("failed to store reset token: %w", err)
	}

	// In production, send email with reset link
	// For now, just log the token
	fmt.Printf("Password reset token for %s: %s\n", email, resetToken)

	// Publish PasswordResetRequested event
	eventPayload := map[string]interface{}{
		"user_id":      user.ID.String(),
		"email":        email,
		"requested_at": time.Now().UTC().Format(time.RFC3339),
	}
	if err := s.outboxClient.Enqueue(ctx, user.ID.String(), "customer", "PasswordResetRequested", eventPayload); err != nil {
		fmt.Printf("failed to enqueue PasswordResetRequested event: %v\n", err)
	}

	return nil
}

// ResetPassword resets password using a token
func (s *IdentityService) ResetPassword(ctx context.Context, token, newPassword string) error {
	// Find token
	var userID uuid.UUID
	var expiresAt time.Time
	err := s.db.QueryRow(ctx,
		`SELECT user_id, expires_at FROM password_reset_tokens WHERE token = $1 AND used = false`,
		token).Scan(&userID, &expiresAt)
	if err != nil {
		return fmt.Errorf("invalid or expired reset token")
	}

	if time.Now().After(expiresAt) {
		return fmt.Errorf("reset token has expired")
	}

	// Hash new password
	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	// Update password
	_, err = s.db.Exec(ctx,
		`UPDATE users SET password_hash = $1, updated_at = NOW() WHERE id = $2`,
		string(hash), userID)
	if err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}

	// Mark token as used
	_, err = s.db.Exec(ctx,
		`UPDATE password_reset_tokens SET used = true, updated_at = NOW() WHERE token = $1`,
		token)
	if err != nil {
		return fmt.Errorf("failed to mark token as used: %w", err)
	}

	// Revoke all refresh tokens for security
	_, err = s.db.Exec(ctx,
		`UPDATE refresh_tokens SET revoked = true, updated_at = NOW() WHERE user_id = $1`,
		userID)
	if err != nil {
		fmt.Printf("failed to revoke refresh tokens: %v\n", err)
	}

	// Publish PasswordReset event
	eventPayload := map[string]interface{}{
		"user_id":  userID.String(),
		"reset_at": time.Now().UTC().Format(time.RFC3339),
	}
	if err := s.outboxClient.Enqueue(ctx, userID.String(), "customer", "PasswordReset", eventPayload); err != nil {
		fmt.Printf("failed to enqueue PasswordReset event: %v\n", err)
	}

	return nil
}

// VerifyEmail verifies email address
func (s *IdentityService) VerifyEmail(ctx context.Context, token string) error {
	// Find verification token
	var userID uuid.UUID
	err := s.db.QueryRow(ctx,
		`SELECT user_id FROM email_verification_tokens WHERE token = $1 AND used = false`,
		token).Scan(&userID)
	if err != nil {
		return fmt.Errorf("invalid or expired verification token")
	}

	// Mark user as verified
	_, err = s.db.Exec(ctx,
		`UPDATE users SET is_verified = true, updated_at = NOW() WHERE id = $1`,
		userID)
	if err != nil {
		return fmt.Errorf("failed to verify user: %w", err)
	}

	// Mark token as used
	_, err = s.db.Exec(ctx,
		`UPDATE email_verification_tokens SET used = true, updated_at = NOW() WHERE token = $1`,
		token)
	if err != nil {
		return fmt.Errorf("failed to mark token as used: %w", err)
	}

	// Publish CustomerVerified event
	eventPayload := map[string]interface{}{
		"user_id":     userID.String(),
		"verified_at": time.Now().UTC().Format(time.RFC3339),
	}
	if err := s.outboxClient.Enqueue(ctx, userID.String(), "customer", "CustomerVerified", eventPayload); err != nil {
		fmt.Printf("failed to enqueue CustomerVerified event: %v\n", err)
	}

	return nil
}

// ChangePassword changes user password
func (s *IdentityService) ChangePassword(ctx context.Context, userID string, currentPassword, newPassword string) error {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return fmt.Errorf("invalid user ID")
	}

	// Get user
	user, err := s.userRepo.GetUserByID(ctx, uid.String())
	if err != nil {
		return fmt.Errorf("user not found")
	}

	// Verify current password
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(currentPassword))
	if err != nil {
		return fmt.Errorf("current password is incorrect")
	}

	// Hash new password
	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	// Update password
	_, err = s.db.Exec(ctx,
		`UPDATE users SET password_hash = $1, updated_at = NOW() WHERE id = $2`,
		string(hash), uid)
	if err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}

	// Revoke all refresh tokens
	_, err = s.db.Exec(ctx,
		`UPDATE refresh_tokens SET revoked = true, updated_at = NOW() WHERE user_id = $1`,
		uid)
	if err != nil {
		fmt.Printf("failed to revoke refresh tokens: %v\n", err)
	}

	// Publish PasswordChanged event
	eventPayload := map[string]interface{}{
		"user_id":    uid.String(),
		"changed_at": time.Now().UTC().Format(time.RFC3339),
	}
	if err := s.outboxClient.Enqueue(ctx, uid.String(), "customer", "PasswordChanged", eventPayload); err != nil {
		fmt.Printf("failed to enqueue PasswordChanged event: %v\n", err)
	}

	return nil
}

// EnrollTOTP enrolls user in TOTP/MFA
func (s *IdentityService) EnrollTOTP(ctx context.Context, userID, email string) (*TotpEnrollmentResponse, error) {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID")
	}
	totpService, err := s.requireTotp()
	if err != nil {
		return nil, err
	}
	enrolled, err := totpService.Enroll(ctx, uid)
	if err != nil {
		return nil, err
	}
	return &TotpEnrollmentResponse{Secret: enrolled.Secret, QRCodeURL: enrolled.QRCodeURI, BackupCodes: enrolled.BackupCodes}, nil
}

// ConfirmTOTP confirms TOTP enrollment via the RFC 6238 TotpService.
func (s *IdentityService) ConfirmTOTP(ctx context.Context, userID, code string) error {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return fmt.Errorf("invalid user ID")
	}
	totpService, err := s.requireTotp()
	if err != nil {
		return err
	}
	if err := totpService.Confirm(ctx, uid, code); err != nil {
		return err
	}

	// Publish MFAEnabled event
	eventPayload := map[string]interface{}{
		"user_id":    uid.String(),
		"enabled_at": time.Now().UTC().Format(time.RFC3339),
	}
	if err := s.outboxClient.Enqueue(ctx, uid.String(), "customer", "MFAEnabled", eventPayload); err != nil {
		fmt.Printf("failed to enqueue MFAEnabled event: %v\n", err)
	}

	return nil
}

// TotpEnrollmentResponse represents TOTP enrollment response
type TotpEnrollmentResponse struct {
	Secret      string   `json:"secret"`
	QRCodeURL   string   `json:"qr_code_url"`
	BackupCodes []string `json:"backup_codes"`
}

var (
	ErrEmailAlreadyRegistered = &model.Error{Code: "EMAIL_ALREADY_REGISTERED", Message: "email already registered"}
)

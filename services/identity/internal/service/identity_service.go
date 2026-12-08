package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/bhukkad/identity/internal/model"
	"github.com/bhukkad/identity/internal/repository"
	"github.com/bhukkad/platform/outbox"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

type IdentityService struct {
	userRepo          *repository.UserRepository
	refreshTokenRepo  *repository.RefreshTokenRepository
	affiliateRepo     *repository.AffiliateRepository
	outboxClient      *outbox.Client
	db                *pgxpool.Pool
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

type RegisterRequest struct {
	Email      string
	Password   string
	FirstName  string
	LastName   string
	Phone      string
	ReferralCode string
}

type RegisterResponse struct {
	User         *model.User
	AccessToken  string
	RefreshToken string
}

func (s *IdentityService) Register(ctx context.Context, req *RegisterRequest) (*RegisterResponse, error) {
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
	err = tx.QueryRow(ctx,
		`INSERT INTO users (email, password_hash, first_name, last_name, phone, is_verified, is_active, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, false, true, NOW(), NOW()) RETURNING id`,
		req.Email, string(hash), req.FirstName, req.LastName, req.Phone).Scan(&userID)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// Generate tokens
	accessToken, err := s.generateAccessToken(userID.String(), req.Email, "customer")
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
		userID, refreshToken, time.Now().Add(7*24*time.Hour))
	if err != nil {
		return nil, fmt.Errorf("failed to store refresh token: %w", err)
	}

	// Handle referral code if provided
	if req.ReferralCode != "" {
		err = s.processReferral(ctx, tx, req.ReferralCode, userID)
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
		ID:        userID,
		Email:     req.Email,
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Phone:     req.Phone,
		IsActive:  true,
		IsVerified: false,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	return &RegisterResponse{
		User:         user,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (s *IdentityService) processReferral(ctx context.Context, tx pgx.Tx, referralCode string, referredUserID uuid.UUID) error {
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

func (s *IdentityService) generateAccessToken(userID, email, role string) (string, error) {
	// This would use the JWT service - placeholder for now
	return "access-token-" + userID, nil
}

func (s *IdentityService) generateRefreshToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

var (
	ErrEmailAlreadyRegistered = &model.Error{Code: "EMAIL_ALREADY_REGISTERED", Message: "email already registered"}
)

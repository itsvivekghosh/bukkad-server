package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"sync"
	"time"

	"com.bhukkad/identity/internal/entity"
	"com.bhukkad/identity/internal/repository"
)

type RefreshTokenService struct {
	repo            repository.RefreshTokenRepository
	passwordResetRepo repository.PasswordResetTokenRepository
	jwtRevocations    JwtRevocationService
	refreshTTL      time.Duration
	mu              sync.Mutex
}

type JwtRevocationService interface {
	Revoke(ctx context.Context, userID int64, revokedAt time.Time) error
}

type RotationResult struct {
	UserID     int64
	RefreshToken string
	DeviceID   string
	ExpiresAt  time.Time
}

type RefreshTokenConfig struct {
	RefreshTTL time.Duration
}

func NewRefreshTokenService(
	repo repository.RefreshTokenRepository,
	passwordResetRepo repository.PasswordResetTokenRepository,
	refreshTTL time.Duration,
) *RefreshTokenService {
	if refreshTTL == 0 {
		refreshTTL = 30 * 24 * time.Hour
	}
	return &RefreshTokenService{
		repo:            repo,
		refreshTTL:      refreshTTL,
	}
}

func (s *RefreshTokenService) SetJwtRevocationService(revocations JwtRevocationService) {
	s.jwtRevocations = revocations
}

// Issue creates a new refresh token session (new family).
func (s *RefreshTokenService) Issue(ctx context.Context, userID int64, userAgent, deviceID string) (string, error) {
	raw := GenerateID()
	hash := SHA256Hex(raw)
	now := time.Now().UTC()

	rt := &entity.RefreshToken{
		ID:         generateID(),
		CustomerID: userID,
		TokenHash:  hash,
		FamilyID:   generateFamilyID(),
		UserAgent:  truncate(userAgent, 512),
		DeviceID:   truncate(deviceID, 64),
		ExpiresAt:  now.Add(s.refreshTTL),
		CreatedAt:  now,
	}

	if err := s.repo.Create(ctx, rt); err != nil {
		return "", fmt.Errorf("failed to create refresh token: %w", err)
	}

	return raw, nil
}

// Rotate consumes a refresh token and issues a new one in the same family.
func (s *RefreshTokenService) Rotate(ctx context.Context, presentedRaw, userAgent, deviceID string) (*RotationResult, error) {
	now := time.Now().UTC()
	hash := SHA256Hex(presentedRaw)

	rt, err := s.repo.FindByTokenHash(ctx, hash)
	if err != nil {
		return nil, ErrInvalidRefreshToken
	}

	// Check if already revoked
	if rt.RevokedAt != nil {
		// Reuse detected - kill entire family
		killed, _ := s.repo.RevokeAllByFamily(ctx, rt.FamilyID, now)
		fmt.Printf("REFRESH_TOKEN_REUSE customerId=%d family=%s revokedRows=%d\n", rt.CustomerID, rt.FamilyID, killed)
		return nil, ErrTokenReused
	}

	// Check expiration
	if !rt.IsActiveAt(now) {
		return nil, ErrTokenExpired
	}

	// Conditional revoke - prevents double-spend
	revoked, err := s.repo.RevokeIfLive(ctx, hash, now)
	if err != nil {
		return nil, fmt.Errorf("failed to revoke old token: %w", err)
	}
	if revoked == 0 {
		// Double-spend detected - kill entire family
		killed, _ := s.repo.RevokeAllByFamily(ctx, rt.FamilyID, now)
		fmt.Printf("REFRESH_TOKEN_DOUBLE_SPEND customerId=%d family=%s revokedRows=%d\n", rt.CustomerID, rt.FamilyID, killed)
		return nil, ErrTokenReused
	}

	// Create new token in same family with same absolute expiry
	raw := GenerateID()
	newHash := SHA256Hex(raw)

	newRT := &entity.RefreshToken{
		ID:         generateID(),
		CustomerID: rt.CustomerID,
		TokenHash:  newHash,
		FamilyID:   rt.FamilyID,
		UserAgent:  truncate(userAgent, 512),
		DeviceID:   truncate(deviceID, 64),
		ExpiresAt:  rt.ExpiresAt, // Same absolute expiry - rotation never extends
		CreatedAt:  time.Now().UTC(),
	}

	if err := s.repo.Create(ctx, newRT); err != nil {
		return nil, fmt.Errorf("failed to create new refresh token: %w", err)
	}

	return &RotationResult{
		UserID:       rt.CustomerID,
		RefreshToken: raw,
		DeviceID:     newRT.DeviceID,
		ExpiresAt:    newRT.ExpiresAt,
	}, nil
}

// Revoke revokes a single refresh token (per-device logout).
func (s *RefreshTokenService) Revoke(ctx context.Context, presentedRaw string) error {
	if presentedRaw == "" {
		return nil
	}
	hash := SHA256Hex(presentedRaw)
	now := time.Now().UTC()

	rt, err := s.repo.FindByTokenHash(ctx, hash)
	if err != nil {
		return nil // Silent no-op for unknown tokens
	}

	// Revoke the token
	_, err = s.repo.RevokeIfLive(ctx, hash, now)
	if err != nil {
		return fmt.Errorf("failed to revoke token: %w", err)
	}

	// Also revoke access token epoch
	s.revokeAccessEpoch(rt.CustomerID)

	return nil
}

// RevokeAllForCustomer revokes all refresh tokens for a customer (full logout, password change, etc.)
func (s *RefreshTokenService) RevokeAllForCustomer(ctx context.Context, customerID int64) (int64, error) {
	now := time.Now().UTC()
	killed, err := s.repo.RevokeAllByCustomer(ctx, customerID, now)
	if err != nil {
		return 0, err
	}

	// Also revoke access token epoch
	s.revokeAccessEpoch(customerID)

	if killed > 0 {
		fmt.Printf("REFRESH_TOKENS_REVOKED_ALL customerId=%d revokedRows=%d\n", customerID, killed)
	}
	return killed, nil
}

func (s *RefreshTokenService) revokeAccessEpoch(customerID int64) {
	// Best-effort access token epoch revocation
	// In a real implementation, this would call a JWT revocation service
	_ = customerID
}

func generateID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}

func generateFamilyID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func truncate(s string, max int) string {
	if s == "" {
		return ""
	}
	s = strings.TrimSpace(s)
	if len(s) <= max {
		return s
	}
	return s[:max]
}
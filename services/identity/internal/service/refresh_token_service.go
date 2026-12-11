package service

import (
	"context"
	"fmt"
	"time"

	"github.com/bhukkad/identity/internal/model"
	"github.com/bhukkad/identity/internal/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

type RefreshTokenService struct {
	refreshTokenRepo *repository.RefreshTokenRepository
	redisClient      *redis.Client
	db               *pgxpool.Pool
}

func NewRefreshTokenService(
	refreshTokenRepo *repository.RefreshTokenRepository,
	redisClient *redis.Client,
	db *pgxpool.Pool,
) *RefreshTokenService {
	return &RefreshTokenService{
		refreshTokenRepo: refreshTokenRepo,
		redisClient:      redisClient,
		db:               db,
	}
}

func (s *RefreshTokenService) CreateRefreshToken(ctx context.Context, userID uuid.UUID) (string, error) {
	token := model.GenerateRefreshToken()
	expiresAt := time.Now().Add(7 * 24 * time.Hour)

	rt := &model.RefreshToken{
		UserID:    userID,
		Token:     token,
		ExpiresAt: expiresAt,
		Revoked:   false,
	}

	err := s.refreshTokenRepo.Create(ctx, rt)
	if err != nil {
		return "", err
	}

	return token, nil
}

func (s *RefreshTokenService) ValidateRefreshToken(ctx context.Context, tokenString string) (*model.RefreshToken, error) {
	token, err := s.refreshTokenRepo.GetByToken(ctx, tokenString)
	if err != nil {
		return nil, err
	}

	if token.Revoked {
		return nil, model.ErrTokenRevoked
	}

	if token.ExpiresAt.Before(time.Now()) {
		return nil, model.ErrTokenExpired
	}

	return token, nil
}

func (s *RefreshTokenService) RevokeRefreshToken(ctx context.Context, tokenString string) error {
	return s.refreshTokenRepo.Revoke(ctx, tokenString)
}

func (s *RefreshTokenService) RevokeAllForUser(ctx context.Context, userID uuid.UUID) error {
	// Revoke in database
	err := s.refreshTokenRepo.RevokeAllForUser(ctx, userID)
	if err != nil {
		return err
	}

	// Update revocation epoch in Redis
	return s.revokeAccessEpoch(ctx, userID)
}

// revokeAccessEpoch increments the user's access epoch in Redis.
// This invalidates all existing access tokens for the user.
// The epoch is checked during token validation.
func (s *RefreshTokenService) revokeAccessEpoch(ctx context.Context, userID uuid.UUID) error {
	if s.redisClient == nil {
		return nil // Redis not configured, skip
	}

	key := fmt.Sprintf("auth:epoch:%s", userID.String())
	err := s.redisClient.Incr(ctx, key).Err()
	if err != nil {
		return fmt.Errorf("failed to increment access epoch: %w", err)
	}

	// Set TTL to 30 days (longer than max token lifetime)
	s.redisClient.Expire(ctx, key, 30*24*time.Hour)

	return nil
}

func (s *RefreshTokenService) GetAccessEpoch(ctx context.Context, userID uuid.UUID) (int64, error) {
	if s.redisClient == nil {
		return 0, nil
	}

	key := fmt.Sprintf("auth:epoch:%s", userID.String())
	epoch, err := s.redisClient.Get(ctx, key).Int64()
	if err != nil {
		if err.Error() == "redis: nil" {
			return 0, nil
		}
		return 0, err
	}
	return epoch, nil
}

func (s *RefreshTokenService) CleanupExpiredTokens(ctx context.Context) (int64, error) {
	return s.refreshTokenRepo.Cleanup(ctx)
}

// RotateRefreshToken revokes the old token and creates a new one
func (s *RefreshTokenService) RotateRefreshToken(ctx context.Context, userID uuid.UUID, newToken string) error {
	// Revoke all existing tokens for the user
	err := s.RevokeAllForUser(ctx, userID)
	if err != nil {
		return err
	}

	// Create new token
	expiresAt := time.Now().Add(7 * 24 * time.Hour)
	rt := &model.RefreshToken{
		UserID:    userID,
		Token:     newToken,
		ExpiresAt: expiresAt,
		Revoked:   false,
	}

	return s.refreshTokenRepo.Create(ctx, rt)
}

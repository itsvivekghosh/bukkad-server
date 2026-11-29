package service

import (
	"context"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
)

// RevokeAccessEpochService manages access epoch revocation for token invalidation.
// When a user's access epoch is incremented, all tokens issued before that epoch
// are considered invalid. This provides a mechanism to force logout across all devices.
type RevokeAccessEpochService struct {
	redis *redis.Client
}

// NewRevokeAccessEpochService creates a new RevokeAccessEpochService.
func NewRevokeAccessEpochService(redisClient *redis.Client) *RevokeAccessEpochService {
	return &RevokeAccessEpochService{redis: redisClient}
}

// epochKey returns the Redis key for a user's access epoch.
func (s *RevokeAccessEpochService) epochKey(userID int64) string {
	return "identity:access_epoch:" + string(rune(userID))
}

// GetCurrentEpoch returns the current access epoch for a user.
func (s *RevokeAccessEpochService) GetCurrentEpoch(ctx context.Context, userID int64) (int64, error) {
	key := s.epochKey(userID)
	val, err := s.redis.Get(ctx, key).Int64()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return 0, nil // No epoch set = epoch 0
		}
		return 0, err
	}
	return val, nil
}

// RevokeAllTokens increments the user's access epoch, invalidating all existing tokens.
func (s *RevokeAccessEpochService) RevokeAllTokens(ctx context.Context, userID int64) (int64, error) {
	key := s.epochKey(userID)
	newEpoch, err := s.redis.Incr(ctx, key).Result()
	if err != nil {
		return 0, err
	}
	return newEpoch, nil
}

// RevokeTokensBeforeEpoch sets the user's access epoch to a specific value,
// invalidating all tokens issued before that epoch.
func (s *RevokeAccessEpochService) RevokeTokensBeforeEpoch(ctx context.Context, userID int64, epoch int64) error {
	key := s.epochKey(userID)
	// Use SET with NX to only set if current epoch is less than new epoch
	for {
		current, err := s.redis.Get(ctx, key).Int64()
		if err != nil && !errors.Is(err, redis.Nil) {
			return err
		}
		if current >= epoch {
			return nil // Already at or beyond target epoch
		}
		// Try to set the new epoch
		ok, err := s.redis.SetNX(ctx, key, epoch, 0).Result()
		if err != nil {
			return err
		}
		if ok {
			return nil
		}
		// Another goroutine set it, retry
	}
}

// IsTokenValid checks if a token's epoch matches the user's current access epoch.
// Returns true if the token is still valid (not revoked).
func (s *RevokeAccessEpochService) IsTokenValid(ctx context.Context, userID int64, tokenEpoch int64) (bool, error) {
	currentEpoch, err := s.GetCurrentEpoch(ctx, userID)
	if err != nil {
		return false, err
	}
	return tokenEpoch >= currentEpoch, nil
}

// RevokeAllTokensForUser revokes all tokens for a user and returns the new epoch.
// This is a convenience method for admin operations.
func (s *RevokeAccessEpochService) RevokeAllTokensForUser(ctx context.Context, userID int64) (int64, error) {
	return s.RevokeAllTokens(ctx, userID)
}

// CleanupExpiredEpochs removes epochs for users who haven't been active.
// This can be run periodically to clean up Redis memory.
func (s *RevokeAccessEpochService) CleanupExpiredEpochs(ctx context.Context, pattern string, maxAge time.Duration) error {
	// This is a placeholder for a more sophisticated cleanup
	// In production, you'd use SCAN with a pattern and TTL
	return nil
}
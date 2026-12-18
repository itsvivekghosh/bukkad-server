package auth

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// RefreshTokenStore manages refresh token rotation with reuse detection
type RefreshTokenStore struct {
	redis  *redis.Client
	prefix string
}

func NewRefreshTokenStore(redis *redis.Client) *RefreshTokenStore {
	return &RefreshTokenStore{
		redis:  redis,
		prefix: "refresh_token",
	}
}

// Rotate atomically rotates a refresh token: marks old as used and creates new
func (s *RefreshTokenStore) Rotate(ctx context.Context, oldTokenID string, newTokenID string, expiresAt time.Time) error {
	ttl := time.Until(expiresAt)
	if ttl <= 0 {
		return fmt.Errorf("token already expired")
	}

	// Atomic transaction: mark old as used, store new
	pipe := s.redis.Pipeline()
	// Mark old token as used with 24h TTL (for reuse detection)
	pipe.Set(ctx, s.prefix+":used:"+oldTokenID, "1", 24*time.Hour)
	// Delete old token
	pipe.Del(ctx, s.prefix+":"+oldTokenID)
	// Store new token
	pipe.Set(ctx, s.prefix+":"+newTokenID, "1", ttl)

	_, err := pipe.Exec(ctx)
	return err
}

// CheckReuse checks if a token has been used before (reuse attack detection)
func (s *RefreshTokenStore) CheckReuse(ctx context.Context, tokenID string) (bool, error) {
	exists, err := s.redis.Exists(ctx, s.prefix+":used:"+tokenID).Result()
	return exists > 0, err
}

// MarkUsed marks a token as used (for reuse detection)
func (s *RefreshTokenStore) MarkUsed(ctx context.Context, tokenID string) error {
	return s.redis.Set(ctx, s.prefix+":used:"+tokenID, "1", 24*time.Hour).Err()
}

// IsValid checks if a refresh token is valid (exists and not used)
func (s *RefreshTokenStore) IsValid(ctx context.Context, tokenID string) (bool, error) {
	// Check if token exists
	exists, err := s.redis.Exists(ctx, s.prefix+":"+tokenID).Result()
	if err != nil {
		return false, err
	}
	if exists == 0 {
		return false, nil
	}

	// Check if token was used (reuse)
	used, err := s.CheckReuse(ctx, tokenID)
	if err != nil {
		return false, err
	}
	if used {
		return false, fmt.Errorf("token reuse detected")
	}

	return true, nil
}

// Revoke removes a refresh token
func (s *RefreshTokenStore) Revoke(ctx context.Context, tokenID string) error {
	return s.redis.Del(ctx, s.prefix+":"+tokenID).Err()
}

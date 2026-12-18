package auth

import (
	"context"
	"time"

	"github.com/bhukkad/platform/cache"
	"github.com/redis/go-redis/v9"
)

type denylistRedis interface {
	Set(ctx context.Context, key string, value interface{}, expiration time.Duration) *redis.StatusCmd
	Exists(ctx context.Context, keys ...string) *redis.IntCmd
	TTL(ctx context.Context, key string) *redis.DurationCmd
	Del(ctx context.Context, keys ...string) *redis.IntCmd
	Scan(ctx context.Context, cursor uint64, match string, count int64) *redis.ScanCmd
}

// TokenDenylist provides token revocation via Redis with local cache fallback
type TokenDenylist struct {
	redis  denylistRedis
	prefix string
	local  *cache.LocalCache
}

func NewTokenDenylist(redis *redis.Client) *TokenDenylist {
	return &TokenDenylist{
		redis:  redis,
		prefix: "denylist:token",
		local:  cache.NewLocalCache(10000, time.Minute, nil),
	}
}

// Add adds a token ID to the denylist with expiration
func (d *TokenDenylist) Add(ctx context.Context, tokenID string, expiresAt time.Time) error {
	ttl := time.Until(expiresAt)
	if ttl <= 0 {
		return nil
	}

	// Add to Redis
	if err := d.redis.Set(ctx, d.prefix+":"+tokenID, "1", ttl).Err(); err != nil {
		return err
	}

	// Add to local cache for fast checks
	d.local.Set(tokenID, true, ttl)
	return nil
}

// IsDenied checks if a token is denied (revoked)
func (d *TokenDenylist) IsDenied(ctx context.Context, tokenID string) (bool, error) {
	// Check local cache first
	if denied, ok := d.local.Get(tokenID); ok && denied.(bool) {
		return true, nil
	}

	// Check Redis
	exists, err := d.redis.Exists(ctx, d.prefix+":"+tokenID).Result()
	if err != nil {
		return false, err
	}

	denied := exists > 0
	if denied {
		// Cache in local for future fast checks
		ttl, _ := d.redis.TTL(ctx, d.prefix+":"+tokenID).Result()
		if ttl > 0 {
			d.local.Set(tokenID, true, ttl)
		}
	}

	return denied, nil
}

// Remove removes a token from the denylist (useful for testing/admin)
func (d *TokenDenylist) Remove(ctx context.Context, tokenID string) error {
	d.local.Delete(tokenID)
	return d.redis.Del(ctx, d.prefix+":"+tokenID).Err()
}

// Clear clears all entries (useful for testing)
func (d *TokenDenylist) Clear(ctx context.Context) error {
	pattern := d.prefix + ":*"
	var cursor uint64
	for {
		keys, nextCursor, err := d.redis.Scan(ctx, cursor, pattern, 100).Result()
		if err != nil {
			return err
		}
		if len(keys) > 0 {
			d.redis.Del(ctx, keys...)
		}
		cursor = nextCursor
		if cursor == 0 {
			break
		}
	}
	return nil
}

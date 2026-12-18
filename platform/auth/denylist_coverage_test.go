package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/bhukkad/platform/cache"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type denylistRedisMock struct {
	setErr       error
	existsValue  int64
	existsErr    error
	ttl          time.Duration
	delErr       error
	scanKeys     []string
	scanCursor   uint64
	scanErr      error
	scanCalls    int
	deletedKeys  []string
	existsCalled int
}

func (m *denylistRedisMock) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) *redis.StatusCmd {
	cmd := redis.NewStatusCmd(ctx)
	if m.setErr != nil {
		cmd.SetErr(m.setErr)
	} else {
		cmd.SetVal("OK")
	}
	return cmd
}

func (m *denylistRedisMock) Exists(ctx context.Context, keys ...string) *redis.IntCmd {
	m.existsCalled++
	cmd := redis.NewIntCmd(ctx)
	if m.existsErr != nil {
		cmd.SetErr(m.existsErr)
	} else {
		cmd.SetVal(m.existsValue)
	}
	return cmd
}

func (m *denylistRedisMock) TTL(ctx context.Context, key string) *redis.DurationCmd {
	cmd := redis.NewDurationCmd(ctx, time.Second)
	cmd.SetVal(m.ttl)
	return cmd
}

func (m *denylistRedisMock) Del(ctx context.Context, keys ...string) *redis.IntCmd {
	m.deletedKeys = append(m.deletedKeys, keys...)
	cmd := redis.NewIntCmd(ctx)
	if m.delErr != nil {
		cmd.SetErr(m.delErr)
	} else {
		cmd.SetVal(int64(len(keys)))
	}
	return cmd
}

func (m *denylistRedisMock) Scan(ctx context.Context, cursor uint64, match string, count int64) *redis.ScanCmd {
	m.scanCalls++
	cmd := redis.NewScanCmd(ctx, nil)
	if m.scanErr != nil {
		cmd.SetErr(m.scanErr)
		return cmd
	}
	if m.scanCalls == 1 {
		cmd.SetVal(m.scanKeys, m.scanCursor)
	} else {
		cmd.SetVal(nil, 0)
	}
	return cmd
}

func newTestDenylist(client denylistRedis) *TokenDenylist {
	return &TokenDenylist{
		redis:  client,
		prefix: "denylist:token",
		local:  newLocalDenylistCache(),
	}
}

func newLocalDenylistCache() *cache.LocalCache {
	return cache.NewLocalCache(100, time.Minute, nil)
}

func TestTokenDenylistAdd(t *testing.T) {
	ctx := context.Background()

	t.Run("expired is ignored", func(t *testing.T) {
		client := &denylistRedisMock{}
		denylist := newTestDenylist(client)
		require.NoError(t, denylist.Add(ctx, "expired", time.Now().Add(-time.Second)))
		assert.Zero(t, client.existsCalled)
	})

	t.Run("redis error", func(t *testing.T) {
		client := &denylistRedisMock{setErr: assert.AnError}
		denylist := newTestDenylist(client)
		require.Error(t, denylist.Add(ctx, "token", time.Now().Add(time.Minute)))
	})

	t.Run("success caches locally", func(t *testing.T) {
		client := &denylistRedisMock{}
		denylist := newTestDenylist(client)
		require.NoError(t, denylist.Add(ctx, "token", time.Now().Add(time.Minute)))
		denied, err := denylist.IsDenied(ctx, "token")
		require.NoError(t, err)
		assert.True(t, denied)
		assert.Zero(t, client.existsCalled)
	})
}

func TestTokenDenylistIsDenied(t *testing.T) {
	ctx := context.Background()

	t.Run("redis error", func(t *testing.T) {
		client := &denylistRedisMock{existsErr: assert.AnError}
		denylist := newTestDenylist(client)
		denied, err := denylist.IsDenied(ctx, "token")
		require.Error(t, err)
		assert.False(t, denied)
	})

	t.Run("not denied", func(t *testing.T) {
		client := &denylistRedisMock{existsValue: 0}
		denylist := newTestDenylist(client)
		denied, err := denylist.IsDenied(ctx, "token")
		require.NoError(t, err)
		assert.False(t, denied)
	})

	t.Run("denied without positive ttl", func(t *testing.T) {
		client := &denylistRedisMock{existsValue: 1, ttl: -1}
		denylist := newTestDenylist(client)
		denied, err := denylist.IsDenied(ctx, "token")
		require.NoError(t, err)
		assert.True(t, denied)
	})

	t.Run("denied and cached", func(t *testing.T) {
		client := &denylistRedisMock{existsValue: 1, ttl: time.Minute}
		denylist := newTestDenylist(client)
		denied, err := denylist.IsDenied(ctx, "token")
		require.NoError(t, err)
		assert.True(t, denied)
		denied, err = denylist.IsDenied(ctx, "token")
		require.NoError(t, err)
		assert.True(t, denied)
		assert.Equal(t, 1, client.existsCalled)
	})
}

func TestTokenDenylistRemove(t *testing.T) {
	ctx := context.Background()
	client := &denylistRedisMock{delErr: assert.AnError}
	denylist := newTestDenylist(client)
	require.Error(t, denylist.Remove(ctx, "token"))
	assert.Equal(t, []string{"denylist:token:token"}, client.deletedKeys)
}

func TestTokenDenylistClear(t *testing.T) {
	ctx := context.Background()

	t.Run("scan error", func(t *testing.T) {
		client := &denylistRedisMock{scanErr: errors.New("scan failed")}
		denylist := newTestDenylist(client)
		require.Error(t, denylist.Clear(ctx))
	})

	t.Run("deletes all pages", func(t *testing.T) {
		client := &denylistRedisMock{scanKeys: []string{"denylist:token:a", "denylist:token:b"}, scanCursor: 42}
		denylist := newTestDenylist(client)
		require.NoError(t, denylist.Clear(ctx))
		assert.Equal(t, 2, client.scanCalls)
		assert.Equal(t, []string{"denylist:token:a", "denylist:token:b"}, client.deletedKeys)
	})
}

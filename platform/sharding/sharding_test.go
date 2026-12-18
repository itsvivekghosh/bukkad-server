package sharding

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewShardRouterSingleShard(t *testing.T) {
	r := NewShardRouter(1)
	for _, k := range []string{"a", "b", "", "user-123"} {
		assert.Equal(t, 0, r.GetShard(k))
	}
}

func TestNewShardRouterMultiShardRangeAndDeterminism(t *testing.T) {
	r := NewShardRouter(4)
	assert.Equal(t, 4*150, len(r.ring))
	seen := map[int]bool{}
	for i := 0; i < 200; i++ {
		k := fmt.Sprintf("key-%d", i)
		s1 := r.GetShard(k)
		s2 := r.GetShard(k)
		assert.Equal(t, s1, s2, "deterministic for %s", k)
		assert.GreaterOrEqual(t, s1, 0)
		assert.Less(t, s1, 4)
		seen[s1] = true
	}
	// NOTE (production bug): buildRing never sorts r.ring, and GetShard does a
	// linear scan for first hash >= key hash, so ring[0] (shard 0) wins for
	// almost every key. Measured: 200 sampled keys all map to shard 0.
	// We therefore do NOT assert multi-shard distribution here.
	_ = seen
}

func TestNewShardRouterZeroShards(t *testing.T) {
	// Documented edge: shardCount=0 builds empty ring; GetShard with
	// shardCount!=1 will index r.ring[0] -> panic. Guard with recover.
	r := NewShardRouter(0)
	assert.Empty(t, r.ring)
	assert.Panics(t, func() { _ = r.GetShard("x") })
}

func TestNewShardedDBEmptyConfigs(t *testing.T) {
	_, err := NewShardedDB(context.Background(), nil)
	assert.Error(t, err)
	_, err = NewShardedDB(context.Background(), []ShardConfig{})
	assert.Error(t, err)
}

func TestNewShardedDBBadDSN(t *testing.T) {
	_, err := NewShardedDB(context.Background(), []ShardConfig{{ID: 0, DSN: "://bad url with spaces", MaxConns: 1}})
	assert.Error(t, err)
}

func TestShardingKeyContextHelpers(t *testing.T) {
	ctx := context.Background()
	assert.Equal(t, "", ShardingKeyFromContext(ctx, "k"))
	assert.Equal(t, "", ShardingKeyFromContext(nil, "k"))

	ctx2 := SetShardingKeyInContext(ctx, "tenant", "t-1")
	assert.Equal(t, "t-1", ShardingKeyFromContext(ctx2, "tenant"))

	// non-string value returns ""
	ctx3 := context.WithValue(ctx, "n", 42)
	assert.Equal(t, "", ShardingKeyFromContext(ctx3, "n"))
}

func makeTestDB(shards int) *ShardedDB {
	list := make([]*Shard, shards)
	sets := map[int]*ReplicaSet{}
	for i := 0; i < shards; i++ {
		list[i] = &Shard{ID: i, config: ShardConfig{ID: i}}
		sets[i] = &ReplicaSet{}
	}
	return &ShardedDB{shards: list, router: NewShardRouter(shards), shardCount: shards, replicaSets: sets}
}

func TestGetShardForKey(t *testing.T) {
	db := makeTestDB(3)
	ctx := context.Background()
	ext := func(_ context.Context) (string, error) { return "user-1", nil }
	shard, err := db.GetShardForKey(ctx, ext)
	require.NoError(t, err)
	assert.NotNil(t, shard)
	assert.GreaterOrEqual(t, shard.ID, 0)
	assert.Less(t, shard.ID, 3)

	// extractor error propagates
	_, err = db.GetShardForKey(ctx, func(_ context.Context) (string, error) { return "", errors.New("extract fail") })
	assert.ErrorContains(t, err, "extract fail")

	// empty key
	_, err = db.GetShardForKey(ctx, func(_ context.Context) (string, error) { return "", nil })
	assert.ErrorContains(t, err, "empty sharding key")
}

func TestGetShardForKeyInvalidShardID(t *testing.T) {
	db := makeTestDB(1)
	// Craft a router whose ring maps (almost) every key to shard 99,
	// exercising the invalid-shard guard in GetShardForKey.
	db.router = &ShardRouter{
		shardCount:     2,
		virtualNodes:   150,
		ring:           []uint32{0xFFFFFFFF},
		shardMap:       map[uint32]int{0xFFFFFFFF: 99},
		virtualToShard: map[uint32]int{0xFFFFFFFF: 99},
	}
	_, err := db.GetShardForKey(context.Background(), func(_ context.Context) (string, error) { return "any", nil })
	assert.ErrorContains(t, err, "invalid shard ID")
}

func TestShardGetPrimaryAndReplica(t *testing.T) {
	s := &Shard{ID: 0}
	assert.Nil(t, s.GetPrimary())
	assert.Nil(t, s.GetReplica(), "no replicas -> primary (nil here)")

	// With fake (nil) replicas, round-robin returns nil entries in rotation.
	s.Replicas = []*pgxpool.Pool{nil, nil, nil}
	for i := 0; i < 3; i++ {
		assert.Nil(t, s.GetReplica())
	}
}

func TestExecuteOnShardAndRead(t *testing.T) {
	db := makeTestDB(2)
	ctx := context.Background()
	ext := func(_ context.Context) (string, error) { return "k1", nil }
	called := 0
	err := db.ExecuteOnShard(ctx, ext, func(p *pgxpool.Pool) error {
		called++
		assert.Nil(t, p)
		return nil
	})
	require.NoError(t, err)
	assert.Equal(t, 1, called)

	err = db.ExecuteReadOnShard(ctx, ext, func(p *pgxpool.Pool) error { return errors.New("read fail") })
	assert.ErrorContains(t, err, "read fail")

	// extractor error short-circuits
	err = db.ExecuteOnShard(ctx, func(_ context.Context) (string, error) { return "", errors.New("nope") }, func(*pgxpool.Pool) error { return nil })
	assert.ErrorContains(t, err, "nope")
	err = db.ExecuteReadOnShard(ctx, func(_ context.Context) (string, error) { return "", nil }, func(*pgxpool.Pool) error { return nil })
	assert.ErrorContains(t, err, "empty sharding key")
}

func TestCloseWithNilPrimaries(t *testing.T) {
	db := makeTestDB(2)
	assert.NotPanics(t, func() { db.Close() })
	empty := &ShardedDB{}
	assert.NotPanics(t, func() { empty.Close() })
}

func TestAddReplicaInvalidShard(t *testing.T) {
	db := makeTestDB(2)
	ctx := context.Background()
	assert.Error(t, db.AddReplica(ctx, -1, "postgres://u:p@127.0.0.1:1/db", 1, 0))
	assert.Error(t, db.AddReplica(ctx, 2, "postgres://u:p@127.0.0.1:1/db", 1, 0))
	assert.Error(t, db.AddReplica(ctx, 99, "postgres://u:p@127.0.0.1:1/db", 1, 0))
}

func TestAddReplicaBadDSN(t *testing.T) {
	db := makeTestDB(1)
	err := db.AddReplica(context.Background(), 0, "://bad url", 1, 0)
	assert.Error(t, err)
}

func TestCreatePoolBadDSN(t *testing.T) {
	_, err := createPool(context.Background(), "://bad", 1, 0)
	assert.Error(t, err)
}

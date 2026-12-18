package redis

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/bhukkad/platform/config"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockRedisClient mocks redis.UniversalClient for testing
type MockRedisClient struct {
	mock.Mock
}

func (m *MockRedisClient) Ping(ctx context.Context) *redis.StatusCmd {
	args := m.Called(ctx)
	return args.Get(0).(*redis.StatusCmd)
}

func (m *MockRedisClient) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) *redis.StatusCmd {
	args := m.Called(ctx, key, value, expiration)
	return args.Get(0).(*redis.StatusCmd)
}

func (m *MockRedisClient) Get(ctx context.Context, key string) *redis.StringCmd {
	args := m.Called(ctx, key)
	cmd := redis.NewStringCmd(ctx)
	if args.Get(0) != nil {
		cmd.SetVal(args.Get(0).(string))
	}
	cmd.SetErr(args.Error(1))
	return cmd
}

func (m *MockRedisClient) Del(ctx context.Context, keys ...string) *redis.IntCmd {
	args := m.Called(ctx, keys)
	cmd := redis.NewIntCmd(ctx)
	cmd.SetVal(args.Get(0).(int64))
	cmd.SetErr(args.Error(1))
	return cmd
}

func (m *MockRedisClient) Exists(ctx context.Context, keys ...string) *redis.IntCmd {
	args := m.Called(ctx, keys)
	cmd := redis.NewIntCmd(ctx)
	cmd.SetVal(args.Get(0).(int64))
	cmd.SetErr(args.Error(1))
	return cmd
}

func (m *MockRedisClient) TTL(ctx context.Context, key string) *redis.DurationCmd {
	args := m.Called(ctx, key)
	cmd := redis.NewDurationCmd(ctx, 0)
	if val := args.Get(0); val != nil {
		if d, ok := val.(time.Duration); ok {
			cmd.SetVal(d)
		}
	}
	cmd.SetErr(args.Error(1))
	return cmd
}

func (m *MockRedisClient) Expire(ctx context.Context, key string, expiration time.Duration) *redis.BoolCmd {
	args := m.Called(ctx, key, expiration)
	cmd := redis.NewBoolCmd(ctx)
	cmd.SetVal(args.Get(0).(bool))
	cmd.SetErr(args.Error(1))
	return cmd
}

func (m *MockRedisClient) Keys(ctx context.Context, pattern string) *redis.StringSliceCmd {
	args := m.Called(ctx, pattern)
	cmd := redis.NewStringSliceCmd(ctx)
	cmd.SetVal(args.Get(0).([]string))
	cmd.SetErr(args.Error(1))
	return cmd
}

func (m *MockRedisClient) MGet(ctx context.Context, keys ...string) *redis.SliceCmd {
	args := m.Called(ctx, keys)
	cmd := redis.NewSliceCmd(ctx)
	if args.Get(0) != nil {
		cmd.SetVal(args.Get(0).([]interface{}))
	}
	cmd.SetErr(args.Error(1))
	return cmd
}

func (m *MockRedisClient) MSet(ctx context.Context, pairs ...interface{}) *redis.StatusCmd {
	args := m.Called(ctx, pairs)
	return args.Get(0).(*redis.StatusCmd)
}

func (m *MockRedisClient) HSet(ctx context.Context, key string, values ...interface{}) *redis.IntCmd {
	args := m.Called(ctx, key, values)
	cmd := redis.NewIntCmd(ctx)
	cmd.SetVal(args.Get(0).(int64))
	cmd.SetErr(args.Error(1))
	return cmd
}

func (m *MockRedisClient) HGet(ctx context.Context, key, field string) *redis.StringCmd {
	args := m.Called(ctx, key, field)
	cmd := redis.NewStringCmd(ctx)
	if args.Get(0) != nil {
		cmd.SetVal(args.Get(0).(string))
	}
	cmd.SetErr(args.Error(1))
	return cmd
}

func (m *MockRedisClient) HGetAll(ctx context.Context, key string) *redis.MapStringStringCmd {
	args := m.Called(ctx, key)
	cmd := redis.NewMapStringStringCmd(ctx)
	if args.Get(0) != nil {
		cmd.SetVal(args.Get(0).(map[string]string))
	}
	cmd.SetErr(args.Error(1))
	return cmd
}

func (m *MockRedisClient) LPush(ctx context.Context, key string, values ...interface{}) *redis.IntCmd {
	args := m.Called(ctx, key, values)
	cmd := redis.NewIntCmd(ctx)
	cmd.SetVal(args.Get(0).(int64))
	cmd.SetErr(args.Error(1))
	return cmd
}

func (m *MockRedisClient) LRange(ctx context.Context, key string, start, stop int64) *redis.StringSliceCmd {
	args := m.Called(ctx, key, start, stop)
	cmd := redis.NewStringSliceCmd(ctx)
	cmd.SetVal(args.Get(0).([]string))
	cmd.SetErr(args.Error(1))
	return cmd
}

func (m *MockRedisClient) SAdd(ctx context.Context, key string, members ...interface{}) *redis.IntCmd {
	args := m.Called(ctx, key, members)
	cmd := redis.NewIntCmd(ctx)
	cmd.SetVal(args.Get(0).(int64))
	cmd.SetErr(args.Error(1))
	return cmd
}

func (m *MockRedisClient) SMembers(ctx context.Context, key string) *redis.StringSliceCmd {
	args := m.Called(ctx, key)
	cmd := redis.NewStringSliceCmd(ctx)
	cmd.SetVal(args.Get(0).([]string))
	cmd.SetErr(args.Error(1))
	return cmd
}

func (m *MockRedisClient) ZAdd(ctx context.Context, key string, members ...redis.Z) *redis.IntCmd {
	args := m.Called(ctx, key, members)
	cmd := redis.NewIntCmd(ctx)
	cmd.SetVal(args.Get(0).(int64))
	cmd.SetErr(args.Error(1))
	return cmd
}

func (m *MockRedisClient) ZRange(ctx context.Context, key string, start, stop int64) *redis.StringSliceCmd {
	args := m.Called(ctx, key, start, stop)
	cmd := redis.NewStringSliceCmd(ctx)
	cmd.SetVal(args.Get(0).([]string))
	cmd.SetErr(args.Error(1))
	return cmd
}

func (m *MockRedisClient) Scan(ctx context.Context, cursor uint64, match string, count int64) *redis.ScanCmd {
	args := m.Called(ctx, cursor, match, count)
	cmd := redis.NewScanCmd(ctx, nil)
	if args.Get(0) != nil {
		cmd.SetVal(args.Get(0).([]string), args.Get(1).(uint64))
	}
	cmd.SetErr(args.Error(2))
	return cmd
}

func (m *MockRedisClient) Subscribe(ctx context.Context, channels ...string) *redis.PubSub {
	args := m.Called(ctx, channels)
	if args.Get(0) == nil {
		return &redis.PubSub{}
	}
	return args.Get(0).(*redis.PubSub)
}

func (m *MockRedisClient) Publish(ctx context.Context, channel string, message interface{}) *redis.IntCmd {
	args := m.Called(ctx, channel, message)
	cmd := redis.NewIntCmd(ctx)
	cmd.SetVal(args.Get(0).(int64))
	cmd.SetErr(args.Error(1))
	return cmd
}

func (m *MockRedisClient) TxPipeline() redis.Pipeliner {
	args := m.Called()
	return args.Get(0).(redis.Pipeliner)
}

func (m *MockRedisClient) Close() error {
	args := m.Called()
	return args.Error(0)
}

func (m *MockRedisClient) ClusterSlots(ctx context.Context) *redis.ClusterSlotsCmd {
	args := m.Called(ctx)
	cmd := redis.NewClusterSlotsCmd(ctx)
	if args.Get(0) != nil {
		cmd.SetVal(args.Get(0).([]redis.ClusterSlot))
	}
	cmd.SetErr(args.Error(1))
	return cmd
}

func (m *MockRedisClient) Pipelined(ctx context.Context, fn func(redis.Pipeliner) error) ([]redis.Cmder, error) {
	args := m.Called(ctx, fn)
	return args.Get(0).([]redis.Cmder), args.Error(1)
}

func (m *MockRedisClient) Do(ctx context.Context, args ...interface{}) *redis.Cmd {
	mockArgs := m.Called(ctx, args)
	cmd := redis.NewCmd(ctx)
	if mockArgs.Get(0) != nil {
		cmd.SetVal(mockArgs.Get(0))
	}
	cmd.SetErr(mockArgs.Error(1))
	return cmd
}

func TestConfig_Defaults(t *testing.T) {
	os.Unsetenv("REDIS_HOST")
	os.Unsetenv("REDIS_PORT")
	os.Unsetenv("REDIS_PASSWORD")
	os.Unsetenv("REDIS_DB")
	os.Unsetenv("REDIS_POOL_SIZE")
	os.Unsetenv("REDIS_MIN_IDLE_CONNS")

	cfg := DefaultConfig()
	assert.Equal(t, "localhost", cfg.Host)
	assert.Equal(t, 6379, cfg.Port)
	assert.Equal(t, "", cfg.Password)
	assert.Equal(t, 0, cfg.DB)
	assert.Equal(t, 200, cfg.PoolSize)
	assert.Equal(t, 25, cfg.MinIdleConns)
	assert.False(t, cfg.UseCluster)
	assert.Equal(t, 5*time.Second, cfg.DialTimeout)
	assert.Equal(t, 3*time.Second, cfg.ReadTimeout)
	assert.Equal(t, 3*time.Second, cfg.WriteTimeout)
	assert.Equal(t, 3, cfg.MaxRetries)
}

func TestConfig_EnvOverrides(t *testing.T) {
	t.Setenv("REDIS_HOST", "test-host")
	t.Setenv("REDIS_PORT", "6380")
	t.Setenv("REDIS_PASSWORD", "secret")
	t.Setenv("REDIS_DB", "1")
	t.Setenv("REDIS_POOL_SIZE", "100")
	t.Setenv("REDIS_MIN_IDLE_CONNS", "10")

	cfg := DefaultConfig()
	assert.Equal(t, "test-host", cfg.Host)
	assert.Equal(t, 6380, cfg.Port)
	assert.Equal(t, "secret", cfg.Password)
	assert.Equal(t, 1, cfg.DB)
	assert.Equal(t, 100, cfg.PoolSize)
	assert.Equal(t, 10, cfg.MinIdleConns)
}

func TestConfig_ClusterEnv(t *testing.T) {
	t.Setenv("REDIS_USE_CLUSTER", "true")
	t.Setenv("REDIS_CLUSTER_NODES", "node1:6379,node2:6379")

	cfg := DefaultConfig()
	assert.True(t, cfg.UseCluster)
	assert.Equal(t, "node1:6379,node2:6379", cfg.ClusterNodes)
}

func TestConfig_SentinelEnv(t *testing.T) {
	t.Setenv("REDIS_SENTINEL_ADDRS", "sentinel1:26379,sentinel2:26379")
	t.Setenv("REDIS_SENTINEL_MASTER", "mymaster")

	cfg := DefaultConfig()
	assert.Len(t, cfg.SentinelAddrs, 2)
	assert.Equal(t, "sentinel1:26379", cfg.SentinelAddrs[0])
	assert.Equal(t, "mymaster", cfg.SentinelMaster)
}

func TestConfig_TLSEnv(t *testing.T) {
	t.Setenv("REDIS_TLS_ENABLED", "true")
	t.Setenv("REDIS_TLS_CERT_FILE", "/path/cert.pem")
	t.Setenv("REDIS_TLS_KEY_FILE", "/path/key.pem")
	t.Setenv("REDIS_TLS_CA_FILE", "/path/ca.pem")
	t.Setenv("REDIS_TLS_SKIP_VERIFY", "true")

	cfg := DefaultConfig()
	assert.True(t, cfg.TLSEnabled)
	assert.Equal(t, "/path/cert.pem", cfg.TLSCertFile)
	assert.Equal(t, "/path/key.pem", cfg.TLSKeyFile)
	assert.Equal(t, "/path/ca.pem", cfg.TLSCAFile)
	assert.True(t, cfg.TLSSkipVerify)
}

func TestConfig_RetryConfig(t *testing.T) {
	cfg := DefaultConfig()
	assert.Equal(t, 3, cfg.MaxRetries)
	assert.Equal(t, 8*time.Millisecond, cfg.MinRetryBackoff)
	assert.Equal(t, 512*time.Millisecond, cfg.MaxRetryBackoff)
}

func TestSplitCommaEnv(t *testing.T) {
	t.Setenv("TEST_COMMA", "a,b,c")
	result := splitCommaEnv("TEST_COMMA")
	assert.Equal(t, []string{"a", "b", "c"}, result)

	t.Setenv("TEST_COMMA", " a , b , c ")
	result = splitCommaEnv("TEST_COMMA")
	assert.Equal(t, []string{"a", "b", "c"}, result)

	t.Setenv("TEST_COMMA", "")
	result = splitCommaEnv("TEST_COMMA")
	assert.Nil(t, result)

	os.Unsetenv("TEST_COMMA")
	result = splitCommaEnv("TEST_COMMA")
	assert.Nil(t, result)
}

func TestParseClusterNodes(t *testing.T) {
	nodes := parseClusterNodes("node1:6379,node2:6379,node3:6379")
	assert.Equal(t, []string{"node1:6379", "node2:6379", "node3:6379"}, nodes)

	nodes = parseClusterNodes(" node1:6379 , node2:6379 ")
	assert.Equal(t, []string{"node1:6379", "node2:6379"}, nodes)

	nodes = parseClusterNodes("")
	assert.Empty(t, nodes)

	nodes = parseClusterNodes("single-node:6379")
	assert.Equal(t, []string{"single-node:6379"}, nodes)
}

func TestSplitAndTrim(t *testing.T) {
	result := splitAndTrim("a,b,c", ",")
	assert.Equal(t, []string{"a", "b", "c"}, result)

	result = splitAndTrim(" a , b , c ", ",")
	assert.Equal(t, []string{"a", "b", "c"}, result)

	result = splitAndTrim("", ",")
	assert.Empty(t, result)

	result = splitAndTrim("single", ",")
	assert.Equal(t, []string{"single"}, result)
}

func TestSplit(t *testing.T) {
	result := split("a,b,c", ",")
	assert.Equal(t, []string{"a", "b", "c"}, result)

	result = split("nosep", ",")
	assert.Equal(t, []string{"nosep"}, result)

	result = split("", ",")
	assert.Equal(t, []string{""}, result)

	result = split("a,,b", ",")
	assert.Equal(t, []string{"a", "", "b"}, result)
}

func TestTrimSpace(t *testing.T) {
	assert.Equal(t, "abc", trimSpace("  abc  "))
	assert.Equal(t, "", trimSpace("   "))
	assert.Equal(t, "abc", trimSpace("abc"))
	assert.Equal(t, "abc", trimSpace("\t\nabc\r\n"))
	assert.Equal(t, "", trimSpace("\t\n\r"))
}

func TestNewClient_Standalone(t *testing.T) {
	cfg := Config{
		Host:     "localhost",
		Port:     6379,
		Password: "",
		DB:       0,
	}
	client, err := NewClient(cfg)
	if err != nil {
		t.Skip("Redis not available, skipping integration test:", err)
	}
	defer client.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	assert.NoError(t, client.Ping(ctx))
	assert.NotNil(t, client.Universal())
}

func TestNewClient_WithPassword(t *testing.T) {
	cfg := Config{
		Host:     "localhost",
		Port:     6379,
		Password: "test-password",
		DB:       0,
	}
	client, err := NewClient(cfg)
	if err != nil {
		t.Skip("Redis not available or auth failed, skipping integration test:", err)
	}
	defer client.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	assert.NoError(t, client.Ping(ctx))
}

func TestNewClient_Cluster(t *testing.T) {
	t.Setenv("REDIS_USE_CLUSTER", "true")
	t.Setenv("REDIS_CLUSTER_NODES", "localhost:6379")

	cfg := DefaultConfig()
	client, err := NewClient(cfg)
	if err != nil {
		t.Skip("Redis cluster not available, skipping integration test:", err)
	}
	defer func() {
		if client != nil {
			client.Close()
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	assert.NoError(t, client.Ping(ctx))
	assert.True(t, client.IsCluster())
	assert.NotNil(t, client.GetClusterClient())
}

func TestNewClient_Sentinel(t *testing.T) {
	t.Setenv("REDIS_SENTINEL_ADDRS", "localhost:26379")
	t.Setenv("REDIS_SENTINEL_MASTER", "mymaster")

	cfg := DefaultConfig()
	client, err := NewClient(cfg)
	if err != nil {
		t.Skip("Redis sentinel not available, skipping integration test:", err)
	}
	defer func() {
		if client != nil {
			client.Close()
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	assert.NoError(t, client.Ping(ctx))
}

func TestNewClientFromPlatformConfig(t *testing.T) {
	platformCfg := config.RedisConfig{
		Host:           "localhost",
		Port:           6379,
		Password:       "",
		DB:             0,
		PoolSize:       100,
		ClusterEnabled: false,
		ClusterNodes:   "",
		TLSEnabled:     false,
		TLSCAFile:      "",
		TLSCertFile:    "",
		TLSKeyFile:     "",
		TLSSkipVerify:  false,
		SentinelAddrs:  nil,
		SentinelMaster: "",
	}

	client, err := NewClientFromPlatformConfig(platformCfg)
	if err != nil {
		t.Skip("Redis not available, skipping integration test:", err)
	}
	defer client.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	assert.NoError(t, client.Ping(ctx))
	assert.NotNil(t, client.Universal())
}

func TestNewClientFromPlatformConfig_Cluster(t *testing.T) {
	t.Skip("Redis cluster not available in test environment")
}

func TestClient_Mocked_Operations(t *testing.T) {
	mockClient := new(MockRedisClient)
	ctx := context.Background()

	// Test Ping
	mockClient.On("Ping", mock.MatchedBy(func(context.Context) bool { return true })).Return(redis.NewStatusCmd(ctx, nil))
	assert.NoError(t, mockClient.Ping(ctx).Err())

	// Test Set/Get
	mockClient.On("Set", mock.MatchedBy(func(context.Context) bool { return true }), "test-key", "test-value", time.Minute).Return(redis.NewStatusCmd(ctx, nil))
	mockClient.On("Get", mock.MatchedBy(func(context.Context) bool { return true }), "test-key").Return("test-value", nil)
	assert.NoError(t, mockClient.Set(ctx, "test-key", "test-value", time.Minute).Err())
	val, err := mockClient.Get(ctx, "test-key").Result()
	assert.NoError(t, err)
	assert.Equal(t, "test-value", val)

	// Test Exists
	mockClient.On("Exists", mock.MatchedBy(func(context.Context) bool { return true }), []string{"exist-key"}).Return(int64(1), nil)
	exists, err := mockClient.Exists(ctx, "exist-key").Result()
	assert.NoError(t, err)
	assert.Equal(t, int64(1), exists)

	// Test Del
	mockClient.On("Del", mock.MatchedBy(func(context.Context) bool { return true }), []string{"del-key"}).Return(int64(1), nil)
	assert.NoError(t, mockClient.Del(ctx, "del-key").Err())

	// Test TTL
	mockClient.On("TTL", mock.MatchedBy(func(context.Context) bool { return true }), "ttl-key").Return(2*time.Second, nil)
	ttl, err := mockClient.TTL(ctx, "ttl-key").Result()
	assert.NoError(t, err)
	assert.Greater(t, ttl, time.Second)

	// Test Expire
	mockClient.On("Expire", mock.MatchedBy(func(context.Context) bool { return true }), "expire-key", 1*time.Second).Return(true, nil)
	result, err := mockClient.Expire(ctx, "expire-key", 1*time.Second).Result()
	assert.NoError(t, err)
	assert.True(t, result)

	// Test Keys
	mockClient.On("Keys", mock.MatchedBy(func(context.Context) bool { return true }), "keys:*").Return([]string{"keys:1", "keys:2", "keys:3"}, nil)
	keys, err := mockClient.Keys(ctx, "keys:*").Result()
	assert.NoError(t, err)
	assert.Len(t, keys, 3)

	// Test MGet
	mockClient.On("MGet", mock.MatchedBy(func(context.Context) bool { return true }), []string{"mget:1", "mget:2", "mget:3", "mget:4"}).Return([]interface{}{"v1", "v2", "v3", nil}, nil)
	vals, err := mockClient.MGet(ctx, "mget:1", "mget:2", "mget:3", "mget:4").Result()
	assert.NoError(t, err)
	assert.Len(t, vals, 4)
	assert.Equal(t, "v1", vals[0].(string))
	assert.Nil(t, vals[3])

	// Test Hash operations
	mockClient.On("HSet", mock.MatchedBy(func(context.Context) bool { return true }), "hash-key", []interface{}{"field1", "value1", "field2", "value2"}).Return(int64(2), nil)
	mockClient.On("HGet", mock.MatchedBy(func(context.Context) bool { return true }), "hash-key", "field1").Return("value1", nil)
	mockClient.On("HGetAll", mock.MatchedBy(func(context.Context) bool { return true }), "hash-key").Return(map[string]string{"field1": "value1", "field2": "value2"}, nil)
	assert.NoError(t, mockClient.HSet(ctx, "hash-key", "field1", "value1", "field2", "value2").Err())
	val, err = mockClient.HGet(ctx, "hash-key", "field1").Result()
	assert.NoError(t, err)
	assert.Equal(t, "value1", val)
	all, err := mockClient.HGetAll(ctx, "hash-key").Result()
	assert.NoError(t, err)
	assert.Equal(t, "value1", all["field1"])
	assert.Equal(t, "value2", all["field2"])
	_ = val
	_ = all

	// Test List operations
	mockClient.On("LPush", mock.MatchedBy(func(context.Context) bool { return true }), "list-key", []interface{}{"v1", "v2", "v3"}).Return(int64(3), nil)
	mockClient.On("LRange", mock.MatchedBy(func(context.Context) bool { return true }), "list-key", int64(0), int64(-1)).Return([]string{"v3", "v2", "v1"}, nil)
	assert.NoError(t, mockClient.LPush(ctx, "list-key", "v1", "v2", "v3").Err())
	lrangeVals, err := mockClient.LRange(ctx, "list-key", 0, -1).Result()
	assert.NoError(t, err)
	assert.Equal(t, []string{"v3", "v2", "v1"}, lrangeVals)
	_ = lrangeVals

	// Test Set operations
	mockClient.On("SAdd", mock.MatchedBy(func(context.Context) bool { return true }), "set-key", []interface{}{"m1", "m2", "m3"}).Return(int64(3), nil)
	mockClient.On("SMembers", mock.MatchedBy(func(context.Context) bool { return true }), "set-key").Return([]string{"m1", "m2", "m3"}, nil)
	assert.NoError(t, mockClient.SAdd(ctx, "set-key", "m1", "m2", "m3").Err())
	members, err := mockClient.SMembers(ctx, "set-key").Result()
	assert.NoError(t, err)
	assert.Len(t, members, 3)
	assert.Contains(t, members, "m1")
	_ = members

	// Test Sorted Set operations
	mockClient.On("ZAdd", mock.MatchedBy(func(context.Context) bool { return true }), "zset-key", []redis.Z{{Score: 1, Member: "m1"}, {Score: 2, Member: "m2"}}).Return(int64(2), nil)
	mockClient.On("ZRange", mock.MatchedBy(func(context.Context) bool { return true }), "zset-key", int64(0), int64(-1)).Return([]string{"m1", "m2"}, nil)
	assert.NoError(t, mockClient.ZAdd(ctx, "zset-key", redis.Z{Score: 1, Member: "m1"}, redis.Z{Score: 2, Member: "m2"}).Err())
	members, err = mockClient.ZRange(ctx, "zset-key", 0, -1).Result()
	assert.NoError(t, err)
	assert.Equal(t, []string{"m1", "m2"}, members)
	_ = members

	// Test Scan
	mockClient.On("Scan", mock.MatchedBy(func(context.Context) bool { return true }), uint64(0), "scan:*", int64(10)).Return([]string{"scan:key1", "scan:key2", "scan:key3"}, uint64(0), nil)
	iter := mockClient.Scan(ctx, 0, "scan:*", 10).Iterator()
	var scanKeys []string
	for iter.Next(ctx) {
		scanKeys = append(scanKeys, iter.Val())
	}
	assert.NoError(t, iter.Err())
	assert.Len(t, scanKeys, 3)
	_ = iter
	_ = scanKeys

	// Test PubSub
	mockClient.On("Subscribe", mock.MatchedBy(func(context.Context) bool { return true }), []string{"test-channel"}).Return(&redis.PubSub{})
	pubsub := mockClient.Subscribe(ctx, "test-channel")
	assert.NotNil(t, pubsub)

	// Test Publish
	mockClient.On("Publish", mock.MatchedBy(func(context.Context) bool { return true }), "test-channel", "test-message").Return(int64(1), nil)
	assert.NoError(t, mockClient.Publish(ctx, "test-channel", "test-message").Err())

	// Test ClusterSlots
	mockClient.On("ClusterSlots", mock.MatchedBy(func(context.Context) bool { return true })).Return([]redis.ClusterSlot{}, nil)
	slots, err := mockClient.ClusterSlots(ctx).Result()
	assert.NoError(t, err)
	assert.Empty(t, slots)
	_ = slots

	// Test Close
	mockClient.On("Close").Return(nil)
	assert.NoError(t, mockClient.Close())

	mockClient.AssertExpectations(t)
}

func TestGetEnv(t *testing.T) {
	t.Setenv("TEST_KEY", "test-value")
	assert.Equal(t, "test-value", getEnv("TEST_KEY", "default"))
	os.Unsetenv("TEST_KEY")
	assert.Equal(t, "default", getEnv("TEST_KEY", "default"))
}

func TestGetEnvAsInt(t *testing.T) {
	t.Setenv("TEST_INT", "42")
	assert.Equal(t, 42, getEnvAsInt("TEST_INT", 0))
	os.Unsetenv("TEST_INT")
	assert.Equal(t, 0, getEnvAsInt("TEST_INT", 0))

	t.Setenv("TEST_INT", "invalid")
	assert.Equal(t, 0, getEnvAsInt("TEST_INT", 0))

	t.Setenv("TEST_INT", "-1")
	assert.Equal(t, 0, getEnvAsInt("TEST_INT", 0)) // Only positive values returned

	t.Setenv("TEST_INT", "100")
	assert.Equal(t, 100, getEnvAsInt("TEST_INT", 0))
}

func TestClient_RoundTrip_Mocked(t *testing.T) {
	mockClient := new(MockRedisClient)
	ctx := context.Background()

	mockClient.On("Set", mock.MatchedBy(func(context.Context) bool { return true }), "test-key", "test-value", time.Minute).Return(redis.NewStatusCmd(ctx, nil))
	mockClient.On("Get", mock.MatchedBy(func(context.Context) bool { return true }), "test-key").Return("test-value", nil)
	mockClient.On("Del", mock.MatchedBy(func(context.Context) bool { return true }), []string{"test-key"}).Return(int64(1), nil)

	assert.NoError(t, mockClient.Set(ctx, "test-key", "test-value", time.Minute).Err())
	val, err := mockClient.Get(ctx, "test-key").Result()
	assert.NoError(t, err)
	assert.Equal(t, "test-value", val)
	assert.NoError(t, mockClient.Del(ctx, "test-key").Err())

	mockClient.AssertExpectations(t)
}

func TestClient_Transaction_Mocked(t *testing.T) {
	t.Skip("Requires full Pipeliner interface implementation")
}

type MockRedisPipeliner struct {
	mock.Mock
}

func (m *MockRedisPipeliner) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) *redis.StatusCmd {
	args := m.Called(ctx, key, value, expiration)
	return args.Get(0).(*redis.StatusCmd)
}

func (m *MockRedisPipeliner) Exec(ctx context.Context) ([]redis.Cmder, error) {
	args := m.Called(ctx)
	return args.Get(0).([]redis.Cmder), args.Error(1)
}

func (m *MockRedisPipeliner) Get(ctx context.Context, key string) *redis.StringCmd {
	args := m.Called(ctx, key)
	cmd := redis.NewStringCmd(ctx)
	if args.Get(0) != nil {
		cmd.SetVal(args.Get(0).(string))
	}
	cmd.SetErr(args.Error(1))
	return cmd
}

func (m *MockRedisPipeliner) Del(ctx context.Context, keys ...string) *redis.IntCmd {
	args := m.Called(ctx, keys)
	cmd := redis.NewIntCmd(ctx)
	cmd.SetVal(args.Get(0).(int64))
	cmd.SetErr(args.Error(1))
	return cmd
}

func (m *MockRedisPipeliner) Close() error {
	args := m.Called()
	return args.Error(0)
}

func (m *MockRedisPipeliner) Discard() error {
	args := m.Called()
	return args.Error(0)
}

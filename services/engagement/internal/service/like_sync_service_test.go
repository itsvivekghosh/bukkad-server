package service

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/bhukkad/engagement/internal/repository"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// MockRedisClient for testing
type MockRedisClient struct {
	mock.Mock
}

func (m *MockRedisClient) Publish(ctx context.Context, channel string, message interface{}) *redis.IntCmd {
	args := m.Called(ctx, channel, message)
	if args.Get(0) == nil {
		return redis.NewIntCmd(ctx)
	}
	return args.Get(0).(*redis.IntCmd)
}

func (m *MockRedisClient) Subscribe(ctx context.Context, channels ...string) *redis.PubSub {
	args := m.Called(ctx, channels)
	if args.Get(0) == nil {
		return &redis.PubSub{}
	}
	return args.Get(0).(*redis.PubSub)
}

func (m *MockRedisClient) LRange(ctx context.Context, key string, start, stop int64) *redis.StringSliceCmd {
	args := m.Called(ctx, key, start, stop)
	if args.Get(0) == nil {
		return redis.NewStringSliceCmd(ctx)
	}
	return args.Get(0).(*redis.StringSliceCmd)
}

func (m *MockRedisClient) RPush(ctx context.Context, key string, values ...interface{}) *redis.IntCmd {
	args := m.Called(ctx, key, values)
	if args.Get(0) == nil {
		return redis.NewIntCmd(ctx)
	}
	return args.Get(0).(*redis.IntCmd)
}

func (m *MockRedisClient) LTrim(ctx context.Context, key string, start, stop int64) *redis.StatusCmd {
	args := m.Called(ctx, key, start, stop)
	if args.Get(0) == nil {
		return redis.NewStatusCmd(ctx)
	}
	return args.Get(0).(*redis.StatusCmd)
}

func (m *MockRedisClient) LLen(ctx context.Context, key string) *redis.IntCmd {
	args := m.Called(ctx, key)
	if args.Get(0) == nil {
		return redis.NewIntCmd(ctx)
	}
	return args.Get(0).(*redis.IntCmd)
}

func newMockIntCmd(val int64) *redis.IntCmd {
	cmd := redis.NewIntCmd(context.Background())
	cmd.SetVal(val)
	return cmd
}

func newMockStringSliceCmd(val []string) *redis.StringSliceCmd {
	cmd := redis.NewStringSliceCmd(context.Background())
	cmd.SetVal(val)
	return cmd
}

func newMockStatusCmd(val string) *redis.StatusCmd {
	cmd := redis.NewStatusCmd(context.Background())
	cmd.SetVal(val)
	return cmd
}

func TestLikeSyncService_New(t *testing.T) {
	mockPostRepo := new(repository.MockPostRepository)
	mockRedis := new(MockRedisClient)

	service := NewLikeSyncService(mockPostRepo, mockRedis)
	require.NotNil(t, service)
}

func TestLikeSyncService_PublishLikeEvent(t *testing.T) {
	mockPostRepo := new(repository.MockPostRepository)
	mockRedis := new(MockRedisClient)

	service := NewLikeSyncService(mockPostRepo, mockRedis)
	ctx := context.Background()

	event := LikeEvent{
		PostID: "post-1",
		UserID: "user-1",
		Action: "like",
	}

	mockRedis.On("Publish", ctx, "like:sync", mock.MatchedBy(func(data []byte) bool {
		var e LikeEvent
		json.Unmarshal(data, &e)
		return e.PostID == "post-1" && e.Action == "like"
	})).Return(newMockIntCmd(1))

	err := service.PublishLikeEvent(ctx, event)
	require.NoError(t, err)

	mockRedis.AssertExpectations(t)
}

func TestLikeSyncService_QueueLikeEvent(t *testing.T) {
	mockPostRepo := new(repository.MockPostRepository)
	mockRedis := new(MockRedisClient)

	service := NewLikeSyncService(mockPostRepo, mockRedis)
	ctx := context.Background()

	event := LikeEvent{
		PostID: "post-1",
		UserID: "user-1",
		Action: "unlike",
	}

	mockRedis.On("RPush", ctx, "like:pending", mock.Anything).Return(newMockIntCmd(1))

	err := service.QueueLikeEvent(ctx, event)
	require.NoError(t, err)

	mockRedis.AssertExpectations(t)
}

func TestLikeSyncService_GetPendingCount(t *testing.T) {
	mockPostRepo := new(repository.MockPostRepository)
	mockRedis := new(MockRedisClient)

	service := NewLikeSyncService(mockPostRepo, mockRedis)
	ctx := context.Background()

	mockRedis.On("LLen", ctx, "like:pending").Return(newMockIntCmd(5))

	count, err := service.GetPendingCount(ctx)
	require.NoError(t, err)
	assert.Equal(t, int64(5), count)

	mockRedis.AssertExpectations(t)
}

func TestLikeSyncService_SyncFromRedis(t *testing.T) {
	mockPostRepo := new(repository.MockPostRepository)
	mockRedis := new(MockRedisClient)

	service := NewLikeSyncService(mockPostRepo, mockRedis)
	ctx := context.Background()

	eventData, _ := json.Marshal(LikeEvent{
		PostID: "post-1",
		UserID: "user-1",
		Action: "like",
	})

	mockRedis.On("LRange", ctx, "like:pending", int64(0), int64(-1)).Return(newMockStringSliceCmd([]string{string(eventData)}))
	mockPostRepo.On("Like", ctx, "post-1", "user-1").Return(nil)
	mockRedis.On("LTrim", ctx, "like:pending", int64(1), int64(-1)).Return(newMockStatusCmd("OK"))

	err := service.SyncFromRedis(ctx)
	require.NoError(t, err)

	mockPostRepo.AssertExpectations(t)
	mockRedis.AssertExpectations(t)
}

func TestLikeSyncService_SyncFromRedis_Unlike(t *testing.T) {
	mockPostRepo := new(repository.MockPostRepository)
	mockRedis := new(MockRedisClient)

	service := NewLikeSyncService(mockPostRepo, mockRedis)
	ctx := context.Background()

	eventData, _ := json.Marshal(LikeEvent{
		PostID: "post-1",
		UserID: "user-1",
		Action: "unlike",
	})

	mockRedis.On("LRange", ctx, "like:pending", int64(0), int64(-1)).Return(newMockStringSliceCmd([]string{string(eventData)}))
	mockPostRepo.On("Unlike", ctx, "post-1", "user-1").Return(nil)
	mockRedis.On("LTrim", ctx, "like:pending", int64(1), int64(-1)).Return(newMockStatusCmd("OK"))

	err := service.SyncFromRedis(ctx)
	require.NoError(t, err)

	mockPostRepo.AssertExpectations(t)
	mockRedis.AssertExpectations(t)
}

func TestLikeSyncService_Subscribe(t *testing.T) {
	t.Skip("Skipping - requires real Redis PubSub connection")
}
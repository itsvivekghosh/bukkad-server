//go:build ignore

package service

import (
	"context"
	"testing"
	"time"

	"github.com/bhukkad/engagement/internal/repository"
	"github.com/jackc/pgconn"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// MockPostRepository for testing
type MockPostRepository struct {
	mock.Mock
}

func (m *MockPostRepository) Create(ctx context.Context, p *repository.SocialPost) error {
	args := m.Called(ctx, p)
	return args.Error(0)
}

func (m *MockPostRepository) GetByID(ctx context.Context, id string) (*repository.SocialPost, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.SocialPost), args.Error(1)
}

func (m *MockPostRepository) Update(ctx context.Context, p *repository.SocialPost) error {
	args := m.Called(ctx, p)
	return args.Error(0)
}

func (m *MockPostRepository) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockPostRepository) ListByRestaurant(ctx context.Context, restaurantID string, page, size int) ([]*repository.SocialPost, error) {
	args := m.Called(ctx, restaurantID, page, size)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*repository.SocialPost), args.Error(1)
}

func (m *MockPostRepository) ListByUser(ctx context.Context, userID string, page, size int) ([]*repository.SocialPost, error) {
	args := m.Called(ctx, userID, page, size)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*repository.SocialPost), args.Error(1)
}

func (m *MockPostRepository) ListAll(ctx context.Context, limit int) ([]*repository.SocialPost, error) {
	args := m.Called(ctx, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*repository.SocialPost), args.Error(1)
}

func (m *MockPostRepository) Like(ctx context.Context, postID, userID string) error {
	args := m.Called(ctx, postID, userID)
	return args.Error(0)
}

func (m *MockPostRepository) Unlike(ctx context.Context, postID, userID string) error {
	args := m.Called(ctx, postID, userID)
	return args.Error(0)
}

func (m *MockPostRepository) IsLiked(ctx context.Context, postID, userID string) (bool, error) {
	args := m.Called(ctx, postID, userID)
	return args.Bool(0), args.Error(1)
}

func (m *MockPostRepository) AddComment(ctx context.Context, c *repository.SocialComment) error {
	args := m.Called(ctx, c)
	return args.Error(0)
}

func (m *MockPostRepository) GetComments(ctx context.Context, postID string) ([]*repository.SocialComment, error) {
	args := m.Called(ctx, postID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*repository.SocialComment), args.Error(1)
}

// MockDBPool for testing
type MockDBPoolLike struct {
	mock.Mock
}

func (m *MockDBPoolLike) Begin(ctx context.Context) (pgx.Tx, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(pgx.Tx), args.Error(1)
}

func (m *MockDBPoolLike) Exec(ctx context.Context, query string, args ...interface{}) (pgconn.CommandTag, error) {
	mockArgs := m.Called(ctx, query, args)
	if mockArgs.Get(0) == nil {
		return nil, mockArgs.Error(1)
	}
	return mockArgs.Get(0).(pgconn.CommandTag), mockArgs.Error(1)
}

func TestLikeCounterManager_New(t *testing.T) {
	mockPostRepo := new(MockPostRepository)
	mockDB := new(MockDBPoolLike)

	lcm := NewLikeCounterManager(mockPostRepo, mockDB)
	require.NotNil(t, lcm)

	lcm.Stop() // Clean up goroutine
}

func TestLikeCounterManager_Increment(t *testing.T) {
	mockPostRepo := new(MockPostRepository)
	mockDB := new(MockDBPoolLike)

	lcm := NewLikeCounterManager(mockPostRepo, mockDB)
	defer lcm.Stop()
	ctx := context.Background()

	mockPostRepo.On("Like", ctx, "post-1", "system").Return(nil)

	count, err := lcm.Increment(ctx, "post-1")
	require.NoError(t, err)
	assert.Equal(t, 1, count)

	mockPostRepo.AssertExpectations(t)
}

func TestLikeCounterManager_Increment_Multiple(t *testing.T) {
	mockPostRepo := new(MockPostRepository)
	mockDB := new(MockDBPoolLike)

	lcm := NewLikeCounterManager(mockPostRepo, mockDB)
	defer lcm.Stop()
	ctx := context.Background()

	mockPostRepo.On("Like", ctx, "post-1", "system").Return(nil).Times(3)

	count1, _ := lcm.Increment(ctx, "post-1")
	count2, _ := lcm.Increment(ctx, "post-1")
	count3, _ := lcm.Increment(ctx, "post-1")

	assert.Equal(t, 1, count1)
	assert.Equal(t, 2, count2)
	assert.Equal(t, 3, count3)

	mockPostRepo.AssertExpectations(t)
}

func TestLikeCounterManager_Decrement(t *testing.T) {
	mockPostRepo := new(MockPostRepository)
	mockDB := new(MockDBPoolLike)

	lcm := NewLikeCounterManager(mockPostRepo, mockDB)
	defer lcm.Stop()
	ctx := context.Background()

	// First increment
	mockPostRepo.On("Like", ctx, "post-1", "system").Return(nil)
	lcm.Increment(ctx, "post-1")

	// Then decrement
	mockPostRepo.On("Unlike", ctx, "post-1", "system").Return(nil)
	count, err := lcm.Decrement(ctx, "post-1")
	require.NoError(t, err)
	assert.Equal(t, 0, count)

	mockPostRepo.AssertExpectations(t)
}

func TestLikeCounterManager_Decrement_BelowZero(t *testing.T) {
	mockPostRepo := new(MockPostRepository)
	mockDB := new(MockDBPoolLike)

	lcm := NewLikeCounterManager(mockPostRepo, mockDB)
	defer lcm.Stop()
	ctx := context.Background()

	// Decrement without incrementing first
	mockPostRepo.On("Unlike", ctx, "post-1", "system").Return(nil)
	count, err := lcm.Decrement(ctx, "post-1")
	require.NoError(t, err)
	assert.Equal(t, 0, count) // Should not go below 0

	mockPostRepo.AssertExpectations(t)
}

func TestLikeCounterManager_GetCount_FromCache(t *testing.T) {
	mockPostRepo := new(MockPostRepository)
	mockDB := new(MockDBPoolLike)

	lcm := NewLikeCounterManager(mockPostRepo, mockDB)
	defer lcm.Stop()
	ctx := context.Background()

	// Increment to populate cache
	mockPostRepo.On("Like", ctx, "post-1", "system").Return(nil)
	lcm.Increment(ctx, "post-1")

	// Get from cache (should not call DB)
	count, err := lcm.GetCount(ctx, "post-1")
	require.NoError(t, err)
	assert.Equal(t, 1, count)

	mockPostRepo.AssertExpectations(t)
}

func TestLikeCounterManager_GetCount_FromDB(t *testing.T) {
	mockPostRepo := new(MockPostRepository)
	mockDB := new(MockDBPoolLike)

	lcm := NewLikeCounterManager(mockPostRepo, mockDB)
	defer lcm.Stop()
	ctx := context.Background()

	post := &repository.SocialPost{
		ID:         "post-1",
		LikesCount: 42,
	}
	mockPostRepo.On("GetByID", ctx, "post-1").Return(post, nil)

	count, err := lcm.GetCount(ctx, "post-1")
	require.NoError(t, err)
	assert.Equal(t, 42, count)

	mockPostRepo.AssertExpectations(t)
}

func TestLikeCounterManager_GetCounts(t *testing.T) {
	mockPostRepo := new(MockPostRepository)
	mockDB := new(MockDBPoolLike)

	lcm := NewLikeCounterManager(mockPostRepo, mockDB)
	defer lcm.Stop()
	ctx := context.Background()

	// Add one to cache
	mockPostRepo.On("Like", ctx, "post-1", "system").Return(nil)
	lcm.Increment(ctx, "post-1")

	// Mock DB for missing post
	post2 := &repository.SocialPost{ID: "post-2", LikesCount: 10}
	mockPostRepo.On("GetByID", ctx, "post-2").Return(post2, nil)

	counts, err := lcm.GetCounts(ctx, []string{"post-1", "post-2", "post-3"})
	require.NoError(t, err)
	assert.Equal(t, 1, counts["post-1"])
	assert.Equal(t, 10, counts["post-2"])
	assert.Equal(t, 0, counts["post-3"]) // Not found

	mockPostRepo.AssertExpectations(t)
}

func TestLikeCounterManager_Flush(t *testing.T) {
	mockPostRepo := new(MockPostRepository)
	mockDB := new(MockDBPoolLike)

	lcm := NewLikeCounterManager(mockPostRepo, mockDB)
	defer lcm.Stop()
	ctx := context.Background()

	// Increment to make dirty
	mockPostRepo.On("Like", ctx, "post-1", "system").Return(nil)
	lcm.Increment(ctx, "post-1")

	// Mock transaction for flush
	mockTx := new(MockTx)
	mockDB.On("Begin", mock.Anything).Return(mockTx, nil)
	mockTx.On("Exec", mock.Anything, mock.Anything, "post-1", 1).Return(nil, nil)
	mockTx.On("Commit", mock.Anything).Return(nil)

	// Call flush manually
	lcm.flush()

	mockDB.AssertExpectations(t)
	mockTx.AssertExpectations(t)
}

type MockTx struct {
	mock.Mock
}

func (m *MockTx) Exec(ctx context.Context, query string, args ...interface{}) (pgconn.CommandTag, error) {
	mockArgs := m.Called(ctx, query, args)
	if mockArgs.Get(0) == nil {
		return nil, mockArgs.Error(1)
	}
	return mockArgs.Get(0).(pgconn.CommandTag), mockArgs.Error(1)
}

func (m *MockTx) Commit(ctx context.Context) error {
	args := m.Called(ctx)
	return args.Error(0)
}

func (m *MockTx) Rollback(ctx context.Context) error {
	args := m.Called(ctx)
	return args.Error(0)
}

func TestLikeCounterManager_Stop(t *testing.T) {
	mockPostRepo := new(MockPostRepository)
	mockDB := new(MockDBPoolLike)

	lcm := NewLikeCounterManager(mockPostRepo, mockDB)

	// Should not panic
	lcm.Stop()

	// Calling stop again should be safe
	lcm.Stop()
}
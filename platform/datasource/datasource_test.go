package datasource

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockDataSource mocks the DataSource interface
type MockDataSource struct {
	mock.Mock
}

func (m *MockDataSource) GetPrimary() interface{} {
	args := m.Called()
	return args.Get(0)
}

func (m *MockDataSource) GetReplica(ctx context.Context) interface{} {
	args := m.Called(ctx)
	return args.Get(0)
}

func (m *MockDataSource) GetShard(ctx context.Context, shardKey string) interface{} {
	args := m.Called(ctx, shardKey)
	return args.Get(0)
}

func (m *MockDataSource) GetPool(ctx context.Context) interface{} {
	args := m.Called(ctx)
	return args.Get(0)
}

func TestDataSource_GetPrimary(t *testing.T) {
	mockSvc := new(MockDataSource)
	mockSvc.On("GetPrimary").Return("primary-pool")

	result := mockSvc.GetPrimary()
	assert.Equal(t, "primary-pool", result)
	mockSvc.AssertExpectations(t)
}

func TestDataSource_GetReplica(t *testing.T) {
	mockSvc := new(MockDataSource)
	mockSvc.On("GetReplica", mock.Anything).Return("replica-pool")

	result := mockSvc.GetReplica(context.Background())
	assert.Equal(t, "replica-pool", result)
	mockSvc.AssertExpectations(t)
}

func TestDataSource_GetShard(t *testing.T) {
	mockSvc := new(MockDataSource)
	mockSvc.On("GetShard", mock.Anything, "shard-1").Return("shard-pool-1")

	result := mockSvc.GetShard(context.Background(), "shard-1")
	assert.Equal(t, "shard-pool-1", result)
	mockSvc.AssertExpectations(t)
}

func TestDataSource_GetPool_ReadReplica(t *testing.T) {
	mockSvc := new(MockDataSource)
	mockSvc.On("GetPool", mock.Anything).Return("replica-pool")

	result := mockSvc.GetPool(context.Background())
	assert.Equal(t, "replica-pool", result)
	mockSvc.AssertExpectations(t)
}

func TestUseReadReplica(t *testing.T) {
	ctx := context.Background()
	assert.False(t, IsReadReplicaContext(ctx))

	ctx = UseReadReplica(ctx)
	assert.True(t, IsReadReplicaContext(ctx))
}

func TestWithShardKey(t *testing.T) {
	ctx := context.Background()
	key, ok := GetShardKey(ctx)
	assert.False(t, ok)
	assert.Empty(t, key)

	ctx = WithShardKey(ctx, "tenant-123")
	key, ok = GetShardKey(ctx)
	assert.True(t, ok)
	assert.Equal(t, "tenant-123", key)
}
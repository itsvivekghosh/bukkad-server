package metering

import (
	"context"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRollingWindowMetering(t *testing.T) {
	// Skip if Redis not available
	client := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})
	defer client.Close()
	
	ctx := context.Background()
	err := client.Ping(ctx).Err()
	if err != nil {
		t.Skip("Redis not available, skipping test")
	}
	
	// Clean up any existing keys
	keys, _ := client.Keys(ctx, "metering:*").Result()
	if len(keys) > 0 {
		client.Del(ctx, keys...)
	}
	
	m := NewRollingWindowMetering(client)
	
	tenantID := uuid.New()
	metric := "api_requests"
	
	// Test Increment
	count, err := m.Increment(ctx, tenantID, metric, 1, time.Minute)
	require.NoError(t, err)
	assert.Equal(t, int64(1), count)
	
	// Increment again
	count, err = m.Increment(ctx, tenantID, metric, 2, time.Minute)
	require.NoError(t, err)
	assert.Equal(t, int64(3), count)
}

func TestRollingWindowMetering_CheckQuotaAndIncrement(t *testing.T) {
	client := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})
	defer client.Close()
	
	ctx := context.Background()
	err := client.Ping(ctx).Err()
	if err != nil {
		t.Skip("Redis not available, skipping test")
	}
	
	// Clean up
	keys, _ := client.Keys(ctx, "metering:*").Result()
	if len(keys) > 0 {
		client.Del(ctx, keys...)
	}
	
	m := NewRollingWindowMetering(client)
	
	tenantID := uuid.New()
	metric := "api_requests"
	
	// Test quota check with allowed
	allowed, current, err := m.CheckQuotaAndIncrement(ctx, tenantID, metric, 5, 10, time.Minute)
	require.NoError(t, err)
	assert.True(t, allowed)
	assert.Equal(t, int64(5), current)
	
	// Test quota check with denied
	allowed, current, err = m.CheckQuotaAndIncrement(ctx, tenantID, metric, 10, 10, time.Minute)
	require.NoError(t, err)
	assert.False(t, allowed)
	assert.Equal(t, int64(5), current) // Should not increment
}

func TestRollingWindowMetering_GetUsageSeries(t *testing.T) {
	client := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})
	defer client.Close()
	
	ctx := context.Background()
	err := client.Ping(ctx).Err()
	if err != nil {
		t.Skip("Redis not available, skipping test")
	}
	
	// Clean up
	keys, _ := client.Keys(ctx, "metering:*").Result()
	if len(keys) > 0 {
		client.Del(ctx, keys...)
	}
	
	m := NewRollingWindowMetering(client)
	
	tenantID := uuid.New()
	metric := "api_requests"
	
	// Add some data
	m.Increment(ctx, tenantID, metric, 10, time.Minute)
	time.Sleep(10 * time.Millisecond)
	m.Increment(ctx, tenantID, metric, 20, time.Minute)
	
	// Get series
	series, err := m.GetUsageSeries(ctx, tenantID, metric, time.Minute, 10)
	require.NoError(t, err)
	assert.Len(t, series, 10)
	
	// Should have data in at least some buckets
	total := int64(0)
	for _, bucket := range series {
		total += bucket.Count
	}
	assert.GreaterOrEqual(t, total, int64(30))
}

func TestRollingWindowMetering_GetCurrentUsage(t *testing.T) {
	client := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})
	defer client.Close()
	
	ctx := context.Background()
	err := client.Ping(ctx).Err()
	if err != nil {
		t.Skip("Redis not available, skipping test")
	}
	
	// Clean up
	keys, _ := client.Keys(ctx, "metering:*").Result()
	if len(keys) > 0 {
		client.Del(ctx, keys...)
	}
	
	m := NewRollingWindowMetering(client)
	
	tenantID := uuid.New()
	metric := "api_requests"
	
	// Add some data
	m.Increment(ctx, tenantID, metric, 5, time.Minute)
	m.Increment(ctx, tenantID, metric, 10, time.Minute)
	
	// Get current usage
	current, err := m.GetCurrentUsage(ctx, tenantID, metric, time.Minute)
	require.NoError(t, err)
	assert.Equal(t, int64(15), current)
}

func TestRollingWindowMetering_WindowExpiration(t *testing.T) {
	client := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})
	defer client.Close()
	
	ctx := context.Background()
	err := client.Ping(ctx).Err()
	if err != nil {
		t.Skip("Redis not available, skipping test")
	}
	
	// Clean up
	keys, _ := client.Keys(ctx, "metering:*").Result()
	if len(keys) > 0 {
		client.Del(ctx, keys...)
	}
	
	m := NewRollingWindowMetering(client)
	
	tenantID := uuid.New()
	metric := "api_requests"
	
	// Use very short window
	shortWindow := 100 * time.Millisecond
	
	m.Increment(ctx, tenantID, metric, 10, shortWindow)
	count, err := m.GetCurrentUsage(ctx, tenantID, metric, shortWindow)
	require.NoError(t, err)
	assert.Equal(t, int64(10), count)
	
	// Wait for window to expire
	time.Sleep(200 * time.Millisecond)
	
	count, err = m.GetCurrentUsage(ctx, tenantID, metric, shortWindow)
	require.NoError(t, err)
	assert.Equal(t, int64(0), count)
}

func TestRollingWindowMetering_DifferentTenants(t *testing.T) {
	client := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})
	defer client.Close()
	
	ctx := context.Background()
	err := client.Ping(ctx).Err()
	if err != nil {
		t.Skip("Redis not available, skipping test")
	}
	
	// Clean up
	keys, _ := client.Keys(ctx, "metering:*").Result()
	if len(keys) > 0 {
		client.Del(ctx, keys...)
	}
	
	m := NewRollingWindowMetering(client)
	
	tenant1 := uuid.New()
	tenant2 := uuid.New()
	metric := "api_requests"
	
	// Increment for tenant1
	m.Increment(ctx, tenant1, metric, 10, time.Minute)
	m.Increment(ctx, tenant1, metric, 5, time.Minute)
	
	// Increment for tenant2
	m.Increment(ctx, tenant2, metric, 20, time.Minute)
	
	// Check each tenant's usage separately
	count1, err := m.GetCurrentUsage(ctx, tenant1, metric, time.Minute)
	require.NoError(t, err)
	assert.Equal(t, int64(15), count1)
	
	count2, err := m.GetCurrentUsage(ctx, tenant2, metric, time.Minute)
	require.NoError(t, err)
	assert.Equal(t, int64(20), count2)
}

func TestRollingWindowMetering_DifferentMetrics(t *testing.T) {
	client := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})
	defer client.Close()
	
	ctx := context.Background()
	err := client.Ping(ctx).Err()
	if err != nil {
		t.Skip("Redis not available, skipping test")
	}
	
	// Clean up
	keys, _ := client.Keys(ctx, "metering:*").Result()
	if len(keys) > 0 {
		client.Del(ctx, keys...)
	}
	
	m := NewRollingWindowMetering(client)
	
	tenantID := uuid.New()
	
	// Increment different metrics
	m.Increment(ctx, tenantID, "api_requests", 10, time.Minute)
	m.Increment(ctx, tenantID, "data_transfer", 100, time.Minute)
	m.Increment(ctx, tenantID, "api_requests", 5, time.Minute)
	
	// Check each metric
	count1, err := m.GetCurrentUsage(ctx, tenantID, "api_requests", time.Minute)
	require.NoError(t, err)
	assert.Equal(t, int64(15), count1)
	
	count2, err := m.GetCurrentUsage(ctx, tenantID, "data_transfer", time.Minute)
	require.NoError(t, err)
	assert.Equal(t, int64(100), count2)
}

func TestBucketUsage(t *testing.T) {
	bucket := BucketUsage{
		Timestamp: time.Now().UnixMilli(),
		Count:     42,
	}
	
	assert.Equal(t, int64(42), bucket.Count)
	assert.Greater(t, bucket.Timestamp, int64(0))
}
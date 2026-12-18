package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type usageRepository struct {
	client *redis.Client
}

func NewUsageRepository(client *redis.Client) UsageRepository {
	return &usageRepository{client: client}
}

func (r *usageRepository) buildKey(tenantID uuid.UUID, metric string) string {
	return fmt.Sprintf("metering:%s:%s", tenantID.String(), metric)
}

func (r *usageRepository) Increment(ctx context.Context, tenantID uuid.UUID, metric string, count int64, window time.Duration) (int64, error) {
	key := r.buildKey(tenantID, metric)
	now := time.Now().UnixMilli()
	windowMs := window.Milliseconds()
	windowStart := now - windowMs

	_ = key
	_ = windowStart

	script := redis.NewScript(`
		local key = KEYS[1]
		local now = tonumber(ARGV[1])
		local window = tonumber(ARGV[2])
		local count = tonumber(ARGV[3])
		local windowStart = now - window
		
		redis.call('ZREMRANGEBYSCORE', key, '-inf', windowStart)
		redis.call('ZADD', key, now, tostring(count) .. ':' .. now)
		redis.call('EXPIRE', key, math.ceil(window / 1000) + 60)
		
		local entries = redis.call('ZRANGE', key, 0, -1)
		local total = 0
		for _, entry in ipairs(entries) do
			local c = tonumber(string.match(entry, '^(%d+)'))
			if c then total = total + c end
		end
		return total
	`)

	result, err := script.Run(ctx, r.client, []string{key}, now, windowMs, count).Int64()
	if err != nil {
		return 0, err
	}
	return result, nil
}

func (r *usageRepository) GetCurrentUsage(ctx context.Context, tenantID uuid.UUID, metric string, window time.Duration) (int64, error) {
	key := r.buildKey(tenantID, metric)
	windowStart := time.Now().UnixMilli() - window.Milliseconds()

	script := redis.NewScript(`
		local key = KEYS[1]
		local windowStart = tonumber(ARGV[1])
		local entries = redis.call('ZRANGEBYSCORE', key, windowStart, '+inf')
		local total = 0
		for _, entry in ipairs(entries) do
			local c = tonumber(string.match(entry, '^(%d+)'))
			if c then total = total + c end
		end
		return total
	`)

	return script.Run(ctx, r.client, []string{key}, windowStart).Int64()
}

func (r *usageRepository) GetUsageSeries(ctx context.Context, tenantID uuid.UUID, metric string, window time.Duration, buckets int) ([]BucketUsage, error) {
	// Guard against divide-by-zero: callers may omit Buckets (0) or pass an
	// empty window; both previously panicked (500: integer divide by zero).
	if buckets < 1 {
		buckets = 30
	}
	if window <= 0 {
		window = 24 * time.Hour
	}
	key := r.buildKey(tenantID, metric)
	now := time.Now().UnixMilli()
	windowStart := now - window.Milliseconds()
	bucketSize := window.Milliseconds() / int64(buckets)

	_ = windowStart
	_ = bucketSize

	script := redis.NewScript(`
		local key = KEYS[1]
		local now = tonumber(ARGV[1])
		local window = tonumber(ARGV[2])
		local buckets = tonumber(ARGV[3])
		local windowStart = now - window
		local bucketSize = window / buckets
		
		redis.call('ZREMRANGEBYSCORE', key, '-inf', windowStart)
		
		local entries = redis.call('ZRANGE', key, 0, -1)
		local bucketCounts = {}
		for i = 1, buckets do bucketCounts[i] = 0 end
		
		for _, entry in ipairs(entries) do
			local score = redis.call('ZSCORE', key, entry)
			local count = tonumber(string.match(entry, '^(%d+)'))
			local bucketIdx = math.floor((score - windowStart) / bucketSize) + 1
			if bucketIdx >= 1 and bucketIdx <= buckets then
				bucketCounts[bucketIdx] = bucketCounts[bucketIdx] + count
			end
		end
		
		local result = {}
		for i = 1, buckets do
			table.insert(result, windowStart + (i-1)*bucketSize)
			table.insert(result, bucketCounts[i])
		end
		return result
	`)

	result, err := script.Run(ctx, r.client, []string{key}, now, window.Milliseconds(), buckets).Slice()
	if err != nil {
		return nil, err
	}

	series := make([]BucketUsage, buckets)
	for i := 0; i < buckets; i++ {
		ts := result[i*2].(int64)
		count := result[i*2+1].(int64)
		series[i] = BucketUsage{Timestamp: ts, Count: count}
	}
	return series, nil
}

func (r *usageRepository) CheckQuota(ctx context.Context, tenantID uuid.UUID, metric string, limit int64, window time.Duration) (bool, int64, error) {
	key := r.buildKey(tenantID, metric)
	now := time.Now().UnixMilli()
	windowMs := window.Milliseconds()

	script := redis.NewScript(`
		local key = KEYS[1]
		local limit = tonumber(ARGV[1])
		local window = tonumber(ARGV[2])
		local now = tonumber(ARGV[3])
		local count = tonumber(ARGV[4])
		local windowStart = now - window
		
		redis.call('ZREMRANGEBYSCORE', key, '-inf', windowStart)
		
		local entries = redis.call('ZRANGE', key, 0, -1)
		local total = 0
		for _, entry in ipairs(entries) do
			local c = tonumber(string.match(entry, '^(%d+)'))
			if c then total = total + c end
		end
		
		if total + count > limit then
			return {0, total}
		end
		
		redis.call('ZADD', key, now, tostring(count) .. ':' .. now)
		redis.call('EXPIRE', key, math.ceil(window / 1000) + 60)
		
		return {1, total + count}
	`)

	result, err := script.Run(ctx, r.client, []string{key}, limit, windowMs, now, 1).Slice()
	if err != nil {
		return false, 0, err
	}

	allowed := result[0].(int64) == 1
	current := result[1].(int64)
	return allowed, current, nil
}
package metering

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

type RollingWindowMetering struct {
	client     *redis.Client
	keyPrefix  string
	luaScripts map[string]*redis.Script
}

func NewRollingWindowMetering(client *redis.Client) *RollingWindowMetering {
	m := &RollingWindowMetering{
		client:    client,
		keyPrefix: "metering:",
		luaScripts: make(map[string]*redis.Script),
	}
	m.registerScripts()
	return m
}

func (m *RollingWindowMetering) registerScripts() {
	// Atomic increment with expiry
	m.luaScripts["increment"] = redis.NewScript(`
		local key = KEYS[1]
		local now = tonumber(ARGV[1])
		local window = tonumber(ARGV[2])
		local count = tonumber(ARGV[3])
		local windowStart = now - window
		
		-- Remove expired entries
		redis.call('ZREMRANGEBYSCORE', key, '-inf', windowStart)
		
		-- Add current count with timestamp as score
		redis.call('ZADD', key, now, tostring(count) .. ':' .. now)
		
		-- Set expiry on key (window + buffer)
		redis.call('EXPIRE', key, math.ceil(window / 1000) + 60)
		
		-- Return current total
		local entries = redis.call('ZRANGE', key, 0, -1)
		local total = 0
		for _, entry in ipairs(entries) do
			local c = tonumber(string.match(entry, '^(%d+)'))
			if c then total = total + c end
		end
		return total
	`)

	// Atomic quota check + increment
	m.luaScripts["check_and_increment"] = redis.NewScript(`
		local key = KEYS[1]
		local now = tonumber(ARGV[1])
		local window = tonumber(ARGV[2])
		local count = tonumber(ARGV[3])
		local limit = tonumber(ARGV[4])
		local windowStart = now - window
		
		redis.call('ZREMRANGEBYSCORE', key, '-inf', windowStart)
		
		local entries = redis.call('ZRANGE', key, 0, -1)
		local total = 0
		for _, entry in ipairs(entries) do
			local c = tonumber(string.match(entry, '^(%d+)'))
			if c then total = total + c end
		end
		
		if total + count > limit then
			return {0, total} -- denied, current usage
		end
		
		redis.call('ZADD', key, now, tostring(count) .. ':' .. now)
		redis.call('EXPIRE', key, math.ceil(window / 1000) + 60)
		
		return {1, total + count} -- allowed, new usage
	`)

	// Get usage series for charts
	m.luaScripts["get_series"] = redis.NewScript(`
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
}

func (m *RollingWindowMetering) Increment(ctx context.Context, tenantID uuid.UUID, metric string, count int64, window time.Duration) (int64, error) {
	key := m.buildKey(tenantID, metric)
	now := time.Now().UnixMilli()

	result, err := m.luaScripts["increment"].Run(ctx, m.client, []string{key}, now, window.Milliseconds(), count).Int64()
	if err != nil {
		return 0, fmt.Errorf("increment failed: %w", err)
	}

	// Emit metric for Prometheus
	TenantMeteringCurrent.WithLabelValues(tenantID.String(), metric).Set(float64(result))

	return result, nil
}

func (m *RollingWindowMetering) CheckQuotaAndIncrement(ctx context.Context, tenantID uuid.UUID, metric string, count, limit int64, window time.Duration) (allowed bool, current int64, err error) {
	key := m.buildKey(tenantID, metric)
	now := time.Now().UnixMilli()

	result, err := m.luaScripts["check_and_increment"].Run(ctx, m.client, []string{key}, now, window.Milliseconds(), count, limit).Slice()
	if err != nil {
		return false, 0, fmt.Errorf("check quota failed: %w", err)
	}

	allowed = result[0].(int64) == 1
	current = result[1].(int64)

	TenantMeteringCurrent.WithLabelValues(tenantID.String(), metric).Set(float64(current))
	if !allowed {
		TenantQuotaExceededTotal.WithLabelValues(tenantID.String(), metric).Inc()
	}

	return allowed, current, nil
}

func (m *RollingWindowMetering) GetUsageSeries(ctx context.Context, tenantID uuid.UUID, metric string, window time.Duration, buckets int) ([]BucketUsage, error) {
	key := m.buildKey(tenantID, metric)
	now := time.Now().UnixMilli()

	result, err := m.luaScripts["get_series"].Run(ctx, m.client, []string{key}, now, window.Milliseconds(), buckets).Slice()
	if err != nil {
		return nil, fmt.Errorf("get series failed: %w", err)
	}

	series := make([]BucketUsage, buckets)
	for i := 0; i < buckets; i++ {
		ts := result[i*2].(int64)
		count := result[i*2+1].(int64)
		series[i] = BucketUsage{Timestamp: ts, Count: count}
	}
	return series, nil
}

func (m *RollingWindowMetering) GetCurrentUsage(ctx context.Context, tenantID uuid.UUID, metric string, window time.Duration) (int64, error) {
	key := m.buildKey(tenantID, metric)
	windowStart := time.Now().UnixMilli() - window.Milliseconds()

	// Use ZRANGEBYSCORE with Lua for atomicity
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

	return script.Run(ctx, m.client, []string{key}, windowStart).Int64()
}

func (m *RollingWindowMetering) buildKey(tenantID uuid.UUID, metric string) string {
	return m.keyPrefix + tenantID.String() + ":" + metric
}

type BucketUsage struct {
	Timestamp int64 `json:"timestamp"`
	Count     int64 `json:"count"`
}

// Prometheus metrics
var (
	TenantMeteringCurrent = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "tenant_metering_current",
		Help: "Current tenant usage for metering",
	}, []string{"tenant_id", "metric"})

	TenantQuotaExceededTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "tenant_quota_exceeded_total",
		Help: "Total quota exceeded events",
	}, []string{"tenant_id", "metric"})
)
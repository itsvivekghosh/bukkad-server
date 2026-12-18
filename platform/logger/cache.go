package logger

import (
	"context"
	"fmt"
	"time"
)

// CacheLogger provides structured logging for cache operations
type CacheLogger struct {
	logger *Logger
}

// NewCacheLogger creates a new cache logger
func NewCacheLogger(logger *Logger) *CacheLogger {
	return &CacheLogger{logger: logger}
}

// LogCacheOperation logs a cache operation with standard fields
func (c *CacheLogger) LogOperation(ctx context.Context, operation, cacheType, key string, hit bool, latency time.Duration, err error, metadata map[string]any) {
	fields := map[string]any{
		"cache_operation": operation, // get, set, delete, exists, incr, decr, expire, ttl
		"cache_type":      cacheType, // redis, memory, hybrid
		"cache_key":       key,
		"cache_hit":       hit,
		"cache_latency_ms": latency.Milliseconds(),
		"cache_latency_ns": latency.Nanoseconds(),
	}
	
	if err != nil {
		fields["error"] = err.Error()
		fields["cache_error"] = true
	}
	
	for k, v := range metadata {
		fields[k] = v
	}
	
	ctx = SetComponent(ctx, "cache")
	
	if err != nil {
		c.logger.ErrorContext(ctx, fmt.Sprintf("cache_%s_failed", operation), fields)
	} else if !hit && operation == "get" {
		c.logger.DebugContext(ctx, fmt.Sprintf("cache_%s_miss", operation), fields)
	} else {
		c.logger.DebugContext(ctx, fmt.Sprintf("cache_%s", operation), fields)
	}
}

// CacheGet logs a cache GET operation
func (c *CacheLogger) CacheGet(ctx context.Context, cacheType, key string, hit bool, latency time.Duration, value interface{}, err error, metadata map[string]any) {
	meta := map[string]any{}
	if value != nil {
		meta["value_type"] = fmt.Sprintf("%T", value)
	}
	for k, v := range metadata {
		meta[k] = v
	}
	c.LogOperation(ctx, "get", cacheType, key, hit, latency, err, meta)
}

// CacheSet logs a cache SET operation
func (c *CacheLogger) CacheSet(ctx context.Context, cacheType, key string, latency time.Duration, ttl time.Duration, err error, metadata map[string]any) {
	meta := map[string]any{"ttl_seconds": ttl.Seconds()}
	for k, v := range metadata {
		meta[k] = v
	}
	c.LogOperation(ctx, "set", cacheType, "", true, latency, err, meta)
}

// CacheDelete logs a cache DELETE operation
func (c *CacheLogger) CacheDelete(ctx context.Context, cacheType, key string, latency time.Duration, err error, metadata map[string]any) {
	c.LogOperation(ctx, "delete", cacheType, key, true, latency, err, metadata)
}

// CacheExists logs a cache EXISTS operation
func (c *CacheLogger) CacheExists(ctx context.Context, cacheType, key string, exists bool, latency time.Duration, err error, metadata map[string]any) {
	meta := map[string]any{"exists": exists}
	for k, v := range metadata {
		meta[k] = v
	}
	c.LogOperation(ctx, "exists", cacheType, key, exists, latency, err, meta)
}

// CacheIncr logs a cache INCR operation
func (c *CacheLogger) CacheIncr(ctx context.Context, cacheType, key string, latency time.Duration, newValue int64, err error, metadata map[string]any) {
	meta := map[string]any{"new_value": newValue}
	for k, v := range metadata {
		meta[k] = v
	}
	c.LogOperation(ctx, "incr", cacheType, key, true, latency, err, meta)
}

// CacheTTL logs a cache TTL operation
func (c *CacheLogger) CacheTTL(ctx context.Context, cacheType, key string, ttl time.Duration, latency time.Duration, err error, metadata map[string]any) {
	meta := map[string]any{"ttl_seconds": ttl.Seconds()}
	for k, v := range metadata {
		meta[k] = v
	}
	c.LogOperation(ctx, "ttl", cacheType, key, true, latency, err, meta)
}

// CacheHealth logs cache health check
func (c *CacheLogger) CacheHealth(ctx context.Context, cacheType string, healthy bool, latency time.Duration, info map[string]any, err error) {
	fields := map[string]any{
		"cache_type":      cacheType,
		"cache_healthy":   healthy,
		"check_latency_ms": latency.Milliseconds(),
	}
	
	if err != nil {
		fields["error"] = err.Error()
	}
	
	for k, v := range info {
		fields[k] = v
	}
	
	ctx = SetComponent(ctx, "cache")
	
	if err != nil || !healthy {
		c.logger.WarnContext(ctx, "cache_health_check_failed", fields)
	} else {
		c.logger.DebugContext(ctx, "cache_health_check", fields)
	}
}

// CacheWarming logs cache warming operations
func (c *CacheLogger) CacheWarming(ctx context.Context, cacheType string, keysWarmed int, duration time.Duration, err error, metadata map[string]any) {
	fields := map[string]any{
		"cache_type":       cacheType,
		"keys_warmed":      keysWarmed,
		"warming_duration_ms": duration.Milliseconds(),
	}
	
	if err != nil {
		fields["error"] = err.Error()
	}
	
	for k, v := range metadata {
		fields[k] = v
	}
	
	ctx = SetComponent(ctx, "cache")
	
	if err != nil {
		c.logger.ErrorContext(ctx, "cache_warming_failed", fields)
	} else {
		c.logger.InfoContext(ctx, "cache_warming_completed", fields)
	}
}

// CacheStats logs cache statistics
func (c *CacheLogger) CacheStats(ctx context.Context, cacheType string, stats map[string]any, metadata map[string]any) {
	fields := map[string]any{
		"cache_type": cacheType,
	}
	
	for k, v := range stats {
		fields[k] = v
	}
	
	for k, v := range metadata {
		fields[k] = v
	}
	
	ctx = SetComponent(ctx, "cache")
	c.logger.DebugContext(ctx, "cache_stats", fields)
}
package cache

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// TestLocalCache_GetSet tests basic get/set operations
func TestLocalCache_GetSet(t *testing.T) {
	cache := NewLocalCache(100, time.Minute, nil)

	cache.Set("key1", "value1", time.Minute)
	val, ok := cache.Get("key1")
	assert.True(t, ok)
	assert.Equal(t, "value1", val)

	val, ok = cache.Get("nonexistent")
	assert.False(t, ok)
	assert.Nil(t, val)
}

// TestLocalCache_Delete tests delete operation
func TestLocalCache_Delete(t *testing.T) {
	cache := NewLocalCache(100, time.Minute, nil)

	cache.Set("key1", "value1", time.Minute)
	val, ok := cache.Get("key1")
	assert.True(t, ok)

	cache.Delete("key1")
	val, ok = cache.Get("key1")
	assert.False(t, ok)
	assert.Nil(t, val)
}

// TestLocalCache_Expiration tests TTL expiration
func TestLocalCache_Expiration(t *testing.T) {
	cache := NewLocalCache(100, time.Minute, nil)

	cache.Set("key1", "value1", 10*time.Millisecond)
	time.Sleep(20 * time.Millisecond)

	val, ok := cache.Get("key1")
	assert.False(t, ok)
	assert.Nil(t, val)
}

// TestLocalCache_MaxSize tests LRU eviction
func TestLocalCache_MaxSize(t *testing.T) {
	cache := NewLocalCache(2, time.Minute, nil)

	cache.Set("key1", "value1", time.Minute)
	cache.Set("key2", "value2", time.Minute)
	cache.Set("key3", "value3", time.Minute)

	// key1 should be evicted (LRU)
	val, ok := cache.Get("key1")
	assert.False(t, ok)
	assert.Nil(t, val)

	val, ok = cache.Get("key3")
	assert.True(t, ok)
	assert.Equal(t, "value3", val)
}

// TestLocalCache_OnEvict tests eviction callback
func TestLocalCache_OnEvict(t *testing.T) {
	evicted := []string{}
	onEvict := func(key string, value interface{}) {
		evicted = append(evicted, key)
	}

	cache := NewLocalCache(2, time.Minute, onEvict)

	cache.Set("key1", "value1", time.Minute)
	cache.Set("key2", "value2", time.Minute)
	cache.Set("key3", "value3", time.Minute)

	assert.Contains(t, evicted, "key1")
}

// TestLocalCache_ConcurrentAccess tests thread safety
func TestLocalCache_ConcurrentAccess(t *testing.T) {
	cache := NewLocalCache(100, time.Minute, nil)

	done := make(chan bool, 100)
	for i := 0; i < 100; i++ {
		go func(i int) {
			key := "key"
			cache.Set(key, i, time.Minute)
			val, ok := cache.Get("key")
			assert.True(t, ok)
			assert.Contains(t, []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 98, 99}, val)
			done <- true
		}(i)
	}

	for i := 0; i < 100; i++ {
		<-done
	}
}

// TestLocalCache_GetNonExistent
func TestLocalCache_GetNonExistent(t *testing.T) {
	cache := NewLocalCache(100, time.Minute, nil)
	val, ok := cache.Get("nonexistent")
	assert.False(t, ok)
	assert.Nil(t, val)
}

// TestLocalCache_ZeroTTL tests zero TTL behavior
func TestLocalCache_ZeroTTL(t *testing.T) {
	cache := NewLocalCache(100, time.Minute, nil)
	cache.Set("key1", "value1", 0)
	// Zero TTL means no expiration
	val, ok := cache.Get("key1")
	assert.True(t, ok)
	assert.Equal(t, "value1", val)
}

// TestLocalCache_UpdateExistingKey
func TestLocalCache_UpdateExistingKey(t *testing.T) {
	cache := NewLocalCache(100, time.Minute, nil)
	cache.Set("key1", "value1", time.Minute)
	cache.Set("key1", "value2", time.Minute)

	val, ok := cache.Get("key1")
	assert.True(t, ok)
	assert.Equal(t, "value2", val)
}

// TestLocalCache_LRUOrder
func TestLocalCache_LRUOrder(t *testing.T) {
	cache := NewLocalCache(3, time.Minute, nil)

	cache.Set("key1", "value1", time.Minute)
	cache.Set("key2", "value2", time.Minute)
	cache.Set("key3", "value3", time.Minute)

	// Access key1 to make it recently used
	_, _ = cache.Get("key1")

	// Add key4, should evict key2 (least recently used)
	cache.Set("key4", "value4", time.Minute)

	_, ok := cache.Get("key2")
	assert.False(t, ok)

	_, ok = cache.Get("key1")
	assert.True(t, ok)

	_, ok = cache.Get("key3")
	assert.True(t, ok)

	_, ok = cache.Get("key4")
	assert.True(t, ok)
}

// TestLocalCache_EmptyKey
func TestLocalCache_EmptyKey(t *testing.T) {
	cache := NewLocalCache(100, time.Minute, nil)
	cache.Set("", "value", time.Minute)
	val, ok := cache.Get("")
	assert.True(t, ok)
	assert.Equal(t, "value", val)
}

// TestLocalCache_NilValue
func TestLocalCache_NilValue(t *testing.T) {
	cache := NewLocalCache(100, time.Minute, nil)
	cache.Set("key1", nil, time.Minute)
	val, ok := cache.Get("key1")
	assert.True(t, ok)
	assert.Nil(t, val)
}
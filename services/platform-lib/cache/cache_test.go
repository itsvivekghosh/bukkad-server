package cache

import (
	"context"
	"testing"
	"time"
)

func TestCache_SetAndGet(t *testing.T) {
	cache := NewMemoryCache()

	err := cache.Set(context.Background(), "key1", []byte("value1"), time.Minute)
	if err != nil {
		t.Fatalf("failed to set: %v", err)
	}

	val, err := cache.Get(context.Background(), "key1")
	if err != nil {
		t.Fatalf("failed to get: %v", err)
	}
	if string(val) != "value1" {
		t.Fatalf("expected %q, got %s", "value1", string(val))
	}
}

func TestCache_GetMissing(t *testing.T) {
	cache := NewMemoryCache()

	_, err := cache.Get(context.Background(), "nonexistent")
	if err == nil {
		t.Fatal("expected error for missing key")
	}
}

func TestCache_SetAndGetMultiple(t *testing.T) {
	cache := NewMemoryCache()

	items := map[string]string{
		"key1": "value1",
		"key2": "value2",
		"key3": "value3",
	}

	for k, v := range items {
		if err := cache.Set(context.Background(), k, []byte(v), time.Minute); err != nil {
			t.Fatalf("failed to set %s: %v", k, err)
		}
	}

	for k, v := range items {
		val, err := cache.Get(context.Background(), k)
		if err != nil {
			t.Fatalf("failed to get %s: %v", k, err)
		}
		if string(val) != v {
			t.Fatalf("expected %q, got %q", v, string(val))
		}
	}
}

func TestCache_Exists(t *testing.T) {
	cache := NewMemoryCache()

	exists, err := cache.Exists(context.Background(), "nonexistent")
	if err != nil {
		t.Fatalf("failed to check existence: %v", err)
	}
	if exists {
		t.Fatal("expected false for non-existent key")
	}

	if err := cache.Set(context.Background(), "key1", []byte("value1"), time.Minute); err != nil {
		t.Fatalf("failed to set: %v", err)
	}

	exists, err = cache.Exists(context.Background(), "key1")
	if err != nil {
		t.Fatalf("failed to check existence: %v", err)
	}
	if !exists {
		t.Fatal("expected true for existing key")
	}
}

func TestCache_Delete(t *testing.T) {
	cache := NewMemoryCache()

	if err := cache.Set(context.Background(), "key1", []byte("value1"), time.Minute); err != nil {
		t.Fatalf("failed to set: %v", err)
	}

	if err := cache.Delete(context.Background(), "key1"); err != nil {
		t.Fatalf("failed to delete: %v", err)
	}

	_, err := cache.Get(context.Background(), "key1")
	if err == nil {
		t.Fatal("expected error for deleted key")
	}
}

func TestCache_Flush(t *testing.T) {
	cache := NewMemoryCache()

	if err := cache.Set(context.Background(), "key1", []byte("value1"), time.Minute); err != nil {
		t.Fatalf("failed to set key1: %v", err)
	}
	if err := cache.Set(context.Background(), "key2", []byte("value2"), time.Minute); err != nil {
		t.Fatalf("failed to set key2: %v", err)
	}

	if err := cache.Flush(context.Background()); err != nil {
		t.Fatalf("failed to flush: %v", err)
	}

	if _, err := cache.Get(context.Background(), "key1"); err == nil {
		t.Fatal("expected error after flush for key1")
	}
	if _, err := cache.Get(context.Background(), "key2"); err == nil {
		t.Fatal("expected error after flush for key2")
	}
}

func TestCache_TTLExpiration(t *testing.T) {
	cache := NewMemoryCache()

	if err := cache.Set(context.Background(), "key1", []byte("value1"), -time.Second); err != nil {
		t.Fatalf("failed to set: %v", err)
	}

	_, err := cache.Get(context.Background(), "key1")
	if err == nil {
		t.Fatal("expected error for expired key")
	}
}
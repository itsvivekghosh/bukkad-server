package redis

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

// getTestClient returns a Redis client for testing, or skips the test if Redis is not available.
func getTestClient(t *testing.T) *Client {
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		addr = "localhost:6379"
	}

	client := redis.NewClient(&redis.Options{
		Addr: addr,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		t.Skipf("Redis not available at %s: %v", addr, err)
	}

	return &Client{client: client}
}

func TestClient_SetAndGet(t *testing.T) {
	client := getTestClient(t)
	defer client.Close()

	if err := client.Set(context.Background(), "test:key1", "value1", time.Minute); err != nil {
		t.Fatalf("failed to set: %v", err)
	}

	val, err := client.Get(context.Background(), "test:key1")
	if err != nil {
		t.Fatalf("failed to get: %v", err)
	}
	if val != "value1" {
		t.Fatalf("expected value1, got %s", val)
	}
}

func TestClient_GetMissing(t *testing.T) {
	client := getTestClient(t)
	defer client.Close()

	_, err := client.Get(context.Background(), "test:nonexistent")
	if err == nil {
		t.Fatal("expected error for missing key")
	}
}

func TestClient_Delete(t *testing.T) {
	client := getTestClient(t)
	defer client.Close()

	err := client.Set(context.Background(), "test:key1", "value1", time.Minute)
	if err != nil {
		t.Fatalf("failed to set: %v", err)
	}

	err = client.Delete(context.Background(), "test:key1")
	if err != nil {
		t.Fatalf("failed to delete: %v", err)
	}

	_, err = client.Get(context.Background(), "test:key1")
	if err == nil {
		t.Fatal("expected error for deleted key")
	}
}

func TestClient_Exists(t *testing.T) {
	client := getTestClient(t)
	defer client.Close()

	err := client.Set(context.Background(), "test:key1", "value1", time.Minute)
	if err != nil {
		t.Fatalf("failed to set: %v", err)
	}

	exists, err := client.Exists(context.Background(), "test:key1")
	if err != nil {
		t.Fatalf("failed to check exists: %v", err)
	}
	if !exists {
		t.Fatal("expected key to exist")
	}

	exists, err = client.Exists(context.Background(), "test:nonexistent")
	if err != nil {
		t.Fatalf("failed to check exists: %v", err)
	}
	if exists {
		t.Fatal("expected key to not exist")
	}
}

func TestClient_IncrDecr(t *testing.T) {
	client := getTestClient(t)
	defer client.Close()

	// Use unique key to avoid conflicts with other tests
	counterKey := "test:counter:" + time.Now().Format("20060102150405.000000000")

	// Test Incr
	val, err := client.Incr(context.Background(), counterKey)
	if err != nil {
		t.Fatalf("failed to incr: %v", err)
	}
	if val != 1 {
		t.Fatalf("expected 1, got %d", val)
	}

	val, err = client.Incr(context.Background(), counterKey)
	if err != nil {
		t.Fatalf("failed to incr: %v", err)
	}
	if val != 2 {
		t.Fatalf("expected 2, got %d", val)
	}

	// Test Decr
	val, err = client.Decr(context.Background(), counterKey)
	if err != nil {
		t.Fatalf("failed to decr: %v", err)
	}
	if val != 1 {
		t.Fatalf("expected 1, got %d", val)
	}

	// Test IncrBy
	val, err = client.IncrBy(context.Background(), counterKey, 5)
	if err != nil {
		t.Fatalf("failed to incrby: %v", err)
	}
	if val != 6 {
		t.Fatalf("expected 6, got %d", val)
	}

	// Test DecrBy
	val, err = client.DecrBy(context.Background(), counterKey, 3)
	if err != nil {
		t.Fatalf("failed to decrby: %v", err)
	}
	if val != 3 {
		t.Fatalf("expected 3, got %d", val)
	}
}

func TestClient_HSetGet(t *testing.T) {
	client := getTestClient(t)
	defer client.Close()

	key := "test:hash:" + time.Now().Format("20060102150405.000000000")
	field := "field1"
	value := "value1"

	err := client.HSet(context.Background(), key, field, value)
	if err != nil {
		t.Fatalf("failed to hset: %v", err)
	}

	val, err := client.HGet(context.Background(), key, field)
	if err != nil {
		t.Fatalf("failed to hget: %v", err)
	}
	if val != value {
		t.Fatalf("expected %s, got %s", value, val)
	}
}

func TestClient_HGetAll(t *testing.T) {
	client := getTestClient(t)
	defer client.Close()

	key := "test:hash:" + time.Now().Format("20060102150405.000000000")

	err := client.HSet(context.Background(), key, "field1", "value1")
	if err != nil {
		t.Fatalf("failed to hset: %v", err)
	}
	err = client.HSet(context.Background(), key, "field2", "value2")
	if err != nil {
		t.Fatalf("failed to hset: %v", err)
	}

	vals, err := client.HGetAll(context.Background(), key)
	if err != nil {
		t.Fatalf("failed to hgetall: %v", err)
	}
	if len(vals) != 2 {
		t.Fatalf("expected 2 fields, got %d", len(vals))
	}
	if vals["field1"] != "value1" || vals["field2"] != "value2" {
		t.Fatalf("unexpected values: %v", vals)
	}
}

func TestClient_Expire(t *testing.T) {
	client := getTestClient(t)
	defer client.Close()

	key := "test:expire:" + time.Now().Format("20060102150405.000000000")
	err := client.Set(context.Background(), key, "value", time.Minute)
	if err != nil {
		t.Fatalf("failed to set: %v", err)
	}

	err = client.Expire(context.Background(), key, 2*time.Second)
	if err != nil {
		t.Fatalf("failed to expire: %v", err)
	}

	// Wait for expiration
	time.Sleep(3 * time.Second)

	_, err = client.Get(context.Background(), key)
	if err == nil {
		t.Fatal("expected key to be expired")
	}
}

func TestClient_TTL(t *testing.T) {
	client := getTestClient(t)
	defer client.Close()

	key := "test:ttl:" + time.Now().Format("20060102150405.000000000")
	err := client.Set(context.Background(), key, "value", 10*time.Second)
	if err != nil {
		t.Fatalf("failed to set: %v", err)
	}

	ttl, err := client.TTL(context.Background(), key)
	if err != nil {
		t.Fatalf("failed to get ttl: %v", err)
	}
	if ttl <= 0 || ttl > 10*time.Second {
		t.Fatalf("unexpected ttl: %v", ttl)
	}
}

func TestClient_Ping(t *testing.T) {
	client := getTestClient(t)
	defer client.Close()

	err := client.Ping(context.Background())
	if err != nil {
		t.Fatalf("failed to ping: %v", err)
	}
}

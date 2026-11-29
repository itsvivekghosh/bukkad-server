package cache

import (
	"context"
	"testing"
	"time"
)

func TestInvalidatePattern(t *testing.T) {
	c := NewMemoryCache()
	ctx := context.Background()
	_ = c.Set(ctx, "user:1", []byte("a"), time.Minute)
	_ = c.Set(ctx, "user:2", []byte("b"), time.Minute)
	_ = c.Set(ctx, "order:1", []byte("c"), time.Minute)

	n, err := Invalidate(ctx, c, "user:*")
	if err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatalf("expected 2 removed, got %d", n)
	}
	if _, err := c.Get(ctx, "order:1"); err != nil {
		t.Fatalf("order:1 should remain: %v", err)
	}
	if _, err := c.Get(ctx, "user:1"); err == nil {
		t.Fatal("user:1 should be gone")
	}
}

func TestInvalidatePrefix(t *testing.T) {
	c := NewMemoryCache()
	ctx := context.Background()
	_ = c.Set(ctx, "session:a", []byte("1"), time.Minute)
	_ = c.Set(ctx, "session:b", []byte("2"), time.Minute)
	_ = c.Set(ctx, "cart:1", []byte("3"), time.Minute)

	n, _ := InvalidatePrefix(ctx, c, "session:")
	if n != 2 {
		t.Fatalf("expected 2, got %d", n)
	}
}

func TestInvalidateAll(t *testing.T) {
	c := NewMemoryCache()
	ctx := context.Background()
	_ = c.Set(ctx, "x", []byte("1"), time.Minute)
	_ = c.Set(ctx, "y", []byte("2"), time.Minute)
	if err := InvalidateAll(ctx, c); err != nil {
		t.Fatal(err)
	}
	if len(Keys(c)) != 0 {
		t.Fatal("expected empty cache")
	}
}
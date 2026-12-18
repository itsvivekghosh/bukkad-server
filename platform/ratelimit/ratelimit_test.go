package ratelimit

import (
	"context"
	"testing"
	"time"
)

func TestMemoryLimiterAllowsUpToLimit(t *testing.T) {
	l := NewMemoryLimiter()
	ctx := context.Background()
	for i := 0; i < 3; i++ {
		ok, remaining, err := l.Allow(ctx, "k1", 3, time.Minute)
		if err != nil || !ok {
			t.Fatalf("request %d should be allowed: ok=%v err=%v", i, ok, err)
		}
		if remaining != int64(2-i) {
			t.Fatalf("remaining = %d, want %d", remaining, 2-i)
		}
	}
	ok, _, _ := l.Allow(ctx, "k1", 3, time.Minute)
	if ok {
		t.Fatal("4th request should be denied")
	}
	// Different key independent
	ok, _, _ = l.Allow(ctx, "k2", 3, time.Minute)
	if !ok {
		t.Fatal("different key should be allowed")
	}
}

func TestMemoryLimiterWindowExpiry(t *testing.T) {
	l := NewMemoryLimiter()
	now := time.Unix(1_000_000, 0)
	l.now = func() time.Time { return now }
	ctx := context.Background()
	for i := 0; i < 2; i++ {
		l.Allow(ctx, "k", 2, time.Second)
	}
	ok, _, _ := l.Allow(ctx, "k", 2, time.Second)
	if ok {
		t.Fatal("should be denied within window")
	}
	now = now.Add(2 * time.Second)
	ok, _, _ = l.Allow(ctx, "k", 2, time.Second)
	if !ok {
		t.Fatal("should be allowed after window expires")
	}
}

func TestAdaptiveLimiterShrinksOnErrors(t *testing.T) {
	base := NewMemoryLimiter()
	a := NewAdaptiveLimiter(base)
	ctx := context.Background()

	// Healthy observations grow factor; failures shrink it.
	a.Observe("k", 10*time.Millisecond, false, 100*time.Millisecond)
	if a.Factor("k") <= 1.0 {
		t.Fatalf("healthy traffic should grow factor, got %v", a.Factor("k"))
	}
	before := a.Factor("k")
	a.Observe("k", 500*time.Millisecond, true, 100*time.Millisecond)
	if a.Factor("k") >= before {
		t.Fatalf("bad latency/error should shrink factor: %v >= %v", a.Factor("k"), before)
	}

	// Allow still delegates with scaled limit.
	ok, _, err := a.Allow(ctx, "k", 10, time.Minute)
	if err != nil || !ok {
		t.Fatalf("adaptive allow failed: ok=%v err=%v", ok, err)
	}
}

package ratelimit

import (
	"testing"
	"time"
)

func TestRateLimiter(t *testing.T) {
	rl := NewLimiter(10, time.Minute)

	// Should allow requests up to limit
	for i := 0; i < 10; i++ {
		if !rl.Allow("user-1") {
			t.Fatalf("expected request %d to be allowed", i+1)
		}
	}

	// 11th request should be rate limited
	if rl.Allow("user-1") {
		t.Fatal("expected rate limit after 10 requests")
	}
}

func TestRateLimiter_DifferentKeys(t *testing.T) {
	rl := NewLimiter(1, time.Minute)

	// Different keys should have separate limits
	if !rl.Allow("user-1") {
		t.Fatal("expected user-1 to be allowed")
	}
	if rl.Allow("user-1") {
		t.Fatal("expected user-1 to be rate limited after 1 request")
	}
	if !rl.Allow("user-2") {
		t.Fatal("expected user-2 to be allowed")
	}
}

func TestRateLimiter_Reset(t *testing.T) {
	rl := NewLimiter(1, time.Minute)

	if !rl.Allow("user-1") {
		t.Fatal("expected user-1 to be allowed")
	}
	if rl.Allow("user-1") {
		t.Fatal("expected user-1 to be rate limited")
	}

	rl.Reset("user-1")
	if !rl.Allow("user-1") {
		t.Fatal("expected user-1 to be allowed after reset")
	}
}

func TestRateLimiter_Remaining(t *testing.T) {
	rl := NewLimiter(5, time.Minute)

	if rl.Remaining("user-1") != 5 {
		t.Fatalf("expected remaining 5, got %d", rl.Remaining("user-1"))
	}

	if !rl.Allow("user-1") {
		t.Fatal("expected request to be allowed")
	}
	if rl.Remaining("user-1") != 4 {
		t.Fatalf("expected remaining 4, got %d", rl.Remaining("user-1"))
	}
}
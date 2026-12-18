package middleware

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	gatewayRedis "github.com/bhukkad/gateway/internal/redis"
	"github.com/gofiber/fiber/v2"
)

// testRedisClient returns a gateway Redis client against a local Redis
// (DB 15), skipping the test when Redis is unavailable.
func testRedisClient(t *testing.T) *gatewayRedis.Client {
	t.Helper()
	cfg := gatewayRedis.DefaultConfig()
	cfg.Host = "127.0.0.1"
	cfg.Port = 6379
	cfg.DB = 15
	client, err := gatewayRedis.NewClient(cfg)
	if err != nil {
		t.Skipf("redis unavailable: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := client.Ping(ctx); err != nil {
		t.Skipf("redis unavailable: %v", err)
	}
	t.Cleanup(func() {
		_ = client.Universal().FlushDB(context.Background()).Err()
		_ = client.Close()
	})
	return client
}

// Concurrent misses for the same hot key must coalesce: only the lock
// holder fetches upstream; the rest serve the populated cache entry.
func TestCacheMiddleware_StampedeLockCoalescesMisses(t *testing.T) {
	client := testRedisClient(t)

	var upstreamHits atomic.Int64
	app := fiber.New()
	app.Use(NewCacheMiddleware(DefaultCacheConfig(client)))
	app.Get("/api/v1/restaurants", func(c *fiber.Ctx) error {
		upstreamHits.Add(1)
		time.Sleep(250 * time.Millisecond)
		return c.JSON(fiber.Map{"ok": true})
	})

	const workers = 12
	start := make(chan struct{})
	var wg sync.WaitGroup
	statuses := make([]int, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			req := httptest.NewRequest(http.MethodGet, "/api/v1/restaurants?page=1", nil)
			resp, err := app.Test(req, 10000)
			if err != nil {
				statuses[i] = -1
				return
			}
			_, _ = io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
			statuses[i] = resp.StatusCode
		}(i)
	}
	close(start)
	wg.Wait()

	for i, s := range statuses {
		if s != http.StatusOK {
			t.Fatalf("worker %d status = %d, want 200 (all: %v)", i, s, statuses)
		}
	}
	if hits := upstreamHits.Load(); hits > 2 {
		t.Fatalf("upstream fetched %d times for %d concurrent misses, want coalesced to ~1", hits, workers)
	}
}

func TestAccountLockout_CountsFailuresOnlyAndLocks(t *testing.T) {
	client := testRedisClient(t)

	var loginStatus atomic.Int64
	loginStatus.Store(http.StatusUnauthorized)

	app := fiber.New()
	app.Use(NewAccountLockoutMiddleware(DefaultAccountLockoutConfig(client)))
	app.Post("/api/v1/auth/login", func(c *fiber.Ctx) error {
		return c.Status(int(loginStatus.Load())).JSON(fiber.Map{"status": int(loginStatus.Load())})
	})
	app.Get("/api/v1/restaurants", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"ok": true})
	})

	doLogin := func() (int, error) {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", nil)
		req.Header.Set("X-Forwarded-For", "203.0.113.77")
		resp, err := app.Test(req)
		if err != nil {
			return -1, err
		}
		_, _ = io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		return resp.StatusCode, nil
	}

	// Non-login traffic is never locked out.
	for i := 0; i < 8; i++ {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/restaurants", nil)
		resp, err := app.Test(req)
		if err != nil || resp.StatusCode != http.StatusOK {
			t.Fatalf("non-login request %d: err=%v status=%v", i, err, resp.Status)
		}
		resp.Body.Close()
	}

	// Failures count; the account locks after MaxAttempts (5).
	for i := 1; i <= 5; i++ {
		status, err := doLogin()
		if err != nil || status != http.StatusUnauthorized {
			t.Fatalf("failed login %d: err=%v status=%d", i, err, status)
		}
	}
	status, err := doLogin()
	if err != nil || status != http.StatusTooManyRequests {
		t.Fatalf("6th failed login: err=%v status=%d, want 429", err, status)
	}

	// Even correct credentials are refused while locked.
	loginStatus.Store(http.StatusOK)
	status, err = doLogin()
	if err != nil || status != http.StatusTooManyRequests {
		t.Fatalf("locked login with good credentials: err=%v status=%d, want 429", err, status)
	}

	// After lock expiry (simulated by clearing keys), a success resets
	// the counter: one subsequent failure must not re-lock.
	// Clear lockout keys regardless of the exact key generator output.
	iter := client.Universal().Scan(context.Background(), 0, "gateway:lockout:*", 100).Iterator()
	for iter.Next(context.Background()) {
		_ = client.Universal().Del(context.Background(), iter.Val()).Err()
	}
	status, err = doLogin()
	if err != nil || status != http.StatusOK {
		t.Fatalf("post-unlock login: err=%v status=%d, want 200", err, status)
	}
	loginStatus.Store(http.StatusUnauthorized)
	status, err = doLogin()
	if err != nil || status != http.StatusUnauthorized {
		t.Fatalf("first failure after reset: err=%v status=%d, want 401 (counter was reset)", err, status)
	}
}

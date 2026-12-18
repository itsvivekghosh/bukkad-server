package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	platformjwt "github.com/bhukkad/platform/auth/jwt"
	"github.com/bhukkad/platform/cache"
	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
)

func resetGlobals(t *testing.T) {
	t.Helper()
	oldCache, oldRedis, oldToken := cacheService, redisClient, tokenService
	t.Cleanup(func() { cacheService, redisClient, tokenService = oldCache, oldRedis, oldToken })
	db = nil
	redisClient = nil
	cacheService = nil
	tokenService = nil
}

func testApp() *fiber.App {
	app := fiber.New()
	app.Get("/health", GetCacheHealth)
	app.Get("/stats", GetCacheStats)
	app.Get("/status", GetPlatformStatus)
	admin := app.Group("/admin", AdminAuthMiddleware())
	admin.Delete("/clear", ClearCache)
	admin.Delete("/clear/*", ClearCachePattern)
	return app
}

func doReq(t *testing.T, app *fiber.App, method, path, auth string) (int, map[string]interface{}) {
	t.Helper()
	req := httptest.NewRequest(method, path, nil)
	if auth != "" {
		req.Header.Set("Authorization", auth)
	}
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	defer resp.Body.Close()
	var out map[string]interface{}
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

func TestEnvIntOr(t *testing.T) {
	cases := []struct {
		val  string
		set  bool
		def  int
		want int
	}{
		{"", false, 200, 200},
		{"42", true, 200, 42},
		{"0", true, 200, 200},
		{"-5", true, 200, 200},
		{"abc", true, 200, 200},
		{"7x", true, 200, 7},
	}
	for _, tc := range cases {
		if tc.set {
			t.Setenv("TEST_INT_KEY_X", tc.val)
		} else {
			t.Setenv("TEST_INT_KEY_X", "")
		}
		if got := envIntOr("TEST_INT_KEY_X", tc.def); got != tc.want {
			t.Errorf("envIntOr(%q)=%d want %d", tc.val, got, tc.want)
		}
	}
}

func TestGetReadReplicaDSNs(t *testing.T) {
	t.Setenv("REPLICA_DSN1", "")
	t.Setenv("REPLICA_DSN2", "")
	t.Setenv("REPLICA_DSN3", "")
	if got := getReadReplicaDSNs(); len(got) != 0 {
		t.Fatalf("expected empty, got %v", got)
	}
	t.Setenv("REPLICA_DSN1", "postgres://r1")
	t.Setenv("REPLICA_DSN3", "postgres://r3")
	got := getReadReplicaDSNs()
	if len(got) != 2 || got[0] != "postgres://r1" || got[1] != "postgres://r3" {
		t.Fatalf("unexpected replicas %v", got)
	}
}

func TestPublicHandlersNilGlobals(t *testing.T) {
	resetGlobals(t)
	app := testApp()
	code, body := doReq(t, app, http.MethodGet, "/health", "")
	if code != 200 || body["status"] != "ok" {
		t.Fatalf("health: %d %v", code, body)
	}
	code, body = doReq(t, app, http.MethodGet, "/stats", "")
	if code != 200 || body["status"] != "ok" {
		t.Fatalf("stats: %d %v", code, body)
	}
	code, body = doReq(t, app, http.MethodGet, "/status", "")
	if code != 200 || body["status"] != "ok" || body["message"] != "Platform status" {
		t.Fatalf("status: %d %v", code, body)
	}
}

func TestPublicHandlersDeadRedis(t *testing.T) {
	resetGlobals(t)
	redisClient = redis.NewClient(&redis.Options{Addr: "127.0.0.1:1", DialTimeout: 100 * time.Millisecond, MaxRetries: 0})
	defer redisClient.Close()
	app := testApp()
	code, body := doReq(t, app, http.MethodGet, "/health", "")
	if code != 200 || body["status"] != "degraded" || body["redis"] != "unavailable" {
		t.Fatalf("health dead redis: %d %v", code, body)
	}
	code, body = doReq(t, app, http.MethodGet, "/stats", "")
	if code != 200 {
		t.Fatalf("stats: %d %v", code, body)
	}
	local := cache.NewLocalCache(100, time.Minute, nil)
	redisCache := cache.NewRedisCache(redisClient, "platform-lib", time.Minute)
	cacheService = cache.NewMultiLevelCache(local, redisCache)
	code, body = doReq(t, app, http.MethodGet, "/stats", "")
	if code != 200 || body["status"] != "ok" {
		t.Fatalf("stats2: %d %v", code, body)
	}
	if _, ok := body["redis_info"]; ok {
		t.Fatalf("unexpected redis_info on dead redis")
	}
}

func TestAdminAuthMiddlewareBranches(t *testing.T) {
	resetGlobals(t)
	app := testApp()

	code, _ := doReq(t, app, http.MethodDelete, "/admin/clear", "")
	if code != 401 {
		t.Fatalf("no auth header: %d", code)
	}
	code, _ = doReq(t, app, http.MethodDelete, "/admin/clear", "Token abc")
	if code != 401 {
		t.Fatalf("bad scheme: %d", code)
	}
	code, _ = doReq(t, app, http.MethodDelete, "/admin/clear", "Bearer")
	if code != 401 {
		t.Fatalf("bearer no token: %d", code)
	}
}

func TestAdminAuthMiddlewareWithTokens(t *testing.T) {
	resetGlobals(t)
	t.Setenv("JWT_SIGNING_KEY", "test-secret-key")
	t.Setenv("JWT_PRIVATE_KEY", "test-secret-key")
	ts := platformjwt.NewTokenService("test-secret-key", "bhukkad-auth", "bhukkad-platform", 15*time.Minute, 7*24*time.Hour)
	tokenService = &ts
	ctx := context.Background()

	adminTok, err := ts.GenerateAccessToken(ctx, &platformjwt.Claims{UserID: "u1", TenantID: "t1", Roles: []string{"admin"}, Permissions: []string{"cache:clear"}})
	if err != nil {
		t.Fatalf("generate admin tok: %v", err)
	}
	superTok, err := ts.GenerateAccessToken(ctx, &platformjwt.Claims{UserID: "u2", Roles: []string{"super_admin"}})
	if err != nil {
		t.Fatalf("generate super tok: %v", err)
	}
	userTok, err := ts.GenerateAccessToken(ctx, &platformjwt.Claims{UserID: "u3", Roles: []string{"user"}})
	if err != nil {
		t.Fatalf("generate user tok: %v", err)
	}

	app := testApp()
	code, _ := doReq(t, app, http.MethodDelete, "/admin/clear", "Bearer garbage")
	if code != 401 {
		t.Fatalf("invalid token: %d", code)
	}
	code, _ = doReq(t, app, http.MethodDelete, "/admin/clear", "Bearer "+userTok)
	if code != 403 {
		t.Fatalf("non-admin: %d", code)
	}
	code, _ = doReq(t, app, http.MethodDelete, "/admin/clear", "Bearer "+adminTok)
	if code != 503 {
		t.Fatalf("admin clear nil cache: %d", code)
	}
	code, _ = doReq(t, app, http.MethodDelete, "/admin/clear/foo", "Bearer "+superTok)
	if code != 503 {
		t.Fatalf("superadmin pattern nil cache: %d", code)
	}
}

func TestClearCacheWithLocalCache(t *testing.T) {
	resetGlobals(t)
	t.Setenv("JWT_SIGNING_KEY", "test-secret-key")
	t.Setenv("JWT_PRIVATE_KEY", "test-secret-key")
	ts := platformjwt.NewTokenService("test-secret-key", "bhukkad-auth", "bhukkad-platform", 15*time.Minute, 7*24*time.Hour)
	tokenService = &ts
	adminTok, err := ts.GenerateAccessToken(context.Background(), &platformjwt.Claims{UserID: "u1", Roles: []string{"admin"}})
	if err != nil {
		t.Fatalf("tok: %v", err)
	}
	dead := redis.NewClient(&redis.Options{Addr: "127.0.0.1:1", DialTimeout: 100 * time.Millisecond, MaxRetries: 0})
	defer dead.Close()
	local := cache.NewLocalCache(100, time.Minute, nil)
	cacheService = cache.NewMultiLevelCache(local, cache.NewRedisCache(dead, "platform-lib", time.Minute))

	app := testApp()
	code, body := doReq(t, app, http.MethodDelete, "/admin/clear", "Bearer "+adminTok)
	if code != 200 || !strings.Contains(toStr(body["message"]), "Cache cleared") {
		t.Fatalf("clear: %d %v", code, body)
	}
	code, body = doReq(t, app, http.MethodDelete, "/admin/clear/user:*", "Bearer "+adminTok)
	if code != 200 || body["pattern"] != "user:*" {
		t.Fatalf("clear pattern: %d %v", code, body)
	}
}

func TestAdminAuthMiddleware_ExpiredToken(t *testing.T) {
	resetGlobals(t)
	t.Setenv("JWT_SIGNING_KEY", "test-secret-key")
	t.Setenv("JWT_PRIVATE_KEY", "test-secret-key")
	ts := platformjwt.NewTokenService("test-secret-key", "bhukkad-auth", "bhukkad-platform", 0, 7*24*time.Hour)
	tokenService = &ts
	ctx := context.Background()

	expiredTok, err := ts.GenerateAccessToken(ctx, &platformjwt.Claims{UserID: "u1", Roles: []string{"admin"}})
	if err != nil {
		t.Fatalf("generate expired tok: %v", err)
	}

	// Wait for token to expire (accessExpiry=0 means it expires immediately)
	time.Sleep(10 * time.Millisecond)

	app := testApp()
	code, _ := doReq(t, app, http.MethodDelete, "/admin/clear", "Bearer "+expiredTok)
	if code != 401 {
		t.Fatalf("expired token should be 401: %d", code)
	}
}

func TestAdminAuthMiddleware_WrongIssuer(t *testing.T) {
	resetGlobals(t)
	t.Setenv("JWT_SIGNING_KEY", "test-secret-key")
	t.Setenv("JWT_PRIVATE_KEY", "test-secret-key")

	// Create token with wrong issuer
	wrongIssuerTS := platformjwt.NewTokenService("test-secret-key", "wrong-issuer", "bhukkad-platform", 15*time.Minute, 7*24*time.Hour)
	ctx := context.Background()
	tok, err := wrongIssuerTS.GenerateAccessToken(ctx, &platformjwt.Claims{UserID: "u1", Roles: []string{"admin"}})
	if err != nil {
		t.Fatalf("generate tok: %v", err)
	}

	// Validate with correct issuer
	correctTS := platformjwt.NewTokenService("test-secret-key", "bhukkad-auth", "bhukkad-platform", 15*time.Minute, 7*24*time.Hour)
	tokenService = &correctTS

	app := testApp()
	code, _ := doReq(t, app, http.MethodDelete, "/admin/clear", "Bearer "+tok)
	if code != 401 {
		t.Fatalf("wrong issuer should be 401: %d", code)
	}
}

func TestAdminAuthMiddleware_WrongAudience(t *testing.T) {
	resetGlobals(t)
	t.Setenv("JWT_SIGNING_KEY", "test-secret-key")
	t.Setenv("JWT_PRIVATE_KEY", "test-secret-key")

	// Create token with wrong audience
	wrongAudienceTS := platformjwt.NewTokenService("test-secret-key", "bhukkad-auth", "wrong-audience", 15*time.Minute, 7*24*time.Hour)
	ctx := context.Background()
	tok, err := wrongAudienceTS.GenerateAccessToken(ctx, &platformjwt.Claims{UserID: "u1", Roles: []string{"admin"}})
	if err != nil {
		t.Fatalf("generate tok: %v", err)
	}

	// Validate with correct audience
	correctTS := platformjwt.NewTokenService("test-secret-key", "bhukkad-auth", "bhukkad-platform", 15*time.Minute, 7*24*time.Hour)
	tokenService = &correctTS

	app := testApp()
	code, _ := doReq(t, app, http.MethodDelete, "/admin/clear", "Bearer "+tok)
	if code != 401 {
		t.Fatalf("wrong audience should be 401: %d", code)
	}
}

func TestClearCachePattern(t *testing.T) {
	resetGlobals(t)
	t.Setenv("JWT_SIGNING_KEY", "test-secret-key")
	t.Setenv("JWT_PRIVATE_KEY", "test-secret-key")
	ts := platformjwt.NewTokenService("test-secret-key", "bhukkad-auth", "bhukkad-platform", 15*time.Minute, 7*24*time.Hour)
	tokenService = &ts
	adminTok, err := ts.GenerateAccessToken(context.Background(), &platformjwt.Claims{UserID: "u1", Roles: []string{"admin"}})
	if err != nil {
		t.Fatalf("tok: %v", err)
	}
	local := cache.NewLocalCache(100, time.Minute, nil)
	dead := redis.NewClient(&redis.Options{Addr: "127.0.0.1:1", DialTimeout: 100 * time.Millisecond, MaxRetries: 0})
	defer dead.Close()
	cacheService = cache.NewMultiLevelCache(local, cache.NewRedisCache(dead, "platform-lib", time.Minute))

	app := testApp()
	code, body := doReq(t, app, http.MethodDelete, "/admin/clear/tenant:123:*", "Bearer "+adminTok)
	if code != 200 || body["pattern"] != "tenant:123:*" {
		t.Fatalf("clear pattern: %d %v", code, body)
	}
}

func TestClearCacheWithWorkingRedis(t *testing.T) {
	resetGlobals(t)
	t.Setenv("JWT_SIGNING_KEY", "test-secret-key")
	t.Setenv("JWT_PRIVATE_KEY", "test-secret-key")
	ts := platformjwt.NewTokenService("test-secret-key", "bhukkad-auth", "bhukkad-platform", 15*time.Minute, 7*24*time.Hour)
	tokenService = &ts
	adminTok, err := ts.GenerateAccessToken(context.Background(), &platformjwt.Claims{UserID: "u1", Roles: []string{"admin"}})
	if err != nil {
		t.Fatalf("tok: %v", err)
	}
	local := cache.NewLocalCache(100, time.Minute, nil)
	redisCache := cache.NewRedisCache(redis.NewClient(&redis.Options{Addr: "127.0.0.1:1", DialTimeout: 100 * time.Millisecond, MaxRetries: 0}), "platform-lib", time.Minute)
	cacheService = cache.NewMultiLevelCache(local, redisCache)

	app := testApp()
	code, body := doReq(t, app, http.MethodDelete, "/admin/clear", "Bearer "+adminTok)
	if code != 200 || !strings.Contains(toStr(body["message"]), "Cache cleared") {
		t.Fatalf("clear: %d %v", code, body)
	}
}

func toStr(v interface{}) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}
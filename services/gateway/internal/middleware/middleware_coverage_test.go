package middleware

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	gatewayRedis "github.com/bhukkad/gateway/internal/redis"
	"github.com/bhukkad/platform/featureflag"
	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// deadRedisClient wraps a go-redis client pointing at a refused port so
// Redis-backed paths fail fast instead of skipping.
func deadRedisClient() *gatewayRedis.Client {
	c := redis.NewClient(&redis.Options{
		Addr:            "127.0.0.1:1",
		DialTimeout:     50 * time.Millisecond,
		ReadTimeout:     50 * time.Millisecond,
		WriteTimeout:    50 * time.Millisecond,
		MaxRetries:      0,
		MinRetryBackoff: time.Millisecond,
		MaxRetryBackoff: 5 * time.Millisecond,
	})
	return &gatewayRedis.Client{Client: c}
}

func doReq(t *testing.T, app *fiber.App, method, path string, headers map[string]string, body string) *http.Response {
	t.Helper()
	var rdr io.Reader
	if body != "" {
		rdr = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, rdr)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := app.Test(req, 10000)
	require.NoError(t, err)
	return resp
}

func readBody(t *testing.T, resp *http.Response) string {
	t.Helper()
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return string(b)
}

// ---- pure helpers ----

func TestHelpers_SimpleHash(t *testing.T) {
	assert.Equal(t, 0, simpleHash(""))
	assert.NotEqual(t, simpleHash("a"), simpleHash("b"))
	assert.GreaterOrEqual(t, simpleHash("some longer string to overflow maybe"), 0)
}

func TestHelpers_Pointers(t *testing.T) {
	assert.True(t, *ptrBool(true))
	assert.False(t, *ptrBool(false))
	assert.Equal(t, 42, *ptrInt(42))
	assert.Equal(t, "x", *ptrString("x"))
}

func TestHelpers_ExtractServiceName(t *testing.T) {
	assert.Equal(t, "catalog-service", extractServiceName("/api/v1/catalog/menu"))
	assert.Equal(t, "identity-service", extractServiceName("/api/v1/identity/login"))
	assert.Equal(t, "", extractServiceName("/health"))
	assert.Equal(t, "", extractServiceName("/api"))
	assert.Equal(t, "", extractServiceName("/"))
	assert.Equal(t, "", extractServiceName(""))
}

func TestHelpers_IsHopByHopHeader(t *testing.T) {
	for _, h := range []string{"Connection", "keep-alive", "Proxy-Authorization", "TE", "Trailers", "Transfer-Encoding", "Upgrade", "proxy-authenticate"} {
		assert.True(t, isHopByHopHeader(h), h)
	}
	assert.False(t, isHopByHopHeader("Content-Type"))
	assert.False(t, isHopByHopHeader("Authorization"))
}

func TestHelpers_IsSuccessStatus(t *testing.T) {
	assert.True(t, isSuccessStatus(200, nil))
	assert.True(t, isSuccessStatus(204, []int{500}))
	assert.False(t, isSuccessStatus(500, []int{500, 502}))
	assert.True(t, isSuccessStatus(500, nil)) // not in retry list -> considered success
	assert.True(t, isSuccessStatus(404, []int{500}))
	assert.False(t, isSuccessStatus(503, []int{503}))
}

func TestHelpers_ShortRedisCtx(t *testing.T) {
	ctx, cancel := shortRedisCtx(nil, time.Second)
	defer cancel()
	assert.NotNil(t, ctx)
	ctx2, cancel2 := shortRedisCtx(context.Background(), time.Second)
	defer cancel2()
	assert.NotNil(t, ctx2)
}

func TestHelpers_CookieSignKey(t *testing.T) {
	t.Setenv("GATEWAY_COOKIE_SIGN_KEY", "test-key")
	assert.Equal(t, "test-key", cookieSignKey())
	t.Setenv("GATEWAY_COOKIE_SIGN_KEY", "")
	t.Setenv("APP_ENV", "test")
	k := cookieSignKey()
	assert.Len(t, k, 64)
}

func TestHelpers_ParseCookiesAndString(t *testing.T) {
	got := parseCookies("session=abc; Domain=example.com; Path=/api; Max-Age=3600; Secure; HttpOnly; SameSite=Lax\nempty=\nbroken-line\n; Max-Age=5")
	require.Len(t, got, 2)
	assert.Equal(t, "abc", got[0].Value)
	s := got[0].String()
	assert.Contains(t, s, "session=abc")
	assert.Contains(t, s, "Domain=example.com")
	assert.Contains(t, s, "Path=/api")
	assert.Contains(t, s, "Max-Age=3600")
	assert.Contains(t, s, "Secure")
	assert.Contains(t, s, "HttpOnly")
	assert.Contains(t, s, "SameSite=Lax")

	neg := &parsedCookie{Name: "n", Value: "v", MaxAge: -1}
	assert.Contains(t, neg.String(), "Max-Age=0")
	zero := &parsedCookie{Name: "n", Value: "v"}
	assert.NotContains(t, zero.String(), "Max-Age")
	assert.Equal(t, 0, len(parseCookies("")))
	assert.Equal(t, 0, len(parseCookies("\n\n")))
	// attributes without values / unknown attrs
	weird := parseCookies("a=b; Unknown=zzz; Secure; Max-Age=notanumber")
	require.Len(t, weird, 1)
	assert.True(t, weird[0].Secure)
}

func TestHelpers_SignCookieValue(t *testing.T) {
	a := signCookieValue("v", "k")
	b := signCookieValue("v", "k")
	assert.Equal(t, a, b)
	assert.True(t, strings.HasPrefix(a, "v."))
	assert.NotEqual(t, a, signCookieValue("v", "other"))
}

func TestHelpers_RewriteCookies(t *testing.T) {
	cfg := CookieRewriteConfig{
		Secure: true, SameSite: "Strict", Path: "/app", HttpOnly: true, MaxAge: 100,
		SignKey: "secret",
		RewriteRules: []CookieRewriteRule{
			{Name: "session", NewName: "sid", Sign: true},
			{Name: "plain"},
			{Name: "*", Secure: ptrBool(false), SameSite: ptrString("None"), Domain: ptrString("d.com"), Path: ptrString("/x"), HttpOnly: ptrBool(false), MaxAge: ptrInt(5)},
		},
	}
	out := rewriteCookies("session=abc; Path=/\nplain=xyz\nother=1", cfg)
	lines := strings.Split(out, "\n")
	require.Len(t, lines, 3)
	assert.Contains(t, lines[0], "sid=abc.")
	assert.Contains(t, lines[0], "Path=/app")
	assert.Contains(t, lines[0], "Secure")
	assert.Contains(t, lines[1], "plain=xyz")
	assert.Contains(t, lines[1], "SameSite=Strict")
	assert.NotContains(t, lines[2], "Secure")
	assert.Contains(t, lines[2], "Domain=d.com")
	assert.Contains(t, lines[2], "Max-Age=5")

	// sign disabled when no key
	cfg.SignKey = ""
	out2 := rewriteCookies("session=abc", cfg)
	assert.Contains(t, out2, "sid=abc;")
	// empty input
	assert.Equal(t, "", rewriteCookies("", cfg))
}

func TestHelpers_ValidateStreamEvents(t *testing.T) {
	cfg := DefaultStreamValidationConfig()
	ok := []byte("data: {\"type\":\"message\",\"data\":{}}\n\n")
	assert.NoError(t, validateStreamEvents(ok, cfg))
	assert.NoError(t, validateStreamEvents([]byte(""), cfg))
	assert.NoError(t, validateStreamEvents([]byte("\n\n\n"), cfg))
	// missing data
	assert.Error(t, validateStreamEvents([]byte("event: ping\n\n"), cfg))
	// invalid json
	assert.Error(t, validateStreamEvents([]byte("data: not-json\n\n"), cfg))
	// missing required field
	assert.Error(t, validateStreamEvents([]byte("data: {\"type\":\"x\"}\n\n"), cfg))
	// oversize
	small := StreamValidationConfig{MaxEventSize: 5}
	assert.Error(t, validateStreamEvents([]byte("data: hello\n\n"), small))
	// JSON validation off
	off := StreamValidationConfig{MaxEventSize: 1 << 20, ValidateJSON: false}
	assert.NoError(t, validateStreamEvents([]byte("data: plain-text\n\n"), off))
	// empty data value with validation on: skipped
	assert.NoError(t, validateStreamEvents([]byte("data:\n\n"), cfg))
}

func TestHelpers_ExtractAPIVersion(t *testing.T) {
	assert.Equal(t, "v1", extractAPIVersion("/api/v1/foo"))
	assert.Equal(t, "v2", extractAPIVersion("/api/v2"))
	assert.Equal(t, "", extractAPIVersion("/health"))
	assert.Equal(t, "", extractAPIVersion("/api"))
	assert.Equal(t, "", extractAPIVersion(""))
	assert.Equal(t, "", extractAPIVersion("/other/v1/x"))
}

func TestHelpers_CanonicalQueryAndCacheKey(t *testing.T) {
	app := fiber.New()
	app.Get("/probe", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"q": canonicalQueryString(c), "k": defaultCacheKeyGenerator(c)})
	})
	resp := doReq(t, app, "GET", "/probe?b=2&a=1&a=0", map[string]string{"Accept": "application/json", "Accept-Encoding": "gzip", "Authorization": "Bearer secret-token"}, "")
	body := readBody(t, resp)
	var m map[string]string
	require.NoError(t, json.Unmarshal([]byte(body), &m))
	assert.Equal(t, "a=0&a=1&b=2", m["q"])
	assert.Contains(t, m["k"], "GET|/probe")
	assert.Contains(t, m["k"], "q:a=0&a=1&b=2")
	assert.Contains(t, m["k"], "Accept:application/json")
	assert.Contains(t, m["k"], "auth:")
	assert.NotContains(t, m["k"], "secret-token")

	resp2 := doReq(t, app, "GET", "/probe", nil, "")
	var m2 map[string]string
	require.NoError(t, json.Unmarshal([]byte(readBody(t, resp2)), &m2))
	assert.Equal(t, "", m2["q"])
}

func TestHelpers_ExtractClientInfoAndForwarded(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(42), Subject: pkix.Name{CommonName: "svc-a"}, DNSNames: []string{"a.local"}, NotBefore: time.Now(), NotAfter: time.Now().Add(time.Hour)}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	require.NoError(t, err)
	cert, err := x509.ParseCertificate(der)
	require.NoError(t, err)
	info := extractClientInfo(cert)
	assert.Equal(t, "svc-a", info.Subject)
	assert.Equal(t, "42", info.SerialNumber)
	assert.False(t, info.Verified)

	hdr := "By=spiffe; Subject=CN=forwarded-svc; Cert=" + base64.StdEncoding.EncodeToString(der)
	fwd := parseForwardedClientCert(hdr)
	assert.Equal(t, "svc-a", fwd.Subject) // cert parse overwrites subject
	assert.True(t, fwd.Verified)

	only := parseForwardedClientCert("Subject=CN=only-subject")
	assert.Equal(t, "CN=only-subject", only.Subject)
	assert.False(t, only.Verified)

	bad := parseForwardedClientCert("Cert=!!!not-base64!!!")
	assert.Equal(t, "", bad.Subject)
	empty := parseForwardedClientCert("")
	assert.Equal(t, "", empty.Subject)
}

// ---- defaults ----

func TestDefaultConfigs(t *testing.T) {
	dead := deadRedisClient()
	defer dead.Close()

	rl := DefaultRateLimitConfig(dead)
	assert.True(t, rl.PerTenant && rl.PerUser && rl.PerIP)
	assert.Equal(t, 10000, rl.RequestsPerWindow)
	assert.NotNil(t, rl.RateLimitConfig.KeyGenerator)
	assert.NotNil(t, rl.RateLimitConfig.RedisClient)

	app := fiber.New()
	app.Get("/k", func(c *fiber.Ctx) error { return c.SendString(rl.RateLimitConfig.KeyGenerator(c)) })
	app.Get("/k2", func(c *fiber.Ctx) error { return c.SendString(rl.RateLimitConfig.KeyGenerator(c)) })
	r1 := doReq(t, app, "GET", "/k", map[string]string{"Authorization": "Bearer abc"}, "")
	b1 := readBody(t, r1)
	assert.True(t, strings.HasPrefix(b1, "user:"), b1)
	r2 := doReq(t, app, "GET", "/k2", nil, "")
	assert.True(t, strings.HasPrefix(readBody(t, r2), "ip:"))

	al := DefaultAccountLockoutConfig(dead)
	assert.Equal(t, 5, al.MaxAttempts)
	// key generator via handler
	app2 := fiber.New()
	app2.Post("/login", func(c *fiber.Ctx) error { return c.SendString(al.KeyGenerator(c)) })
	r3 := doReq(t, app2, "POST", "/login", map[string]string{"X-Forwarded-For": "203.0.113.9"}, `{"email":"  User@Example.COM "}`)
	assert.Contains(t, readBody(t, r3), "email:user@example.com:ip:")
	r4 := doReq(t, app2, "POST", "/login", nil, `{"nope":1}`)
	assert.True(t, strings.HasPrefix(readBody(t, r4), "ip:"))

	cc := DefaultCacheConfig(dead)
	assert.Equal(t, "gateway:cache", cc.KeyPrefix)
	assert.True(t, cc.WriteOnMiss && cc.CacheControl)

	ff := DefaultFeatureFlagConfig(featureflag.NewInMemoryStore())
	assert.NotNil(t, ff.Evaluator)
	assert.Equal(t, "gateway:featureflag", ff.KeyPrefix)

	ks := DefaultKillSwitchConfig(dead)
	assert.Equal(t, KillSwitchActionBlock, ks.DefaultAction)
	assert.Equal(t, 10*time.Second, ks.RefreshInterval)

	sse := DefaultSSERewriteConfig()
	assert.Equal(t, 3, len(sse.Rules))
	assert.True(t, sse.StripPrefix)

	ck := DefaultCookieRewriteConfig("k")
	assert.Equal(t, 3, len(ck.RewriteRules))

	rs := DefaultResponseSizeConfig()
	assert.Equal(t, int64(10*1024*1024), rs.MaxSize)

	cors := DefaultCORSDedupeConfig()
	assert.Equal(t, "union", cors.MergePolicy)
	assert.NotEmpty(t, cors.AllowedOrigins)

	hedge := DefaultHedgingConfig()
	assert.Contains(t, hedge.Services, "identity-service")
	assert.NotNil(t, hedge.KeyGenerator)

	sv := DefaultStreamValidationConfig()
	assert.Equal(t, 64*1024, sv.MaxEventSize)

	em := DefaultErrorMappingConfig()
	assert.Contains(t, em.Mappings, 500)
	assert.Equal(t, 502, em.Mappings[500].MappedStatus)
	assert.Equal(t, 504, em.Mappings[408].MappedStatus)

	dep := DefaultAPIDeprecationConfig()
	assert.True(t, dep.Versions["v1"].Deprecated)
	assert.False(t, dep.Versions["v2"].Deprecated)

	mtls := DefaultMTLSConfig()
	assert.False(t, mtls.VerifyClient)
	assert.True(t, mtls.AllowInsecure)
	t.Setenv("GATEWAY_MTLS_REQUIRED", "true")
	mtls2 := DefaultMTLSConfig()
	assert.True(t, mtls2.VerifyClient)
	assert.False(t, mtls2.AllowInsecure)
}

// ---- rate limit middleware ----

func TestRateLimitMiddleware_DeadRedisPassesOrLimits(t *testing.T) {
	dead := deadRedisClient()
	defer dead.Close()
	cfg := DefaultRateLimitConfig(dead)
	cfg.RequestsPerWindow = 2
	app := fiber.New()
	app.Use(NewRateLimitMiddleware(dead.Universal(), cfg))
	app.Get("/x", func(c *fiber.Ctx) error { return c.JSON(fiber.Map{"ok": true}) })
	app.Get("/health", func(c *fiber.Ctx) error { return c.JSON(fiber.Map{"ok": true}) })
	// health is skipped
	resp := doReq(t, app, "GET", "/health", nil, "")
	assert.Equal(t, 200, resp.StatusCode)
	_ = readBody(t, resp)
	// dead redis: platform limiter must not hang the request
	_ = doReq(t, app, "GET", "/x", nil, "")
}

// ---- account lockout (dead redis fail-open + defaults) ----

func TestAccountLockout_DeadRedisFailOpen(t *testing.T) {
	dead := deadRedisClient()
	defer dead.Close()
	cfg := DefaultAccountLockoutConfig(dead)
	app := fiber.New()
	app.Use(NewAccountLockoutMiddleware(cfg))
	app.Post("/api/v1/auth/login", func(c *fiber.Ctx) error {
		return c.Status(401).JSON(fiber.Map{"error": "bad creds"})
	})
	app.Get("/api/v1/restaurants", func(c *fiber.Ctx) error { return c.JSON(fiber.Map{"ok": true}) })
	app.Get("/health", func(c *fiber.Ctx) error { return c.JSON(fiber.Map{"ok": true}) })

	resp := doReq(t, app, "GET", "/health", nil, "")
	assert.Equal(t, 200, resp.StatusCode)
	_ = readBody(t, resp)
	resp = doReq(t, app, "GET", "/api/v1/restaurants", nil, "")
	assert.Equal(t, 200, resp.StatusCode)
	_ = readBody(t, resp)
	// failed login with dead redis: still 401, no hang, no lockout
	resp = doReq(t, app, "POST", "/api/v1/auth/login", nil, `{"email":"a@b.c"}`)
	assert.Equal(t, 401, resp.StatusCode)
	_ = readBody(t, resp)

	// zero-value config gets defaults applied
	h := NewAccountLockoutMiddleware(AccountLockoutConfig{RedisClient: dead})
	assert.NotNil(t, h)
	app2 := fiber.New()
	app2.Use(h)
	app2.Get("/open", func(c *fiber.Ctx) error { return c.JSON(fiber.Map{"ok": true}) })
	resp = doReq(t, app2, "GET", "/open", nil, "")
	assert.Equal(t, 200, resp.StatusCode)
	_ = readBody(t, resp)
}

// ---- cache middleware ----

func TestCacheMiddleware_SkipAndMethodBranches(t *testing.T) {
	cfg := DefaultCacheConfig(deadRedisClient())
	cfg.Methods = []string{"GET", "HEAD"}
	cfg.KeyGenerator = func(c *fiber.Ctx) string { return "manual-key" }
	app := fiber.New()
	app.Use(NewCacheMiddleware(cfg))
	app.Get("/thing", func(c *fiber.Ctx) error { return c.JSON(fiber.Map{"ok": true}) })
	app.Post("/thing", func(c *fiber.Ctx) error { return c.JSON(fiber.Map{"ok": true}) })
	app.Get("/health", func(c *fiber.Ctx) error { return c.JSON(fiber.Map{"ok": true}) })

	// POST not cacheable method
	resp := doReq(t, app, "POST", "/thing", nil, `{"a":1}`)
	assert.Equal(t, 200, resp.StatusCode)
	_ = readBody(t, resp)
	// skip path
	resp = doReq(t, app, "GET", "/health", nil, "")
	assert.Equal(t, 200, resp.StatusCode)
	_ = readBody(t, resp)
	// request no-store bypasses cache entirely
	resp = doReq(t, app, "GET", "/thing", map[string]string{"Cache-Control": "no-store"}, "")
	assert.Equal(t, 200, resp.StatusCode)
	body := readBody(t, resp)
	assert.Contains(t, body, `"ok":true`)
}

func TestCacheMiddleware_WriteOnMissFalse(t *testing.T) {
	cfg := DefaultCacheConfig(deadRedisClient())
	cfg.WriteOnMiss = false
	cfg.KeyGenerator = func(c *fiber.Ctx) string { return "k" }
	app := fiber.New()
	app.Use(NewCacheMiddleware(cfg))
	app.Get("/thing", func(c *fiber.Ctx) error { return c.JSON(fiber.Map{"ok": true}) })
	resp := doReq(t, app, "GET", "/thing", nil, "")
	// with dead redis the multi-level get may error; request must complete
	assert.Equal(t, 200, resp.StatusCode)
	_ = readBody(t, resp)
}

func TestCacheMiddleware_LocalRedisHitAndNoStoreResponse(t *testing.T) {
	client := testRedisClient(t)
	cfg := DefaultCacheConfig(client)
	var hits int
	app := fiber.New()
	app.Use(NewCacheMiddleware(cfg))
	app.Get("/item", func(c *fiber.Ctx) error {
		hits++
		c.Set("Cache-Control", "no-store")
		return c.JSON(fiber.Map{"hits": hits})
	})
	app.Get("/cached", func(c *fiber.Ctx) error {
		hits++
		return c.JSON(fiber.Map{"hits": hits})
	})
	app.Get("/cookie", func(c *fiber.Ctx) error {
		hits++
		c.Cookie(&fiber.Cookie{Name: "s", Value: "v"})
		return c.JSON(fiber.Map{"hits": hits})
	})

	// no-store response: never cached
	for i := 0; i < 2; i++ {
		resp := doReq(t, app, "GET", "/item", nil, "")
		assert.Equal(t, 200, resp.StatusCode)
		_ = readBody(t, resp)
	}
	assert.Equal(t, 2, hits)

	// cacheable: second request served from cache (handler not re-run)
	resp := doReq(t, app, "GET", "/cached", nil, "")
	assert.Equal(t, 200, resp.StatusCode)
	body1 := readBody(t, resp)
	before := hits
	resp = doReq(t, app, "GET", "/cached", nil, "")
	assert.Equal(t, 200, resp.StatusCode)
	body2 := readBody(t, resp)
	_ = body1
	assert.Equal(t, before, hits, "second request must be a cache hit")
	assert.Equal(t, body1, body2)

	// cookie-setting response: not cached
	before = hits
	for i := 0; i < 2; i++ {
		resp := doReq(t, app, "GET", "/cookie", nil, "")
		assert.Equal(t, 200, resp.StatusCode)
		_ = readBody(t, resp)
	}
	assert.Equal(t, before+2, hits)
}

// ---- feature flags ----

type errStore struct{}

func (errStore) Get(ctx context.Context, key string) (*featureflag.FeatureFlag, error) {
	return nil, errors.New("store unavailable")
}
func (errStore) Set(ctx context.Context, flag *featureflag.FeatureFlag) error { return nil }
func (errStore) Delete(ctx context.Context, key string) error                 { return nil }
func (errStore) List(ctx context.Context) ([]*featureflag.FeatureFlag, error) { return nil, nil }
func (errStore) Watch(ctx context.Context, key string) (<-chan *featureflag.FeatureFlag, error) {
	return nil, nil
}

func TestFeatureFlagMiddleware(t *testing.T) {
	store := featureflag.NewInMemoryStore()
	// enabled flag returning true via rule-less default
	require.NoError(t, store.Set(context.Background(), &featureflag.FeatureFlag{
		Key: "beta", Enabled: true, Type: featureflag.FlagTypeBoolean, Default: true,
	}))
	require.NoError(t, store.Set(context.Background(), &featureflag.FeatureFlag{
		Key: "off-flag", Enabled: true, Type: featureflag.FlagTypeBoolean, Default: false,
	}))

	cfg := DefaultFeatureFlagConfig(store)
	cfg.Flags["/beta"] = FeatureFlagRule{FlagKey: "beta", EnabledPath: "/beta-landing"}
	cfg.Flags["/off"] = FeatureFlagRule{FlagKey: "off-flag", DisabledPath: "/maintenance"}
	cfg.Flags["/ctx"] = FeatureFlagRule{FlagKey: "beta", ContextFunc: func(c *fiber.Ctx) *featureflag.EvaluationContext {
		return &featureflag.EvaluationContext{UserID: "u1"}
	}}

	app := fiber.New()
	app.Use(NewFeatureFlagMiddleware(cfg))
	app.Get("/beta", func(c *fiber.Ctx) error { return c.SendString("beta") })
	app.Get("/beta-landing", func(c *fiber.Ctx) error { return c.SendString("landing") })
	app.Get("/off", func(c *fiber.Ctx) error { return c.SendString("off") })
	app.Get("/ctx", func(c *fiber.Ctx) error { return c.SendString("ctx") })
	app.Get("/other", func(c *fiber.Ctx) error { return c.SendString("other") })

	// enabled + EnabledPath set, path != enabledPath -> redirect 307
	resp := doReq(t, app, "GET", "/beta", nil, "")
	assert.Equal(t, 307, resp.StatusCode)
	assert.Equal(t, "/beta-landing", resp.Header.Get("Location"))
	_ = readBody(t, resp)
	// disabled -> redirect to disabled path (note /beta-landing also matches /beta prefix but flag enabled + path==enabledPath passes)
	resp = doReq(t, app, "GET", "/beta-landing", nil, "")
	assert.Equal(t, 200, resp.StatusCode)
	_ = readBody(t, resp)
	// disabled flag with DisabledPath -> redirect
	resp = doReq(t, app, "GET", "/off", nil, "")
	assert.Equal(t, 307, resp.StatusCode)
	assert.Equal(t, "/maintenance", resp.Header.Get("Location"))
	_ = readBody(t, resp)
	// custom context func, enabled, no EnabledPath -> next
	resp = doReq(t, app, "GET", "/ctx", nil, "")
	assert.Equal(t, 200, resp.StatusCode)
	_ = readBody(t, resp)
	// unmatched path
	resp = doReq(t, app, "GET", "/other", nil, "")
	assert.Equal(t, 200, resp.StatusCode)
	_ = readBody(t, resp)

	// DefaultDeny with disabled flag and no DisabledPath -> 403
	cfg2 := DefaultFeatureFlagConfig(store)
	cfg2.DefaultDeny = true
	cfg2.Flags["/off"] = FeatureFlagRule{FlagKey: "off-flag"}
	app2 := fiber.New()
	app2.Use(NewFeatureFlagMiddleware(cfg2))
	app2.Get("/off", func(c *fiber.Ctx) error { return c.SendString("off") })
	resp = doReq(t, app2, "GET", "/off", nil, "")
	assert.Equal(t, 403, resp.StatusCode)
	assert.Contains(t, readBody(t, resp), "feature disabled")

	// store error: evaluator returns flag_not_found value nil -> treated disabled
	cfg3 := FeatureFlagConfig{Store: errStore{}, Evaluator: featureflag.NewEvaluator(errStore{}), DefaultDeny: true}
	cfg3.Flags = map[string]FeatureFlagRule{"/x": {FlagKey: "missing"}}
	app3 := fiber.New()
	app3.Use(NewFeatureFlagMiddleware(cfg3))
	app3.Get("/x", func(c *fiber.Ctx) error { return c.SendString("x") })
	resp = doReq(t, app3, "GET", "/x", nil, "")
	assert.Equal(t, 403, resp.StatusCode)
	_ = readBody(t, resp)

	// store error + not deny -> pass through
	cfg4 := FeatureFlagConfig{Store: errStore{}, Evaluator: featureflag.NewEvaluator(errStore{})}
	cfg4.Flags = map[string]FeatureFlagRule{"/x": {FlagKey: "missing"}}
	app4 := fiber.New()
	app4.Use(NewFeatureFlagMiddleware(cfg4))
	app4.Get("/x", func(c *fiber.Ctx) error { return c.SendString("x") })
	resp = doReq(t, app4, "GET", "/x", nil, "")
	assert.Equal(t, 200, resp.StatusCode)
	_ = readBody(t, resp)
}

// ---- kill switch ----

func TestKillSwitchMiddleware_LocalRedis(t *testing.T) {
	client := testRedisClient(t)
	cfg := DefaultKillSwitchConfig(client)
	cfg.RefreshInterval = 20 * time.Millisecond // exercise sync loop briefly
	cfg.Switches = map[string]KillSwitchRule{
		"blocker":      {Name: "blocker", PathPrefix: "/blocked", Action: KillSwitchActionBlock, Message: "nope", StatusCode: 503},
		"maint":        {Name: "maint", PathPrefix: "/maint", Action: KillSwitchActionMaintenance},
		"degrade":      {Name: "degrade", PathPrefix: "/degraded", Action: KillSwitchActionDegrade},
		"redir":        {Name: "redir", PathPrefix: "/redir", Action: KillSwitchActionRedirect, Message: "/elsewhere"},
		"partial":      {Name: "partial", PathPrefix: "/partial", Action: KillSwitchActionBlock, Percentage: 0},
		"unmatched":    {Name: "unmatched", PathPrefix: "/never", Action: KillSwitchActionBlock},
		"pct-skip":     {Name: "pct-skip", PathPrefix: "/pctskip", Action: KillSwitchActionBlock, Percentage: 100},
		"redirect-nom": {Name: "redirect-nom", PathPrefix: "/gone", Action: KillSwitchActionRedirect},
	}
	handler := NewKillSwitchMiddleware(cfg)
	app := fiber.New()
	app.Use(handler)
	for _, p := range []string{"/blocked", "/maint", "/degraded", "/redir", "/partial", "/pctskip", "/gone", "/open"} {
		p := p
		app.Get(p, func(c *fiber.Ctx) error { return c.SendString("ok" + p) })
	}
	ctx := context.Background()
	// activate all switches in redis
	for _, name := range []string{"blocker", "maint", "degrade", "redir", "partial", "pct-skip", "redirect-nom"} {
		require.NoError(t, client.Universal().Set(ctx, "gateway:killswitch:"+name, "1", 0).Err())
	}
	// let syncKillSwitches tick at least once
	time.Sleep(60 * time.Millisecond)

	resp := doReq(t, app, "GET", "/blocked", nil, "")
	assert.Equal(t, 503, resp.StatusCode)
	assert.Contains(t, readBody(t, resp), "nope")

	resp = doReq(t, app, "GET", "/maint", nil, "")
	assert.Equal(t, 503, resp.StatusCode)
	assert.Contains(t, readBody(t, resp), "maintenance")

	resp = doReq(t, app, "GET", "/degraded", nil, "")
	assert.Equal(t, 200, resp.StatusCode)
	assert.Equal(t, "true", resp.Header.Get("X-Degraded"))
	_ = readBody(t, resp)

	resp = doReq(t, app, "GET", "/redir", nil, "")
	assert.Equal(t, 307, resp.StatusCode)
	assert.Equal(t, "/elsewhere", resp.Header.Get("Location"))
	_ = readBody(t, resp)

	resp = doReq(t, app, "GET", "/partial", nil, "")
	assert.Equal(t, 503, resp.StatusCode)
	_ = readBody(t, resp)

	resp = doReq(t, app, "GET", "/pctskip", nil, "")
	assert.Equal(t, 503, resp.StatusCode)
	_ = readBody(t, resp)

	// redirect action without message falls through to next
	resp = doReq(t, app, "GET", "/gone", nil, "")
	assert.Equal(t, 200, resp.StatusCode)
	_ = readBody(t, resp)

	resp = doReq(t, app, "GET", "/open", nil, "")
	assert.Equal(t, 200, resp.StatusCode)
	_ = readBody(t, resp)

	// direct handleKillSwitchAction variants
	app2 := fiber.New()
	app2.Get("/direct-block-default", func(c *fiber.Ctx) error {
		return handleKillSwitchAction(c, KillSwitchRule{Name: "x", Action: KillSwitchActionBlock})
	})
	app2.Get("/direct-unknown", func(c *fiber.Ctx) error {
		return handleKillSwitchAction(c, KillSwitchRule{Name: "x", Action: "unknown"})
	})
	resp = doReq(t, app2, "GET", "/direct-block-default", nil, "")
	assert.Equal(t, 503, resp.StatusCode)
	assert.Contains(t, readBody(t, resp), "service temporarily unavailable")
	resp = doReq(t, app2, "GET", "/direct-unknown", nil, "")
	// handleKillSwitchAction falls through to c.Next(); no handler after it -> 404
	assert.Equal(t, 404, resp.StatusCode)
	_ = readBody(t, resp)
}

func TestKillSwitchMiddleware_DeadRedisFallsThrough(t *testing.T) {
	dead := deadRedisClient()
	defer dead.Close()
	cfg := DefaultKillSwitchConfig(dead)
	cfg.RefreshInterval = 0 // no background goroutine
	cfg.Switches = map[string]KillSwitchRule{
		"s": {Name: "s", PathPrefix: "/x", Action: KillSwitchActionBlock},
	}
	app := fiber.New()
	app.Use(NewKillSwitchMiddleware(cfg))
	app.Get("/x", func(c *fiber.Ctx) error { return c.SendString("ok") })
	resp := doReq(t, app, "GET", "/x", nil, "")
	assert.Equal(t, 200, resp.StatusCode)
	_ = readBody(t, resp)

	// percentage gating: hash%100 >= percentage skips; 0% never blocks via percentage path is covered above (pct=0)
	// direct hash sanity
	assert.NotEqual(t, simpleHash("1.2.3.4/x"), simpleHash("other"))
}

// ---- SSE rewrite ----

func TestSSERewriteMiddleware(t *testing.T) {
	app := fiber.New()
	app.Use(NewSSERewriteMiddleware(DefaultSSERewriteConfig()))
	app.Get("/api/v1/live/stream/*", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"uri": c.Request().URI().Path(), "hdr": c.Get("X-SSE-Rewrite")})
	})
	app.Get("/plain", func(c *fiber.Ctx) error { return c.SendString("plain") })

	resp := doReq(t, app, "GET", "/api/v1/live/stream/room1", map[string]string{"Accept": "text/event-stream"}, "")
	assert.Equal(t, 200, resp.StatusCode)
	body := readBody(t, resp)
	// header set on response? middleware sets request header via c.Set (response); check body uri rewrite happened on request URI not visible; just ensure no error
	_ = body

	// non-SSE accept: pass through untouched
	resp = doReq(t, app, "GET", "/plain", nil, "")
	assert.Equal(t, 200, resp.StatusCode)
	_ = readBody(t, resp)

	// StripPrefix false variant
	cfg := SSERewriteConfig{Rules: map[string]string{"/a": "/b"}, StripPrefix: false}
	app2 := fiber.New()
	app2.Use(NewSSERewriteMiddleware(cfg))
	app2.Get("/a", func(c *fiber.Ctx) error { return c.SendString("a") })
	resp = doReq(t, app2, "GET", "/a", map[string]string{"Accept": "text/event-stream"}, "")
	assert.Equal(t, 200, resp.StatusCode)
	_ = readBody(t, resp)
}

// ---- cookie rewrite middleware ----

func TestCookieRewriteMiddleware(t *testing.T) {
	app := fiber.New()
	app.Use(NewCookieRewriteMiddleware(DefaultCookieRewriteConfig("signing-key")))
	app.Get("/login", func(c *fiber.Ctx) error {
		c.Cookie(&fiber.Cookie{Name: "session", Value: "tok123"})
		c.Cookie(&fiber.Cookie{Name: "other", Value: "plain"})
		return c.JSON(fiber.Map{"ok": true})
	})
	app.Get("/nocookie", func(c *fiber.Ctx) error { return c.SendString("ok") })

	resp := doReq(t, app, "GET", "/login", nil, "")
	assert.Equal(t, 200, resp.StatusCode)
	_ = readBody(t, resp)
	cookies := resp.Header.Values("Set-Cookie")
	joined := strings.Join(cookies, "\n")
	assert.Contains(t, joined, "session=tok123.")
	assert.Contains(t, joined, "Secure")
	assert.Contains(t, joined, "HttpOnly")

	resp = doReq(t, app, "GET", "/nocookie", nil, "")
	assert.Equal(t, 200, resp.StatusCode)
	_ = readBody(t, resp)

	// handler error propagates
	app2 := fiber.New()
	app2.Use(NewCookieRewriteMiddleware(DefaultCookieRewriteConfig("k")))
	app2.Get("/err", func(c *fiber.Ctx) error { return errors.New("boom") })
	resp = doReq(t, app2, "GET", "/err", nil, "")
	assert.Equal(t, 500, resp.StatusCode)
	_ = readBody(t, resp)
}

// ---- response size ----

func TestResponseSizeMiddleware(t *testing.T) {
	cfg := ResponseSizeConfig{MaxSize: 200, SkipPaths: []string{"/health"}, ErrorMessage: "too big", IncludeHeaders: true}
	app := fiber.New()
	app.Use(NewResponseSizeMiddleware(cfg))
	app.Get("/big", func(c *fiber.Ctx) error { return c.SendString(strings.Repeat("x", 500)) })
	app.Get("/small", func(c *fiber.Ctx) error { return c.SendString("ok") })
	app.Get("/health", func(c *fiber.Ctx) error { return c.SendString(strings.Repeat("y", 500)) })
	app.Get("/err", func(c *fiber.Ctx) error { return errors.New("boom") })

	resp := doReq(t, app, "GET", "/big", nil, "")
	assert.Equal(t, 413, resp.StatusCode)
	assert.Contains(t, readBody(t, resp), "too big")

	resp = doReq(t, app, "GET", "/small", nil, "")
	assert.Equal(t, 200, resp.StatusCode)
	_ = readBody(t, resp)

	resp = doReq(t, app, "GET", "/health", nil, "")
	assert.Equal(t, 200, resp.StatusCode)
	_ = readBody(t, resp)

	resp = doReq(t, app, "GET", "/err", nil, "")
	assert.Equal(t, 500, resp.StatusCode)
	_ = readBody(t, resp)

	// zero config defaults
	app2 := fiber.New()
	app2.Use(NewResponseSizeMiddleware(ResponseSizeConfig{}))
	app2.Get("/s", func(c *fiber.Ctx) error { return c.SendString("ok") })
	resp = doReq(t, app2, "GET", "/s", nil, "")
	assert.Equal(t, 200, resp.StatusCode)
	_ = readBody(t, resp)
}

// ---- CORS dedupe ----

func TestCORSDedupeMiddleware(t *testing.T) {
	app := fiber.New()
	app.Use(NewCORSDedupeMiddleware(DefaultCORSDedupeConfig()))
	app.Get("/data", func(c *fiber.Ctx) error {
		c.Set("Access-Control-Allow-Origin", "https://app.bhukkad.com")
		c.Set("Access-Control-Allow-Origin", "https://app.bhukkad.com")
		return c.JSON(fiber.Map{"ok": true})
	})

	// preflight from allowed origin
	resp := doReq(t, app, "OPTIONS", "/data", map[string]string{"Origin": "https://app.bhukkad.com"}, "")
	assert.Equal(t, 204, resp.StatusCode)
	assert.Equal(t, "https://app.bhukkad.com", resp.Header.Get("Access-Control-Allow-Origin"))
	assert.Equal(t, "true", resp.Header.Get("Access-Control-Allow-Credentials"))
	_ = readBody(t, resp)

	// preflight from disallowed origin: 204 without ACAO
	resp = doReq(t, app, "OPTIONS", "/data", map[string]string{"Origin": "https://evil.example"}, "")
	assert.Equal(t, 204, resp.StatusCode)
	assert.Equal(t, "", resp.Header.Get("Access-Control-Allow-Origin"))
	_ = readBody(t, resp)

	// simple request allowed origin: headers deduped/ensured
	resp = doReq(t, app, "GET", "/data", map[string]string{"Origin": "https://app.bhukkad.com"}, "")
	assert.Equal(t, 200, resp.StatusCode)
	_ = readBody(t, resp)

	// simple request disallowed origin: CORS headers removed
	resp = doReq(t, app, "GET", "/data", map[string]string{"Origin": "https://evil.example"}, "")
	assert.Equal(t, 200, resp.StatusCode)
	assert.Equal(t, "", resp.Header.Get("Access-Control-Allow-Origin"))
	_ = readBody(t, resp)

	// handler error propagates
	app2 := fiber.New()
	app2.Use(NewCORSDedupeMiddleware(DefaultCORSDedupeConfig()))
	app2.Get("/err", func(c *fiber.Ctx) error { return errors.New("boom") })
	resp = doReq(t, app2, "GET", "/err", map[string]string{"Origin": "https://app.bhukkad.com"}, "")
	assert.Equal(t, 500, resp.StatusCode)
	_ = readBody(t, resp)
}

// ---- hedging ----

func TestHedgingMiddleware_RacesUpstreams(t *testing.T) {
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Up", "1")
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{"from":"upstream"}`))
	}))
	defer up.Close()
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(300 * time.Millisecond)
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{"from":"slow"}`))
	}))
	defer slow.Close()

	cfg := HedgingConfig{
		Services: map[string]HedgingServiceConfig{
			"catalog-service": {Endpoints: []string{up.URL, slow.URL}, Delay: time.Millisecond, MaxHedges: 2, RetryOn: []int{500, 502, 503, 504}, Timeout: 5 * time.Second},
		},
		DefaultDelay: time.Millisecond,
		MaxHedges:    2,
	}
	app := fiber.New()
	app.Use(NewHedgingMiddleware(cfg))
	app.Get("/api/v1/catalog/menu", func(c *fiber.Ctx) error { return c.SendString("handler") })
	app.Post("/api/v1/catalog/menu", func(c *fiber.Ctx) error { return c.SendString("created") })
	app.Get("/unmatched", func(c *fiber.Ctx) error { return c.SendString("plain") })

	resp := doReq(t, app, "GET", "/api/v1/catalog/menu", nil, "")
	assert.Equal(t, 200, resp.StatusCode)
	assert.Contains(t, readBody(t, resp), "upstream")

	// non-idempotent method passes through
	resp = doReq(t, app, "POST", "/api/v1/catalog/menu", nil, "")
	assert.Equal(t, 200, resp.StatusCode)
	assert.Contains(t, readBody(t, resp), "created")

	// unmatched service passes through
	resp = doReq(t, app, "GET", "/unmatched", nil, "")
	assert.Equal(t, 200, resp.StatusCode)
	assert.Contains(t, readBody(t, resp), "plain")
}

func TestHedgingMiddleware_AllFailAndHelpers(t *testing.T) {
	cfg := HedgingConfig{
		Services: map[string]HedgingServiceConfig{
			"catalog-service": {Endpoints: []string{"http://127.0.0.1:1"}, Delay: time.Millisecond, MaxHedges: 1, RetryOn: []int{500}, Timeout: 2 * time.Second},
		},
	}
	app := fiber.New()
	app.Use(NewHedgingMiddleware(cfg))
	app.Get("/api/v1/catalog/menu", func(c *fiber.Ctx) error { return c.SendString("handler") })
	resp := doReq(t, app, "GET", "/api/v1/catalog/menu", nil, "")
	assert.Equal(t, 502, resp.StatusCode)
	assert.Contains(t, readBody(t, resp), "all upstream endpoints failed")

	// router directly (inside a live request): success, hop-by-hop filtering, bad URL
	router := newHedgeRouter(cfg)
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "v", r.Header.Get("X-Custom"))
		assert.Equal(t, "", r.Header.Get("Connection"))
		w.WriteHeader(201)
		_, _ = w.Write([]byte("body"))
	}))
	defer up.Close()
	app2 := fiber.New()
	app2.Get("/probe", func(c *fiber.Ctx) error {
		res := router.doRequest(context.Background(), c, up.URL, HedgingServiceConfig{Timeout: 5 * time.Second})
		if res.err != nil {
			return c.Status(500).SendString(res.err.Error())
		}
		res2 := router.doRequest(context.Background(), c, "http://127.0.0.1:1", HedgingServiceConfig{Timeout: time.Second})
		if res2.err == nil {
			return c.Status(500).SendString("expected error")
		}
		return c.Status(res.statusCode).SendString(string(res.body))
	})
	resp = doReq(t, app2, "GET", "/probe?q=1", map[string]string{"Connection": "keep-alive", "X-Custom": "v"}, "")
	assert.Equal(t, 201, resp.StatusCode)
	assert.Equal(t, "body", readBody(t, resp))

	// hedgingOrPassThrough env variants
	t.Setenv("GATEWAY_HEDGING_ENABLED", "false")
	assert.NotNil(t, hedgingOrPassThrough())
	t.Setenv("GATEWAY_HEDGING_ENABLED", "true")
	assert.NotNil(t, hedgingOrPassThrough())
}

// ---- stream validation ----

func TestStreamValidationMiddleware(t *testing.T) {
	cfg := DefaultStreamValidationConfig()
	cfg.MaxEventsPerSec = 2
	app := fiber.New()
	app.Use(NewStreamValidationMiddleware(cfg))
	app.Post("/stream", func(c *fiber.Ctx) error {
		c.Set("Content-Type", "text/event-stream")
		return c.SendString("data: {\"type\":\"message\",\"data\":{}}\n\n")
	})
	app.Get("/health", func(c *fiber.Ctx) error {
		c.Set("Content-Type", "text/event-stream")
		return c.SendString("data: junk")
	})
	app.Get("/plain", func(c *fiber.Ctx) error { return c.SendString("hello") })

	resp := doReq(t, app, "POST", "/stream", map[string]string{"X-User-ID": "u1"}, "")
	assert.Equal(t, 200, resp.StatusCode)
	_ = readBody(t, resp)
	// skip path
	resp = doReq(t, app, "GET", "/health", nil, "")
	assert.Equal(t, 200, resp.StatusCode)
	_ = readBody(t, resp)
	// non-stream content type (request header drives check in this middleware)
	resp = doReq(t, app, "GET", "/plain", nil, "")
	assert.Equal(t, 200, resp.StatusCode)
	_ = readBody(t, resp)
	// invalid stream body: second client streams bad JSON (first request ok due to rate limit=2)
	cfg2 := DefaultStreamValidationConfig()
	app2 := fiber.New()
	app2.Use(NewStreamValidationMiddleware(cfg2))
	app2.Get("/s", func(c *fiber.Ctx) error {
		c.Set("Content-Type", "text/event-stream")
		return c.SendString("data: not-json\n\n")
	})
	// NOTE: middleware checks request Content-Type header, so set it on request
	resp = doReq(t, app2, "GET", "/s", map[string]string{"Content-Type": "text/event-stream"}, "")
	assert.Equal(t, 400, resp.StatusCode)
	assert.Contains(t, readBody(t, resp), "invalid stream format")

	// handler error propagates
	app3 := fiber.New()
	app3.Use(NewStreamValidationMiddleware(DefaultStreamValidationConfig()))
	app3.Get("/err", func(c *fiber.Ctx) error { return errors.New("boom") })
	resp = doReq(t, app3, "GET", "/err", map[string]string{"Content-Type": "text/event-stream"}, "")
	assert.Equal(t, 500, resp.StatusCode)
	_ = readBody(t, resp)

	// zero config defaults applied
	app4 := fiber.New()
	app4.Use(NewStreamValidationMiddleware(StreamValidationConfig{}))
	app4.Get("/ok", func(c *fiber.Ctx) error { return c.SendString("ok") })
	resp = doReq(t, app4, "GET", "/ok", nil, "")
	assert.Equal(t, 200, resp.StatusCode)
	_ = readBody(t, resp)
}

// ---- error mapping ----

func TestErrorMappingMiddleware(t *testing.T) {
	cfg := DefaultErrorMappingConfig()
	app := fiber.New()
	app.Use(NewErrorMappingMiddleware(cfg))
	app.Get("/e500", func(c *fiber.Ctx) error { return c.Status(500).JSON(fiber.Map{"secret": "upstream"}) })
	app.Get("/e408", func(c *fiber.Ctx) error {
		c.Set("X-Upstream-Detail", "timed out at db")
		return c.Status(408).JSON(fiber.Map{"x": 1})
	})
	app.Get("/e404", func(c *fiber.Ctx) error { return c.Status(404).JSON(fiber.Map{"error": "nope"}) })
	app.Get("/e409", func(c *fiber.Ctx) error { return c.Status(409).JSON(fiber.Map{"error": "conflict"}) })
	app.Get("/ok", func(c *fiber.Ctx) error { return c.JSON(fiber.Map{"ok": true}) })
	app.Get("/err", func(c *fiber.Ctx) error { return errors.New("boom") })

	resp := doReq(t, app, "GET", "/e500", nil, "")
	assert.Equal(t, 502, resp.StatusCode)
	body := readBody(t, resp)
	assert.Contains(t, body, "UPSTREAM_ERROR")
	assert.NotContains(t, body, "secret")
	assert.Equal(t, "5", resp.Header.Get("Retry-After"))

	resp = doReq(t, app, "GET", "/e408", nil, "")
	assert.Equal(t, 504, resp.StatusCode)
	body = readBody(t, resp)
	assert.Contains(t, body, "UPSTREAM_TIMEOUT")
	assert.Contains(t, body, "timed out at db")

	// unmapped 4xx pass through untouched
	resp = doReq(t, app, "GET", "/e404", nil, "")
	assert.Equal(t, 404, resp.StatusCode)
	assert.Contains(t, readBody(t, resp), "nope")
	resp = doReq(t, app, "GET", "/e409", nil, "")
	assert.Equal(t, 409, resp.StatusCode)
	assert.Contains(t, readBody(t, resp), "conflict")

	resp = doReq(t, app, "GET", "/ok", nil, "")
	assert.Equal(t, 200, resp.StatusCode)
	_ = readBody(t, resp)

	resp = doReq(t, app, "GET", "/err", nil, "")
	assert.Equal(t, 500, resp.StatusCode)
	_ = readBody(t, resp)

	// unmapped 5xx uses DefaultRule; custom headers applied; details off
	cfg2 := ErrorMappingConfig{
		Mappings:       map[int]ErrorMappingRule{},
		DefaultRule:    ErrorMappingRule{MappedStatus: 502, ErrorCode: "UNK", Message: "unknown", Retryable: false, Headers: map[string]string{"X-Mapped": "yes"}},
		IncludeDetails: false,
	}
	app2 := fiber.New()
	app2.Use(NewErrorMappingMiddleware(cfg2))
	app2.Get("/e503", func(c *fiber.Ctx) error { return c.Status(503).JSON(fiber.Map{"x": 1}) })
	resp = doReq(t, app2, "GET", "/e503", nil, "")
	assert.Equal(t, 502, resp.StatusCode)
	assert.Equal(t, "yes", resp.Header.Get("X-Mapped"))
	assert.Contains(t, readBody(t, resp), "unknown")
}

// ---- API deprecation ----

func TestAPIDeprecationMiddleware(t *testing.T) {
	cfg := DefaultAPIDeprecationConfig()
	cfg.Versions["vOld"] = APIDeprecationRule{Version: "vOld", Deprecated: true, SunsetDate: time.Now().AddDate(-1, 0, 0), Replacement: "v2", BlockAfterSunset: true}
	cfg.Versions["vSoon"] = APIDeprecationRule{Version: "vSoon", Deprecated: true, SunsetDate: time.Now().Add(24 * time.Hour), Replacement: "v9", WarningMsg: "migrate soon"}
	cfg.WarnDays = 90

	app := fiber.New()
	app.Use(NewAPIDeprecationMiddleware(cfg))
	app.All("/api/:ver/*", func(c *fiber.Ctx) error { return c.SendString("ok") })
	app.Get("/plain", func(c *fiber.Ctx) error { return c.SendString("plain") })

	// v1 deprecated, sunset in future -> headers + next
	resp := doReq(t, app, "GET", "/api/v1/things", nil, "")
	assert.Equal(t, 200, resp.StatusCode)
	assert.Equal(t, "true", resp.Header.Get("Deprecation"))
	assert.NotEmpty(t, resp.Header.Get("Sunset"))
	_ = readBody(t, resp)

	// v2 not deprecated
	resp = doReq(t, app, "GET", "/api/v2/things", nil, "")
	assert.Equal(t, 200, resp.StatusCode)
	assert.Equal(t, "", resp.Header.Get("Deprecation"))
	_ = readBody(t, resp)

	// unknown version via header
	app2 := fiber.New()
	app2.Use(NewAPIDeprecationMiddleware(cfg))
	app2.Get("/plain", func(c *fiber.Ctx) error { return c.SendString("plain") })
	resp = doReq(t, app2, "GET", "/plain", map[string]string{"X-API-Version": "vOld"}, "")
	assert.Equal(t, 410, resp.StatusCode)
	assert.Contains(t, readBody(t, resp), "API version sunset")

	// within warning window
	resp = doReq(t, app2, "GET", "/plain", map[string]string{"X-API-Version": "vSoon"}, "")
	assert.Equal(t, 200, resp.StatusCode)
	assert.Contains(t, resp.Header.Get("Warning"), "migrate soon")
	_ = readBody(t, resp)

	// no version anywhere defaults to v1 (deprecated, warn only)
	resp = doReq(t, app2, "GET", "/plain", nil, "")
	assert.Equal(t, 200, resp.StatusCode)
	assert.Equal(t, "true", resp.Header.Get("Deprecation"))
	_ = readBody(t, resp)

	// unknown version -> pass through
	resp = doReq(t, app2, "GET", "/plain", map[string]string{"X-API-Version": "v99"}, "")
	assert.Equal(t, 200, resp.StatusCode)
	_ = readBody(t, resp)
}

// ---- mTLS ----

func TestMTLSMiddleware(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(7), Subject: pkix.Name{CommonName: "trusted-svc"}, NotBefore: time.Now(), NotAfter: time.Now().Add(time.Hour)}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	require.NoError(t, err)
	certB64 := base64.StdEncoding.EncodeToString(der)

	// default (not required): no cert -> next with none metric
	app := fiber.New()
	app.Use(NewMTLSMiddleware(DefaultMTLSConfig()))
	app.Get("/health", func(c *fiber.Ctx) error { return c.SendString("ok") })
	app.Get("/data", func(c *fiber.Ctx) error { return c.SendString("data") })
	resp := doReq(t, app, "GET", "/health", nil, "")
	assert.Equal(t, 200, resp.StatusCode)
	_ = readBody(t, resp)
	resp = doReq(t, app, "GET", "/data", nil, "")
	assert.Equal(t, 200, resp.StatusCode)
	_ = readBody(t, resp)

	// required + no cert -> 401
	cfg := MTLSConfig{VerifyClient: true, AllowInsecure: false, SkipPaths: []string{"/health"}}
	app2 := fiber.New()
	app2.Use(NewMTLSMiddleware(cfg))
	app2.Get("/data", func(c *fiber.Ctx) error { return c.SendString("data") })
	resp = doReq(t, app2, "GET", "/data", nil, "")
	assert.Equal(t, 401, resp.StatusCode)
	assert.Contains(t, readBody(t, resp), "client certificate required")

	// required + forwarded cert (verified by parser) -> next, headers set
	resp = doReq(t, app2, "GET", "/data", map[string]string{"X-Forwarded-Client-Cert": "Cert=" + certB64}, "")
	assert.Equal(t, 200, resp.StatusCode)
	assert.Equal(t, "trusted-svc", resp.Header.Get("X-Client-CN"))
	assert.Equal(t, "true", resp.Header.Get("X-Client-Verified"))
	_ = readBody(t, resp)

	// required + forwarded non-cert header (unverified) -> 403
	resp = doReq(t, app2, "GET", "/data", map[string]string{"X-Forwarded-Client-Cert": "Subject=CN=nobody"}, "")
	assert.Equal(t, 403, resp.StatusCode)
	_ = readBody(t, resp)

	// CA file loading (nonexistent file tolerated)
	cfg2 := MTLSConfig{CAFile: "/nonexistent/ca.pem"}
	app3 := fiber.New()
	app3.Use(NewMTLSMiddleware(cfg2))
	app3.Get("/data", func(c *fiber.Ctx) error { return c.SendString("data") })
	resp = doReq(t, app3, "GET", "/data", map[string]string{"X-Forwarded-Client-Cert": "Subject=CN=x"}, "")
	assert.Equal(t, 200, resp.StatusCode)
	_ = readBody(t, resp)
}

// ---- middleware chain ----

func TestMiddlewareChain_BuildsAndApplies(t *testing.T) {
	client := testRedisClient(t)
	chain := NewMiddlewareChain(client, featureflag.NewInMemoryStore())
	assert.NotNil(t, chain)
	assert.NotNil(t, chain.RateLimit)
	assert.NotNil(t, chain.Cache)
	assert.NotNil(t, chain.MTLS)
	assert.NotNil(t, chain.JWTAuth)

	app := fiber.New()
	chain.Apply(app)
	app.Get("/api/v1/restaurants", func(c *fiber.Ctx) error { return c.JSON(fiber.Map{"ok": true}) })
	resp := doReq(t, app, "GET", "/api/v1/restaurants", map[string]string{"Origin": "https://app.bhukkad.com"}, "")
	assert.Equal(t, 200, resp.StatusCode)
	_ = readBody(t, resp)
}

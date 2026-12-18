package routes

import (
	"net/http/httptest"
	"regexp"
	"testing"
)

func TestCreateDirector_RegexRewrite(t *testing.T) {
	rt := NewRouteTable(nil)
	cfg := RouteConfig{
		Service:      "identity-service",
		PathPrefix:   "/api/v1/identity",
		Upstreams:    []string{"http://identity-service:8080"},
		RegexRewrite: `^/api/v1/identity(/.*)$`,
		RewritePath:  "/api/v1$1",
	}
	director := rt.createDirector(cfg)
	req := httptest.NewRequest("GET", "/api/v1/identity/customers/me?x=1", nil)
	director(req)
	if req.URL.Path != "/api/v1/customers/me" {
		t.Fatalf("expected rewritten path /api/v1/customers/me, got %s", req.URL.Path)
	}
	if req.URL.Host != "identity-service:8080" || req.Host != "identity-service:8080" {
		t.Fatalf("expected upstream host identity-service:8080, got URL host %q req host %q", req.URL.Host, req.Host)
	}
}

func TestDefaultRouteConfigs_AliasRewrites(t *testing.T) {
	cases := []struct {
		prefix   string
		in       string
		expected string
	}{
		{"/api/v1/identity/register", "/api/v1/identity/register", "/api/v1/auth/register"},
		{"/api/v1/identity/login", "/api/v1/identity/login", "/api/v1/auth/login"},
		{"/api/v1/identity", "/api/v1/identity/customers/me", "/api/v1/customers/me"},
		{"/api/v1/identity", "/api/v1/identity/customers/999999", "/api/v1/customers/999999"},
		{"/api/v1/catalog/menu-items", "/api/v1/catalog/menu-items", "/api/v1/menu/items"},
		{"/api/v1/catalog/menu-items", "/api/v1/catalog/menu-items/42", "/api/v1/menu/items/42"},
		{"/api/v1/catalog/menu-items", "/api/v1/catalog/menu-items/search", "/api/v1/menu/items/search"},
		{"/api/v1/commerce", "/api/v1/commerce/orders", "/api/v1/orders"},
		{"/api/v1/commerce", "/api/v1/commerce/payments", "/api/v1/payments"},
		{"/api/v1/engagement", "/api/v1/engagement/social/posts", "/api/v1/social/posts"},
		{"/api/v1/engagement", "/api/v1/engagement/social/posts/7/like", "/api/v1/social/posts/7/like"},
	}

	configs := DefaultRouteConfigs()
	byPrefix := make(map[string]RouteConfig)
	for _, cfg := range configs {
		if _, exists := byPrefix[cfg.PathPrefix]; !exists {
			byPrefix[cfg.PathPrefix] = cfg
		}
	}

	for _, tc := range cases {
		cfg, ok := byPrefix[tc.prefix]
		if !ok {
			t.Fatalf("no route config for prefix %s", tc.prefix)
		}
		if cfg.RegexRewrite == "" {
			t.Fatalf("config %s has no RegexRewrite", tc.prefix)
		}
		re, err := regexp.Compile(cfg.RegexRewrite)
		if err != nil {
			t.Fatalf("compile %s: %v", cfg.RegexRewrite, err)
		}
		got := re.ReplaceAllString(tc.in, cfg.RewritePath)
		if got != tc.expected {
			t.Errorf("%s: %s -> %s, expected %s", tc.prefix, tc.in, got, tc.expected)
		}
	}
}

func BenchmarkSelectUpstream(b *testing.B) {
	rt := NewRouteTable(nil)
	cfg := RouteConfig{
		Service:    "catalog-service",
		PathPrefix: "/api/v1/catalog",
		Upstreams:  []string{"http://catalog-1:8080", "http://catalog-2:8080", "http://catalog-3:8080"},
		LBStrategy: "round_robin",
	}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = rt.selectUpstream(cfg)
	}
}

func BenchmarkDirectorRegexRewrite(b *testing.B) {
	rt := NewRouteTable(nil)
	cfg := RouteConfig{
		Service:      "identity-service",
		PathPrefix:   "/api/v1/identity",
		Upstreams:    []string{"http://identity-service:8080"},
		RegexRewrite: `^/api/v1/identity(/.*)$`,
		RewritePath:  "/api/v1$1",
	}
	director := rt.createDirector(cfg)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest("GET", "/api/v1/identity/customers/me", nil)
		director(req)
	}
}

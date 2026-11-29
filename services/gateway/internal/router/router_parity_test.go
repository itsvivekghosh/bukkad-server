package router

import (
	"testing"

	"com.bhukkad/gateway/internal/config"
)

// TestRouterBuilds verifies the config-driven gateway router constructs with a
// non-empty route table. The gateway intentionally registers catch-all proxy
// routes (app.All) alongside per-method routes, so strict duplicate detection
// does not apply here.
func TestRouterBuilds(t *testing.T) {
	r := NewRouter(config.NewGatewayConfig())
	if r == nil || r.app == nil {
		t.Fatal("router not built")
	}
	if len(r.app.GetRoutes()) == 0 {
		t.Fatal("expected a non-empty route table")
	}
}
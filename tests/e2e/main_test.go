// Package e2e is the entry point for the POM-based E2E suite.
//
// Run offline smoke tests (no services needed):
//
//	GOWORK=off go test ./...
//
// Run live tests against a running stack:
//
//	BHUKKAD_E2E_LIVE=1 GOWORK=off go test -run TestLive -v ./...
package e2e

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"bhukkad/e2e/assertions"
	"bhukkad/e2e/config"
	"bhukkad/e2e/fixtures"
	"bhukkad/e2e/framework"
	"bhukkad/e2e/journeys"
	"bhukkad/e2e/pages"
)

// fakeT records assertion failures without aborting the test binary.
type fakeT struct{ msgs []string }

func (f *fakeT) Helper()  {}
func (f *fakeT) FailNow() {}
func (f *fakeT) Errorf(format string, args ...interface{}) {
	f.msgs = append(f.msgs, fmt.Sprintf(format, args...))
}

func liveClient(t *testing.T) (*framework.HTTPClient, *config.Config) {
	t.Helper()
	if os.Getenv("BHUKKAD_E2E_LIVE") != "1" {
		t.Skip("set BHUKKAD_E2E_LIVE=1 with services running to execute live tests")
	}
	cfg := config.DefaultConfig()
	cfg.LoadFromEnv()
	return framework.NewHTTPClient(cfg.GatewayURL, cfg.DefaultTimeout), cfg
}

func ctxFor(resp *framework.Response, test, method, endpoint string) assertions.AssertionContext {
	return assertions.AssertionContext{
		TestName: test, Endpoint: endpoint, Method: method,
		ResponseBody: resp.Body, StatusCode: resp.StatusCode,
		CorrelationID: resp.CorrelationID, Duration: resp.Duration,
	}
}

// --- Offline unit/smoke tests (always run) -------------------------------

func TestConfigDefaults(t *testing.T) {
	cfg := config.DefaultConfig()
	if cfg.GatewayURL == "" || cfg.DefaultTimeout <= 0 {
		t.Fatalf("defaults not populated: %+v", cfg)
	}
	if got := cfg.GetServiceURLs()["commerce"]; got == "" {
		t.Fatalf("service URLs missing commerce: %v", cfg.GetServiceURLs())
	}
}

func TestFixtureBuildersAreUniqueAndShaped(t *testing.T) {
	a, b := fixtures.NewTestData(), fixtures.NewTestData()
	if a.Email == b.Email {
		t.Fatalf("emails must be unique per run: %s", a.Email)
	}
	body := fixtures.OrderBody("r1", "a1", "m1", 2, 149.5)
	items, ok := body["items"].([]map[string]interface{})
	if !ok || len(items) != 1 || items[0]["quantity"] != 2 {
		t.Fatalf("unexpected order body: %#v", body)
	}
	if !strings.Contains(fixtures.LongString(3), "e2e-edge-case") {
		t.Fatal("LongString broken")
	}
	if len(fixtures.SQLInjectionPayloads()) == 0 || len(fixtures.XSSPayloads()) == 0 {
		t.Fatal("security corpora must be non-empty")
	}
}

func TestAssertionHelperPassAndFail(t *testing.T) {
	pass := &fakeT{}
	a := assertions.NewAssertionHelper(pass, assertions.AssertionContext{TestName: "ok", StatusCode: 201, ResponseBody: `{"id":"1"}`})
	a.IsSuccess().StatusCode(201).BodyContains("id")
	if !a.AllPassed() {
		t.Fatalf("expected pass, got failures: %v", a.GetResults())
	}

	fail := &fakeT{}
	b := assertions.NewAssertionHelper(fail, assertions.AssertionContext{TestName: "bad", StatusCode: 500, ResponseBody: "boom"})
	b.IsSuccess().StatusCode(201)
	if b.AllPassed() {
		t.Fatal("expected assertion failure to be recorded")
	}
	if len(fail.msgs) == 0 {
		t.Fatal("expected detailed error message to be emitted")
	}
}

func TestPOMConstructorsWireBaseURLs(t *testing.T) {
	c := framework.NewHTTPClient("http://127.0.0.1:8090", 5*time.Second)
	pagesMap := map[string]string{
		"identity":     pages.NewIdentityPage(c).BaseURL(),
		"catalog":      pages.NewCatalogPage(c).BaseURL(),
		"commerce":     pages.NewCommercePage(c).BaseURL(),
		"engagement":   pages.NewEngagementPage(c).BaseURL(),
		"admin":        pages.NewAdminPage(c).BaseURL(),
		"tenant":       pages.NewTenantPage(c).BaseURL(),
		"notification": pages.NewNotificationPage(c).BaseURL(),
		"gateway":      pages.NewGatewayPage(c).BaseURL(),
	}
	for name, url := range pagesMap {
		if !strings.HasPrefix(url, "http://127.0.0.1:") {
			t.Fatalf("%s base URL not wired: %q", name, url)
		}
	}
}

// --- Live tests (require BHUKKAD_E2E_LIVE=1) -----------------------------

func TestLiveGatewayHealth(t *testing.T) {
	client, _ := liveClient(t)
	gw := pages.NewGatewayPage(client)
	resp := gw.Health(context.Background())
	gw.Assert(t, resp, "GET", "/health").IsSuccess().StatusCodeIn(200, 404)
}

func TestLiveCustomerJourney(t *testing.T) {
	client, _ := liveClient(t)
	j := journeys.NewCustomerJourney(client, fixtures.NewTestData())
	if err := j.ExecuteFullCustomerJourney(context.Background()); err != nil {
		t.Fatalf("happy-path journey failed: %v", err)
	}
	if j.TD.OrderID == "" {
		t.Fatal("journey did not record an order ID")
	}
}

func TestLiveSecurityProbes(t *testing.T) {
	client, _ := liveClient(t)
	ctx := context.Background()
	identity := pages.NewIdentityPage(client)
	catalog := pages.NewCatalogPage(client)

	// Tampered JWT must be rejected, never 5xx.
	resp := identity.GetProfile(ctx, "tampered.token.value")
	identity.Assert(t, resp, "GET", "/api/v1/customers/profile").
		StatusCodeIn(401, 403).StatusCodeNot(500, 502, 503)

	// SQLi-shaped search must not error the server or dump data.
	sresp := catalog.Search(ctx, "' OR '1'='1")
	catalog.Assert(t, sresp, "GET", "/api/v1/search").StatusCodeNot(500, 502, 503)
	if strings.Contains(sresp.Body, "DROP TABLE") {
		t.Fatalf("possible SQLi echo/leak in response: %s", sresp.Body)
	}
}

func TestLiveEdgeCases(t *testing.T) {
	client, _ := liveClient(t)
	ctx := context.Background()
	commerce := pages.NewCommercePage(client)
	admin := pages.NewAdminPage(client)

	// Empty order items rejected (4xx, not 5xx).
	resp := commerce.CreateOrder(ctx, "test-token", map[string]interface{}{
		"customer_id": 1, "restaurant_id": "1", "items": []interface{}{},
	})
	commerce.Assert(t, resp, "POST", "/api/v1/orders").StatusCodeIn(400, 401, 403, 422)

	// Admin surface refuses anonymous callers.
	aresp := admin.Dashboard(ctx, "")
	admin.Assert(t, aresp, "GET", "/api/v1/admin/dashboard").StatusCodeIn(401, 403)
}

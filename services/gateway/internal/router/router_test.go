package router

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"com.bhukkad/gateway/internal/config"
)

func TestRouter_NewRouter(t *testing.T) {
	r := NewRouter(nil)
	if r == nil {
		t.Fatal("expected non-nil router")
	}
	if r.App() == nil {
		t.Fatal("expected non-nil app")
	}
}

func TestRouter_HealthHandler(t *testing.T) {
	r := NewRouter(nil)
	app := r.App()

	req := http.Request{
		Method: "GET",
		URL:    &url.URL{Path: "/health"},
		Header: make(http.Header),
	}
	resp, err := app.Test(&req, -1)
	if err != nil {
		t.Fatalf("test client error: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
}

func TestRouter_CircuitBreakerCreation(t *testing.T) {
	r := NewRouter(nil)

	cb1 := r.circuitBreakers.GetOrCreate("identity")
	cb2 := r.circuitBreakers.GetOrCreate("identity")
	if cb1 != cb2 {
		t.Fatal("expected same circuit breaker instance for same service")
	}

	cb3 := r.circuitBreakers.GetOrCreate("catalog")
	if cb1 == cb3 {
		t.Fatal("expected different circuit breaker instances for different services")
	}
}

func TestRouter_ConfigDefault(t *testing.T) {
	cfg := config.NewGatewayConfig()
	if cfg.Port == "" {
		t.Fatal("expected non-empty port")
	}
	if cfg.MaxRequestBytes <= 0 {
		t.Fatal("expected positive max request bytes")
	}
	if cfg.MaxResponseBytes <= 0 {
		t.Fatal("expected positive max response bytes")
	}
}

func TestRouter_UnknownService(t *testing.T) {
	r := NewRouter(nil)
	app := r.App()

	req := http.Request{
		Method: "GET",
		URL:    &url.URL{Path: "/api/v1/unknownservice/test"},
		Header: make(http.Header),
	}
	resp, err := app.Test(&req, -1)
	if err != nil {
		t.Fatalf("test client error: %v", err)
	}
	defer resp.Body.Close()
	// Unknown service falls through to /api/* unmatched handler returning 404
	if resp.StatusCode != 404 {
		t.Fatalf("expected 404 for unknown service, got %d", resp.StatusCode)
	}
}

func TestRouter_NotFound(t *testing.T) {
	r := NewRouter(nil)
	app := r.App()

	req := http.Request{
		Method: "GET",
		URL:    &url.URL{Path: "/nonexistent"},
		Header: make(http.Header),
	}
	resp, err := app.Test(&req, -1)
	if err != nil {
		t.Fatalf("test client error: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 404 {
		t.Fatalf("expected 404 for not found, got %d", resp.StatusCode)
	}
}

func TestRouter_CORSHeaders(t *testing.T) {
	r := NewRouter(nil)
	app := r.App()

	req := http.Request{
		Method: "OPTIONS",
		URL:    &url.URL{Path: "/api/v1/catalog/test"},
		Header: http.Header{
			"Origin": []string{"https://example.com"},
		},
	}
	resp, err := app.Test(&req, -1)
	if err != nil {
		t.Fatalf("test client error: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 204 {
		t.Fatalf("expected 204 for OPTIONS, got %d", resp.StatusCode)
	}
	if resp.Header.Get("Access-Control-Allow-Origin") != "https://example.com" {
		t.Fatalf("expected CORS origin https://example.com, got %s", resp.Header.Get("Access-Control-Allow-Origin"))
	}
}

func TestRouter_SecurityHeaders(t *testing.T) {
	r := NewRouter(nil)
	app := r.App()

	req := http.Request{
		Method: "GET",
		URL:    &url.URL{Path: "/health"},
		Header: make(http.Header),
	}
	resp, err := app.Test(&req, -1)
	if err != nil {
		t.Fatalf("test client error: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	if resp.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("expected X-Content-Type-Options nosniff, got %s", resp.Header.Get("X-Content-Type-Options"))
	}
	if resp.Header.Get("X-Frame-Options") != "DENY" {
		t.Fatalf("expected X-Frame-Options DENY, got %s", resp.Header.Get("X-Frame-Options"))
	}
}

func TestRouter_RequestID(t *testing.T) {
	r := NewRouter(nil)
	app := r.App()

	req := http.Request{
		Method: "GET",
		URL:    &url.URL{Path: "/health"},
		Header: make(http.Header),
	}
	resp, err := app.Test(&req, -1)
	if err != nil {
		t.Fatalf("test client error: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	requestID := resp.Header.Get("X-Request-ID")
	if requestID == "" {
		t.Fatal("expected X-Request-ID header")
	}
}

func TestRouter_UnmatchedAPI(t *testing.T) {
	r := NewRouter(nil)
	app := r.App()

	req := http.Request{
		Method: "GET",
		URL:    &url.URL{Path: "/api/v1/unknownservice/test"},
		Header: make(http.Header),
	}
	resp, err := app.Test(&req, -1)
	if err != nil {
		t.Fatalf("test client error: %v", err)
	}
	defer resp.Body.Close()
	// Unknown service falls through to /api/* unmatched handler returning 404
	if resp.StatusCode != 404 {
		t.Fatalf("expected 404 for unknown service, got %d", resp.StatusCode)
	}
}

func TestRouter_Fallback(t *testing.T) {
	r := NewRouter(nil)
	app := r.App()

	req := http.Request{
		Method: "GET",
		URL:    &url.URL{Path: "/fallback/identity"},
		Header: make(http.Header),
	}
	resp, err := app.Test(&req, -1)
	if err != nil {
		t.Fatalf("test client error: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 503 {
		t.Fatalf("expected 503 for fallback, got %d", resp.StatusCode)
	}
}

func TestCircuitBreaker_OpenAfterFailures(t *testing.T) {
	cb := NewCircuitBreaker("test-service", 5, 30*time.Second)

	// Record 5 failures to open the breaker
	for i := 0; i < 5; i++ {
		cb.recordFailure()
	}
	if !cb.isOpen() {
		t.Fatal("expected circuit breaker to be open after 5 failures")
	}

	// Record a success to close it
	cb.recordSuccess()
	if cb.isOpen() {
		t.Fatal("expected circuit breaker to be closed after success")
	}
}

func TestRouter_APIVersioningHeaders(t *testing.T) {
	r := NewRouter(nil)
	app := r.App()

	req := http.Request{
		Method: "GET",
		URL:    &url.URL{Path: "/api/v1/test"},
		Header: make(http.Header),
	}
	resp, err := app.Test(&req, -1)
	if err != nil {
		t.Fatalf("test client error: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 404 {
		t.Fatalf("expected 404 (no route), got %d", resp.StatusCode)
	}
	// API versioning middleware adds deprecation headers even on 404
	if resp.Header.Get("Deprecation") != "true" {
		t.Fatal("expected Deprecation header for v1 path")
	}
}

func TestRouter_MetricsEndpoint(t *testing.T) {
	r := NewRouter(config.NewGatewayConfig())
	req := httptest.NewRequest("GET", "/metrics", nil)
	resp, err := r.App().Test(req, -1)
	if err != nil {
		t.Fatalf("test client error: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	body := make([]byte, 1024)
	n, _ := resp.Body.Read(body)
	if !strings.Contains(string(body[:n]), "gateway_up") {
		t.Fatalf("expected gateway_up metric, got %s", string(body[:n]))
	}
}

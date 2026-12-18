package client

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	platformlogger "github.com/bhukkad/platform/logger"
	"github.com/bhukkad/platform/middleware"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDefaultClientOptions(t *testing.T) {
	o := DefaultClientOptions("svc")
	assert.Equal(t, "svc", o.ServiceName)
	assert.Equal(t, 30*time.Second, o.Timeout)
	assert.True(t, o.EnableTracing)
	assert.True(t, o.EnableMetrics)
}

func TestNewHTTPClientFactory(t *testing.T) {
	f := NewHTTPClientFactory()
	assert.NotNil(t, f)
	assert.Equal(t, 30*time.Second, f.defaultTimeout)
	assert.NotNil(t, f.tracePropagator)
}

func echoServer(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		w.Header().Set("X-Echo-Header", r.Header.Get("X-Custom"))
		w.Header().Set("X-Req-ID-Echo", r.Header.Get("X-Request-ID"))
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("method=" + r.Method + " body=" + string(body)))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestCreateClientBasic(t *testing.T) {
	srv := echoServer(t)
	f := NewHTTPClientFactory()
	c := f.CreateClient(ClientOptions{ServiceName: "test", Timeout: 2 * time.Second})
	require.NotNil(t, c)
	resp, err := c.Get(srv.URL)
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, 200, resp.StatusCode)
}

func TestCreateClientWithHeaders(t *testing.T) {
	srv := echoServer(t)
	f := NewHTTPClientFactory()
	c := f.CreateClient(ClientOptions{
		ServiceName: "test", Timeout: 2 * time.Second,
		Headers: map[string]string{"X-Custom": "my-value"},
	})
	resp, err := c.Get(srv.URL)
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, "my-value", resp.Header.Get("X-Echo-Header"))
}

func TestCreateClientTracingSetsCorrelationID(t *testing.T) {
	srv := echoServer(t)
	f := NewHTTPClientFactory()
	c := f.CreateClient(ClientOptions{ServiceName: "test", Timeout: 2 * time.Second, EnableTracing: true})
	ctx := platformlogger.SetCorrelationID(context.Background(), "corr-123")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL, nil)
	require.NoError(t, err)
	resp, err := c.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, "corr-123", resp.Header.Get("X-Req-ID-Echo"))
}

func TestCreateClientTracingPreservesExistingRequestID(t *testing.T) {
	srv := echoServer(t)
	f := NewHTTPClientFactory()
	c := f.CreateClient(ClientOptions{ServiceName: "test", Timeout: 2 * time.Second, EnableTracing: true})
	ctx := platformlogger.SetCorrelationID(context.Background(), "corr-999")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL, nil)
	require.NoError(t, err)
	req.Header.Set("X-Request-ID", "existing-1")
	resp, err := c.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, "existing-1", resp.Header.Get("X-Req-ID-Echo"))
}

func TestCreateClientMetricsAndTracingAndHeadersCombined(t *testing.T) {
	srv := echoServer(t)
	f := NewHTTPClientFactory()
	c := f.CreateClient(ClientOptions{
		ServiceName: "combined", Timeout: 2 * time.Second,
		EnableTracing: true, EnableMetrics: true,
		Headers: map[string]string{"X-Custom": "combined-val"},
	})
	resp, err := c.Get(srv.URL)
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, 200, resp.StatusCode)
	assert.Equal(t, "combined-val", resp.Header.Get("X-Echo-Header"))
}

func TestCreateClientWithCircuitBreaker(t *testing.T) {
	srv := echoServer(t)
	f := NewHTTPClientFactory()
	c := f.CreateClient(ClientOptions{
		ServiceName: "cb-test", Timeout: 2 * time.Second,
		CircuitBreaker: &middleware.CircuitBreakerConfig{
			Enabled: true, Name: "cb-test", MaxRequests: 3,
			Interval: 10 * time.Second, Timeout: 30 * time.Second,
			FailureRatio: 0.5, MinRequests: 10,
		},
	})
	resp, err := c.Get(srv.URL)
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, 200, resp.StatusCode)
}

func TestCreateClientWithFallback(t *testing.T) {
	f := NewHTTPClientFactory()
	c := f.CreateClientWithFallback(ClientOptions{
		ServiceName: "fb", Timeout: time.Second,
		CircuitBreaker: &middleware.CircuitBreakerConfig{Enabled: true, Name: "fb"},
	}, func(*http.Request) (*http.Response, error) { return nil, errors.New("fallback") })
	assert.NotNil(t, c)

	c2 := f.CreateClientWithFallback(ClientOptions{ServiceName: "fb2"}, nil)
	assert.NotNil(t, c2)
}

func TestMetricsRoundTripperErrorAndServerError(t *testing.T) {
	// error path: unreachable
	rt := &metricsRoundTripper{baseRT: http.DefaultTransport, serviceName: "svc"}
	req, _ := http.NewRequest(http.MethodGet, "http://127.0.0.1:1/", nil)
	_, err := rt.RoundTrip(req)
	assert.Error(t, err)

	// 5xx path
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(500)
	}))
	defer srv.Close()
	req2, _ := http.NewRequest(http.MethodGet, srv.URL, nil)
	resp, err := rt.RoundTrip(req2)
	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.Equal(t, 500, resp.StatusCode)
	resp.Body.Close()
}

func TestHeaderRoundTripperClonesRequest(t *testing.T) {
	var seen string
	rt := &headerRoundTripper{
		baseRT: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			seen = r.Header.Get("X-Added")
			return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(""))}, nil
		}),
		headers: map[string]string{"X-Added": "yes"},
	}
	req, _ := http.NewRequest(http.MethodGet, "http://example.com/", nil)
	resp, err := rt.RoundTrip(req)
	require.NoError(t, err)
	resp.Body.Close()
	assert.Equal(t, "yes", seen)
	assert.Equal(t, "", req.Header.Get("X-Added"), "original request not mutated")
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestNewServiceClientsEmptyAndPartialAndFull(t *testing.T) {
	f := NewHTTPClientFactory()
	empty := NewServiceClients(f, nil)
	assert.Nil(t, empty.OrderService)
	assert.Nil(t, empty.WalletService)
	assert.Nil(t, empty.AuthService)
	assert.Nil(t, empty.CatalogService)
	assert.Nil(t, empty.CommerceService)
	assert.Nil(t, empty.NotificationService)
	assert.Nil(t, empty.VaultService)

	partial := NewServiceClients(f, map[string]string{"order": "http://order", "vault": "http://vault"})
	assert.NotNil(t, partial.OrderService)
	assert.NotNil(t, partial.VaultService)
	assert.Nil(t, partial.WalletService)

	full := NewServiceClients(f, map[string]string{
		"order": "http://o", "wallet": "http://w", "auth": "http://a",
		"catalog": "http://c", "commerce": "http://cm", "notification": "http://n", "vault": "http://v",
	})
	assert.NotNil(t, full.OrderService)
	assert.NotNil(t, full.WalletService)
	assert.NotNil(t, full.AuthService)
	assert.NotNil(t, full.CatalogService)
	assert.NotNil(t, full.CommerceService)
	assert.NotNil(t, full.NotificationService)
	assert.NotNil(t, full.VaultService)
}

func TestDoRequest(t *testing.T) {
	srv := echoServer(t)
	ctx := context.Background()

	// nil body GET
	resp, err := DoRequest(ctx, srv.Client(), http.MethodGet, srv.URL, nil)
	require.NoError(t, err)
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	assert.Contains(t, string(body), "method=GET")

	// JSON body POST
	resp, err = DoRequest(ctx, srv.Client(), http.MethodPost, srv.URL, map[string]string{"k": "v"})
	require.NoError(t, err)
	body, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	assert.Contains(t, string(body), `{"k":"v"}`)

	// unmarshalable body
	_, err = DoRequest(ctx, srv.Client(), http.MethodPost, srv.URL, make(chan int))
	assert.Error(t, err)

	// invalid URL
	_, err = DoRequest(ctx, srv.Client(), http.MethodGet, "://bad url", nil)
	assert.Error(t, err)

	// invalid method url with body path
	_, err = DoRequest(ctx, srv.Client(), http.MethodGet, "http://\x7f", map[string]int{"a": 1})
	assert.Error(t, err)

	// cancelled context surfaces client error
	cctx, cancel := context.WithCancel(ctx)
	cancel()
	_, err = DoRequest(cctx, srv.Client(), http.MethodGet, srv.URL, nil)
	assert.Error(t, err)
}

func TestDoRequestJSONContentType(t *testing.T) {
	var ct string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ct = r.Header.Get("Content-Type")
		_ = json.NewEncoder(w).Encode(map[string]bool{"ok": true})
	}))
	defer srv.Close()
	resp, err := DoRequest(context.Background(), srv.Client(), http.MethodPost, srv.URL, struct {
		Name string `json:"name"`
	}{"x"})
	require.NoError(t, err)
	resp.Body.Close()
	assert.Equal(t, "application/json", ct)
}

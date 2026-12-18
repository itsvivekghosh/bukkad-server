package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestReadBounded(t *testing.T) {
	body, err := ReadBounded(strings.NewReader("hello"), 10)
	if err != nil || string(body) != "hello" {
		t.Fatalf("unexpected: %q %v", body, err)
	}
	if _, err := ReadBounded(strings.NewReader("hello world"), 5); err != ErrBodyTooLarge {
		t.Fatalf("want ErrBodyTooLarge, got %v", err)
	}
}

func TestDoBoundedOKAndTooLarge(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("0123456789"))
	}))
	defer srv.Close()

	req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, srv.URL, nil)
	body, status, _, err := DoBounded(context.Background(), req, 5*time.Second, 4)
	if err != ErrBodyTooLarge {
		t.Fatalf("want ErrBodyTooLarge, got body=%q status=%d err=%v", body, status, err)
	}

	req, _ = http.NewRequestWithContext(context.Background(), http.MethodGet, srv.URL, nil)
	body, status, _, err = DoBounded(context.Background(), req, 5*time.Second, 100)
	if err != nil || status != 200 || string(body) != "0123456789" {
		t.Fatalf("unexpected: %q %d %v", body, status, err)
	}
}

func TestServiceAuthHeader(t *testing.T) {
	t.Setenv("SVC_TOKEN_X", "svc123")
	if got := ServiceAuthHeader("SVC_TOKEN_X", "Bearer user"); got != "Bearer svc123" {
		t.Fatalf("want service token, got %q", got)
	}
	if got := ServiceAuthHeader("SVC_TOKEN_UNSET_XYZ", "Bearer user"); got != "Bearer user" {
		t.Fatalf("want fallback, got %q", got)
	}
}

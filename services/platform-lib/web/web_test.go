package web

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestHTTPClient(t *testing.T) {
	client := NewClient(30 * time.Second)
	if client == nil {
		t.Fatal("expected non-nil client")
	}
	if client.client == nil {
		t.Fatal("expected non-nil inner client")
	}
}

func TestDefaultClient(t *testing.T) {
	client := DefaultClient()
	if client == nil {
		t.Fatal("expected non-nil client")
	}
	if client.client == nil {
		t.Fatal("expected non-nil inner client")
	}
}

func TestNewRequest(t *testing.T) {
	req, err := NewRequest("GET", "https://example.com", nil)
	if err != nil {
		t.Fatalf("failed to create request: %v", err)
	}
	if req.Method != "GET" {
		t.Fatalf("expected GET method, got %s", req.Method)
	}
	if req.URL.Host != "example.com" {
		t.Fatalf("expected example.com host, got %s", req.URL.Host)
	}
}

func TestClient_Get(t *testing.T) {
	client := NewClient(10 * time.Second)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	}))
	defer server.Close()

	resp, err := client.Get(server.URL)
	if err != nil {
		t.Fatalf("failed to get: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("failed to read body: %v", err)
	}
	if string(body) != "OK" {
		t.Fatalf("expected body OK, got %s", string(body))
	}
}

func TestClient_Post(t *testing.T) {
	client := NewClient(10 * time.Second)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		w.WriteHeader(http.StatusCreated)
	}))
	defer server.Close()

	resp, err := client.Post(server.URL, "application/json", nil)
	if err != nil {
		t.Fatalf("failed to post: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", resp.StatusCode)
	}
}

func TestClient_Do(t *testing.T) {
	client := NewClient(10 * time.Second)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	req, err := NewRequest("GET", server.URL, nil)
	if err != nil {
		t.Fatalf("failed to create request: %v", err)
	}

	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("failed to do request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}
}

func TestClientWithTLS(t *testing.T) {
	client := NewClientWithTLS(10*time.Second, nil)
	if client == nil {
		t.Fatal("expected non-nil client")
	}
	if client.client == nil {
		t.Fatal("expected non-nil inner client")
	}
}
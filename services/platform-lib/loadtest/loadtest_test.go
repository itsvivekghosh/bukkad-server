package loadtest

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestLoadTestConfig(t *testing.T) {
	config := NewLoadTestConfig()
	if config.Method != "GET" {
		t.Fatalf("expected GET method, got %s", config.Method)
	}
	if config.Concurrency != 10 {
		t.Fatalf("expected concurrency 10, got %d", config.Concurrency)
	}
	if config.Duration != 30*time.Second {
		t.Fatalf("expected duration 30s, got %v", config.Duration)
	}
	if config.Timeout != 10*time.Second {
		t.Fatalf("expected timeout 10s, got %v", config.Timeout)
	}
}

func TestLoadTestResult_SuccessRate(t *testing.T) {
	result := &LoadTestResult{}
	if result.SuccessRate() != 0 {
		t.Fatal("expected 0% success rate for 0 requests")
	}

	result.TotalRequests = 100
	result.SuccessfulRequests = 80
	if result.SuccessRate() != 80 {
		t.Fatalf("expected 80%% success rate, got %.1f", result.SuccessRate())
	}
}

func TestLoadTestResult_RequestsPerSecond(t *testing.T) {
	result := &LoadTestResult{}
	if result.RequestsPerSecond() != 0 {
		t.Fatal("expected 0 RPS for 0 duration")
	}

	result.TotalRequests = 100
	result.TotalDuration = 10 * time.Second
	if result.RequestsPerSecond() != 10 {
		t.Fatalf("expected 10 RPS, got %.1f", result.RequestsPerSecond())
	}
}

func TestLoadTester_Run(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("hello"))
	}))
	defer server.Close()

	config := NewLoadTestConfig()
	config.URL = server.URL
	config.Concurrency = 2
	config.Duration = 100 * time.Millisecond
	config.RequestsPerSec = 100

	tester := NewLoadTester(config)
	result, err := tester.Run(context.Background())
	if err != nil {
		t.Fatalf("load test failed: %v", err)
	}

	if result.TotalRequests == 0 {
		t.Fatal("expected at least 1 request")
	}
	if result.SuccessfulRequests == 0 {
		t.Fatal("expected at least 1 successful request")
	}
	if result.StartTime.IsZero() {
		t.Fatal("expected non-zero start time")
	}
	if result.EndTime.IsZero() {
		t.Fatal("expected non-zero end time")
	}
	if result.TotalDuration == 0 {
		t.Fatal("expected non-zero duration")
	}
}

func TestLoadTestHttpClient(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("test"))
	}))
	defer server.Close()

	client := NewLoadTestHttpClient()
	resp, err := client.Get(context.Background(), server.URL)
	if err != nil {
		t.Fatalf("GET failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	resp, err = client.Post(context.Background(), server.URL, `{"test":true}`)
	if err != nil {
		t.Fatalf("POST failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
}

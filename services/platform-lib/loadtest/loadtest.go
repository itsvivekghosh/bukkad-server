package loadtest

import (
	"context"
	"crypto/tls"
	"fmt"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

// LoadTestConfig holds load test configuration.
type LoadTestConfig struct {
	URL            string        `mapstructure:"url"`
	Method         string        `mapstructure:"method"`
	Headers        map[string]string `mapstructure:"headers"`
	Body           string        `mapstructure:"body"`
	Concurrency    int           `mapstructure:"concurrency"`
	Duration       time.Duration `mapstructure:"duration"`
	RequestsPerSec int           `mapstructure:"requests-per-sec"`
	Timeout        time.Duration `mapstructure:"timeout"`
	DisableKeepAlives bool       `mapstructure:"disable-keep-alives"`
	TLSConfig      *tls.Config   `mapstructure:"-"`
}

func NewLoadTestConfig() *LoadTestConfig {
	return &LoadTestConfig{
		Method:      "GET",
		Concurrency: 10,
		Duration:    30 * time.Second,
		Timeout:     10 * time.Second,
	}
}

// LoadTestResult holds the results of a load test.
type LoadTestResult struct {
	TotalRequests     int64
	SuccessfulRequests int64
	FailedRequests    int64
	TotalDuration     time.Duration
	AvgLatency        time.Duration
	MinLatency        time.Duration
	MaxLatency        time.Duration
	Errors            map[string]int64
	StatusCodes       map[int]int64
	StartTime         time.Time
	EndTime           time.Time
}

func (r *LoadTestResult) SuccessRate() float64 {
	if r.TotalRequests == 0 {
		return 0
	}
	return float64(r.SuccessfulRequests) / float64(r.TotalRequests) * 100
}

func (r *LoadTestResult) RequestsPerSecond() float64 {
	if r.TotalDuration == 0 {
		return 0
	}
	return float64(r.TotalRequests) / r.TotalDuration.Seconds()
}

// LoadTester runs load tests against HTTP endpoints.
type LoadTester struct {
	config *LoadTestConfig
	client *http.Client
	stats  *LoadTestResult
	mu     sync.Mutex
}

func NewLoadTester(config *LoadTestConfig) *LoadTester {
	if config == nil {
		config = NewLoadTestConfig()
	}
	client := &http.Client{
		Timeout: config.Timeout,
		Transport: &http.Transport{
			DisableKeepAlives: config.DisableKeepAlives,
			TLSClientConfig:   config.TLSConfig,
		},
	}
	return &LoadTester{
		config: config,
		client: client,
		stats: &LoadTestResult{
			Errors:      make(map[string]int64),
			StatusCodes: make(map[int]int64),
			MinLatency:  time.Hour,
		},
	}
}

func (t *LoadTester) Run(ctx context.Context) (*LoadTestResult, error) {
	var wg sync.WaitGroup
	var completed int32

	t.stats.StartTime = time.Now()

	for i := 0; i < t.config.Concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			t.worker(ctx)
			atomic.AddInt32(&completed, 1)
		}()
	}

	// Duration timer
	timer := time.NewTimer(t.config.Duration)
	defer timer.Stop()

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-timer.C:
		// Time's up
	}

	t.stats.EndTime = time.Now()
	t.stats.TotalDuration = t.stats.EndTime.Sub(t.stats.StartTime)
	return t.stats, nil
}

func (t *LoadTester) worker(ctx context.Context) {
	ticker := time.NewTicker(time.Second / time.Duration(t.config.RequestsPerSec))
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			t.makeRequest(ctx)
		}
	}
}

func (t *LoadTester) makeRequest(ctx context.Context) {
	req, err := http.NewRequestWithContext(ctx, t.config.Method, t.config.URL, nil)
	if err != nil {
		t.recordError(err.Error())
		return
	}
	for k, v := range t.config.Headers {
		req.Header.Set(k, v)
	}

	start := time.Now()
	resp, err := t.client.Do(req)
	latency := time.Since(start)

	t.mu.Lock()
	t.stats.TotalRequests++
	t.stats.TotalDuration += latency
	if latency < t.stats.MinLatency {
		t.stats.MinLatency = latency
	}
	if latency > t.stats.MaxLatency {
		t.stats.MaxLatency = latency
	}
	if err != nil {
		t.stats.FailedRequests++
		t.stats.Errors[err.Error()]++
		t.mu.Unlock()
		return
	}
	defer resp.Body.Close()
	t.stats.StatusCodes[resp.StatusCode]++
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		t.stats.SuccessfulRequests++
	} else {
		t.stats.FailedRequests++
		t.stats.Errors[fmt.Sprintf("HTTP %d", resp.StatusCode)]++
	}
	t.mu.Unlock()
}

func (t *LoadTester) recordError(err string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.stats.TotalRequests++
	t.stats.FailedRequests++
	t.stats.Errors[err]++
}

// LoadTestHttpClient is a simple HTTP client for load testing.
type LoadTestHttpClient struct {
	client *http.Client
}

func NewLoadTestHttpClient() *LoadTestHttpClient {
	return &LoadTestHttpClient{
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *LoadTestHttpClient) Get(ctx context.Context, url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	return c.client.Do(req)
}

func (c *LoadTestHttpClient) Post(ctx context.Context, url string, body string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	return c.client.Do(req)
}

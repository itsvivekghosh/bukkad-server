// Package framework provides the core HTTP client and request/response handling
// for the E2E test suite. It implements a fluent API for building requests
// with built-in retry logic, correlation IDs, and detailed logging.
package framework

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sync"
	"time"
)

// HTTPClient is a wrapper around http.Client with test-specific features
type HTTPClient struct {
	client     *http.Client
	baseURL    string
	headers    map[string]string
	timeout    time.Duration
	mu         sync.RWMutex
	requestLog []RequestLogEntry
}

// RequestLogEntry represents a logged HTTP request/response
type RequestLogEntry struct {
	Timestamp     time.Time         `json:"timestamp"`
	Method        string            `json:"method"`
	URL           string            `json:"url"`
	RequestBody   string            `json:"request_body,omitempty"`
	ResponseBody  string            `json:"response_body,omitempty"`
	StatusCode    int               `json:"status_code"`
	Duration      time.Duration     `json:"duration_ms"`
	CorrelationID string            `json:"correlation_id"`
	Error         string            `json:"error,omitempty"`
	Headers       map[string]string `json:"headers,omitempty"`
}

// NewHTTPClient creates a new HTTP client for testing
func NewHTTPClient(baseURL string, timeout time.Duration) *HTTPClient {
	return &HTTPClient{
		baseURL: baseURL,
		timeout: timeout,
		client: &http.Client{
			Timeout: timeout,
			Transport: &http.Transport{
				MaxIdleConns:        100,
				MaxIdleConnsPerHost: 100,
				IdleConnTimeout:     90 * time.Second,
			},
		},
		headers:    make(map[string]string),
		requestLog: make([]RequestLogEntry, 0),
	}
}

// SetHeader sets a default header for all requests
func (c *HTTPClient) SetHeader(key, value string) *HTTPClient {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.headers[key] = value
	return c
}

// SetAuth sets the Authorization header with a bearer token
func (c *HTTPClient) SetAuth(token string) *HTTPClient {
	return c.SetHeader("Authorization", "Bearer "+token)
}

// ClearAuth removes the Authorization header
func (c *HTTPClient) ClearAuth() *HTTPClient {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.headers, "Authorization")
	return c
}

// generateCorrelationID generates a unique correlation ID for request tracing
func generateCorrelationID() string {
	bytes := make([]byte, 16)
	_, _ = rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

// RequestBuilder provides a fluent API for building HTTP requests
type RequestBuilder struct {
	client        *HTTPClient
	method        string
	path          string
	queryParams   url.Values
	body          interface{}
	headers       map[string]string
	timeout       time.Duration
	ctx           context.Context
	correlationID string
}

// Request creates a new request builder
func (c *HTTPClient) Request(method, path string) *RequestBuilder {
	return &RequestBuilder{
		client:        c,
		method:        method,
		path:          path,
		queryParams:   make(url.Values),
		headers:       make(map[string]string),
		timeout:       c.timeout,
		ctx:           context.Background(),
		correlationID: generateCorrelationID(),
	}
}

// GET creates a GET request builder
func (c *HTTPClient) GET(path string) *RequestBuilder {
	return c.Request(http.MethodGet, path)
}

// POST creates a POST request builder
func (c *HTTPClient) POST(path string) *RequestBuilder {
	return c.Request(http.MethodPost, path)
}

// PUT creates a PUT request builder
func (c *HTTPClient) PUT(path string) *RequestBuilder {
	return c.Request(http.MethodPut, path)
}

// PATCH creates a PATCH request builder
func (c *HTTPClient) PATCH(path string) *RequestBuilder {
	return c.Request(http.MethodPatch, path)
}

// DELETE creates a DELETE request builder
func (c *HTTPClient) DELETE(path string) *RequestBuilder {
	return c.Request(http.MethodDelete, path)
}

// Query adds a query parameter
func (b *RequestBuilder) Query(key, value string) *RequestBuilder {
	b.queryParams.Add(key, value)
	return b
}

// Queries adds multiple query parameters
func (b *RequestBuilder) Queries(params map[string]string) *RequestBuilder {
	for k, v := range params {
		b.queryParams.Add(k, v)
	}
	return b
}

// Body sets the request body (will be JSON marshaled)
func (b *RequestBuilder) Body(body interface{}) *RequestBuilder {
	b.body = body
	return b
}

// Header adds a request header
func (b *RequestBuilder) Header(key, value string) *RequestBuilder {
	b.headers[key] = value
	return b
}

// Headers adds multiple headers
func (b *RequestBuilder) Headers(headers map[string]string) *RequestBuilder {
	for k, v := range headers {
		b.headers[k] = v
	}
	return b
}

// Timeout sets a custom timeout for this request
func (b *RequestBuilder) Timeout(timeout time.Duration) *RequestBuilder {
	b.timeout = timeout
	return b
}

// Context sets a custom context for the request
func (b *RequestBuilder) Context(ctx context.Context) *RequestBuilder {
	b.ctx = ctx
	return b
}

// CorrelationID sets a custom correlation ID
func (b *RequestBuilder) CorrelationID(id string) *RequestBuilder {
	b.correlationID = id
	return b
}

// Execute executes the built request and returns a Response
func (b *RequestBuilder) Execute() *Response {
	// Build URL
	fullURL := b.client.baseURL + b.path
	if len(b.queryParams) > 0 {
		fullURL += "?" + b.queryParams.Encode()
	}

	// Prepare body
	var bodyReader io.Reader
	var bodyString string
	if b.body != nil {
		bodyBytes, _ := json.Marshal(b.body)
		bodyString = string(bodyBytes)
		bodyReader = bytes.NewReader(bodyBytes)
	}

	// Create request
	req, err := http.NewRequestWithContext(b.ctx, b.method, fullURL, bodyReader)
	if err != nil {
		return &Response{
			Error:         fmt.Sprintf("failed to create request: %v", err),
			CorrelationID: b.correlationID,
		}
	}

	// Set headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Correlation-ID", b.correlationID)
	for k, v := range b.client.headers {
		req.Header.Set(k, v)
	}
	for k, v := range b.headers {
		req.Header.Set(k, v)
	}

	// Execute with custom timeout
	client := &http.Client{Timeout: b.timeout}
	start := time.Now()
	resp, err := client.Do(req)
	duration := time.Since(start)

	// Read response
	var responseBody string
	if resp != nil {
		defer resp.Body.Close()
		bodyBytes, _ := io.ReadAll(resp.Body)
		responseBody = string(bodyBytes)
	}

	// Log request
	logEntry := RequestLogEntry{
		Timestamp:     time.Now(),
		Method:        b.method,
		URL:           fullURL,
		RequestBody:   bodyString,
		ResponseBody:  responseBody,
		StatusCode:    0,
		Duration:      duration,
		CorrelationID: b.correlationID,
		Headers:       b.headers,
	}

	if err != nil {
		logEntry.Error = err.Error()
		logEntry.StatusCode = 0
		b.client.logRequest(logEntry)
		return &Response{
			StatusCode:    0,
			Body:          responseBody,
			Duration:      duration,
			Error:         err.Error(),
			CorrelationID: b.correlationID,
		}
	}

	logEntry.StatusCode = resp.StatusCode
	b.client.logRequest(logEntry)

	return &Response{
		StatusCode:    resp.StatusCode,
		Body:          responseBody,
		Headers:       resp.Header,
		Duration:      duration,
		CorrelationID: b.correlationID,
	}
}

// logRequest adds a request to the log
func (c *HTTPClient) logRequest(entry RequestLogEntry) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.requestLog = append(c.requestLog, entry)
}

// GetRequestLog returns all logged requests
func (c *HTTPClient) GetRequestLog() []RequestLogEntry {
	c.mu.RLock()
	defer c.mu.RUnlock()
	logCopy := make([]RequestLogEntry, len(c.requestLog))
	copy(logCopy, c.requestLog)
	return logCopy
}

// ClearRequestLog clears the request log
func (c *HTTPClient) ClearRequestLog() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.requestLog = make([]RequestLogEntry, 0)
}

// Response represents an HTTP response with assertion helpers
type Response struct {
	StatusCode    int           `json:"status_code"`
	Body          string        `json:"body"`
	Headers       http.Header   `json:"headers"`
	Duration      time.Duration `json:"duration_ms"`
	Error         string        `json:"error,omitempty"`
	CorrelationID string        `json:"correlation_id"`
}

// JSON unmarshals the response body into the provided struct
func (r *Response) JSON(target interface{}) error {
	if r.Body == "" {
		return fmt.Errorf("empty response body")
	}
	return json.Unmarshal([]byte(r.Body), target)
}

// GetHeader returns a response header value
func (r *Response) GetHeader(key string) string {
	return r.Headers.Get(key)
}

// GetCorrelationID returns the correlation ID
func (r *Response) GetCorrelationID() string {
	return r.CorrelationID
}

// BaseURL returns the client's base URL.
func (c *HTTPClient) BaseURL() string { return c.baseURL }

// Method returns the builder HTTP method.
func (b *RequestBuilder) Method() string { return b.method }

// Path returns the builder path.
func (b *RequestBuilder) Path() string { return b.path }

// BodyValue returns the builder body (before marshaling).
func (b *RequestBuilder) BodyValue() interface{} { return b.body }

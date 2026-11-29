package web

import (
	"crypto/tls"
	"io"
	"net/http"
	"time"
)

// Client is a wrapper around http.Client.
type Client struct {
	client *http.Client
}

// NewClient creates a new HTTP client.
func NewClient(timeout time.Duration) *Client {
	return &Client{
		client: &http.Client{
			Timeout: timeout,
		},
	}
}

// NewClientWithTLS creates a new HTTP client with TLS config.
func NewClientWithTLS(timeout time.Duration, tlsConfig *tls.Config) *Client {
	return &Client{
		client: &http.Client{
			Timeout: timeout,
			Transport: &http.Transport{
				TLSClientConfig: tlsConfig,
			},
		},
	}
}

// Get performs a GET request.
func (c *Client) Get(url string) (*http.Response, error) {
	return c.client.Get(url)
}

// Post performs a POST request.
func (c *Client) Post(url, contentType string, body io.Reader) (*http.Response, error) {
	return c.client.Post(url, contentType, body)
}

// Do performs an HTTP request.
func (c *Client) Do(req *http.Request) (*http.Response, error) {
	return c.client.Do(req)
}

// NewRequest creates a new HTTP request.
func NewRequest(method, url string, body io.Reader) (*http.Request, error) {
	return http.NewRequest(method, url, body)
}

// DefaultClient returns a default HTTP client.
func DefaultClient() *Client {
	return NewClient(30 * time.Second)
}
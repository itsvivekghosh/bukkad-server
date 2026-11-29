package web

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

type HTTPClient interface {
	Do(req *http.Request) (*http.Response, error)
	Get(ctx context.Context, url string, headers map[string]string) (*http.Response, error)
	Post(ctx context.Context, url string, body interface{}, headers map[string]string) (*http.Response, error)
	Put(ctx context.Context, url string, body interface{}, headers map[string]string) (*http.Response, error)
	Patch(ctx context.Context, url string, body interface{}, headers map[string]string) (*http.Response, error)
	Delete(ctx context.Context, url string, headers map[string]string) (*http.Response, error)
}

type Client struct {
	client  *http.Client
	baseURL string
	headers map[string]string
}

type ClientConfig struct {
	BaseURL     string
	Timeout     time.Duration
	MaxIdleConns int
	Headers     map[string]string
}

func NewClient(config ClientConfig) *Client {
	if config.Timeout == 0 {
		config.Timeout = 30 * time.Second
	}
	if config.MaxIdleConns == 0 {
		config.MaxIdleConns = 100
	}

	client := &http.Client{
		Timeout: config.Timeout,
		Transport: &http.Transport{
			MaxIdleConns:        config.MaxIdleConns,
			MaxIdleConnsPerHost: 10,
			IdleConnTimeout:     90 * time.Second,
		},
	}

	return &Client{
		client:  client,
		baseURL: config.BaseURL,
		headers: config.Headers,
	}
}

func (c *Client) doRequest(ctx context.Context, method, path string, body interface{}, headers map[string]string) (*http.Response, error) {
	url := c.baseURL + path

	var bodyReader io.Reader
	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		bodyReader = bytes.NewReader(jsonData)
	}

	req, err := http.NewRequestWithContext(ctx, method, url, bodyReader)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	for k, v := range c.headers {
		req.Header.Set(k, v)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	return c.client.Do(req)
}

func (c *Client) Get(ctx context.Context, path string, headers map[string]string) (*http.Response, error) {
	return c.doRequest(ctx, "GET", path, nil, headers)
}

func (c *Client) Post(ctx context.Context, path string, body interface{}, headers map[string]string) (*http.Response, error) {
	return c.doRequest(ctx, "POST", path, body, headers)
}

func (c *Client) Put(ctx context.Context, path string, body interface{}, headers map[string]string) (*http.Response, error) {
	return c.doRequest(ctx, "PUT", path, body, headers)
}

func (c *Client) Patch(ctx context.Context, path string, body interface{}, headers map[string]string) (*http.Response, error) {
	return c.doRequest(ctx, "PATCH", path, body, headers)
}

func (c *Client) Delete(ctx context.Context, path string, headers map[string]string) (*http.Response, error) {
	return c.doRequest(ctx, "DELETE", path, nil, headers)
}

func (c *Client) GetJSON(ctx context.Context, path string, result interface{}, headers map[string]string) error {
	resp, err := c.Get(ctx, path, headers)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, resp.Status)
	}

	return json.NewDecoder(resp.Body).Decode(result)
}

func (c *Client) PostJSON(ctx context.Context, path string, body, result interface{}, headers map[string]string) error {
	resp, err := c.Post(ctx, path, body, headers)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, resp.Status)
	}

	return json.NewDecoder(resp.Body).Decode(result)
}

func (c *Client) PutJSON(ctx context.Context, path string, body, result interface{}, headers map[string]string) error {
	resp, err := c.Put(ctx, path, body, headers)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, resp.Status)
	}

	return json.NewDecoder(resp.Body).Decode(result)
}

func (c *Client) DeleteJSON(ctx context.Context, path string, result interface{}, headers map[string]string) error {
	resp, err := c.Delete(ctx, path, headers)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, resp.Status)
	}

	if result != nil {
		return json.NewDecoder(resp.Body).Decode(result)
	}
	return nil
}

func (c *Client) WithHeader(key, value string) *Client {
	newClient := *c
	newClient.headers = make(map[string]string)
	for k, v := range c.headers {
		newClient.headers[k] = v
	}
	newClient.headers[key] = value
	return &newClient
}

func (c *Client) WithHeaders(headers map[string]string) *Client {
	newClient := *c
	newClient.headers = make(map[string]string)
	for k, v := range c.headers {
		newClient.headers[k] = v
	}
	for k, v := range headers {
		newClient.headers[k] = v
	}
	return &newClient
}

func (c *Client) WithBaseURL(baseURL string) *Client {
	newClient := *c
	newClient.baseURL = baseURL
	return &newClient
}

type RoundTripperFunc func(*http.Request) (*http.Response, error)

func (f RoundTripperFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func NewClientWithTransport(transport http.RoundTripper) *Client {
	return &Client{
		client: &http.Client{
			Transport: transport,
		},
	}
}

func BuildURL(base string, path string, params map[string]string) (string, error) {
	u, err := url.Parse(base)
	if err != nil {
		return "", err
	}

	u.Path = path
	if params != nil {
		q := u.Query()
		for k, v := range params {
			q.Set(k, v)
		}
		u.RawQuery = q.Encode()
	}

	return u.String(), nil
}

func ParseFormValues(data map[string]string) string {
	values := url.Values{}
	for k, v := range data {
		values.Set(k, v)
	}
	return values.Encode()
}

func ParseJSONBody(body io.Reader, v interface{}) error {
	return json.NewDecoder(body).Decode(v)
}

func ReadBody(resp *http.Response) ([]byte, error) {
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}

func CheckStatus(resp *http.Response) error {
	if resp.StatusCode >= 400 {
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, resp.Status)
	}
	return nil
}

type RequestBuilder struct {
	client  *Client
	method  string
	path    string
	body    interface{}
	headers map[string]string
	query   map[string]string
}

func (c *Client) NewRequest(method, path string) *RequestBuilder {
	return &RequestBuilder{
		client:  c,
		method:  method,
		path:    path,
		headers: make(map[string]string),
		query:   make(map[string]string),
	}
}

func (rb *RequestBuilder) Header(key, value string) *RequestBuilder {
	if rb.headers == nil {
		rb.headers = make(map[string]string)
	}
	rb.headers[key] = value
	return rb
}

func (rb *RequestBuilder) Query(key, value string) *RequestBuilder {
	if rb.query == nil {
		rb.query = make(map[string]string)
	}
	rb.query[key] = value
	return rb
}

func (rb *RequestBuilder) Body(body interface{}) *RequestBuilder {
	rb.body = body
	return rb
}

func (rb *RequestBuilder) Do(ctx context.Context) (*http.Response, error) {
	if len(rb.query) > 0 {
		params := url.Values{}
		for k, v := range rb.query {
			params.Set(k, v)
		}
		rb.path += "?" + params.Encode()
	}

	return rb.client.doRequest(ctx, rb.method, rb.path, rb.body, rb.headers)
}

func (rb *RequestBuilder) JSON(ctx context.Context, result interface{}) error {
	resp, err := rb.Do(ctx)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, resp.Status)
	}

	return json.NewDecoder(resp.Body).Decode(result)
}
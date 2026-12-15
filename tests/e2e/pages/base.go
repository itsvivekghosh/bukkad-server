// Package pages implements the Page Object Model (POM) for the E2E suite.
//
// Each microservice has a dedicated page object. A page object is the ONLY
// place that knows that service's routes and payload shapes. Tests and
// journeys call intention-revealing methods (e.g. Identity.Register(...))
// instead of building URLs by hand, so a route change is a one-file edit.
//
// All page methods return *framework.Response. Typed decoding is done by
// callers via Response.JSON(&struct) or the IDFrom/Field helpers below, which
// keeps page objects small and avoids a proliferation of near-duplicate
// response structs (a previous version of this suite defined the same types
// in several files and could not compile).
package pages

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"bhukkad/e2e/assertions"
	"bhukkad/e2e/framework"
	"bhukkad/e2e/utils"
)

// BasePage provides shared request execution, decoding and assertion wiring.
type BasePage struct {
	client    *framework.HTTPClient
	service   string
	baseURL   string
	testName  string
	requestID string
}

// NewBasePage creates a page object bound to one service base URL.
func NewBasePage(client *framework.HTTPClient, service, baseURL string) *BasePage {
	return &BasePage{client: client, service: service, baseURL: baseURL}
}

// Client returns the underlying HTTP client.
func (p *BasePage) Client() *framework.HTTPClient { return p.client }

// BaseURL returns the service base URL.
func (p *BasePage) BaseURL() string { return p.baseURL }

// ServiceName returns the logical service name.
func (p *BasePage) ServiceName() string { return p.service }

// SetTestContext labels subsequent requests/assertions for reporting.
func (p *BasePage) SetTestContext(testName, requestID string) *BasePage {
	p.testName, p.requestID = testName, requestID
	return p
}

// Exec executes a builder, stamping the page correlation ID when set.
func (p *BasePage) Exec(req *framework.RequestBuilder) *framework.Response {
	if p.requestID != "" {
		req = req.CorrelationID(p.requestID)
	}
	return req.Execute()
}

// Req is a shorthand for client.Request.
func (p *BasePage) Req(method, path string) *framework.RequestBuilder {
	return p.client.Request(method, path)
}

// GET/POST/PUT/PATCH/DELETE shorthands keep page methods one line long.
func (p *BasePage) GET(path string) *framework.RequestBuilder    { return p.client.GET(path) }
func (p *BasePage) POST(path string) *framework.RequestBuilder   { return p.client.POST(path) }
func (p *BasePage) PUT(path string) *framework.RequestBuilder    { return p.client.PUT(path) }
func (p *BasePage) PATCH(path string) *framework.RequestBuilder  { return p.client.PATCH(path) }
func (p *BasePage) DELETE(path string) *framework.RequestBuilder { return p.client.DELETE(path) }

// Auth returns a builder pre-authenticated with token.
func (p *BasePage) Auth(req *framework.RequestBuilder, token string) *framework.RequestBuilder {
	if token != "" {
		req.Header("Authorization", "Bearer "+token)
	}
	return req
}

// QueryMap applies a string map as query parameters, skipping empty values.
func QueryMap(req *framework.RequestBuilder, params map[string]string) *framework.RequestBuilder {
	for k, v := range params {
		if v != "" {
			req.Query(k, v)
		}
	}
	return req
}

// Assert builds a context-rich assertion helper for a response. t may be any
// TestingT (typically *testing.T). Pass nil only when you intend to inspect
// results programmatically via AllPassed()/GetResults().
func (p *BasePage) Assert(t assertions.TestingT, resp *framework.Response, method, endpoint string) *assertions.AssertionHelper {
	body := ""
	if resp != nil {
		body = resp.Body
	}
	ctx := assertions.AssertionContext{
		TestName:      p.testName,
		Endpoint:      endpoint,
		Method:        method,
		ResponseBody:  body,
		CorrelationID: resp.GetCorrelationID(),
		Duration:      resp.Duration,
	}
	if resp != nil {
		ctx.StatusCode = resp.StatusCode
	}
	a := assertions.NewAssertionHelper(t, ctx)
	return a
}

// Decode unmarshals a success response body into target.
func Decode(resp *framework.Response, target interface{}) error {
	if resp == nil {
		return fmt.Errorf("nil response")
	}
	if resp.Error != "" {
		return fmt.Errorf("request error: %s", resp.Error)
	}
	return json.Unmarshal([]byte(resp.Body), target)
}

// IDFrom extracts the first non-empty field among candidates using dot paths
// such as "id", "data.id", "user.id", "ID". Server payloads differ per
// service (id vs ID vs data.id), so journeys use this instead of assuming.
func IDFrom(resp *framework.Response, fields ...string) string {
	if resp == nil {
		return ""
	}
	if len(fields) == 0 {
		fields = []string{"id", "ID", "data.id", "data.ID", "user.id"}
	}
	for _, f := range fields {
		if v, err := utils.ExtractJSONFieldString(resp.Body, f); err == nil && v != "" {
			return v
		}
	}
	return ""
}

// FieldFrom is IDFrom for arbitrary string fields.
func FieldFrom(resp *framework.Response, fields ...string) string { return IDFrom(resp, fields...) }

// WaitFor polls cond until it returns true, ctx/timeout elapses, or cond errors.
// Use for eventually-consistent flows (order status, delivery assignment).
func (p *BasePage) WaitFor(ctx context.Context, interval, timeout time.Duration, cond func() (bool, error)) error {
	deadline := time.Now().Add(timeout)
	for {
		ok, err := cond()
		if err != nil {
			return err
		}
		if ok {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("timed out after %s waiting for condition", timeout)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(interval):
		}
	}
}

// HealthCheck calls a conventional health path; callers ignore the result
// for services that expose a different one (see Gateway.HealthCheck).
func (p *BasePage) HealthCheck(ctx context.Context) *framework.Response {
	return p.Exec(p.client.GET("/health"))
}

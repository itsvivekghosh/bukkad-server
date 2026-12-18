// Package e2e provides the Bhukkad E2E test suite.
//
// It exercises every service the way the frontend would: through the gateway
// where possible, falling back to direct service ports. All requests are real
// HTTP calls with realistic payloads. Results are printed with colour and
// written to JSON + HTML reports with full request/response details.
package main

import (
	"net/http"
	"time"
)

// ---------------------------------------------------------------------------
// Service base URLs (direct ports, mirroring frontend gateway usage)
// ---------------------------------------------------------------------------
const (
	GW           = "http://127.0.0.1:8090"
	IDENTITY     = "http://127.0.0.1:8107"
	AUTH         = "http://127.0.0.1:8080"
	TENANT       = "http://127.0.0.1:8081"
	CATALOG      = "http://127.0.0.1:8101"
	ADMIN        = "http://127.0.0.1:8102"
	COMMERCE     = "http://127.0.0.1:8103"
	ENGAGEMENT   = "http://127.0.0.1:8104"
	NOTIFICATION = "http://127.0.0.1:8105"
)

// ---------------------------------------------------------------------------
// Result tracking
// ---------------------------------------------------------------------------
// Result represents the outcome of a single test case execution.
type Result struct {
	Name            string            `json:"name"`
	Method          string            `json:"method"`
	URL             string            `json:"url"`
	ExpectedStatus  []int             `json:"expected_status"`
	ActualStatus    int               `json:"actual_status"`
	Pass            bool              `json:"pass"`
	DurationMs      int64             `json:"duration_ms"`
	RequestBody     string            `json:"request_body,omitempty"`
	ResponseBody    string            `json:"response_body,omitempty"`
	ResponseHeaders http.Header       `json:"response_headers,omitempty"`
	Error           string            `json:"error,omitempty"`
	Timestamp       time.Time         `json:"timestamp"`
	Edge            bool              `json:"edge"`
}

// JSONCase defines a single test case loaded from the JSON suite file.
type JSONCase struct {
	Name            string                 `json:"name"`
	Method          string                 `json:"method"`
	Service         string                 `json:"service"`
	Base            string                 `json:"base"`
	Path            string                 `json:"path"`
	URL             string                 `json:"url"`
	Headers         map[string]string      `json:"headers"`
	Body            interface{}            `json:"body"`
	ExpectedStatus  []int                  `json:"expected_status"`
	ExpectedContains []string              `json:"expected_contains"`
	Extract         map[string]string      `json:"extract"`
	Edge            bool                   `json:"edge"`
	Skip            bool                   `json:"skip"`
}

// JSONSuite represents the complete test suite loaded from a JSON file.
type JSONSuite struct {
	BaseURL  string            `json:"base_url"`
	Services map[string]string `json:"services"`
	Cases    []JSONCase        `json:"cases"`
}

// ServiceEndpoints maps service names to their base URLs for the sweep phase.
var ServiceEndpoints = map[string]string{
	"identity":    IDENTITY,
	"auth":        AUTH,
	"tenant":      TENANT,
	"catalog":     CATALOG,
	"admin":       ADMIN,
	"commerce":    COMMERCE,
	"engagement":  ENGAGEMENT,
	"notification": NOTIFICATION,
	"gateway":     GW,
}

// TestContext holds the runtime context for variable substitution.
var TestContext = make(map[string]string)

// Results holds all test execution results.
var Results = make([]Result, 0)

// ANSI colour helpers for modern terminal output.
const (
	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorBlue   = "\033[34m"
	colorCyan   = "\033[36m"
	colorBold   = "\033[1m"
)

// DefaultTimeout is the default HTTP request timeout.
const DefaultTimeout = 20 * time.Second

// StreamTimeout is the timeout for SSE/streaming endpoints.
const StreamTimeout = 3 * time.Second
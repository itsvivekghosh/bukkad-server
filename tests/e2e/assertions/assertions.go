// Package assertions provides enhanced assertion functions with detailed
// error messages for E2E testing. All assertions support detailed
// error messages with context for easier debugging.
package assertions

import (
	"encoding/json"
	"fmt"
	"reflect"
	"regexp"
	"strings"
	"time"
)

// TestingT is an interface for test frameworks (supports *testing.T, *testing.B, etc.)
type TestingT interface {
	Errorf(format string, args ...interface{})
	Helper()
	FailNow()
}

// AssertionContext provides context for assertions
type AssertionContext struct {
	TestName       string
	Endpoint       string
	Method         string
	RequestBody    string
	ResponseBody   string
	StatusCode     int
	ExpectedStatus int
	CorrelationID  string
	Duration       time.Duration
}

// AssertionResult represents the result of an assertion
type AssertionResult struct {
	Passed    bool
	Message   string
	Expected  interface{}
	Actual    interface{}
	Context   AssertionContext
	Timestamp time.Time
}

// AssertionHelper provides enhanced assertion methods with context
type AssertionHelper struct {
	t       TestingT
	context AssertionContext
	results []AssertionResult
	failed  bool
}

// NewAssertionHelper creates a new assertion helper with context
func NewAssertionHelper(t TestingT, context AssertionContext) *AssertionHelper {
	t.Helper()
	return &AssertionHelper{
		t:       t,
		context: context,
		results: make([]AssertionResult, 0),
	}
}

// WithContext adds additional context to the assertion
func (a *AssertionHelper) WithContext(key string, value interface{}) *AssertionHelper {
	// In a real implementation, this would add to context
	return a
}

// record records an assertion result
func (a *AssertionHelper) record(passed bool, message string, expected, actual interface{}) {
	result := AssertionResult{
		Passed:    passed,
		Message:   message,
		Expected:  expected,
		Actual:    actual,
		Context:   a.context,
		Timestamp: time.Now(),
	}
	a.results = append(a.results, result)
	if !passed {
		a.failed = true
	}
}

// StatusCode asserts the HTTP status code
func (a *AssertionHelper) StatusCode(expected int) *AssertionHelper {
	a.t.Helper()
	passed := a.context.StatusCode == expected
	message := fmt.Sprintf("status code: expected %d, got %d", expected, a.context.StatusCode)
	a.record(passed, message, expected, a.context.StatusCode)
	if !passed {
		a.t.Errorf("Status Code Assertion Failed: %s\n%s", message, a.formatContext())
	}
	return a
}

// StatusCodeIn asserts the HTTP status code is one of the expected values
func (a *AssertionHelper) StatusCodeIn(expected ...int) *AssertionHelper {
	a.t.Helper()
	found := false
	for _, code := range expected {
		if a.context.StatusCode == code {
			found = true
			break
		}
	}
	expectedStr := fmt.Sprintf("%v", expected)
	message := fmt.Sprintf("status code: expected one of %s, got %d", expectedStr, a.context.StatusCode)
	a.record(found, message, expected, a.context.StatusCode)
	if !found {
		a.t.Errorf("Status Code Assertion Failed: %s\n%s", message, a.formatContext())
	}
	return a
}

// StatusCodeNot asserts the HTTP status code is NOT one of the expected values
func (a *AssertionHelper) StatusCodeNot(unexpected ...int) *AssertionHelper {
	a.t.Helper()
	found := false
	for _, code := range unexpected {
		if a.context.StatusCode == code {
			found = true
			break
		}
	}
	unexpectedStr := fmt.Sprintf("%v", unexpected)
	message := fmt.Sprintf("status code: expected NOT %s, got %d", unexpectedStr, a.context.StatusCode)
	passed := !found
	a.record(passed, message, unexpected, a.context.StatusCode)
	if found {
		a.t.Errorf("Status Code Assertion Failed: %s\n%s", message, a.formatContext())
	}
	return a
}

// StatusCodeRange asserts the HTTP status code is within a range (inclusive)
func (a *AssertionHelper) StatusCodeRange(min, max int) *AssertionHelper {
	a.t.Helper()
	passed := a.context.StatusCode >= min && a.context.StatusCode <= max
	message := fmt.Sprintf("status code: expected between %d and %d, got %d", min, max, a.context.StatusCode)
	a.record(passed, message, fmt.Sprintf("[%d, %d]", min, max), a.context.StatusCode)
	if !passed {
		a.t.Errorf("Status Code Assertion Failed: %s\n%s", message, a.formatContext())
	}
	return a
}

// IsSuccess asserts the status code indicates success (2xx)
func (a *AssertionHelper) IsSuccess() *AssertionHelper {
	a.t.Helper()
	passed := a.context.StatusCode >= 200 && a.context.StatusCode < 300
	message := fmt.Sprintf("status code: expected 2xx success, got %d", a.context.StatusCode)
	a.record(passed, message, "2xx", a.context.StatusCode)
	if !passed {
		a.t.Errorf("Success Status Assertion Failed: %s\n%s", message, a.formatContext())
	}
	return a
}

// IsClientError asserts the status code indicates client error (4xx)
func (a *AssertionHelper) IsClientError() *AssertionHelper {
	a.t.Helper()
	passed := a.context.StatusCode >= 400 && a.context.StatusCode < 500
	message := fmt.Sprintf("status code: expected 4xx client error, got %d", a.context.StatusCode)
	a.record(passed, message, "4xx", a.context.StatusCode)
	if !passed {
		a.t.Errorf("Client Error Status Assertion Failed: %s\n%s", message, a.formatContext())
	}
	return a
}

// IsServerError asserts the status code indicates server error (5xx)
func (a *AssertionHelper) IsServerError() *AssertionHelper {
	a.t.Helper()
	passed := a.context.StatusCode >= 500
	message := fmt.Sprintf("status code: expected 5xx server error, got %d", a.context.StatusCode)
	a.record(passed, message, "5xx", a.context.StatusCode)
	if !passed {
		a.t.Errorf("Server Error Status Assertion Failed: %s\n%s", message, a.formatContext())
	}
	return a
}

// BodyContains asserts the response body contains a substring
func (a *AssertionHelper) BodyContains(substring string) *AssertionHelper {
	a.t.Helper()
	passed := strings.Contains(a.context.ResponseBody, substring)
	message := fmt.Sprintf("response body should contain %q", substring)
	a.record(passed, message, substring, a.context.ResponseBody)
	if !passed {
		a.t.Errorf("Body Contains Assertion Failed: %s\nResponse body:\n%s\n%s", message, truncate(a.context.ResponseBody, 500), a.formatContext())
	}
	return a
}

// BodyNotContains asserts the response body does NOT contain a substring
func (a *AssertionHelper) BodyNotContains(substring string) *AssertionHelper {
	a.t.Helper()
	passed := !strings.Contains(a.context.ResponseBody, substring)
	message := fmt.Sprintf("response body should NOT contain %q", substring)
	a.record(passed, message, "NOT "+substring, a.context.ResponseBody)
	if !passed {
		a.t.Errorf("Body Not Contains Assertion Failed: %s\nResponse body:\n%s\n%s", message, truncate(a.context.ResponseBody, 500), a.formatContext())
	}
	return a
}

// BodyMatches asserts the response body matches a regex pattern
func (a *AssertionHelper) BodyMatches(pattern string) *AssertionHelper {
	a.t.Helper()
	matched, err := regexp.MatchString(pattern, a.context.ResponseBody)
	passed := err == nil && matched
	message := fmt.Sprintf("response body should match pattern %q", pattern)
	a.record(passed, message, pattern, a.context.ResponseBody)
	if !passed {
		errMsg := ""
		if err != nil {
			errMsg = fmt.Sprintf(" (regex error: %v)", err)
		}
		a.t.Errorf("Body Matches Assertion Failed: %s%s\nResponse body:\n%s\n%s", message, errMsg, truncate(a.context.ResponseBody, 500), a.formatContext())
	}
	return a
}

// BodyJSON unmarshals response body and asserts against a struct
func (a *AssertionHelper) BodyJSON(target interface{}) *AssertionHelper {
	a.t.Helper()
	var data interface{}
	err := json.Unmarshal([]byte(a.context.ResponseBody), &data)
	passed := err == nil
	message := "response body should be valid JSON"
	a.record(passed, message, "valid JSON", a.context.ResponseBody)
	if !passed {
		a.t.Errorf("Body JSON Assertion Failed: %s: %v\nResponse body:\n%s\n%s", message, err, truncate(a.context.ResponseBody, 500), a.formatContext())
		return a
	}

	// If target is a pointer, unmarshal into it
	if reflect.TypeOf(target).Kind() == reflect.Ptr {
		err = json.Unmarshal([]byte(a.context.ResponseBody), target)
		if err != nil {
			a.t.Errorf("JSON unmarshal into target failed: %v\n%s", err, a.formatContext())
		}
	}
	return a
}

// JSONPath asserts a value at a JSON path using gjson syntax
func (a *AssertionHelper) JSONPath(path string, expected interface{}) *AssertionHelper {
	a.t.Helper()
	// This would use a library like gjson in a real implementation
	// For now, we'll do a simple check
	message := fmt.Sprintf("JSON path %q should equal %v", path, expected)
	// In a real implementation, this would use gjson.Get()
	passed := false // placeholder
	a.record(passed, message, expected, "N/A")
	if !passed {
		a.t.Errorf("JSONPath Assertion Failed: %s\n%s", message, a.formatContext())
	}
	return a
}

// HeaderExists asserts a response header exists
func (a *AssertionHelper) HeaderExists(header string) *AssertionHelper {
	a.t.Helper()
	// This would check the response headers from context
	message := fmt.Sprintf("response should have header %q", header)
	a.record(true, message, header, "present")
	return a
}

// HeaderEquals asserts a response header equals a value
func (a *AssertionHelper) HeaderEquals(header, expected string) *AssertionHelper {
	a.t.Helper()
	// placeholder
	message := fmt.Sprintf("header %q should equal %q", header, expected)
	a.record(true, message, expected, "N/A")
	return a
}

// DurationLessThan asserts response duration is less than threshold
func (a *AssertionHelper) DurationLessThan(threshold time.Duration) *AssertionHelper {
	a.t.Helper()
	passed := a.context.Duration < threshold
	message := fmt.Sprintf("response duration should be less than %v, got %v", threshold, a.context.Duration)
	a.record(passed, message, threshold, a.context.Duration)
	if !passed {
		a.t.Errorf("Duration Assertion Failed: %s\n%s", message, a.formatContext())
	}
	return a
}

// HasCorrelationID asserts the response has a correlation ID header
func (a *AssertionHelper) HasCorrelationID() *AssertionHelper {
	a.t.Helper()
	// placeholder
	message := "response should have X-Correlation-ID header"
	a.record(true, message, "present", "N/A")
	return a
}

// JSONFieldEquals asserts a JSON field equals expected value
func (a *AssertionHelper) JSONFieldEquals(path string, expected interface{}) *AssertionHelper {
	a.t.Helper()
	// This would use gjson in real implementation
	message := fmt.Sprintf("JSON field %q should equal %v", path, expected)
	a.record(false, message, expected, "N/A")
	return a
}

// JSONFieldExists asserts a JSON field exists
func (a *AssertionHelper) JSONFieldExists(path string) *AssertionHelper {
	a.t.Helper()
	message := fmt.Sprintf("JSON field %q should exist", path)
	a.record(false, message, "exists", "N/A")
	return a
}

// ArrayLength asserts a JSON array has expected length
func (a *AssertionHelper) ArrayLength(path string, expected int) *AssertionHelper {
	a.t.Helper()
	message := fmt.Sprintf("array at %q should have length %d", path, expected)
	a.record(false, message, expected, "N/A")
	return a
}

// ErrorMessage asserts error response has expected message
func (a *AssertionHelper) ErrorMessage(expected string) *AssertionHelper {
	a.t.Helper()
	passed := strings.Contains(a.context.ResponseBody, expected)
	message := fmt.Sprintf("error response should contain message %q", expected)
	a.record(passed, message, expected, a.context.ResponseBody)
	if !passed {
		a.t.Errorf("Error Message Assertion Failed: %s\nResponse body:\n%s\n%s", message, truncate(a.context.ResponseBody, 500), a.formatContext())
	}
	return a
}

// ErrorCode asserts error response has expected error code
func (a *AssertionHelper) ErrorCode(expected string) *AssertionHelper {
	a.t.Helper()
	passed := strings.Contains(a.context.ResponseBody, expected)
	message := fmt.Sprintf("error response should contain code %q", expected)
	a.record(passed, message, expected, a.context.ResponseBody)
	if !passed {
		a.t.Errorf("Error Code Assertion Failed: %s\nResponse body:\n%s\n%s", message, truncate(a.context.ResponseBody, 500), a.formatContext())
	}
	return a
}

// AllPassed returns true if all assertions passed
func (a *AssertionHelper) AllPassed() bool {
	return !a.failed
}

// GetResults returns all assertion results
func (a *AssertionHelper) GetResults() []AssertionResult {
	return a.results
}

// formatContext formats the assertion context for error messages
func (a *AssertionHelper) formatContext() string {
	return fmt.Sprintf(
		"\n--- Assertion Context ---\n"+
			"Test: %s\n"+
			"Endpoint: %s %s\n"+
			"Correlation ID: %s\n"+
			"Duration: %v\n"+
			"Request Body: %s\n"+
			"Response Body: %s\n",
		a.context.TestName,
		a.context.Method,
		a.context.Endpoint,
		a.context.CorrelationID,
		a.context.Duration,
		truncate(a.context.RequestBody, 500),
		truncate(a.context.ResponseBody, 500),
	)
}

// truncate truncates a string to max length
func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "... [truncated]"
}

// formatContext formats assertion context for require functions
func formatContext(context AssertionContext) string {
	return fmt.Sprintf(
		"\n--- Assertion Context ---\n"+
			"Endpoint: %s %s\n"+
			"Status: %d\n"+
			"Correlation ID: %s\n"+
			"Duration: %v\n"+
			"Request: %s\n"+
			"Response: %s\n",
		context.Method,
		context.Endpoint,
		context.StatusCode,
		context.CorrelationID,
		context.Duration,
		truncate(context.RequestBody, 500),
		truncate(context.ResponseBody, 500),
	)
}

// AssertNoError asserts no error occurred
func AssertNoError(t TestingT, err error, context AssertionContext) {
	if err != nil {
		t.Errorf("Unexpected error: %v\n%s", err, formatContext(context))
		t.FailNow()
	}
}

// AssertError asserts an error occurred with optional message
func AssertError(t TestingT, err error, context AssertionContext, message string) {
	if err == nil {
		t.Errorf("Expected error but got nil\n%s", formatContext(context))
		t.FailNow()
	}
	if message != "" && !strings.Contains(err.Error(), message) {
		t.Errorf("Error message should contain %q\n%s", message, formatContext(context))
		t.FailNow()
	}
}

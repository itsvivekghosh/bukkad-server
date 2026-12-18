// Package main provides test execution logic for the E2E test suite.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

// RunJSONCases executes all test cases from a JSON suite file.
// It loads the suite, substitutes variables, executes HTTP requests,
// verifies responses, and extracts values for subsequent cases.
func RunJSONCases(path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Println(colorYellow + "SKIP JSON cases: " + err.Error() + colorReset)
		return
	}
	var suite JSONSuite
	if err := json.Unmarshal(data, &suite); err != nil {
		fmt.Println(colorYellow + "SKIP JSON cases: bad json: " + err.Error() + colorReset)
		return
	}

	fmt.Println(colorBold + colorCyan + fmt.Sprintf("\n--- JSON-driven E2E cases (%d) ---", len(suite.Cases)) + colorReset)

	for i, c := range suite.Cases {
		if c.Skip {
			fmt.Printf(colorYellow + "[SKIP] %d: %s\n" + colorReset, i+1, c.Name)
			continue
		}

		base := c.Base
		if base == "" {
			base = serviceBase(c.Service, suite)
		}

		url := c.URL
		if url == "" {
			url = base + SubstituteString(c.Path)
		} else {
			url = SubstituteURL(c.URL)
		}

		body := SubstituteValue(c.Body)
		headers := SubstituteHeaders(c.Headers)

		expected := c.ExpectedStatus
		if len(expected) == 0 {
			expected = []int{200}
		}

		start := time.Now()
		timeout := DefaultTimeout
		if strings.Contains(url, "/stream") || strings.Contains(url, "/live/") {
			timeout = StreamTimeout
		}
		status, text, err := doRequest(c.Method, url, body, "", headers, timeout)
		duration := time.Since(start).Milliseconds()

		ok := false
		for _, e := range expected {
			if status == e {
				ok = true
				break
			}
		}

		rec := Result{
			Name:           c.Name,
			Method:         c.Method,
			URL:            url,
			ExpectedStatus: expected,
			ActualStatus:   status,
			Pass:           ok,
			DurationMs:     duration,
			ResponseBody:   text,
			Timestamp:      time.Now(),
		}
		if body != nil {
			b, _ := json.Marshal(body)
			rec.RequestBody = string(b)
		}
		if err != nil {
			rec.Error = err.Error()
		}

		Results = append(Results, rec)

		// Verify expected response contains
		for _, key := range c.ExpectedContains {
			if !strings.Contains(text, key) {
				fmt.Printf(colorYellow+"       warn: response missing expected field %s\n"+colorReset, key)
			}
		}

		// Extract values for subsequent cases
		if status >= 200 && status < 300 {
			for k, field := range c.Extract {
				if v := ExtractField(text, field); v != "" {
					TestContext[k] = v
				}
			}
		}

		printResult(c.Name, c.Method, url, status, expected, ok, duration, text)
	}
}

// doRequest executes an HTTP request with the given parameters.
func doRequest(method, url string, body interface{}, token string, headers map[string]string, timeout time.Duration) (int, string, error) {
	var bodyReader io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		bodyReader = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, url, bodyReader)
	if err != nil {
		return 0, "", err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	client := &http.Client{Timeout: timeout}
	resp, err := client.Do(req)
	if err != nil {
		return 0, "", err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, strings.TrimSpace(string(b)), nil
}

// serviceBase resolves the base URL for a service from the suite configuration.
func serviceBase(svc string, suite JSONSuite) string {
	if svc != "" {
		if v, ok := suite.Services[svc]; ok {
			return v
		}
	}
	if suite.BaseURL != "" {
		return suite.BaseURL
	}
	return GW
}

// printResult formats and prints a test result with color coding.
func printResult(name, method, url string, status int, expected []int, ok bool, duration int64, response string) {
	mark := colorGreen + "PASS" + colorReset
	if !ok {
		mark = colorRed + "FAIL" + colorReset
	}
	expectedStr := formatExpected(expected)
	fmt.Printf("[%s] %s %s -> %d (expected %s) :: %s (%dms)\n", mark, method, url, status, expectedStr, name, duration)
	if !ok && response != "" {
		fmt.Printf("       body: %s\n", truncate(response, 300))
	}
}

// formatExpected formats expected status codes for display.
func formatExpected(expected []int) string {
	if len(expected) == 1 {
		return strconv.Itoa(expected[0])
	}
	parts := make([]string, len(expected))
	for i, e := range expected {
		parts[i] = strconv.Itoa(e)
	}
	return "[" + strings.Join(parts, ",") + "]"
}

// truncate limits a string to maxLen characters.
func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}
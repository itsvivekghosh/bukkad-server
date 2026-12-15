// Package main implements the Bhukkad E2E test suite in Go.
//
// It exercises every service the way the frontend would: through the gateway
// where possible, falling back to direct service ports. All requests are real
// HTTP calls with realistic payloads. Results are printed with colour and
// written to JSON + HTML reports with full request/response details.
//
// Usage:
//   go run ./scripts/e2e_go --report /tmp/bhukkad-e2e/report-go.json [--cases cases.json]
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"time"
)

func main() {
	rand.Seed(time.Now().UnixNano())

	// Parse command-line flags
	reportPath := flag.String("report", "/tmp/bhukkad-e2e/report-go.json", "Path to JSON report output")
	casesPath := flag.String("cases", "/Users/vivekghosh/Documents/vivekghosh/bhukkad/backend-server/scripts/e2e_go/cases.json", "Path to JSON test cases file")
	flag.Parse()

	fmt.Println(colorBold + colorCyan + "=== Bhukkad E2E Test Suite (Go) ===" + colorReset)
	fmt.Println("Starting at", time.Now().Format(time.RFC3339))

	// Seed runtime context used by JSON case substitution.
	ts := time.Now().Unix()
	TestContext["ts"] = strconv.FormatInt(ts, 10)
	TestContext["email"] = fmt.Sprintf("e2e-go-%d@example.com", ts)
	TestContext["password"] = "Str0ng!Pass123"
	TestContext["userUUID"] = "11111111-2222-3333-4444-555555555555"
	// Long strings for edge case testing
	TestContext["long_comment"] = strings.Repeat("This is a very long comment for edge case testing. ", 50)
	TestContext["long_content"] = strings.Repeat("Long content for edge case testing. ", 100)
	// Large items array for order oversized test
	items := make([]map[string]interface{}, 100)
	for i := 0; i < 100; i++ {
		items[i] = map[string]interface{}{
			"menu_item_id": 1,
			"name":         fmt.Sprintf("Item %d", i),
			"unit_price":   10.0,
			"quantity":     1,
		}
	}
	b, _ := json.Marshal(items)
	TestContext["large_items_array"] = string(b)

	// Run JSON-driven test cases
	RunJSONCases(*casesPath)

	// Run Postman collection sweep
	SweepPostman()

	// Summary
	passed, failed := countPass(), countFail()
	fmt.Printf("\n%s=== %d/%d passed (%d failed) ===%s\n", colorBold, passed, len(Results), failed, colorReset)

	// Generate reports
	WriteReports(*reportPath)

	if failed > 0 {
		os.Exit(1)
	}
}
// Package main provides reporting functionality for the E2E test suite.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"
)

// WriteReports generates JSON and HTML reports from the test results.
func WriteReports(jsonPath string) {
	htmlPath := strings.TrimSuffix(jsonPath, ".json") + ".html"
	writeJSONReport(jsonPath)
	writeHTMLReport(htmlPath)
}

// writeJSONReport writes the test results to a JSON file.
func writeJSONReport(path string) {
	f, err := os.Create(path)
	if err != nil {
		fmt.Println("cannot write json report:", err)
		return
	}
	defer f.Close()

	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	_ = enc.Encode(map[string]interface{}{
		"generated_at": time.Now().Format(time.RFC3339),
		"total":        len(Results),
		"passed":       countPass(),
		"failed":       countFail(),
		"results":      Results,
	})
	fmt.Println("JSON report:", path)
}

// writeHTMLReport writes the test results to an HTML file.
func writeHTMLReport(path string) {
	f, err := os.Create(path)
	if err != nil {
		fmt.Println("cannot write html report:", err)
		return
	}
	defer f.Close()

	fmt.Fprintln(f, "<!DOCTYPE html><html><head><meta charset='utf-8'><title>Bhukkad E2E Report</title>")
	fmt.Fprintln(f, "<style>")
	fmt.Fprintln(f, "body{font-family:sans-serif;margin:20px;background:#f8f9fa}")
	fmt.Fprintln(f, "h1{color:#2c3e50}")
	fmt.Fprintln(f, ".summary{background:white;padding:20px;border-radius:8px;box-shadow:0 2px 4px rgba(0,0,0,0.1);margin-bottom:20px}")
	fmt.Fprintln(f, ".stats{display:flex;gap:20px;margin-top:10px}")
	fmt.Fprintln(f, ".stat{flex:1;text-align:center;padding:15px;border-radius:6px}")
	fmt.Fprintln(f, ".stat.pass{background:#e8f5e9;color:#2e7d32}")
	fmt.Fprintln(f, ".stat.fail{background:#fdeaea;color:#c62828}")
	fmt.Fprintln(f, ".stat.skip{background:#fff3e0;color:#ef6c00}")
	fmt.Fprintln(f, "table{border-collapse:collapse;width:100%;background:white;border-radius:8px;overflow:hidden;box-shadow:0 2px 4px rgba(0,0,0,0.1)}")
	fmt.Fprintln(f, "th,td{border:1px solid #e0e0e0;padding:10px;font-size:13px;text-align:left}")
	fmt.Fprintln(f, "th{background:#2c3e50;color:white;font-weight:600}")
	fmt.Fprintln(f, "tr:nth-child(even){background:#fafafa}")
	fmt.Fprintln(f, "tr:hover{background:#f5f5f5}")
	fmt.Fprintln(f, ".badge{padding:4px 8px;border-radius:4px;font-size:11px;font-weight:600;display:inline-block}")
	fmt.Fprintln(f, ".badge.pass{background:#e8f5e9;color:#2e7d32}")
	fmt.Fprintln(f, ".badge.fail{background:#fdeaea;color:#c62828}")
	fmt.Fprintln(f, ".method{font-family:monospace;font-weight:600;padding:2px 6px;border-radius:3px}")
	fmt.Fprintln(f, ".method.GET{background:#e3f2fd;color:#1565c0}")
	fmt.Fprintln(f, ".method.POST{background:#e8f5e9;color:#2e7d32}")
	fmt.Fprintln(f, ".method.PUT{background:#fff3e0;color:#ef6c00}")
	fmt.Fprintln(f, ".method.DELETE{background:#fdeaea;color:#c62828}")
	fmt.Fprintln(f, ".method.PATCH{background:#f3e5f5;color:#7b1fa2}")
	fmt.Fprintln(f, ".url{font-family:monospace;color:#37474f;word-break:break-all}")
	fmt.Fprintln(f, ".duration{color:#78909c;font-size:12px}")
	fmt.Fprintln(f, ".edge{background:#fff3e0;color:#ef6c00;font-size:10px;padding:2px 6px;border-radius:3px}")
	fmt.Fprintln(f, "</style></head><body>")

	fmt.Fprintf(f, "<h1>Bhukkad E2E Test Report</h1>")
	fmt.Fprintf(f, "<p>Generated: %s</p>", time.Now().Format(time.RFC3339))

	passed, failed := countPass(), countFail()
	fmt.Fprintf(f, `<div class="summary">
		<p>Total: %d | <span style="color:#2e7d32">Passed: %d</span> | <span style="color:#c62828">Failed: %d</span></p>
		<div class="stats">
			<div class="stat pass">Passed<br><span style="font-size:24px">%d</span></div>
			<div class="stat fail">Failed<br><span style="font-size:24px">%d</span></div>
		</div>
	</div>`, len(Results), passed, failed, passed, failed)

	fmt.Fprintln(f, "<table><thead><tr>")
	fmt.Fprintln(f, "<th>Status</th><th>Method</th><th>URL</th><th>Expected</th><th>Actual</th><th>Name</th><th>Duration</th></tr></thead><tbody>")

	// Sort: failed first, then by name
	sorted := make([]Result, len(Results))
	copy(sorted, Results)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].Pass != sorted[j].Pass {
			return !sorted[i].Pass // failed first
		}
		return sorted[i].Name < sorted[j].Name
	})

	for _, r := range sorted {
		cls := "pass"
		txt := "PASS"
		if !r.Pass {
			cls = "fail"
			txt = "FAIL"
		}
		edgeBadge := ""
		if r.Edge {
			edgeBadge = `<span class="edge">EDGE</span> `
		}
		fmt.Fprintf(f, `<tr>
			<td><span class="badge %s">%s</span></td>
			<td><span class="method %s">%s</span></td>
			<td class="url">%s</td>
			<td>%v</td>
			<td>%d</td>
			<td>%s%s</td>
			<td class="duration">%dms</td>
		</tr>`,
			cls, txt, strings.ToUpper(r.Method), r.Method,
			htmlEscape(r.URL), r.ExpectedStatus, r.ActualStatus,
			edgeBadge, htmlEscape(r.Name), r.DurationMs)
	}

	fmt.Fprintln(f, "</tbody></table></body></html>")
	fmt.Println("HTML report:", path)
}

// countPass returns the number of passed tests.
func countPass() int {
	n := 0
	for _, r := range Results {
		if r.Pass {
			n++
		}
	}
	return n
}

// countFail returns the number of failed tests.
func countFail() int {
	return len(Results) - countPass()
}

// htmlEscape escapes HTML special characters.
func htmlEscape(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	s = strings.ReplaceAll(s, "\"", "&quot;")
	s = strings.ReplaceAll(s, "'", "&#39;")
	return s
}
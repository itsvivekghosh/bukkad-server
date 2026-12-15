// Package reporters provides Allure-style detailed test reporting
package reporters

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// AllureReporter generates Allure-compatible test reports
type AllureReporter struct {
	results   []TestResult
	outputDir string
	testRunID string
	startTime time.Time
	endTime   time.Time
}

// TestResult represents a single test result for Allure
type TestResult struct {
	UUID          string         `json:"uuid"`
	Name          string         `json:"name"`
	FullName      string         `json:"fullName"`
	Status        string         `json:"status"` // passed, failed, broken, skipped
	Stage         string         `json:"stage"`  // scheduled, running, finished
	Start         int64          `json:"start"`
	Stop          int64          `json:"stop"`
	Duration      int64          `json:"duration"`
	StatusCode    int            `json:"statusCode"`
	Labels        []Label        `json:"labels"`
	Parameters    []Parameter    `json:"parameters"`
	Steps         []Step         `json:"steps"`
	Attachments   []Attachment   `json:"attachments"`
	StatusDetails *StatusDetails `json:"statusDetails,omitempty"`
}

// Label represents an Allure label
type Label struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// Parameter represents a test parameter
type Parameter struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// Step represents a test step
type Step struct {
	Name        string       `json:"name"`
	Status      string       `json:"status"`
	Start       int64        `json:"start"`
	Stop        int64        `json:"stop"`
	Duration    int64        `json:"duration"`
	Steps       []Step       `json:"steps,omitempty"`
	Attachments []Attachment `json:"attachments,omitempty"`
}

// Attachment represents an Allure attachment
type Attachment struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Source      string `json:"source"`
	Description string `json:"description,omitempty"`
}

// StatusDetails represents status details for failed tests
type StatusDetails struct {
	Message string `json:"message,omitempty"`
	Trace   string `json:"trace,omitempty"`
}

// AllureReport represents the complete Allure report
type AllureReport struct {
	Results  []TestResult `json:"results"`
	Start    int64        `json:"start"`
	Stop     int64        `json:"stop"`
	Duration int64        `json:"duration"`
}

// NewAllureReporter creates a new Allure reporter
func NewAllureReporter(outputDir string) *AllureReporter {
	return &AllureReporter{
		results:   make([]TestResult, 0),
		outputDir: outputDir,
		testRunID: fmt.Sprintf("test-run-%d", time.Now().UnixNano()),
		startTime: time.Now(),
	}
}

// StartTest starts a new test
func (r *AllureReporter) StartTest(name, fullName string, labels []Label) *TestResult {
	result := TestResult{
		UUID:        generateUUID(),
		Name:        name,
		FullName:    fullName,
		Status:      "running",
		Stage:       "running",
		Start:       time.Now().UnixMilli(),
		Labels:      labels,
		Steps:       make([]Step, 0),
		Attachments: make([]Attachment, 0),
	}
	r.results = append(r.results, result)
	return &r.results[len(r.results)-1]
}

// AddStep adds a step to the current test
func (r *AllureReporter) AddStep(testIndex int, step Step) {
	if testIndex >= 0 && testIndex < len(r.results) {
		r.results[testIndex].Steps = append(r.results[testIndex].Steps, step)
	}
}

// AddAttachment adds an attachment to the current test
func (r *AllureReporter) AddAttachment(testIndex int, attachment Attachment) {
	if testIndex >= 0 && testIndex < len(r.results) {
		r.results[testIndex].Attachments = append(r.results[testIndex].Attachments, attachment)
	}
}

// FailTest marks a test as failed
func (r *AllureReporter) FailTest(testIndex int, message, trace string) {
	if testIndex >= 0 && testIndex < len(r.results) {
		r.results[testIndex].Status = "failed"
		r.results[testIndex].Stage = "finished"
		r.results[testIndex].Stop = time.Now().UnixMilli()
		r.results[testIndex].Duration = r.results[testIndex].Stop - r.results[testIndex].Start
		r.results[testIndex].StatusDetails = &StatusDetails{
			Message: message,
			Trace:   trace,
		}
	}
}

// PassTest marks a test as passed
func (r *AllureReporter) PassTest(testIndex int) {
	if testIndex >= 0 && testIndex < len(r.results) {
		r.results[testIndex].Status = "passed"
		r.results[testIndex].Stage = "finished"
		r.results[testIndex].Stop = time.Now().UnixMilli()
		r.results[testIndex].Duration = r.results[testIndex].Stop - r.results[testIndex].Start
	}
}

// SkipTest marks a test as skipped
func (r *AllureReporter) SkipTest(testIndex int, message string) {
	if testIndex >= 0 && testIndex < len(r.results) {
		r.results[testIndex].Status = "skipped"
		r.results[testIndex].Stage = "finished"
		r.results[testIndex].Stop = time.Now().UnixMilli()
		r.results[testIndex].Duration = r.results[testIndex].Stop - r.results[testIndex].Start
		r.results[testIndex].StatusDetails = &StatusDetails{
			Message: message,
		}
	}
}

// FinishTestRun finishes the test run and generates the report
func (r *AllureReporter) FinishTestRun() error {
	r.endTime = time.Now()

	// Create output directory
	if err := os.MkdirAll(r.outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	// Generate Allure results
	resultsDir := filepath.Join(r.outputDir, "allure-results")
	if err := os.MkdirAll(resultsDir, 0755); err != nil {
		return fmt.Errorf("failed to create allure-results directory: %w", err)
	}

	// Write individual result files
	for _, result := range r.results {
		fileName := fmt.Sprintf("%s-result.json", result.UUID)
		filePath := filepath.Join(resultsDir, fileName)
		data, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return fmt.Errorf("failed to marshal result: %w", err)
		}
		if err := os.WriteFile(filePath, data, 0644); err != nil {
			return fmt.Errorf("failed to write result file: %w", err)
		}
	}

	// Write summary report
	report := AllureReport{
		Results:  r.results,
		Start:    r.startTime.UnixMilli(),
		Stop:     r.endTime.UnixMilli(),
		Duration: r.endTime.Sub(r.startTime).Milliseconds(),
	}
	reportPath := filepath.Join(r.outputDir, "allure-report.json")
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal report: %w", err)
	}
	if err := os.WriteFile(reportPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write report: %w", err)
	}

	return nil
}

// GetResults returns all test results
func (r *AllureReporter) GetResults() []TestResult {
	return r.results
}

// GetPassedCount returns the number of passed tests
func (r *AllureReporter) GetPassedCount() int {
	count := 0
	for _, r := range r.results {
		if r.Status == "passed" {
			count++
		}
	}
	return count
}

// GetFailedCount returns the number of failed tests
func (r *AllureReporter) GetFailedCount() int {
	count := 0
	for _, r := range r.results {
		if r.Status == "failed" {
			count++
		}
	}
	return count
}

// GetSkippedCount returns the number of skipped tests
func (r *AllureReporter) GetSkippedCount() int {
	count := 0
	for _, r := range r.results {
		if r.Status == "skipped" {
			count++
		}
	}
	return count
}

// GetTotalCount returns the total number of tests
func (r *AllureReporter) GetTotalCount() int {
	return len(r.results)
}

// generateUUID generates a UUID-shaped unique ID.
func generateUUID() string {
	n := time.Now().UnixNano()
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		uint32(n), uint32(n>>32)&0xFFFF,
		uint32(n>>48)&0x0FFF|0x4000,
		uint32(n>>52)&0x3FFF|0x8000,
		uint64(n)&0xFFFFFFFFFFFF)
}

// HTMLReporter generates HTML reports
type HTMLReporter struct {
	results   []TestResult
	outputDir string
	startTime time.Time
	endTime   time.Time
}

// NewHTMLReporter creates a new HTML reporter
func NewHTMLReporter(outputDir string) *HTMLReporter {
	return &HTMLReporter{
		results:   make([]TestResult, 0),
		outputDir: outputDir,
		startTime: time.Now(),
	}
}

// AddResult adds a test result
func (r *HTMLReporter) AddResult(result TestResult) {
	r.results = append(r.results, result)
}

// GenerateReport generates the HTML report
func (r *HTMLReporter) GenerateReport() error {
	r.endTime = time.Now()

	if err := os.MkdirAll(r.outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	// Generate HTML
	html := r.generateHTML()
	filePath := filepath.Join(r.outputDir, "report.html")
	return os.WriteFile(filePath, []byte(html), 0644)
}

func (r *HTMLReporter) generateHTML() string {
	var sb strings.Builder

	sb.WriteString("<!DOCTYPE html>\n<html><head>")
	sb.WriteString("<meta charset='utf-8'>")
	sb.WriteString("<title>E2E Test Report</title>")
	sb.WriteString("<style>")
	sb.WriteString(`
		body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif; margin: 0; padding: 20px; background: #f5f5f5; }
		.container { max-width: 1200px; margin: 0 auto; background: white; border-radius: 8px; box-shadow: 0 2px 10px rgba(0,0,0,0.1); overflow: hidden; }
		header { background: linear-gradient(135deg, #667eea 0%, #764ba2 100%); color: white; padding: 30px; }
		h1 { margin: 0; font-size: 28px; }
		.subtitle { opacity: 0.9; margin-top: 8px; }
		.summary { display: flex; padding: 20px; gap: 15px; flex-wrap: wrap; }
		.stat { flex: 1; min-width: 120px; padding: 20px; border-radius: 8px; text-align: center; }
		.stat.pass { background: #e8f5e9; color: #2e7d32; }
		.stat.fail { background: #fdeaea; color: #c62828; }
		.stat.skip { background: #fff3e0; color: #ef6c00; }
		.stat.running { background: #e3f2fd; color: #1565c0; }
		.stat-value { font-size: 32px; font-weight: bold; display: block; }
		.stat-label { font-size: 14px; opacity: 0.8; margin-top: 4px; }
		table { width: 100%; border-collapse: collapse; margin-top: 20px; }
		th, td { padding: 12px 16px; text-align: left; border-bottom: 1px solid #eee; }
		th { background: #f8f9fa; font-weight: 600; color: #333; }
		tr:hover { background: #fafafa; }
		.badge { display: inline-block; padding: 4px 10px; border-radius: 12px; font-size: 11px; font-weight: 600; text-transform: uppercase; }
		.badge.passed { background: #e8f5e9; color: #2e7d32; }
		.badge.failed { background: #fdeaea; color: #c62828; }
		.badge.skipped { background: #fff3e0; color: #ef6c00; }
		.badge.running { background: #e3f2fd; color: #1565c0; }
		.method { font-family: monospace; padding: 2px 6px; border-radius: 3px; font-weight: 600; font-size: 11px; }
		.method.GET { background: #e3f2fd; color: #1565c0; }
		.method.POST { background: #e8f5e9; color: #2e7d32; }
		.method.PUT { background: #fff3e0; color: #ef6c00; }
		.method.DELETE { background: #fdeaea; color: #c62828; }
		.method.PATCH { background: #f3e5f5; color: #7b1fa2; }
		.url { font-family: monospace; color: #37474f; word-break: break-all; max-width: 300px; }
		.duration { color: #78909c; font-size: 12px; }
		.tags { display: flex; gap: 4px; flex-wrap: wrap; }
		.tag { background: #e3f2fd; color: #1565c0; padding: 2px 8px; border-radius: 10px; font-size: 10px; }
		.edge { background: #fff3e0; color: #ef6c00; font-size: 10px; padding: 2px 6px; border-radius: 3px; }
		.expandable { cursor: pointer; }
		.details { display: none; padding: 10px; background: #fafafa; border-left: 3px solid #667eea; margin-top: 5px; font-family: monospace; font-size: 12px; white-space: pre-wrap; }
		.error { color: #c62828; }
		footer { text-align: center; padding: 20px; color: #78909c; font-size: 12px; }
	`)
	sb.WriteString("</style></head><body>")
	sb.WriteString("<div class='container'>")

	// Header
	passed, failed, skipped := 0, 0, 0
	for _, r := range r.results {
		switch r.Status {
		case "passed":
			passed++
		case "failed":
			failed++
		case "skipped":
			skipped++
		}
	}
	total := len(r.results)

	sb.WriteString("<header>")
	sb.WriteString("<h1>E2E Test Report</h1>")
	sb.WriteString(fmt.Sprintf("<div class='subtitle'>Generated: %s | Duration: %s</div>", time.Now().Format("Jan 2, 2006 15:04:05"), time.Since(time.UnixMilli(0)).String()))
	sb.WriteString("</header>")

	// Summary
	sb.WriteString("<div class='summary'>")
	sb.WriteString(fmt.Sprintf(`<div class='stat pass'><div class='stat-value'>%d</div><div class='stat-label'>Passed</div></div>`, passed))
	sb.WriteString(fmt.Sprintf(`<div class='stat fail'><div class='stat-value'>%d</div><div class='stat-label'>Failed</div></div>`, failed))
	sb.WriteString(fmt.Sprintf(`<div class='stat skip'><div class='stat-value'>%d</div><div class='stat-label'>Skipped</div></div>`, skipped))
	sb.WriteString(fmt.Sprintf(`<div class='stat running'><div class='stat-value'>%d</div><div class='stat-label'>Total</div></div>`, total))
	sb.WriteString("</div>")

	// Table
	sb.WriteString("<table><thead><tr>")
	sb.WriteString("<th>Status</th><th>Test</th><th>Method</th><th>Endpoint</th><th>Status</th><th>Duration</th><th>Tags</th></tr></thead><tbody>")

	// Sort: failed first, then by name
	sorted := make([]TestResult, len(r.results))
	copy(sorted, r.results)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].Status != sorted[j].Status {
			// failed > running > skipped > passed
			order := map[string]int{"failed": 0, "running": 1, "skipped": 2, "passed": 3}
			return order[sorted[i].Status] < order[sorted[j].Status]
		}
		return sorted[i].Name < sorted[j].Name
	})

	for _, result := range sorted {
		cls := result.Status
		if cls == "" {
			cls = "unknown"
		}

		tagsHTML := ""
		for _, label := range result.Labels {
			if label.Name == "tag" {
				tagsHTML += fmt.Sprintf("<span class='tag'>%s</span>", label.Value)
			}
		}
		if result.Status == "failed" {
			tagsHTML += "<span class='edge'>EDGE</span>"
		}

		sb.WriteString(fmt.Sprintf(`<tr>
			<td><span class="badge %s">%s</span></td>
			<td>%s</td>
			<td><span class="method %s">%s</span></td>
			<td class="url">%s</td>
			<td>%d</td>
			<td class="duration">%d ms</td>
			<td>%s</td>
		</tr>`,
			cls, strings.ToUpper(result.Status),
			result.Name,
			strings.ToUpper(getMethodFromLabels(result.Labels)), getMethodFromLabels(result.Labels),
			result.FullName,
			result.StatusCode,
			result.Duration,
			tagsHTML,
		))
	}

	sb.WriteString("</tbody></table>")
	sb.WriteString("<footer>Generated by Bhukkad E2E Test Suite</footer>")
	sb.WriteString("</div></body></html>")

	return sb.String()
}

func getMethodFromLabels(labels []Label) string {
	for _, label := range labels {
		if label.Name == "method" {
			return label.Value
		}
	}
	return "UNKNOWN"
}

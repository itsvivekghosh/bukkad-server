package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// TestCase represents a single test case for evaluation
type TestCase struct {
	ID          string                 `json:"id"`
	Input       string                 `json:"input"`
	ExpectedIntent string              `json:"expected_intent"`
	ExpectedEntities map[string]interface{} `json:"expected_entities,omitempty"`
	ExpectedResponseContains []string   `json:"expected_response_contains,omitempty"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

// EvaluationResult represents the result of a single test case
type EvaluationResult struct {
	TestCaseID    string    `json:"test_case_id"`
	Passed        bool      `json:"passed"`
	ActualIntent  string    `json:"actual_intent"`
	ExpectedIntent string   `json:"expected_intent"`
	Confidence    float64   `json:"confidence"`
	Response      string    `json:"response"`
	LatencyMs     int64     `json:"latency_ms"`
	Error         string    `json:"error,omitempty"`
}

// EvaluationSummary represents the overall evaluation results
type EvaluationSummary struct {
	TotalCases     int           `json:"total_cases"`
	PassedCases    int           `json:"passed_cases"`
	FailedCases    int           `json:"failed_cases"`
	Accuracy       float64       `json:"accuracy"`
	AvgLatencyMs   int64         `json:"avg_latency_ms"`
	Results        []EvaluationResult `json:"results"`
	Timestamp      time.Time     `json:"timestamp"`
}

// EvaluationHarness runs evaluation tests against the support bot
type EvaluationHarness struct {
	bot         *SupportBotService
	testCases   []TestCase
	outputDir   string
}

func NewEvaluationHarness(bot *SupportBotService, testCases []TestCase, outputDir string) *EvaluationHarness {
	return &EvaluationHarness{
		bot:       bot,
		testCases: testCases,
		outputDir: outputDir,
	}
}

func (h *EvaluationHarness) Run(ctx context.Context) (*EvaluationSummary, error) {
	results := make([]EvaluationResult, 0, len(h.testCases))
	var totalLatency int64
	
	for _, tc := range h.testCases {
		start := time.Now()
		
		// Classify intent
		intent, err := h.bot.classifier.Classify(ctx, tc.Input)
		classifyLatency := time.Since(start).Milliseconds()
		
		result := EvaluationResult{
			TestCaseID:     tc.ID,
			ExpectedIntent: tc.ExpectedIntent,
			ActualIntent:   intent.Name,
			Confidence:     intent.Confidence,
			LatencyMs:      classifyLatency,
		}
		
		if err != nil {
			result.Error = err.Error()
			result.Passed = false
		} else {
			// Check intent match
			intentMatch := intent.Name == tc.ExpectedIntent
			
			// Get bot response
			responseStart := time.Now()
			response, err := h.bot.ProcessMessage(ctx, "eval-session", "eval-user", tc.Input)
			responseLatency := time.Since(responseStart).Milliseconds()
			result.LatencyMs += responseLatency
			result.Response = response
			
			if err != nil {
				result.Error = err.Error()
				result.Passed = false
			} else {
				// Check response contains expected strings
				responseMatch := true
				for _, expected := range tc.ExpectedResponseContains {
					if !containsIgnoreCase(response, expected) {
						responseMatch = false
						break
					}
				}
				
				result.Passed = intentMatch && responseMatch
			}
		}
		
		totalLatency += result.LatencyMs
		results = append(results, result)
	}
	
	passed := 0
	for _, r := range results {
		if r.Passed {
			passed++
		}
	}
	
	summary := &EvaluationSummary{
		TotalCases:   len(h.testCases),
		PassedCases:  passed,
		FailedCases:  len(h.testCases) - passed,
		Accuracy:     float64(passed) / float64(len(h.testCases)),
		AvgLatencyMs: totalLatency / int64(len(h.testCases)),
		Results:      results,
		Timestamp:    time.Now(),
	}
	
	// Save results
	if h.outputDir != "" {
		if err := h.saveResults(summary); err != nil {
			return summary, err
		}
	}
	
	return summary, nil
}

func (h *EvaluationHarness) saveResults(summary *EvaluationSummary) error {
	if err := os.MkdirAll(h.outputDir, 0755); err != nil {
		return err
	}
	
	filename := filepath.Join(h.outputDir, fmt.Sprintf("evaluation_%s.json", time.Now().Format("20060102_150405")))
	data, err := json.MarshalIndent(summary, "", "  ")
	if err != nil {
		return err
	}
	
	return os.WriteFile(filename, data, 0644)
}

func containsIgnoreCase(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || 
		(len(s) > len(substr) && containsIgnoreCaseHelper(s, substr)))
}

func containsIgnoreCaseHelper(s, substr string) bool {
	slower := lowercase(s)
	substrlower := lowercase(substr)
	for i := 0; i <= len(slower)-len(substrlower); i++ {
		if slower[i:i+len(substrlower)] == substrlower {
			return true
		}
	}
	return false
}

func lowercase(s string) string {
	result := make([]byte, len(s))
	for i := range s {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			result[i] = c + 32
		} else {
			result[i] = c
		}
	}
	return string(result)
}

// LoadTestCasesFromFile loads test cases from a JSON file
func LoadTestCasesFromFile(path string) ([]TestCase, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	
	var cases []TestCase
	err = json.Unmarshal(data, &cases)
	return cases, err
}

// DefaultTestCases returns a set of default test cases for evaluation
func DefaultTestCases() []TestCase {
	return []TestCase{
		{
			ID:                "tc-001",
			Input:             "Where is my order ORD123456?",
			ExpectedIntent:    "order_status",
			ExpectedResponseContains: []string{"order", "status"},
		},
		{
			ID:                "tc-002",
			Input:             "I want to cancel my order ORD789012",
			ExpectedIntent:    "order_cancel",
			ExpectedResponseContains: []string{"cancel"},
		},
		{
			ID:                "tc-003",
			Input:             "I need a refund for order ORD345678",
			ExpectedIntent:    "refund_request",
			ExpectedResponseContains: []string{"refund"},
		},
		{
			ID:                "tc-004",
			Input:             "The food was cold and missing items",
			ExpectedIntent:    "complaint",
			ExpectedResponseContains: []string{"ticket", "support"},
		},
		{
			ID:                "tc-005",
			Input:             "What vegetarian options do you have?",
			ExpectedIntent:    "menu_inquiry",
			ExpectedResponseContains: []string{"menu", "vegetarian"},
		},
		{
			ID:                "tc-006",
			Input:             "What are the hours for Pizza Palace?",
			ExpectedIntent:    "restaurant_info",
			ExpectedResponseContains: []string{"restaurant", "hours"},
		},
		{
			ID:                "tc-007",
			Input:             "How many loyalty points do I have?",
			ExpectedIntent:    "loyalty_points",
			ExpectedResponseContains: []string{"loyalty", "points"},
		},
		{
			ID:                "tc-008",
			Input:             "How does the referral program work?",
			ExpectedIntent:    "referral",
			ExpectedResponseContains: []string{"referral", "code"},
		},
		{
			ID:                "tc-009",
			Input:             "I was charged twice for my order",
			ExpectedIntent:    "payment_issue",
			ExpectedResponseContains: []string{"payment", "support"},
		},
		{
			ID:                "tc-010",
			Input:             "My delivery is late and the driver is not responding",
			ExpectedIntent:    "delivery_issue",
			ExpectedResponseContains: []string{"delivery", "ticket"},
		},
		{
			ID:                "tc-011",
			Input:             "Hello, how are you?",
			ExpectedIntent:    "greeting",
			ExpectedResponseContains: []string{"hello", "help"},
		},
		{
			ID:                "tc-012",
			Input:             "I want to talk to a human agent",
			ExpectedIntent:    "escalate_to_human",
			ExpectedResponseContains: []string{"human", "agent", "ticket"},
		},
	}
}
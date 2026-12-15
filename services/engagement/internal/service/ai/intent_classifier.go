package ai

import (
	"bytes"
	"context"
	"encoding/json"
	platformhttp "github.com/bhukkad/platform/http"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

// RuleBasedIntentClassifier is a simple rule-based intent classifier.
type RuleBasedIntentClassifier struct {
	rules map[string]*IntentRule
}

type IntentRule struct {
	Intent   string
	Patterns []*regexp.Regexp
	Keywords []string
	Priority int
}

func NewRuleBasedIntentClassifier() *RuleBasedIntentClassifier {
	c := &RuleBasedIntentClassifier{
		rules: make(map[string]*IntentRule),
	}
	c.initDefaultRules()
	return c
}

func (c *RuleBasedIntentClassifier) initDefaultRules() {
	rules := []*IntentRule{
		{
			Intent: "order_food",
			Patterns: []*regexp.Regexp{
				regexp.MustCompile(`(?i)(order|want|get|buy)\s+(food|meal|delivery)`),
				regexp.MustCompile(`(?i)I\s+(want|would like|need)\s+to\s+(order|get)`),
			},
			Keywords: []string{"order", "food", "hungry", "delivery", "eat"},
			Priority: 10,
		},
		{
			Intent: "track_order",
			Patterns: []*regexp.Regexp{
				regexp.MustCompile(`(?i)(track|where|status)\s+(my|the)\s+order`),
				regexp.MustCompile(`(?i)where\s+is\s+(my|the)\s+(order|food)`),
			},
			Keywords: []string{"track", "where", "status", "order"},
			Priority: 9,
		},
		{
			Intent: "cancel_order",
			Patterns: []*regexp.Regexp{
				regexp.MustCompile(`(?i)(cancel|stop)\s+(my|the)\s+order`),
			},
			Keywords: []string{"cancel", "stop", "order"},
			Priority: 8,
		},
		{
			Intent: "refund",
			Patterns: []*regexp.Regexp{
				regexp.MustCompile(`(?i)(refund|money\s+back)`),
			},
			Keywords: []string{"refund", "money back", "return"},
			Priority: 7,
		},
		{
			Intent: "complaint",
			Patterns: []*regexp.Regexp{
				regexp.MustCompile(`(?i)(complaint|problem|issue|wrong)`),
			},
			Keywords: []string{"complaint", "problem", "issue", "wrong", "bad"},
			Priority: 6,
		},
		{
			Intent: "menu_info",
			Patterns: []*regexp.Regexp{
				regexp.MustCompile(`(?i)(menu|what\s+(do|can)\s+you\s+have|options)`),
			},
			Keywords: []string{"menu", "options", "items", "food"},
			Priority: 5,
		},
		{
			Intent: "restaurant_info",
			Patterns: []*regexp.Regexp{
				regexp.MustCompile(`(?i)(hours|open|close|location|address)`),
			},
			Keywords: []string{"hours", "open", "close", "location", "address"},
			Priority: 4,
		},
		{
			Intent: "payment",
			Patterns: []*regexp.Regexp{
				regexp.MustCompile(`(?i)(pay|payment|card|cash)`),
			},
			Keywords: []string{"pay", "payment", "card", "cash"},
			Priority: 3,
		},
		{
			Intent: "greeting",
			Patterns: []*regexp.Regexp{
				regexp.MustCompile(`(?i)^(hi|hello|hey|good\s+(morning|afternoon|evening))`),
			},
			Keywords: []string{"hi", "hello", "hey", "good morning", "good afternoon", "good evening"},
			Priority: 2,
		},
		{
			Intent: "goodbye",
			Patterns: []*regexp.Regexp{
				regexp.MustCompile(`(?i)(bye|goodbye|see\s+you|farewell)`),
			},
			Keywords: []string{"bye", "goodbye", "see you", "farewell"},
			Priority: 1,
		},
	}

	for _, rule := range rules {
		c.rules[rule.Intent] = rule
	}
}

func (c *RuleBasedIntentClassifier) Classify(ctx context.Context, text string) (IntentResult, error) {
	if text == "" {
		return IntentResult{Intent: "unknown", Confidence: 0}, nil
	}

	_ = strings.ToLower(text)
	bestIntent := "unknown"
	bestScore := 0.0

	for intent, rule := range c.rules {
		score := 0.0

		// Check patterns
		for _, pattern := range rule.Patterns {
			if pattern.MatchString(text) {
				score += 0.5
			}
		}

		// Check keywords
		keywordMatches := 0
		for _, keyword := range rule.Keywords {
			if strings.Contains(strings.ToLower(text), strings.ToLower(keyword)) {
				keywordMatches++
			}
		}
		score += float64(keywordMatches) * 0.1

		// Apply priority
		score += float64(rule.Priority) * 0.01

		if score > bestScore {
			bestScore = score
			bestIntent = intent
		}
	}

	confidence := bestScore
	if confidence > 1.0 {
		confidence = 1.0
	}

	return IntentResult{
		Intent:     bestIntent,
		Confidence: confidence,
		Entities:   map[string]interface{}{},
	}, nil
}

func (c *RuleBasedIntentClassifier) GetSupportedIntents() []string {
	intents := make([]string, 0, len(c.rules))
	for intent := range c.rules {
		intents = append(intents, intent)
	}
	return intents
}

// MLIntentClassifier calls an optional HTTP intent-model service and falls
// back to the rule-based classifier when no endpoint is configured or the
// model service errors.
type MLIntentClassifier struct {
	modelPath string
	endpoint  string
	client    *http.Client
	fallback  *RuleBasedIntentClassifier
}

func NewMLIntentClassifier(modelPath string) *MLIntentClassifier {
	return &MLIntentClassifier{modelPath: modelPath, fallback: NewRuleBasedIntentClassifier(), client: &http.Client{Timeout: 5 * time.Second, Transport: platformhttp.GetSharedTransport()}}
}

func NewMLIntentClassifierWithEndpoint(endpoint string) *MLIntentClassifier {
	return &MLIntentClassifier{endpoint: endpoint, fallback: NewRuleBasedIntentClassifier(), client: &http.Client{Timeout: 5 * time.Second, Transport: platformhttp.GetSharedTransport()}}
}

func (m *MLIntentClassifier) Classify(ctx context.Context, text string) (IntentResult, error) {
	if m.fallback == nil {
		m.fallback = NewRuleBasedIntentClassifier()
	}
	if m.endpoint != "" {
		payload, err := json.Marshal(map[string]string{"text": text})
		if err == nil {
			req, err := http.NewRequestWithContext(ctx, http.MethodPost, m.endpoint, bytes.NewReader(payload))
			if err == nil {
				req.Header.Set("Content-Type", "application/json")
				client := m.client
				if client == nil {
					client = &http.Client{Timeout: 5 * time.Second, Transport: platformhttp.GetSharedTransport()}
				}
				resp, err := client.Do(req)
				if err == nil {
					defer resp.Body.Close()
					body, readErr := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
					if readErr == nil && resp.StatusCode >= 200 && resp.StatusCode < 300 {
						var result IntentResult
						if json.Unmarshal(body, &result) == nil && result.Intent != "" {
							if result.Entities == nil {
								result.Entities = map[string]interface{}{}
							}
							return result, nil
						}
					}
				}
			}
		}
	}
	return m.fallback.Classify(ctx, text)
}

func (m *MLIntentClassifier) GetSupportedIntents() []string {
	if m.fallback == nil {
		m.fallback = NewRuleBasedIntentClassifier()
	}
	return m.fallback.GetSupportedIntents()
}

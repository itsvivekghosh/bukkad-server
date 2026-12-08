package ai

import (
	"context"
	"strings"
)

// Intent represents a classified user intent
type Intent struct {
	Name       string                 `json:"name"`
	Confidence float64                `json:"confidence"`
	Entities   map[string]interface{} `json:"entities"`
}

// IntentClassifier defines the interface for intent classification
type IntentClassifier interface {
	Classify(ctx context.Context, text string) (*Intent, error)
	GetSupportedIntents() []string
}

// KeywordIntentClassifier implements intent classification using keyword matching
type KeywordIntentClassifier struct {
	patterns map[string][]string // intent -> keywords
}

func NewKeywordIntentClassifier() *KeywordIntentClassifier {
	return &KeywordIntentClassifier{
		patterns: map[string][]string{
			"order_status":        {"order", "status", "where", "track", "delivery", "arrive"},
			"order_cancel":        {"cancel", "stop", "remove order"},
			"refund_request":      {"refund", "money back", "return", "reimburse"},
			"complaint":           {"complaint", "problem", "issue", "wrong", "bad", "terrible", "disappointed"},
			"menu_inquiry":        {"menu", "food", "dish", "item", "vegetarian", "vegan", "allergy", "ingredient"},
			"restaurant_info":     {"restaurant", "location", "address", "hours", "open", "close", "phone"},
			"loyalty_points":      {"points", "loyalty", "rewards", "credit", "redeem", "balance"},
			"referral":            {"referral", "refer", "friend", "code", "invite", "bonus"},
			"payment_issue":       {"payment", "charge", "billing", "card", "wallet", "transaction"},
			"delivery_issue":      {"late", "cold", "missing", "wrong order", "driver", "rider"},
			"general_inquiry":     {"help", "question", "how", "what", "when", "where", "why"},
			"greeting":            {"hello", "hi", "hey", "good morning", "good evening", "greetings"},
			"goodbye":             {"bye", "goodbye", "see you", "farewell", "thanks", "thank you"},
			"escalate_to_human":   {"agent", "human", "representative", "person", "talk to someone", "operator"},
		},
	}
}

func (k *KeywordIntentClassifier) Classify(ctx context.Context, text string) (*Intent, error) {
	lowerText := strings.ToLower(text)
	bestIntent := "general_inquiry"
	bestScore := 0.0

	for intent, keywords := range k.patterns {
		score := 0.0
		for _, kw := range keywords {
			if strings.Contains(lowerText, kw) {
				score += 1.0
			}
		}
		if score > bestScore {
			bestScore = score
			bestIntent = intent
		}
	}

	confidence := bestScore / 3.0 // Normalize
	if confidence > 1.0 {
		confidence = 1.0
	}

	// Extract simple entities
	entities := make(map[string]interface{})
	// Order ID pattern (simplified)
	if strings.Contains(lowerText, "order") {
		// Could extract order ID with regex
	}

	return &Intent{
		Name:       bestIntent,
		Confidence: confidence,
		Entities:   entities,
	}, nil
}

func (k *KeywordIntentClassifier) GetSupportedIntents() []string {
	intents := make([]string, 0, len(k.patterns))
	for intent := range k.patterns {
		intents = append(intents, intent)
	}
	return intents
}
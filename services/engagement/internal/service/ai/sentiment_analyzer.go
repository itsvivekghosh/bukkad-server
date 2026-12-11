package ai

import (
	"context"
	"math"
	"strings"
)

// SentimentAnalyzer analyzes sentiment of text
type SentimentAnalyzer struct{}

// NewSentimentAnalyzer creates a new sentiment analyzer
func NewSentimentAnalyzer() *SentimentAnalyzer {
	return &SentimentAnalyzer{}
}

// AnalyzeSentiment analyzes the sentiment of a text
func (a *SentimentAnalyzer) AnalyzeSentiment(ctx context.Context, text string) (*SentimentResult, error) {
	// Normalize text
	text = strings.TrimSpace(text)
	if text == "" {
		return &SentimentResult{
			Label:       "neutral",
			Score:       0.5,
			Confidence:  0.0,
			Emotions:    map[string]float64{},
			Keywords:    []string{},
		}, nil
	}

	result := a.analyzeWithRules(text)
	return result, nil
}

// AnalyzeBatchSentiment analyzes sentiment for multiple texts
func (a *SentimentAnalyzer) AnalyzeBatchSentiment(ctx context.Context, texts []string) ([]*SentimentResult, error) {
	results := make([]*SentimentResult, len(texts))
	for i, text := range texts {
		result, err := a.AnalyzeSentiment(ctx, text)
		if err != nil {
			return nil, err
		}
		results[i] = result
	}
	return results, nil
}

// SentimentResult represents the result of sentiment analysis
type SentimentResult struct {
	Label       string             `json:"label"`
	Score       float64            `json:"score"`
	Confidence  float64            `json:"confidence"`
	Emotions    map[string]float64 `json:"emotions,omitempty"`
	Keywords    []string           `json:"keywords,omitempty"`
}

// analyzeWithRules performs rule-based sentiment analysis
func (a *SentimentAnalyzer) analyzeWithRules(text string) *SentimentResult {
	text = strings.ToLower(text)

	positiveWords := map[string]float64{
		"excellent":   1.0,
		"amazing":     1.0,
		"fantastic":   1.0,
		"wonderful":   1.0,
		"great":       0.8,
		"good":        0.7,
		"nice":        0.6,
		"love":        1.0,
		"perfect":     1.0,
		"delicious":   0.9,
		"tasty":       0.8,
		"fresh":       0.7,
		"fast":        0.6,
		"friendly":    0.7,
		"helpful":     0.7,
		"recommend":   0.8,
		"best":        0.9,
	}

	negativeWords := map[string]float64{
		"terrible":   -1.0,
		"awful":      -1.0,
		"horrible":   -1.0,
		"worst":      -1.0,
		"bad":        -0.8,
		"poor":       -0.7,
		"slow":       -0.6,
		"cold":       -0.5,
		"wrong":      -0.7,
		"disappointed": -0.8,
		"angry":      -0.9,
		"frustrated": -0.8,
		"waste":      -0.7,
		"overpriced": -0.6,
		"rude":       -0.8,
		"dirty":      -0.7,
		"stale":      -0.7,
	}

	words := strings.Fields(text)
	var positiveScore, negativeScore float64
	var foundKeywords []string

	for _, word := range words {
		word = strings.Trim(word, ".,!?;:")
		if score, ok := positiveWords[word]; ok {
			positiveScore += score
			foundKeywords = append(foundKeywords, word)
		}
		if score, ok := negativeWords[word]; ok {
			negativeScore += score
			foundKeywords = append(foundKeywords, word)
		}
	}

	// Calculate final score
	totalWords := len(words)
	if totalWords == 0 {
		totalWords = 1
	}

	normalizedScore := (positiveScore + negativeScore) / float64(totalWords)
	if normalizedScore > 1.0 {
		normalizedScore = 1.0
	}
	if normalizedScore < -1.0 {
		normalizedScore = -1.0
	}

	// Determine label
	var label string
	if normalizedScore > 0.2 {
		label = "positive"
	} else if normalizedScore < -0.2 {
		label = "negative"
	} else {
		label = "neutral"
	}

	// Calculate confidence
	confidence := (positiveScore - negativeScore) / float64(totalWords)
	if confidence < 0 {
		confidence = -confidence
	}
	if confidence > 1.0 {
		confidence = 1.0
	}

	// Extract emotions
	emotions := map[string]float64{
		"joy":       math.Max(0, positiveScore/10),
		"anger":     math.Max(0, -negativeScore/10),
		"sadness":   math.Max(0, -negativeScore/15),
		"surprise":  0.1,
	}

	return &SentimentResult{
		Label:       label,
		Score:       normalizedScore,
		Confidence:  math.Min(confidence, 1.0),
		Emotions:    emotions,
		Keywords:    foundKeywords,
	}
}

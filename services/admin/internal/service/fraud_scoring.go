package service

import "strings"

// FraudRiskScoringService computes rule-based fraud risk scores.
type FraudRiskScoringService struct{}

// NewFraudRiskScoringService creates the scoring service.
func NewFraudRiskScoringService() *FraudRiskScoringService { return &FraudRiskScoringService{} }

// FraudAssessment holds a risk assessment.
type FraudAssessment struct {
	Score    int      `json:"score"`
	Level    string   `json:"level"`
	Flags    []string `json:"flags"`
	Approved bool     `json:"approved"`
}

// Evaluate scores an event based on boolean rule flags.
func (s *FraudRiskScoringService) Evaluate(flags map[string]bool) FraudAssessment {
	var score int
	var triggered []string
	rules := map[string]int{
		"high_value":       30,
		"new_customer":     15,
		"velocity":         25,
		"geo_mismatch":     20,
		"repeated_coupon":  15,
		"blocked_ip":       40,
	}
	for name, weight := range rules {
		if flags[strings.ToLower(name)] {
			score += weight
			triggered = append(triggered, name)
		}
	}
	if score > 100 {
		score = 100
	}
	level := "LOW"
	switch {
	case score >= 70:
		level = "CRITICAL"
	case score >= 40:
		level = "HIGH"
	case score >= 20:
		level = "MEDIUM"
	}
	return FraudAssessment{Score: score, Level: level, Flags: triggered, Approved: score < 40}
}
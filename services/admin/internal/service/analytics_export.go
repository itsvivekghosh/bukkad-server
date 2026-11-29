package service

import (
	"encoding/csv"
	"fmt"
	"strings"
)

// AnalyticsExportService generates CSV exports with formula-injection protection.
type AnalyticsExportService struct{}

// NewAnalyticsExportService creates the export service.
func NewAnalyticsExportService() *AnalyticsExportService { return &AnalyticsExportService{} }

// sanitizeCell guards against CSV formula injection (=, +, -, @, tab, CR).
func sanitizeCell(v string) string {
	if v == "" {
		return v
	}
	switch v[0] {
	case '=', '+', '-', '@', '\t', '\r':
		return "'" + v
	}
	return v
}

// ExportCSV writes headers + rows to CSV, sanitizing each cell.
func (s *AnalyticsExportService) ExportCSV(headers []string, rows [][]string) (string, error) {
	var sb strings.Builder
	w := csv.NewWriter(&sb)
	if err := w.Write(headers); err != nil {
		return "", err
	}
	for _, row := range rows {
		out := make([]string, len(row))
		for i, c := range row {
			out[i] = sanitizeCell(c)
		}
		if err := w.Write(out); err != nil {
			return "", err
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return "", err
	}
	return sb.String(), nil
}

// ChurnService computes churn risk scores.
type ChurnService struct{}

// NewChurnService creates a churn service.
func NewChurnService() *ChurnService { return &ChurnService{} }

// ChurnRisk holds a churn assessment.
type ChurnRisk struct {
	CustomerID int64   `json:"customer_id"`
	Score      float64 `json:"score"` // 0-1
	Level      string  `json:"level"`
}

// Score computes a churn score from days since last order and order frequency.
// Higher days + lower frequency => higher risk.
func (c *ChurnService) Score(daysSinceLastOrder int, orderCount int) ChurnRisk {
	if daysSinceLastOrder < 0 {
		daysSinceLastOrder = 0
	}
	if orderCount < 0 {
		orderCount = 0
	}
	// recency component (0..1): 0 days -> 0, 60+ days -> 1
	recency := float64(daysSinceLastOrder) / 60.0
	if recency > 1 {
		recency = 1
	}
	// frequency component (0..1): fewer orders -> higher
	freq := 1.0
	if orderCount >= 10 {
		freq = 0
	} else {
		freq = 1.0 - float64(orderCount)/10.0
	}
	score := 0.6*recency + 0.4*freq
	if score > 1 {
		score = 1
	}
	level := "LOW"
	switch {
	case score >= 0.7:
		level = "HIGH"
	case score >= 0.4:
		level = "MEDIUM"
	}
	return ChurnRisk{Score: score, Level: level}
}

var _ = fmt.Sprintf
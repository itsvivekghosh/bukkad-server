package service

import (
	"strings"
	"testing"
)

func TestAnalyticsExportCSV(t *testing.T) {
	s := NewAnalyticsExportService()
	csv, err := s.ExportCSV([]string{"id", "name"}, [][]string{{"1", "Alice"}, {"2", "=cmd"}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(csv, "'=cmd") {
		t.Fatalf("formula injection not sanitized: %s", csv)
	}
	if !strings.Contains(csv, "Alice") {
		t.Fatalf("missing data: %s", csv)
	}
}

func TestChurnScore(t *testing.T) {
	c := NewChurnService()
	low := c.Score(5, 20)
	if low.Level != "LOW" {
		t.Fatalf("expected LOW, got %s (score %.2f)", low.Level, low.Score)
	}
	high := c.Score(90, 1)
	if high.Level != "HIGH" {
		t.Fatalf("expected HIGH, got %s (score %.2f)", high.Level, high.Score)
	}
	if high.Score < low.Score {
		t.Fatalf("high churn should exceed low: %.2f vs %.2f", high.Score, low.Score)
	}
}
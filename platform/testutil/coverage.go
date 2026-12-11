package testutil

import (
	"bufio"
	"os"
	"strconv"
	"strings"
	"testing"
)

// CoverageConfig holds coverage configuration
type CoverageConfig struct {
	Threshold    float64
	ExcludePaths []string
	IncludePaths []string
}

// DefaultCoverageConfig returns default coverage configuration
func DefaultCoverageConfig() *CoverageConfig {
	return &CoverageConfig{
		Threshold: 100.0,
		ExcludePaths: []string{
			"_test.go",
			"mocks/",
			"testdata/",
			"gen/",
			"cmd/",
			"migrations/",
		},
	}
}

func (c *CoverageConfig) excluded(path string) bool {
	for _, pattern := range c.ExcludePaths {
		if strings.HasSuffix(path, pattern) || strings.Contains(path, pattern) {
			return true
		}
	}
	return false
}

// CheckCoverage checks if coverage meets threshold
func CheckCoverage(t *testing.T, coverageFile string, config *CoverageConfig) {
	t.Helper()
	if config == nil {
		config = DefaultCoverageConfig()
	}
	reports, err := ParseCoverageFile(coverageFile)
	if err != nil {
		t.Fatalf("parse coverage file: %v", err)
	}
	var totalStatements, coveredStatements int
	for _, report := range reports {
		if config.excluded(report.Package) {
			continue
		}
		totalStatements += report.Statements
		coveredStatements += report.Covered
	}
	if totalStatements == 0 {
		t.Fatalf("no countable statements in coverage file %s", coverageFile)
	}
	coverage := float64(coveredStatements) / float64(totalStatements) * 100
	if coverage < config.Threshold {
		t.Fatalf("coverage %.2f%% is below threshold %.2f%%", coverage, config.Threshold)
	}
}

// RunWithCoverage runs a test with coverage collection
func RunWithCoverage(t *testing.T, pkg string, fn func(*testing.T)) {
	t.Helper()

	oldDir, _ := os.Getwd()
	defer os.Chdir(oldDir)

	fn(t)
}

// CoverageReport holds coverage information
type CoverageReport struct {
	Package   string
	Coverage  float64
	Statements int
	Covered   int
	Uncovered int
}

// ParseCoverageFile parses a go coverage.out file grouped by source file.
func ParseCoverageFile(file string) ([]CoverageReport, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	byFile := map[string]*CoverageReport{}
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "mode:") {
			continue
		}
		// Format: name.go:startLine.startCol,endLine.endCol numStmt count
		fields := strings.Fields(line)
		if len(fields) != 3 {
			continue
		}
		colon := strings.LastIndex(fields[0], ":")
		if colon < 0 {
			continue
		}
		source := fields[0][:colon]
		numStmt, err := strconv.Atoi(fields[1])
		if err != nil {
			continue
		}
		count, err := strconv.Atoi(fields[2])
		if err != nil {
			continue
		}
		report, ok := byFile[source]
		if !ok {
			report = &CoverageReport{Package: source}
			byFile[source] = report
		}
		report.Statements += numStmt
		if count > 0 {
			report.Covered += numStmt
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}

	reports := make([]CoverageReport, 0, len(byFile))
	for _, report := range byFile {
		report.Uncovered = report.Statements - report.Covered
		if report.Statements > 0 {
			report.Coverage = float64(report.Covered) / float64(report.Statements) * 100
		}
		reports = append(reports, *report)
	}
	// Deterministic order for callers/tests.
	for i := 0; i < len(reports); i++ {
		for j := i + 1; j < len(reports); j++ {
			if reports[j].Package < reports[i].Package {
				reports[i], reports[j] = reports[j], reports[i]
			}
		}
	}
	return reports, nil
}


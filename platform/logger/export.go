package logger

import (
	"archive/tar"
	"bufio"
	"compress/gzip"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// =============================================================================
// Export configuration and results
// =============================================================================

// ExportConfig holds configuration for log export.
type ExportConfig struct {
	Format        string `json:"format"`           // json, jsonl, csv, tar, tar.gz
	OutputPath    string `json:"output_path"`      // Output directory
	Compress      bool   `json:"compress"`         // Compress output
	IncludeMeta   bool   `json:"include_meta"`     // Include metadata
	BatchSize     int    `json:"batch_size"`       // Records per batch
	MaxFileSizeMB int    `json:"max_file_size_mb"` // Max file size in MB
}

// DefaultExportConfig returns default export configuration.
func DefaultExportConfig() ExportConfig {
	return ExportConfig{
		Format:        "jsonl",
		OutputPath:    "/var/log/exports",
		Compress:      true,
		IncludeMeta:   true,
		BatchSize:     10000,
		MaxFileSizeMB: 100,
	}
}

// ExportResult represents the result of an export operation.
type ExportResult struct {
	SessionID   string                 `json:"session_id"`
	StartTime   time.Time              `json:"start_time"`
	EndTime     time.Time              `json:"end_time"`
	RecordCount int64                  `json:"record_count"`
	ByteCount   int64                  `json:"byte_count"`
	Files       []string               `json:"files"`
	Format      string                 `json:"format"`
	Query       map[string]interface{} `json:"query"`
	Duration    time.Duration          `json:"duration"`
	Errors      []string               `json:"errors,omitempty"`
}

// ComplianceReport aggregates a compliance assessment over a time range.
type ComplianceReport struct {
	Standard    string                `json:"standard"`
	PeriodStart time.Time             `json:"period_start"`
	PeriodEnd   time.Time             `json:"period_end"`
	GeneratedAt time.Time             `json:"generated_at"`
	TotalEvents int64                 `json:"total_events"`
	Violations  []ComplianceViolation `json:"violations"`
	Summary     map[string]int64      `json:"summary"`
}

// ComplianceViolation represents a single compliance violation.
type ComplianceViolation struct {
	Timestamp   time.Time              `json:"timestamp"`
	Rule        string                 `json:"rule"`
	Severity    string                 `json:"severity"`
	Description string                 `json:"description"`
	Context     map[string]interface{} `json:"context"`
}

// =============================================================================
// Exporter
// =============================================================================

// LogExporter exports logs for compliance and archival.
type LogExporter struct {
	logger  *Logger
	config  ExportConfig
	mu      sync.Mutex
	running bool
	current *exportSession
}

// exportSession tracks an ongoing export.
type exportSession struct {
	id            string
	startTime     time.Time
	query         *LogQueryBuilder
	format        string
	outputPath    string
	maxFileSizeMB int
	compress      bool
	file          *os.File
	composer      io.Writer
	tarWriter     *tar.Writer
	encoder       *json.Encoder
	csvWriter     *csv.Writer
	gzWriter      *gzip.Writer
	recordCount   int64
	byteCount     int64
	fileSize      int64
	currentFile   string
	files         []string
	mu            sync.Mutex
}

const maxComplianceViolations = 1000

var csvColumns = []string{
	"timestamp", "severity", "msg", "service_name", "namespace", "trace_id", "request_id",
	"user_id", "tenant_id", "client_ip", "http_method", "http_status_code", "http_latency_ms",
	"db_table", "db_query_type", "db_sql_hash", "biz_event_type", "audit_action",
	"file_name", "line_number", "function_name",
}

// NewLogExporter creates a new log exporter.
func NewLogExporter(logger *Logger, config ExportConfig) *LogExporter {
	if config.BatchSize <= 0 {
		config.BatchSize = 10000
	}
	if config.MaxFileSizeMB <= 0 {
		config.MaxFileSizeMB = 100
	}
	if config.OutputPath == "" {
		config.OutputPath = "/var/log/exports"
	}
	if config.Format == "" {
		config.Format = "jsonl"
	}
	return &LogExporter{logger: logger, config: config}
}

// ExportLogs exports logs matching the query.
func (e *LogExporter) ExportLogs(ctx context.Context, query *LogQueryBuilder) (*ExportResult, error) {
	e.mu.Lock()
	if e.running {
		e.mu.Unlock()
		return nil, fmt.Errorf("export already in progress")
	}
	e.running = true
	e.mu.Unlock()
	defer func() {
		e.mu.Lock()
		e.running = false
		e.mu.Unlock()
	}()

	if query == nil {
		query = NewLogQueryBuilder()
	}
	if err := os.MkdirAll(e.config.OutputPath, 0o755); err != nil {
		return nil, fmt.Errorf("failed to create output directory: %w", err)
	}

	paths, err := e.resolveSourcePaths()
	if err != nil {
		return nil, err
	}

	session := &exportSession{
		id:            fmt.Sprintf("export-%s", time.Now().UTC().Format("20060102-150405-000000000")),
		startTime:     time.Now(),
		query:         query,
		format:        e.config.Format,
		outputPath:    e.config.OutputPath,
		maxFileSizeMB: e.config.MaxFileSizeMB,
		compress:      e.config.Compress,
	}
	if err := session.openWriter(); err != nil {
		return nil, fmt.Errorf("failed to create export file: %w", err)
	}

	recordCount, scanErr := e.forEachRecord(ctx, paths, query, session.WriteRecord)
	endTime := time.Now()
	result := &ExportResult{
		SessionID:   session.id,
		StartTime:   session.startTime,
		EndTime:     endTime,
		RecordCount: recordCount,
		ByteCount:   session.byteCount,
		Files:       append([]string(nil), session.files...),
		Format:      session.format,
		Query:       query.Build(),
		Duration:    endTime.Sub(session.startTime),
	}

	if closeErr := session.closeChain(); closeErr != nil && scanErr == nil {
		scanErr = closeErr
	}
	if scanErr != nil {
		result.Errors = append(result.Errors, scanErr.Error())
		return result, scanErr
	}
	return result, nil
}

// ExportAuditLogs exports audit logs for a time range.
func (e *LogExporter) ExportAuditLogs(ctx context.Context, start, end time.Time, filters ...string) (*ExportResult, error) {
	builder := NewLogQueryBuilder().
		FilterTimeRange(start, end).
		Filter("component", "=", "audit")

	for _, f := range filters {
		builder.Filter(f, "=", true)
	}

	return e.ExportLogs(ctx, builder)
}

// ExportComplianceLogs exports logs matching a compliance standard.
func (e *LogExporter) ExportComplianceLogs(ctx context.Context, standard string, start, end time.Time) (*ExportResult, error) {
	if _, ok := complianceRules[standard]; !ok {
		return nil, fmt.Errorf("unsupported compliance standard %q", standard)
	}

	builder := NewLogQueryBuilder().FilterTimeRange(start, end)
	switch standard {
	case "gdpr":
		builder.Filter("data_class", "in", []string{"restricted", "confidential"})
	case "pci":
		builder.Filter("data_class", "in", []string{"restricted", "pci"})
	case "hipaa":
		builder.Filter("data_class", "in", []string{"restricted", "phi"})
	case "sox":
		builder.Filter("data_class", "in", []string{"restricted", "financial"})
	}

	return e.ExportLogs(ctx, builder)
}

// GenerateComplianceReport scans the log source over a time range and applies
// the rules for the given compliance standard.
func (e *LogExporter) GenerateComplianceReport(ctx context.Context, standard string, start, end time.Time) (*ComplianceReport, error) {
	rules, ok := complianceRules[standard]
	if !ok {
		return nil, fmt.Errorf("unsupported compliance standard %q", standard)
	}

	paths, err := e.resolveSourcePaths()
	if err != nil {
		return nil, err
	}

	report := &ComplianceReport{
		Standard:    standard,
		PeriodStart: start,
		PeriodEnd:   end,
		GeneratedAt: time.Now().UTC(),
		Summary:     map[string]int64{},
	}

	var (
		violationCount int64
		violations     []ComplianceViolation
	)

	_, scanErr := e.forEachRecord(ctx, paths, NewLogQueryBuilder().FilterTimeRange(start, end), func(record map[string]interface{}) error {
		report.TotalEvents++
		severity := strings.ToLower(stringField(record, "severity"))
		if severity != "" {
			report.Summary["records_"+severity]++
		}

		for _, rule := range rules {
			if !rule.check(record) {
				continue
			}
			violationCount++
			report.Summary["violations_"+rule.name]++
			if len(violations) < maxComplianceViolations {
				violations = append(violations, ComplianceViolation{
					Timestamp:   recordTime(record),
					Rule:        rule.name,
					Severity:    rule.severity,
					Description: rule.message(record),
					Context: map[string]interface{}{
						"service_name": firstString(record, "service_name", "namespace"),
						"trace_id":     stringField(record, "trace_id"),
						"request_id":   stringField(record, "request_id"),
					},
				})
			}
		}
		return nil
	})
	if scanErr != nil {
		return nil, scanErr
	}

	report.Violations = violations
	report.Summary["total_events"] = report.TotalEvents
	report.Summary["total_violations"] = violationCount
	if violationCount > maxComplianceViolations {
		report.Summary["violations_truncated"] = 1
	}
	return report, nil
}

// =============================================================================
// Export session and writers
// =============================================================================

func (s *exportSession) openWriter() error {
	filename := fmt.Sprintf("export-%s%s", time.Now().UTC().Format("20060102-150405"), s.formatExtension())
	if _, err := os.Stat(filepath.Join(s.outputPath, filename)); err == nil {
		filename = fmt.Sprintf("export-%s-%d%s", time.Now().UTC().Format("20060102-150405"), time.Now().UnixNano(), s.formatExtension())
	}
	path := filepath.Join(s.outputPath, filename)

	file, err := os.Create(path)
	if err != nil {
		return err
	}
	s.file = file
	s.currentFile = path
	s.files = append(s.files, path)
	s.fileSize = 0

	var base io.WriteCloser = file
	if s.compress || s.format == "tar.gz" {
		gz := gzip.NewWriter(file)
		s.gzWriter = gz
		base = gz
	}
	s.composer = &countingWriter{Writer: base, bytes: &s.fileSize}

	switch s.format {
	case "json", "jsonl":
		s.encoder = json.NewEncoder(s.composer)
	case "csv":
		s.csvWriter = csv.NewWriter(s.composer)
		if err := s.csvWriter.Write(csvColumns); err != nil {
			s.closeChain()
			return err
		}
	case "tar", "tar.gz":
		s.tarWriter = tar.NewWriter(s.composer)
	default:
		s.encoder = json.NewEncoder(s.composer)
	}
	return nil
}

func (s *exportSession) closeChain() error {
	var firstErr error
	if s.tarWriter != nil {
		if err := s.tarWriter.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
		s.tarWriter = nil
	}
	if s.csvWriter != nil {
		s.csvWriter.Flush()
		if err := s.csvWriter.Error(); err != nil && firstErr == nil {
			firstErr = err
		}
		s.csvWriter = nil
	}
	if s.gzWriter != nil {
		if err := s.gzWriter.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
		s.gzWriter = nil
	}
	if s.file != nil {
		if err := s.file.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
		s.file = nil
	}
	s.composer = nil
	s.encoder = nil
	return firstErr
}

func (s *exportSession) rotateLocked() error {
	if err := s.closeChain(); err != nil {
		return err
	}
	return s.openWriter()
}

func (s *exportSession) formatExtension() string {
	switch s.format {
	case "json":
		return ".json"
	case "jsonl":
		return ".jsonl"
	case "csv":
		return ".csv"
	case "tar":
		return ".tar"
	case "tar.gz":
		return ".tar.gz"
	default:
		return ".jsonl"
	}
}

// WriteRecord writes a single log record to the export.
func (s *exportSession) WriteRecord(record map[string]interface{}) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.file == nil {
		return fmt.Errorf("export session is closed")
	}

	var err error
	switch {
	case s.encoder != nil:
		err = s.encoder.Encode(record)
	case s.csvWriter != nil:
		err = s.csvWriter.Write(s.flattenRecord(record))
	case s.tarWriter != nil:
		data, marshalErr := json.Marshal(record)
		if marshalErr != nil {
			return marshalErr
		}
		header := &tar.Header{
			Name:    fmt.Sprintf("record-%d.json", time.Now().UnixNano()),
			Size:    int64(len(data)),
			Mode:    0o644,
			ModTime: time.Now(),
		}
		if err = s.tarWriter.WriteHeader(header); err == nil {
			_, err = s.tarWriter.Write(data)
		}
	default:
		return fmt.Errorf("export writer is not initialized")
	}
	if err != nil {
		return err
	}

	s.recordCount++
	if s.maxFileSizeMB > 0 && s.fileSize >= int64(s.maxFileSizeMB)*1024*1024 {
		if rotateErr := s.rotateLocked(); rotateErr != nil {
			return rotateErr
		}
	}
	return nil
}

func (s *exportSession) flattenRecord(record map[string]interface{}) []string {
	row := make([]string, len(csvColumns))
	for i, column := range csvColumns {
		row[i] = formatCSVValue(lookupField(record, column))
	}
	return row
}

type countingWriter struct {
	io.Writer
	bytes *int64
}

func (c *countingWriter) Write(p []byte) (int, error) {
	n, err := c.Writer.Write(p)
	*c.bytes += int64(n)
	return n, err
}

// =============================================================================
// Log source and query evaluation
// =============================================================================

func (e *LogExporter) resolveSourcePaths() ([]string, error) {
	if e.logger == nil {
		return nil, fmt.Errorf("log exporter requires a logger")
	}
	cfg := e.logger.config
	if cfg.Output != "file" || cfg.FilePath == "" {
		return nil, fmt.Errorf("log export requires the logger to write to a file (output=file and file_path configured)")
	}

	primary := cfg.FilePath
	if _, err := os.Stat(primary); err != nil {
		return nil, fmt.Errorf("log file %q not found: %w", primary, err)
	}

	paths := []string{primary}
	dir := filepath.Dir(primary)
	base := filepath.Base(primary)
	ext := filepath.Ext(base)
	prefix := strings.TrimSuffix(base, ext)
	pattern := filepath.Join(dir, prefix+"-*"+ext)
	if matches, err := filepath.Glob(pattern); err == nil {
		for _, match := range matches {
			if match == primary || !isLumberjackBackup(match, prefix, ext) {
				continue
			}
			paths = append(paths, match)
		}
	}
	sort.Strings(paths)
	return paths, nil
}

func isLumberjackBackup(path, prefix, ext string) bool {
	base := filepath.Base(path)
	rest := strings.TrimSuffix(base, ext)
	rest = strings.TrimPrefix(rest, prefix+"-")
	_, err := time.Parse("2006-01-02T15-04-05.000", rest)
	return err == nil
}

func (e *LogExporter) forEachRecord(
	ctx context.Context,
	paths []string,
	query *LogQueryBuilder,
	handle func(map[string]interface{}) error,
) (int64, error) {
	var processed int64
	for _, path := range paths {
		if err := ctx.Err(); err != nil {
			return processed, err
		}
		if err := e.scanFile(ctx, path, query, handle, &processed); err != nil {
			return processed, err
		}
	}
	return processed, nil
}

func (e *LogExporter) scanFile(
	ctx context.Context,
	path string,
	query *LogQueryBuilder,
	handle func(map[string]interface{}) error,
	processed *int64,
) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 64*1024), 64*1024*1024)
	for scanner.Scan() {
		if err := ctx.Err(); err != nil {
			return err
		}
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}
		var record map[string]interface{}
		if err := json.Unmarshal(line, &record); err != nil {
			// Skip non-JSON lines (e.g. console-format logs or partial writes).
			continue
		}
		if !matchesQuery(record, query) {
			continue
		}
		if err := handle(record); err != nil {
			return err
		}
		*processed++
	}
	return scanner.Err()
}

func matchesQuery(record map[string]interface{}, query *LogQueryBuilder) bool {
	if query == nil {
		return true
	}
	for _, filter := range query.filters {
		actual := lookupField(record, filter.field)
		if actual == nil && filter.field == "service_name" {
			actual = lookupField(record, "namespace")
		}
		if !matchOperator(filter.operator, actual, filter.value) {
			return false
		}
	}
	return true
}

func lookupField(record map[string]interface{}, field string) interface{} {
	if value, ok := record[field]; ok {
		return value
	}
	var current interface{} = record
	for _, part := range strings.Split(field, ".") {
		nested, ok := current.(map[string]interface{})
		if !ok {
			return nil
		}
		current, ok = nested[part]
		if !ok {
			return nil
		}
	}
	return current
}

func matchOperator(operator string, actual, expected interface{}) bool {
	switch operator {
	case "=", "eq":
		return valuesEqual(actual, expected)
	case "!=", "ne":
		return !valuesEqual(actual, expected)
	case ">", ">=", "<", "<=":
		return compareOrdered(actual, expected, operator)
	case "in":
		values, ok := stringSlice(expected)
		if !ok {
			if stringValue, ok := expected.(string); ok {
				values = []string{stringValue}
			} else {
				return false
			}
		}
		for _, value := range values {
			if valuesEqual(actual, value) {
				return true
			}
		}
		return false
	case "contains":
		actualString, ok := actual.(string)
		if !ok {
			return false
		}
		expectedString, ok := expected.(string)
		if !ok {
			return false
		}
		return strings.Contains(strings.ToLower(actualString), strings.ToLower(expectedString))
	default:
		return valuesEqual(actual, expected)
	}
}

func valuesEqual(actual, expected interface{}) bool {
	if actual == nil || expected == nil {
		return actual == nil && expected == nil
	}
	switch actualValue := actual.(type) {
	case string:
		expectedString, ok := expected.(string)
		if !ok {
			return fmt.Sprint(actual) == fmt.Sprint(expected)
		}
		if actualTime, err := time.Parse(time.RFC3339Nano, actualValue); err == nil {
			if expectedTime, err := time.Parse(time.RFC3339Nano, expectedString); err == nil {
				return actualTime.Equal(expectedTime)
			}
		}
		return actualValue == expectedString
	case float64:
		expectedFloat, ok := toFloat(expected)
		return ok && actualValue == expectedFloat
	case bool:
		expectedBool, ok := expected.(bool)
		return ok && actualValue == expectedBool
	default:
		return fmt.Sprint(actual) == fmt.Sprint(expected)
	}
}

func compareOrdered(actual, expected interface{}, operator string) bool {
	if actualFloat, ok := toFloat(actual); ok {
		if expectedFloat, ok := toFloat(expected); ok {
			switch operator {
			case ">":
				return actualFloat > expectedFloat
			case ">=":
				return actualFloat >= expectedFloat
			case "<":
				return actualFloat < expectedFloat
			case "<=":
				return actualFloat <= expectedFloat
			}
		}
	}
	if actualTime, ok := toTime(actual); ok {
		if expectedTime, ok := toTime(expected); ok {
			switch operator {
			case ">":
				return actualTime.After(expectedTime)
			case ">=":
				return !actualTime.Before(expectedTime)
			case "<":
				return actualTime.Before(expectedTime)
			case "<=":
				return !actualTime.After(expectedTime)
			}
		}
	}
	return false
}

func stringSlice(value interface{}) ([]string, bool) {
	switch v := value.(type) {
	case []string:
		return v, true
	case []interface{}:
		result := make([]string, 0, len(v))
		for _, item := range v {
			stringValue, ok := item.(string)
			if !ok {
				return nil, false
			}
			result = append(result, stringValue)
		}
		return result, true
	default:
		return nil, false
	}
}

func toFloat(value interface{}) (float64, bool) {
	switch v := value.(type) {
	case float64:
		return v, true
	case float32:
		return float64(v), true
	case int:
		return float64(v), true
	case int64:
		return float64(v), true
	case json.Number:
		f, err := v.Float64()
		return f, err == nil
	case string:
		f, err := strconv.ParseFloat(v, 64)
		return f, err == nil
	default:
		return 0, false
	}
}

func toTime(value interface{}) (time.Time, bool) {
	switch v := value.(type) {
	case time.Time:
		return v, true
	case string:
		for _, layout := range []string{time.RFC3339Nano, time.RFC3339, "2006-01-02T15:04:05"} {
			if t, err := time.Parse(layout, v); err == nil {
				return t, true
			}
		}
	}
	return time.Time{}, false
}

func stringField(record map[string]interface{}, field string) string {
	value := lookupField(record, field)
	if value == nil {
		return ""
	}
	switch v := value.(type) {
	case string:
		return v
	case fmt.Stringer:
		return v.String()
	default:
		return fmt.Sprint(v)
	}
}

func firstString(record map[string]interface{}, fields ...string) string {
	for _, field := range fields {
		if value := stringField(record, field); value != "" {
			return value
		}
	}
	return ""
}

func recordTime(record map[string]interface{}) time.Time {
	if value, ok := toTime(lookupField(record, "timestamp")); ok {
		return value
	}
	return time.Time{}
}

func formatCSVValue(value interface{}) string {
	if value == nil {
		return ""
	}
	switch v := value.(type) {
	case string:
		return v
	case time.Time:
		return v.UTC().Format(time.RFC3339Nano)
	default:
		if data, err := json.Marshal(v); err == nil {
			return string(data)
		}
		return fmt.Sprint(v)
	}
}

// =============================================================================
// Compliance rules
// =============================================================================

type complianceRule struct {
	name     string
	severity string
	check    func(map[string]interface{}) bool
	message  func(map[string]interface{}) string
}

var piiPatterns = []*regexp.Regexp{
	regexp.MustCompile(`[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}`),
	regexp.MustCompile(`\b\d{3}-\d{2}-\d{4}\b`),
}

var sensitiveFields = map[string][]string{
	"gdpr":  {"email", "phone", "address", "ssn", "date_of_birth", "dob"},
	"pci":   {"card_number", "pan", "cvv", "cvc", "expiry_date"},
	"hipaa": {"ssn", "patient_name", "mrn", "diagnosis"},
	"sox":   {"account_number", "routing_number", "iban"},
}

var complianceRules = map[string][]complianceRule{
	"gdpr": {
		{
			name:     "error_without_trace_id",
			severity: "high",
			check: func(record map[string]interface{}) bool {
				severity := strings.ToUpper(stringField(record, "severity"))
				if severity != "ERROR" && severity != "FATAL" {
					return false
				}
				return stringField(record, "trace_id") == ""
			},
			message: func(record map[string]interface{}) string {
				return "error log is missing trace correlation"
			},
		},
		{
			name:     "restricted_data_without_audit",
			severity: "high",
			check: func(record map[string]interface{}) bool {
				if strings.ToLower(stringField(record, "data_class")) != "restricted" {
					return false
				}
				return stringField(record, "audit_action") == ""
			},
			message: func(record map[string]interface{}) string {
				return "restricted data access is missing an audit action"
			},
		},
		{
			name:     "failed_auth_unaudited",
			severity: "medium",
			check: func(record map[string]interface{}) bool {
				status, ok := toFloat(lookupField(record, "http_status_code"))
				if !ok || (status != 401 && status != 403) {
					return false
				}
				return stringField(record, "audit_action") == ""
			},
			message: func(record map[string]interface{}) string {
				return "failed authentication is missing an audit action"
			},
		},
		{
			name:     "sensitive_fields_in_logs",
			severity: "high",
			check: func(record map[string]interface{}) bool {
				for _, field := range sensitiveFields["gdpr"] {
					if value := lookupField(record, field); value != nil && !isMasked(value) {
						return true
					}
				}
				serialized, _ := json.Marshal(record)
				for _, pattern := range piiPatterns {
					if pattern.Match(serialized) {
						return true
					}
				}
				return false
			},
			message: func(record map[string]interface{}) string {
				return "log record contains unmasked personal data"
			},
		},
	},
	"pci": {
		{
			name:     "error_without_trace_id",
			severity: "high",
			check: func(record map[string]interface{}) bool {
				severity := strings.ToUpper(stringField(record, "severity"))
				if severity != "ERROR" && severity != "FATAL" {
					return false
				}
				return stringField(record, "trace_id") == ""
			},
			message: func(record map[string]interface{}) string {
				return "error log is missing trace correlation"
			},
		},
		{
			name:     "card_data_in_logs",
			severity: "critical",
			check: func(record map[string]interface{}) bool {
				for _, field := range sensitiveFields["pci"] {
					if value := lookupField(record, field); value != nil && !isMasked(value) {
						return true
					}
				}
				return false
			},
			message: func(record map[string]interface{}) string {
				return "log record contains unmasked card data"
			},
		},
		{
			name:     "failed_auth_unaudited",
			severity: "medium",
			check: func(record map[string]interface{}) bool {
				status, ok := toFloat(lookupField(record, "http_status_code"))
				if !ok || (status != 401 && status != 403) {
					return false
				}
				return stringField(record, "audit_action") == ""
			},
			message: func(record map[string]interface{}) string {
				return "failed authentication is missing an audit action"
			},
		},
	},
	"hipaa": {
		{
			name:     "error_without_trace_id",
			severity: "high",
			check: func(record map[string]interface{}) bool {
				severity := strings.ToUpper(stringField(record, "severity"))
				if severity != "ERROR" && severity != "FATAL" {
					return false
				}
				return stringField(record, "trace_id") == ""
			},
			message: func(record map[string]interface{}) string {
				return "error log is missing trace correlation"
			},
		},
		{
			name:     "phi_in_logs",
			severity: "critical",
			check: func(record map[string]interface{}) bool {
				for _, field := range sensitiveFields["hipaa"] {
					if value := lookupField(record, field); value != nil && !isMasked(value) {
						return true
					}
				}
				return false
			},
			message: func(record map[string]interface{}) string {
				return "log record contains unmasked protected health information"
			},
		},
		{
			name:     "restricted_data_without_audit",
			severity: "high",
			check: func(record map[string]interface{}) bool {
				if strings.ToLower(stringField(record, "data_class")) != "restricted" {
					return false
				}
				return stringField(record, "audit_action") == ""
			},
			message: func(record map[string]interface{}) string {
				return "restricted data access is missing an audit action"
			},
		},
	},
	"sox": {
		{
			name:     "error_without_trace_id",
			severity: "high",
			check: func(record map[string]interface{}) bool {
				severity := strings.ToUpper(stringField(record, "severity"))
				if severity != "ERROR" && severity != "FATAL" {
					return false
				}
				return stringField(record, "trace_id") == ""
			},
			message: func(record map[string]interface{}) string {
				return "error log is missing trace correlation"
			},
		},
		{
			name:     "financial_data_without_audit",
			severity: "high",
			check: func(record map[string]interface{}) bool {
				class := strings.ToLower(stringField(record, "data_class"))
				if class != "restricted" && class != "financial" {
					return false
				}
				return stringField(record, "audit_action") == ""
			},
			message: func(record map[string]interface{}) string {
				return "financial data access is missing an audit action"
			},
		},
		{
			name:     "sensitive_fields_in_logs",
			severity: "high",
			check: func(record map[string]interface{}) bool {
				for _, field := range sensitiveFields["sox"] {
					if value := lookupField(record, field); value != nil && !isMasked(value) {
						return true
					}
				}
				return false
			},
			message: func(record map[string]interface{}) string {
				return "log record contains unmasked financial account data"
			},
		},
	},
}

func isMasked(value interface{}) bool {
	stringValue, ok := value.(string)
	if !ok {
		return false
	}
	upper := strings.ToUpper(strings.TrimSpace(stringValue))
	return upper == "[REDACTED]" || upper == "REDACTED" || upper == "MASKED" || upper == "***"
}

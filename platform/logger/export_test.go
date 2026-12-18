package logger

import (
	"bufio"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func newTestLogger(t *testing.T, filePath string) *Logger {
	t.Helper()
	log := New(Config{
		Level:        LevelDebug,
		Format:       "json",
		Output:       "file",
		FilePath:     filePath,
		ServiceName:  "test-service",
		AsyncEnabled: false,
	})
	t.Cleanup(func() { _ = log.Shutdown() })
	return log
}

func readJSONL(t *testing.T, path string) []map[string]interface{} {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatalf("open export: %v", err)
	}
	defer file.Close()

	var records []map[string]interface{}
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 64*1024), 16*1024*1024)
	for scanner.Scan() {
		var record map[string]interface{}
		if err := json.Unmarshal(scanner.Bytes(), &record); err != nil {
			t.Fatalf("decode export line: %v", err)
		}
		records = append(records, record)
	}
	if err := scanner.Err(); err != nil {
		t.Fatalf("read export: %v", err)
	}
	return records
}

func TestLogExporter_JSONLAndCSV(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "app.log")
	log := newTestLogger(t, logPath)

	ctx := context.Background()
	start := time.Now().Add(-time.Minute)
	end := time.Now().Add(time.Minute)

	log.InfoContext(ctx, "user login", "trace_id", "trace-1", "user_id", "user-1", "http_status_code", 200)
	log.ErrorContext(ctx, "db failure", "trace_id", "trace-2", "http_status_code", 500, "data_class", "restricted")
	log.InfoContext(ctx, "pii leak", "email", "person@example.com")

	exporter := NewLogExporter(log, ExportConfig{
		Format:        "jsonl",
		OutputPath:    filepath.Join(dir, "out"),
		Compress:      false,
		MaxFileSizeMB: 100,
	})

	exported, err := exporter.ExportLogs(ctx, NewLogQueryBuilder().FilterTimeRange(start, end))
	if err != nil {
		t.Fatalf("export jsonl: %v", err)
	}
	if exported.RecordCount != 3 {
		t.Fatalf("record count = %d, want 3", exported.RecordCount)
	}
	if len(exported.Files) != 1 {
		t.Fatalf("files = %v, want one file", exported.Files)
	}

	records := readJSONL(t, exported.Files[0])
	if len(records) != 3 {
		t.Fatalf("decoded %d records, want 3", len(records))
	}
	foundError := false
	for _, record := range records {
		if record["msg"] == "db failure" {
			foundError = true
			if record["trace_id"] != "trace-2" {
				t.Errorf("error trace_id = %v, want trace-2", record["trace_id"])
			}
		}
	}
	if !foundError {
		t.Fatal("exported records do not contain the db failure log")
	}

	csvExporter := NewLogExporter(log, ExportConfig{
		Format:        "csv",
		OutputPath:    filepath.Join(dir, "csv-out"),
		Compress:      false,
		MaxFileSizeMB: 100,
	})
	csvResult, err := csvExporter.ExportLogs(ctx, NewLogQueryBuilder().FilterTimeRange(start, end).FilterError())
	if err != nil {
		t.Fatalf("export csv: %v", err)
	}
	if csvResult.RecordCount != 1 {
		t.Fatalf("csv record count = %d, want 1", csvResult.RecordCount)
	}
	data, err := os.ReadFile(csvResult.Files[0])
	if err != nil {
		t.Fatalf("read csv export: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) != 2 {
		t.Fatalf("csv has %d lines, want header + 1 row", len(lines))
	}
	if !strings.Contains(lines[0], "timestamp") || !strings.Contains(lines[0], "msg") {
		t.Errorf("csv header = %q, want timestamp/msg columns", lines[0])
	}
	if !strings.Contains(lines[1], "db failure") {
		t.Errorf("csv row = %q, want db failure", lines[1])
	}
}

func TestLogExporter_Rotation(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "app.log")
	log := newTestLogger(t, logPath)

	ctx := context.Background()
	start := time.Now().Add(-time.Minute)
	end := time.Now().Add(time.Minute)

	padding := strings.Repeat("x", 2*1024*1024)
	log.InfoContext(ctx, "large record", "trace_id", "trace-large", "padding", padding)
	log.InfoContext(ctx, "small record", "trace_id", "trace-small")

	exporter := NewLogExporter(log, ExportConfig{
		Format:        "jsonl",
		OutputPath:    filepath.Join(dir, "rotated"),
		Compress:      false,
		MaxFileSizeMB: 1,
	})

	result, err := exporter.ExportLogs(ctx, NewLogQueryBuilder().FilterTimeRange(start, end))
	if err != nil {
		t.Fatalf("export with rotation: %v", err)
	}
	if result.RecordCount != 2 {
		t.Fatalf("record count = %d, want 2", result.RecordCount)
	}
	if len(result.Files) < 2 {
		t.Fatalf("files = %v, want at least 2 after rotation", result.Files)
	}

	total := 0
	for _, path := range result.Files {
		file, err := os.Open(path)
		if err != nil {
			t.Fatalf("open rotated file %s: %v", path, err)
		}
		scanner := bufio.NewScanner(file)
		scanner.Buffer(make([]byte, 64*1024), 32*1024*1024)
		for scanner.Scan() {
			total++
		}
		if err := file.Close(); err != nil {
			t.Fatalf("close rotated file %s: %v", path, err)
		}
	}
	if total != 2 {
		t.Fatalf("rotated records = %d, want 2", total)
	}
}

func TestLogExporter_ComplianceReport(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "app.log")
	log := newTestLogger(t, logPath)

	ctx := context.Background()
	start := time.Now().Add(-time.Minute)
	end := time.Now().Add(time.Minute)

	log.InfoContext(ctx, "pii leak", "email", "person@example.com", "trace_id", "trace-pii")
	log.ErrorContext(ctx, "boom", "trace_id", "trace-error", "http_status_code", 500)

	exporter := NewLogExporter(log, ExportConfig{
		Format:        "jsonl",
		OutputPath:    filepath.Join(dir, "compliance"),
		Compress:      false,
		MaxFileSizeMB: 100,
	})

	report, err := exporter.GenerateComplianceReport(ctx, "gdpr", start, end)
	if err != nil {
		t.Fatalf("generate compliance report: %v", err)
	}
	if report.TotalEvents != 2 {
		t.Fatalf("total events = %d, want 2", report.TotalEvents)
	}
	if report.Summary["total_violations"] == 0 {
		t.Fatal("expected at least one GDPR violation for unmasked PII")
	}

	foundPII := false
	for _, violation := range report.Violations {
		if violation.Rule == "sensitive_fields_in_logs" {
			foundPII = true
			break
		}
	}
	if !foundPII {
		t.Fatalf("violations = %+v, want a sensitive_fields_in_logs violation", report.Violations)
	}
}

func TestLogExportHelper_ExportLogs(t *testing.T) {
	dir := t.TempDir()
	log := newTestLogger(t, filepath.Join(dir, "app.log"))

	ctx := context.Background()
	start := time.Now().Add(-time.Minute)
	end := time.Now().Add(time.Minute)
	log.ErrorContext(ctx, "helper failure", "trace_id", "trace-helper")

	data, err := NewLogExportHelper(log).ExportLogs(
		ctx,
		NewLogQueryBuilder().FilterTimeRange(start, end).FilterError(),
		"jsonl",
	)
	if err != nil {
		t.Fatalf("export via helper: %v", err)
	}
	if !strings.Contains(string(data), "helper failure") {
		t.Fatalf("helper export = %q, want the failure record", data)
	}
}

func TestLogExporter_RequiresFileOutput(t *testing.T) {
	log := New(Config{
		Level:       LevelInfo,
		Format:      "json",
		Output:      "stdout",
		ServiceName: "test-service",
	})
	t.Cleanup(func() { _ = log.Shutdown() })

	exporter := NewLogExporter(log, DefaultExportConfig())
	if _, err := exporter.ExportLogs(context.Background(), NewLogQueryBuilder()); err == nil {
		t.Fatal("expected an error when the logger writes to stdout")
	}
}

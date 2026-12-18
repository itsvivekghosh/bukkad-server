package logger

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

// LogQueryBuilder provides a fluent API for building log queries
type LogQueryBuilder struct {
	filters []logFilter
	limit   int
	offset  int
	sortBy  string
	sortDir string
}

// logFilter represents a single filter condition
type logFilter struct {
	field    string
	operator string
	value    interface{}
}

// NewLogQueryBuilder creates a new query builder
func NewLogQueryBuilder() *LogQueryBuilder {
	return &LogQueryBuilder{
		filters: make([]logFilter, 0),
		limit:   100,
		sortBy:  "timestamp",
		sortDir: "desc",
	}
}

// Filter adds a filter condition
func (q *LogQueryBuilder) Filter(field, operator string, value interface{}) *LogQueryBuilder {
	q.filters = append(q.filters, logFilter{
		field:    field,
		operator: operator,
		value:    value,
	})
	return q
}

// FilterTraceID filters by trace ID
func (q *LogQueryBuilder) FilterTraceID(traceID string) *LogQueryBuilder {
	return q.Filter("trace_id", "=", traceID)
}

// FilterRequestID filters by request ID
func (q *LogQueryBuilder) FilterRequestID(requestID string) *LogQueryBuilder {
	return q.Filter("request_id", "=", requestID)
}

// FilterSeverity filters by severity level
func (q *LogQueryBuilder) FilterSeverity(severity string) *LogQueryBuilder {
	return q.Filter("severity", "=", severity)
}

// FilterService filters by service name
func (q *LogQueryBuilder) FilterService(serviceName string) *LogQueryBuilder {
	return q.Filter("service_name", "=", serviceName)
}

// FilterNamespace filters by namespace
func (q *LogQueryBuilder) FilterNamespace(namespace string) *LogQueryBuilder {
	return q.Filter("namespace", "=", namespace)
}

// FilterHTTPMethod filters by HTTP method
func (q *LogQueryBuilder) FilterHTTPMethod(method string) *LogQueryBuilder {
	return q.Filter("http_method", "=", method)
}

// FilterHTTPStatus filters by HTTP status code
func (q *LogQueryBuilder) FilterHTTPStatus(statusCode int) *LogQueryBuilder {
	return q.Filter("http_status_code", "=", statusCode)
}

// FilterError filters for error logs
func (q *LogQueryBuilder) FilterError() *LogQueryBuilder {
	return q.Filter("severity", "in", []string{"ERROR", "FATAL"})
}

// FilterTimeRange filters by time range
func (q *LogQueryBuilder) FilterTimeRange(start, end time.Time) *LogQueryBuilder {
	q.Filter("timestamp", ">=", start.UTC().Format(time.RFC3339Nano))
	q.Filter("timestamp", "<=", end.UTC().Format(time.RFC3339Nano))
	return q
}

// FilterDuration filters by duration (for HTTP/DB logs)
func (q *LogQueryBuilder) FilterDuration(minMs, maxMs int) *LogQueryBuilder {
	if minMs > 0 {
		q.Filter("http_latency_ms", ">=", minMs)
	}
	if maxMs > 0 {
		q.Filter("http_latency_ms", "<=", maxMs)
	}
	return q
}

// FilterUserID filters by user ID
func (q *LogQueryBuilder) FilterUserID(userID string) *LogQueryBuilder {
	return q.Filter("user_id", "=", userID)
}

// FilterTenantID filters by tenant ID
func (q *LogQueryBuilder) FilterTenantID(tenantID string) *LogQueryBuilder {
	return q.Filter("tenant_id", "=", tenantID)
}

// FilterClientIP filters by client IP
func (q *LogQueryBuilder) FilterClientIP(ip string) *LogQueryBuilder {
	return q.Filter("client_ip", "=", ip)
}

// FilterOperation filters by operation name
func (q *LogQueryBuilder) FilterOperation(operation string) *LogQueryBuilder {
	return q.Filter("operation", "=", operation)
}

// FilterDBTable filters by database table
func (q *LogQueryBuilder) FilterDBTable(table string) *LogQueryBuilder {
	return q.Filter("db_table", "=", table)
}

// FilterDBQueryType filters by query type
func (q *LogQueryBuilder) FilterDBQueryType(queryType string) *LogQueryBuilder {
	return q.Filter("db_query_type", "=", queryType)
}

// FilterSQLHash filters by SQL hash
func (q *LogQueryBuilder) FilterSQLHash(hash string) *LogQueryBuilder {
	return q.Filter("db_sql_hash", "=", hash)
}

// FilterBusinessEvent filters by business event type
func (q *LogQueryBuilder) FilterBusinessEvent(eventType string) *LogQueryBuilder {
	return q.Filter("biz_event_type", "=", eventType)
}

// FilterAuditAction filters by audit action
func (q *LogQueryBuilder) FilterAuditAction(action string) *LogQueryBuilder {
	return q.Filter("audit_action", "=", action)
}

// Limit sets the maximum number of results
func (q *LogQueryBuilder) Limit(limit int) *LogQueryBuilder {
	q.limit = limit
	return q
}

// Offset sets the offset for pagination
func (q *LogQueryBuilder) Offset(offset int) *LogQueryBuilder {
	q.offset = offset
	return q
}

// SortBy sets the sort field
func (q *LogQueryBuilder) SortBy(field string) *LogQueryBuilder {
	q.sortBy = field
	return q
}

// SortDir sets the sort direction (asc/desc)
func (q *LogQueryBuilder) SortDir(dir string) *LogQueryBuilder {
	q.sortDir = dir
	return q
}

// Build builds the query into a structured format for log aggregation systems
func (q *LogQueryBuilder) Build() map[string]interface{} {
	result := map[string]interface{}{
		"filters": q.filters,
		"limit":   q.limit,
		"offset":  q.offset,
		"sort": map[string]string{
			"field": q.sortBy,
			"dir":   q.sortDir,
		},
	}
	return result
}

// BuildLucene builds a Lucene-style query string (for Elasticsearch/OpenSearch)
func (q *LogQueryBuilder) BuildLucene() string {
	var parts []string
	for _, f := range q.filters {
		var part string
		switch f.operator {
		case "=":
			part = fmt.Sprintf("%s:%v", f.field, q.escapeLuceneValue(f.value))
		case "!=":
			part = fmt.Sprintf("NOT %s:%v", f.field, q.escapeLuceneValue(f.value))
		case ">":
			part = fmt.Sprintf("%s:>%v", f.field, f.value)
		case ">=":
			part = fmt.Sprintf("%s:>=%v", f.field, f.value)
		case "<":
			part = fmt.Sprintf("%s:<%v", f.field, f.value)
		case "<=":
			part = fmt.Sprintf("%s:<=%v", f.field, f.value)
		case "in":
			if vals, ok := f.value.([]string); ok {
				var valsStr []string
				for _, v := range vals {
					valsStr = append(valsStr, fmt.Sprintf("%s:%s", f.field, q.escapeLuceneValue(v)))
				}
				part = fmt.Sprintf("(%s)", strings.Join(valsStr, " OR "))
			}
		case "contains":
			part = fmt.Sprintf("%s:*%v*", f.field, q.escapeLuceneValue(f.value))
		default:
			part = fmt.Sprintf("%s:%v", f.field, q.escapeLuceneValue(f.value))
		}
		parts = append(parts, part)
	}
	return strings.Join(parts, " AND ")
}

// escapeLuceneValue escapes special characters for Lucene queries
func (q *LogQueryBuilder) escapeLuceneValue(value interface{}) string {
	str := fmt.Sprintf("%v", value)
	specialChars := []string{"+", "-", "&", "|", "!", "(", ")", "{", "}", "[", "]", "^", "\"", "~", "*", "?", ":", "\\", "/"}
	for _, c := range specialChars {
		str = strings.ReplaceAll(str, c, "\\"+c)
	}
	return str
}

// BuildElasticsearch builds an Elasticsearch DSL query
func (q *LogQueryBuilder) BuildElasticsearch() map[string]interface{} {
	must := make([]map[string]interface{}, 0, len(q.filters))
	for _, f := range q.filters {
		clause := map[string]interface{}{}
		switch f.operator {
		case "=":
			clause["term"] = map[string]interface{}{f.field: f.value}
		case "!=":
			clause["bool"] = map[string]interface{}{
				"must_not": map[string]interface{}{"term": map[string]interface{}{f.field: f.value}},
			}
		case ">":
			clause["range"] = map[string]interface{}{f.field: map[string]interface{}{"gt": f.value}}
		case ">=":
			clause["range"] = map[string]interface{}{f.field: map[string]interface{}{"gte": f.value}}
		case "<":
			clause["range"] = map[string]interface{}{f.field: map[string]interface{}{"lt": f.value}}
		case "<=":
			clause["range"] = map[string]interface{}{f.field: map[string]interface{}{"lte": f.value}}
		case "in":
			clause["terms"] = map[string]interface{}{f.field: f.value}
		case "contains":
			clause["wildcard"] = map[string]interface{}{f.field: "*" + fmt.Sprintf("%v", f.value) + "*"}
		default:
			clause["term"] = map[string]interface{}{f.field: f.value}
		}
		must = append(must, clause)
	}

	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must": must,
			},
		},
		"size": q.limit,
		"from": q.offset,
		"sort": []map[string]interface{}{
			{q.sortBy: map[string]string{"order": q.sortDir}},
		},
	}
	return query
}

// BuildJSON builds a JSON-serializable query
func (q *LogQueryBuilder) BuildJSON() ([]byte, error) {
	return json.Marshal(q.Build())
}

// CommonQueryPresets provides common query presets
var CommonQueryPresets = map[string]func() *LogQueryBuilder{
	"errors": func() *LogQueryBuilder {
		return NewLogQueryBuilder().FilterError().Limit(100)
	},
	"slow_queries": func() *LogQueryBuilder {
		return NewLogQueryBuilder().
			Filter("db_query_total_time_ms", ">=", 1000).
			Limit(50)
	},
	"slow_http": func() *LogQueryBuilder {
		return NewLogQueryBuilder().
			Filter("http_latency_ms", ">=", 5000).
			Limit(50)
	},
	"recent_errors": func() *LogQueryBuilder {
		return NewLogQueryBuilder().
			FilterError().
			FilterTimeRange(time.Now().Add(-1*time.Hour), time.Now()).
			Limit(100)
	},
	"pII_access": func() *LogQueryBuilder {
		return NewLogQueryBuilder().
			FilterAuditAction("read").
			Filter("data_class", "=", "restricted").
			Limit(100)
	},
	"failed_payments": func() *LogQueryBuilder {
		return NewLogQueryBuilder().
			Filter("biz_event_type", "=", "payment_failed").
			Limit(50)
	},
	"high_latency_requests": func() *LogQueryBuilder {
		return NewLogQueryBuilder().
			Filter("http_latency_ms", ">=", 10000).
			Limit(100)
	},
	"failed_auth": func() *LogQueryBuilder {
		return NewLogQueryBuilder().
			Filter("http_status_code", "=", 401).
			Or(NewLogQueryBuilder().Filter("http_status_code", "=", 403)).
			Limit(100)
	},
}

// Or adds an OR condition (experimental)
func (q *LogQueryBuilder) Or(filter *LogQueryBuilder) *LogQueryBuilder {
	// This is a simplified implementation - in practice you'd want a proper OR group
	q.filters = append(q.filters, logFilter{
		field:    "OR_GROUP",
		operator: "or",
		value:    filter.filters,
	})
	return q
}

// LogSearchHelper provides high-level search utilities
type LogSearchHelper struct {
	logger *Logger
}

// NewLogSearchHelper creates a new search helper
func NewLogSearchHelper(logger *Logger) *LogSearchHelper {
	return &LogSearchHelper{logger: logger}
}

// SearchLogs searches logs using the query builder
// Note: This is a helper for building queries. Actual search depends on your log aggregation backend.
func (h *LogSearchHelper) SearchLogs(ctx context.Context, builder *LogQueryBuilder) (*LogSearchResult, error) {
	query := builder.BuildElasticsearch()
	// In a real implementation, this would call your log aggregation backend
	// (Elasticsearch, Loki, Splunk, etc.)
	return &LogSearchResult{
		Query:      query,
		Timestamp:  time.Now().UTC(),
		TotalHits:  0,
		Logs:       []map[string]interface{}{},
		TookMillis: 0,
	}, nil
}

// LogSearchResult represents a search result
type LogSearchResult struct {
	Query      map[string]interface{}   `json:"query"`
	Timestamp  time.Time                `json:"timestamp"`
	TotalHits  int64                    `json:"total_hits"`
	Logs       []map[string]interface{} `json:"logs"`
	TookMillis int64                    `json:"took_millis"`
}

// LogAnalyticsHelper provides analytics utilities for logs
type LogAnalyticsHelper struct {
	logger *Logger
}

// NewLogAnalyticsHelper creates a new analytics helper
func NewLogAnalyticsHelper(logger *Logger) *LogAnalyticsHelper {
	return &LogAnalyticsHelper{logger: logger}
}

// ErrorRate calculates error rate over a time window
func (h *LogAnalyticsHelper) ErrorRate(ctx context.Context, window time.Duration) (float64, error) {
	// This would query your log backend
	return 0.0, nil
}

// TopErrors returns the top N errors by frequency
func (h *LogAnalyticsHelper) TopErrors(ctx context.Context, limit int, window time.Duration) ([]ErrorFrequency, error) {
	return nil, nil
}

// LatencyPercentiles calculates latency percentiles
func (h *LogAnalyticsHelper) LatencyPercentiles(ctx context.Context, window time.Duration, percentiles []float64) (map[float64]float64, error) {
	return nil, nil
}

// ErrorFrequency represents an error and its frequency
type ErrorFrequency struct {
	Error   string  `json:"error"`
	Count   int64   `json:"count"`
	Percent float64 `json:"percent"`
}

// CommonAlertQueries provides common alert query builders
var CommonAlertQueries = map[string]func() *LogQueryBuilder{
	"high_error_rate": func() *LogQueryBuilder {
		return NewLogQueryBuilder().
			FilterError().
			FilterTimeRange(time.Now().Add(-5*time.Minute), time.Now())
	},
	"high_latency": func() *LogQueryBuilder {
		return NewLogQueryBuilder().
			Filter("http_latency_ms", ">=", 10000).
			FilterTimeRange(time.Now().Add(-5*time.Minute), time.Now())
	},
	"db_slow_queries": func() *LogQueryBuilder {
		return NewLogQueryBuilder().
			Filter("db_query_total_time_ms", ">=", 5000).
			FilterTimeRange(time.Now().Add(-5*time.Minute), time.Now())
	},
	"pII_access_spike": func() *LogQueryBuilder {
		return NewLogQueryBuilder().
			Filter("audit_action", "=", "read").
			Filter("data_class", "=", "restricted").
			FilterTimeRange(time.Now().Add(-1*time.Hour), time.Now())
	},
}

// LogExportHelper provides export utilities for compliance
type LogExportHelper struct {
	logger *Logger
}

// NewLogExportHelper creates a new export helper
func NewLogExportHelper(logger *Logger) *LogExportHelper {
	return &LogExportHelper{logger: logger}
}

// ExportLogs exports logs matching the query builder and returns the encoded
// output. The export is written to a temporary directory and removed after the
// bytes are read back.
func (h *LogExportHelper) ExportLogs(ctx context.Context, builder *LogQueryBuilder, format string) ([]byte, error) {
	if builder == nil {
		builder = NewLogQueryBuilder()
	}

	config := DefaultExportConfig()
	config.Format = format
	config.Compress = false

	outputDir, err := os.MkdirTemp("", "bhukkad-log-export-*")
	if err != nil {
		return nil, fmt.Errorf("create export directory: %w", err)
	}
	defer os.RemoveAll(outputDir)
	config.OutputPath = outputDir

	result, err := NewLogExporter(h.logger, config).ExportLogs(ctx, builder)
	if err != nil {
		return nil, err
	}
	if len(result.Files) == 0 {
		return nil, fmt.Errorf("export produced no files")
	}

	data, err := os.ReadFile(result.Files[0])
	if err != nil {
		return nil, fmt.Errorf("read export file: %w", err)
	}
	if strings.HasSuffix(result.Files[0], ".gz") {
		reader, err := gzip.NewReader(bytes.NewReader(data))
		if err != nil {
			return nil, fmt.Errorf("open compressed export: %w", err)
		}
		defer reader.Close()
		data, err = io.ReadAll(reader)
		if err != nil {
			return nil, fmt.Errorf("decompress export: %w", err)
		}
	}
	return data, nil
}

// ExportAuditLogs exports audit logs for compliance.
func (h *LogExportHelper) ExportAuditLogs(ctx context.Context, start, end time.Time, filters ...string) ([]byte, error) {
	builder := NewLogQueryBuilder().
		FilterTimeRange(start, end).
		Filter("component", "=", "audit")

	for _, filter := range filters {
		field, value, ok := strings.Cut(filter, "=")
		if !ok {
			builder.Filter("msg", "contains", filter)
			continue
		}
		builder.Filter(strings.TrimSpace(field), "=", strings.TrimSpace(value))
	}

	return h.ExportLogs(ctx, builder, "json")
}

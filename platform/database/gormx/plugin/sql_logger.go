package plugin

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/bhukkad/platform/logger"
	"gorm.io/gorm"
)

// SQLLoggerConfig holds configuration for the SQL logger plugin
type SQLLoggerConfig struct {
	Logger             *logger.Logger
	LogLevel           logger.Level
	SlowQueryThreshold time.Duration
	SkipTables         map[string]bool
	MaskSensitiveData  bool
	SensitiveColumns   []string
	SampleRate         float64 // 0.0 to 1.0
	IncludeQueryParams bool
	MaxQueryLength     int
}

// DefaultSQLLoggerConfig returns default configuration
func DefaultSQLLoggerConfig(log *logger.Logger) SQLLoggerConfig {
	return SQLLoggerConfig{
		Logger:             log,
		LogLevel:           logger.LevelDebug,
		SlowQueryThreshold: 100 * time.Millisecond,
		SkipTables:         map[string]bool{"schema_migrations": true, "goose_db_version": true},
		MaskSensitiveData:  true,
		SensitiveColumns:   []string{"password", "secret", "token", "api_key", "access_token", "refresh_token", "authorization", "credit_card", "ssn", "cvv"},
		SampleRate:         1.0,
		// Query params can contain credentials/PII. Keep them out of logs by
		// default; opt in explicitly only when the values are redacted.
		IncludeQueryParams: false,
		MaxQueryLength:     2000,
	}
}

// SQLLoggerPlugin implements GORM plugin interface for SQL query logging
type SQLLoggerPlugin struct {
	config SQLLoggerConfig
}

// NewSQLLoggerPlugin creates a new SQL logger plugin
func NewSQLLoggerPlugin(cfg SQLLoggerConfig) *SQLLoggerPlugin {
	if cfg.Logger == nil {
		panic("logger is required for SQLLoggerPlugin")
	}
	if cfg.SlowQueryThreshold <= 0 {
		cfg.SlowQueryThreshold = 100 * time.Millisecond
	}
	if cfg.MaxQueryLength <= 0 {
		cfg.MaxQueryLength = 2000
	}
	if cfg.SampleRate <= 0 {
		cfg.SampleRate = 1.0
	}
	return &SQLLoggerPlugin{config: cfg}
}

// Name returns the plugin name
func (p *SQLLoggerPlugin) Name() string {
	return "sql_logger"
}

// Initialize registers callbacks with GORM
func (p *SQLLoggerPlugin) Initialize(db *gorm.DB) error {
	// Register callbacks for all query types
	callbacks := []struct {
		callbackType string
		name         string
		fn           func(*gorm.DB)
	}{
		{"Query", "sql_logger:before_query", p.beforeQuery},
		{"Query", "sql_logger:after_query", p.afterQuery},
		{"Row", "sql_logger:before_row", p.beforeQuery},
		{"Row", "sql_logger:after_row", p.afterQuery},
		{"Raw", "sql_logger:before_raw", p.beforeQuery},
		{"Raw", "sql_logger:after_raw", p.afterQuery},
		{"Create", "sql_logger:before_create", p.beforeExec},
		{"Create", "sql_logger:after_create", p.afterExec},
		{"Update", "sql_logger:before_update", p.beforeExec},
		{"Update", "sql_logger:after_update", p.afterExec},
		{"Delete", "sql_logger:before_delete", p.beforeExec},
		{"Delete", "sql_logger:after_delete", p.afterExec},
	}

	for _, cb := range callbacks {
		var err error
		if strings.HasSuffix(cb.name, "before_") {
			err = db.Callback().Query().Before("gorm:"+strings.TrimPrefix(cb.callbackType, "gorm:")).Register(cb.name, cb.fn)
		} else {
			err = db.Callback().Query().After("gorm:"+strings.TrimPrefix(cb.callbackType, "gorm:")).Register(cb.name, cb.fn)
		}
		// Try different callback types
		if err != nil {
			switch cb.callbackType {
			case "Query":
				if strings.HasSuffix(cb.name, "before_") {
					err = db.Callback().Query().Before("gorm:query").Register(cb.name, cb.fn)
				} else {
					err = db.Callback().Query().After("gorm:query").Register(cb.name, cb.fn)
				}
			case "Row":
				if strings.HasSuffix(cb.name, "before_") {
					err = db.Callback().Row().Before("gorm:row").Register(cb.name, cb.fn)
				} else {
					err = db.Callback().Row().After("gorm:row").Register(cb.name, cb.fn)
				}
			case "Raw":
				if strings.HasSuffix(cb.name, "before_") {
					err = db.Callback().Raw().Before("gorm:raw").Register(cb.name, cb.fn)
				} else {
					err = db.Callback().Raw().After("gorm:raw").Register(cb.name, cb.fn)
				}
			case "Create":
				if strings.HasSuffix(cb.name, "before_") {
					err = db.Callback().Create().Before("gorm:create").Register(cb.name, cb.fn)
				} else {
					err = db.Callback().Create().After("gorm:create").Register(cb.name, cb.fn)
				}
			case "Update":
				if strings.HasSuffix(cb.name, "before_") {
					err = db.Callback().Update().Before("gorm:update").Register(cb.name, cb.fn)
				} else {
					err = db.Callback().Update().After("gorm:update").Register(cb.name, cb.fn)
				}
			case "Delete":
				if strings.HasSuffix(cb.name, "before_") {
					err = db.Callback().Delete().Before("gorm:delete").Register(cb.name, cb.fn)
				} else {
					err = db.Callback().Delete().After("gorm:delete").Register(cb.name, cb.fn)
				}
			}
		}
		if err != nil {
			return fmt.Errorf("failed to register %s: %w", cb.name, err)
		}
	}

	return nil
}

// queryContextKey is used to store query timing in context
type queryContextKey string

const queryStartKey queryContextKey = "sql_logger.query_start"
const queryTypeKey queryContextKey = "sql_logger.query_type"
const querySQLKey queryContextKey = "sql_logger.query_sql"
const queryArgsKey queryContextKey = "sql_logger.query_args"

// beforeQuery records the start time for SELECT queries
func (p *SQLLoggerPlugin) beforeQuery(db *gorm.DB) {
	if !p.shouldLog(db.Statement.Context) {
		return
	}
	if p.config.SkipTables[db.Statement.Table] {
		return
	}

	ctx := db.Statement.Context
	ctx = context.WithValue(ctx, queryStartKey, time.Now())
	ctx = context.WithValue(ctx, queryTypeKey, "SELECT")
	db.Statement.Context = ctx
}

// beforeExec records the start time for INSERT/UPDATE/DELETE queries
func (p *SQLLoggerPlugin) beforeExec(db *gorm.DB) {
	if !p.shouldLog(db.Statement.Context) {
		return
	}
	if p.config.SkipTables[db.Statement.Table] {
		return
	}

	ctx := db.Statement.Context
	ctx = context.WithValue(ctx, queryStartKey, time.Now())
	ctx = context.WithValue(ctx, queryTypeKey, db.Statement.SQL.String())
	db.Statement.Context = ctx
}

// afterQuery logs SELECT query results
func (p *SQLLoggerPlugin) afterQuery(db *gorm.DB) {
	p.logQuery(db, "SELECT")
}

// afterExec logs INSERT/UPDATE/DELETE query results
func (p *SQLLoggerPlugin) afterExec(db *gorm.DB) {
	p.logQuery(db, db.Statement.SQL.String())
}

// logQuery logs the query with performance metrics
func (p *SQLLoggerPlugin) logQuery(db *gorm.DB, queryType string) {
	ctx := db.Statement.Context

	// Get start time
	startVal := ctx.Value(queryStartKey)
	if startVal == nil {
		return
	}
	start, ok := startVal.(time.Time)
	if !ok {
		return
	}

	// Calculate total time
	totalTime := time.Since(start).Seconds() * 1000 // milliseconds

	// Get the SQL and args
	sql := db.Statement.SQL.String()
	args := db.Statement.Vars

	// Skip if empty
	if sql == "" {
		return
	}

	// Format summary using package-level function
	summary := logger.FormatQuerySummary(sql, args)

	// Compute SQL hash using package-level function
	sqlHash := logger.ComputeSQLHash(sql)

	// Determine masking time (time spent sanitizing sensitive data)
	maskingStart := time.Now()
	maskedSQL := p.maskSensitiveData(sql, args)
	maskingTime := time.Since(maskingStart).Seconds() * 1000 // milliseconds

	// Estimate connection time (time before query execution)
	// This is approximated as total time minus execution time
	// In practice, we'd need pgx pool stats for accurate connect time
	queryConnectTime := totalTime * 0.05 // Rough estimate: 5% connection overhead

	// Create query metrics
	qm := &logger.QueryMetrics{
		QueryConnectTime: queryConnectTime,
		QueryTotalTime:   totalTime,
		MaskingTime:      maskingTime,
		SQLHash:          sqlHash,
		Summary:          summary,
	}

	// Add to context for downstream logging
	ctx = logger.SetQueryMetrics(ctx, qm)

	// Determine log level
	logLevel := p.config.LogLevel
	if totalTime > float64(p.config.SlowQueryThreshold.Milliseconds()) {
		logLevel = logger.LevelWarn
	}

	// Log with enriched context using the new structured database logging
	log := logger.FromContext(ctx, p.config.Logger)

	fields := []any{
		"db_query_type", queryType,
		"db_table", db.Statement.Table,
		"db_rows_affected", db.Statement.RowsAffected,
		"db_query_total_time_ms", totalTime,
		"db_query_connect_time_ms", queryConnectTime,
		"db_masking_time_ms", maskingTime,
		"db_sql_hash", sqlHash,
		"db_summary", summary,
		"db_masked_sql", maskedSQL,
		"severity", string(logLevel),
	}

	if p.config.IncludeQueryParams && len(args) > 0 {
		fields = append(fields, "db_params", p.maskArgs(args, sql))
	}

	switch logLevel {
	case logger.LevelDebug:
		log.DebugContext(ctx, "database_query_executed", fields...)
	case logger.LevelInfo:
		log.InfoContext(ctx, "database_query_executed", fields...)
	case logger.LevelWarn:
		log.WarnContext(ctx, "slow_database_query", fields...)
	case logger.LevelError:
		log.ErrorContext(ctx, "database_query_error", fields...)
	}
}

// shouldLog determines if the query should be logged based on sample rate
func (p *SQLLoggerPlugin) shouldLog(ctx context.Context) bool {
	if p.config.SampleRate >= 1.0 {
		return true
	}
	if p.config.SampleRate <= 0 {
		return false
	}

	// Deterministic sampling based on trace ID
	traceID := logger.GetTraceID(ctx)
	if traceID == "" {
		traceID = fmt.Sprintf("%p", ctx) // Fallback
	}

	return shouldSample(traceID, p.config.SampleRate)
}

// shouldSample determines if a request should be sampled based on hash
func shouldSample(key string, rate float64) bool {
	if rate <= 0 {
		return false
	}
	if rate >= 1.0 {
		return true
	}
	h := fnv32a(key)
	return float64(h%10000)/10000.0 < rate
}

func fnv32a(s string) uint32 {
	const (
		offset32 = 2166136261
		prime32  = 16777619
	)
	hash := uint32(offset32)
	for i := 0; i < len(s); i++ {
		hash ^= uint32(s[i])
		hash *= prime32
	}
	return hash
}

// maskSensitiveData masks sensitive values in SQL.
func (p *SQLLoggerPlugin) maskSensitiveData(sql string, args []any) string {
	if !p.config.MaskSensitiveData {
		return sql
	}
	// Mask the values following sensitive column names, not the column names
	// themselves (the previous implementation replaced columns with ***).
	return MaskSQL(sql, p.config.SensitiveColumns)
}

// maskArgs masks sensitive values in query arguments
func (p *SQLLoggerPlugin) maskArgs(args []any, sql string) []any {
	if !p.config.MaskSensitiveData {
		return args
	}

	masked := make([]any, len(args))
	copy(masked, args)

	// Extract potential column names from SQL for context-aware masking
	sensitiveCols := p.extractSensitiveColumns(sql)

	for i, arg := range masked {
		switch value := arg.(type) {
		case string:
			if looksSensitiveValue(value) || isSensitiveColumnArg(sensitiveCols, i, sql) {
				masked[i] = "***MASKED***"
			}
		case []byte:
			strVal := string(value)
			if looksSensitiveValue(strVal) || isSensitiveColumnArg(sensitiveCols, i, sql) {
				masked[i] = "***MASKED***"
			}
		}
	}
	return masked
}

// extractSensitiveColumns extracts column names that appear in the SQL
// This is a simple heuristic - in practice you'd want a proper SQL parser
func (p *SQLLoggerPlugin) extractSensitiveColumns(sql string) map[string]bool {
	sensitiveCols := make(map[string]bool)
	lowerSQL := strings.ToLower(sql)
	
	for _, col := range p.config.SensitiveColumns {
		lowerCol := strings.ToLower(col)
		// Check if column appears in SQL (simple substring match)
		if strings.Contains(lowerSQL, lowerCol) {
			sensitiveCols[lowerCol] = true
		}
	}
	return sensitiveCols
}

// isSensitiveColumnArg checks if an arg at position i might correspond to a sensitive column
// This is a heuristic based on the position of the column in the SQL
func isSensitiveColumnArg(sensitiveCols map[string]bool, argIndex int, sql string) bool {
	if len(sensitiveCols) == 0 {
		return false
	}
	
	// Count placeholders ($1, $2, etc. or ?) before each sensitive column
	// This is a simplified approach - in reality you'd need a proper SQL parser
	lowerSQL := strings.ToLower(sql)
	
	for col := range sensitiveCols {
		// Find column position in SQL
		colPos := strings.Index(lowerSQL, col)
		if colPos == -1 {
			continue
		}
		// Count placeholders before this column
		prefix := lowerSQL[:colPos]
		count := strings.Count(prefix, "$") + strings.Count(prefix, "?")
		if count-1 == argIndex {
			return true
		}
	}
	return false
}

var sensitiveValuePatterns = []*regexp.Regexp{
	regexp.MustCompile(`[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}`), // email
	regexp.MustCompile(`\b\d{3}-\d{2}-\d{4}\b`),                            // SSN
	regexp.MustCompile(`\b(?:\d[ -]?){12,18}\b`),                           // card/long digit runs
	regexp.MustCompile(`\b[A-Za-z0-9_-]{32,}\b`),                           // tokens/hex/base64
	regexp.MustCompile(`\bBearer\s+[A-Za-z0-9\-._~+/]+=*`),                 // Bearer tokens
}

// looksSensitiveValue reports whether a value looks like it should be redacted.
func looksSensitiveValue(s string) bool {
	for _, pattern := range sensitiveValuePatterns {
		if pattern.MatchString(s) {
			return true
		}
	}
	return looksLikeToken(s)
}

// looksLikeToken checks if a string looks like a token/secret
func looksLikeToken(s string) bool {
	// JWT has 3 parts separated by .
	parts := strings.Split(s, ".")
	if len(parts) == 3 {
		return true
	}
	// API keys often have prefixes
	if strings.HasPrefix(s, "sk_") || strings.HasPrefix(s, "pk_") || strings.HasPrefix(s, "Bearer ") {
		return true
	}
	// Long base64 strings
	if len(s) > 32 && isBase64(s) {
		return true
	}
	return false
}

func isBase64(s string) bool {
	// Simple check: only base64 chars
	matched, _ := regexp.MatchString(`^[A-Za-z0-9+/]+={0,2}$`, s)
	return matched
}

// Patcher creates a patched DB with SQL logging enabled
func (p *SQLLoggerPlugin) Patcher(db *gorm.DB) *gorm.DB {
	return db
}

// sensitiveDataMasker provides redaction for logging
type sensitiveDataMasker struct {
	columns []string
	pattern *regexp.Regexp
}

func newSensitiveDataMasker(columns []string) *sensitiveDataMasker {
	if len(columns) == 0 {
		return &sensitiveDataMasker{}
	}
	escaped := make([]string, len(columns))
	for i, col := range columns {
		escaped[i] = regexp.QuoteMeta(col)
	}
	pattern := `\b(` + strings.Join(escaped, "|") + `)\b\s*[=!<>]+\s*['\"]?[^'\"\\s,)]+`
	re := regexp.MustCompile("(?i)" + pattern)
	return &sensitiveDataMasker{columns: columns, pattern: re}
}

func (m *sensitiveDataMasker) Mask(sql string) string {
	if m.pattern == nil {
		return sql
	}
	return m.pattern.ReplaceAllStringFunc(sql, func(match string) string {
		// Find the operator and replace the value
		re := regexp.MustCompile(`(\b\w+\b\s*[=!<>]+\s*)(['\"]?)([^'"\s,)]+)`)
		return re.ReplaceAllString(match, "${1}${2}***MASKED***")
	})
}

// MaskSQL masks sensitive data in SQL string for logging
func MaskSQL(sql string, sensitiveColumns []string) string {
	masker := newSensitiveDataMasker(sensitiveColumns)
	return masker.Mask(sql)
}

// QueryPerformanceMonitor monitors query performance
type QueryPerformanceMonitor struct {
	plugin *SQLLoggerPlugin
}

func NewQueryPerformanceMonitor(plugin *SQLLoggerPlugin) *QueryPerformanceMonitor {
	return &QueryPerformanceMonitor{plugin: plugin}
}

// WrapQuery wraps a query function with performance monitoring
func (m *QueryPerformanceMonitor) WrapQuery(ctx context.Context, fn func(context.Context) error) error {
	start := time.Now()
	err := fn(ctx)
	duration := time.Since(start)

	// Record metrics if needed
	if duration > m.plugin.config.SlowQueryThreshold {
		// Log slow query using the new structured logging
		m.plugin.config.Logger.WarnContext(ctx, "slow_query_detected",
			"duration_ms", duration.Milliseconds(),
			"threshold_ms", m.plugin.config.SlowQueryThreshold.Milliseconds(),
			"severity", "warn",
		)
	}
	return err
}

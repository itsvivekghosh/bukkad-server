package logger

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"math/rand"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"runtime/debug"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/natefinch/lumberjack"
)

// =============================================================================
// Core Types and Configuration
// =============================================================================

// Level represents log severity level
type Level string

const (
	LevelTrace Level = "trace"
	LevelDebug Level = "debug"
	LevelInfo  Level = "info"
	LevelWarn  Level = "warn"
	LevelError Level = "error"
	LevelFatal Level = "fatal"
)

// String returns the string representation of the level
func (l Level) String() string {
	return string(l)
}

// Config holds logger configuration
type Config struct {
	Level       Level  `json:"level" mapstructure:"level"`
	Format      string `json:"format" mapstructure:"format"` // json, console
	Output      string `json:"output" mapstructure:"output"` // stdout, stderr, file
	ServiceName string `json:"service_name" mapstructure:"service_name"`
	ServerIP    string `json:"server_ip" mapstructure:"server_ip"`

	// File output configuration (used when Output=file)
	LogDir      string `json:"log_dir" mapstructure:"log_dir"`   // Log directory (default: /usr/local/bhukkad/logs)
	FilePath    string `json:"file_path" mapstructure:"file_path"` // Full path to log file (overrides LogDir+ServiceName)
	MaxSizeMB   int    `json:"max_size_mb" mapstructure:"max_size_mb"`   // Max size before rotation (fallback for lumberjack)
	MaxBackups  int    `json:"max_backups" mapstructure:"max_backups"`   // Max number of old log files
	MaxAgeDays  int    `json:"max_age_days" mapstructure:"max_age_days"` // Max age in days
	Compress    bool   `json:"compress" mapstructure:"compress"`         // Compress rotated files

	// Fallback sink configuration
	FallbackOutputs  []string `json:"fallback_outputs" mapstructure:"fallback_outputs"` // e.g., ["file", "stdout"]
	FallbackFilePath string   `json:"fallback_file_path" mapstructure:"fallback_file_path"`

	// Per-component log level configuration
	ComponentLevels map[string]Level `json:"component_levels" mapstructure:"component_levels"` // e.g., {"http": "debug", "db": "warn"}

	// PII masking configuration
	// MaskingDisabled is an explicit opt-out; MaskPII defaults to true when
	// not disabled so PII is masked by default.
	MaskingDisabled bool     `json:"masking_disabled" mapstructure:"masking_disabled"`
	MaskPII         bool     `json:"mask_pii" mapstructure:"mask_pii"`
	PIIFields       []string `json:"pii_fields" mapstructure:"pii_fields"`     // Custom PII field names
	PIIPatterns     []string `json:"pii_patterns" mapstructure:"pii_patterns"` // Custom regex patterns for PII

	// System state capture
	CaptureSystemState bool `json:"capture_system_state" mapstructure:"capture_system_state"`

	// Stack trace configuration
	StackTraceEnabled bool  `json:"stack_trace_enabled" mapstructure:"stack_trace_enabled"`
	StackTraceLevel   Level `json:"stack_trace_level" mapstructure:"stack_trace_level"` // Min level for stack traces

	// Database query logging
	IncludeQueryParams bool `json:"include_query_params" mapstructure:"include_query_params"`

	// Async logging configuration
	AsyncEnabled       bool `json:"async_enabled" mapstructure:"async_enabled"`
	AsyncBufferSize    int  `json:"async_buffer_size" mapstructure:"async_buffer_size"`       // Ring buffer size
	AsyncFlushInterval int  `json:"async_flush_interval" mapstructure:"async_flush_interval"` // Flush interval in ms
	AsyncDropOnFull    bool `json:"async_drop_on_full" mapstructure:"async_drop_on_full"`     // Drop logs when buffer full

	// Sampling configuration
	SamplingEnabled bool    `json:"sampling_enabled" mapstructure:"sampling_enabled"`
	SamplingRate    float64 `json:"sampling_rate" mapstructure:"sampling_rate"`   // 0.0 to 1.0
	SamplingLevel   Level   `json:"sampling_level" mapstructure:"sampling_level"` // Level to apply sampling to

	// Stack trace sampling configuration
	StackTraceSamplingRate float64 `json:"stack_trace_sampling_rate" mapstructure:"stack_trace_sampling_rate"` // 0.0 to 1.0, sample stack traces

	// Retention policy configuration
	RetentionPolicy RetentionPolicy `json:"retention_policy" mapstructure:"retention_policy"`
}

// RetentionPolicy defines the log retention policy
type RetentionPolicy struct {
	// Enabled enables the retention policy
	Enabled bool `json:"enabled" mapstructure:"enabled"`

	// MaxAgeDays is the maximum age of log files in days
	MaxAgeDays int `json:"max_age_days" mapstructure:"max_age_days"`

	// MaxSizeGB is the maximum total size of log files in GB
	MaxSizeGB int `json:"max_size_gb" mapstructure:"max_size_gb"`

	// MaxFiles is the maximum number of log files to keep
	MaxFiles int `json:"max_files" mapstructure:"max_files"`

	// CompressOldFiles compresses old log files
	CompressOldFiles bool `json:"compress_old_files" mapstructure:"compress_old_files"`

	// DeleteAfterDays deletes log files older than this many days
	DeleteAfterDays int `json:"delete_after_days" mapstructure:"delete_after_days"`

	// ArchiveBeforeDelete archives logs before deletion (optional)
	ArchiveBeforeDelete bool `json:"archive_before_delete" mapstructure:"archive_before_delete"`

	// ArchivePath is the path to archive logs before deletion
	ArchivePath string `json:"archive_path" mapstructure:"archive_path"`
}

// Logger wraps slog.Logger with additional context
type Logger struct {
	*slog.Logger
	config            Config
	mu                sync.RWMutex
	piiMasker         *PIIMasker
	asyncHandler      *asyncHandler      // For graceful shutdown
	retentionEnforcer *RetentionEnforcer // For log retention enforcement
}

// errorTrackingWriter wraps a writer to track errors
type errorTrackingWriter struct {
	Writer        io.Writer
	errorCallback func(error)
}

func (e *errorTrackingWriter) Write(p []byte) (n int, err error) {
	n, err = e.Writer.Write(p)
	if err != nil && e.errorCallback != nil {
		e.errorCallback(err)
	}
	return n, err
}

// fallbackWriter implements automatic failover between multiple writers
type fallbackWriter struct {
	writers       []io.Writer
	currentIndex  int
	mu            sync.RWMutex
	errorCallback func(error, int) // error, writer index
}

func newFallbackWriter(writers []io.Writer, errorCallback func(error, int)) *fallbackWriter {
	return &fallbackWriter{
		writers:       writers,
		currentIndex:  0,
		errorCallback: errorCallback,
	}
}

func (f *fallbackWriter) Write(p []byte) (n int, err error) {
	f.mu.RLock()
	currentIdx := f.currentIndex
	writers := f.writers
	f.mu.RUnlock()

	// Try current writer first
	if currentIdx < len(writers) {
		n, err = writers[currentIdx].Write(p)
		if err == nil {
			return n, nil
		}

		// Current writer failed, try next writers
		f.mu.Lock()
		// Check if another goroutine already advanced
		if f.currentIndex == currentIdx {
			// Try remaining writers
			for i := currentIdx + 1; i < len(writers); i++ {
				n, err = writers[i].Write(p)
				if err == nil {
					// Successfully wrote to fallback, update current index
					f.currentIndex = i
					if f.errorCallback != nil {
						f.errorCallback(fmt.Errorf("writer %d failed, failing over to writer %d: %w", currentIdx, i, err), currentIdx)
					}
					f.mu.Unlock()
					return n, nil
				}
			}
			// All writers failed
			f.mu.Unlock()
			if f.errorCallback != nil {
				f.errorCallback(fmt.Errorf("all %d writers failed, last error: %w", len(writers), err), currentIdx)
			}
			return 0, err
		}
		f.mu.Unlock()

		// Another goroutine advanced, retry with new current
		return f.Write(p)
	}

	// No writers available
	return 0, fmt.Errorf("no writers available")
}

// GetCurrentWriterIndex returns the index of the currently active writer
func (f *fallbackWriter) GetCurrentWriterIndex() int {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return f.currentIndex
}

// Context keys for structured logging
type (
	TraceIDKey               struct{}
	RequestIDKey             struct{}
	CorrelationIDKey         struct{}
	ServiceKey               struct{}
	OperationKey             struct{}
	ClientIPKey              struct{}
	ServerIPKey              struct{}
	NamespaceKey             struct{}
	UserIDKey                struct{}
	TenantIDKey              struct{}
	QueryMetricsKey          struct{}
	CodeLocationKey          struct{}
	ErrorContextKey          struct{} // For storing error context
	HTTPMonitoringKey        struct{} // For HTTP monitoring context
	DatabaseMonitoringKey    struct{} // For database monitoring context
	BusinessMonitoringKey    struct{} // For business monitoring context
	InfrastructureContextKey struct{} // For infrastructure context
	SessionIDKey             struct{} // For session ID
)

// QueryMetrics holds database query performance metrics
type QueryMetrics struct {
	QueryConnectTime float64 `json:"query_connect_time_ms"`
	QueryTotalTime   float64 `json:"query_total_time_ms"`
	MaskingTime      float64 `json:"masking_time_ms"`
	SQLHash          string  `json:"sql_hash"`
	Summary          string  `json:"summary"`
}

// CodeLocation holds source code location information
type CodeLocation struct {
	FileName     string `json:"file_name"`
	LineNumber   int    `json:"line_number"`
	FunctionName string `json:"function_name"`
}

// NetworkContext holds network-related metadata
type NetworkContext struct {
	ServerIP    string `json:"server_ip"`
	ClientIP    string `json:"client_ip"`
	Namespace   string `json:"namespace"`
	ServiceName string `json:"service_name"`
}

// SystemState captures runtime system information
type SystemState struct {
	Timestamp      string  `json:"timestamp"`
	Goroutines     int     `json:"goroutines"`
	MemoryAllocMB  float64 `json:"memory_alloc_mb"`
	MemoryTotalMB  float64 `json:"memory_total_mb"`
	MemorySysMB    float64 `json:"memory_sys_mb"`
	GCCycles       uint32  `json:"gc_cycles"`
	GCPauseTotalNS uint64  `json:"gc_pause_total_ns"`
	NumCPU         int     `json:"num_cpu"`
	GOMAXPROCS     int     `json:"gomaxprocs"`
}

// ErrorContext holds detailed error information for structured logging
type ErrorContext struct {
	Error          string         `json:"error"`
	ErrorType      string         `json:"error_type,omitempty"`
	StackTrace     string         `json:"stack_trace,omitempty"`
	InputParams    map[string]any `json:"input_params,omitempty"`
	SystemState    *SystemState   `json:"system_state,omitempty"`
	CodeLocation   *CodeLocation  `json:"code_location,omitempty"`
	Timestamp      string         `json:"timestamp"`
	RequestID      string         `json:"request_id,omitempty"`
	TraceID        string         `json:"trace_id,omitempty"`
	UserID         string         `json:"user_id,omitempty"`
	TenantID       string         `json:"tenant_id,omitempty"`
	Operation      string         `json:"operation,omitempty"`
	ErrorCode      string         `json:"error_code,omitempty"`
	ErrorCategory  string         `json:"error_category,omitempty"`
	RetryCount     int            `json:"retry_count,omitempty"`
	CircuitBreaker string         `json:"circuit_breaker,omitempty"`
}

// HTTPMonitoringContext holds HTTP-specific monitoring data
type HTTPMonitoringContext struct {
	// Request details
	HTTPVersion     string `json:"http_version,omitempty"`
	HTTPMethod      string `json:"http_method,omitempty"`
	HTTPPath        string `json:"http_path,omitempty"`
	HTTPRoute       string `json:"http_route,omitempty"`
	HTTPQueryParams string `json:"http_query_params,omitempty"`

	// Size metrics
	RequestSizeBytes  int64 `json:"request_size_bytes,omitempty"`
	ResponseSizeBytes int64 `json:"response_size_bytes,omitempty"`

	// Latency breakdown (ms)
	LatencyTotalMS    float64 `json:"latency_total_ms,omitempty"`
	LatencyDNSMS      float64 `json:"latency_dns_ms,omitempty"`
	LatencyConnectMS  float64 `json:"latency_connect_ms,omitempty"`
	LatencyTLSMS      float64 `json:"latency_tls_ms,omitempty"`
	LatencyTTFBMS     float64 `json:"latency_ttfb_ms,omitempty"`
	LatencyTransferMS float64 `json:"latency_transfer_ms,omitempty"`

	// Status
	StatusCode  int    `json:"status_code,omitempty"`
	StatusClass string `json:"status_class,omitempty"` // 2xx, 3xx, 4xx, 5xx
	StatusText  string `json:"status_text,omitempty"`

	// Cache
	CacheStatus string `json:"cache_status,omitempty"` // HIT, MISS, BYPASS, STALE
	CacheKey    string `json:"cache_key,omitempty"`

	// Upstream
	UpstreamService   string  `json:"upstream_service,omitempty"`
	UpstreamHost      string  `json:"upstream_host,omitempty"`
	UpstreamLatencyMS float64 `json:"upstream_latency_ms,omitempty"`
	UpstreamStatus    int     `json:"upstream_status,omitempty"`

	// Rate limiting
	RateLimitLimit     int `json:"rate_limit_limit,omitempty"`
	RateLimitRemaining int `json:"rate_limit_remaining,omitempty"`
	RateLimitResetSecs int `json:"rate_limit_reset_secs,omitempty"`

	// Client info
	UserAgent     string `json:"user_agent,omitempty"`
	Referer       string `json:"referer,omitempty"`
	ClientIP      string `json:"client_ip,omitempty"`
	ClientCountry string `json:"client_country,omitempty"`
	ClientRegion  string `json:"client_region,omitempty"`
	ClientASN     string `json:"client_asn,omitempty"`

	// Security
	TLSVersion string `json:"tls_version,omitempty"`
	TLSCipher  string `json:"tls_cipher,omitempty"`
	ClientCert bool   `json:"client_cert,omitempty"`
	AuthType   string `json:"auth_type,omitempty"` // bearer, basic, apikey, oauth, mtls
	AuthScopes string `json:"auth_scopes,omitempty"`

	// Protocol
	Protocol    string `json:"protocol,omitempty"`    // HTTP/1.1, HTTP/2, HTTP/3
	Compression string `json:"compression,omitempty"` // gzip, br, zstd
	KeepAlive   bool   `json:"keep_alive,omitempty"`
}

// DatabaseMonitoringContext holds database-specific monitoring data
type DatabaseMonitoringContext struct {
	// Query details
	QueryType    string `json:"query_type,omitempty"` // SELECT, INSERT, UPDATE, DELETE, DDL
	QueryHash    string `json:"query_hash,omitempty"`
	QuerySummary string `json:"query_summary,omitempty"`
	TableName    string `json:"table_name,omitempty"`
	SchemaName   string `json:"schema_name,omitempty"`

	// Performance (ms)
	LatencyTotalMS   float64 `json:"latency_total_ms,omitempty"`
	LatencyConnectMS float64 `json:"latency_connect_ms,omitempty"`
	LatencyQueueMS   float64 `json:"latency_queue_ms,omitempty"`
	LatencyExecuteMS float64 `json:"latency_execute_ms,omitempty"`
	LatencyFetchMS   float64 `json:"latency_fetch_ms,omitempty"`

	// Rows
	RowsAffected int64 `json:"rows_affected,omitempty"`
	RowsReturned int64 `json:"rows_returned,omitempty"`
	RowsExamined int64 `json:"rows_examined,omitempty"`
	RowsSent     int64 `json:"rows_sent,omitempty"`

	// Connection pool
	PoolTotal      int     `json:"pool_total,omitempty"`
	PoolIdle       int     `json:"pool_idle,omitempty"`
	PoolInUse      int     `json:"pool_in_use,omitempty"`
	PoolWaitCount  int64   `json:"pool_wait_count,omitempty"`
	PoolWaitTimeMS float64 `json:"pool_wait_time_ms,omitempty"`

	// Lock/Wait stats
	LockWaitCount  int64   `json:"lock_wait_count,omitempty"`
	LockWaitTimeMS float64 `json:"lock_wait_time_ms,omitempty"`
	DeadlockCount  int64   `json:"deadlock_count,omitempty"`

	// Query plan
	IndexUsed     bool   `json:"index_used,omitempty"`
	IndexName     string `json:"index_name,omitempty"`
	FullTableScan bool   `json:"full_table_scan,omitempty"`
	QueryPlanHash string `json:"query_plan_hash,omitempty"`

	// Transaction
	InTransaction        bool   `json:"in_transaction,omitempty"`
	TransactionIsolation string `json:"transaction_isolation,omitempty"`
	TransactionDepth     int    `json:"transaction_depth,omitempty"`

	// Errors
	ErrorCode    string `json:"error_code,omitempty"`
	ErrorMessage string `json:"error_message,omitempty"`
	RetryCount   int    `json:"retry_count,omitempty"`
}

// BusinessMonitoringContext holds business/application monitoring data
type BusinessMonitoringContext struct {
	// Event tracking
	EventType    string `json:"event_type,omitempty"`    // order_created, payment_processed, user_signup
	EventName    string `json:"event_name,omitempty"`    // Specific event name
	EventVersion string `json:"event_version,omitempty"` // Schema version
	EventSource  string `json:"event_source,omitempty"`  // api, webhook, cron, queue

	// Entity tracking
	EntityType    string `json:"entity_type,omitempty"`    // order, user, product, payment
	EntityID      string `json:"entity_id,omitempty"`      // Primary key
	EntityVersion int64  `json:"entity_version,omitempty"` // Optimistic lock version

	// User journey
	UserID     string `json:"user_id,omitempty"`
	SessionID  string `json:"session_id,omitempty"`
	CustomerID string `json:"customer_id,omitempty"`
	AccountID  string `json:"account_id,omitempty"`
	TenantID   string `json:"tenant_id,omitempty"`

	// Feature flags & experiments
	FeatureFlags  string `json:"feature_flags,omitempty"` // Comma-separated enabled flags
	ExperimentID  string `json:"experiment_id,omitempty"`
	ExperimentVar string `json:"experiment_variant,omitempty"`

	// Business metrics
	RevenueAmount   float64 `json:"revenue_amount,omitempty"`
	RevenueCurrency string  `json:"revenue_currency,omitempty"`
	OrderValue      float64 `json:"order_value,omitempty"`
	ItemCount       int     `json:"item_count,omitempty"`
	DiscountAmount  float64 `json:"discount_amount,omitempty"`
	CouponCode      string  `json:"coupon_code,omitempty"`

	// Funnel
	FunnelStage  string `json:"funnel_stage,omitempty"` // view, cart, checkout, purchase
	FunnelStep   int    `json:"funnel_step,omitempty"`
	PreviousStep string `json:"previous_step,omitempty"`
	NextStep     string `json:"next_step,omitempty"`

	// Channel/Source
	Channel     string `json:"channel,omitempty"` // web, mobile, api, partner
	Source      string `json:"source,omitempty"`  // organic, paid, referral, email
	CampaignID  string `json:"campaign_id,omitempty"`
	UTMSource   string `json:"utm_source,omitempty"`
	UTMMedium   string `json:"utm_medium,omitempty"`
	UTMCampaign string `json:"utm_campaign,omitempty"`
	UTMTerm     string `json:"utm_term,omitempty"`
	UTMContent  string `json:"utm_content,omitempty"`

	// Device/Platform
	DeviceType string `json:"device_type,omitempty"` // desktop, mobile, tablet, bot
	OS         string `json:"os,omitempty"`          // iOS, Android, Windows, Linux, macOS
	Browser    string `json:"browser,omitempty"`     // Chrome, Safari, Firefox, Edge
	AppVersion string `json:"app_version,omitempty"`
	SDKVersion string `json:"sdk_version,omitempty"`

	// Custom dimensions (JSON)
	CustomDimensions string `json:"custom_dimensions,omitempty"`
}

// InfrastructureContext holds infrastructure/container metadata
type InfrastructureContext struct {
	// Container
	ContainerID       string `json:"container_id,omitempty"`
	ContainerName     string `json:"container_name,omitempty"`
	ContainerImage    string `json:"container_image,omitempty"`
	ContainerImageTag string `json:"container_image_tag,omitempty"`

	// Kubernetes
	PodName        string `json:"pod_name,omitempty"`
	PodNamespace   string `json:"pod_namespace,omitempty"`
	PodUID         string `json:"pod_uid,omitempty"`
	PodIP          string `json:"pod_ip,omitempty"`
	NodeName       string `json:"node_name,omitempty"`
	NodePool       string `json:"node_pool,omitempty"`
	ClusterName    string `json:"cluster_name,omitempty"`
	DeploymentName string `json:"deployment_name,omitempty"`
	ReplicaSetName string `json:"replicaset_name,omitempty"`
	ServiceAccount string `json:"service_account,omitempty"`

	// Cloud
	CloudProvider    string `json:"cloud_provider,omitempty"` // aws, gcp, azure, onprem
	Region           string `json:"region,omitempty"`
	Zone             string `json:"zone,omitempty"`
	InstanceID       string `json:"instance_id,omitempty"`
	InstanceType     string `json:"instance_type,omitempty"`
	AvailabilityZone string `json:"availability_zone,omitempty"`

	// Process
	ProcessID         int    `json:"process_id,omitempty"`
	ProcessStartTime  string `json:"process_start_time,omitempty"`
	ProcessUptimeSecs int64  `json:"process_uptime_secs,omitempty"`

	// Runtime
	GoVersion   string `json:"go_version,omitempty"`
	RuntimeArch string `json:"runtime_arch,omitempty"`
	RuntimeOS   string `json:"runtime_os,omitempty"`
	NumCPU      int    `json:"num_cpu,omitempty"`
	GOMAXPROCS  int    `json:"gomaxprocs,omitempty"`

	// Build
	BuildVersion string `json:"build_version,omitempty"`
	BuildCommit  string `json:"build_commit,omitempty"`
	BuildBranch  string `json:"build_branch,omitempty"`
	BuildTime    string `json:"build_time,omitempty"`
	BuildTag     string `json:"build_tag,omitempty"`
}

// PIIMasker handles PII detection and masking
type PIIMasker struct {
	fields   map[string]bool
	patterns []*regexp.Regexp
	mu       sync.RWMutex
}

var (
	// Default PII field names
	defaultPIIFields = []string{
		"password", "secret", "token", "api_key", "access_token", "refresh_token",
		"authorization", "credit_card", "ssn", "cvv", "pin", "private_key",
		"email", "phone", "address", "name", "first_name", "last_name",
		"dob", "date_of_birth", "passport", "license", "iban", "swift",
	}

	// Default PII regex patterns
	defaultPIIPatterns = []string{
		`\b\d{4}[-\s]?\d{4}[-\s]?\d{4}[-\s]?\d{4}\b`,          // Credit card
		`\b\d{3}-\d{2}-\d{4}\b`,                               // SSN
		`\b[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Z|a-z]{2,}\b`, // Email
		`\b\d{10}\b`,                         // Phone (10 digits)
		`\b\d{3}-\d{3}-\d{4}\b`,              // Phone (XXX-XXX-XXXX)
		`\bBearer\s+[A-Za-z0-9\-._~+/]+=*\b`, // Bearer tokens
		`\b[A-Za-z0-9\-_]{20,}\b`,            // API keys (20+ chars)
	}
)

// =============================================================================
// PIIMasker Implementation
// =============================================================================

// NewPIIMasker creates a new PII masker with default and custom patterns
func NewPIIMasker(customFields, customPatterns []string) *PIIMasker {
	m := &PIIMasker{
		fields: make(map[string]bool),
	}

	// Add default fields
	for _, f := range defaultPIIFields {
		m.fields[strings.ToLower(f)] = true
	}

	// Add custom fields
	for _, f := range customFields {
		m.fields[strings.ToLower(f)] = true
	}

	// Compile default patterns
	for _, p := range defaultPIIPatterns {
		if re, err := regexp.Compile(p); err == nil {
			m.patterns = append(m.patterns, re)
		}
	}

	// Compile custom patterns
	for _, p := range customPatterns {
		if re, err := regexp.Compile(p); err == nil {
			m.patterns = append(m.patterns, re)
		}
	}

	return m
}

// MaskString masks PII in a string value
func (m *PIIMasker) MaskString(s string) string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := s
	for _, re := range m.patterns {
		result = re.ReplaceAllStringFunc(result, func(match string) string {
			return strings.Repeat("*", len(match))
		})
	}
	return result
}

// MaskMap masks PII in a map (used for request/response bodies)
func (m *PIIMasker) MaskMap(data map[string]any) map[string]any {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make(map[string]any, len(data))
	for k, v := range data {
		lowerKey := strings.ToLower(k)
		if m.fields[lowerKey] {
			result[k] = "***MASKED***"
		} else if str, ok := v.(string); ok {
			result[k] = m.MaskString(str)
		} else if nested, ok := v.(map[string]any); ok {
			result[k] = m.MaskMap(nested)
		} else if nested, ok := v.(map[string]string); ok {
			result[k] = maskStringMap(m, nested)
		} else if list, ok := v.([]any); ok {
			result[k] = m.MaskValue(list)
		} else if list, ok := v.([]string); ok {
			result[k] = maskStringList(m, list)
		} else {
			result[k] = v
		}
	}
	return result
}

func (m *PIIMasker) maskStringValue(key, value string) string {
	if m.fields[strings.ToLower(key)] {
		return "***MASKED***"
	}
	return m.MaskString(value)
}

func maskStringMap(m *PIIMasker, data map[string]string) map[string]string {
	result := make(map[string]string, len(data))
	for k, v := range data {
		result[k] = m.maskStringValue(k, v)
	}
	return result
}

func maskStringList(m *PIIMasker, values []string) []string {
	result := make([]string, len(values))
	for i, value := range values {
		result[i] = m.MaskString(value)
	}
	return result
}

// MaskValue masks PII in any value
func (m *PIIMasker) MaskValue(v any) any {
	switch val := v.(type) {
	case string:
		return m.MaskString(val)
	case map[string]any:
		return m.MaskMap(val)
	case map[string]string:
		return maskStringMap(m, val)
	case []any:
		result := make([]any, len(val))
		for i, item := range val {
			result[i] = m.MaskValue(item)
		}
		return result
	case []string:
		return maskStringList(m, val)
	case []map[string]string:
		result := make([]map[string]string, len(val))
		for i, item := range val {
			result[i] = maskStringMap(m, item)
		}
		return result
	default:
		return v
	}
}

// =============================================================================
// Logger Core Implementation
// =============================================================================

// defaultConfig returns default logger configuration
func defaultConfig() Config {
	hostname, _ := os.Hostname()
	serverIP := getServerIP()
	return Config{
		Level:              LevelInfo,
		Format:             "json",
		Output:             "stdout",
		ServiceName:        hostname,
		ServerIP:           serverIP,
		MaskPII:            true,
		PIIFields:          []string{},
		PIIPatterns:        []string{},
		CaptureSystemState: true,
		StackTraceEnabled:  true,
		StackTraceLevel:    LevelError,
		AsyncEnabled:       true,
		AsyncBufferSize:    10000,
		AsyncFlushInterval: 100,
		AsyncDropOnFull:    false,
		SamplingEnabled:    false,
		SamplingRate:       1.0,
		SamplingLevel:      LevelDebug,
		FallbackOutputs:    []string{"stdout"},
		ComponentLevels: map[string]Level{
			"http":  LevelInfo,
			"db":    LevelWarn,
			"biz":   LevelInfo,
			"cache": LevelDebug,
			"queue": LevelInfo,
			"auth":  LevelWarn,
			"ext":   LevelWarn,
		},
		StackTraceSamplingRate: 0.1, // 10% of errors get stack traces
		RetentionPolicy: RetentionPolicy{
			Enabled:             true,
			MaxAgeDays:          90,
			MaxSizeGB:           10,
			MaxFiles:            100,
			CompressOldFiles:    true,
			DeleteAfterDays:     90,
			ArchiveBeforeDelete: false,
			ArchivePath:         "",
		},
	}
}

// New creates a new enhanced logger with automatic metadata injection
func New(cfg Config) *Logger {
	// Merge with defaults
	def := defaultConfig()
	if cfg.Level == "" {
		cfg.Level = def.Level
	}
	if cfg.Format == "" {
		cfg.Format = def.Format
	}
	if cfg.Output == "" {
		cfg.Output = def.Output
	}
	if cfg.ServiceName == "" {
		cfg.ServiceName = def.ServiceName
	}
	if cfg.ServerIP == "" {
		cfg.ServerIP = def.ServerIP
	}
	if cfg.MaxSizeMB == 0 {
		cfg.MaxSizeMB = 100
	}
	if cfg.MaxBackups == 0 {
		cfg.MaxBackups = 10
	}
	if cfg.MaxAgeDays == 0 {
		cfg.MaxAgeDays = 30
	}
	if cfg.StackTraceLevel == "" {
		cfg.StackTraceLevel = LevelError
	}

	// PII masking is on unless explicitly disabled. The zero value of MaskPII
	// must not silently disable protection.
	if cfg.MaskingDisabled {
		cfg.MaskPII = false
	} else {
		cfg.MaskPII = true
	}

	// Create primary output
	primaryOutput := createOutput(cfg.Output, cfg)

	// Create fallback outputs
	var fallbackOutputs []io.Writer
	for _, fallbackType := range cfg.FallbackOutputs {
		if fallbackType != cfg.Output { // Don't duplicate primary
			fallbackOutputs = append(fallbackOutputs, createOutput(fallbackType, cfg))
		}
	}

	// Create fallback writer chain
	var output io.Writer
	if len(fallbackOutputs) > 0 {
		allWriters := append([]io.Writer{primaryOutput}, fallbackOutputs...)
		output = newFallbackWriter(allWriters, func(err error, writerIdx int) {
			fmt.Fprintf(os.Stderr, "LOGGER FALLBACK: writer %d failed, failing over: %v\n", writerIdx, err)
		})
	} else {
		output = primaryOutput
	}

	// Create PII masker if enabled
	var piiMasker *PIIMasker
	if cfg.MaskPII {
		piiMasker = NewPIIMasker(cfg.PIIFields, cfg.PIIPatterns)
	}

	// Create custom handler that injects metadata
	var asyncHdlr *asyncHandler
	handler := newEnhancedHandler(output, cfg, piiMasker)

	// If the handler is async, capture it for graceful shutdown
	if ah, ok := handler.(*asyncHandler); ok {
		asyncHdlr = ah
	} else if eh, ok := handler.(*enhancedHandler); ok {
		// Check if it's wrapped in async
		if ah, ok := eh.Handler.(*asyncHandler); ok {
			asyncHdlr = ah
		}
	}

	l := &Logger{
		Logger:       slog.New(handler),
		config:       cfg,
		piiMasker:    piiMasker,
		asyncHandler: asyncHdlr,
	}

	// Initialize system state cache for performance
	initSystemStateCache(10 * time.Second)

	// Initialize retention enforcer if policy is enabled
	if cfg.RetentionPolicy.Enabled {
		l.retentionEnforcer = NewRetentionEnforcer(l, cfg.RetentionPolicy, 24*time.Hour)
		l.retentionEnforcer.Start()
	}

	return l
}

// createOutput creates a single output writer based on type
func createOutput(outputType string, cfg Config) io.Writer {
	switch strings.ToLower(outputType) {
	case "stderr":
		return os.Stderr
	case "file":
		logDir := cfg.LogDir
		if logDir == "" {
			logDir = "/usr/local/bhukkad/logs"
		}
		filePath := cfg.FilePath
		if outputType != cfg.Output && cfg.FallbackFilePath != "" {
			filePath = cfg.FallbackFilePath
		}
		if filePath == "" {
			// Hourly rotated file: <service>_<DD-MM-YYYY-HH>.log
			hfw, err := NewHourlyFileWriter(logDir, cfg.ServiceName)
			if err != nil {
				fmt.Fprintf(os.Stderr, "LOGGER: failed to create hourly file writer: %v\n", err)
				return os.Stdout
			}
			return hfw
		}
		// Ensure directory exists
		os.MkdirAll(filepath.Dir(filePath), 0755)
		lumberjackLogger := &lumberjack.Logger{
			Filename:   filePath,
			MaxSize:    cfg.MaxSizeMB,
			MaxBackups: cfg.MaxBackups,
			MaxAge:     cfg.MaxAgeDays,
			Compress:   cfg.Compress,
		}
		// Wrap with error tracking for rotation failures
		return &errorTrackingWriter{
			Writer: lumberjackLogger,
			errorCallback: func(err error) {
				fmt.Fprintf(os.Stderr, "LOGGER ROTATION ERROR: %v\n", err)
			},
		}
	default:
		return os.Stdout
	}
}

// NewHourlyFileWriter creates a new hourly rotating file writer.
// File format: <service>_<DD-MM-YYYY-HH>.log
func NewHourlyFileWriter(dir, service string) (*hourlyFileWriter, error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}
	h := &hourlyFileWriter{
		dir:   dir,
		service: service,
	}
	if err := h.rotateFile(); err != nil {
		return nil, err
	}
	return h, nil
}

// hourlyFileWriter writes log entries to hourly rotated files.
// File format: <service>_<DD-MM-YYYY-HH>.log
type hourlyFileWriter struct {
	mu        sync.Mutex
	dir       string
	service   string
	file      *os.File
	currentHR string // current hour string "DD-MM-YYYY-HH"
}

func (h *hourlyFileWriter) rotateFile() error {
	now := time.Now()
	hourStr := now.Format("02-01-2006-15") // DD-MM-YYYY-HH
	filename := fmt.Sprintf("%s_%s.log", h.service, hourStr)
	filePath := filepath.Join(h.dir, filename)

	f, err := os.OpenFile(filePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}

	if h.file != nil {
		h.file.Close()
	}
	h.file = f
	h.currentHR = hourStr
	return nil
}

func (h *hourlyFileWriter) Write(p []byte) (int, error) {
	h.mu.Lock()
	defer h.mu.Unlock()

	// Check if we need to rotate (new hour)
	now := time.Now()
	hourStr := now.Format("02-01-2006-15")
	if hourStr != h.currentHR {
		if err := h.rotateFile(); err != nil {
			return 0, err
		}
	}

	return h.file.Write(p)
}

func (h *hourlyFileWriter) Close() error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.file != nil {
		return h.file.Close()
	}
	return nil
}

// enhancedHandler wraps slog.Handler to inject metadata automatically
type enhancedHandler struct {
	slog.Handler
	config    Config
	attrs     []slog.Attr
	piiMasker *PIIMasker
}

// Handle adds automatic metadata to log records
func (h *enhancedHandler) Handle(ctx context.Context, r slog.Record) error {
	// Check component-level log level
	component := h.getComponentFromContext(ctx)
	if !h.isLevelEnabledForComponent(r.Level, component) {
		return nil
	}

	// Panic recovery to prevent logger crashes from taking down the application
	defer func() {
		if rec := recover(); rec != nil {
			// Log the panic to stderr as a last resort
			fmt.Fprintf(os.Stderr, "LOGGER PANIC RECOVERED: %v\n%s\n", rec, debug.Stack())
		}
	}()

	// Add severity level (already done via ReplaceAttr, but keep for consistency)
	r.AddAttrs(slog.String("severity", r.Level.String()))

	// Add service name (namespace) - format: com.bhukkad.<service-name>.service
	namespace := fmt.Sprintf("com.bhukkad.%s.service", h.config.ServiceName)
	r.AddAttrs(slog.String("namespace", namespace))
	r.AddAttrs(slog.String("service_name", h.config.ServiceName))

	// Add server IP
	r.AddAttrs(slog.String("server_ip", h.config.ServerIP))

	// Add client IP from context
	if clientIP := getClientIP(ctx); clientIP != "" {
		r.AddAttrs(slog.String("client_ip", clientIP))
	}

	// Add code location (file, line, function) - capture caller
	if pc := r.PC; pc != 0 {
		frames := runtime.CallersFrames([]uintptr{pc})
		frame, _ := frames.Next()
		if frame.File != "" {
			// Clean up file path to be relative
			file := frame.File
			if idx := strings.Index(file, "bhukkad/"); idx >= 0 {
				file = file[idx:]
			}
			r.AddAttrs(slog.String("file_name", file))
			r.AddAttrs(slog.Int("line_number", frame.Line))
			r.AddAttrs(slog.String("function_name", frame.Function))
		}
	}

	// Add trace/request/correlation IDs from context
	if traceID := GetTraceID(ctx); traceID != "" {
		r.AddAttrs(slog.String("trace_id", traceID))
	}
	if requestID := GetRequestID(ctx); requestID != "" {
		r.AddAttrs(slog.String("request_id", requestID))
	}
	if correlationID := GetCorrelationID(ctx); correlationID != "" {
		r.AddAttrs(slog.String("correlation_id", correlationID))
	}
	if service := GetService(ctx); service != "" {
		r.AddAttrs(slog.String("service", service))
	}
	if operation := GetOperation(ctx); operation != "" {
		r.AddAttrs(slog.String("operation", operation))
	}
	if userID := GetUserID(ctx); userID != "" {
		r.AddAttrs(slog.String("user_id", userID))
	}
	if tenantID := GetTenantID(ctx); tenantID != "" {
		r.AddAttrs(slog.String("tenant_id", tenantID))
	}

	// Add query metrics from context
	if qm := getQueryMetrics(ctx); qm != nil {
		r.AddAttrs(slog.Float64("query_connect_time_ms", qm.QueryConnectTime))
		r.AddAttrs(slog.Float64("query_total_time_ms", qm.QueryTotalTime))
		r.AddAttrs(slog.Float64("masking_time_ms", qm.MaskingTime))
		if qm.SQLHash != "" {
			r.AddAttrs(slog.String("sql_hash", qm.SQLHash))
		}
		if qm.Summary != "" {
			r.AddAttrs(slog.String("summary", qm.Summary))
		}
	}

	// Add HTTP monitoring context
	if hm := GetHTTPMonitoring(ctx); hm != nil {
		if hm.HTTPVersion != "" {
			r.AddAttrs(slog.String("http_version", hm.HTTPVersion))
		}
		if hm.HTTPMethod != "" {
			r.AddAttrs(slog.String("http_method", hm.HTTPMethod))
		}
		if hm.HTTPPath != "" {
			r.AddAttrs(slog.String("http_path", hm.HTTPPath))
		}
		if hm.HTTPRoute != "" {
			r.AddAttrs(slog.String("http_route", hm.HTTPRoute))
		}
		if hm.StatusCode != 0 {
			r.AddAttrs(slog.Int("http_status_code", hm.StatusCode))
			r.AddAttrs(slog.String("http_status_class", hm.StatusClass))
		}
		if hm.LatencyTotalMS > 0 {
			r.AddAttrs(slog.Float64("http_latency_total_ms", hm.LatencyTotalMS))
		}
		if hm.LatencyDNSMS > 0 {
			r.AddAttrs(slog.Float64("http_latency_dns_ms", hm.LatencyDNSMS))
		}
		if hm.LatencyConnectMS > 0 {
			r.AddAttrs(slog.Float64("http_latency_connect_ms", hm.LatencyConnectMS))
		}
		if hm.LatencyTLSMS > 0 {
			r.AddAttrs(slog.Float64("http_latency_tls_ms", hm.LatencyTLSMS))
		}
		if hm.LatencyTTFBMS > 0 {
			r.AddAttrs(slog.Float64("http_latency_ttfb_ms", hm.LatencyTTFBMS))
		}
		if hm.CacheStatus != "" {
			r.AddAttrs(slog.String("http_cache_status", hm.CacheStatus))
		}
		if hm.UpstreamService != "" {
			r.AddAttrs(slog.String("http_upstream_service", hm.UpstreamService))
		}
		if hm.UpstreamLatencyMS > 0 {
			r.AddAttrs(slog.Float64("http_upstream_latency_ms", hm.UpstreamLatencyMS))
		}
		if hm.AuthType != "" {
			r.AddAttrs(slog.String("http_auth_type", hm.AuthType))
		}
		if hm.Protocol != "" {
			r.AddAttrs(slog.String("http_protocol", hm.Protocol))
		}
		if hm.RequestSizeBytes > 0 {
			r.AddAttrs(slog.Int64("http_request_size_bytes", hm.RequestSizeBytes))
		}
		if hm.ResponseSizeBytes > 0 {
			r.AddAttrs(slog.Int64("http_response_size_bytes", hm.ResponseSizeBytes))
		}
		if hm.TLSVersion != "" {
			r.AddAttrs(slog.String("http_tls_version", hm.TLSVersion))
		}
	}

	// Add Database monitoring context
	if dm := GetDatabaseMonitoring(ctx); dm != nil {
		if dm.QueryType != "" {
			r.AddAttrs(slog.String("db_query_type", dm.QueryType))
		}
		if dm.QueryHash != "" {
			r.AddAttrs(slog.String("db_query_hash", dm.QueryHash))
		}
		if dm.TableName != "" {
			r.AddAttrs(slog.String("db_table", dm.TableName))
		}
		if dm.SchemaName != "" {
			r.AddAttrs(slog.String("db_schema", dm.SchemaName))
		}
		if dm.LatencyTotalMS > 0 {
			r.AddAttrs(slog.Float64("db_latency_total_ms", dm.LatencyTotalMS))
		}
		if dm.LatencyConnectMS > 0 {
			r.AddAttrs(slog.Float64("db_latency_connect_ms", dm.LatencyConnectMS))
		}
		if dm.LatencyExecuteMS > 0 {
			r.AddAttrs(slog.Float64("db_latency_execute_ms", dm.LatencyExecuteMS))
		}
		if dm.LatencyFetchMS > 0 {
			r.AddAttrs(slog.Float64("db_latency_fetch_ms", dm.LatencyFetchMS))
		}
		if dm.RowsAffected > 0 {
			r.AddAttrs(slog.Int64("db_rows_affected", dm.RowsAffected))
		}
		if dm.RowsReturned > 0 {
			r.AddAttrs(slog.Int64("db_rows_returned", dm.RowsReturned))
		}
		if dm.RowsExamined > 0 {
			r.AddAttrs(slog.Int64("db_rows_examined", dm.RowsExamined))
		}
		if dm.PoolTotal > 0 {
			r.AddAttrs(slog.Int("db_pool_total", dm.PoolTotal))
		}
		if dm.PoolIdle > 0 {
			r.AddAttrs(slog.Int("db_pool_idle", dm.PoolIdle))
		}
		if dm.PoolInUse > 0 {
			r.AddAttrs(slog.Int("db_pool_in_use", dm.PoolInUse))
		}
		if dm.IndexUsed {
			r.AddAttrs(slog.Bool("db_index_used", true))
			if dm.IndexName != "" {
				r.AddAttrs(slog.String("db_index_name", dm.IndexName))
			}
		}
		if dm.FullTableScan {
			r.AddAttrs(slog.Bool("db_full_table_scan", true))
		}
		if dm.InTransaction {
			r.AddAttrs(slog.Bool("db_in_transaction", true))
		}
		if dm.ErrorCode != "" {
			r.AddAttrs(slog.String("db_error_code", dm.ErrorCode))
		}
		if dm.RetryCount > 0 {
			r.AddAttrs(slog.Int("db_retry_count", dm.RetryCount))
		}
	}

	// Add Business monitoring context
	if bm := GetBusinessMonitoring(ctx); bm != nil {
		if bm.EventType != "" {
			r.AddAttrs(slog.String("biz_event_type", bm.EventType))
		}
		if bm.EventName != "" {
			r.AddAttrs(slog.String("biz_event_name", bm.EventName))
		}
		if bm.EntityType != "" {
			r.AddAttrs(slog.String("biz_entity_type", bm.EntityType))
		}
		if bm.EntityID != "" {
			r.AddAttrs(slog.String("biz_entity_id", bm.EntityID))
		}
		if bm.UserID != "" {
			r.AddAttrs(slog.String("biz_user_id", bm.UserID))
		}
		if bm.SessionID != "" {
			r.AddAttrs(slog.String("biz_session_id", bm.SessionID))
		}
		if bm.CustomerID != "" {
			r.AddAttrs(slog.String("biz_customer_id", bm.CustomerID))
		}
		if bm.TenantID != "" {
			r.AddAttrs(slog.String("biz_tenant_id", bm.TenantID))
		}
		if bm.ExperimentID != "" {
			r.AddAttrs(slog.String("biz_experiment_id", bm.ExperimentID))
		}
		if bm.ExperimentVar != "" {
			r.AddAttrs(slog.String("biz_experiment_variant", bm.ExperimentVar))
		}
		if bm.RevenueAmount > 0 {
			r.AddAttrs(slog.Float64("biz_revenue_amount", bm.RevenueAmount))
		}
		if bm.RevenueCurrency != "" {
			r.AddAttrs(slog.String("biz_revenue_currency", bm.RevenueCurrency))
		}
		if bm.OrderValue > 0 {
			r.AddAttrs(slog.Float64("biz_order_value", bm.OrderValue))
		}
		if bm.ItemCount > 0 {
			r.AddAttrs(slog.Int("biz_item_count", bm.ItemCount))
		}
		if bm.FunnelStage != "" {
			r.AddAttrs(slog.String("biz_funnel_stage", bm.FunnelStage))
		}
		if bm.Channel != "" {
			r.AddAttrs(slog.String("biz_channel", bm.Channel))
		}
		if bm.Source != "" {
			r.AddAttrs(slog.String("biz_source", bm.Source))
		}
		if bm.CampaignID != "" {
			r.AddAttrs(slog.String("biz_campaign_id", bm.CampaignID))
		}
		if bm.DeviceType != "" {
			r.AddAttrs(slog.String("biz_device_type", bm.DeviceType))
		}
		if bm.OS != "" {
			r.AddAttrs(slog.String("biz_os", bm.OS))
		}
		if bm.Browser != "" {
			r.AddAttrs(slog.String("biz_browser", bm.Browser))
		}
		if bm.AppVersion != "" {
			r.AddAttrs(slog.String("biz_app_version", bm.AppVersion))
		}
	}

	// Add Infrastructure context
	if ic := GetInfrastructureContext(ctx); ic != nil {
		if ic.ContainerID != "" {
			r.AddAttrs(slog.String("infra_container_id", ic.ContainerID))
		}
		if ic.PodName != "" {
			r.AddAttrs(slog.String("infra_pod_name", ic.PodName))
		}
		if ic.PodNamespace != "" {
			r.AddAttrs(slog.String("infra_pod_namespace", ic.PodNamespace))
		}
		if ic.NodeName != "" {
			r.AddAttrs(slog.String("infra_node_name", ic.NodeName))
		}
		if ic.ClusterName != "" {
			r.AddAttrs(slog.String("infra_cluster_name", ic.ClusterName))
		}
		if ic.DeploymentName != "" {
			r.AddAttrs(slog.String("infra_deployment", ic.DeploymentName))
		}
		if ic.CloudProvider != "" {
			r.AddAttrs(slog.String("infra_cloud_provider", ic.CloudProvider))
		}
		if ic.Region != "" {
			r.AddAttrs(slog.String("infra_region", ic.Region))
		}
		if ic.Zone != "" {
			r.AddAttrs(slog.String("infra_zone", ic.Zone))
		}
		if ic.InstanceID != "" {
			r.AddAttrs(slog.String("infra_instance_id", ic.InstanceID))
		}
		if ic.InstanceType != "" {
			r.AddAttrs(slog.String("infra_instance_type", ic.InstanceType))
		}
		if ic.ProcessID > 0 {
			r.AddAttrs(slog.Int("infra_pid", ic.ProcessID))
		}
		if ic.GoVersion != "" {
			r.AddAttrs(slog.String("infra_go_version", ic.GoVersion))
		}
		if ic.BuildVersion != "" {
			r.AddAttrs(slog.String("infra_build_version", ic.BuildVersion))
		}
		if ic.BuildCommit != "" {
			r.AddAttrs(slog.String("infra_build_commit", ic.BuildCommit))
		}
	}

	// Capture system state for error/fatal levels
	if h.config.CaptureSystemState && (r.Level >= slog.LevelError) {
		if sysState := captureSystemState(); sysState != nil {
			r.AddAttrs(slog.Any("system_state", sysState))
		}
	}

	// Add any static attributes
	for _, attr := range h.attrs {
		r.AddAttrs(attr)
	}

	// Rebuild the record with masked attributes and message. Adding masked
	// duplicates alongside the originals would leak data and can panic when
	// comparing uncomparable map/slice values, so replace the record wholesale.
	if h.piiMasker != nil {
		out := &slog.Record{
			Time:    r.Time,
			Message: h.piiMasker.MaskString(r.Message),
			PC:      r.PC,
		}
		r.Attrs(func(a slog.Attr) bool {
			out.AddAttrs(h.maskAttr(a))
			return true
		})
		r = *out
	}

	return h.Handler.Handle(ctx, r)
}

// safeLogFields are attributes that must not be PII-masked.
var safeLogFields = map[string]bool{
	"timestamp": true, "severity": true,
	"trace_id": true, "request_id": true, "correlation_id": true,
	"service": true, "operation": true, "user_id": true, "tenant_id": true,
	"client_ip": true, "server_ip": true, "namespace": true, "service_name": true,
	"file_name": true, "function_name": true, "level": true,
}

// maskAttr returns a copy of attr with PII masked when needed.
func (h *enhancedHandler) maskAttr(a slog.Attr) slog.Attr {
	if h.piiMasker == nil {
		return a
	}
	switch a.Value.Kind() {
	case slog.KindString:
		if safeLogFields[a.Key] {
			return a
		}
		return slog.String(a.Key, h.piiMasker.MaskString(a.Value.String()))
	case slog.KindAny:
		switch value := a.Value.Any().(type) {
		case string:
			if safeLogFields[a.Key] {
				return a
			}
			return slog.Any(a.Key, h.piiMasker.MaskString(value))
		case map[string]any, map[string]string, []any, []string, []map[string]string:
			return slog.Any(a.Key, h.piiMasker.MaskValue(value))
		}
	}
	return a
}

// WithAttrs returns a new handler with additional attributes
func (h *enhancedHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	newAttrs := make([]slog.Attr, len(h.attrs)+len(attrs))
	copy(newAttrs, h.attrs)
	copy(newAttrs[len(h.attrs):], attrs)
	return &enhancedHandler{
		Handler:   h.Handler.WithAttrs(attrs),
		config:    h.config,
		attrs:     newAttrs,
		piiMasker: h.piiMasker,
	}
}

// WithGroup returns a new handler with a group
func (h *enhancedHandler) WithGroup(name string) slog.Handler {
	return &enhancedHandler{
		Handler:   h.Handler.WithGroup(name),
		config:    h.config,
		attrs:     h.attrs,
		piiMasker: h.piiMasker,
	}
}

// getComponentFromContext extracts the component from context or log attributes
func (h *enhancedHandler) getComponentFromContext(ctx context.Context) string {
	// Check for explicit component in context
	if v := ctx.Value(componentKey{}); v != nil {
		if s, ok := v.(string); ok {
			return s
		}
	}

	// Infer from operation
	if op := GetOperation(ctx); op != "" {
		if strings.HasPrefix(op, "http_") || strings.Contains(op, "HTTP") {
			return "http"
		}
		if strings.HasPrefix(op, "db_") || strings.Contains(op, "database") || strings.Contains(op, "query") {
			return "db"
		}
		if strings.HasPrefix(op, "biz_") || strings.Contains(op, "business") || strings.Contains(op, "order") || strings.Contains(op, "payment") {
			return "biz"
		}
		if strings.Contains(op, "cache") || strings.Contains(op, "redis") {
			return "cache"
		}
		if strings.Contains(op, "queue") || strings.Contains(op, "kafka") || strings.Contains(op, "message") {
			return "queue"
		}
		if strings.Contains(op, "auth") || strings.Contains(op, "login") || strings.Contains(op, "token") {
			return "auth"
		}
		if strings.Contains(op, "external") || strings.Contains(op, "outbound") || strings.Contains(op, "api_client") {
			return "ext"
		}
	}

	// Default to general
	return "general"
}

// isLevelEnabledForComponent checks if the log level is enabled for the given component
func (h *enhancedHandler) isLevelEnabledForComponent(level slog.Level, component string) bool {
	// Get component-specific level
	componentLevel, ok := h.config.ComponentLevels[component]
	if !ok {
		componentLevel = h.config.Level // Fall back to global level
	}

	// Convert component level to slog.Level
	componentSlogLevel := slogLevel(componentLevel)

	return level >= componentSlogLevel
}

// componentKey is used to store component in context
type componentKey struct{}

// SetComponent stores component in context
func SetComponent(ctx context.Context, component string) context.Context {
	return context.WithValue(ctx, componentKey{}, component)
}

// GetComponent retrieves component from context
func GetComponent(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if v := ctx.Value(componentKey{}); v != nil {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

// =============================================================================
// Async Handler Implementation
// =============================================================================

// logEntry represents a buffered log entry together with the handler that
// should render it. Derived loggers (With/WithGroup) carry different
// attributes, so each entry records its handler.
type logEntry struct {
	record  slog.Record
	ctx     context.Context
	handler *enhancedHandler
}

// asyncState owns the shared buffer, flusher, and sampler. Derived handlers
// share this state so entries written through any logger.With/WithGroup child
// are flushed by the same background flusher.
type asyncState struct {
	mu           sync.Mutex
	cond         *sync.Cond
	buffer       []logEntry
	head         int
	size         int
	capacity     int
	flusherDone  chan struct{}
	dropOnFull   bool
	sampler      *AdaptiveSampler
	shutdownOnce sync.Once
	wg           sync.WaitGroup

	flushCount     int64
	droppedLogs    int64
	maxBufferUsage int
}

// asyncHandler wraps an enhancedHandler with async buffering. All handlers
// derived from it share the underlying asyncState.
type asyncHandler struct {
	*enhancedHandler
	state *asyncState
}

// newAsyncHandler creates a new async handler with a buffered flusher.
func newAsyncHandler(baseHandler *enhancedHandler, cfg Config) *asyncHandler {
	bufSize := cfg.AsyncBufferSize
	if bufSize <= 0 {
		bufSize = 10000
	}
	flushInterval := cfg.AsyncFlushInterval
	if flushInterval <= 0 {
		flushInterval = 100
	}

	state := &asyncState{
		// The slice length equals capacity; size tracks the number of valid
		// entries in the ring.
		buffer:      make([]logEntry, bufSize),
		capacity:    bufSize,
		flusherDone: make(chan struct{}),
		dropOnFull:  cfg.AsyncDropOnFull,
		sampler:     NewAdaptiveSampler(cfg.SamplingRate),
	}
	state.cond = sync.NewCond(&state.mu)

	a := &asyncHandler{enhancedHandler: baseHandler, state: state}
	state.wg.Add(1)
	go a.flusher(flushInterval)
	return a
}

// flusher runs in background and flushes the buffer periodically.
func (a *asyncHandler) flusher(intervalMs int) {
	defer a.state.wg.Done()
	ticker := time.NewTicker(time.Duration(intervalMs) * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			a.flush()
		case <-a.state.flusherDone:
			// Final flush on shutdown
			a.flush()
			return
		}
	}
}

// flush drains the shared buffer and writes every entry through its handler.
func (a *asyncHandler) flush() {
	state := a.state
	state.mu.Lock()
	if state.size == 0 {
		state.mu.Unlock()
		return
	}
	if state.size > state.maxBufferUsage {
		state.maxBufferUsage = state.size
	}
	entries := make([]logEntry, state.size)
	for i := 0; i < state.size; i++ {
		idx := (state.head + i) % state.capacity
		entries[i] = state.buffer[idx]
		// Release references in the ring buffer.
		state.buffer[idx] = logEntry{}
	}
	state.size = 0
	state.head = 0
	state.mu.Unlock()

	atomic.AddInt64(&state.flushCount, 1)

	for _, entry := range entries {
		handler := entry.handler
		if handler == nil {
			handler = a.enhancedHandler
		}
		_ = handler.Handle(entry.ctx, entry.record)
	}
}

// Handle adds the log entry to the shared buffer (non-blocking).
func (a *asyncHandler) Handle(ctx context.Context, r slog.Record) error {
	state := a.state
	// Apply sampling if enabled
	if a.config.SamplingEnabled && a.shouldDrop(r.Level, r.Message) {
		return nil
	}

	// Check if we should capture stack trace for this level (with sampling)
	if a.config.StackTraceEnabled && r.Level >= slogLevel(a.config.StackTraceLevel) {
		// Apply stack trace sampling to reduce overhead
		if a.config.StackTraceSamplingRate > 0 && a.config.StackTraceSamplingRate < 1.0 {
			if rand.Float64() > a.config.StackTraceSamplingRate {
				// Skip stack trace for this sample
			} else {
				r.AddAttrs(slog.String("stack_trace", string(debug.Stack())))
			}
		} else {
			r.AddAttrs(slog.String("stack_trace", string(debug.Stack())))
		}
	}

	// Clone record for async processing
	cloned := r.Clone()

	state.mu.Lock()
	defer state.mu.Unlock()

	// Track max buffer usage
	if state.size > state.maxBufferUsage {
		state.maxBufferUsage = state.size
	}

	// Check if buffer is full
	if state.size == state.capacity {
		if state.dropOnFull {
			// Drop the oldest entry.
			state.buffer[state.head] = logEntry{}
			state.head = (state.head + 1) % state.capacity
			state.size--
			atomic.AddInt64(&state.droppedLogs, 1)
		} else {
			// Drop the new entry; logging must never block the caller.
			atomic.AddInt64(&state.droppedLogs, 1)
			return nil
		}
	}

	idx := (state.head + state.size) % state.capacity
	state.buffer[idx] = logEntry{
		record:  cloned,
		ctx:     ctx,
		handler: a.enhancedHandler,
	}
	state.size++
	state.cond.Signal()
	return nil
}

// shouldDrop reports whether a log entry should be suppressed by sampling.
// Records above the sampling level (e.g. ERROR when sampling DEBUG) are never
// suppressed, but they still feed the sampler so error-rate feedback stays
// accurate.
func (a *asyncHandler) shouldDrop(level slog.Level, message string) bool {
	state := a.state
	if !a.config.SamplingEnabled {
		return false
	}
	if level > slogLevel(a.config.SamplingLevel) {
		state.sampler.ShouldSample(message, level >= slog.LevelError)
		return false
	}
	if a.config.SamplingRate >= 1.0 {
		return false
	}
	if a.config.SamplingRate <= 0 {
		return true
	}
	return !state.sampler.ShouldSample(message, level >= slog.LevelError)
}

// WithAttrs returns a new async handler with additional attributes. The child
// shares the parent's buffer/flusher/sampler so its entries are flushed.
func (a *asyncHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	base, ok := a.enhancedHandler.WithAttrs(attrs).(*enhancedHandler)
	if !ok {
		return a
	}
	return &asyncHandler{enhancedHandler: base, state: a.state}
}

// WithGroup returns a new async handler with a group. The child shares the
// parent's buffer/flusher/sampler so its entries are flushed.
func (a *asyncHandler) WithGroup(name string) slog.Handler {
	base, ok := a.enhancedHandler.WithGroup(name).(*enhancedHandler)
	if !ok {
		return a
	}
	return &asyncHandler{enhancedHandler: base, state: a.state}
}

// Shutdown gracefully shuts down the async handler and flushes all buffered
// entries, including those written through derived loggers.
func (a *asyncHandler) Shutdown() {
	state := a.state
	state.shutdownOnce.Do(func() {
		close(state.flusherDone)
		state.wg.Wait()
	})
}

// GetBufferMetrics returns current buffer metrics for health checks
func (a *asyncHandler) GetBufferMetrics() (currentUsage int, maxUsage int, flushCount int64, droppedLogs int64, capacity int) {
	state := a.state
	state.mu.Lock()
	currentUsage = state.size
	capacity = state.capacity
	maxUsage = state.maxBufferUsage
	state.mu.Unlock()
	flushCount = atomic.LoadInt64(&state.flushCount)
	droppedLogs = atomic.LoadInt64(&state.droppedLogs)
	return
}

// newEnhancedHandler creates a new enhanced handler (sync or async)
func newEnhancedHandler(output io.Writer, cfg Config, piiMasker *PIIMasker) slog.Handler {
	var baseHandler slog.Handler
	opts := &slog.HandlerOptions{
		Level:     slogLevel(cfg.Level),
		AddSource: true, // Enable source code location capture
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			// Custom time format to ISO 8601
			if a.Key == slog.TimeKey {
				if t, ok := a.Value.Any().(time.Time); ok {
					return slog.String("timestamp", t.UTC().Format(time.RFC3339Nano))
				}
			}
			// Rename level to severity for consistency
			if a.Key == slog.LevelKey {
				return slog.String("severity", a.Value.String())
			}
			return a
		},
	}
	if strings.EqualFold(cfg.Format, "console") {
		baseHandler = slog.NewTextHandler(output, opts)
	} else {
		baseHandler = slog.NewJSONHandler(output, opts)
	}

	enhanced := &enhancedHandler{
		Handler:   baseHandler,
		config:    cfg,
		piiMasker: piiMasker,
	}

	// Wrap with async handler if enabled
	if cfg.AsyncEnabled {
		return newAsyncHandler(enhanced, cfg)
	}

	return enhanced
}

// =============================================================================

// slogLevel converts our Level to slog.Level
func slogLevel(level Level) slog.Level {
	switch level {
	case LevelTrace:
		return slog.LevelDebug - 4 // TRACE is below DEBUG
	case LevelDebug:
		return slog.LevelDebug
	case LevelWarn:
		return slog.LevelWarn
	case LevelError:
		return slog.LevelError
	case LevelFatal:
		return slog.LevelError + 1 // Custom level above error
	default:
		return slog.LevelInfo
	}
}

// =============================================================================
// Helper Functions
// =============================================================================

// getServerIP attempts to determine the server's IP address
func getServerIP() string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return "unknown"
	}
	for _, addr := range addrs {
		if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
			if ipnet.IP.To4() != nil {
				return ipnet.IP.String()
			}
		}
	}
	return "unknown"
}

// getClientIP extracts client IP from context
func getClientIP(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if v := ctx.Value(ClientIPKey{}); v != nil {
		if ip, ok := v.(string); ok {
			return ip
		}
	}
	return ""
}

// SetClientIP stores client IP in context
func SetClientIP(ctx context.Context, clientIP string) context.Context {
	return context.WithValue(ctx, ClientIPKey{}, clientIP)
}

// getQueryMetrics extracts query metrics from context
func getQueryMetrics(ctx context.Context) *QueryMetrics {
	if ctx == nil {
		return nil
	}
	if v := ctx.Value(QueryMetricsKey{}); v != nil {
		if qm, ok := v.(*QueryMetrics); ok {
			return qm
		}
	}
	return nil
}

// SetQueryMetrics stores query metrics in context
func SetQueryMetrics(ctx context.Context, qm *QueryMetrics) context.Context {
	return context.WithValue(ctx, QueryMetricsKey{}, qm)
}

// SetTraceID stores trace ID in context
func SetTraceID(ctx context.Context, traceID string) context.Context {
	return context.WithValue(ctx, TraceIDKey{}, traceID)
}

// GetTraceID retrieves trace ID from context
func GetTraceID(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if v := ctx.Value(TraceIDKey{}); v != nil {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

// SetRequestID stores request ID in context
func SetRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, RequestIDKey{}, requestID)
}

// GetRequestID retrieves request ID from context
func GetRequestID(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if v := ctx.Value(RequestIDKey{}); v != nil {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

// SetCorrelationID stores correlation ID in context
func SetCorrelationID(ctx context.Context, correlationID string) context.Context {
	return context.WithValue(ctx, CorrelationIDKey{}, correlationID)
}

// GetCorrelationID retrieves correlation ID from context
func GetCorrelationID(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if v := ctx.Value(CorrelationIDKey{}); v != nil {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

// SetService stores service name in context
func SetService(ctx context.Context, service string) context.Context {
	return context.WithValue(ctx, ServiceKey{}, service)
}

// GetService retrieves service name from context
func GetService(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if v := ctx.Value(ServiceKey{}); v != nil {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

// SetOperation stores operation name in context
func SetOperation(ctx context.Context, operation string) context.Context {
	return context.WithValue(ctx, OperationKey{}, operation)
}

// GetOperation retrieves operation name from context
func GetOperation(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if v := ctx.Value(OperationKey{}); v != nil {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

// SetUserID stores user ID in context
func SetUserID(ctx context.Context, userID string) context.Context {
	return context.WithValue(ctx, UserIDKey{}, userID)
}

// GetUserID retrieves user ID from context
func GetUserID(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if v := ctx.Value(UserIDKey{}); v != nil {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

// SetTenantID stores tenant ID in context
func SetTenantID(ctx context.Context, tenantID string) context.Context {
	return context.WithValue(ctx, TenantIDKey{}, tenantID)
}

// GetTenantID retrieves tenant ID from context
func GetTenantID(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if v := ctx.Value(TenantIDKey{}); v != nil {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

// GetSessionID retrieves session ID from context
func GetSessionID(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if v := ctx.Value(SessionIDKey{}); v != nil {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

// SetSessionID stores session ID in context
func SetSessionID(ctx context.Context, sessionID string) context.Context {
	return context.WithValue(ctx, SessionIDKey{}, sessionID)
}

// SetErrorContext stores error context in context
func SetErrorContext(ctx context.Context, ec *ErrorContext) context.Context {
	return context.WithValue(ctx, ErrorContextKey{}, ec)
}

// GetErrorContext retrieves error context from context
func GetErrorContext(ctx context.Context) *ErrorContext {
	if ctx == nil {
		return nil
	}
	if v := ctx.Value(ErrorContextKey{}); v != nil {
		if ec, ok := v.(*ErrorContext); ok {
			return ec
		}
	}
	return nil
}

// HTTP Monitoring Context
func SetHTTPMonitoring(ctx context.Context, hm *HTTPMonitoringContext) context.Context {
	return context.WithValue(ctx, HTTPMonitoringKey{}, hm)
}

func GetHTTPMonitoring(ctx context.Context) *HTTPMonitoringContext {
	if ctx == nil {
		return nil
	}
	if v := ctx.Value(HTTPMonitoringKey{}); v != nil {
		if hm, ok := v.(*HTTPMonitoringContext); ok {
			return hm
		}
	}
	return nil
}

// Database Monitoring Context
func SetDatabaseMonitoring(ctx context.Context, dm *DatabaseMonitoringContext) context.Context {
	return context.WithValue(ctx, DatabaseMonitoringKey{}, dm)
}

func GetDatabaseMonitoring(ctx context.Context) *DatabaseMonitoringContext {
	if ctx == nil {
		return nil
	}
	if v := ctx.Value(DatabaseMonitoringKey{}); v != nil {
		if dm, ok := v.(*DatabaseMonitoringContext); ok {
			return dm
		}
	}
	return nil
}

// Business Monitoring Context
func SetBusinessMonitoring(ctx context.Context, bm *BusinessMonitoringContext) context.Context {
	return context.WithValue(ctx, BusinessMonitoringKey{}, bm)
}

func GetBusinessMonitoring(ctx context.Context) *BusinessMonitoringContext {
	if ctx == nil {
		return nil
	}
	if v := ctx.Value(BusinessMonitoringKey{}); v != nil {
		if bm, ok := v.(*BusinessMonitoringContext); ok {
			return bm
		}
	}
	return nil
}

// Infrastructure Context
func SetInfrastructureContext(ctx context.Context, ic *InfrastructureContext) context.Context {
	return context.WithValue(ctx, InfrastructureContextKey{}, ic)
}

func GetInfrastructureContext(ctx context.Context) *InfrastructureContext {
	if ctx == nil {
		return nil
	}
	if v := ctx.Value(InfrastructureContextKey{}); v != nil {
		if ic, ok := v.(*InfrastructureContext); ok {
			return ic
		}
	}
	return nil
}

// =============================================================================
// Logger Methods
// =============================================================================

// FromContext creates a logger enriched with context values
func FromContext(ctx context.Context, base *Logger) *Logger {
	if ctx == nil || base == nil {
		return base
	}

	args := make([]any, 0, 16)

	if traceID := GetTraceID(ctx); traceID != "" {
		args = append(args, "trace_id", traceID)
	}
	if requestID := GetRequestID(ctx); requestID != "" {
		args = append(args, "request_id", requestID)
	}
	if correlationID := GetCorrelationID(ctx); correlationID != "" {
		args = append(args, "correlation_id", correlationID)
	}
	if service := GetService(ctx); service != "" {
		args = append(args, "service", service)
	}
	if operation := GetOperation(ctx); operation != "" {
		args = append(args, "operation", operation)
	}
	if userID := GetUserID(ctx); userID != "" {
		args = append(args, "user_id", userID)
	}
	if tenantID := GetTenantID(ctx); tenantID != "" {
		args = append(args, "tenant_id", tenantID)
	}
	if clientIP := getClientIP(ctx); clientIP != "" {
		args = append(args, "client_ip", clientIP)
	}

	if len(args) == 0 {
		return base
	}

	return base.With(args...)
}

// With adds key-value pairs to the logger
func (l *Logger) With(args ...any) *Logger {
	attrs := toSlogAttrs(args...)
	return &Logger{Logger: slog.New(l.Handler().WithAttrs(attrs)), config: l.config, piiMasker: l.piiMasker}
}

// TraceContext logs at trace level with context
func (l *Logger) TraceContext(ctx context.Context, msg string, args ...any) {
	l.LogAttrs(ctx, slog.LevelDebug-4, msg, toSlogAttrs(args...)...)
}

// InfoContext logs at info level with context
func (l *Logger) InfoContext(ctx context.Context, msg string, args ...any) {
	l.LogAttrs(ctx, slog.LevelInfo, msg, toSlogAttrs(args...)...)
}

// DebugContext logs at debug level with context
func (l *Logger) DebugContext(ctx context.Context, msg string, args ...any) {
	l.LogAttrs(ctx, slog.LevelDebug, msg, toSlogAttrs(args...)...)
}

// WarnContext logs at warn level with context
func (l *Logger) WarnContext(ctx context.Context, msg string, args ...any) {
	l.LogAttrs(ctx, slog.LevelWarn, msg, toSlogAttrs(args...)...)
}

// ErrorContext logs at error level with context
func (l *Logger) ErrorContext(ctx context.Context, msg string, args ...any) {
	l.LogAttrs(ctx, slog.LevelError, msg, toSlogAttrs(args...)...)
}

// FatalContext logs at fatal level with context and exits
func (l *Logger) FatalContext(ctx context.Context, msg string, args ...any) {
	l.LogAttrs(ctx, slog.LevelError+1, msg, toSlogAttrs(args...)...)
	l.flush()
	os.Exit(1)
}

// toSlogAttrs converts variadic args to slog.Attr slice
func toSlogAttrs(args ...any) []slog.Attr {
	attrs := make([]slog.Attr, 0, len(args)/2)
	for i := 0; i < len(args); i += 2 {
		if i+1 < len(args) {
			key, _ := args[i].(string)
			attrs = append(attrs, slog.Any(key, args[i+1]))
		}
	}
	return attrs
}

// WithQueryMetrics returns a logger with query metrics attached
func (l *Logger) WithQueryMetrics(qm *QueryMetrics) *Logger {
	return &Logger{
		Logger: slog.New(l.Handler().WithAttrs([]slog.Attr{
			slog.Float64("query_connect_time_ms", qm.QueryConnectTime),
			slog.Float64("query_total_time_ms", qm.QueryTotalTime),
			slog.Float64("masking_time_ms", qm.MaskingTime),
			slog.String("sql_hash", qm.SQLHash),
			slog.String("summary", qm.Summary),
		})),
		config:    l.config,
		piiMasker: l.piiMasker,
	}
}

// NetworkContext returns the current network context from the logger
func (l *Logger) NetworkContext() NetworkContext {
	return NetworkContext{
		ServerIP:    l.config.ServerIP,
		ServiceName: l.config.ServiceName,
		Namespace:   l.config.ServiceName,
	}
}

// =============================================================================
// Structured Error Logging
// =============================================================================

// Error logs an error with full context including stack trace, input params, and system state
func (l *Logger) Error(ctx context.Context, msg string, err error, inputParams map[string]any, extraArgs ...any) {
	ec := l.buildErrorContext(ctx, err, inputParams)

	args := toSlogAttrs(extraArgs...)
	args = append(args, slog.Any("error_context", ec))

	l.LogAttrs(ctx, slog.LevelError, msg, args...)
}

// Fatal logs a fatal error and exits
func (l *Logger) Fatal(ctx context.Context, msg string, err error, inputParams map[string]any, extraArgs ...any) {
	ec := l.buildErrorContext(ctx, err, inputParams)

	args := toSlogAttrs(extraArgs...)
	args = append(args, slog.Any("error_context", ec))

	l.LogAttrs(ctx, slog.LevelError+1, msg, args...)
	l.flush()
	os.Exit(1)
}

// ErrorWithStack logs an error with automatic stack trace capture
func (l *Logger) ErrorWithStack(ctx context.Context, msg string, err error, extraArgs ...any) {
	ec := &ErrorContext{
		Error:      err.Error(),
		ErrorType:  fmt.Sprintf("%T", err),
		StackTrace: string(debug.Stack()),
		Timestamp:  time.Now().UTC().Format(time.RFC3339Nano),
		RequestID:  GetRequestID(ctx),
		TraceID:    GetTraceID(ctx),
		UserID:     GetUserID(ctx),
		TenantID:   GetTenantID(ctx),
		Operation:  GetOperation(ctx),
	}

	// Capture code location
	if pc, file, line, ok := runtime.Caller(1); ok {
		ec.CodeLocation = &CodeLocation{
			FileName:     file,
			LineNumber:   line,
			FunctionName: runtime.FuncForPC(pc).Name(),
		}
	}

	// Capture system state
	if l.config.CaptureSystemState {
		ec.SystemState = captureSystemState()
	}

	args := toSlogAttrs(extraArgs...)
	args = append(args, slog.Any("error_context", ec))

	l.LogAttrs(ctx, slog.LevelError, msg, args...)
}

// buildErrorContext creates a comprehensive error context
func (l *Logger) buildErrorContext(ctx context.Context, err error, inputParams map[string]any) *ErrorContext {
	ec := &ErrorContext{
		Error:       err.Error(),
		ErrorType:   fmt.Sprintf("%T", err),
		Timestamp:   time.Now().UTC().Format(time.RFC3339Nano),
		RequestID:   GetRequestID(ctx),
		TraceID:     GetTraceID(ctx),
		UserID:      GetUserID(ctx),
		TenantID:    GetTenantID(ctx),
		Operation:   GetOperation(ctx),
		InputParams: l.maskInputParams(inputParams),
	}

	// Capture stack trace if enabled
	if l.config.StackTraceEnabled && l.shouldCaptureStackTrace() {
		ec.StackTrace = string(debug.Stack())
	}

	// Capture code location
	if pc, file, line, ok := runtime.Caller(2); ok {
		ec.CodeLocation = &CodeLocation{
			FileName:     file,
			LineNumber:   line,
			FunctionName: runtime.FuncForPC(pc).Name(),
		}
	}

	// Capture system state
	if l.config.CaptureSystemState {
		ec.SystemState = captureSystemState()
	}

	return ec
}

// shouldCaptureStackTrace determines if stack trace should be captured based on level
func (l *Logger) shouldCaptureStackTrace() bool {
	currentLevel := l.config.Level
	stackLevel := l.config.StackTraceLevel

	levelOrder := map[Level]int{
		LevelDebug: 0,
		LevelInfo:  1,
		LevelWarn:  2,
		LevelError: 3,
		LevelFatal: 4,
	}

	return levelOrder[currentLevel] >= levelOrder[stackLevel]
}

// maskInputParams masks sensitive data in input parameters
func (l *Logger) maskInputParams(params map[string]any) map[string]any {
	if params == nil {
		return nil
	}
	if l.piiMasker != nil {
		return l.piiMasker.MaskMap(params)
	}
	return params
}

// =============================================================================
// Convenience Methods for Common Patterns
// =============================================================================

// LogHTTPRequest logs an HTTP request with standard fields
func (l *Logger) LogHTTPRequest(ctx context.Context, method, path, route string, statusCode int, latency time.Duration, extraArgs ...any) {
	attrs := toSlogAttrs(extraArgs...)
	attrs = append(attrs,
		slog.String("http_method", method),
		slog.String("http_path", path),
		slog.String("http_route", route),
		slog.Int("http_status_code", statusCode),
		slog.Int64("http_latency_ms", latency.Milliseconds()),
		slog.Int64("http_latency_ns", latency.Nanoseconds()),
	)

	level := slog.LevelInfo
	if statusCode >= 500 {
		level = slog.LevelError
	} else if statusCode >= 400 {
		level = slog.LevelWarn
	}

	l.LogAttrs(ctx, level, "http_request", attrs...)
}

// LogDatabaseQuery logs a database query with performance metrics
func (l *Logger) LogDatabaseQuery(ctx context.Context, queryType, table, sql string, args []any, duration time.Duration, rowsAffected int64, err error) {
	qm := &QueryMetrics{
		QueryTotalTime: duration.Seconds() * 1000,
		SQLHash:        ComputeSQLHash(sql),
		Summary:        FormatQuerySummary(sql, args),
	}

	ctx = SetQueryMetrics(ctx, qm)

	attrs := []slog.Attr{
		slog.String("db_query_type", queryType),
		slog.String("db_table", table),
		slog.String("db_sql_hash", qm.SQLHash),
		slog.String("db_summary", qm.Summary),
		slog.Float64("db_duration_ms", qm.QueryTotalTime),
		slog.Int64("db_rows_affected", rowsAffected),
	}

	if l.config.IncludeQueryParams && len(args) > 0 {
		attrs = append(attrs, slog.Any("db_params", l.maskInputParams(paramsToMap(args))))
	}

	if err != nil {
		attrs = append(attrs, slog.String("error", err.Error()))
		l.LogAttrs(ctx, slog.LevelError, "database_query_failed", attrs...)
	} else if duration > 100*time.Millisecond {
		l.LogAttrs(ctx, slog.LevelWarn, "slow_database_query", attrs...)
	} else {
		l.LogAttrs(ctx, slog.LevelDebug, "database_query_executed", attrs...)
	}
}

// LogBusinessEvent logs a business/domain event
func (l *Logger) LogBusinessEvent(ctx context.Context, eventType, entityType, entityID string, extraArgs ...any) {
	attrs := toSlogAttrs(extraArgs...)
	attrs = append(attrs,
		slog.String("event_type", eventType),
		slog.String("entity_type", entityType),
		slog.String("entity_id", entityID),
		slog.String("event_timestamp", time.Now().UTC().Format(time.RFC3339Nano)),
	)
	l.LogAttrs(ctx, slog.LevelInfo, "business_event", attrs...)
}

// LogSecurityEvent logs a security-related event
func (l *Logger) LogSecurityEvent(ctx context.Context, eventType, severity string, extraArgs ...any) {
	attrs := toSlogAttrs(extraArgs...)
	attrs = append(attrs,
		slog.String("security_event_type", eventType),
		slog.String("security_severity", severity),
		slog.String("security_timestamp", time.Now().UTC().Format(time.RFC3339Nano)),
		slog.String("client_ip", getClientIP(ctx)),
		slog.String("user_id", GetUserID(ctx)),
	)

	level := slog.LevelWarn
	if severity == "critical" || severity == "high" {
		level = slog.LevelError
	}

	l.LogAttrs(ctx, level, "security_event", attrs...)
}

// attrsToArgs converts []slog.Attr to variadic args for LogAttrs
func attrsToArgs(attrs []slog.Attr) []any {
	args := make([]any, 0, len(attrs)*2)
	for _, attr := range attrs {
		args = append(args, attr.Key, attr.Value.Any())
	}
	return args
}

// =============================================================================
// Utility Functions
// =============================================================================

// FormatQuerySummary creates a concise summary of a SQL query
func FormatQuerySummary(sql string, args []any) string {
	sql = strings.TrimSpace(sql)
	if len(sql) > 200 {
		sql = sql[:200] + "..."
	}
	sql = strings.ReplaceAll(sql, "\n", " ")
	sql = strings.Join(strings.Fields(sql), " ")

	if len(args) > 0 {
		return fmt.Sprintf("%s [params: %d]", sql, len(args))
	}
	return sql
}

// ComputeSQLHash computes a hash of the SQL query for deduplication
func ComputeSQLHash(sql string) string {
	h := fnv32a(sql)
	return fmt.Sprintf("%08x", h)
}

// fnv32a implements FNV-1a 32-bit hash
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

// paramsToMap converts variadic args to map for logging
func paramsToMap(args []any) map[string]any {
	result := make(map[string]any)
	for i, arg := range args {
		result[fmt.Sprintf("param_%d", i)] = arg
	}
	return result
}

// captureSystemState captures current system runtime state
// Uses cached value updated periodically to avoid overhead on every error log
func captureSystemState() *SystemState {
	// Return cached system state if available
	if cached := getCachedSystemState(); cached != nil {
		return cached
	}

	// Fallback to direct capture if cache not initialized
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	return &SystemState{
		Timestamp:      time.Now().UTC().Format(time.RFC3339Nano),
		Goroutines:     runtime.NumGoroutine(),
		MemoryAllocMB:  float64(m.Alloc) / 1024 / 1024,
		MemoryTotalMB:  float64(m.TotalAlloc) / 1024 / 1024,
		MemorySysMB:    float64(m.Sys) / 1024 / 1024,
		GCCycles:       m.NumGC,
		GCPauseTotalNS: m.PauseTotalNs,
		NumCPU:         runtime.NumCPU(),
		GOMAXPROCS:     runtime.GOMAXPROCS(0),
	}
}

// SystemStateCache holds cached system state with periodic updates
var (
	systemStateCache    *SystemState
	systemStateCacheMu  sync.RWMutex
	systemStateUpdater  *time.Ticker
	systemStateStopChan chan struct{}
)

// initSystemStateCache initializes the system state cache with periodic updates
func initSystemStateCache(updateInterval time.Duration) {
	if updateInterval <= 0 {
		updateInterval = 10 * time.Second // Default 10 second updates
	}

	// Initialize cache immediately
	updateSystemStateCache()

	// Start background updater
	systemStateStopChan = make(chan struct{})
	systemStateUpdater = time.NewTicker(updateInterval)
	go func() {
		for {
			select {
			case <-systemStateUpdater.C:
				updateSystemStateCache()
			case <-systemStateStopChan:
				return
			}
		}
	}()
}

// updateSystemStateCache updates the cached system state
func updateSystemStateCache() {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	newState := &SystemState{
		Timestamp:      time.Now().UTC().Format(time.RFC3339Nano),
		Goroutines:     runtime.NumGoroutine(),
		MemoryAllocMB:  float64(m.Alloc) / 1024 / 1024,
		MemoryTotalMB:  float64(m.TotalAlloc) / 1024 / 1024,
		MemorySysMB:    float64(m.Sys) / 1024 / 1024,
		GCCycles:       m.NumGC,
		GCPauseTotalNS: m.PauseTotalNs,
		NumCPU:         runtime.NumCPU(),
		GOMAXPROCS:     runtime.GOMAXPROCS(0),
	}

	systemStateCacheMu.Lock()
	systemStateCache = newState
	systemStateCacheMu.Unlock()
}

// getCachedSystemState returns the cached system state
func getCachedSystemState() *SystemState {
	systemStateCacheMu.RLock()
	defer systemStateCacheMu.RUnlock()
	return systemStateCache
}

// stopSystemStateCache stops the system state cache updater
func stopSystemStateCache() {
	if systemStateUpdater != nil {
		systemStateUpdater.Stop()
	}
	if systemStateStopChan != nil {
		close(systemStateStopChan)
	}
}

// GetConfig returns the logger configuration
func (l *Logger) GetConfig() Config {
	return l.config
}

// GetPIIMasker returns the PII masker for external use
func (l *Logger) GetPIIMasker() *PIIMasker {
	return l.piiMasker
}

// GetRetentionEnforcer returns the retention enforcer for external use
func (l *Logger) GetRetentionEnforcer() *RetentionEnforcer {
	return l.retentionEnforcer
}

// Shutdown gracefully shuts down the logger (flushes async buffer)
func (l *Logger) Shutdown() error {
	if l.asyncHandler != nil {
		l.asyncHandler.Shutdown()
	}
	if l.retentionEnforcer != nil {
		l.retentionEnforcer.Stop()
	}
	return nil
}

// flush writes any buffered log entries synchronously. It is used before
// fatal exits so the final entry is not lost by os.Exit.
func (l *Logger) flush() {
	if l.asyncHandler != nil {
		l.asyncHandler.flush()
	}
}

// Standard log level methods for convenience
func (l *Logger) Info(msg string, args ...any) {
	l.InfoContext(context.Background(), msg, args...)
}

func (l *Logger) Debug(msg string, args ...any) {
	l.DebugContext(context.Background(), msg, args...)
}

func (l *Logger) Warn(msg string, args ...any) {
	l.WarnContext(context.Background(), msg, args...)
}

func (l *Logger) ErrorSimple(msg string, args ...any) {
	l.ErrorContext(context.Background(), msg, args...)
}

func (l *Logger) FatalSimple(msg string, args ...any) {
	l.FatalContext(context.Background(), msg, args...)
}

// LoggerFromContext is an alias for FromContext for backward compatibility
func LoggerFromContext(ctx context.Context, base *Logger) *Logger {
	return FromContext(ctx, base)
}

// =============================================================================
// JSON Marshaling Support for ErrorContext
// =============================================================================

// MarshalJSON implements custom JSON marshaling for ErrorContext
func (ec *ErrorContext) MarshalJSON() ([]byte, error) {
	type Alias ErrorContext
	return json.Marshal(&struct {
		*Alias
		StackTrace string `json:"stack_trace,omitempty"`
	}{
		Alias:      (*Alias)(ec),
		StackTrace: ec.StackTrace,
	})
}

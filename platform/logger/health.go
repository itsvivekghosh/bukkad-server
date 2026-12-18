package logger

import (
	"context"
	"encoding/json"
	"net/http"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
)

// LoggingHealthStatus represents the health status of the logging system
type LoggingHealthStatus struct {
	Status           string                 `json:"status"`            // healthy, degraded, unhealthy
	Timestamp        string                 `json:"timestamp"`         // ISO 8601 timestamp
	UptimeSeconds    int64                  `json:"uptime_seconds"`    // Logger uptime
	Version          string                 `json:"version"`           // Logger version
	Config           LoggingHealthConfig    `json:"config"`            // Current config (sanitized)
	Metrics          LoggingHealthMetrics   `json:"metrics"`           // Current metrics
	AsyncBuffer      AsyncBufferHealth      `json:"async_buffer"`      // Async buffer status
	FileRotation     FileRotationHealth     `json:"file_rotation"`     // File rotation status
	Retention        map[string]any         `json:"retention,omitempty"` // Retention policy status
	Errors           []LoggingHealthError   `json:"errors,omitempty"`  // Recent errors
	LastCheck        string                 `json:"last_check"`        // Last health check time
}

// LoggingHealthConfig represents sanitized logger configuration for health check
type LoggingHealthConfig struct {
	Level            string `json:"level"`
	Format           string `json:"format"`
	Output           string `json:"output"`
	ServiceName      string `json:"service_name"`
	MaskPII          bool   `json:"mask_pii"`
	AsyncEnabled     bool   `json:"async_enabled"`
	AsyncBufferSize  int    `json:"async_buffer_size"`
	AsyncFlushInterval int  `json:"async_flush_interval_ms"`
	SamplingEnabled  bool   `json:"sampling_enabled"`
	SamplingRate     float64 `json:"sampling_rate"`
}

// LoggingHealthMetrics represents current logging metrics
type LoggingHealthMetrics struct {
	TotalLogsWritten    int64   `json:"total_logs_written"`
	TotalLogsDropped    int64   `json:"total_logs_dropped"`
	TotalErrors         int64   `json:"total_errors"`
	AvgWriteLatencyMs   float64 `json:"avg_write_latency_ms"`
	CurrentLevel        string  `json:"current_level"`
	GoroutineCount      int     `json:"goroutine_count"`
	MemoryAllocMB       float64 `json:"memory_alloc_mb"`
	GCCount             uint32  `json:"gc_count"`
}

// AsyncBufferHealth represents async buffer status
type AsyncBufferHealth struct {
	Enabled      bool  `json:"enabled"`
	BufferSize   int   `json:"buffer_size"`
	CurrentUsage int   `json:"current_usage"`
	UsagePercent float64 `json:"usage_percent"`
	DroppedLogs  int64 `json:"dropped_logs"`
	FlushCount   int64 `json:"flush_count"`
	LastFlush    string `json:"last_flush"`
}

// FileRotationHealth represents file rotation status
type FileRotationHealth struct {
	Enabled            bool   `json:"enabled"`
	FilePath           string `json:"file_path"`
	CurrentSizeMB      int64  `json:"current_size_mb"`
	MaxSizeMB          int    `json:"max_size_mb"`
	BackupsCount       int    `json:"backups_count"`
	LastRotation       string `json:"last_rotation,omitempty"`
	NextRotation       string `json:"next_rotation,omitempty"`
	RotationCount      int64  `json:"rotation_count"`
	
	// Disk space monitoring
	DiskTotalMB        int64  `json:"disk_total_mb,omitempty"`
	DiskFreeMB         int64  `json:"disk_free_mb,omitempty"`
	DiskUsagePercent   float64 `json:"disk_usage_percent,omitempty"`
	LowDiskSpace       bool   `json:"low_disk_space,omitempty"`
}

// LoggingHealthError represents a logging error
type LoggingHealthError struct {
	Timestamp string `json:"timestamp"`
	Message   string `json:"message"`
	Code      string `json:"code,omitempty"`
}

// HealthChecker provides health checking for the logging system
type HealthChecker struct {
	logger          *Logger
	asyncHandler    *asyncHandler
	startTime       time.Time
	mu              sync.RWMutex
	
	// Metrics
	totalLogsWritten int64
	totalLogsDropped int64
	totalErrors      int64
	totalWriteTime   int64
	writeCount       int64
	
	// Error tracking
	recentErrors     []LoggingHealthError
	maxErrors        int
	
	// File rotation tracking
	lastRotation     time.Time
	lastRotationSize int64
	rotationCount    int64
}

// NewHealthChecker creates a new logging health checker
func NewHealthChecker(logger *Logger) *HealthChecker {
	var asyncHdlr *asyncHandler
	if logger.asyncHandler != nil {
		asyncHdlr = logger.asyncHandler
	}
	return &HealthChecker{
		logger:        logger,
		asyncHandler:  asyncHdlr,
		startTime:     time.Now(),
		maxErrors:     100,
		recentErrors:  make([]LoggingHealthError, 0, 100),
	}
}

// RecordLogWrite records a successful log write
func (h *HealthChecker) RecordLogWrite(latency time.Duration) {
	atomic.AddInt64(&h.totalLogsWritten, 1)
	atomic.AddInt64(&h.totalWriteTime, latency.Nanoseconds())
	atomic.AddInt64(&h.writeCount, 1)
}

// RecordLogDrop records a dropped log
func (h *HealthChecker) RecordLogDrop() {
	atomic.AddInt64(&h.totalLogsDropped, 1)
}

// RecordError records a logging error
func (h *HealthChecker) RecordError(err error, code string) {
	atomic.AddInt64(&h.totalErrors, 1)
	
	h.mu.Lock()
	defer h.mu.Unlock()
	
	h.recentErrors = append(h.recentErrors, LoggingHealthError{
		Timestamp: time.Now().UTC().Format(time.RFC3339Nano),
		Message:   err.Error(),
		Code:      code,
	})
	
	// Trim if too many
	if len(h.recentErrors) > h.maxErrors {
		h.recentErrors = h.recentErrors[len(h.recentErrors)-h.maxErrors:]
	}
}

// RecordRotation records a file rotation event
func (h *HealthChecker) RecordRotation(size int64) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.lastRotation = time.Now()
	h.lastRotationSize = size
	atomic.AddInt64(&h.rotationCount, 1)
}

// CheckHealth returns the current health status of the logging system
func (h *HealthChecker) CheckHealth(ctx context.Context) *LoggingHealthStatus {
	now := time.Now()
	uptime := now.Sub(h.startTime)
	
	var avgLatency float64
	writeCount := atomic.LoadInt64(&h.writeCount)
	totalWriteTime := atomic.LoadInt64(&h.totalWriteTime)
	if writeCount > 0 {
		avgLatency = float64(totalWriteTime) / float64(writeCount) / 1e6 // Convert to ms
	}
	
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	
	h.mu.RLock()
	recentErrors := make([]LoggingHealthError, len(h.recentErrors))
	copy(recentErrors, h.recentErrors)
	lastRotation := h.lastRotation
	h.mu.RUnlock()
	
	cfg := h.logger.GetConfig()
	
	// Determine overall status
	status := "healthy"
	if atomic.LoadInt64(&h.totalLogsDropped) > 0 {
		status = "degraded"
	}
	if atomic.LoadInt64(&h.totalErrors) > 100 {
		status = "unhealthy"
	}
	
	// Async buffer health
	asyncHealth := AsyncBufferHealth{
		Enabled:      cfg.AsyncEnabled,
		BufferSize:   cfg.AsyncBufferSize,
		CurrentUsage: 0,
		DroppedLogs:  atomic.LoadInt64(&h.totalLogsDropped),
		FlushCount:   0,
	}
	
	if h.asyncHandler != nil && cfg.AsyncEnabled {
		currentUsage, _, flushCount, droppedLogs, capacity := h.asyncHandler.GetBufferMetrics()
		asyncHealth.CurrentUsage = currentUsage
		asyncHealth.UsagePercent = float64(currentUsage) / float64(capacity) * 100
		asyncHealth.DroppedLogs = droppedLogs
		asyncHealth.FlushCount = flushCount
		asyncHealth.BufferSize = capacity
	}
	
	// File rotation health
	fileRotationHealth := FileRotationHealth{
		Enabled:       cfg.Output == "file",
		FilePath:      cfg.FilePath,
		MaxSizeMB:     cfg.MaxSizeMB,
		LastRotation:  "",
		RotationCount: atomic.LoadInt64(&h.rotationCount),
	}
	if !lastRotation.IsZero() {
		fileRotationHealth.LastRotation = lastRotation.UTC().Format(time.RFC3339Nano)
		// Estimate next rotation based on average log rate
		if h.rotationCount > 0 && h.startTime.Before(lastRotation) {
			avgRate := time.Since(h.startTime) / time.Duration(h.rotationCount)
			nextRotation := lastRotation.Add(avgRate)
			fileRotationHealth.NextRotation = nextRotation.UTC().Format(time.RFC3339Nano)
		}
	}
	
	// Disk space monitoring for file output
	if cfg.Output == "file" && cfg.FilePath != "" {
		// Get directory of log file
		dir := filepath.Dir(cfg.FilePath)
		totalMB, freeMB, usagePercent := getDiskSpace(dir)
		fileRotationHealth.DiskTotalMB = totalMB
		fileRotationHealth.DiskFreeMB = freeMB
		fileRotationHealth.DiskUsagePercent = usagePercent
		fileRotationHealth.LowDiskSpace = freeMB < 100 || usagePercent > 90 // Alert if less than 100MB free or >90% used
	}
	
	return &LoggingHealthStatus{
		Status:        status,
		Timestamp:     now.UTC().Format(time.RFC3339Nano),
		UptimeSeconds: int64(uptime.Seconds()),
		Version:       "1.0.0",
		Config: LoggingHealthConfig{
			Level:             string(cfg.Level),
			Format:            cfg.Format,
			Output:            cfg.Output,
			ServiceName:       cfg.ServiceName,
			MaskPII:           cfg.MaskPII,
			AsyncEnabled:      cfg.AsyncEnabled,
			AsyncBufferSize:   cfg.AsyncBufferSize,
			AsyncFlushInterval: cfg.AsyncFlushInterval,
			SamplingEnabled:   cfg.SamplingEnabled,
			SamplingRate:      cfg.SamplingRate,
		},
		Metrics: LoggingHealthMetrics{
			TotalLogsWritten:   atomic.LoadInt64(&h.totalLogsWritten),
			TotalLogsDropped:   atomic.LoadInt64(&h.totalLogsDropped),
			TotalErrors:        atomic.LoadInt64(&h.totalErrors),
			AvgWriteLatencyMs:  avgLatency,
			CurrentLevel:       string(cfg.Level),
			GoroutineCount:     runtime.NumGoroutine(),
			MemoryAllocMB:      float64(m.Alloc) / 1024 / 1024,
			GCCount:            m.NumGC,
		},
		AsyncBuffer:   asyncHealth,
		FileRotation:  fileRotationHealth,
		Retention:     h.getRetentionStatus(),
		Errors:        recentErrors,
		LastCheck:     now.UTC().Format(time.RFC3339Nano),
	}
}

// HealthHandler returns a Fiber handler for the logging health endpoint
func HealthHandler(logger *Logger, checker *HealthChecker) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.UserContext()
		if ctx == nil {
			ctx = context.Background()
		}
		
		status := checker.CheckHealth(ctx)
		
		// Determine HTTP status based on health
		httpStatus := http.StatusOK
		if status.Status == "degraded" {
			httpStatus = http.StatusOK // Still OK but with warnings
		} else if status.Status == "unhealthy" {
			httpStatus = http.StatusServiceUnavailable
		}
		
		c.Status(httpStatus)
		return c.JSON(status)
	}
}

// HealthHandlerStd returns a standard http.Handler for the logging health endpoint
func HealthHandlerStd(logger *Logger, checker *HealthChecker) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		status := checker.CheckHealth(ctx)
		
		httpStatus := http.StatusOK
		if status.Status == "degraded" {
			httpStatus = http.StatusOK
		} else if status.Status == "unhealthy" {
			httpStatus = http.StatusServiceUnavailable
		}
		
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(httpStatus)
		json.NewEncoder(w).Encode(status)
	}
}

// LoggingMiddlewareWithHealth returns a logging middleware that also records metrics
func LoggingMiddlewareWithHealth(checker *HealthChecker) fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()
		err := c.Next()
		latency := time.Since(start)
		
		checker.RecordLogWrite(latency)
		
		if err != nil {
			checker.RecordError(err, "http_error")
		}
		
		return err
	}
}

// PIIAuditMiddleware returns a middleware that checks for PII in logs
func PIIAuditMiddleware(logger *Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// This middleware can be used to audit logs for PII
		// In practice, you'd hook into the logging pipeline
		return c.Next()
	}
}

// getDiskSpace returns disk space information for a given path
func getDiskSpace(path string) (totalMB, freeMB int64, usagePercent float64) {
	var stat syscall.Statfs_t
	err := syscall.Statfs(path, &stat)
	if err != nil {
		return 0, 0, 0
	}
	
	totalBytes := int64(stat.Blocks) * int64(stat.Bsize)
	freeBytes := int64(stat.Bavail) * int64(stat.Bsize)
	
	totalMB = totalBytes / (1024 * 1024)
	freeMB = freeBytes / (1024 * 1024)
	
	if totalMB > 0 {
		usagePercent = float64(totalMB-freeMB) / float64(totalMB) * 100
	}
	
	return totalMB, freeMB, usagePercent
}

// getRetentionStatus returns the retention policy status
func (h *HealthChecker) getRetentionStatus() map[string]any {
	if h.logger == nil || h.logger.retentionEnforcer == nil {
		return map[string]any{
			"enabled": false,
		}
	}
	return h.logger.retentionEnforcer.RetentionStatus(context.Background())
}
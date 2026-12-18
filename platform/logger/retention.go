package logger

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// RetentionEnforcer enforces log retention policies
type RetentionEnforcer struct {
	logger         *Logger
	policy         RetentionPolicy
	interval       time.Duration
	stopCh         chan struct{}
	wg             sync.WaitGroup
	mu             sync.Mutex
	running        bool
	lastRun        time.Time
	lastRunError   error
	filesProcessed int64
	filesDeleted   int64
	bytesFreed     int64
}

// NewRetentionEnforcer creates a new retention enforcer
func NewRetentionEnforcer(logger *Logger, policy RetentionPolicy, interval time.Duration) *RetentionEnforcer {
	if interval <= 0 {
		interval = 24 * time.Hour // Default: daily
	}
	return &RetentionEnforcer{
		logger:   logger,
		policy:   policy,
		interval: interval,
		stopCh:   make(chan struct{}),
	}
}

// Start begins the retention enforcement loop
func (r *RetentionEnforcer) Start() {
	r.mu.Lock()
	if r.running {
		r.mu.Unlock()
		return
	}
	r.running = true
	r.mu.Unlock()

	r.wg.Add(1)
	go r.run()
}

// Stop stops the retention enforcement loop
func (r *RetentionEnforcer) Stop() {
	r.mu.Lock()
	if !r.running {
		r.mu.Unlock()
		return
	}
	r.running = false
	r.mu.Unlock()

	close(r.stopCh)
	r.wg.Wait()
}

// IsRunning returns whether the enforcer is running
func (r *RetentionEnforcer) IsRunning() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.running
}

// GetStats returns current statistics
func (r *RetentionEnforcer) GetStats() map[string]any {
	r.mu.Lock()
	defer r.mu.Unlock()
	return map[string]any{
		"last_run":        r.lastRun,
		"last_run_error":  r.lastRunError,
		"files_processed": r.filesProcessed,
		"files_deleted":   r.filesDeleted,
		"bytes_freed":     r.bytesFreed,
	}
}

func (r *RetentionEnforcer) run() {
	defer r.wg.Done()

	// Run immediately on start
	r.enforce()

	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			r.enforce()
		case <-r.stopCh:
			return
		}
	}
}

func (r *RetentionEnforcer) enforce() {
	if !r.policy.Enabled {
		return
	}

	r.mu.Lock()
	r.lastRun = time.Now()
	r.mu.Unlock()

	config := r.logger.GetConfig()
	if config.Output != "file" || config.FilePath == "" {
		return
	}

	files := r.managedLogFiles(config.FilePath)
	if len(files) == 0 {
		return
	}

	var candidates []logFileInfo
	activeSize := int64(0)
	primaryPath := config.FilePath

	for _, f := range files {
		if f.path == primaryPath {
			activeSize = f.size
			continue
		}
		candidates = append(candidates, f)
	}

	// Sort by modification time (oldest first)
	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].info.ModTime().Before(candidates[j].info.ModTime())
	})

	deleteSet := make(map[string]bool)
	reasons := make(map[string]string)

	// 1. Age-based deletions
	for _, f := range candidates {
		if deleteSet[f.path] {
			continue
		}
		shouldDelete := false
		reason := ""
		if r.policy.MaxAgeDays > 0 && f.age > time.Duration(r.policy.MaxAgeDays)*24*time.Hour {
			shouldDelete = true
			reason = fmt.Sprintf("age %v exceeds max %d days", f.age, r.policy.MaxAgeDays)
		}
		if r.policy.DeleteAfterDays > 0 && f.age > time.Duration(r.policy.DeleteAfterDays)*24*time.Hour {
			shouldDelete = true
			reason = fmt.Sprintf("age %v exceeds delete-after %d days", f.age, r.policy.DeleteAfterDays)
		}
		if shouldDelete {
			deleteSet[f.path] = true
			reasons[f.path] = reason
		}
	}

	// 2. Size-based retention: delete oldest non-active files until total size <= MaxSizeGB
	if r.policy.MaxSizeGB > 0 {
		maxBytes := int64(r.policy.MaxSizeGB) * 1024 * 1024 * 1024
		var totalSize int64

		// Calculate total size including active file
		for _, f := range candidates {
			if !deleteSet[f.path] {
				totalSize += f.size
			}
		}
		totalSize += activeSize

		if totalSize > int64(maxBytes) {
			// Delete oldest non-active files until under limit
			for _, f := range candidates {
				if deleteSet[f.path] {
					continue
				}
				if totalSize <= int64(maxBytes) {
					break
				}
				deleteSet[f.path] = true
				reasons[f.path] = fmt.Sprintf("total size %d GB exceeds max %d GB", totalSize/1024/1024/1024, r.policy.MaxSizeGB)
				totalSize -= f.size
			}
		}
	}

	// 3. Max files limit: keep active + newest backups
	if r.policy.MaxFiles > 0 {
		// Active file + non-deleted candidates
		currentCount := 1 // active file
		for _, f := range candidates {
			if !deleteSet[f.path] {
				currentCount++
			}
		}

		if currentCount > r.policy.MaxFiles {
			// Delete oldest non-deleted candidates until under limit
			for _, f := range candidates {
				if currentCount <= r.policy.MaxFiles {
					break
				}
				if deleteSet[f.path] {
					continue
				}
				deleteSet[f.path] = true
				reasons[f.path] = fmt.Sprintf("exceeds max files limit (%d)", r.policy.MaxFiles)
				currentCount--
			}
		}
	}

	// Execute deletions
	var deletedCount int64
	var freedBytes int64

	for _, f := range candidates {
		if !deleteSet[f.path] {
			continue
		}

		// Archive before delete if configured
		if r.policy.ArchiveBeforeDelete && r.policy.ArchivePath != "" {
			if err := r.archiveFile(f.path, r.policy.ArchivePath); err != nil {
				r.logger.ErrorContext(context.Background(), "failed to archive log file before deletion",
					"file", f.path,
					"error", err,
				)
				continue // Skip deletion if archiving failed
			}
		}

		if err := os.Remove(f.path); err != nil {
			r.logger.ErrorContext(context.Background(), "failed to delete old log file",
				"file", f.path,
				"error", err,
			)
			continue
		}

		deletedCount++
		freedBytes += f.size
		r.logger.InfoContext(context.Background(), "deleted old log file per retention policy",
			"file", f.path,
			"reason", reasons[f.path],
			"age_days", int(f.age.Hours()/24),
			"size_mb", f.size/1024/1024,
		)
	}

	// Update stats
	atomic.AddInt64(&r.filesProcessed, int64(len(files)))
	atomic.AddInt64(&r.filesDeleted, deletedCount)
	atomic.AddInt64(&r.bytesFreed, freedBytes)

	if deletedCount > 0 {
		r.logger.InfoContext(context.Background(), "log retention enforcement completed",
			"files_deleted", deletedCount,
			"bytes_freed_mb", freedBytes/1024/1024,
			"duration_ms", time.Since(r.lastRun).Milliseconds(),
		)
	}
}

func (r *RetentionEnforcer) setError(err error) {
	r.mu.Lock()
	r.lastRunError = err
	r.mu.Unlock()
	r.logger.ErrorContext(context.Background(), "log retention enforcement failed", "error", err)
}

// managedLogFiles returns all log files managed by the logger (primary + lumberjack backups).
func (r *RetentionEnforcer) managedLogFiles(logPath string) []logFileInfo {
	primary := logPath
	var files []logFileInfo

	// Add primary file
	if info, err := os.Stat(primary); err == nil {
		files = append(files, logFileInfo{
			path: primary,
			info: info,
			age:  time.Since(info.ModTime()),
			size: info.Size(),
		})
	}

	dir := filepath.Dir(primary)
	base := filepath.Base(primary)
	ext := filepath.Ext(base)
	prefix := strings.TrimSuffix(base, ext)

	// Lumberjack backup patterns: prefix-<timestamp><ext> and prefix-<timestamp><ext>.gz
	patterns := []string{
		filepath.Join(dir, prefix+"-*"+ext),
		filepath.Join(dir, prefix+"-*"+ext+".gz"),
	}

	seen := map[string]bool{logPath: true}

	for _, pattern := range patterns {
		matches, err := filepath.Glob(pattern)
		if err != nil {
			continue
		}
		for _, match := range matches {
			if seen[match] {
				continue
			}
			if !isLumberjackBackup(match, prefix, ext) {
				continue
			}
			seen[match] = true
			if info, err := os.Stat(match); err == nil {
				files = append(files, logFileInfo{
					path: match,
					info: info,
					age:  time.Since(info.ModTime()),
					size: info.Size(),
				})
			}
		}
	}

	// Sort by modification time (oldest first)
	sort.Slice(files, func(i, j int) bool {
		return files[i].info.ModTime().Before(files[j].info.ModTime())
	})

	return files
}

func (r *RetentionEnforcer) archiveFile(src, archiveDir string) error {
	// Create archive directory with date
	dateDir := filepath.Join(archiveDir, time.Now().Format("2006-01-02"))
	if err := os.MkdirAll(dateDir, 0755); err != nil {
		return err
	}

	dest := filepath.Join(dateDir, filepath.Base(src))
	return os.Rename(src, dest)
}

type logFileInfo struct {
	path string
	info os.FileInfo
	age  time.Duration
	size int64
}

// RetentionEnforcerMiddleware provides a way to trigger retention enforcement via HTTP
func RetentionEnforcerMiddleware(enforcer *RetentionEnforcer) func(ctx context.Context, next func(context.Context) error) error {
	return func(ctx context.Context, next func(context.Context) error) error {
		// This could be triggered by a specific endpoint
		return next(ctx)
	}
}

// RetentionStatus returns the current retention status for health checks
func (r *RetentionEnforcer) RetentionStatus(ctx context.Context) map[string]any {
	r.mu.Lock()
	defer r.mu.Unlock()

	config := r.logger.GetConfig()
	status := map[string]any{
		"enabled":         r.policy.Enabled,
		"running":         r.running,
		"interval_hours":  r.interval.Hours(),
		"last_run":        r.lastRun,
		"last_run_error":  r.lastRunError,
		"files_processed": r.filesProcessed,
		"files_deleted":   r.filesDeleted,
		"bytes_freed_mb":  r.bytesFreed / 1024 / 1024,
	}

	if config.Output == "file" && config.FilePath != "" {
		files := r.managedLogFiles(config.FilePath)
		totalSize := int64(0)
		for _, f := range files {
			totalSize += f.size
		}
		status["current_log_size_mb"] = totalSize / 1024 / 1024
		status["log_file_count"] = len(files)
	}

	return status
}

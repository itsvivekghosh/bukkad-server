package logger

import (
	"context"
	"fmt"
	"time"
)

// JobLogger provides structured logging for background jobs and scheduled tasks
type JobLogger struct {
	logger *Logger
}

// NewJobLogger creates a new job logger
func NewJobLogger(logger *Logger) *JobLogger {
	return &JobLogger{logger: logger}
}

// JobEventType represents job event types
type JobEventType string

const (
	JobEventStarted      JobEventType = "started"
	JobEventCompleted    JobEventType = "completed"
	JobEventFailed       JobEventType = "failed"
	JobEventRetry        JobEventType = "retry"
	JobEventSkipped      JobEventType = "skipped"
	JobEventTimeout      JobEventType = "timeout"
	JobEventCancelled    JobEventType = "cancelled"
	JobEventScheduled    JobEventType = "scheduled"
	JobEventUnscheduled  JobEventType = "unscheduled"
	JobEventProgress     JobEventType = "progress"
)

// LogEvent logs a job event with standard fields
func (j *JobLogger) LogEvent(ctx context.Context, eventType JobEventType, jobName, jobID string, latency time.Duration, err error, metadata map[string]any) {
	fields := map[string]any{
		"job_event":       string(eventType),
		"job_name":        jobName,
		"job_id":          jobID,
		"job_latency_ms":  latency.Milliseconds(),
		"job_latency_ns":  latency.Nanoseconds(),
	}
	
	if err != nil {
		fields["error"] = err.Error()
		fields["job_error"] = true
	}
	
	for k, v := range metadata {
		fields[k] = v
	}
	
	ctx = SetComponent(ctx, "job")
	
	if err != nil {
		if eventType == JobEventTimeout {
			j.logger.WarnContext(ctx, fmt.Sprintf("job_%s", eventType), fields)
		} else {
			j.logger.ErrorContext(ctx, fmt.Sprintf("job_%s", eventType), fields)
		}
	} else if eventType == JobEventSkipped {
		j.logger.InfoContext(ctx, fmt.Sprintf("job_%s", eventType), fields)
	} else if eventType == JobEventProgress {
		j.logger.DebugContext(ctx, fmt.Sprintf("job_%s", eventType), fields)
	} else {
		j.logger.InfoContext(ctx, fmt.Sprintf("job_%s", eventType), fields)
	}
}

// JobStarted logs a job start event
func (j *JobLogger) JobStarted(ctx context.Context, jobName, jobID, cronExpr string, metadata map[string]any) {
	meta := map[string]any{"cron_expression": cronExpr}
	for k, v := range metadata {
		meta[k] = v
	}
	j.LogEvent(ctx, JobEventStarted, jobName, "", 0, nil, meta)
}

// JobCompleted logs a job completion event
func (j *JobLogger) JobCompleted(ctx context.Context, jobName, jobID string, latency time.Duration, result interface{}, metadata map[string]any) {
	meta := map[string]any{}
	if result != nil {
		meta["result"] = result
	}
	for k, v := range metadata {
		meta[k] = v
	}
	j.LogEvent(ctx, JobEventCompleted, jobName, "", latency, nil, meta)
}

// JobFailed logs a job failure event
func (j *JobLogger) JobFailed(ctx context.Context, jobName, jobID string, latency time.Duration, err error, attempt int, maxRetries int, metadata map[string]any) {
	meta := map[string]any{
		"retry_attempt": attempt,
		"max_retries":   maxRetries,
	}
	for k, v := range metadata {
		meta[k] = v
	}
	j.LogEvent(ctx, JobEventFailed, jobName, "", latency, err, meta)
}

// JobRetry logs a job retry event
func (j *JobLogger) JobRetry(ctx context.Context, jobName, jobID string, latency time.Duration, attempt int, maxRetries int, metadata map[string]any) {
	meta := map[string]any{
		"retry_attempt": attempt,
		"max_retries":   maxRetries,
	}
	for k, v := range metadata {
		meta[k] = v
	}
	j.LogEvent(ctx, JobEventRetry, jobName, "", latency, nil, meta)
}

// JobSkipped logs a job skipped event
func (j *JobLogger) JobSkipped(ctx context.Context, jobName, jobID, reason string, metadata map[string]any) {
	meta := map[string]any{"skip_reason": reason}
	for k, v := range metadata {
		meta[k] = v
	}
	j.LogEvent(ctx, JobEventSkipped, jobName, "", 0, nil, meta)
}

// JobTimeout logs a job timeout event
func (j *JobLogger) JobTimeout(ctx context.Context, jobName, jobID string, timeout time.Duration, metadata map[string]any) {
	meta := map[string]any{"timeout_seconds": timeout.Seconds()}
	for k, v := range metadata {
		meta[k] = v
	}
	j.LogEvent(ctx, JobEventTimeout, jobName, "", timeout, fmt.Errorf("job timed out after %v", timeout), meta)
}

// JobCancelled logs a job cancellation event
func (j *JobLogger) JobCancelled(ctx context.Context, jobName, jobID, reason string, metadata map[string]any) {
	meta := map[string]any{"cancel_reason": reason}
	for k, v := range metadata {
		meta[k] = v
	}
	j.LogEvent(ctx, JobEventCancelled, jobName, "", 0, nil, meta)
}

// JobProgress logs a job progress update
func (j *JobLogger) JobProgress(ctx context.Context, jobName, jobID string, progress float64, currentStep, totalSteps int, metadata map[string]any) {
	meta := map[string]any{
		"progress_percent": progress,
		"current_step":     currentStep,
		"total_steps":      totalSteps,
	}
	for k, v := range metadata {
		meta[k] = v
	}
	j.LogEvent(ctx, JobEventProgress, jobName, "", 0, nil, meta)
}

// JobScheduled logs a job scheduling event
func (j *JobLogger) JobScheduled(ctx context.Context, jobName, jobID, cronExpr, nextRun string, metadata map[string]any) {
	meta := map[string]any{
		"cron_expression": cronExpr,
		"next_run":        nextRun,
	}
	for k, v := range metadata {
		meta[k] = v
	}
	j.LogEvent(ctx, JobEventScheduled, jobName, "", 0, nil, meta)
}

// JobUnscheduled logs a job unscheduling event
func (j *JobLogger) JobUnscheduled(ctx context.Context, jobName, jobID, reason string, metadata map[string]any) {
	meta := map[string]any{"unschedule_reason": reason}
	for k, v := range metadata {
		meta[k] = v
	}
	j.LogEvent(ctx, JobEventUnscheduled, jobName, "", 0, nil, meta)
}

// CronJobLogger provides specialized logging for cron jobs
type CronJobLogger struct {
	*JobLogger
	jobName string
	jobID   string
}

// NewCronJobLogger creates a new cron job logger with predefined job name/ID
func (j *JobLogger) NewCronJobLogger(jobName, jobID string) *CronJobLogger {
	return &CronJobLogger{
		JobLogger: j,
		jobName:   jobName,
		jobID:     jobID,
	}
}

// Started logs cron job start
func (c *CronJobLogger) Started(ctx context.Context, metadata map[string]any) {
	c.JobStarted(ctx, c.jobName, c.jobID, "", metadata)
}

// Completed logs cron job completion
func (c *CronJobLogger) Completed(ctx context.Context, latency time.Duration, result interface{}, metadata map[string]any) {
	c.JobCompleted(ctx, c.jobName, c.jobID, latency, result, metadata)
}

// Failed logs cron job failure
func (c *CronJobLogger) Failed(ctx context.Context, latency time.Duration, err error, attempt, maxRetries int, metadata map[string]any) {
	c.JobFailed(ctx, c.jobName, c.jobID, latency, err, attempt, maxRetries, metadata)
}

// Retry logs cron job retry
func (c *CronJobLogger) Retry(ctx context.Context, latency time.Duration, attempt, maxRetries int, metadata map[string]any) {
	c.JobRetry(ctx, c.jobName, c.jobID, latency, attempt, maxRetries, metadata)
}

// Progress logs cron job progress
func (c *CronJobLogger) Progress(ctx context.Context, progress float64, currentStep, totalSteps int, metadata map[string]any) {
	c.JobProgress(ctx, c.jobName, c.jobID, progress, currentStep, totalSteps, metadata)
}

// Cancelled logs cron job cancellation
func (c *CronJobLogger) Cancelled(ctx context.Context, reason string, metadata map[string]any) {
	c.JobCancelled(ctx, c.jobName, c.jobID, reason, metadata)
}
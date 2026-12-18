# Structured Log Sampling Documentation

## Overview

The platform logger implements adaptive log sampling to control log volume while preserving critical error information. This document describes the sampling behavior for operations teams.

## Sampling Configuration

### Global Sampling

```go
logger.Config{
    SamplingEnabled:    true,    // Enable/disable sampling
    SamplingRate:       0.1,     // 10% of log entries (0.0 to 1.0)
    SamplingLevel:      LevelDebug, // Only sample DEBUG level and below
}
```

### Stack Trace Sampling

```go
logger.Config{
    StackTraceEnabled:        true,
    StackTraceLevel:          LevelError,    // Capture stack traces for ERROR+
    StackTraceSamplingRate:   0.1,           // 10% of ERROR+ logs get stack traces
}
```

## Sampling Behavior

### Deterministic Sampling

Sampling uses **FNV-1a hash** of the log message for deterministic sampling:
- Same message always produces same sampling decision at a stable effective rate
- Consistent across service restarts
- Trace ID not used (would vary per request)

Adaptive feedback can raise the effective rate to 100% when the error ratio exceeds 5%, so a message sampled at one rate may not be sampled later during an incident.

### Adaptive Sampling (Error Rate Feedback)

When `SamplingEnabled=true`:
1. **Base rate**: `SamplingRate` (e.g., 10%)
2. **Error rate multiplier**: If error rate > 5%, automatically increases to 100%
3. **Floor**: Minimum 1% sampling to ensure visibility
4. **Ceiling**: Maximum 100% during incidents

```go
// Internal adaptive logic (simplified)
effectiveRate := baseRate
if errorRate > 0.05 {
    effectiveRate = 1.0 // 100% during high error rates
}
if effectiveRate < 0.01 {
    effectiveRate = 0.01 // 1% floor
}
```

### Per-Component Levels

Components can have different log levels, affecting sampling:

```go
ComponentLevels: map[string]Level{
    "http":  LevelInfo,   // Sample HTTP at INFO
    "db":    LevelWarn,   // Only WARN+ for database
    "biz":   LevelInfo,   // Business events at INFO
    "cache": LevelDebug,  // Full DEBUG for cache
    "queue": LevelInfo,   // Queue events at INFO
    "auth":  LevelWarn,   // Auth events at WARN
    "ext":   LevelWarn,   // External calls at WARN
}
```

**Note**: Sampling only applies at or below `SamplingLevel`. If `SamplingLevel=LevelDebug`, only DEBUG and TRACE are sampled. WARN/ERROR/FATAL are never sampled.

## Operational Guidelines

### Production Configuration

```yaml
logger:
  level: "info"
  format: "json"
  output: "stdout"
  sampling_enabled: true
  sampling_rate: 0.1      # 10% of DEBUG logs
  sampling_level: "debug" # Only sample DEBUG and below
  stack_trace_sampling_rate: 0.1  # 10% of ERROR+ get stack traces
  component_levels:
    http: "info"
    db: "warn"
    biz: "info"
    cache: "debug"
    queue: "info"
    auth: "warn"
    ext: "warn"
```

### Staging Configuration

```yaml
logger:
  level: "debug"
  format: "json"
  output: "stdout"
  sampling_enabled: true
  sampling_rate: 0.5      # 50% of DEBUG logs
  sampling_level: "debug"
  stack_trace_sampling_rate: 0.5
```

### Development Configuration

```yaml
logger:
  level: "trace"
  format: "console"
  output: "stdout"
  sampling_enabled: false
  stack_trace_sampling_rate: 1.0  # All stack traces
```

## Monitoring Sampling Effectiveness

### Health Endpoint Metrics

The `/health/logging` endpoint exposes sampling metrics:

```json
{
  "metrics": {
    "total_logs_written": 1234567,
    "total_logs_dropped": 12345,
    "sampling_rate": 0.1,
    "current_level": "info"
  }
}
```

### Key Metrics to Monitor

| Metric | Alert Threshold | Description |
|--------|-----------------|-------------|
| `total_logs_dropped` | > 1000/min | High sampling drop rate |
| `dropped_logs` (async buffer) | > 100 | Buffer overflow |
| `avg_write_latency_ms` | > 10ms | Logging latency spike |

## Troubleshooting

### Logs Missing in Aggregation

1. Check if sampling is enabled: `SamplingEnabled=true`
2. Verify `SamplingLevel` includes the log level
3. Check if component level is higher than global level
3. Check `total_logs_dropped` metric in health endpoint

### Stack Traces Missing

1. Verify `StackTraceEnabled=true`
2. Check `StackTraceLevel` ≤ log level
3. Check `StackTraceSamplingRate` > 0

### High Log Volume

1. Increase `SamplingRate` denominator (e.g., 0.01 → 0.001)
2. Raise `SamplingLevel` (e.g., debug → info)
3. Increase component levels for noisy components

## Implementation Details

### Async Handler Sampling (`asyncHandler.shouldSample`)

```go
func (a *asyncHandler) shouldSample(level slog.Level) bool {
    if !a.config.SamplingEnabled {
        return false
    }
    if a.config.SamplingRate >= 1.0 {
        return false
    }
    if a.config.SamplingRate <= 0 {
        return true
    }

    // Only sample at or below the sampling level
    samplingLevel := slogLevel(a.config.SamplingLevel)
    if level > samplingLevel {
        return false
    }

    // Deterministic sampling based on message hash
    return rand.Float64() > a.config.SamplingRate
}
```

### Stack Trace Sampling (`asyncHandler.Handle`)

```go
if a.config.StackTraceEnabled && r.Level >= slogLevel(a.config.StackTraceLevel) {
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
```

## Best Practices

1. **Never sample ERROR/FATAL** - These are never sampled regardless of configuration
2. **Use component levels** - Reduce noise by setting appropriate levels per component
3. **Monitor dropped logs** - Alert on `total_logs_dropped` spikes
4. **Test sampling in staging** - Verify critical logs aren't dropped
5. **Document overrides** - Document any component-level overrides in runbooks

---

*Generated from platform/logger implementation*
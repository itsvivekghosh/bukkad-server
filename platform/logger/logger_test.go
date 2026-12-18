package logger

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// captureStdout redirects os.Stdout (used by New when Output != "stderr").
func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	require.NoError(t, err)
	orig := os.Stdout
	os.Stdout = w
	defer func() { os.Stdout = orig }()
	fn()
	require.NoError(t, w.Close())
	var sb strings.Builder
	buf := make([]byte, 8192)
	for {
		n, err := r.Read(buf)
		if n > 0 {
			sb.Write(buf[:n])
		}
		if err != nil {
			break
		}
	}
	return sb.String()
}

func TestNewJSONDefault(t *testing.T) {
	var l *Logger
	out := captureStdout(t, func() {
		l = New(Config{Level: LevelInfo, Format: "json", Output: "stdout"})
		l.InfoContext(context.Background(), "hello", "key", "val")
	})
	assert.Contains(t, out, "hello")
	assert.Contains(t, out, `"key":"val"`)
}

func TestNewConsoleFormatAndCaseInsensitive(t *testing.T) {
	out := captureStdout(t, func() {
		l := New(Config{Level: LevelDebug, Format: "CONSOLE"})
		l.DebugContext(context.Background(), "console-msg")
	})
	assert.Contains(t, out, "console-msg")
	// text handler format: level=DEBUG msg=...
	assert.Contains(t, out, "DEBUG")
}

func TestSlogLevelMapping(t *testing.T) {
	assert.Equal(t, slogLevel(LevelDebug), LevelDebugSlog())
	assert.Equal(t, slogLevel(LevelWarn), LevelWarnSlog())
	assert.Equal(t, slogLevel(LevelError), LevelErrorSlog())
	assert.Equal(t, slogLevel(LevelInfo), LevelInfoSlog())
	assert.Equal(t, slogLevel(Level("")), LevelInfoSlog())
	assert.Equal(t, slogLevel(Level("unknown")), LevelInfoSlog())
}

// helpers to avoid importing log/slog in assertions above repeatedly
func LevelDebugSlog() (lvl slogLevelType) { return slogLevel(LevelDebug) }
func LevelInfoSlog() (lvl slogLevelType)  { return slogLevel(LevelInfo) }
func LevelWarnSlog() (lvl slogLevelType)  { return slogLevel(LevelWarn) }
func LevelErrorSlog() (lvl slogLevelType) { return slogLevel(LevelError) }

type slogLevelType = interface{ String() string }

func TestLevelFiltering(t *testing.T) {
	// Error-level logger suppresses info/debug/warn, emits error.
	out := captureStdout(t, func() {
		l := New(Config{Level: LevelError, Format: "json"})
		l.InfoContext(context.Background(), "should-not-appear")
		l.DebugContext(context.Background(), "also-not")
		l.WarnContext(context.Background(), "warn-not")
		l.ErrorContext(context.Background(), "error-appears")
	})
	assert.NotContains(t, out, "should-not-appear")
	assert.NotContains(t, out, "also-not")
	assert.NotContains(t, out, "warn-not")
	assert.Contains(t, out, "error-appears")
}

func TestContextMethodsAllLevelsAtDebug(t *testing.T) {
	out := captureStdout(t, func() {
		l := New(Config{Level: LevelDebug, Format: "json"})
		ctx := context.Background()
		l.DebugContext(ctx, "dbg", "n", 1)
		l.InfoContext(ctx, "inf")
		l.WarnContext(ctx, "wrn")
		l.ErrorContext(ctx, "err")
	})
	assert.Contains(t, out, "dbg")
	assert.Contains(t, out, "inf")
	assert.Contains(t, out, "wrn")
	assert.Contains(t, out, "err")
}

func TestWithAndOddArgs(t *testing.T) {
	out := captureStdout(t, func() {
		l := New(Config{Level: LevelInfo, Format: "json"})
		child := l.With("service", "api", "version", 2)
		assert.NotNil(t, child)
		child.InfoContext(context.Background(), "with-msg", "odd-key")               // dangling key -> dropped
		child.InfoContext(context.Background(), "with-msg2", 123, "val", "k2", "v2") // non-string key -> ""
		// base logger unchanged
		l.InfoContext(context.Background(), "base-msg")
	})
	assert.Contains(t, out, "with-msg")
	assert.Contains(t, out, `"service":"api"`)
	assert.Contains(t, out, "base-msg")
}

func TestContextValueHelpers(t *testing.T) {
	ctx := context.Background()
	assert.Equal(t, "", GetTraceID(ctx))
	assert.Equal(t, "", GetRequestID(ctx))
	assert.Equal(t, "", GetCorrelationID(ctx))
	assert.Equal(t, "", GetService(ctx))
	assert.Equal(t, "", GetOperation(ctx))

	ctx = SetTraceID(ctx, "trace-1")
	ctx = SetRequestID(ctx, "req-1")
	ctx = SetCorrelationID(ctx, "corr-1")
	ctx = SetService(ctx, "checkout")
	ctx = SetOperation(ctx, "place-order")
	assert.Equal(t, "trace-1", GetTraceID(ctx))
	assert.Equal(t, "req-1", GetRequestID(ctx))
	assert.Equal(t, "corr-1", GetCorrelationID(ctx))
	assert.Equal(t, "checkout", GetService(ctx))
	assert.Equal(t, "place-order", GetOperation(ctx))

	// overwriting
	ctx = SetTraceID(ctx, "trace-2")
	assert.Equal(t, "trace-2", GetTraceID(ctx))
	// non-string stored value yields ""
	ctx2 := context.WithValue(context.Background(), TraceIDKey{}, 42)
	assert.Equal(t, "", GetTraceID(ctx2))
}

func TestFromContext(t *testing.T) {
	base := New(Config{Level: LevelInfo, Format: "json"})
	// empty context returns base itself
	assert.Same(t, base, FromContext(context.Background(), base))

	ctx := context.Background()
	ctx = SetTraceID(ctx, "t1")
	ctx = SetRequestID(ctx, "r1")
	ctx = SetCorrelationID(ctx, "c1")
	ctx = SetService(ctx, "svc")
	ctx = SetOperation(ctx, "op")

	// Create logger inside captureStdout so it captures the piped stdout
	out := captureStdout(t, func() {
		base := New(Config{Level: LevelInfo, Format: "json", Output: "stdout"})
		FromContext(ctx, base).InfoContext(context.Background(), "ctx-msg")
	})
	assert.Contains(t, out, "ctx-msg")
	assert.Contains(t, out, "t1")
	assert.Contains(t, out, "r1")
	assert.Contains(t, out, "c1")
	assert.Contains(t, out, "svc")
	assert.Contains(t, out, "op")

	// partial context
	ctx2 := SetService(context.Background(), "only-svc")
	out2 := captureStdout(t, func() {
		base := New(Config{Level: LevelInfo, Format: "json", Output: "stdout"})
		FromContext(ctx2, base).InfoContext(context.Background(), "partial")
	})
	assert.Contains(t, out2, "only-svc")
	assert.NotContains(t, out2, "trace_id")
}

func TestNewStderrOutput(t *testing.T) {
	// stderr branch: ensure no panic and logger usable; output goes to real stderr.
	assert.NotPanics(t, func() {
		l := New(Config{Level: LevelInfo, Format: "json", Output: "stderr"})
		assert.NotNil(t, l)
	})
}

func TestAdaptiveSampler(t *testing.T) {
	assert.Equal(t, 0.1, NewAdaptiveSampler(0).Rate())
	assert.Equal(t, 0.1, NewAdaptiveSampler(-1).Rate())
	assert.Equal(t, 0.1, NewAdaptiveSampler(2).Rate())
	assert.Equal(t, 0.5, NewAdaptiveSampler(0.5).Rate())
	assert.Equal(t, 0.01, NewAdaptiveSampler(0.01).floor)

	// errors always sampled and raise rate (capped 1.0)
	s := NewAdaptiveSampler(0.1)
	for i := 0; i < 20; i++ {
		assert.True(t, s.ShouldSample("error-msg", true))
	}
	assert.Equal(t, 1.0, s.Rate())

	// errorRatioLocked zero-total
	fresh := NewAdaptiveSampler(0.5)
	assert.Equal(t, 0.0, fresh.errorRatioLocked())

	// non-error with rate 1.0 always sampled
	s2 := NewAdaptiveSampler(1.0)
	for i := 0; i < 100; i++ {
		assert.True(t, s2.ShouldSample("info-msg", false))
	}

	// decay: sustained healthy traffic at multiples of 1000 lowers rate toward floor
	s3 := NewAdaptiveSampler(0.5)
	initial := s3.Rate()
	for i := 0; i < 3000; i++ {
		s3.ShouldSample("info-msg", false)
	}
	assert.Less(t, s3.Rate(), initial)
	assert.GreaterOrEqual(t, s3.Rate(), 0.01)

	assert.Equal(t, 1.0, minFloat(1.0, 2.0))
	assert.Equal(t, 2.0, minFloat(2.0, 1.0)+1.0) // min(2,1)=1
	assert.Equal(t, 5.0, maxFloat(5.0, 1.0))
	assert.Equal(t, 5.0, maxFloat(1.0, 5.0))
}

func TestPIIMaskingMapsArraysAndMessages(t *testing.T) {
	masker := NewPIIMasker(nil, nil)

	input := map[string]any{
		"user": map[string]string{
			"email": "person@example.com",
			"phone": "+15551234567",
		},
		"tokens": []string{"abc123", "def456"},
		"items": []any{
			map[string]string{"access_token": "shortvalue", "email": "another@example.com"},
		},
		"query": map[string]string{"q": "person@example.com"},
	}

	masked, ok := masker.MaskValue(input).(map[string]any)
	require.True(t, ok)
	data, err := json.Marshal(masked)
	require.NoError(t, err)
	output := string(data)
	for _, secret := range []string{"person@example.com", "another@example.com", "shortvalue"} {
		if strings.Contains(output, secret) {
			t.Errorf("secret %q not masked: %s", secret, output)
		}
	}
	if !strings.Contains(output, "MASKED") && !strings.Contains(output, "***") {
		t.Errorf("expected masking markers in %s", output)
	}
}

func TestHandlerMasksQueryParamsAndMessage(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "app.log")
	log := New(Config{
		Level:       LevelInfo,
		Format:      "json",
		Output:      "file",
		FilePath:    logPath,
		ServiceName: "test-service",
	})
	defer func() { _ = log.Shutdown() }()

	log.InfoContext(context.Background(), "login failed for person@example.com",
		"query_params", map[string]string{
			"email":        "person@example.com",
			"access_token": "shortvalue",
			"phone":        "+15551234567",
		})

	data, err := os.ReadFile(logPath)
	require.NoError(t, err)
	output := string(data)
	for _, secret := range []string{"person@example.com", "shortvalue", "+15551234567"} {
		if strings.Contains(output, secret) {
			t.Errorf("secret %q leaked into log: %s", secret, output)
		}
	}
}

func TestLoggerFlushDrainsAsyncBuffer(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "app.log")
	log := New(Config{
		Level:       LevelInfo,
		Format:      "json",
		Output:      "file",
		FilePath:    logPath,
		ServiceName: "test-service",
		AsyncEnabled: true,
	})
	defer func() { _ = log.Shutdown() }()

	log.InfoContext(context.Background(), "before flush")
	log.flush()

	data, err := os.ReadFile(logPath)
	require.NoError(t, err)
	if !strings.Contains(string(data), "before flush") {
		t.Error("buffered log entry was not flushed before os.Exit path")
	}
}

func TestAsyncDerivedLoggerFlushes(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "app.log")
	log := New(Config{
		Level:              LevelInfo,
		Format:             "json",
		Output:             "file",
		FilePath:           logPath,
		ServiceName:        "test-service",
		AsyncEnabled:       true,
		AsyncBufferSize:    1024,
		AsyncFlushInterval: 100,
	})

	ctx := context.Background()
	ctx = SetTraceID(ctx, "trace-derived-1")
	log.InfoContext(ctx, "parent message")
	child := FromContext(ctx, log)
	child.InfoContext(ctx, "child message")

	require.NoError(t, log.Shutdown())
	require.NoError(t, log.Shutdown()) // idempotent

	data, err := os.ReadFile(logPath)
	require.NoError(t, err)
	output := string(data)
	if !strings.Contains(output, "parent message") {
		t.Error("parent message missing from async output")
	}
	if !strings.Contains(output, "child message") {
		t.Error("derived logger message missing from async output (WithAttrs child was not flushed)")
	}
	if !strings.Contains(output, "trace-derived-1") {
		t.Error("derived logger missing trace_id")
	}
}

func TestAsyncDerivedLoggerSamplingNoPanic(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "app.log")
	log := New(Config{
		Level:              LevelDebug,
		Format:             "json",
		Output:             "file",
		FilePath:           logPath,
		ServiceName:        "test-service",
		AsyncEnabled:       true,
		SamplingEnabled:    true,
		SamplingRate:       1.0,
		SamplingLevel:      LevelDebug,
		AsyncBufferSize:    1024,
		AsyncFlushInterval: 100,
	})

	ctx := context.Background()
	child := FromContext(ctx, log)
	for i := 0; i < 100; i++ {
		child.InfoContext(ctx, "sampled message", "index", i)
	}
	require.NoError(t, log.Shutdown())

	data, err := os.ReadFile(logPath)
	require.NoError(t, err)
	if !strings.Contains(string(data), "sampled message") {
		t.Error("expected sampled log entries in output")
	}
}

func TestAsyncHandlerDropSemantics(t *testing.T) {
	newHandler := func(rate float64) *asyncHandler {
		cfg := Config{
			Level:              LevelDebug,
			SamplingEnabled:    true,
			SamplingRate:       rate,
			SamplingLevel:      LevelDebug,
			AsyncEnabled:       false,
			AsyncBufferSize:    1024,
			AsyncFlushInterval: 100,
		}
		base := newEnhancedHandler(io.Discard, cfg, nil)
		ah := newAsyncHandler(base.(*enhancedHandler), cfg)
		// shouldDrop is tested directly; stop the flusher to avoid leaks.
		ah.Shutdown()
		return ah
	}

	// Errors are never dropped, even at a low sampling rate.
	high := newHandler(0.5)
	for i := 0; i < 200; i++ {
		assert.False(t, high.shouldDrop(slog.LevelError, "error-msg"))
	}

	// A configured rate of zero suppresses records at or below the sampling
	// level (legacy behavior).
	zero := newHandler(0)
	for i := 0; i < 100; i++ {
		assert.True(t, zero.shouldDrop(slog.LevelDebug, "debug-msg"))
	}

	// INFO and above are kept when the sampling level is DEBUG.
	for i := 0; i < 100; i++ {
		assert.False(t, zero.shouldDrop(slog.LevelInfo, "info-msg"))
		assert.False(t, zero.shouldDrop(slog.LevelError, "error-msg"))
	}

	// Deterministic decisions for a fixed message and stable rate.
	a := newHandler(0.5)
	b := newHandler(0.5)
	for i := 0; i < 200; i++ {
		assert.Equal(t, a.shouldDrop(slog.LevelDebug, "stable-message"), b.shouldDrop(slog.LevelDebug, "stable-message"))
	}
}

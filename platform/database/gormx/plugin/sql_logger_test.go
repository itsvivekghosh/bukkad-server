package plugin

import (
	"strings"
	"testing"
)

func TestDefaultSQLLoggerConfigDoesNotLogQueryParams(t *testing.T) {
	cfg := DefaultSQLLoggerConfig(nil)
	if cfg.IncludeQueryParams {
		t.Fatal("query params must be disabled by default (they can contain credentials/PII)")
	}
	if !cfg.MaskSensitiveData {
		t.Fatal("sensitive data masking must be enabled by default")
	}
}

func TestMaskArgsRedactsSensitiveValues(t *testing.T) {
	p := &SQLLoggerPlugin{config: SQLLoggerConfig{
		MaskSensitiveData: true,
		SensitiveColumns:  []string{"password"},
	}}
	args := []any{
		"user@example.com",
		"4111111111111111",
		"aaa.bbb.ccc",
		"plain-value",
		42,
	}
	masked := p.maskArgs(args, "SELECT * FROM users WHERE password = $1")

	checks := []struct {
		index int
		want  string
	}{
		{0, "***MASKED***"},
		{1, "***MASKED***"},
		{2, "***MASKED***"},
		{3, "plain-value"},
	}
	for _, check := range checks {
		got, ok := masked[check.index].(string)
		if !ok || got != check.want {
			t.Errorf("masked[%d] = %v, want %q", check.index, masked[check.index], check.want)
		}
	}
	if masked[4] != 42 {
		t.Errorf("masked[4] = %v, want 42", masked[4])
	}
}

func TestMaskSensitiveDataMasksValues(t *testing.T) {
	p := &SQLLoggerPlugin{config: SQLLoggerConfig{
		MaskSensitiveData: true,
		SensitiveColumns:  []string{"email", "password"},
	}}
	sql := "SELECT * FROM users WHERE email = 'user@example.com' AND password = 'hunter2'"
	masked := p.maskSensitiveData(sql, nil)

	for _, secret := range []string{"user@example.com", "hunter2"} {
		if strings.Contains(masked, secret) {
			t.Errorf("sensitive value %q not masked in SQL: %s", secret, masked)
		}
	}
	if !strings.Contains(masked, "email") || !strings.Contains(masked, "password") {
		t.Errorf("column names should be preserved: %s", masked)
	}
}

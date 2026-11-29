package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// setSecrets provides the non-default JWT/auth secrets required by the platform
// config validator. t.Setenv forbids parallel tests.
func setSecrets(t *testing.T) {
	t.Helper()
	t.Setenv("JWT_SECRET", "engagement-test-jwt-secret")
	t.Setenv("AUTH_SECRET", "engagement-test-auth-secret")
}

func TestLoadDefaults(t *testing.T) {
	setSecrets(t)

	cfg, err := Load("")
	require.NoError(t, err)
	require.NotNil(t, cfg)

	// The platform default port (8080) is remapped to the engagement port.
	assert.Equal(t, 8083, cfg.Server.Port)
	assert.Equal(t, "0.0.0.0", cfg.Server.Host)
	assert.NotEmpty(t, cfg.Database.Host)
	assert.NotEmpty(t, cfg.Redis.Host)
}

func TestSearchDefaults(t *testing.T) {
	setSecrets(t)

	cfg, err := Load("")
	require.NoError(t, err)

	assert.True(t, cfg.Search.Enabled)
	assert.Equal(t, "postgres", cfg.Search.Provider)
	assert.Equal(t, "engagement_items", cfg.Search.IndexName)
	assert.Equal(t, 5*time.Minute, cfg.Search.SyncInterval)
	assert.Equal(t, 50, cfg.Search.MaxResults)
	assert.Equal(t, 0.8, cfg.Search.FuzzyThreshold)
}

func TestLoadPortOverride(t *testing.T) {
	setSecrets(t)

	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	require.NoError(t, os.WriteFile(path, []byte("server:\n  port: 8080\n"), 0o600))

	cfg, err := Load(path)
	require.NoError(t, err)
	assert.Equal(t, 8083, cfg.Server.Port)
}

func TestLoadCustomPort(t *testing.T) {
	setSecrets(t)

	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	require.NoError(t, os.WriteFile(path, []byte("server:\n  port: 9090\n"), 0o600))

	cfg, err := Load(path)
	require.NoError(t, err)
	assert.Equal(t, 9090, cfg.Server.Port)
}

func TestLoadMissingFile(t *testing.T) {
	setSecrets(t)

	cfg, err := Load(filepath.Join(t.TempDir(), "missing.yaml"))
	assert.Error(t, err)
	assert.Nil(t, cfg)
}

func TestLoadInvalidYAML(t *testing.T) {
	setSecrets(t)

	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	require.NoError(t, os.WriteFile(path, []byte("server: [unterminated\n"), 0o600))

	cfg, err := Load(path)
	assert.Error(t, err)
	assert.Nil(t, cfg)
}

func TestSearchConfigZeroValue(t *testing.T) {
	var sc SearchConfig
	assert.False(t, sc.Enabled)
	assert.Empty(t, sc.Provider)
	assert.Zero(t, sc.SyncInterval)
}
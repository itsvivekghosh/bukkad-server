package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// writeConfig writes a minimal configuration file to a temp dir and returns
// its path. The platform defaults fill in every other field; only the fields
// that would otherwise fail validation are provided here.
func writeConfig(t *testing.T, contents string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	require.NoError(t, os.WriteFile(path, []byte(contents), 0o600))
	return path
}

func TestLoadAppliesIdentityDefaults(t *testing.T) {
	// The platform default server port is 8080; identity overrides it to 8081.
	// The platform default app name is "bhukkad-service" and the metrics
	// subsystem default is "service"; both are overridden for identity.
	path := writeConfig(t, "jwt:\n  secret: unit-test-secret\nauth:\n  enabled: false\n")

	cfg, err := Load(path)
	require.NoError(t, err)
	require.NotNil(t, cfg)
	require.NotNil(t, cfg.Config)

	assert.Equal(t, 8081, cfg.Server.Port, "identity should override the default port 8080")
	assert.Equal(t, "identity-service", cfg.App.Name)
	assert.Equal(t, "identity", cfg.Metrics.Subsystem)

	// Spot-check that platform defaults survived the load.
	assert.Equal(t, "localhost", cfg.Database.Host)
	assert.Equal(t, 5432, cfg.Database.Port)
	assert.Equal(t, "development", cfg.App.Environment)
}

func TestLoadMissingFileReturnsError(t *testing.T) {
	cfg, err := Load("/nonexistent/identity-config.yaml")
	assert.Error(t, err)
	assert.Nil(t, cfg)
}

func TestLoadInvalidConfigReturnsError(t *testing.T) {
	// jwt.secret left at the platform default must fail validation.
	path := writeConfig(t, "auth:\n  enabled: false\n")

	cfg, err := Load(path)
	assert.Error(t, err)
	assert.Nil(t, cfg)
}
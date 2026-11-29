package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadAppliesCatalogDefaults(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	contents := "jwt:\n  secret: unit-test-secret\nauth:\n  enabled: false\n"
	require.NoError(t, os.WriteFile(path, []byte(contents), 0o600))

	cfg, err := Load(path)
	require.NoError(t, err)
	require.NotNil(t, cfg)

	// Catalog overrides the platform's default HTTP port.
	assert.Equal(t, 8082, cfg.Server.Port)

	assert.True(t, cfg.Search.Enabled)
	assert.Equal(t, "postgres", cfg.Search.Provider)
	assert.Equal(t, "catalog_items", cfg.Search.IndexName)
	assert.Equal(t, 50, cfg.Search.MaxResults)
	assert.InDelta(t, 0.8, cfg.Search.FuzzyThreshold, 1e-9)
}

func TestLoadMissingFileReturnsError(t *testing.T) {
	cfg, err := Load("/nonexistent/catalog-config.yaml")
	assert.Error(t, err)
	assert.Nil(t, cfg)
}

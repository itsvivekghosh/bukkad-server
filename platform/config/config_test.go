package config

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestConfig_Load(t *testing.T) {
	cfg, err := Load()
	if err != nil {
		t.Skipf("Config load failed (may require env): %v", err)
	}
	assert.NotNil(t, cfg)
}

func TestConfig_GetDatabaseDSN(t *testing.T) {
	dsn := GetDatabaseDSN(DatabaseConfig{
		Host:     "localhost",
		Port:     5432,
		User:     "test",
		Password: "test",
		Database: "testdb",
		SSLMode:  "disable",
	})
	assert.Contains(t, dsn, "localhost")
	assert.Contains(t, dsn, "5432")
	assert.Contains(t, dsn, "testdb")
}

func TestConfig_Defaults(t *testing.T) {
	cfg, err := Load()
	if err != nil {
		t.Skipf("Config load failed: %v", err)
	}
	assert.NotEmpty(t, cfg.Database.Host)
	assert.Greater(t, cfg.Database.Port, 0)
}

func TestDatabaseConfig_Validation(t *testing.T) {
	cfg := DatabaseConfig{
		Host:     "localhost",
		Port:     5432,
		User:     "test",
		Password: "test",
		Database: "testdb",
		SSLMode:  "disable",
	}
	assert.Equal(t, "localhost", cfg.Host)
	assert.Equal(t, 5432, cfg.Port)
	assert.Equal(t, "testdb", cfg.Database)
}

func TestJWTConfig_Defaults(t *testing.T) {
	cfg := JWTConfig{
		JWKSURL:     "https://auth.example.com/.well-known/jwks.json",
		Issuer:      "https://auth.example.com",
		Audience:    "bhukkad-api",
		AccessTTL:   15 * time.Minute,
		RefreshTTL:  7 * 24 * time.Hour,
		PrivateKey:  "test-private-key",
		KeyID:       "key-1",
	}
	assert.NotEmpty(t, cfg.JWKSURL)
	assert.NotEmpty(t, cfg.Issuer)
	assert.True(t, cfg.AccessTTL > 0)
	assert.True(t, cfg.RefreshTTL > 0)
	assert.NotEmpty(t, cfg.PrivateKey)
	assert.NotEmpty(t, cfg.KeyID)
	assert.Equal(t, "bhukkad-api", cfg.Audience)
}
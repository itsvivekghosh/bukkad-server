package database

import (
	"testing"

	"github.com/bhukkad/tenant/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestNewPostgresDBUnreachable(t *testing.T) {
	t.Setenv("DB_MAX_CONNS", "10")
	// gorm.Open pings by default -> connection refused to port 1
	_, err := NewPostgresDB(config.DatabaseConfig{Host: "127.0.0.1", Port: 1, User: "x", Password: "x", Database: "x", SSLMode: "disable"})
	assert.Error(t, err)
}

func TestRunMigrationsDeadDB(t *testing.T) {
	db, err := gorm.Open(postgres.Open("host=127.0.0.1 port=1 user=x password=x dbname=x sslmode=disable connect_timeout=1"), &gorm.Config{DisableAutomaticPing: true, Logger: logger.Discard})
	require.NoError(t, err)
	assert.Error(t, RunMigrations(db))
	sqlDB, _ := db.DB()
	if sqlDB != nil {
		_ = sqlDB.Close()
	}
}

package database

import (
	"fmt"
	"os"

	"github.com/bhukkad/tenant/internal/config"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func NewPostgresDB(cfg config.DatabaseConfig) (*gorm.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.Database, cfg.SSLMode,
	)

	// Prepared statements are incompatible with PgBouncer transaction
	// pooling (server connections are reassigned per transaction).
	prepareStmt := os.Getenv("PGBOUNCER_TRANSACTION_MODE") != "true"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		PrepareStmt:            prepareStmt,
		SkipDefaultTransaction: true,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get sql.DB: %w", err)
	}

	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(cfg.ConnMaxLifetime)
	sqlDB.SetConnMaxIdleTime(cfg.ConnMaxIdleTime)

	return db, nil
}

func RunMigrations(db *gorm.DB) error {
	// Auto-migrate schema
	return db.AutoMigrate(
	// Entities will be migrated here
	)
}

package database

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/bhukkad/tenant/internal/config"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// NewPostgresDB creates a new PostgreSQL database connection with connection pooling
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

	// Configure connection pool for 100K TPS (env-tunable for constrained dev stacks)
	maxConns := 500
	minConns := 100
	if v := os.Getenv("DB_MAX_CONNS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			maxConns = n
			minConns = n / 5
		}
	}
	sqlDB.SetMaxOpenConns(maxConns)
	sqlDB.SetMaxIdleConns(minConns)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)
	sqlDB.SetConnMaxIdleTime(5 * time.Minute)

	return db, nil
}

func RunMigrations(db *gorm.DB) error {
	// NOTE: do NOT AutoMigrate(&entity.Tenant{}) on a shared database —
	// GORM tries to reconcile unique-index names (idx_tenant_slug vs the
	// existing uni_tenants_slug) and fails hard. Instead, idempotently
	// add every column the entity/repository expects. On a fresh DB the
	// CREATE TABLE below mirrors the entity; on an existing (possibly
	// foreign-created) table the ALTERs converge its shape.
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS tenants (
			id UUID PRIMARY KEY,
			created_at TIMESTAMPTZ,
			updated_at TIMESTAMPTZ,
			deleted_at TIMESTAMPTZ,
			version BIGINT NOT NULL DEFAULT 0,
			name VARCHAR(255) NOT NULL DEFAULT '',
			slug VARCHAR(100) NOT NULL DEFAULT '',
			domain VARCHAR(255),
			logo_url VARCHAR(500),
			status VARCHAR(20) NOT NULL DEFAULT 'pending',
			settings JSONB NOT NULL DEFAULT '{}',
			feature_flags JSONB NOT NULL DEFAULT '{}',
			billing_email VARCHAR(255),
			trial_ends_at TIMESTAMPTZ,
			subscription_id VARCHAR(100),
			owner_id UUID NOT NULL DEFAULT '00000000-0000-0000-0000-000000000000'
		)`,
		"ALTER TABLE tenants ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMPTZ",
		"ALTER TABLE tenants ADD COLUMN IF NOT EXISTS version BIGINT NOT NULL DEFAULT 0",
		"ALTER TABLE tenants ADD COLUMN IF NOT EXISTS logo_url VARCHAR(500)",
		"ALTER TABLE tenants ADD COLUMN IF NOT EXISTS settings JSONB NOT NULL DEFAULT '{}'",
		"ALTER TABLE tenants ADD COLUMN IF NOT EXISTS feature_flags JSONB NOT NULL DEFAULT '{}'",
		"ALTER TABLE tenants ADD COLUMN IF NOT EXISTS billing_email VARCHAR(255)",
		"ALTER TABLE tenants ADD COLUMN IF NOT EXISTS trial_ends_at TIMESTAMPTZ",
		"ALTER TABLE tenants ADD COLUMN IF NOT EXISTS subscription_id VARCHAR(100)",
		"ALTER TABLE tenants ADD COLUMN IF NOT EXISTS features JSONB NOT NULL DEFAULT '{}'",
		// Onboarding tables (entity.OnboardingSession/Step): CreateTenant
		// inserts an onboarding session, so these must exist on fresh DBs.
		`CREATE TABLE IF NOT EXISTS onboarding_sessions (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			created_at TIMESTAMPTZ,
			updated_at TIMESTAMPTZ,
			deleted_at TIMESTAMPTZ,
			version BIGINT NOT NULL DEFAULT 0,
			session_id VARCHAR(36) UNIQUE,
			tenant_id UUID NOT NULL,
			current_step INT NOT NULL DEFAULT 1,
			total_steps INT NOT NULL DEFAULT 5,
			started_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			completed_at TIMESTAMPTZ
		)`,
		`CREATE TABLE IF NOT EXISTS onboarding_steps (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			created_at TIMESTAMPTZ,
			updated_at TIMESTAMPTZ,
			deleted_at TIMESTAMPTZ,
			version BIGINT NOT NULL DEFAULT 0,
			session_id VARCHAR(36) NOT NULL,
			step_number INT NOT NULL,
			name VARCHAR(50) NOT NULL DEFAULT '',
			description TEXT,
			required BOOLEAN NOT NULL DEFAULT TRUE,
			completed BOOLEAN NOT NULL DEFAULT FALSE,
			data JSONB NOT NULL DEFAULT '{}'
		)`,
	}
	for _, stmt := range stmts {
		if err := db.Exec(stmt).Error; err != nil {
			return err
		}
	}
	return nil
}

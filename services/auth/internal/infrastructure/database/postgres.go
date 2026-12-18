package database

import (
	"database/sql"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/bhukkad/auth/internal/config"
	"github.com/bhukkad/auth/internal/domain/entity"
	_ "github.com/jackc/pgx/v5/stdlib"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// ensureDatabaseExists creates the target database when it does not exist
// yet (fresh dedicated-DB deployments). The database name is validated as a
// plain identifier before being interpolated (identifiers cannot be bound
// as query parameters).
func ensureDatabaseExists(cfg config.DatabaseConfig) error {
	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.Database, cfg.SSLMode)
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return err
	}
	defer db.Close()
	if err := db.Ping(); err == nil {
		return nil
	} else if !strings.Contains(err.Error(), "does not exist") {
		// Other errors (auth, connection) are surfaced by the real connect.
		return nil
	}
	name := cfg.Database
	for _, r := range name {
		if !(r == '_' || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')) {
			return fmt.Errorf("invalid database name: %q", name)
		}
	}
	adminDSN := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=postgres sslmode=%s",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.SSLMode)
	admin, err := sql.Open("pgx", adminDSN)
	if err != nil {
		return err
	}
	defer admin.Close()
	quoted := `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
	_, err = admin.Exec(fmt.Sprintf("CREATE DATABASE %s", quoted))
	return err
}

func envInt(key string, def int) int {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		var n int
		if _, err := fmt.Sscanf(v, "%d", &n); err == nil && n > 0 {
			return n
		}
	}
	return def
}

// getReadReplicaDSNs reads read replica DSNs from environment variables
func getReadReplicaDSNs() []string {
	var replicas []string
	for i := 1; i <= 3; i++ {
		envVar := "REPLICA_DSN" + string(rune('0'+i))
		if dsn := os.Getenv(envVar); dsn != "" {
			replicas = append(replicas, dsn)
		}
	}
	return replicas
}

func NewPostgresDB(cfg config.DatabaseConfig) (*gorm.DB, error) {
	if err := ensureDatabaseExists(cfg); err != nil {
		return nil, fmt.Errorf("failed to ensure database exists: %w", err)
	}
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

	// Configure connection pool for 100K TPS (env-tunable, sane prod defaults).
	sqlDB.SetMaxOpenConns(envInt("DB_MAX_OPEN_CONNS", 500))
	sqlDB.SetMaxIdleConns(envInt("DB_MAX_IDLE_CONNS", 100))
	sqlDB.SetConnMaxLifetime(30 * time.Minute)
	sqlDB.SetConnMaxIdleTime(5 * time.Minute)

	return db, nil
}

func RunMigrations(db *gorm.DB) error {
	// The auth service owns its schema (uuid PKs); it must not share the
	// identity service's users table (bigint PK), hence a dedicated DB.
	// CreateTable (not AutoMigrate) is used deliberately: AutoMigrate's
	// alter/drop logic fails on this schema with
	// `constraint "uni_users_email" ... does not exist` (SQLSTATE 42704)
	// because the composite unique indexes are not plain constraints.
	migrator := db.Migrator()
	for _, model := range []interface{}{
		&entity.Tenant{},
		&entity.User{},
		&entity.Session{},
		&entity.MFADevice{},
	} {
		if migrator.HasTable(model) {
			continue
		}
		if err := migrator.CreateTable(model); err != nil {
			return err
		}
	}
	return nil
}

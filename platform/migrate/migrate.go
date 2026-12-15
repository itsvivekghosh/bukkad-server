package migrate

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"sort"
	"strings"

	_ "github.com/lib/pq"
)

// Migration represents a database migration
type Migration struct {
	Version   int
	Name      string
	UpSQL     string
	DownSQL   string
	AppliedAt string
}

// validateTableName restricts identifiers to [A-Za-z0-9_] (leading letter/underscore).
func validateTableName(name string) error {
	if name == "" {
		return fmt.Errorf("invalid table name: empty")
	}
	for i, r := range name {
		ok := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || r == '_' || (i > 0 && r >= '0' && r <= '9')
		if !ok {
			return fmt.Errorf("invalid table name: %s", name)
		}
	}
	return nil
}

// quoteIdentifier safely quotes a validated PostgreSQL identifier.
func quoteIdentifier(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

// Migrator handles database migrations
type Migrator struct {
	db         *sql.DB
	tableName  string
	migrations []Migration
}

// NewMigrator creates a new migrator
func NewMigrator(db *sql.DB, tableName string) *Migrator {
	if tableName == "" {
		tableName = "schema_migrations"
	}
	return &Migrator{
		db:        db,
		tableName: tableName,
	}
}

// Add adds a migration to the migrator
func (m *Migrator) Add(migration Migration) {
	m.migrations = append(m.migrations, migration)
}

// AddFromFiles adds migrations from SQL file paths. Files may contain the
// whole migration as the up migration, or "--.up" / "--down" sections.
func (m *Migrator) AddFromFiles(files map[int]string) error {
	versions := make([]int, 0, len(files))
	for version := range files {
		versions = append(versions, version)
	}
	sort.Ints(versions)
	for _, version := range versions {
		file := files[version]
		content, err := os.ReadFile(file)
		if err != nil {
			return fmt.Errorf("read migration %s: %w", file, err)
		}
		m.Add(Migration{Version: version, Name: file, UpSQL: splitMigration(string(content), true), DownSQL: splitMigration(string(content), false)})
	}
	return nil
}

func splitMigration(content string, up bool) string {
	lines := strings.Split(content, "\n")
	seenDown := false
	var out []string
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "-- down" || trimmed == "--down" || trimmed == "-- Down" {
			seenDown = true
			continue
		}
		if trimmed == "-- up" || trimmed == "--up" || trimmed == "-- Up" {
			seenDown = false
			continue
		}
		if up && !seenDown {
			out = append(out, line)
		}
		if !up && seenDown {
			out = append(out, line)
		}
	}
	result := strings.TrimSpace(strings.Join(out, "\n"))
	if result == "" && up && !strings.Contains(content, "-- down") {
		return content
	}
	return result
}

// Run runs all pending migrations
func (m *Migrator) Run(ctx context.Context) error {
	if err := validateTableName(m.tableName); err != nil {
		return err
	}
	// Create migrations table if not exists
	createTableSQL := fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %s (
			version BIGINT PRIMARY KEY,
			name VARCHAR(255) NOT NULL,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)
	`, quoteIdentifier(m.tableName))

	if _, err := m.db.ExecContext(ctx, createTableSQL); err != nil {
		return fmt.Errorf("failed to create migrations table: %w", err)
	}

	// Get applied migrations
	applied, err := m.getAppliedMigrations(ctx)
	if err != nil {
		return err
	}

	// Sort migrations by version
	sort.Slice(m.migrations, func(i, j int) bool {
		return m.migrations[i].Version < m.migrations[j].Version
	})

	// Run pending migrations
	for _, migration := range m.migrations {
		if applied[migration.Version] {
			continue
		}

		// Run migration in transaction
		tx, err := m.db.BeginTx(ctx, nil)
		if err != nil {
			return fmt.Errorf("failed to begin transaction: %w", err)
		}

		if _, err := tx.ExecContext(ctx, migration.UpSQL); err != nil {
			tx.Rollback()
			return fmt.Errorf("failed to run migration %d (%s): %w", migration.Version, migration.Name, err)
		}

		// Record migration
		_, err = tx.ExecContext(ctx,
			fmt.Sprintf("INSERT INTO %s (version, name) VALUES ($1, $2)", quoteIdentifier(m.tableName)),
			migration.Version, migration.Name)
		if err != nil {
			tx.Rollback()
			return fmt.Errorf("failed to record migration: %w", err)
		}

		if err := tx.Commit(); err != nil {
			return fmt.Errorf("failed to commit migration: %w", err)
		}
	}

	return nil
}

// getAppliedMigrations returns a map of applied migration versions
func (m *Migrator) getAppliedMigrations(ctx context.Context) (map[int]bool, error) {
	if err := validateTableName(m.tableName); err != nil {
		return nil, err
	}
	rows, err := m.db.QueryContext(ctx, fmt.Sprintf("SELECT version FROM %s", quoteIdentifier(m.tableName)))
	if err != nil {
		if strings.Contains(err.Error(), "does not exist") {
			return make(map[int]bool), nil
		}
		return nil, err
	}
	defer rows.Close()

	applied := make(map[int]bool)
	for rows.Next() {
		var version int
		if err := rows.Scan(&version); err != nil {
			return nil, err
		}
		applied[version] = true
	}
	return applied, rows.Err()
}

// Status returns the status of all migrations
func (m *Migrator) Status(ctx context.Context) ([]MigrationStatus, error) {
	applied, err := m.getAppliedMigrations(ctx)
	if err != nil {
		return nil, err
	}

	sort.Slice(m.migrations, func(i, j int) bool {
		return m.migrations[i].Version < m.migrations[j].Version
	})

	var statuses []MigrationStatus
	for _, migration := range m.migrations {
		status := MigrationStatus{
			Version:  migration.Version,
			Name:     migration.Name,
			Applied:  applied[migration.Version],
		}
		statuses = append(statuses, status)
	}
	return statuses, nil
}

type MigrationStatus struct {
	Version int
	Name    string
	Applied bool
}

// Run is a convenience function to run migrations from a SQL string
func Run(ctx context.Context, db *sql.DB, sql string) error {
	_, err := db.ExecContext(ctx, sql)
	return err
}
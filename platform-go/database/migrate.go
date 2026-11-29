package database

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5"
)

// MigrationRunner applies versioned SQL migrations from a directory.
// Files must be named {version}_{name}.sql (e.g. 001_init.sql). Applied
// versions are tracked in schema_migrations so re-runs are idempotent.
type MigrationRunner struct {
	pool *Pool
	dir  string
}

// NewMigrationRunner creates a runner for the given migrations directory.
func NewMigrationRunner(pool *Pool, dir string) *MigrationRunner {
	return &MigrationRunner{pool: pool, dir: dir}
}

// Run applies all pending migrations in ascending version order.
func (r *MigrationRunner) Run(ctx context.Context) error {
	if _, err := r.pool.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version TEXT PRIMARY KEY,
		applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
	)`); err != nil {
		return fmt.Errorf("ensure schema_migrations: %w", err)
	}

	applied := map[string]bool{}
	rows, err := r.pool.Query(ctx, `SELECT version FROM schema_migrations`)
	if err == nil {
		for rows.Next() {
			var v string
			if rows.Scan(&v) == nil {
				applied[v] = true
			}
		}
		rows.Close()
	}

	files, err := r.migrationFiles()
	if err != nil {
		return err
	}

	for _, f := range files {
		version := versionOf(f)
		if applied[version] {
			continue
		}
		sqlBytes, err := os.ReadFile(filepath.Join(r.dir, f))
		if err != nil {
			return fmt.Errorf("read migration %s: %w", f, err)
		}
		if _, err := r.pool.Exec(ctx, string(sqlBytes)); err != nil {
			return fmt.Errorf("apply migration %s: %w", f, err)
		}
		if _, err := r.pool.Exec(ctx, `INSERT INTO schema_migrations (version) VALUES ($1)`, version); err != nil {
			return fmt.Errorf("record migration %s: %w", f, err)
		}
	}
	return nil
}

func (r *MigrationRunner) migrationFiles() ([]string, error) {
	entries, err := os.ReadDir(r.dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var files []string
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".sql") {
			continue
		}
		files = append(files, e.Name())
	}
	sort.Slice(files, func(i, j int) bool { return versionOf(files[i]) < versionOf(files[j]) })
	return files, nil
}

func versionOf(filename string) string {
	base := filepath.Base(filename)
	if idx := strings.Index(base, "_"); idx > 0 {
		return base[:idx]
	}
	return strings.TrimSuffix(base, ".sql")
}

// MustExec is a helper to run a statement and panic on error (for init scripts).
func MustExec(ctx context.Context, pool *Pool, sql string) {
	if _, err := pool.Exec(ctx, sql); err != nil {
		panic(fmt.Sprintf("exec: %v", err))
	}
}

var _ = pgx.ErrNoRows
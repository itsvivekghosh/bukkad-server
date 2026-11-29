package migrate

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

// Run executes SQL migration statements from a string.
// Each statement is separated by semicolons.
func Run(ctx context.Context, db *sql.DB, sqlText string) error {
	statements := splitStatements(sqlText)
	for _, stmt := range statements {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" || strings.HasPrefix(stmt, "--") {
			continue
		}
		if _, err := db.ExecContext(ctx, stmt); err != nil {
			// Log but don't fail on "already exists" errors
			if strings.Contains(err.Error(), "already exists") {
				continue
			}
			return fmt.Errorf("migration failed: %w", err)
		}
	}
	return nil
}

func splitStatements(sql string) []string {
	var result []string
	var current strings.Builder
	inString := false
	for _, ch := range sql {
		switch ch {
		case '\'':
			inString = !inString
			current.WriteRune(ch)
		case ';':
			if !inString {
				result = append(result, current.String())
				current.Reset()
			} else {
				current.WriteRune(ch)
			}
		default:
			current.WriteRune(ch)
		}
	}
	if current.Len() > 0 {
		result = append(result, current.String())
	}
	return result
}

// EnsureTable creates a table if it doesn't exist.
func EnsureTable(ctx context.Context, db *sql.DB, createSQL string) error {
	_, err := db.ExecContext(ctx, createSQL)
	if err != nil && !strings.Contains(err.Error(), "already exists") {
		return fmt.Errorf("create table: %w", err)
	}
	return nil
}

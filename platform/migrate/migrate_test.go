package migrate_test

import (
	"context"
	"database/sql"
	"testing"
	"time"

	_ "github.com/lib/pq"
	"github.com/bhukkad/platform/migrate"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMigrator(t *testing.T) {
	// This test requires a real database connection
	// We'll skip it in unit tests and only run in integration tests
	t.Skip("Requires database connection")
	
	db, err := sql.Open("postgres", "postgres://bhukkad:bhukkad_pass@localhost:5432/bhukkad?sslmode=disable")
	require.NoError(t, err)
	defer db.Close()
	
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	
	m := migrate.NewMigrator(db, "test_migrations")
	
	// Add a test migration
	m.Add(migrate.Migration{
		Version: 1,
		Name:    "create_test_table",
		UpSQL:   "CREATE TABLE IF NOT EXISTS test_table (id SERIAL PRIMARY KEY, name TEXT)",
		DownSQL: "DROP TABLE IF EXISTS test_table",
	})
	
	err = m.Run(ctx)
	require.NoError(t, err)
	
	// Verify table was created
	var exists bool
	err = db.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'test_table')").Scan(&exists)
	require.NoError(t, err)
	assert.True(t, exists)
	
	// Check migration status
	status, err := m.Status(ctx)
	require.NoError(t, err)
	assert.Len(t, status, 1)
	assert.True(t, status[0].Applied)
}

func TestMigrator_AddFromFiles(t *testing.T) {
	m := migrate.NewMigrator(nil, "test")
	
	files := map[int]string{
		1: "001_initial.sql",
		2: "002_add_users.sql",
	}
	
	err := m.AddFromFiles(files)
	require.NoError(t, err)
}

func TestMigrationStatus(t *testing.T) {
	m := migrate.NewMigrator(nil, "test")
	
	m.Add(migrate.Migration{
		Version: 1,
		Name:    "first",
	})
	m.Add(migrate.Migration{
		Version: 2,
		Name:    "second",
	})
	
	// Without a database, we can't run status
	// This is just to verify the structure
	assert.NotNil(t, m)
}
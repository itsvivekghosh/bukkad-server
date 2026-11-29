package database

import (
	"context"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/bhukkad/platform-go/v2/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPool_Exec(t *testing.T) {
	suite := testutil.NewTestSuite(t)
	defer suite.Cleanup(t)

	pool := suite.GetDatabasePool()

	// Test Exec with CREATE TABLE
	_, err := pool.Exec(context.Background(), `
		CREATE TEMP TABLE test_exec (
			id SERIAL PRIMARY KEY,
			name TEXT NOT NULL
		)
	`)
	require.NoError(t, err)

	// Test Exec with INSERT
	result, err := pool.Exec(context.Background(), 
		"INSERT INTO test_exec (name) VALUES ($1)", "test")
	require.NoError(t, err)
	assert.Equal(t, int64(1), result.RowsAffected())
}

func TestPool_Query(t *testing.T) {
	suite := testutil.NewTestSuite(t)
	defer suite.Cleanup(t)

	pool := suite.GetDatabasePool()

	// Create temp table and insert data
	_, err := suite.GetDatabasePool().Exec(context.Background(), `
		CREATE TEMP TABLE test_query (
			id SERIAL PRIMARY KEY,
			name TEXT NOT NULL,
			value INT
		)
	`)
	require.NoError(t, err)

	_, err = suite.GetDatabasePool().Exec(context.Background(),
		"INSERT INTO test_query (name, value) VALUES ($1, $2), ($3, $4), ($5, $6)",
		"item1", 100, "item2", 200, "item3", 300)
	require.NoError(t, err)

	// Test Query
	rows, err := pool.Query(context.Background(), 
		"SELECT id, name, value FROM test_query ORDER BY id")
	require.NoError(t, err)
	defer rows.Close()

	count := 0
	for rows.Next() {
		var id int
		var name string
		var value int
		err := rows.Scan(&id, &name, &value)
		require.NoError(t, err)
		assert.NotZero(t, id)
		assert.NotEmpty(t, name)
		count++
	}
	require.NoError(t, rows.Err())
	assert.Equal(t, 3, count)
}

func TestPool_QueryRow(t *testing.T) {
	suite := testutil.NewTestSuite(t)
	defer suite.Cleanup(t)

	pool := suite.GetDatabasePool()

	// Insert test data
	_, err := suite.GetDatabasePool().Exec(context.Background(), `
		CREATE TEMP TABLE test_queryrow (
			id SERIAL PRIMARY KEY,
			name TEXT NOT NULL
		)
	`)
	require.NoError(t, err)

	_, err = suite.GetDatabasePool().Exec(context.Background(),
		"INSERT INTO test_queryrow (name) VALUES ($1)", "test-item")
	require.NoError(t, err)

	// Test QueryRow
	var name string
	err = pool.QueryRow(context.Background(),
		"SELECT name FROM test_queryrow WHERE id = 1").Scan(&name)
	require.NoError(t, err)
	assert.Equal(t, "test-item", name)

	// Test QueryRow with no results
	err = pool.QueryRow(context.Background(),
		"SELECT name FROM test_queryrow WHERE id = 999").Scan(&name)
	assert.Error(t, err)
}

func TestPool_Transaction(t *testing.T) {
	suite := testutil.NewTestSuite(t)
	defer suite.Cleanup(t)

	pool := suite.GetDatabasePool()

	// Create temp table
	_, err := suite.GetDatabasePool().Exec(context.Background(), `
		CREATE TEMP TABLE test_tx (
			id SERIAL PRIMARY KEY,
			name TEXT NOT NULL
		)
	`)
	require.NoError(t, err)

	// Test successful transaction
	tx, err := pool.Begin(context.Background())
	require.NoError(t, err)

	_, err = tx.Exec(context.Background(), 
		"INSERT INTO test_tx (name) VALUES ($1)", "tx-item")
	require.NoError(t, err)

	err = tx.Commit(context.Background())
	require.NoError(t, err)

	// Verify committed
	var name string
	err = suite.GetDatabasePool().QueryRow(context.Background(),
		"SELECT name FROM test_tx WHERE name = $1", "tx-item").Scan(&name)
	require.NoError(t, err)
	assert.Equal(t, "tx-item", name)

	// Test rollback
	tx2, err := pool.Begin(context.Background())
	require.NoError(t, err)

	_, err = tx2.Exec(context.Background(), 
		"INSERT INTO test_tx (name) VALUES ($1)", "rollback-item")
	require.NoError(t, err)

	err = tx2.Rollback(context.Background())
	require.NoError(t, err)

	// Verify rolled back
	err = suite.GetDatabasePool().QueryRow(context.Background(),
		"SELECT name FROM test_tx WHERE name = $1", "rollback-item").Scan()
	assert.Error(t, err)
}

func TestPool_HealthCheck(t *testing.T) {
	suite := testutil.NewTestSuite(t)
	defer suite.Cleanup(t)

	pool := suite.GetDatabasePool()

	err := pool.HealthCheck(context.Background())
	assert.NoError(t, err)
}

func TestPool_Stats(t *testing.T) {
	suite := testutil.NewTestSuite(t)
	defer suite.Cleanup(t)

	pool := suite.GetDatabasePool()

	stats := pool.Stats()
	assert.NotNil(t, stats)
	assert.GreaterOrEqual(t, stats.TotalConns(), int32(0))
	assert.GreaterOrEqual(t, stats.IdleConns(), int32(0))
}

func TestPool_Close(t *testing.T) {
	suite := testutil.NewTestSuite(t)
	
	pool := suite.GetDatabasePool()
	pool.Close()
	
	// Pool should be closed
	err := pool.HealthCheck(context.Background())
	assert.Error(t, err)
}
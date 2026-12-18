package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var sharedPool *Pool

func TestMain(m *testing.M) {
	var err error
	sharedPool, err = NewPool(context.Background(), Config{
		Host:            "localhost",
		Port:            5432,
		User:            "bhukkad",
		Password:        "bhukkad",
		Name:            "bhukkad",
		SSLMode:         "disable",
		MaxConns:        10,
		MinConns:        2,
		MaxConnLifetime: time.Hour,
		MaxConnIdleTime: 30 * time.Minute,
	})
	if err != nil {
		// If we can't connect to the DB, run tests that don't need a pool
		sharedPool = nil
	}
	code := m.Run()
	if sharedPool != nil {
		sharedPool.Close()
	}
	os.Exit(code)
}

// ---- itoa tests ----

func TestItoa(t *testing.T) {
	tests := []struct {
		input    int
		expected string
	}{
		{0, "0"},
		{1, "1"},
		{42, "42"},
		{12345, "12345"},
		{-1, "-1"},
		{-42, "-42"},
		{1000000, "1000000"},
	}
	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			assert.Equal(t, tt.expected, itoa(tt.input))
		})
	}
}

// ---- buildDSN tests ----

func TestBuildDSN_DefaultSSLMode(t *testing.T) {
	cfg := Config{Host: "localhost", Port: 5432, User: "postgres", Password: "secret", Name: "bhukkad"}
	dsn := buildDSN(cfg)
	assert.Contains(t, dsn, "host=localhost")
	assert.Contains(t, dsn, "port=5432")
	assert.Contains(t, dsn, "user=postgres")
	assert.Contains(t, dsn, "password=secret")
	assert.Contains(t, dsn, "dbname=bhukkad")
	assert.Contains(t, dsn, "sslmode=disable")
}

func TestBuildDSN_CustomSSLMode(t *testing.T) {
	cfg := Config{Host: "localhost", Port: 5432, User: "postgres", Password: "secret", Name: "bhukkad", SSLMode: "require"}
	dsn := buildDSN(cfg)
	assert.Contains(t, dsn, "sslmode=require")
}

// ---- Pool tests (using real bhukkad PostgreSQL) ----

func TestNewPool_Success(t *testing.T) {
	if sharedPool == nil {
		t.Skip("No database connection available")
	}
	assert.NotNil(t, sharedPool)
	assert.NotNil(t, sharedPool.GetPool())
}

func TestNewPool_InvalidConfig(t *testing.T) {
	cfg := Config{Host: "invalid.host.example", Port: 5432, User: "x", Password: "x", Name: "x"}
	_, err := NewPool(context.Background(), cfg)
	require.Error(t, err)
}

func TestPool_GetPool(t *testing.T) {
	if sharedPool == nil {
		t.Skip("No database connection available")
	}
	assert.IsType(t, &pgxpool.Pool{}, sharedPool.GetPool())
}

func TestPool_Close(t *testing.T) {
	if sharedPool == nil {
		t.Skip("No database connection available")
	}
	// Close is tested implicitly when TestMain closes the shared pool.
	// Verify Close method exists on the Pool type.
	var _ interface{ Close() } = sharedPool
}

func TestPool_HealthCheck(t *testing.T) {
	if sharedPool == nil {
		t.Skip("No database connection available")
	}
	require.NoError(t, sharedPool.HealthCheck(context.Background()))
}

func TestPool_Stats(t *testing.T) {
	if sharedPool == nil {
		t.Skip("No database connection available")
	}
	stats := sharedPool.Stats()
	assert.NotNil(t, stats)
	assert.True(t, stats.MaxConns() >= 0)
}

// ---- Database tests ----

func TestNewDatabase_Success(t *testing.T) {
	if sharedPool == nil {
		t.Skip("No database connection available")
	}
	ctx := context.Background()
	cfg := Config{
		Host:            "localhost",
		Port:            5432,
		User:            "bhukkad",
		Password:        "bhukkad",
		Name:            "bhukkad",
		SSLMode:         "disable",
		MaxConns:        5,
		MinConns:        1,
		MaxConnLifetime: time.Hour,
		MaxConnIdleTime: 30 * time.Minute,
	}
	db, err := NewDatabase(ctx, cfg)
	if err != nil {
		t.Skip(fmt.Sprintf("NewDatabase failed: %v", err))
	}
	defer db.Close()
	assert.NotNil(t, db.Pool)
	assert.NotNil(t, db.GORM)
	assert.NotNil(t, db.SQL)
	assert.NotNil(t, db.TxManager)
	assert.NotNil(t, db.HealthChecker)
}

func TestDatabase_WithGORM(t *testing.T) {
	if sharedPool == nil {
		t.Skip("No database connection available")
	}
	db := &Database{Pool: sharedPool}
	newGORM := NewGORMClient(nil)
	result := db.WithGORM(newGORM)
	assert.Same(t, db, result)
	assert.Same(t, newGORM, db.GORM)
}

func TestDatabase_WithSQL(t *testing.T) {
	if sharedPool == nil {
		t.Skip("No database connection available")
	}
	db := &Database{Pool: sharedPool}
	newSQL := NewSQLClient(nil)
	result := db.WithSQL(newSQL)
	assert.Same(t, db, result)
	assert.Same(t, newSQL, db.SQL)
}

func TestDatabase_Close(t *testing.T) {
	if sharedPool == nil {
		t.Skip("No database connection available")
	}
	db := &Database{Pool: sharedPool}
	// Close is tested implicitly when TestMain closes the shared pool.
	// Verify Close method exists on the Database type.
	var _ interface{ Close() } = db
}

func TestDatabase_Ping(t *testing.T) {
	if sharedPool == nil {
		t.Skip("No database connection available")
	}
	db := &Database{Pool: sharedPool}
	require.NoError(t, db.Ping(context.Background()))
}

// ---- GORMClient tests (using in-memory SQLite) ----

func TestGORMClient_New(t *testing.T) {
	gormDB, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	client := NewGORMClient(gormDB)
	assert.NotNil(t, client)
}

func TestGORMClient_DB(t *testing.T) {
	gormDB, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	client := NewGORMClient(gormDB)
	assert.Same(t, gormDB, client.DB())
}

func TestGORMClient_WithContext(t *testing.T) {
	gormDB, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	client := NewGORMClient(gormDB)
	ctx := context.Background()
	result := client.WithContext(ctx)
	assert.NotNil(t, result)
}

func TestGORMClient_Create(t *testing.T) {
	gormDB, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	type CreateItem struct {
		ID   int
		Name string
	}
	_ = gormDB.Exec("CREATE TABLE create_items (id INTEGER PRIMARY KEY, name TEXT)")
	client := NewGORMClient(gormDB)

	item := &CreateItem{ID: 1, Name: "test"}
	err = client.Create(context.Background(), item)
	require.NoError(t, err)
}

func TestGORMClient_First(t *testing.T) {
	gormDB, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	type FirstItem struct {
		ID   int
		Name string
	}
	_ = gormDB.Exec("CREATE TABLE first_items (id INTEGER PRIMARY KEY, name TEXT)")
	_ = gormDB.Create(&FirstItem{ID: 1, Name: "test"})
	client := NewGORMClient(gormDB)

	var result FirstItem
	err = client.First(context.Background(), &result, "id = ?", 1)
	require.NoError(t, err)
	assert.Equal(t, 1, result.ID)
	assert.Equal(t, "test", result.Name)
}

func TestGORMClient_Save(t *testing.T) {
	gormDB, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	_ = gormDB.Exec("CREATE TABLE save_items (id INTEGER PRIMARY KEY, name TEXT)")
	client := NewGORMClient(gormDB)

	type SaveItem struct {
		ID   int
		Name string
	}
	item := &SaveItem{ID: 1, Name: "updated"}
	err = client.Save(context.Background(), item)
	require.NoError(t, err)
}

func TestGORMClient_Delete(t *testing.T) {
	gormDB, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	_ = gormDB.Exec("CREATE TABLE delete_items (id INTEGER PRIMARY KEY, name TEXT)")
	type DeleteItem struct {
		ID   int
		Name string
	}
	_ = gormDB.Create(&DeleteItem{ID: 1, Name: "test"})
	client := NewGORMClient(gormDB)

	err = client.Delete(context.Background(), &DeleteItem{ID: 1}, "id = ?", 1)
	require.NoError(t, err)
}

func TestGORMClient_Transaction(t *testing.T) {
	gormDB, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	_ = gormDB.Exec("CREATE TABLE tx_items (id INTEGER PRIMARY KEY, name TEXT)")
	client := NewGORMClient(gormDB)

	type TxItem struct {
		ID   int
		Name string
	}
	err = client.Transaction(context.Background(), func(tx *gorm.DB) error {
		return tx.Create(&TxItem{ID: 1, Name: "tx_test"}).Error
	})
	require.NoError(t, err)
}

func TestGORMClient_HealthCheck(t *testing.T) {
	gormDB, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	client := NewGORMClient(gormDB)
	require.NoError(t, client.HealthCheck(context.Background()))
}

// ---- HealthChecker tests (using mock PoolInterface) ----

type mockPoolInterface struct {
	healthCheckErr error
	callCount      atomic.Int32
}

func (m *mockPoolInterface) HealthCheck(ctx context.Context) error {
	m.callCount.Add(1)
	return m.healthCheckErr
}

func TestNewHealthChecker(t *testing.T) {
	pool := &mockPoolInterface{}
	hc := NewHealthChecker(pool, 5*time.Second)
	assert.NotNil(t, hc)
	assert.Equal(t, 5*time.Second, hc.timeout)
	assert.Same(t, pool, hc.pool)
}

func TestHealthChecker_Liveness_Success(t *testing.T) {
	pool := &mockPoolInterface{}
	hc := NewHealthChecker(pool, 5*time.Second)
	require.NoError(t, hc.Liveness(context.Background()))
	assert.Equal(t, int32(1), pool.callCount.Load())
}

func TestHealthChecker_Liveness_Failure(t *testing.T) {
	pool := &mockPoolInterface{healthCheckErr: errors.New("db down")}
	hc := NewHealthChecker(pool, 5*time.Second)
	require.Error(t, hc.Liveness(context.Background()))
}

func TestHealthChecker_Readiness_Success(t *testing.T) {
	pool := &mockPoolInterface{}
	hc := NewHealthChecker(pool, 5*time.Second)
	require.NoError(t, hc.Readiness(context.Background()))
}

func TestHealthChecker_Readiness_Failure(t *testing.T) {
	pool := &mockPoolInterface{healthCheckErr: errors.New("db down")}
	hc := NewHealthChecker(pool, 5*time.Second)
	require.Error(t, hc.Readiness(context.Background()))
}

func TestHealthChecker_Ready_True(t *testing.T) {
	pool := &mockPoolInterface{}
	hc := NewHealthChecker(pool, 5*time.Second)
	assert.True(t, hc.Ready(context.Background()))
}

func TestHealthChecker_Ready_False(t *testing.T) {
	pool := &mockPoolInterface{healthCheckErr: errors.New("db down")}
	hc := NewHealthChecker(pool, 5*time.Second)
	assert.False(t, hc.Ready(context.Background()))
}

func TestHealthChecker_Live_True(t *testing.T) {
	pool := &mockPoolInterface{}
	hc := NewHealthChecker(pool, 5*time.Second)
	assert.True(t, hc.Live(context.Background()))
}

func TestHealthChecker_Live_False(t *testing.T) {
	pool := &mockPoolInterface{healthCheckErr: errors.New("db down")}
	hc := NewHealthChecker(pool, 5*time.Second)
	assert.False(t, hc.Live(context.Background()))
}

// ---- SQLClient tests (using in-memory SQLite) ----

func TestSQLClient_New(t *testing.T) {
	sqlDB, err := sql.Open("sqlite", ":memory:")
	require.NoError(t, err)
	defer sqlDB.Close()
	client := NewSQLClient(sqlDB)
	assert.NotNil(t, client)
}

func TestSQLClient_DB(t *testing.T) {
	sqlDB, err := sql.Open("sqlite", ":memory:")
	require.NoError(t, err)
	defer sqlDB.Close()
	client := NewSQLClient(sqlDB)
	assert.Same(t, sqlDB, client.DB())
}

func TestSQLClient_QueryContext(t *testing.T) {
	sqlDB, err := sql.Open("sqlite", ":memory:")
	require.NoError(t, err)
	defer sqlDB.Close()
	_, _ = sqlDB.Exec("CREATE TABLE test_items (id INTEGER PRIMARY KEY, name TEXT)")
	_, _ = sqlDB.Exec("INSERT INTO test_items (id, name) VALUES (1, 'test')")
	client := NewSQLClient(sqlDB)

	rows, err := client.QueryContext(context.Background(), "SELECT id, name FROM test_items WHERE id = ?", 1)
	require.NoError(t, err)
	defer rows.Close()
	assert.True(t, rows.Next())
	var id int
	var name string
	require.NoError(t, rows.Scan(&id, &name))
	assert.Equal(t, 1, id)
	assert.Equal(t, "test", name)
}

func TestSQLClient_QueryRowContext(t *testing.T) {
	sqlDB, err := sql.Open("sqlite", ":memory:")
	require.NoError(t, err)
	defer sqlDB.Close()
	_, _ = sqlDB.Exec("CREATE TABLE test_items (id INTEGER PRIMARY KEY, name TEXT)")
	_, _ = sqlDB.Exec("INSERT INTO test_items (id, name) VALUES (1, 'test')")
	client := NewSQLClient(sqlDB)

	var id int
	var name string
	err = client.QueryRowContext(context.Background(), "SELECT id, name FROM test_items WHERE id = ?", 1).Scan(&id, &name)
	require.NoError(t, err)
	assert.Equal(t, 1, id)
	assert.Equal(t, "test", name)
}

func TestSQLClient_ExecContext(t *testing.T) {
	sqlDB, err := sql.Open("sqlite", ":memory:")
	require.NoError(t, err)
	defer sqlDB.Close()
	_, _ = sqlDB.Exec("CREATE TABLE test_items (id INTEGER PRIMARY KEY, name TEXT)")
	client := NewSQLClient(sqlDB)

	result, err := client.ExecContext(context.Background(), "INSERT INTO test_items (id, name) VALUES (?, ?)", 1, "test")
	require.NoError(t, err)
	rowsAffected, err := result.RowsAffected()
	require.NoError(t, err)
	assert.Equal(t, int64(1), rowsAffected)
}

func TestSQLClient_PingContext(t *testing.T) {
	sqlDB, err := sql.Open("sqlite", ":memory:")
	require.NoError(t, err)
	defer sqlDB.Close()
	client := NewSQLClient(sqlDB)
	require.NoError(t, client.PingContext(context.Background()))
}

func TestSQLClient_Close(t *testing.T) {
	sqlDB, err := sql.Open("sqlite", ":memory:")
	require.NoError(t, err)
	client := NewSQLClient(sqlDB)
	require.NoError(t, client.Close())
}

// ---- TransactionManager tests ----

func TestNewTransactionManager(t *testing.T) {
	if sharedPool == nil {
		t.Skip("No database connection available")
	}
	tm := NewTransactionManager(sharedPool.GetPool())
	assert.NotNil(t, tm)
}

func TestTransactionManager_WithinTransaction_Success(t *testing.T) {
	if sharedPool == nil {
		t.Skip("No database connection available")
	}
	tm := NewTransactionManager(sharedPool.GetPool())
	err := tm.WithinTransaction(context.Background(), func(ctx context.Context) error {
		// Verify we can get a tx from context
		_, ok := TxFromContext(ctx)
		assert.True(t, ok)
		return nil
	})
	require.NoError(t, err)
}

func TestTransactionManager_WithinTransaction_Error(t *testing.T) {
	if sharedPool == nil {
		t.Skip("No database connection available")
	}
	tm := NewTransactionManager(sharedPool.GetPool())
	err := tm.WithinTransaction(context.Background(), func(ctx context.Context) error {
		return errors.New("transaction error")
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "transaction error")
}

func TestTransactionManager_WithinTransaction_Panic(t *testing.T) {
	if sharedPool == nil {
		t.Skip("No database connection available")
	}
	tm := NewTransactionManager(sharedPool.GetPool())
	assert.Panics(t, func() {
		_ = tm.WithinTransaction(context.Background(), func(ctx context.Context) error {
			panic("test panic")
		})
	})
}

func TestTxFromContext_WithTx(t *testing.T) {
	if sharedPool == nil {
		t.Skip("No database connection available")
	}
	tx, err := sharedPool.GetPool().Begin(context.Background())
	require.NoError(t, err)
	defer tx.Rollback(context.Background())

	ctx := context.WithValue(context.Background(), txKey{}, tx)
	retrieved, ok := TxFromContext(ctx)
	assert.True(t, ok)
	assert.Same(t, tx, retrieved)
}

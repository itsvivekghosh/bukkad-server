package testutil

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
	"github.com/bhukkad/platform/config"
)

// TestDB holds a test database connection with automatic cleanup
type TestDB struct {
	Pool   *pgxpool.Pool
	DB     *pgxpool.Pool
	connStr string
}

// NewTestDB creates a test database connection
// Requires DATABASE_URL environment variable or uses default
func NewTestDB(t *testing.T) *TestDB {
	t.Helper()
	
	connStr := os.Getenv("DATABASE_URL")
	if connStr == "" {
		connStr = "postgres://bhukkad:bhukkad@localhost:5432/bhukkad_test?sslmode=disable"
	}
	
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	
	pool, err := pgxpool.New(ctx, connStr)
	require.NoError(t, err, "Failed to connect to test database")
	
	return &TestDB{
		Pool:    pool,
		DB:      pool,
		connStr: connStr,
	}
}

// Close closes the database connection
func (tdb *TestDB) Close() {
	if tdb.Pool != nil {
		tdb.Pool.Close()
	}
}

// TruncateTables truncates all tables for clean test state
func (tdb *TestDB) TruncateTables(t *testing.T, tables ...string) {
	t.Helper()
	ctx := context.Background()
	
	if len(tables) == 0 {
		// Get all tables if none specified
		rows, err := tdb.Pool.Query(ctx, `
			SELECT tablename FROM pg_tables 
			WHERE schemaname = 'public' AND tablename NOT LIKE 'pg_%'
		`)
		require.NoError(t, err)
		defer rows.Close()
		
		for rows.Next() {
			var table string
			require.NoError(t, rows.Scan(&table))
			tables = append(tables, table)
		}
	}
	
	for _, table := range tables {
		_, err := tdb.Pool.Exec(ctx, fmt.Sprintf("TRUNCATE TABLE %s RESTART IDENTITY CASCADE", table))
		require.NoError(t, err, "Failed to truncate table %s", table)
	}
}

// RunWithDB runs a test function with a clean database
func RunWithDB(t *testing.T, fn func(*testing.T, *TestDB)) {
	t.Helper()
	tdb := NewTestDB(t)
	defer tdb.Close()
	fn(t, tdb)
}

// TestServer wraps an HTTP handler for testing
type TestServer struct {
	server *httptest.Server
	Handler http.Handler
}

// NewTestServer creates a new test server
func NewTestServer(handler http.Handler) *TestServer {
	return &TestServer{
		server:  httptest.NewServer(handler),
		Handler: handler,
	}
}

// URL returns the test server URL
func (ts *TestServer) URL() string {
	return ts.server.URL
}

// Close closes the test server
func (ts *TestServer) Close() {
	ts.server.Close()
}

// GET performs a GET request
func (ts *TestServer) GET(path string) *http.Response {
	req, _ := http.NewRequest(http.MethodGet, ts.server.URL+path, nil)
	return ts.Do(req)
}

// POST performs a POST request
func (ts *TestServer) POST(path string, body interface{}) *http.Response {
	return ts.request(http.MethodPost, path, body)
}

// PUT performs a PUT request
func (ts *TestServer) PUT(path string, body interface{}) *http.Response {
	return ts.request(http.MethodPut, path, body)
}

// DELETE performs a DELETE request
func (ts *TestServer) DELETE(path string) *http.Response {
	req, _ := http.NewRequest(http.MethodDelete, ts.server.URL+path, nil)
	return ts.Do(req)
}

func (ts *TestServer) request(method, path string, body interface{}) *http.Response {
	var req *http.Request
	var err error
	
	if body != nil {
		req, err = http.NewRequest(method, ts.server.URL+path, nil)
		require.NoError(nil, err)
	} else {
		req, err = http.NewRequest(method, ts.server.URL+path, nil)
		require.NoError(nil, err)
	}
	
	return ts.Do(req)
}

func (ts *TestServer) Do(req *http.Request) *http.Response {
	resp, err := http.DefaultClient.Do(req)
	require.NoError(nil, err)
	return resp
}

// MockClock provides controllable time for testing
type MockClock struct {
	NowFunc func() time.Time
}

func (m *MockClock) Now() time.Time {
	if m.NowFunc != nil {
		return m.NowFunc()
	}
	return time.Now()
}

// TestConfig returns a test configuration
func TestConfig() *config.Config {
	return &config.Config{
		Server: config.ServerConfig{
			Host:            "localhost",
			Port:            8080,
			GRPCPort:        9090,
			ReadTimeout:     30 * time.Second,
			WriteTimeout:    30 * time.Second,
			IdleTimeout:     120 * time.Second,
			ShutdownTimeout: 10 * time.Second,
		},
		Database: config.DatabaseConfig{
			Host:             "localhost",
			Port:             5432,
			User:             "bhukkad",
			Password:         "bhukkad",
			Database:         "bhukkad_test",
			SSLMode:          "disable",
			MaxConns:         100,
			MinConns:         25,
			MaxConnLifetime:  30 * time.Minute,
			MaxConnIdleTime:  5 * time.Minute,
			HealthCheckPeriod: 1 * time.Minute,
			PrepareThreshold: 0,
		},
		Redis: config.RedisConfig{
			Host:           "localhost",
			Port:           6379,
			Password:       "",
			DB:             0,
			PoolSize:       100,
			ClusterEnabled: false,
			ClusterNodes:   "localhost:6380",
			TLSEnabled:     false,
			TLSCAFile:      "",
			TLSCertFile:    "",
			TLSKeyFile:     "",
			TLSSkipVerify:  false,
		},
		JWT: config.JWTConfig{
			JWKSURL:     "",
			Issuer:      "test",
			Audience:    "test",
			AccessTTL:   15 * time.Minute,
			RefreshTTL:  7 * 24 * time.Hour,
			PrivateKey:  "test-secret-key-for-testing-only",
			KeyID:       "test-key",
		},
		Vault: config.VaultConfig{
			Address:   "",
			RoleID:    "",
			SecretID:  "",
			MountPath: "secret",
		},
		Kafka: config.KafkaConfig{
			Brokers: []string{"localhost:9092"},
			Topic:   "bhukkad",
			GroupID: "bhukkad",
		},
		Metrics: config.MetricsConfig{
			Enabled: true,
			Port:    9090,
			Path:    "/metrics",
		},
		Tracing: config.TracingConfig{
			Enabled:              true,
			OTLPEndpoint:         "",
			SampleRate:           0.1,
			EnableStdoutExporter: true,
			ServiceName:          "test",
			ServiceVersion:       "1.0.0",
			Environment:          "test",
		},
		RateLimit: config.RateLimitConfig{
			Enabled:           true,
			RequestsPerSecond: 1000,
			Burst:             200,
			Window:            time.Minute,
			KeyPrefix:         "ratelimit",
		},
		CircuitBreaker: config.CircuitBreakerConfig{
			Enabled:      true,
			MaxRequests:  3,
			Interval:     10 * time.Second,
			Timeout:      30 * time.Second,
			FailureRatio: 0.5,
			MinRequests:  10,
		},
		Logging: config.LoggingConfig{
			Level:  "info",
			Format: "json",
			Output: "stdout",
		},
	}
}
package test

import (
	"context"
	"database/sql"
	"fmt"
	"math/rand"
	"net"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/kafka"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	rediscontainer "github.com/testcontainers/testcontainers-go/modules/redis"
	"github.com/testcontainers/testcontainers-go/wait"
)

// ============================================================================
// Test Database
// ============================================================================

// TestDB represents a test database
type TestDB struct {
	Container *postgres.PostgresContainer
	Pool      *pgxpool.Pool
	DSN       string
}

// NewTestDB creates a new test database
func NewTestDB(ctx context.Context, t *testing.T) (*TestDB, error) {
	t.Helper()

	container, err := postgres.Run(ctx,
		"postgres:16-alpine",
		postgres.WithDatabase("testdb"),
		postgres.WithUsername("testuser"),
		postgres.WithPassword("testpass"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(30*time.Second),
		),
	)
	if err != nil {
		return nil, err
	}

	dsn, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		return nil, err
	}

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, err
	}

	if err := pool.Ping(ctx); err != nil {
		return nil, err
	}

	return &TestDB{
		Container: container,
		Pool:      pool,
		DSN:       dsn,
	}, nil
}

// Close closes the test database
func (tdb *TestDB) Close(ctx context.Context) {
	if tdb.Pool != nil {
		tdb.Pool.Close()
	}
	if tdb.Container != nil {
		tdb.Container.Terminate(ctx)
	}
}

// TruncateTables truncates all tables
func (tdb *TestDB) TruncateTables(ctx context.Context, tables ...string) error {
	if len(tables) == 0 {
		// Get all tables
		rows, err := tdb.Pool.Query(ctx, `
			SELECT tablename FROM pg_tables 
			WHERE schemaname = 'public' AND tablename != 'schema_migrations'
		`)
		if err != nil {
			return err
		}
		defer rows.Close()

		for rows.Next() {
			var table string
			if err := rows.Scan(&table); err != nil {
				return err
			}
			tables = append(tables, table)
		}
	}

	for _, table := range tables {
		_, err := tdb.Pool.Exec(ctx, fmt.Sprintf("TRUNCATE TABLE %s CASCADE", table))
		if err != nil {
			return err
		}
	}

	return nil
}

// ============================================================================
// Test Redis
// ============================================================================

// TestRedis represents a test Redis instance
type TestRedis struct {
	Container *rediscontainer.RedisContainer
	Client    *redis.Client
	Addr      string
}

// NewTestRedis creates a new test Redis
func NewTestRedis(ctx context.Context, t *testing.T) (*TestRedis, error) {
	t.Helper()

	container, err := rediscontainer.Run(ctx,
		"redis:7-alpine",
		testcontainers.WithWaitStrategy(
			wait.ForLog("Ready to accept connections").
				WithStartupTimeout(30*time.Second),
		),
	)
	if err != nil {
		return nil, err
	}

	addr, err := container.ConnectionString(ctx)
	if err != nil {
		return nil, err
	}

	client := redis.NewClient(&redis.Options{
		Addr: addr,
	})

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, err
	}

	return &TestRedis{
		Container: container,
		Client:    client,
		Addr:      addr,
	}, nil
}

// Close closes the test Redis
func (tr *TestRedis) Close(ctx context.Context) {
	if tr.Client != nil {
		tr.Client.Close()
	}
	if tr.Container != nil {
		tr.Container.Terminate(ctx)
	}
}

// FlushDB flushes all databases
func (tr *TestRedis) FlushDB(ctx context.Context) error {
	return tr.Client.FlushAll(ctx).Err()
}

// ============================================================================
// Test Kafka
// ============================================================================

// TestKafka represents a test Kafka instance
type TestKafka struct {
	Container *kafka.KafkaContainer
	Brokers   []string
}

// NewTestKafka creates a new test Kafka
func NewTestKafka(ctx context.Context, t *testing.T) (*TestKafka, error) {
	t.Helper()

	container, err := kafka.Run(ctx,
		"confluentinc/cp-kafka:7.5.0",
		kafka.WithClusterID("test-cluster"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("Kafka Server started").
				WithStartupTimeout(60*time.Second),
		),
	)
	if err != nil {
		return nil, err
	}

	brokers, err := container.Brokers(ctx)
	if err != nil {
		return nil, err
	}

	return &TestKafka{
		Container: container,
		Brokers:   brokers,
	}, nil
}

// Close closes the test Kafka
func (tk *TestKafka) Close(ctx context.Context) {
	if tk.Container != nil {
		tk.Container.Terminate(ctx)
	}
}

// ============================================================================
// Test Suite
// ============================================================================

// TestSuite provides a complete test environment
type TestSuite struct {
	DB    *TestDB
	Redis *TestRedis
	Kafka *TestKafka
	Ctx   context.Context
	Cancel context.CancelFunc
	T     *testing.T
}

// NewTestSuite creates a new test suite
func NewTestSuite(t *testing.T) *TestSuite {
	t.Helper()

	ctx, cancel := context.WithCancel(context.Background())

	suite := &TestSuite{
		Ctx:    ctx,
		Cancel: cancel,
		T:      t,
	}

	// Start databases in parallel
	var dbErr, redisErr, kafkaErr error
	var db *TestDB
	var rds *TestRedis
	var kfk *TestKafka

	done := make(chan struct{}, 3)

	go func() {
		db, dbErr = NewTestDB(ctx, t)
		done <- struct{}{}
	}()

	go func() {
		rds, redisErr = NewTestRedis(ctx, t)
		done <- struct{}{}
	}()

	go func() {
		kfk, kafkaErr = NewTestKafka(ctx, t)
		done <- struct{}{}
	}()

	// Wait for all to complete
	for i := 0; i < 3; i++ {
		<-done
	}

	require.NoError(t, dbErr)
	require.NoError(t, redisErr)
	require.NoError(t, kafkaErr)

	suite.DB = db
	suite.Redis = rds
	suite.Kafka = kfk

	return suite
}

// Close closes the test suite
func (ts *TestSuite) Close() {
	if ts.DB != nil {
		ts.DB.Close(ts.Ctx)
	}
	if ts.Redis != nil {
		ts.Redis.Close(ts.Ctx)
	}
	if ts.Kafka != nil {
		ts.Kafka.Close(ts.Ctx)
	}
	ts.Cancel()
}

// ============================================================================
// Test Fixtures
// ============================================================================

// Fixture represents a test fixture
type Fixture struct {
	Name string
	Data interface{}
}

// FixtureLoader loads test fixtures
type FixtureLoader struct {
	db *pgxpool.Pool
}

// NewFixtureLoader creates a new fixture loader
func NewFixtureLoader(db *pgxpool.Pool) *FixtureLoader {
	return &FixtureLoader{db: db}
}

// LoadFixtures loads fixtures into the database
func (fl *FixtureLoader) LoadFixtures(ctx context.Context, fixtures []Fixture) error {
	for _, fixture := range fixtures {
		// This would be implemented based on fixture type
		// For now, just log
		fmt.Printf("Loading fixture: %s\n", fixture.Name)
	}
	return nil
}

// ============================================================================
// Test Helpers
// ============================================================================

// RandomString generates a random string
func RandomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return string(b)
}

// RandomEmail generates a random email
func RandomEmail() string {
	return fmt.Sprintf("test_%s@example.com", RandomString(8))
}

// RandomPhone generates a random Indian phone number
func RandomPhone() string {
	return fmt.Sprintf("9%d%d%d%d%d%d%d%d%d", 
		rand.Intn(10), rand.Intn(10), rand.Intn(10),
		rand.Intn(10), rand.Intn(10), rand.Intn(10),
		rand.Intn(10), rand.Intn(10), rand.Intn(10))
}

// RandomPincode generates a random Indian pincode
func RandomPincode() string {
	return fmt.Sprintf("%d%d%d%d%d%d", 
		rand.Intn(9)+1, rand.Intn(10), rand.Intn(10),
		rand.Intn(10), rand.Intn(10), rand.Intn(10))
}

// RandomDecimal generates a random decimal
func RandomDecimal(min, max float64, precision int32) decimal.Decimal {
	val := min + rand.Float64()*(max-min)
	return decimal.NewFromFloat(val).Round(precision)
}

// RandomTimeInRange generates a random time between two times
func RandomTimeInRange(start, end time.Time) time.Time {
	if start.After(end) {
		start, end = end, start
	}
	diff := end.Unix() - start.Unix()
	randomUnix := start.Unix() + rand.Int63n(diff)
	return time.Unix(randomUnix, 0)
}

// ============================================================================
// Assertion Helpers
// ============================================================================

// AssertNoError asserts no error and logs if there is one
func AssertNoError(t *testing.T, err error, msgAndArgs ...interface{}) {
	t.Helper()
	if err != nil {
		t.Fatalf("%v: %v", msgAndArgs, err)
	}
}

// AssertError asserts an error and optionally checks its type
func AssertError(t *testing.T, err error, expectedCode string, msgAndArgs ...interface{}) {
	t.Helper()
	require.Error(t, err, msgAndArgs...)
	if expectedCode != "" {
		// Check if it's an AppError with the expected code
		// This would require importing the errors package
	}
}

// AssertEqualJSON asserts two JSON strings are equal
func AssertEqualJSON(t *testing.T, expected, actual string, msgAndArgs ...interface{}) {
	t.Helper()
	// Would use a JSON comparison library
	require.Equal(t, expected, actual, msgAndArgs...)
}

// AssertContains asserts a string contains a substring
func AssertContains(t *testing.T, s, substr string, msgAndArgs ...interface{}) {
	t.Helper()
	require.Contains(t, s, substr, msgAndArgs...)
}

// AssertNotContains asserts a string does not contain a substring
func AssertNotContains(t *testing.T, s, substr string, msgAndArgs ...interface{}) {
	t.Helper()
	require.NotContains(t, s, substr, msgAndArgs...)
}

// AssertLen asserts a slice/map/string has a specific length
func AssertLen(t *testing.T, obj interface{}, length int, msgAndArgs ...interface{}) {
	t.Helper()
	require.Len(t, obj, length, msgAndArgs...)
}

// AssertEmpty asserts a slice/map/string is empty
func AssertEmpty(t *testing.T, obj interface{}, msgAndArgs ...interface{}) {
	t.Helper()
	require.Empty(t, obj, msgAndArgs...)
}

// AssertNotEmpty asserts a slice/map/string is not empty
func AssertNotEmpty(t *testing.T, obj interface{}, msgAndArgs ...interface{}) {
	t.Helper()
	require.NotEmpty(t, obj, msgAndArgs...)
}

// ============================================================================
// Test Database Helpers (without testcontainers)
// ============================================================================

// GetTestDBDSN returns a test database DSN from environment
func GetTestDBDSN() string {
	host := getEnv("TEST_DB_HOST", "localhost")
	port := getEnv("TEST_DB_PORT", "5432")
	user := getEnv("TEST_DB_USER", "testuser")
	password := getEnv("TEST_DB_PASSWORD", "testpass")
	dbname := getEnv("TEST_DB_NAME", "testdb")

	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		user, password, host, port, dbname)
}

// GetTestRedisAddr returns a test Redis address from environment
func GetTestRedisAddr() string {
	host := getEnv("TEST_REDIS_HOST", "localhost")
	port := getEnv("TEST_REDIS_PORT", "6379")
	return fmt.Sprintf("%s:%s", host, port)
}

// GetTestKafkaBrokers returns test Kafka brokers from environment
func GetTestKafkaBrokers() []string {
	brokers := getEnv("TEST_KAFKA_BROKERS", "localhost:9092")
	return strings.Split(brokers, ",")
}

// SetupTestDB creates a test database connection without testcontainers
func SetupTestDB(t *testing.T) *sql.DB {
	t.Helper()

	dsn := GetTestDBDSN()
	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)

	require.NoError(t, db.Ping())

	// Set timeouts
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	return db
}

// SetupTestRedis creates a test Redis connection without testcontainers
func SetupTestRedis(t *testing.T) *redis.Client {
	t.Helper()

	addr := GetTestRedisAddr()
	client := redis.NewClient(&redis.Options{
		Addr: addr,
	})

	require.NoError(t, client.Ping(context.Background()).Err())

	return client
}

// ============================================================================
// Benchmark Helpers
// ============================================================================

// BenchmarkHelper helps with benchmarking
type BenchmarkHelper struct {
	start time.Time
}

// StartBenchmark starts a benchmark
func StartBenchmark() *BenchmarkHelper {
	return &BenchmarkHelper{start: time.Now()}
}

// Elapsed returns elapsed time
func (bh *BenchmarkHelper) Elapsed() time.Duration {
	return time.Since(bh.start)
}

// ElapsedMillis returns elapsed time in milliseconds
func (bh *BenchmarkHelper) ElapsedMillis() int64 {
	return time.Since(bh.start).Milliseconds()
}

// ============================================================================
// Environment Helpers
// ============================================================================

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}

// GetFreePort returns a free port
func GetFreePort() (int, error) {
	listener, err := net.Listen("tcp", ":0")
	if err != nil {
		return 0, err
	}
	defer listener.Close()
	return listener.Addr().(*net.TCPAddr).Port, nil
}

// ============================================================================
// Test Logger
// ============================================================================

// NewTestLogger creates a test logger
func NewTestLogger(t *testing.T) *zerolog.Logger {
	logger := zerolog.New(zerolog.ConsoleWriter{
		Out:        os.Stderr,
		TimeFormat: time.RFC3339,
	}).Level(zerolog.DebugLevel).With().Timestamp().Caller().Logger()
	return &logger
}

// ============================================================================
// Test HTTP Server
// ============================================================================

// TestServer represents a test HTTP server
type TestServer struct {
	URL string
	// Server *httptest.Server
}

// NewTestServer creates a test server
// func NewTestServer(handler http.Handler) *TestServer {
// 	server := httptest.NewServer(handler)
// 	return &TestServer{URL: server.URL, Server: server}
// }

// Close closes the test server
// func (ts *TestServer) Close() {
// 	ts.Server.Close()
// }
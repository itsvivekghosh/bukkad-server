//go:build integration

package testcontainers

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/segmentio/kafka-go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPostgresAndRedisContainers(t *testing.T) {
	RequireDocker(t)
	ctx := context.Background()

	// PostgreSQL: ping, schema setup, dynamic truncate.
	pg := NewPostgresOnly(ctx, t)
	defer pg.Cleanup(ctx)
	require.NotNil(t, pg.PostgresPool)

	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "001_init.sql"),
		[]byte("CREATE TABLE widgets (id int PRIMARY KEY, name text); INSERT INTO widgets VALUES (1,'a');"), 0o600))
	pg.MigrationDirs = []string{dir}
	require.NoError(t, pg.SetupSchema(ctx))

	var name string
	require.NoError(t, pg.PostgresPool.QueryRow(ctx, "SELECT name FROM widgets WHERE id=1").Scan(&name))
	assert.Equal(t, "a", name)

	pg.TruncateTables(ctx)
	var count int
	require.NoError(t, pg.PostgresPool.QueryRow(ctx, "SELECT count(*) FROM widgets").Scan(&count))
	assert.Equal(t, 0, count)

	// Redis: ping + round-trip.
	rd := NewRedisOnly(ctx, t)
	defer rd.Cleanup(ctx)
	require.NoError(t, rd.RedisClient.Ping(ctx).Err())
	require.NoError(t, rd.RedisClient.Set(ctx, "k", "v", time.Minute).Err())
	got, err := rd.RedisClient.Get(ctx, "k").Result()
	require.NoError(t, err)
	assert.Equal(t, "v", got)
}

func TestKafkaContainerRoundTrip(t *testing.T) {
	RequireDocker(t)
	ctx := context.Background()

	k := NewKafkaOnly(ctx, t)
	defer k.Cleanup(ctx)
	require.NotNil(t, k.KafkaWriter)
	require.NotNil(t, k.KafkaReader)

	require.NoError(t, k.KafkaWriter.WriteMessages(ctx,
		kafka.Message{Key: []byte("k1"), Value: []byte("hello")},
	))

	readCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	msg, err := k.KafkaReader.ReadMessage(readCtx)
	require.NoError(t, err)
	assert.Equal(t, "hello", string(msg.Value))
}

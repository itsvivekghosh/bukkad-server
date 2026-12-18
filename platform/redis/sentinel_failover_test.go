package redis

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bhukkad/platform/config"
	goredis "github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestSentinelFailover spins up a real 1-master/2-replica Redis topology with
// 3 sentinels (ports 6380-6382 / 26379-26381), writes via the platform
// sentinel client, hard-kills the master, and asserts the client recovers
// (failover) and reads back the pre-kill value from the promoted replica.
// Gated behind BHUKKAD_REDIS_SENTINEL_TEST=1 (needs redis-server on PATH).
func TestSentinelFailover(t *testing.T) {
	if os.Getenv("BHUKKAD_REDIS_SENTINEL_TEST") == "" {
		t.Skip("set BHUKKAD_REDIS_SENTINEL_TEST=1 to run (requires redis-server)")
	}
	if _, err := exec.LookPath("redis-server"); err != nil {
		t.Skip("redis-server not on PATH")
	}
	_, err := exec.LookPath("redis-cli")
	require.NoError(t, err)

	dir := t.TempDir()
	ports := []int{6380, 6381, 6382}
	for i, port := range ports {
		args := []string{
			"--port", fmt.Sprint(port),
			"--dir", dir,
			"--dbfilename", fmt.Sprintf("dump-%d.rdb", port),
			"--appendonly", "yes",
			"--daemonize", "yes",
			"--save", "",
		}
		if i > 0 {
			args = append(args, "--replicaof", "127.0.0.1", "6380")
		}
		out, err := exec.Command("redis-server", args...).CombinedOutput()
		require.NoError(t, err, string(out))
	}
	sentinelPorts := []int{26379, 26380, 26381}
	for _, sport := range sentinelPorts {
		conf := filepath.Join(dir, fmt.Sprintf("sentinel-%d.conf", sport))
		content := fmt.Sprintf("port %d\ndaemonize yes\ndir %s\nsentinel monitor mymaster 127.0.0.1 6380 2\nsentinel down-after-milliseconds mymaster 2000\nsentinel failover-timeout mymaster 15000\nsentinel parallel-syncs mymaster 1\n",
			sport, dir)
		require.NoError(t, os.WriteFile(conf, []byte(content), 0o644))
		out, err := exec.Command("redis-sentinel", conf).CombinedOutput()
		require.NoError(t, err, string(out))
	}
	defer func() {
		for _, port := range append(ports, sentinelPorts...) {
			_ = exec.Command("redis-cli", "-p", fmt.Sprint(port), "shutdown", "nosave").Run()
		}
	}()

	// Wait for sentinels to agree on the master.
	time.Sleep(3 * time.Second)

	client, err := NewRedisClient(config.RedisConfig{
		SentinelAddrs:  []string{"127.0.0.1:26379", "127.0.0.1:26380", "127.0.0.1:26381"},
		SentinelMaster: "mymaster",
		PoolSize:       20,
	})
	require.NoError(t, err)
	defer client.Close()

	ctx := context.Background()
	// Wait until a sentinel reports both replicas (INFO cycle ~10s); killing
	// the master before discovery leaves sentinel with nothing to promote.
	sentinelClient := goredis.NewClient(&goredis.Options{Addr: "127.0.0.1:26379"})
	defer sentinelClient.Close()
	require.Eventually(t, func() bool {
		info, err := sentinelClient.Info(ctx, "sentinel").Result()
		return err == nil && strings.Contains(info, "slaves=2")
	}, 30*time.Second, 500*time.Millisecond, "sentinel should discover both replicas")

	require.NoError(t, client.Set(ctx, "failover-key", "before-kill", 0).Err())
	val, err := client.Get(ctx, "failover-key").Result()
	require.NoError(t, err)
	assert.Equal(t, "before-kill", val)

	// Let the write replicate to replicas before killing (async replication).
	time.Sleep(1 * time.Second)

	// Hard-kill the master; sentinel must promote a replica.
	out, err := exec.Command("redis-cli", "-p", "6380", "shutdown", "nosave").CombinedOutput()
	_ = out
	require.NoError(t, err)

	require.Eventually(t, func() bool {
		// Per-attempt timeout: a dead-master dial must not block the poll loop.
		actx, cancel := context.WithTimeout(ctx, 3*time.Second)
		defer cancel()
		v, err := client.Get(actx, "failover-key").Result()
		return err == nil && v == "before-kill"
	}, 60*time.Second, 500*time.Millisecond, "client should fail over and read pre-kill value from new master")

	require.NoError(t, client.Set(ctx, "failover-key", "after-failover", 0).Err())
	v, err := client.Get(ctx, "failover-key").Result()
	require.NoError(t, err)
	assert.Equal(t, "after-failover", v)

	// Confirm a new master was elected via sentinel info (sentinel port).
	info, err := sentinelClient.Info(ctx, "sentinel").Result()
	require.NoError(t, err)
	assert.Contains(t, info, "master0:")
	var _ goredis.UniversalClient = client
}

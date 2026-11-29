package datasource

import (
	"context"
	"testing"
	"time"
)

func TestConfig(t *testing.T) {
	cfg := &Config{
		Host:            "localhost",
		Port:            5432,
		Database:        "testdb",
		Username:        "testuser",
		Password:        "testpass",
		SSLMode:         "disable",
		MaxOpenConns:    10,
		MaxIdleConns:    5,
		ConnMaxLifetime: time.Hour,
		ConnMaxIdleTime: 30 * time.Minute,
	}
	if cfg.Host != "localhost" {
		t.Fatalf("expected localhost, got %s", cfg.Host)
	}
	if cfg.Port != 5432 {
		t.Fatalf("expected port 5432, got %d", cfg.Port)
	}
}

func TestReadReplicaProperties(t *testing.T) {
	props := &ReadReplicaProperties{
		Enabled:             true,
		MaxLag:              5 * time.Second,
		RoutingStrategy:     "latency",
		HealthCheckInterval: 10 * time.Second,
	}
	if !props.Enabled {
		t.Fatal("expected enabled true")
	}
}

func TestReplicaRoutingConfig(t *testing.T) {
	config := &ReplicaRoutingConfig{
		Enabled:           true,
		MaxLag:            5 * time.Second,
		Strategy:          "latency",
		FailoverToPrimary: true,
	}
	if !config.Enabled {
		t.Fatal("expected enabled true")
	}
}

func TestReplicaRoutingProperties(t *testing.T) {
	props := &ReplicaRoutingProperties{
		Enabled:            true,
		MaxLag:             "5s",
		HealthCheckInterval: "10s",
		Strategy:           "latency",
		FailoverToPrimary:  true,
	}
	if !props.Enabled {
		t.Fatal("expected enabled true")
	}
}

func TestPgBouncerProperties(t *testing.T) {
	props := NewPgBouncerProperties()
	if props == nil {
		t.Fatal("expected non-nil properties")
	}
	if props.Enabled {
		t.Fatal("expected disabled by default")
	}
}

func TestPgBouncerDataSourceConfig(t *testing.T) {
	config := &PgBouncerDataSourceConfig{
		Properties: NewPgBouncerProperties(),
	}
	if config.Properties == nil {
		t.Fatal("expected non-nil properties")
	}
}

func TestPgBouncerMetricsCollector(t *testing.T) {
	collector := NewPgBouncerMetricsCollector()
	if collector == nil {
		t.Fatal("expected non-nil collector")
	}
	collector.RecordRequest()
	collector.RecordWaitTime(5 * time.Millisecond)
	collector.SetPoolUsage(0.75)

	requests, waitTime, poolUsage := collector.GetMetrics()
	if requests != 1 {
		t.Fatalf("expected 1 request, got %d", requests)
	}
	if waitTime != 5*time.Millisecond {
		t.Fatalf("expected 5ms wait time, got %v", waitTime)
	}
	if poolUsage != 0.75 {
		t.Fatalf("expected 0.75 pool usage, got %f", poolUsage)
	}
}

func TestShard(t *testing.T) {
	shard := &Shard{
		ID:       "shard-1",
		Name:     "primary",
		Host:     "localhost",
		Port:     5432,
		Database: "testdb",
		Weight:   100,
		Active:   true,
	}
	if shard.ID != "shard-1" {
		t.Fatalf("expected shard-1, got %s", shard.ID)
	}
	if !shard.Active {
		t.Fatal("expected active true")
	}
}

func TestShardRouter(t *testing.T) {
	router := NewShardRouter()
	if router == nil {
		t.Fatal("expected non-nil router")
	}

	router.RegisterShard(&Shard{ID: "shard-1", Host: "localhost", Port: 5432, Database: "db1", Active: true})
	router.RegisterShard(&Shard{ID: "shard-2", Host: "localhost", Port: 5432, Database: "db2", Active: true})

	shard, ok := router.GetShard("shard-1")
	if !ok {
		t.Fatal("expected shard-1")
	}
	if shard.ID != "shard-1" {
		t.Fatalf("expected shard-1, got %s", shard.ID)
	}

	if _, ok := router.GetShard("shard-3"); ok {
		t.Fatal("expected shard-3 not found")
	}

	shards := router.GetAllShards()
	if len(shards) != 2 {
		t.Fatalf("expected 2 active shards, got %d", len(shards))
	}

	routed := router.RouteByKey("test-key")
	if routed == nil {
		t.Fatal("expected routed shard")
	}
}

func TestDynamicHikariPoolConfig(t *testing.T) {
	config := NewDynamicHikariPoolConfig()
	if config.GetMaxOpenConns() != 20 {
		t.Fatalf("expected max open conns 20, got %d", config.GetMaxOpenConns())
	}
	if config.GetMaxIdleConns() != 10 {
		t.Fatalf("expected max idle conns 10, got %d", config.GetMaxIdleConns())
	}

	config.SetMaxOpenConns(50)
	if config.GetMaxOpenConns() != 50 {
		t.Fatalf("expected max open conns 50, got %d", config.GetMaxOpenConns())
	}
	config.SetMaxIdleConns(20)
	if config.GetMaxIdleConns() != 20 {
		t.Fatalf("expected max idle conns 20, got %d", config.GetMaxIdleConns())
	}
}

func TestReplicaLagMetrics(t *testing.T) {
	metrics := NewReplicaLagMetrics()
	if metrics == nil {
		t.Fatal("expected non-nil metrics")
	}

	metrics.RecordLag("replica-1", 100*time.Millisecond)
	metrics.RecordLag("replica-2", 200*time.Millisecond)

	if lag := metrics.GetLag("replica-1"); lag != 100*time.Millisecond {
		t.Fatalf("expected 100ms lag, got %v", lag)
	}
	if lag := metrics.GetLag("replica-2"); lag != 200*time.Millisecond {
		t.Fatalf("expected 200ms lag, got %v", lag)
	}
	if maxLag := metrics.GetMaxLag(); maxLag != 200*time.Millisecond {
		t.Fatalf("expected max lag 200ms, got %v", maxLag)
	}
	if avgLag := metrics.GetAvgLag(); avgLag != 150*time.Millisecond {
		t.Fatalf("expected avg lag 150ms, got %v", avgLag)
	}
}

func TestWriteFenceContext(t *testing.T) {
	ctx := NewWriteFenceContext()
	if ctx == nil {
		t.Fatal("expected non-nil fence context")
	}

	fence1 := ctx.NextFence()
	if fence1 != 1 {
		t.Fatalf("expected fence 1, got %d", fence1)
	}
	fence2 := ctx.NextFence()
	if fence2 != 2 {
		t.Fatalf("expected fence 2, got %d", fence2)
	}

	if fence, ok := ctx.GetFence("global"); !ok || fence != 2 {
		t.Fatalf("expected fence 2 for global, got %d, ok=%v", fence, ok)
	}

	ctx.SetFence("custom", 100)
	if fence, ok := ctx.GetFence("custom"); !ok || fence != 100 {
		t.Fatalf("expected fence 100 for custom, got %d, ok=%v", fence, ok)
	}
}

func TestReadReplicaContext(t *testing.T) {
	context := &ReadReplicaContext{
		replicas: make([]*ReplicaInfo, 0),
	}
	if context == nil {
		t.Fatal("expected non-nil context")
	}
}

func TestReadReplicaSelector(t *testing.T) {
	selector := NewLatencyAwareReplicaSelector(nil, nil)
	if selector == nil {
		t.Fatal("expected non-nil selector")
	}

	primary, err := selector.Select(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if primary != nil {
		t.Fatal("expected nil primary when no replicas configured")
	}
}

func TestReadReplicaRoutingDataSource(t *testing.T) {
	selector := NewLatencyAwareReplicaSelector(nil, nil)
	ds := NewReadReplicaRoutingDataSource(nil, selector)
	if ds == nil {
		t.Fatal("expected non-nil data source")
	}

	ds.SetUseReplica(false)
	client, err := ds.GetClient(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if client != nil {
		t.Fatal("expected nil client when useReplica is false")
	}
}

func TestReadReplicaAspect(t *testing.T) {
	aspect := NewReadReplicaAspect()
	if aspect == nil {
		t.Fatal("expected non-nil aspect")
	}
}

func TestUseReadReplica(t *testing.T) {
	method := NewUseReadReplica()
	if method == nil {
		t.Fatal("expected non-nil UseReadReplica")
	}
}

func TestLatencyAwareReplicaSelector_ReportLag(t *testing.T) {
	selector := NewLatencyAwareReplicaSelector(nil, nil)
	selector.ReportLag("replica-1", 50*time.Millisecond)
}

func TestLatencyAwareReplicaSelector_MarkUnhealthy(t *testing.T) {
	selector := NewLatencyAwareReplicaSelector(nil, nil)
	selector.MarkUnhealthy("replica-1")
}

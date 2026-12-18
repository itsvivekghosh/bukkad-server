package database

import (
	"context"
	"testing"

	"github.com/bhukkad/platform/database/readreplica"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestPoolForContext(t *testing.T) {
	primary := &pgxpool.Pool{}
	replica := &pgxpool.Pool{}
	p := &Pool{pool: primary}
	p.WithReplicaPool(&Pool{pool: replica})

	if got := p.PoolForContext(context.Background()); got != primary {
		t.Fatalf("background ctx: want primary")
	}
	ctx := readreplica.WithReadReplica(context.Background())
	if got := p.PoolForContext(ctx); got != replica {
		t.Fatalf("read-replica ctx: want replica")
	}
	// Without replica attached, read ctx still falls back to primary.
	p2 := &Pool{pool: primary}
	if got := p2.PoolForContext(ctx); got != primary {
		t.Fatalf("no replica: want primary fallback")
	}
}

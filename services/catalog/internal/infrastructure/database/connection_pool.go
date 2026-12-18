package database

import (
	"context"
	"os"
	"time"

	"github.com/bhukkad/platform/database/readreplica"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Config struct {
	Host            string        `mapstructure:"host"`
	Port            int           `mapstructure:"port"`
	User            string        `mapstructure:"user"`
	Password        string        `mapstructure:"password"`
	Name            string        `mapstructure:"name"`
	SSLMode         string        `mapstructure:"ssl_mode"`
	MaxConns        int32         `mapstructure:"max_conns"`
	MinConns        int32         `mapstructure:"min_conns"`
	MaxConnLifetime time.Duration `mapstructure:"max_conn_lifetime"`
	MaxConnIdleTime time.Duration `mapstructure:"max_conn_idle_time"`
}

type Pool struct {
	pool    *pgxpool.Pool
	replica *pgxpool.Pool
}

// WithReplicaPool attaches a read-replica pool used by PoolForContext
// when the context carries the read-replica marker (set for GET/HEAD).
func (p *Pool) WithReplicaPool(r *Pool) {
	if r != nil {
		p.replica = r.pool
	}
}

// PoolForContext returns the replica pool for read-marked contexts,
// otherwise the primary pool. Writes must keep using GetPool().
func (p *Pool) PoolForContext(ctx context.Context) *pgxpool.Pool {
	if p.replica != nil && readreplica.ShouldUseReadReplica(ctx) {
		return p.replica
	}
	return p.pool
}

func NewPool(ctx context.Context, cfg Config) (*Pool, error) {
	dsn := buildDSN(cfg)
	poolConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, err
	}
	poolConfig.MaxConns = cfg.MaxConns
	poolConfig.MinConns = cfg.MinConns
	poolConfig.MaxConnLifetime = cfg.MaxConnLifetime
	poolConfig.MaxConnIdleTime = cfg.MaxConnIdleTime
	poolConfig.HealthCheckPeriod = time.Minute
	if poolConfig.ConnConfig.RuntimeParams == nil {
		poolConfig.ConnConfig.RuntimeParams = map[string]string{}
	}
	if _, ok := poolConfig.ConnConfig.RuntimeParams["statement_timeout"]; !ok {
		poolConfig.ConnConfig.RuntimeParams["statement_timeout"] = "5000"
	}
	if _, ok := poolConfig.ConnConfig.RuntimeParams["lock_timeout"]; !ok {
		poolConfig.ConnConfig.RuntimeParams["lock_timeout"] = "2000"
	}
	if os.Getenv("PGBOUNCER_TRANSACTION_MODE") == "true" {
		poolConfig.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol
	}
	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return &Pool{pool: pool}, nil
}

func buildDSN(cfg Config) string {
	sslMode := cfg.SSLMode
	if sslMode == "" {
		sslMode = "disable"
	}
	return "host=" + cfg.Host + " port=" + itoa(cfg.Port) + " user=" + cfg.User + " password=" + cfg.Password + " dbname=" + cfg.Name + " sslmode=" + sslMode
}
func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var buf [12]byte
	pos := len(buf)
	neg := i < 0
	if neg {
		i = -i
	}
	for i > 0 {
		pos--
		buf[pos] = byte('0' + i%10)
		i /= 10
	}
	if neg {
		pos--
		buf[pos] = '-'
	}
	return string(buf[pos:])
}

func (p *Pool) GetPool() *pgxpool.Pool                { return p.pool }
func (p *Pool) Close()                                { p.pool.Close() }
func (p *Pool) HealthCheck(ctx context.Context) error { return p.pool.Ping(ctx) }
func (p *Pool) Stats() *pgxpool.Stat                  { return p.pool.Stat() }

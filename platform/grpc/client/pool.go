package client

import (
	"context"
	"sync"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/connectivity"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/keepalive"
)

type ClientPool struct {
	target    string
	opts      []grpc.DialOption
	pool      chan *grpc.ClientConn
	maxConns  int
	mu        sync.Mutex
	closed    bool
	healthTicker *time.Ticker
}

type PoolConfig struct {
	Target           string
	MaxConns         int
	MinConns         int
	DialOptions      []grpc.DialOption
	HealthCheckInterval time.Duration
	IdleTimeout      time.Duration
}

func NewClientPool(cfg PoolConfig) (*ClientPool, error) {
	if cfg.MaxConns <= 0 {
		cfg.MaxConns = 10
	}
	if cfg.MinConns <= 0 {
		cfg.MinConns = 1
	}
	if cfg.HealthCheckInterval <= 0 {
		cfg.HealthCheckInterval = 30 * time.Second
	}
	if cfg.IdleTimeout <= 0 {
		cfg.IdleTimeout = 5 * time.Minute
	}

	defaultOpts := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithKeepaliveParams(keepalive.ClientParameters{
			Time:                10 * time.Second,
			Timeout:             3 * time.Second,
			PermitWithoutStream: true,
		}),
		grpc.WithDefaultCallOptions(
			grpc.MaxCallRecvMsgSize(1024 * 1024 * 10),
			grpc.MaxCallSendMsgSize(1024 * 1024 * 10),
		),
	}

	opts := append(defaultOpts, cfg.DialOptions...)

	pool := &ClientPool{
		target:    cfg.Target,
		opts:      opts,
		pool:      make(chan *grpc.ClientConn, cfg.MaxConns),
		maxConns:  cfg.MaxConns,
	}

	// Pre-create minimum connections
	for i := 0; i < cfg.MinConns; i++ {
		conn, err := grpc.DialContext(context.Background(), cfg.Target, opts...)
		if err != nil {
			// Close already created connections
			close(pool.pool)
			for conn := range pool.pool {
				conn.Close()
			}
			return nil, err
		}
		pool.pool <- conn
	}

	// Start health check
	pool.healthTicker = time.NewTicker(cfg.HealthCheckInterval)
	go pool.healthCheck(cfg.IdleTimeout)

	return pool, nil
}

func (p *ClientPool) Get(ctx context.Context) (*grpc.ClientConn, error) {
	select {
	case conn := <-p.pool:
		// Check if connection is healthy
		if conn.GetState() == connectivity.Shutdown || conn.GetState() == connectivity.TransientFailure {
			conn.Close()
			return p.createConnection(ctx)
		}
		return conn, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		// Pool is empty, create new connection if under max
		p.mu.Lock()
		if len(p.pool) < p.maxConns {
			p.mu.Unlock()
			return p.createConnection(ctx)
		}
		p.mu.Unlock()
		
		// Wait for available connection
		select {
		case conn := <-p.pool:
			if conn.GetState() == connectivity.Shutdown || conn.GetState() == connectivity.TransientFailure {
				conn.Close()
				return p.createConnection(ctx)
			}
			return conn, nil
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}

func (p *ClientPool) createConnection(ctx context.Context) (*grpc.ClientConn, error) {
	conn, err := grpc.DialContext(ctx, p.target, p.opts...)
	if err != nil {
		return nil, err
	}
	return conn, nil
}

func (p *ClientPool) Put(conn *grpc.ClientConn) {
	if p.closed {
		conn.Close()
		return
	}
	
	select {
	case p.pool <- conn:
	default:
		// Pool is full, close the connection
		conn.Close()
	}
}

func (p *ClientPool) healthCheck(idleTimeout time.Duration) {
	for range p.healthTicker.C {
		p.mu.Lock()
		if p.closed {
			p.mu.Unlock()
			return
		}
		
		// Check idle connections
		for len(p.pool) > 0 {
			select {
			case conn := <-p.pool:
				if conn.GetState() == connectivity.Shutdown || conn.GetState() == connectivity.TransientFailure {
					conn.Close()
					continue
				}
				// Check idle time (simplified - in production, track last used time)
				p.pool <- conn
			default:
				// Pool is empty
			}
		}
		p.mu.Unlock()
	}
}

func (p *ClientPool) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	
	if p.closed {
		return nil
	}
	p.closed = true
	
	if p.healthTicker != nil {
		p.healthTicker.Stop()
	}
	
	close(p.pool)
	for conn := range p.pool {
		conn.Close()
	}
	return nil
}

func (p *ClientPool) Stats() PoolStats {
	return PoolStats{
		MaxConns:     p.maxConns,
		CurrentConns: len(p.pool),
		Closed:       p.closed,
	}
}

type PoolStats struct {
	MaxConns     int
	CurrentConns int
	Closed       bool
}
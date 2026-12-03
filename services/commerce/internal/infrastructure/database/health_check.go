package database

import (
	"context"
	"time"
)

type HealthChecker struct { pool PoolInterface; timeout time.Duration }
type PoolInterface interface { HealthCheck(ctx context.Context) error }
func NewHealthChecker(pool PoolInterface, timeout time.Duration) *HealthChecker { return &HealthChecker{pool: pool, timeout: timeout} }
func (hc *HealthChecker) Liveness(ctx context.Context) error { ctx, cancel := context.WithTimeout(ctx, hc.timeout); defer cancel(); return hc.pool.HealthCheck(ctx) }
func (hc *HealthChecker) Readiness(ctx context.Context) error { ctx, cancel := context.WithTimeout(ctx, hc.timeout); defer cancel(); return hc.pool.HealthCheck(ctx) }
func (hc *HealthChecker) Ready(ctx context.Context) bool { return hc.Readiness(ctx) == nil }
func (hc *HealthChecker) Live(ctx context.Context) bool { return hc.Liveness(ctx) == nil }

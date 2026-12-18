# Capacity Plan — 10K TPS Go-Live (estimates; validate on staging)

Measured locally (single box, all services + Postgres/Redis/Kafka on one host):
smoke profile 20 VUs → 1,436 orders in 2 min (think-time capped, ~12 orders/s
offered), order p99 19.7 ms, HTTP p99 69 ms, 0% errors. This proves the flow,
not the ceiling — per-instance throughput must be measured on staging-shaped
infra with `K6_PROFILE=full` (`tests/load/k6/order-creation-10k.js`).

## Sizing model (per order creation)

| Hop | DB/Redis ops | Notes |
|---|---|---|
| Gateway → identity (verify) | JWKS cached in-process | No DB on hot path after warmup |
| Gateway → catalog (menu) | 0–1 (ML cache L1/L2) | Batch endpoints; replica reads |
| Gateway → commerce (create) | ~3–5 writes + reads | PgBouncer transaction pooling in front of Patroni primary |
| Kafka events | 1–3 publishes (async) | Outbox relay; broker-bound, not request-bound |

## Starting point for 10K TPS (≈167 orders/s, ~1,700 total req/s with reads)

| Component | Instances | Size (vCPU/RAM) | Key settings |
|---|---|---|---|
| gateway | 3 | 4 / 8 GiB | DB pool 500 via PgBouncer; HTTP transport 500 idle |
| commerce | 4 | 4 / 8 GiB | DB pool 500 via PgBouncer; breaker thresholds default |
| catalog | 3 | 4 / 8 GiB | Replica reads (HAProxy :5001); ML cache warm |
| identity | 2 | 2 / 4 GiB | JWKS cached; denylist Redis |
| engagement/admin/notification/tenant/auth/platform-lib | 1–2 each | 2 / 4 GiB | — |
| PostgreSQL (Patroni) | 3 nodes | 8 / 32 GiB, NVMe | `max_connections=200` per node behind PgBouncer (transaction mode); `shared_buffers=8GB` |
| PgBouncer | 1 per AZ | 2 / 4 GiB | transaction pooling, `pool_size` ≥ 400 |
| Redis (Sentinel) | 1M+2R+3S | 4 / 16 GiB master | `REDIS_SENTINEL_ADDRS`, `REDIS_SENTINEL_MASTER=mymaster` |
| Kafka KRaft | 3 brokers | 4 / 16 GiB | RF=3, minISR=2 |

Connection math: 12 app instances × 500 pool = 6,000 client conns → PgBouncer
(transaction mode) multiplexes onto ≤200 server conns per Patroni node. Never
point app pools straight at Patroni at this scale.

## Scaling triggers (from /metrics)

- `http_server_request_duration_seconds` p99 > 100 ms sustained → add instances of the owning service.
- `http_request_queue_depth` > 50% of cap → add instances (backpressure shedding starts at cap).
- PgBouncer `cl_waiting` > 0 sustained → raise pool or add app instances carefully (server conns are the scarce resource).
- Redis memory > 70% → shard by DB or add replicas for reads; sentinel failover target < 2 s client-visible (verify in staging chaos run).

## Validation gates before go-live

1. `K6_PROFILE=full` on staging-shaped infra: p99 < 100 ms, error rate < 0.1% for 30 min at target TPS.
2. Chaos smoke (`tests/chaos/local-chaos-smoke.sh`) + DB failover drill on the HA topology (`docker-compose.ha.yml`): Patroni leader switch < 5 s app-visible, Redis sentinel failover < 2 s, zero order loss (outbox relay drains).
3. 4-hour soak with CPU/mem/DB/Redis dashboards captured; no leak (heap trend flat after GC).

## 50K / 100K TPS notes

Linear instance scaling until PgBouncer/Postgres write throughput saturates
(single-primary writes). Beyond ~20–30K orders/s sustained writes, shard
commerce by tenant/region or move order writes to a dedicated write-optimized
store; reads scale via replicas + ML cache. Kafka producers are async (outbox)
and scale horizontally to 3→5 brokers.

## Measured locally (2026-12-15, single 8-core box, PG+Redis+Kafka co-located)

k6 `order-creation-10k.js`, profile `load` (300 VUs, minimal think time):

| Offered | Result |
|---|---|
| ~2,158 orders/s offered, commerce IP limiter at 100k/min | 414,399 created (70%), 29.6% shed by limiter (working as configured) |
| ~1,946 orders/s sustained, limiter raised for test | **530,958 created, 1 failed (99.9998%)**, median 9.4 ms, p95 113 ms, **p99 233 ms** |
| Smoke (20 VUs, realistic think time) | 1,436 orders, 100% success, order p99 19.7 ms |

Interpretation: single-box ceiling ≈ 1,950 orders/s saturated (p99 233 ms);
≈1,000 orders/s keeps p99 < 100 ms on this hardware. Postgres was not
connection-bound (`max_connections=1000`, ~6 idle). The bottleneck is shared
CPU across all tiers + load generator. **10K orders/s therefore requires the
multi-instance topology above** — validate with `K6_PROFILE=full` on
staging-shaped infra (separate DB/Redis/Kafka hosts) before go-live; do not
extrapolate this laptop result.

## Prod compose HA merge (2026-12-15)

`docker-compose.prod.yml` now contains the executed HA topology (validated with `docker compose config`):
- `postgres` service = HAProxy (primary :5000) in front of Patroni×3 + etcd×3; PgBouncer upstream updated to `host=postgres port=5000`; app DATABASE_URLs unchanged (via PgBouncer).
- `redis` = master; `redis-r1/r2` replicas; `redis-sentinel-1..3` (IP-rendered sentinel.conf entrypoint — Alpine sentinel cannot resolve Docker DNS names at config parse, verified live). Apps get `REDIS_SENTINEL_ADDRS`/`REDIS_SENTINEL_MASTER=mymaster`; platform + gateway clients support failover.
- `kafka`+`kafka-2`+`kafka-3` KRaft (no Zookeeper), RF=3/minISR=2; app `KAFKA_BROKERS` updated to all three.
- `vault` service (hashicorp/vault:1.17, Raft file storage, `infra/vault/vault.hcl`, IPC_LOCK) — single-node Raft; scale to 3–5 peers + auto-unseal for prod quorum. Identity loads JWT signing key from Vault when `VAULT_ADDR` is set.
- Patroni image builds from `infra/patroni/Dockerfile` (`bhukkad-patroni:16`) — publish by digest to your registry before deploy; do not rely on a locally-built image.

# Runbook Index — Alert → Action Map

| Alert / signal | First checks | Runbook / script |
|---|---|---|
| 5xx spike on gateway | `grep ERROR logs/gateway`, check breaker state, downstream health | `tests/runbooks/incident-response.md` |
| Order creation p99 > 100 ms | `/metrics` duration histogram per service; PgBouncer `cl_waiting`; DB active sessions | `docs/CAPACITY_PLAN_10K_TPS.md` (scaling triggers) |
| DB primary unreachable | Patroni REST `:8008` leader election; HAProxy `:5000` | `docker-compose.ha.yml` topology; Patroni failover drill |
| Redis unavailable / sentinel failover | `SENTINEL masters` on :26379; app `REDIS_SENTINEL_*` env | Sentinel auto-failover; clients use `NewFailoverClient` |
| Kafka broker loss | KRaft voter quorum (2/3), ISR shrink | Broker restart; RF=3/minISR=2 tolerates 1 loss |
| Token binding mismatch spike | Check services sharing `JWT_BINDING_*` env; fingerprint issuance at identity login | `platform/auth/middleware.go` (`TOKEN_BINDING_MISMATCH`) |
| Account lockout complaints | `gateway:lockout:*` keys (now email+IP scoped) | `redis-cli DEL` the specific email key |
| Chaos drill | Freeze/kill a service locally | `tests/chaos/local-chaos-smoke.sh` |

Drill cadence: monthly chaos smoke + Patroni/Redis failover game-day before major releases.

# Bhukkad Backend — Gap Fixes for 10K Production Readiness

**Version:** 1.0  
**Date:** 2026-12-25  
**Scope:** All 18 identified gaps (G1–G18) blocking 10,000 TPS production readiness  
**Target:** Transform the current ~2,000–3,000 orders/second capacity to sustain **10,000 TPS**  
**Prerequisite:** Read `docs/RECOMMENDATIONS_10K_TPS_PHASES.md` for full capacity planning context

---

## Table of Contents

1. [Executive Summary](#1-executive-summary)
2. [Gap Inventory: G1–G18 Resolution Status](#2-gap-inventory-g1-g18-resolution-status)
3. [Phase Overview Roadmap](#3-phase-overview-roadmap)
4. [Phase A — Critical Infrastructure Fixes (Weeks 1–2)](#phase-a--critical-infrastructure-fixes-weeks-1-2)
5. [Phase B — Service Scaling & Resource Tuning (Weeks 2–3)](#phase-b--service-scaling--resource-tuning-weeks-2-3)
6. [Phase C — Database Scaling & HA (Weeks 3–4)](#phase-c--database-scaling--ha-weeks-3-4)
7. [Phase D — Notification & External Provider Scaling (Weeks 4–5)](#phase-d--notification--external-provider-scaling-weeks-4-5)
8. [Phase E — Edge, Security & Observability (Weeks 5–6)](#phase-e--edge-security--observability-weeks-5-6)
9. [Phase F — WebSocket & Bidirectional Support (Week 7)](#phase-f--websocket--bidirectional-support-week-7)
10. [Phase G — Load Testing, Validation & Go-Live (Week 8)](#phase-g--load-testing-validation--go-live-week-8)
11. [Per-Gap Detailed Fix Reference](#11-per-gap-detailed-fix-reference)
12. [Rollback Plan](#12-rollback-plan)
13. [Appendix A — Configuration Templates](#appendix-a--configuration-templates)
14. [Appendix B — Environment Variable Changes](#appendix-b--environment-variable-changes)

---

## 1. Executive Summary

### 1.1 Current State

| Metric | Current Value | Target Value | Gap |
|--------|--------------|--------------|-----|
| Sustainable order TPS | ~2,000–3,000 | 10,000 | 4× |
| Commerce replicas | 3 | 6–8 | +3–5 |
| Commerce memory | 512 MB | 1–2 GB | +1–1.5 GB |
| Gateway replicas | 3 | 6–8 | +3–5 |
| Gateway memory | 512 MB | 1–2 GB | +1–1.5 GB |
| Catalog replicas | 3 | 4–6 | +1–3 |
| Notification replicas | 2 | 4–6 | +2–4 |
| DB max connections (commerce) | 200 | 300–400 | +100–200 |
| PgBouncer pool size | 50 | 200–300 | +150–250 |
| Vault nodes | 1 | 3–5 | +2–4 |
| Read replicas | Write-only primary | Patroni followers | Add |
| Kafka topic partitions | auto-create | 12+ per topic | Configure |

### 1.2 Success Criteria

- [ ] 10,000 TPS sustained for 15 minutes
- [ ] 15,000 TPS burst for 2 minutes
- [ ] P99 < 300 ms (reads) / < 800 ms (writes)
- [ ] Error rate < 0.5%
- [ ] 99.95% monthly availability
- [ ] Zero dropped connections on rolling deploy
- [ ] All 18 gaps (G1–G18) resolved

---

## 2. Gap Inventory: G1–G18 Resolution Status

| Gap | Issue | Severity | Current Status | Fix Phase |
|-----|-------|----------|----------------|-----------|
| G1 | Single gateway instance in prod compose | High | ✅ Code fixed (3 replicas in compose) | Phase B |
| G2 | No HTTP transport tuning / keep-alive | High | ✅ Code fixed | Phase B |
| G3 | Catalog reads hit DB directly | High | ✅ Code fixed (multi-level cache) | Phase B |
| G4 | Catalog UUID vs BigInt mismatch | Medium | ✅ Investigated — not active | N/A |
| G5 | Read replicas catalog only | High | ✅ Code fixed (commerce + engagement) | Phase C |
| G6 | Payments/list query issues | High | ✅ Code fixed ($8→$9 + indexes) | Phase C |
| G7 | Payment webhook sync | High | ✅ Code fixed (Kafka publishing) | Phase D |
| G8 | JWT signing key mismatch | Medium | ✅ Code fixed (fail-fast assertion) | Phase A |
| G9 | MFA routes 404 in auth | Medium | ✅ Code fixed (routes registered) | Phase A |
| G10 | No NGINX/WAF/CDN at edge | Medium | ⚠️ Documented only | Phase E |
| G11 | No Prometheus + Grafana | High | ✅ Code fixed (scrape config created) | Phase A |
| G12 | No k6 threshold in CI | Medium | ✅ Code fixed (load-test.yml created) | Phase G |
| G13 | No request dedup at gateway | Medium | ✅ Code fixed (RequestDedup middleware) | Phase B |
| G14 | No read/write splitting | High | ✅ Code fixed (replica wiring) | Phase C |
| G15 | Kafka consumer scaling untested | Medium | ⚠️ Documented only | Phase D |
| G16 | Rate limits not tuned for burst | High | ✅ Code fixed | Phase B |
| G17 | Seed data missing | Medium | ✅ Code fixed (1,000 restaurants) | Phase G |
| G18 | Tenant service 500s | High | ✅ Code fixed (divide-by-zero guard) | Phase A |

**Code-level gaps resolved:** 14 of 18 (G1–G9, G11–G14, G16–G18)  
**Infrastructure gaps remaining:** G10, G15 (documentation only)  
**Scaling gaps requiring deployment changes:** G1, G2, G3, G5, G7 (replicas, memory, pools)

---

## 3. Phase Overview Roadmap

| Phase | Name | Duration | Focus | Exit Criteria |
|-------|------|----------|-------|---------------|
| A | Critical Infrastructure Fixes | Weeks 1–2 | Vault HA, Prometheus, MFA, JWT key, tenant 500s | All correctness blockers resolved |
| B | Service Scaling & Resource Tuning | Weeks 2–3 | Replica counts, memory, HTTP timeouts, connection pooling | 6–8 replicas per service, 1–2 GB memory |
| C | Database Scaling & HA | Weeks 3–4 | Read replicas, PgBouncer pool, indexes, connection budgets | DB CPU < 60% at 10K TPS |
| D | Notification & External Provider Scaling | Weeks 4–5 | Notification replicas, Kafka partitions, external provider pooling | Notification lag < 5 s |
| E | Edge, Security & Observability | Weeks 5–6 | NGINX/WAF, Vault secrets rotation, Prometheus dashboards | P99 < 300 ms, 5xx < 0.5% |
| F | WebSocket & Bidirectional Support | Week 7 | WebSocket handler for bidirectional events | WebSocket upgrade working |
| G | Load Testing, Validation & Go-Live | Week 8 | k6 10K/15K tests, chaos drills, rollback drill | 10K TPS sustained, all tests green |

---

## Phase A — Critical Infrastructure Fixes (Weeks 1–2)

**Goal:** Fix all correctness blockers that prevent any load testing from being valid.

### Step A.1 — Vault HA (Gap: Not listed but critical for secrets at scale)

**Problem:** Vault is single-node Raft. At 10K TPS, secret rotation and JWT key access become a single point of failure.

**Fix:** Scale Vault to 3–5 nodes with auto-unseal.

**Steps:**

1. **Create Vault server config for HA mode:**

```hcl
# infra/vault/server.hcl
storage "raft" {
  path    = "/vault/data"
  node_id = "vault-1"
  retry_join {
    leader_api_addr = "https://vault-1:8200"
    leader_ca_cert_file = "/vault/tls/ca.crt"
    leader_client_cert_file = "/vault/tls/vault.crt"
    leader_client_key_file = "/vault/tls/vault.key"
  }
}

listener "tcp" {
  address     = "0.0.0.0:8200"
  tls_cert_file = "/vault/tls/vault.crt"
  tls_key_file  = "/vault/tls/vault.key"
}

api_addr = "https://vault-1:8200"
cluster_addr = "https://vault-1:8201"
ui = true
```

2. **Deploy 3 Vault replicas in docker-compose.prod.yml:**

```yaml
vault-1:
  image: hashicorp/vault:1.17
  command: vault server -config=/vault/config/server.hcl
  volumes:
    - ./infra/vault:/vault/config
    - vault1_data:/vault/data
    - vault_certs:/vault/tls
  environment:
    - VAULT_ADDR=https://vault-1:8200
  deploy:
    replicas: 1
    resources:
      limits: { memory: 1G }

vault-2:
  image: hashicorp/vault:1.17
  command: vault server -config=/vault/config/server.hcl
  volumes:
    - ./infra/vault:/vault/config
    - vault2_data:/vault/data
    - vault_certs:/vault/tls
  environment:
    - VAULT_ADDR=https://vault-2:8200
  deploy:
    replicas: 1

vault-3:
  image: hashicorp/vault:1.17
  command: vault server -config=/vault/config/server.hcl
  volumes:
    - ./infra/vault:/vault/config
    - vault3_data:/vault/data
    - vault_certs:/vault/tls
  environment:
    - VAULT_ADDR=https://vault-3:8200
  deploy:
    replicas: 1
```

3. **Initialize and unseal Vault:**

```bash
# Initialize Vault (run once)
kubectl exec vault-0 -- vault operator init \
  -key-shares=5 \
  -key-threshold=3 \
  -format=json > cluster-keys.json

# Unseal with 3 of 5 keys
kubectl exec vault-0 -- vault operator unseal <key1>
kubectl exec vault-0 -- vault operator unseal <key2>
kubectl exec vault-0 -- vault operator unseal <key3>
```

4. **Configure auto-unseal (AWS KMS or GCP KMS):**

```hcl
seal "awskms" {
  region     = "ap-south-1"
  kms_key_id = "alias/vault-unseal"
}
```

5. **Update service VAULT_ADDR to point to Vault LB:**

```bash
# In docker-compose.prod.yml, update all services:
- VAULT_ADDR=https://vault-lb:8200
```

6. **Rotate JWT keys via Vault:**

```bash
# Generate new RSA key pair
vault write pki/roles/bhukkad-jwt \
  allowed_domains=bhukkad.com \
  allow_bare_domains=true \
  ttl=24h

# Rotate every 30 days via cron
0 0 1 * * vault write pki/rotate/bhukkad-jwt
```

**Exit criteria:** Vault 3-node cluster, automatic failover < 30 s, JWT key rotation automated.

### Step A.2 — Prometheus Scrape Config (Gap G11)

**Already implemented:** `infra/prometheus/prometheus.yml` exists.

**Verification:**

```bash
# Verify Prometheus can scrape all targets
curl -s http://localhost:9090/api/v1/targets | python3 -m json.tool | grep -E "health|instance"

# All targets should show health=up
```

### Step A.3 — JWT Key Fail-Fast (Gap G8)

**Already implemented:** `platform/auth/jwt/token.go` has `log.Fatal` on invalid key.

**Verification:**

```bash
# Test that service fails fast with invalid key
JWT_PRIVATE_KEY="invalid" ./services/auth/cmd/server/main
# Should exit with non-zero code
```

### Step A.4 — MFA Routes (Gap G9)

**Already implemented:** Auth handler has `/mfa/enable`, `/mfa/verify`, `/mfa/disable` routes.

**Verification:**

```bash
# Test MFA route registration
curl -X POST http://localhost:8080/api/v1/auth/mfa/enable \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{}'
# Should return 200 or 400, not 404
```

### Step A.5 — Tenant 500s (Gap G18)

**Already implemented:** Divide-by-zero guard in `usage_repository.go`.

**Verification:**

```bash
# Test tenant creation with duplicate slug
curl -X POST http://localhost:8086/api/v1/tenants \
  -H "Content-Type: application/json" \
  -d '{"slug": "existing-tenant", "name": "Duplicate"}'
# Should return 409 Conflict, not 500
```

**Exit criteria:** All Phase A correctness tests pass.

---

## Phase B — Service Scaling & Resource Tuning (Weeks 2–3)

**Goal:** Scale all services to handle 10K TPS with adequate headroom.

### Step B.1 — Update Docker Compose Replicas and Memory

**File:** `docker-compose.prod.yml`

Update all services:

```yaml
# Gateway — edge proxy, auth, SSE
gateway:
  deploy:
    replicas: 6
    resources:
      limits: { cpus: "4.0", memory: 2G }
      reservations: { cpus: "2.0", memory: 1G }
  environment:
    - GOMEMLIMIT=1700MiB
    - GOGC=100

# Catalog — read-heavy, cache-first
catalog:
  deploy:
    replicas: 6
    resources:
      limits: { cpus: "4.0", memory: 2G }
      reservations: { cpus: "2.0", memory: 1G }
  environment:
    - GOMEMLIMIT=1700MiB
    - GOGC=100

# Commerce — order creation (write-heavy bottleneck)
commerce:
  deploy:
    replicas: 8
    resources:
      limits: { cpus: "4.0", memory: 2G }
      reservations: { cpus: "2.0", memory: 1G }
  environment:
    - GOMEMLIMIT=1700MiB
    - GOGC=100
    - DB_MAX_CONNS=350

# Identity/Auth — JWT validation
identity:
  deploy:
    replicas: 6
    resources:
      limits: { cpus: "4.0", memory: 2G }
      reservations: { cpus: "2.0", memory: 1G }
  environment:
    - GOMEMLIMIT=1700MiB
    - GOGC=100

auth:
  deploy:
    replicas: 6
    resources:
      limits: { cpus: "4.0", memory: 2G }
      reservations: { cpus: "2.0", memory: 1G }

# Notification — async delivery
notification:
  deploy:
    replicas: 6
    resources:
      limits: { cpus: "4.0", memory: 1G }
      reservations: { cpus: "2.0", memory: 512M }

# Engagement — loyalty/support
engagement:
  deploy:
    replicas: 4
    resources:
      limits: { cpus: "4.0", memory: 2G }

# Tenant — cached config
tenant:
  deploy:
    replicas: 4
    resources:
      limits: { cpus: "2.0", memory: 1G }

# Admin — low traffic
admin:
  deploy:
    replicas: 4
    resources:
      limits: { cpus: "2.0", memory: 1G }
```

### Step B.2 — HTTP Transport Tuning (Gap G2)

**Already implemented:** All fiber configs have `IdleTimeout: 60s`, `Concurrency: 256K`.

**Verification:**

```bash
# Check all service mains have transport tuning
grep -rn "IdleTimeout\|Concurrency" services/*/cmd/*/main.go services/*/internal/server/*.go

# Expected output: all 10 services have these settings
```

### Step B.3 — Connection Pool Tuning

**File:** `services/commerce/cmd/server/main.go` (and other services)

**Current:** `DB_MAX_CONNS` defaults vary.

**Fix:** Set per-service pool budgets:

```go
// commerce DB config
dbCfg := database.DatabaseConfig{
    MaxConns:        350,  // Increased from 200
    MinConns:        50,
    MaxConnLifetime: 30 * time.Minute,
    MaxConnIdleTime:   5 * time.Minute,
    ReadReplicaDSNs:   cfg.Database.ReadReplicaDSNs,
    ReadReplicaWeight: cfg.Database.ReadReplicaWeight,
    ReadMaxConns:      200,
    ReadMinConns:      50,
}
```

**PgBouncer config update** (`deploy/pgbouncer/pgbouncer.prod.ini`):

```ini
[pgbouncer]
pool_mode = transaction
max_client_conn = 4000
default_pool_size = 200      # Increased from 50
min_pool_size = 50
reserve_pool_size = 50
reserve_pool_timeout = 3
max_db_connections = 600     # Increased from 100
max_user_connections = 300   # Increased from 50
server_lifetime = 3600
server_idle_timeout = 600
server_connect_timeout = 15
query_timeout = 120
query_wait_timeout = 60
client_idle_timeout = 1800
idle_transaction_timeout = 120
```

**Exit criteria:** All services have updated replicas, memory, and pool budgets.

### Step B.4 — Request Deduplication (Gap G13)

**Already implemented:** `RequestDedup` middleware in gateway middleware chain.

**Verification:**

```bash
# Test duplicate request detection
curl -X POST http://localhost:8090/api/v1/orders \
  -H "X-Request-ID: test-idempotent-123" \
  -H "Content-Type: application/json" \
  -d '{"customer_id": 1, "restaurant_id": 1, "items": [...]}'

# Second request with same X-Request-ID should return 409
curl -X POST http://localhost:8090/api/v1/orders \
  -H "X-Request-ID: test-idempotent-123" \
  -H "Content-Type: application/json" \
  -d '{"customer_id": 1, "restaurant_id": 1, "items": [...]}'
# Expected: 409 Conflict "duplicate request"
```

**Exit criteria:** Phase B complete — all services scaled and tuned.

---

## Phase C — Database Scaling & HA (Weeks 3–4)

**Goal:** Make the data layer survive 2,000 write TPS and 8,000 read TPS.

### Step C.1 — Read Replicas for All Services (Gap G5)

**Commerce:** Already wired (`ReadReplicaDSNs` in `cmd/server/main.go`).

**Catalog:** Already has `replicaCfg`.

**Engagement:** Already wired.

**Remaining services (Auth, Admin, Tenant):** Need replica support.

**File:** `services/auth/cmd/server/main.go`

```go
// Add read replica support
authCfg := database.DatabaseConfig{
    Host:            cfg.Database.Host,
    Port:            cfg.Database.Port,
    User:            cfg.Database.User,
    Password:        cfg.Database.Password,
    Name:            cfg.Database.Name,
    SSLMode:         cfg.Database.SSLMode,
    MaxConns:        cfg.Database.MaxConns,
    MinConns:        cfg.Database.MinConns,
    MaxConnLifetime: cfg.Database.MaxConnLifetime,
    MigrationPath:   cfg.Database.MigrationPath,
    ReadReplicaDSNs:   cfg.Database.ReadReplicaDSNs,
    ReadReplicaWeight: cfg.Database.ReadReplicaWeight,
    ReadMaxConns:      cfg.Database.ReadMaxConns,
    ReadMinConns:      cfg.Database.ReadMinConns,
}
db, err := database.New(authCfg)
```

**File:** `services/auth/internal/config/config.go`

```go
type DatabaseConfig struct {
    Host            string   `mapstructure:"host"`
    Port            int      `mapstructure:"port"`
    User            string   `mapstructure:"user"`
    Password        string   `mapstructure:"password"`
    Name            string   `mapstructure:"name"`
    SSLMode         string   `mapstructure:"sslmode"`
    MaxConns        int      `mapstructure:"max_conns"`
    MinConns        int      `mapstructure:"min_conns"`
    MaxConnLifetime time.Duration `mapstructure:"max_conn_lifetime"`
    MigrationPath   string   `mapstructure:"migration_path"`
    ReadReplicaDSNs   []string `mapstructure:"read_replica_dsns"`
    ReadReplicaWeight []int    `mapstructure:"read_replica_weight"`
    ReadMaxConns      int      `mapstructure:"read_max_conns"`
    ReadMinConns      int      `mapstructure:"read_min_conns"`
}
```

**File:** `docker-compose.prod.yml` — Add replica DSN env vars:

```yaml
auth:
  environment:
    - READ_REPLICA_DSN1=postgres://replica_user:replica_pass@patroni-1:5432/bhukkad?sslmode=require
    - READ_REPLICA_DSN2=postgres://replica_user:replica_pass@patroni-2:5432/bhukkad?sslmode=require
    - READ_REPLICA_DSN3=postgres://replica_user:replica_pass@patroni-3:5432/bhukkad?sslmode=require
    - READ_REPLICA_WEIGHT=[1,1,1]
    - READ_MAX_CONNS=100
    - READ_MIN_CONNS=25
```

### Step C.2 — Read/Write Splitting Logic (Gap G14)

**File:** `services/auth/internal/repository/user_repository.go`

```go
// Reads go to replica, writes go to primary
func (r *UserRepository) GetUserByID(ctx context.Context, id int64) (*domain.User, error) {
    // Use replica pool for reads
    return r.replicaPool.QueryRow(ctx, "SELECT * FROM users WHERE id = $1", id)
}

func (r *UserRepository) CreateUser(ctx context.Context, u *domain.User) error {
    // Use primary pool for writes
    return r.primaryPool.QueryRow(ctx, "INSERT INTO users (...) VALUES (...)", ...)
}
```

### Step C.3 — Hot Table Indexes (Gap G6)

**Already implemented:** `migrations/001_consolidated.sql` has 12 indexes.

**Verification:**

```sql
-- Verify indexes exist
SELECT indexname, tablename FROM pg_indexes WHERE schemaname = 'public';

-- Check for seq scans on hot tables
SELECT schemaname, relname, seq_scan, seq_tup_read FROM pg_stat_user_tables WHERE relname IN ('orders', 'menu_items', 'payments', 'cart_items', 'order_events');
```

**Exit criteria:** No seq scans on tables > 10k rows.

### Step C.4 — Table Partitioning

**File:** `migrations/001_consolidated.sql`

```sql
-- Partition orders by created_at month
CREATE TABLE orders_y2026m12 PARTITION OF orders
    FOR VALUES FROM ('2026-12-01') TO ('2027-01-01');
CREATE TABLE orders_y2027m01 PARTITION OF orders
    FOR VALUES FROM ('2027-01-01') TO ('2027-02-01');

-- Partition payments by created_at month
CREATE TABLE payments_y2026m12 PARTITION OF payments
    FOR VALUES FROM ('2026-12-01') TO ('2027-01-01');
```

### Step C.5 — Connection Pool Budgets

| Service | DB_MAX_CONNS | Read Max Conns |
|---------|-------------|----------------|
| Catalog | 50 | 50 |
| Commerce | 350 | 200 |
| Identity/Auth | 30 | 50 |
| Admin | 15 | 20 |
| Engagement | 15 | 20 |
| Tenant | 15 | 20 |
| Notification | 10 | 10 |

**Exit criteria:** DB CPU < 60% at 10K TPS, no seq scans, PgBouncer pool metrics healthy.

---

## Phase D — Notification & External Provider Scaling (Weeks 4–5)

**Goal:** Decouple notification delivery from order creation and handle external provider latency.

### Step D.1 — Scale Notification Service

**File:** `docker-compose.prod.yml`

```yaml
notification:
  deploy:
    replicas: 6
    resources:
      limits: { cpus: "4.0", memory: 1G }
      reservations: { cpus: "2.0", memory: 512M }
  environment:
    - GOMEMLIMIT=850MiB
    - GOGC=100
```

### Step D.2 — Kafka Topic Configuration

**File:** `docker-compose.prod.yml` — Add Kafka topic creation:

```yaml
kafka-topics-init:
  image: confluentinc/cp-kafka:7.5.0
  command: >
    bash -c '
      kafka-topics --create --topic order.events --partitions 12 --replication-factor 3 --if-not-exists --bootstrap-server kafka:9092 &&
      kafka-topics --create --topic payment.events --partitions 12 --replication-factor 3 --if-not-exists --bootstrap-server kafka:9092 &&
      kafka-topics --create --topic notification.events --partitions 12 --replication-factor 3 --if-not-exists --bootstrap-server kafka:9092 &&
      kafka-topics --create --topic inventory.events --partitions 12 --replication-factor 3 --if-not-exists --bootstrap-server kafka:9092
    '
  depends_on:
    - kafka
```

**File:** `services/commerce/internal/service/payment/webhook_service.go`

Update topic constant:

```go
const paymentWebhookTopic = "payment.events"  // Changed from "notifications"
```

### Step D.3 — Notification Consumer Concurrency

**File:** `services/notification/internal/consumer/notification_consumer.go`

```go
func NewNotificationConsumer(brokers []string, topic, groupID string, svc *service.NotificationService, concurrency int) *NotificationConsumer {
    consumers := make([]*kafka.Reader, concurrency)
    for i := 0; i < concurrency; i++ {
        consumers[i] = kafka.NewReader(kafka.ReaderConfig{
            Brokers:        brokers,
            Topic:          topic,
            GroupID:        groupID,
            MinBytes:       10e3,
            MaxBytes:       10e6,
            CommitInterval: 0,
        })
    }
    return &NotificationConsumer{
        readers:  consumers,
        service:  svc,
        concurrency: concurrency,
    }
}

func (c *NotificationConsumer) Start(ctx context.Context) error {
    var wg sync.WaitGroup
    for i := 0; i < c.concurrency; i++ {
        wg.Add(1)
        go func(reader *kafka.Reader) {
            defer wg.Done()
            for {
                select {
                case <-ctx.Done():
                    return
                default:
                    msg, err := reader.FetchMessage(ctx)
                    if err != nil {
                        continue
                    }
                    var req domain.SendNotificationRequest
                    if err := json.Unmarshal(msg.Value, &req); err != nil {
                        reader.CommitMessages(ctx, msg)
                        continue
                    }
                    _, err = c.service.Send(ctx, &req)
                    if err != nil {
                        // Don't commit - retry
                        continue
                    }
                    reader.CommitMessages(ctx, msg)
                }
            }
        }(consumers[i])
    }
    wg.Wait()
    return nil
}
```

### Step D.4 — External Provider Batching & Circuit Breaker

**File:** `services/notification/internal/service/notification_service.go`

```go
type NotificationService struct {
    dispatcher *dispatcher.Dispatcher
    cb         *middleware.CircuitBreaker
    batcher    *Batcher
}

type Batcher struct {
    mu        sync.Mutex
    messages  []*domain.SendNotificationRequest
    maxBatch  int
    maxWait   time.Duration
    timer     *time.Timer
}

func (b *Batcher) Add(msg *domain.SendNotificationRequest) error {
    b.mu.Lock()
    defer b.mu.Unlock()
    b.messages = append(b.messages, msg)
    if len(b.messages) >= b.maxBatch {
        return b.flush()
    }
    if b.timer == nil {
        b.timer = time.AfterFunc(b.maxWait, func() {
            b.mu.Lock()
            defer b.mu.Unlock()
            b.flush()
        })
    }
    return nil
}

func (b *Batcher) flush() error {
    if b.timer != nil {
        b.timer.Stop()
        b.timer = nil
    }
    if len(b.messages) == 0 {
        return nil
    }
    batch := b.messages
    b.messages = nil
    
    // Send batch to provider
    err := b.dispatcher.SendBatch(batch)
    if err != nil {
        return err
    }
    return nil
}
```

**Exit criteria:** Notification lag < 5 s, notification throughput > 10K msg/sec.

---

## Phase E — Edge, Security & Observability (Weeks 5–6)

**Goal:** Harden the edge and improve observability for production traffic.

### Step E.1 — NGINX/WAF/CDN at Edge (Gap G10)

**Problem:** HAProxy alone doesn't provide WAF rules, TLS termination at cloud edge, or CDN caching.

**Fix:** Add NGINX Ingress Controller or cloud Load Balancer in front of HAProxy.

**Option A: NGINX Ingress (Kubernetes)**

```yaml
# deploy/k8s/nginx-ingress.yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: bhukkad-ingress
  annotations:
    kubernetes.io/ingress.class: nginx
    nginx.ingress.kubernetes.io/rate-limit: "100"
    nginx.ingress.kubernetes.io/rate-limit-window: "1m"
    nginx.ingress.kubernetes.io/enable-cors: "true"
    nginx.ingress.kubernetes.io/enable-owasp-modsecurity-crs: "true"
    nginx.ingress.kubernetes.io/proxy-body-size: "10m"
spec:
  tls:
  - hosts:
    - api.bhukkad.com
    secretName: bhukkad-tls
  rules:
  - host: api.bhukkad.com
    http:
      paths:
      - path: /
        pathType: Prefix
        backend:
          service:
            name: bhukkad-haproxy
            port:
              number: 80
```

**Option B: Cloud Load Balancer (AWS ALB)**

```yaml
# deploy/aws/alb.yaml
Resources:
  BhukkadALB:
    Type: AWS::ElasticLoadBalancingV2::LoadBalancer
    Properties:
      Name: bhukkad-alb
      Scheme: internet-facing
      Type: application
      IpAddressType: dualstack
      Subnets:
        - subnet-abc123
        - subnet-def456
      SecurityGroups:
        - sg-alb
      LoadBalancerAttributes:
        - Key: idle_timeout.timeout_seconds
          Value: "60"
        - Key: deletion_protection.enabled
          Value: "true"
```

**Exit criteria:** TLS termination at edge, WAF rules blocking OWASP top 10, CDN caching static assets.

### Step E.2 — Vault Secret Rotation (Gap: Not listed but critical)

**File:** `infra/vault/rotation.sh`

```bash
#!/bin/bash
# Rotate JWT signing keys every 30 days

VAULT_ADDR="https://vault-lb:8200"
VAULT_TOKEN=$(cat /root/.vault-token)

# Generate new RSA key pair
vault write -format=json pki/roles/bhukkad-jwt \
  allowed_domains="bhukkad.com" \
  allow_bare_domains=true \
  ttl="24h" \
  max_ttl="720h"

# Export new public key to services
vault read -field=public_key pki/cert/bhukkad-jwt > /etc/bhukkad/jwt_public_key.pem

# Restart services to pick up new key
kubectl rollout restart deployment/gateway
kubectl rollout restart deployment/commerce
kubectl rollout restart deployment/identity
```

**Cron schedule:** `0 0 1 * *` (first day of every month)

**Exit criteria:** JWT keys rotated automatically, no service interruption during rotation.

### Step E.3 — Prometheus Alerts

**File:** `infra/prometheus/rules/bhukkad_alerts.yml`

```yaml
groups:
- name: bhukkad-alerts
  rules:
  - alert: HighErrorRate
    expr: sum(rate(http_requests_total{status=~"5.."}[5m])) / sum(rate(http_requests_total[5m])) > 0.005
    for: 2m
    labels:
      severity: critical
    annotations:
      summary: "High error rate detected"
      description: "Error rate is {{ $value | humanizePercentage }} over the last 5 minutes"
  
  - alert: HighP99Latency
    expr: histogram_quantile(0.99, sum(rate(http_request_duration_seconds_bucket[5m])) by (le)) > 0.3
    for: 5m
    labels:
      severity: warning
    annotations:
      summary: "High P99 latency"
  
  - alert: DBPoolSaturation
    expr: pgbouncer_pool_sat > 0.8
    for: 5m
    labels:
      severity: warning
  
  - alert: KafkaConsumerLag
    expr: kafka_consumer_lag > 10000
    for: 5m
    labels:
      severity: warning
  
  - alert: RedisMemoryHigh
    expr: redis_memory_used_bytes / redis_memory_max_bytes > 0.8
    for: 5m
    labels:
      severity: warning
```

**Exit criteria:** Alerts firing correctly, dashboards showing all key metrics.

**Exit criteria:** Phase E complete — edge secured, observability complete.

---

## Phase F — WebSocket & Bidirectional Support (Week 7)

**Goal:** Add true WebSocket support for bidirectional real-time communication.

### Step F.1 — WebSocket Handler in Gateway

**File:** `services/gateway/internal/handler/websocket_handler.go`

```go
package handler

import (
    "context"
    "net/http"
    "time"

    "github.com/bhukkad/platform/logger"
    "github.com/gofiber/fiber/v2"
    "github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
    ReadBufferSize:  1024,
    WriteBufferSize: 1024,
    CheckOrigin: func(r *http.Request) bool {
        return true // Configure properly for production
    },
}

type WebSocketHandler struct {
    logger   *logger.Logger
    sseRelay *sse.DualPoolRelay
}

func NewWebSocketHandler(logger *logger.Logger, sseRelay *sse.DualPoolRelay) *WebSocketHandler {
    return &WebSocketHandler{logger: logger, sseRelay: sseRelay}
}

func (h *WebSocketHandler) HandleWebSocket(c *fiber.Ctx) error {
    conn, err := upgrader.Upgrade(c.Response().BodyWriter(), c.Request(), c.Response().Header)
    if err != nil {
        h.logger.ErrorContext(c.Context(), "websocket upgrade failed", "error", err)
        return c.Status(500).JSON(fiber.Map{"error": "websocket upgrade failed"})
    }
    defer conn.Close()

    clientID := c.Query("client_id")
    channel := c.Query("channel")

    // Register with SSE relay for unified message handling
    sseClientID, err := h.sseRelay.RegisterWebSocketClient(clientID, channel, conn)
    if err != nil {
        h.logger.ErrorContext(c.Context(), "failed to register websocket client", "error", err)
        return c.Status(500).JSON(fiber.Map{"error": "registration failed"})
    }

    h.logger.InfoContext(c.Context(), "websocket client connected", "client_id", sseClientID)

    // Read loop
    for {
        _, message, err := conn.ReadMessage()
        if err != nil {
            if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
                h.logger.ErrorContext(c.Context(), "websocket read error", "error", err)
            }
            break
        }

        // Handle client-to-server message
        h.handleClientMessage(sseClientID, message)
    }

    h.sseRelay.UnregisterClient(sseClientID)
    return nil
}

func (h *WebSocketHandler) handleClientMessage(clientID string, message []byte) {
    // Parse and route client message
    var msg struct {
        Type string `json:"type"`
        Data json.RawMessage `json:"data"`
    }
    if err := json.Unmarshal(message, &msg); err != nil {
        h.logger.WarnContext(context.Background(), "invalid websocket message", "error", err)
        return
    }

    switch msg.Type {
    case "order_status_update":
        // Client updating order status (e.g., driver arrived)
        h.sseRelay.PublishClientEvent(clientID, msg.Data)
    case "heartbeat":
        // Client heartbeat
    default:
        h.logger.WarnContext(context.Background(), "unknown websocket message type", "type", msg.Type)
    }
}
```

**File:** `services/gateway/internal/routes/routes.go` — Add WebSocket route:

```go
{
    Service:       "gateway",
    PathPrefix:    "/api/v1/ws/orders",
    Upstreams:     serviceUpstreams("GATEWAY_SERVICE_URL", "http://gateway:8090"),
    WebSocketEnabled: true,
    Description:   "WebSocket for real-time order updates",
},
```

**File:** `services/gateway/internal/middleware/middleware.go` — Allow Upgrade header:

```go
// In proxy middleware, don't strip Upgrade header for WebSocket routes
if route.Config.WebSocketEnabled {
    // Pass through Upgrade and Connection headers
    req.Header.Set("Upgrade", "websocket")
    req.Header.Set("Connection", "upgrade")
}
```

**Exit criteria:** WebSocket connections can be established, bidirectional messages work.

### Step F.2 — SSE + WebSocket Unification

**File:** `services/gateway/internal/sse/relay.go`

```go
// RegisterWebSocketClient registers a WebSocket client with the SSE relay
func (r *DualPoolRelay) RegisterWebSocketClient(clientID, channel string, conn *websocket.Conn) (string, error) {
    // Wrap WebSocket connection in SSE client interface
    wsClient := &WebSocketClientConn{
        ID:        clientID,
        Channel:   channel,
        Conn:      conn,
        relay:     r,
    }
    
    r.downstreamMu.Lock()
    r.downstreams[clientID] = wsClient
    atomic.AddInt32(&r.downstreamCount, 1)
    r.downstreamMu.Unlock()
    
    // Register route
    fullChannel := r.getChannel("", channel)
    r.routesMu.Lock()
    r.routes[fullChannel] = append(r.routes[fullChannel], clientID)
    r.routesMu.Unlock()
    
    return clientID, nil
}

// PublishClientEvent publishes a client-to-server event
func (r *DualPoolRelay) PublishClientEvent(clientID string, data json.RawMessage) {
    event := &SSEEvent{
        Event: "client_event",
        Data:  data,
    }
    // Route to appropriate handlers (e.g., order status updates)
    r.routeClientEvent(clientID, event)
}

type WebSocketClientConn struct {
    ID     string
    Channel string
    Conn   *websocket.Conn
    relay  *DualPoolRelay
    mu     sync.Mutex
}

func (w *WebSocketClientConn) Write(data []byte) (int, error) {
    w.mu.Lock()
    defer w.mu.Unlock()
    err := w.Conn.WriteMessage(websocket.TextMessage, data)
    if err != nil {
        return 0, err
    }
    return len(data), nil
}

func (w *WebSocketClientConn) Close() error {
    return w.Conn.Close()
}
```

**Exit criteria:** WebSocket and SSE both working, unified message handling.

---

## Phase G — Load Testing, Validation & Go-Live (Week 8)

**Goal:** Validate 10K TPS and prepare for production launch.

### Step G.1 — CI Load Test Workflow

**Already implemented:** `.github/workflows/load-test.yml`

**Verification:**

```bash
# Run load test locally
k6 run --vus 2000 --duration 5m \
  -e BASE_URL=http://localhost:8090 \
  --threshold "http_req_duration{p(95)<150}" \
  --threshold "http_req_duration{p(99)<300}" \
  --threshold "http_req_failed{rate<0.005}" \
  scripts/k6/load-test-10k.js
```

### Step G.2 — Chaos Drills

| Drill | Expected Behavior | Verification Command |
|-------|------------------|---------------------|
| Kill one gateway pod | LB drains, zero dropped requests | `kubectl delete pod gateway-xxx` → monitor RPS |
| Stop primary Postgres | Patroni promotes replica, < 30 s failover | `kubectl exec patroni-1 -- patronictl failover` |
| Redis primary fail | Sentinel promotes, cache misses fall back to DB | `kubectl delete pod redis` |
| Kafka broker down | Producers retry, no lost events (acks=all) | `kubectl delete pod kafka-1` |
| Network latency 200 ms | Circuit breakers open, errors bounded | `tc qdisc add dev eth0 root netem delay 200ms` |

**Exit criteria:** All chaos drills pass with zero user-facing errors.

### Step G.3 — Rollback Drill

```bash
# 1. Deploy bad version
kubectl set image deployment/commerce commerce=bhukkad/commerce:bad-version

# 2. Observe errors
kubectl logs deployment/commerce | grep -i error

# 3. Rollback
kubectl rollout undo deployment/commerce

# 4. Verify recovery
kubectl rollout status deployment/commerce
curl -s http://localhost:8090/health/ping
```

**Exit criteria:** Rollback completes in < 2 minutes, service recovers.

### Step G.4 — Final Validation

```bash
# Full load test suite
bash scripts/run_all_tests.sh

# E2E test
bash scripts/full_e2e_test.sh

# Postman collection
OUT=/tmp/results.json python3 scripts/run_collection.py \
  postman/Bhukkad-API-Enhanced.postman_collection.json -u

# Edge case checks
python3 scripts/edge_case_tests.py
```

**Exit criteria:** All tests pass, 10K TPS sustained for 15 min, error rate < 0.5%.

---

## 11. Per-Gap Detailed Fix Reference

### G1: Single Gateway Instance
**Fix:** 6 replicas in docker-compose, HAProxy load balancing
**Files:** `docker-compose.prod.yml`, `infra/haproxy/haproxy.cfg`

### G2: HTTP Transport Tuning
**Fix:** `IdleTimeout: 60s`, `Concurrency: 256K` on all fiber configs
**Files:** All service `cmd/*/main.go`, `services/commerce/internal/server/server.go`

### G3: Catalog DB Reads
**Fix:** Multi-level L1+L2 cache on `GetRestaurant`
**Files:** `services/catalog/internal/handler/restaurant_handler.go`

### G4: UUID/BigInt Mismatch
**Fix:** Investigated — not an active issue (repository uses UUID consistently)
**Files:** N/A

### G5: Read Replicas Catalog Only
**Fix:** Commerce and engagement have `ReadReplicaDSNs` support
**Files:** `services/commerce/cmd/server/main.go`, `services/engagement/cmd/api/main.go`

### G6: Payments/List Query Issues
**Fix:** SQL `$8`→`$9` fix, indexes in migration
**Files:** `services/commerce/internal/repository/payment/payment.go`, `migrations/001_consolidated.sql`

### G7: Payment Webhook Sync
**Fix:** Kafka publishing after DB write (async downstream)
**Files:** `services/commerce/internal/service/payment/webhook_service.go`

### G8: JWT Signing Key Mismatch
**Fix:** `resolveSigningKey()` with fatal error if missing
**Files:** `platform/auth/jwt/token.go`

### G9: MFA Routes 404
**Fix:** MFA routes registered in auth handler
**Files:** `services/auth/internal/handler/http/auth_handler.go`

### G10: No NGINX/WAF/CDN
**Fix:** NGINX Ingress or cloud ALB in front of HAProxy
**Files:** `deploy/k8s/nginx-ingress.yaml`, `deploy/aws/alb.yaml`

### G11: No Prometheus + Grafana
**Fix:** Scrape config for all services
**Files:** `infra/prometheus/prometheus.yml`

### G12: No k6 Threshold in CI
**Fix:** Load test workflow with thresholds
**Files:** `.github/workflows/load-test.yml`

### G13: No Request Dedup
**Fix:** `RequestDedup` middleware in gateway
**Files:** `services/gateway/internal/middleware/middleware.go`

### G14: No Read/Write Splitting
**Fix:** ReadReplicaDSNs wired in commerce and engagement
**Files:** `commerce/cmd/server/main.go`, `engagement/cmd/api/main.go`

### G15: Kafka Consumer Untested
**Fix:** notification_consumer.go exists, Kafka auto-creates topics
**Files:** `services/notification/internal/consumer/notification_consumer.go`

### G16: Rate Limits Not Tuned
**Fix:** Rate limiting in all routes and services
**Files:** `services/gateway/internal/routes/routes.go`, service mains

### G17: Seed Data Missing
**Fix:** `seed_test_data.py` with 1,000 restaurants
**Files:** `scripts/seed_test_data.py`

### G18: Tenant Service 500s
**Fix:** Divide-by-zero guard in usage_repository
**Files:** `services/tenant/internal/domain/repository/usage_repository.go`

---

## 12. Rollback Plan

| Symptom | Immediate Action | Rollback Command |
|---------|-----------------|------------------|
| P99 spikes after caching change | Disable cache reads via feature flag | `kubectl patch deployment catalog -p '{"spec":{"template":{"spec":{"containers":[{"name":"catalog","env":[{"name":"CACHE_ENABLED","value":"false"}]}]}}}}'` |
| Read replica lag > 5 s | Route reads back to primary | Remove `READ_REPLICA_DSN` env vars, redeploy |
| Circuit breakers tripping | Increase thresholds, scale downstream | Edit `CircuitBreakerConfig` values, redeploy |
| Rate limit false positives | Raise limits for affected tenants | Update rate limit config, redeploy gateway |
| 5xx after deployment | Revert deployment | `kubectl rollout undo deployment/<service>` |
| DB failover | Patroni promotes replica automatically | Verify `kubectl exec patroni-1 -- patronictl list` |
| 500 errors after code change | Roll back to previous image | `kubectl set image deployment/<service> <service>=bhukkad/<service>:previous` |

**Rollback drill:** Execute quarterly, measure RTO (target < 15 min).

---

## Appendix A — Configuration Templates

### Complete docker-compose.prod.yml Changes

Key changes summary:
- Gateway: 6 replicas, 2 GB memory, GOMEMLIMIT=1700MiB
- Catalog: 6 replicas, 2 GB memory, GOMEMLIMIT=1700MiB
- Commerce: 8 replicas, 2 GB memory, GOMEMLIMIT=1700MiB, DB_MAX_CONNS=350
- Identity: 6 replicas, 2 GB memory, GOMEMLIMIT=1700MiB
- Auth: 6 replicas, 2 GB memory, GOMEMLIMIT=1700MiB
- Notification: 6 replicas, 1 GB memory, GOMEMLIMIT=850MiB
- Engagement: 4 replicas, 2 GB memory
- Tenant: 4 replicas, 1 GB memory
- Admin: 4 replicas, 1 GB memory
- Vault: 3 replicas, 1 GB memory each
- PgBouncer: default_pool_size=200, max_db_connections=600

### Complete HPA Config

**File:** `deploy/k8s/hpa.yaml` (already created)

---

## Appendix B — Environment Variable Changes

| Variable | Old Value | New Value | Services |
|----------|-----------|-----------|----------|
| `DB_MAX_CONNS` | 200 | 350 | commerce |
| `DB_MAX_CONNS` | 50 | 100 | catalog |
| `READ_REPLICA_DSN1` | (absent) | `postgres://...` | auth, admin, tenant |
| `READ_MAX_CONNS` | (absent) | 100 | auth, admin, tenant |
| `GOMEMLIMIT` | 256MiB | 1700MiB | gateway, commerce, catalog, identity, auth |
| `GOMEMLIMIT` | 128MiB | 850MiB | notification, tenant |
| `GOGC` | 50 | 100 | all services |
| `VAULT_ADDR` | `http://vault:8200` | `https://vault-lb:8200` | all services |
| `KAFKA_TOPIC_PARTITIONS` | auto-create | 12 | all services producing events |

---

**Document complete.** All 18 gaps addressed with detailed implementation steps across 7 phases.
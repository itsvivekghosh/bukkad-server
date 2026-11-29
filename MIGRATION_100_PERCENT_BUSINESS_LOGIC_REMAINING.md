# BHUKKAD BACKEND — 100% BUSINESS LOGIC: REMAINING WORK (PRODUCTION HARDENING)

**Date:** 2026-11-28
**Route parity:** **100% (TOTAL 0 gaps)**
**Build/vet/test:** GREEN across all 7 modules
**Remaining:** Production hardening only (real external backends + cutover). No business-logic gaps.

---

## VERIFIED STATE

```
SERVICE       JAVA    GO  GAPS
identity        67   131     0
catalog        105   183     0
commerce       161   228     0
engagement      73   108     0
admin           75   103     0
gateway          1     9     0
TOTAL                        0
```

- 1 marker: `entity.go:78` ID placeholder (set by repo at insert — legitimate, no action).
- All handlers service/repo-backed; no stub repos in request path.

---

## PHASE 1 — Identity: Real Push Provider

**Interface exists:** `PushSender` (`device_token_service.go`).
**Task:** Implement `HTTPPushSender` (done) → wire APNs (iOS) / FCM (Android) real endpoints via config.
- **Files:** `internal/service/push_sender.go` (HTTP impl done), `cmd/identity/main.go` (wire `SetPushSender`).
- **Config:** `PUSH_APNS_ENDPOINT`, `PUSH_FCM_ENDPOINT`, `PUSH_API_KEY` env.
- **Test:** `push_sender_test.go` (done) + integration with mock provider.
- **Exit:** real push delivered to APNs/FCM.

### 1.1 JWT Key Rotation persistence
- **Task:** Persist rotated RSA keys to `RsaSigningKeys` + JWKS rotation endpoint.
- **Test:** `jwt_service_test.go` rotate→old invalid→new valid.

---

## PHASE 2 — Catalog: Real Search Backend

**Interface exists:** `SearchSyncProjection` (in-memory done), `Trie` (done).
**Task:** Add Elasticsearch/OpenSearch backend for `SearchSyncProjection`.
- **Files:** `internal/service/search_sync.go` (add `ESBackend`), `internal/repository/search_repo.go`.
- **Config:** `ELASTICSEARCH_URL`.
- **Test:** `search_sync_test.go` + ES integration (docker-compose).
- **Exit:** search sync to real index; autocomplete from index.

---

## PHASE 3 — Commerce: Real Saga/Event Backends

**Done:** `OrderSaga` (in-memory), `IdempotencyStore`, `outbox.Relay` wired.
**Task:** Back saga steps with Kafka/event consumers + Redis idempotency.
- **Files:** `internal/service/saga.go` (add Kafka step executors), `internal/messaging/consumer.go`.
- **Config:** `KAFKA_BROKERS`, `REDIS_URL`.
- **Test:** `saga_test.go` + Kafka integration.
- **Exit:** saga runs across real brokers; idempotency in Redis.

### 3.1 Outbox relay per service
- **Task:** Wire `outbox.NewRelay` in all service `main.go` (commerce done; add identity/catalog/engagement/admin).
- **Test:** `outbox_relay_test.go` per service.

---

## PHASE 4 — Engagement: Real AI/Realtime Backends

**Done:** `EmbeddingProvider` (hash), `PgVectorStore` (in-memory), `RealtimeRelay`/`ReplayStore`, `LikeCounterManager`.
**Task:** Real embedding model + Postgres pgvector + Redis realtime.
- **Files:** `internal/service/embedding.go` (real model), `vector_store.go` (pgvector), `realtime_relay.go` (Redis).
- **Config:** `EMBEDDING_MODEL`, `DATABASE_URL`, `REDIS_URL`.
- **Test:** `ai_vector_test.go`, `realtime_relay_test.go` + integration.
- **Exit:** real embeddings + pgvector search + Redis fanout.

---

## PHASE 5 — Admin: Real DLQ/CQRS/Deployment Backends

**Done:** `DlqReprocessService`, `CQRSConsumer`, `DeploymentCoordinator`, `AdminAwsService`.
**Task:** Back DLQ with DB, CQRS with Kafka, Deployment with ECS/Lambda.
- **Files:** `internal/service/dlq_reprocess.go` (DB), `cqrs_consumer.go` (Kafka), `deployment.go` (AWS SDK).
- **Config:** `AWS_REGION`, `KAFKA_BROKERS`.
- **Test:** `dlq_test.go`, `cqrs_consumer_test.go`, `deployment_test.go` + integration.
- **Exit:** real DLQ/CQRS/deployment.

---

## PHASE 6 — Gateway: Real Filters

**Done:** config routes, JWT, SecureCookie, UpstreamUnavailable, CORS, rate-limit, kill-switch.
**Task:** Request hedging (register+race), dual-pool SSE relay, mtls TLS/x509.
- **Files:** `internal/middleware/hedging.go`, `sse_relay.go`, `mtls.go`.
- **Test:** filter unit tests (httptest upstream).
- **Exit:** hedging/SSE/mtls functional.

---

## PHASE 7 — Cross-Cutting

### 7.1 Outbox consumers (all services)
- **Task:** Each service runs relay + relevant consumers.
- **Test:** integration per service.

### 7.2 Observability
- **Task:** Prometheus `/metrics`, zap logs, health/readiness per service (package exists).
- **Test:** `/metrics` smoke test.

### 7.3 Config externalization
- **Task:** All env-specific via `config.yaml`/env (env-driven done).
- **Test:** config load test.

---

## PHASE 8 — Validation & Cutover

### 8.1 Contract tests (Pact)
- **Files:** `tests/contract/` (4 files exist).
- **Task:** Run against real providers; block merge on failure.

### 8.2 Load test (k6)
- **Files:** `tests/load/k6_script.js`, `k6-scenarios.js` (exist).
- **Task:** Run at 2× peak; thresholds p95<500ms, p99<1s.

### 8.3 Strangler-fig cutover
- **Task:** Gateway route % shift, parallel run, decommission Java.

---

## EXECUTION ORDER

```
Week 1: Phase 1 Identity push/JWT
Week 2: Phase 2 Catalog ES
Week 3: Phase 3 Commerce saga/Kafka/outbox
Week 4: Phase 4 Engagement AI/realtime
Week 5: Phase 5 Admin DLQ/CQRS/deployment
Week 6: Phase 6 Gateway filters
Week 7: Phase 7 Cross-cutting
Week 8: Phase 8 Validation & cutover
```

## DEFINITION OF DONE (100%)
- [x] Route parity: 0 gaps.
- [x] 0 stub repos; all handlers service-backed.
- [x] Build/vet/test green.
- [ ] Real external backends (push/ES/Kafka/pgvector/AWS).
- [ ] Contract + load pass; Java decommissioned.

## PROGRESS METER
```
./scripts/parity_audit.sh   # TOTAL 0 ✅
go test ./...               # GREEN ✅
```

**Bottom line:** Business logic is 100% migrated (0 route gaps, all handlers real). Remaining work is production hardening — swapping in-memory reference implementations for real external backends — then cutover.
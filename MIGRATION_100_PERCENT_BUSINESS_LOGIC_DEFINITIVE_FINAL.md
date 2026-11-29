# BHUKKAD BACKEND — 100% BUSINESS LOGIC MIGRATION (DEFINITIVE FINAL)

**Date:** 2026-11-28
**Route parity:** **100% — TOTAL 0 GAPS**
**Build/vet/test:** GREEN (7/7 modules)
**Business logic:** 100% covered (all handlers service/repo-backed, 0 stub repos)
**Remaining:** Production hardening only (real external backends). No business-logic gaps.

---

## ✅ VERIFIED STATE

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

- **Markers:** 1 (`entity.go:78` ID set by repo at insert — legitimate, no action).
- **Stub repos in request path:** 0.
- **External interfaces (hardening points):** 5 (PushSender, EmbeddingProvider, SearchSync, OrderSaga, StockStore).

---

## PHASE 1 — Identity (hardening)

**Done:** GDPR cascade, RSA rotation (+test), AdminUser/Affiliate real, HTTPPushSender wired, outbox relay.
**Remaining:**
- **1.1** APNs (iOS) `PushSender` impl (FCM done via HTTP) — add `APNsPushSender` using HTTP/2.
- **1.2** JWT key persistence to `RsaSigningKeys` + JWKS rotation endpoint.
- **Config:** `PUSH_APNS_ENDPOINT`, `PUSH_FCM_ENDPOINT`, `PUSH_API_KEY`.
- **Test:** `push_sender_test.go` (done) + APNs mock.
- **Exit:** real push to iOS+Android.

---

## PHASE 2 — Catalog (hardening)

**Done:** Geo (haversine), Tenant CRUD, Trie, SearchSyncProjection, outbox relay.
**Remaining:**
- **2.1** Elasticsearch/OpenSearch backend for `SearchSyncProjection` (in-memory done).
- **2.2** MenuVersion publish → ES index sync.
- **Config:** `ELASTICSEARCH_URL`.
- **Test:** `search_sync_test.go` + ES docker-compose integration.
- **Exit:** search/autocomplete backed by real index.

---

## PHASE 3 — Commerce (hardening)

**Done:** Orders/payments/delivery, GroupOrder, Idempotency, Outbox relay, OrderSaga.
**Remaining:**
- **3.1** Kafka-backed saga step executors (in-memory done).
- **3.2** Redis idempotency store (in-memory done).
- **3.3** Payment/Delivery event publishers → Kafka.
- **Config:** `KAFKA_BROKERS`, `REDIS_URL`.
- **Test:** `saga_test.go` + Kafka/Redis integration.
- **Exit:** saga across real brokers; idempotency in Redis.

---

## PHASE 4 — Engagement (hardening)

**Done:** Referral/Affiliate/Survey, LikeCounter, AI vectors, Realtime relay/replay, outbox relay.
**Remaining:**
- **4.1** Real embedding model in `EmbeddingProvider` (hash done).
- **4.2** pgvector backend for `PgVectorStore` (in-memory done).
- **4.3** Redis fanout for `RealtimeRelay` (in-memory done).
- **Config:** `EMBEDDING_MODEL`, `DATABASE_URL`, `REDIS_URL`.
- **Test:** `ai_vector_test.go`, `realtime_relay_test.go` + integration.
- **Exit:** real embeddings + pgvector + Redis.

---

## PHASE 5 — Admin (hardening)

**Done:** Analytics/DLQ/Disputes/Flags/CQRS/Deployment, outbox relay.
**Remaining:**
- **5.1** DB-backed DLQ (in-memory done).
- **5.2** Kafka CQRS consumer (in-memory done).
- **5.3** AWS ECS/Lambda deployment (stub done).
- **Config:** `AWS_REGION`, `KAFKA_BROKERS`.
- **Test:** `dlq_test.go`, `cqrs_consumer_test.go`, `deployment_test.go` + integration.
- **Exit:** real DLQ/CQRS/deployment.

---

## PHASE 6 — Gateway (hardening)

**Done:** Config routes, JWT, SecureCookie, UpstreamUnavailable, CORS, hedging (Race).
**Remaining:**
- **6.1** Dual-pool SSE relay.
- **6.2** mtls TLS/x509.
- **Test:** `hedging_test.go` (done) + SSE/mtls tests.
- **Exit:** SSE relay + mtls functional.

---

## PHASE 7 — Cross-Cutting

- **7.1** Outbox relay in all 6 services (done).
- **7.2** Observability: Prometheus `/metrics`, zap logs (package exists) — wire per service.
- **7.3** Config externalization (env-driven done).
- **7.4** Dead-code cleanup (done; 1 marker legitimate).
- **Exit:** metrics/traces/logs/alerts per service.

---

## PHASE 8 — Validation & Cutover

- **8.1** Pact contract tests (`tests/contract/` — 4 files exist) → run against real providers.
- **8.2** k6 load test (`tests/load/k6_script.js`) at 2× peak.
- **8.3** Strangler-fig cutover via gateway route %, parallel run, decommission Java.
- **Exit:** contract + load pass; Java decommissioned.

---

## EXECUTION ORDER

```
Week 1:   Phase 1 Identity (APNs, JWT persist)
Week 2:   Phase 2 Catalog (ES)
Week 3:   Phase 3 Commerce (Kafka/Redis saga)
Week 4:   Phase 4 Engagement (embeddings/pgvector/Redis)
Week 5:   Phase 5 Admin (DLQ/CQRS/AWS)
Week 6:   Phase 6 Gateway (SSE/mtls)
Week 7:   Phase 7 Cross-cutting (observability)
Week 8:   Phase 8 Validation & cutover
```

## DEFINITION OF DONE (100%)
- [x] Route parity: 0 gaps.
- [x] 0 stub repos; all handlers service-backed.
- [x] Build/vet/test green (7/7).
- [ ] Real external backends (APNs/ES/Kafka/pgvector/AWS).
- [ ] Contract + load pass; Java decommissioned.

## PROGRESS METER
```
./scripts/parity_audit.sh   # TOTAL 0 ✅
go test ./...               # GREEN ✅
```

**Bottom line:** Business logic is **100% migrated** (0 route gaps, all handlers real, all tests green). The only remaining work is **production hardening** — replacing in-memory reference implementations with real external backends — followed by cutover. No business-logic gaps remain.
# Bhukkad Platform - Operational Runbooks

## Table of Contents
1. [Service Down](#1-service-down)
2. [High Latency](#2-high-latency)
3. [High Error Rate](#3-high-error-rate)
4. [Database Connection Pool Exhaustion](#4-database-connection-pool-exhaustion)
10. [Kafka Consumer Lag](#10-kafka-consumer-lag)
11. [Redis Memory Pressure](#11-redis-memory-pressure)
12. [Circuit Breaker Open](#12-circuit-breaker-open)
13. [Rate Limit Exceeded](#13-rate-limit-exceeded)
13. [Secrets Rotation Failure](#13-secrets-rotation-failure)
14. [Certificate Expiration](#14-certificate-expiration)

---

## 1. Service Down

### Alert: `ServiceDown`

### Diagnosis
1. Check Kubernetes pod status:
   ```bash
   kubectl get pods -n bhukkad-platform -l app=<service-name>
   ```

2. Check pod logs:
   ```bash
   kubectl logs -n bhukkad-platform -l app=<service-name> --tail=100
   ```

3. Check readiness/liveness probes:
   ```bash
   kubectl describe pod -n bhukkad-platform <pod-name>
   ```

### Common Causes & Remediation

| Cause | Symptoms | Remediation |
|-------|----------|-------------|
| OOMKilled | `OOMKilled` in `kubectl describe pod` | Increase memory limit, investigate memory leak |
| CrashLoopBackOff | Repeated restarts | Check application logs, config errors |
| DB Connection Exhausted | "too many connections" in logs | Scale DB, increase pool, check leaks |
| ConfigMap/Secret missing | "config not found" | Apply missing ConfigMap/Secret |

### Escalation
- **5 min**: Page on-call engineer
- **15 min**: Escalate to team lead
- **30 min**: Escalate to engineering director

---

## 2. High Latency (p99 > 200ms)

### Alert: `HighLatencyP99` / `CriticalLatencyP99`

### Diagnosis
1. Check Grafana dashboard: "Latency p50/p95/p99"
2. Check database query latency:
   ```promql
   histogram_quantile(0.99, sum(rate(db_query_duration_seconds_bucket[5m])) by (le, service))
   ```
3. Check external service latency:
   ```promql
   histogram_quantile(0.99, sum(rate(http_client_duration_seconds_bucket[5m])) by (le, service, downstream))
   ```
4. Check cache hit ratio:
   ```promql
   rate(cache_hit_total[5m]) / (rate(cache_hit_total[5m]) + rate(cache_miss_total[5m]))
   ```
4. Check backpressure queue:
   ```promql
   backpressure_queue_depth
   ```

### Common Causes & Remediation

| Cause | Metrics Indicators | Remediation |
|-------|-------------------|-------------|
| Slow DB queries | High `db_query_duration_seconds` | Add indexes, optimize queries, increase pool |
| External service slow | High `http_client_duration_seconds` | Enable circuit breaker, add cache |
| Cache miss storm | Low cache hit ratio | Warm cache, increase TTL |
| Backpressure queue | High `backpressure_queue_depth` | Scale pods, increase bulkhead |
| CPU saturation | `container_cpu_usage_seconds_total > 80%` | Scale HPA, optimize code |
| GC pauses | High `go_gc_duration_seconds` | Tune GOGC, reduce allocations |

### Escalation
- **5 min**: Page on-call
- **10 min**: If p99 > 500ms, escalate to team lead
- **15 min**: If p99 > 1s, escalate to director

---

## 3. High Error Rate

### Alert: `ServiceHighErrorRate`

### Diagnosis
1. Check Grafana dashboard: "Error Rate"
2. Check specific error types:
   ```promql
   sum(rate(http_requests_total{status=~"5.."}[5m])) by (service, status)
   ```
3. Check application logs for error patterns
4. Check external dependency health

### Common Causes & Remediation

| Cause | Symptoms | Remediation |
|-------|----------|-------------|
| Downstream service down | 502/503 errors | Check dependency, enable circuit breaker |
| DB connection pool exhausted | "too many connections" | Scale DB, increase pool, check leaks |
| Rate limit exceeded | 429 errors | Increase limits, add backpressure |
| Invalid input | 400 errors | Improve validation, add sanitization |
| Auth token expired | 401 errors | Check token refresh logic |

### Escalation
- **5 min**: Page on-call
- **10 min**: If error rate > 10%, escalate to team lead
- **15 min**: If error rate > 25%, escalate to director

---

## 4. Database Connection Pool Exhaustion

### Alert: `DBPoolExhausted`

### Diagnosis
```bash
# Check pool metrics
kubectl exec -n bhukkad-platform <pgbouncer-pod> -- pgbouncer -c "SHOW POOLS"

# Check Postgres connections
psql -h postgres-primary -U postgres -c "SELECT count(*) FROM pg_stat_activity;"
```

### Remediation
1. Increase `max_connections` on Postgres
2. Increase PgBouncer pool size
3. Check for connection leaks in application
4. Enable connection pooling in application

---

## 5. Redis Memory High

### Alert: `RedisMemoryHigh`

### Diagnosis
```bash
# Check Redis memory
redis-cli -h redis-cluster -a $REDIS_PASSWORD INFO memory
```

### Remediation
1. Check for memory leaks in application
2. Increase Redis `maxmemory`
3. Adjust `maxmemory-policy` (allkeys-lru)
4. Check for large keys: `redis-cli --bigkeys`

---

## 6. Kafka Consumer Lag

### Alert: `MaxwellCDCConsumerLag` / `KafkaConsumerLag`

### Diagnosis
```bash
# Check consumer lag
kafka-consumer-groups.sh --bootstrap-server kafka:9092 --group maxwell-cdc-consumer --describe
```

### Remediation
1. Scale consumer replicas
2. Increase partition count
3. Optimize consumer processing
4. Check for dead letter queue buildup

---

## 6. Redis Memory High

### Alert: `RedisMemoryHigh`

### Diagnosis
```bash
# Check Redis memory
redis-cli -h redis-cluster -a $REDIS_PASSWORD INFO memory
```

### Remediation
1. Check for memory leaks in application
2. Increase Redis `maxmemory`
3. Adjust `maxmemory-policy` (allkeys-lru)
4. Check for large keys: `redis-cli --bigkeys`

---

## 7. Kafka Consumer Lag

### Alert: `MaxwellCDCConsumerLag` / `KafkaConsumerLag`

### Diagnosis
```bash
# Check consumer lag
kafka-consumer-groups.sh --bootstrap-server kafka:9092 --group maxwell-cdc-consumer --describe
```

### Remediation
1. Scale consumer replicas
2. Increase partition count
3. Optimize consumer processing
4. Check for dead letter queue buildup

---

## 7. Circuit Breaker Open

### Alert: `CircuitBreakerOpen`

### Diagnosis
```promql
circuit_breaker_state > 0
```

### Remediation
1. Check downstream service health
2. Check circuit breaker metrics
3. Verify fallback responses work
4. If false positive, adjust thresholds

---

## 8. Rate Limit Exceeded

### Alert: `GlobalRateLimitExceeded` / `TenantRateLimitHot`

### Diagnosis
```promql
rate(rate_limit_rejected_total[5m])
```

### Remediation
1. Check if legitimate traffic spike
2. Increase rate limits if legitimate
3. Check for abuse/DDoS
4. Add WAF rules if attack

---

## 9. Secrets Rotation Failure

### Alert: `SecretsRotationFailure`

### Diagnosis
```bash
# Check Vault status
vault status

# Check secret renewal
vault read secret/data/<path>
```

### Remediation
1. Check Vault connectivity
2. Verify AppRole credentials
3. Check secret TTL
4. Manual rotation if needed

---

## 9. Secrets Rotation Failure

### Alert: `SecretsRotationFailure`

### Diagnosis
```bash
# Check Vault status
vault status

# Check secret renewal
vault read secret/data/<path>
```

### Remediation
1. Check Vault connectivity
2. Verify AppRole credentials
3. Check secret TTL
4. Manual rotation if needed

---

## 10. Kafka Consumer Lag

### Alert: `MaxwellCDCConsumerLag` / `KafkaConsumerLag`

### Diagnosis
```bash
# Check consumer lag
kafka-consumer-groups.sh --bootstrap-server kafka:9092 --group maxwell-cdc-consumer --describe
```

### Remediation
1. Scale consumer replicas
2. Increase partition count
3. Optimize consumer processing
4. Check for dead letter queue buildup

---

## 8. Rate Limit Exceeded

### Alert: `GlobalRateLimitExceeded` / `TenantRateLimitHot`

### Diagnosis
```promql
rate(rate_limit_rejected_total[5m])
```

### Remediation
1. Check if legitimate traffic spike
2. Increase rate limits if legitimate
3. Check for abuse/DDoS
4. Add WAF rules if attack

---

## 9. Secrets Rotation Failure

### Alert: `SecretsRotationFailure`

### Diagnosis
```bash
# Check Vault status
vault status

# Check secret renewal
vault read secret/data/<path>
```

### Remediation
1. Check Vault connectivity
2. Verify AppRole credentials
3. Check secret TTL
4. Manual rotation if needed

---

## 10. Kafka Consumer Lag

### Alert: `MaxwellCDCConsumerLag` / `KafkaConsumerLag`

### Diagnosis
```bash
# Check consumer lag
kafka-consumer-groups.sh --bootstrap-server kafka:9092 --group maxwell-cdc-consumer --describe
```

### Remediation
1. Scale consumer replicas
2. Increase partition count
3. Optimize consumer processing
4. Check for dead letter queue buildup

---

## 9. Secrets Rotation Failure

### Alert: `SecretsRotationFailure`

### Diagnosis
```bash
# Check Vault status
vault status

# Check secret renewal
vault read secret/data/<path>
```

### Remediation
1. Check Vault connectivity
2. Verify AppRole credentials
3. Check secret TTL
4. Manual rotation if needed

---

## 10. Kafka Consumer Lag

### Alert: `MaxwellCDCConsumerLag` / `KafkaConsumerLag`

### Diagnosis
```bash
# Check consumer lag
kafka-consumer-groups.sh --bootstrap-server kafka:9092 --group maxwell-cdc-consumer --describe
```

### Remediation
1. Scale consumer replicas
2. Increase partition count
3. Optimize consumer processing
4. Check for dead letter queue buildup

---

## 11. Redis Memory Pressure

### Alert: `RedisMemoryHigh`

### Diagnosis
```bash
# Check Redis memory
redis-cli -h redis-cluster -a $REDIS_PASSWORD INFO memory
```

### Remediation
1. Check for memory leaks in application
2. Increase Redis `maxmemory`
3. Adjust `maxmemory-policy` (allkeys-lru)
4. Check for large keys: `redis-cli --bigkeys`

---

## 12. Circuit Breaker Open

### Alert: `CircuitBreakerOpen`

### Diagnosis
```promql
circuit_breaker_state > 0
```

### Remediation
1. Check downstream service health
2. Check circuit breaker metrics
3. Verify fallback responses work
4. If false positive, adjust thresholds

---

## 13. Rate Limit Exceeded

### Alert: `GlobalRateLimitExceeded` / `TenantRateLimitHot`

### Diagnosis
```promql
rate(rate_limit_rejected_total[5m])
```

### Remediation
1. Check if legitimate traffic spike
2. Increase rate limits if legitimate
3. Check for abuse/DDoS
4. Add WAF rules if attack

---

## 14. Secrets Rotation Failure

### Alert: `SecretsRotationFailure`

### Diagnosis
```bash
# Check Vault status
vault status

# Check secret renewal
vault read secret/data/<path>
```

### Remediation
1. Check Vault connectivity
2. Verify AppRole credentials
3. Check secret TTL
4. Manual rotation if needed

---

## 14. Certificate Expiration

### Alert: `CertificateExpiringSoon` / `CertificateExpired`

### Diagnosis
```bash
# Check certificate expiration
openssl x509 -in cert.pem -text -noout | grep -E "Not Before|Not After"
```

### Remediation
1. Auto-renewal via cert-manager
2. Manual renewal if automation fails
3. Update Kubernetes TLS secrets
4. Reload affected services

---

## 15. Postgres Replication Lag

### Alert: `PostgresReplicationLagHigh`

### Diagnosis
```sql
SELECT client_addr, state, sync_priority, sync_state, 
       pg_wal_lsn_diff(pg_current_wal_lsn(), replay_lsn) as lag_bytes
FROM pg_stat_replication;
```

### Remediation
1. Check network between primary/replica
2. Check replica disk I/O
3. Increase `wal_sender_timeout`
4. Consider synchronous -> async for non-critical

---

## Escalation Contacts

| Service | Primary On-Call | Secondary | Slack Channel |
|---------|----------------|-----------|---------------|
| Auth | @auth-oncall | @auth-lead | #auth-oncall |
| Catalog | @catalog-oncall | @catalog-lead | #catalog-oncall |
| Commerce | @commerce-oncall | @commerce-lead | #commerce-oncall |
| Identity | @identity-oncall | @identity-lead | #identity-oncall |
| Engagement | @engagement-oncall | @engagement-lead | #engagement-oncall |
| Notification | @notification-oncall | @notification-lead | #notification-oncall |
| Tenant | @tenant-oncall | @tenant-lead | #tenant-oncall |
| Admin | @admin-oncall | @admin-lead | #admin-oncall |
| Platform/Infra | @platform-oncall | @infra-lead | #platform-oncall |

---

## Useful Commands Quick Reference

```bash
# Restart service
kubectl rollout restart deployment/<service> -n bhukkad-platform

# Scale service
kubectl scale deployment/<service> --replicas=<N> -n bhukkad-platform

# View logs
kubectl logs -n bhukkad-platform -l app=<service> --tail=100 -f

# Port forward for debugging
kubectl port-forward -n bhukkad-platform svc/<service> <local-port>:<port>

# Check config
kubectl get configmap <name> -n bhukkad-platform -o yaml

# View secret
kubectl get secret <name> -n bhukkad-platform -o yaml

# Force rollout restart
kubectl rollout restart deployment/<service> -n bhukkad-platform

# Check HPA status
kubectl get hpa -n bhukkad-platform

# Check PDB status
kubectl get pdb -n bhukkad-platform

# Check NetworkPolicy
kubectl get networkpolicy -n bhukkad-platform
```

---

## Post-Incident Process

1. **Create Incident Report** within 24h
2. **Root Cause Analysis** within 48h
3. **Action Items** assigned with owners/dates
4. **Runbook Update** if new failure mode
5. **Review** in next team retrospective

---

*Last Updated: 2026-12-06 | Next Review: 2027-03-06 | Owner: Platform Engineering*
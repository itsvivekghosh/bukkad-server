# Bhukkad Platform Runbooks

## Table of Contents
1. [Service Deployment](#service-deployment)
2. [Incident Response](#incident-response)
3. [Database Operations](#database-operations)
3. [Kafka Operations](#kafka-operations)
4. [Redis Operations](#redis-operations)
5. [Disaster Recovery](#disaster-recovery)
6. [Runbook Templates](#runbook-templates)

---

## Service Deployment

### Standard Deployment Process

```bash
# 1. Build Docker image
docker build -t bhukkad/<service>:<version> .

# 2. Run security scan
docker run --rm -v /var/run/docker.sock:/var/run/docker.sock aquasec/trivy image bhukkad/<service>:<version>

# 3. Push to registry
docker push registry.bhukkad.com/bhukkad/<service>:<version>

# 4. Deploy to staging
kubectl set image deployment/<service> <service>=registry.bhukkad.com/bhukkad/<service>:<version> -n bhukkad-staging

# 5. Run smoke tests
kubectl exec -it test-runner -- npm run test:smoke -- --service=<service>

# 6. Deploy to production (blue-green)
kubectl apply -f k8s/blue-green/<service>-blue.yaml
kubectl apply -f k8s/blue-green/<service>-green.yaml
# Switch traffic via ingress
kubectl patch ingress <service> -p '{"spec":{"rules":[{"host":"api.bhukkad.com","http":{"paths":[{"path":"/api/v1/<service>","backend":{"serviceName":"<service>-green","servicePort":8080}}]}}'
```

### Rollback Procedure

```bash
# Quick rollback (last known good)
kubectl rollout undo deployment/<service> -n bhukkad

# Specific revision rollback
kubectl rollout undo deployment/<service> --to-revision=<revision> -n bhukkad

# Blue-green rollback (instant)
kubectl patch ingress <service> -p '{"spec":{"rules":[{"host":"api.bhukkad.com","http":{"paths":[{"path":"/api/v1/<service>","backend":{"serviceName":"<service>-blue","servicePort":8080}}]}}'
```

### Health Check Verification

```bash
# Check service health
kubectl exec -it <pod> -- curl -f http://localhost:8080/health

# Check all pods
kubectl get pods -n bhukkad -l app=<service> -o wide

# Check service endpoints
kubectl get endpoints <service> -n bhukkad

# Check logs
kubectl logs -n bhukkad -l app=<service> --tail=100 -f
```

---

## Incident Response

### Severity Levels

| Severity | Definition | Response Time | Escalation |
|----------|------------|---------------|------------|
| SEV-1 | Critical business impact, data loss, security breach | 15 min | Page on-call + Manager |
| SEV-2 | Major feature degraded, significant user impact | 30 min | Page on-call |
| SEV-3 | Minor feature degraded, minor user impact | 2 hours | Assign to team |
| SEV-4 | Low priority, cosmetic issues | Next business day | Add to backlog |

### Incident Response Flow

```
1. DETECT
   - Alert fires (Prometheus/Alertmanager)
   - Customer reports issue
   - Internal monitoring detects anomaly

2. TRIAGE (5 min)
   - Acknowledge alert in PagerDuty/Opsgenie
   - Check dashboard: https://grafana.bhukkad.com/d/bhukkad-overview
   - Check logs: kubectl logs -n bhukkad -l app=<service> --tail=100
   - Check traces: https://jaeger.bhukkad.com

3. DIAGNOSE (15 min)
   - Identify root cause
   - Check dependencies: kubectl get pods -n bhukkad
   - Check external dependencies (Postgres, Redis, Kafka)
   - Check recent deployments: kubectl rollout history deployment/<service>

4. MITIGATE
   - Apply workaround (circuit breaker, feature flag, scale up)
   - Rollback if recent deploy: kubectl rollout undo deployment/<service>
   - Scale: kubectl scale deployment/<service> --replicas=<N>

5. RESOLVE
   - Deploy fix
   - Verify: Check dashboards, run smoke tests
   - Close incident

6. POSTMORTEM (within 48 hours)
   - Complete postmortem template
   - Share with team
   - Create action items
```

### Common Incidents & Solutions

#### Service Down (SEV-1)
```bash
# 1. Check pod status
kubectl get pods -n bhukkad -l app=<service>

# 2. Check logs
kubectl logs -n bhukkad -l app=<service> --tail=100 -f

# 3. Check events
kubectl get events -n bhukkad --sort-by=.metadata.creationTimestamp

# 4. Quick fixes
# - Restart pod: kubectl delete pod -n bhukkad -l app=<service>
# - Scale up: kubectl scale deployment/<service> --replicas=5
# - Rollback: kubectl rollout undo deployment/<service>
```

#### High Latency (SEV-2)
```bash
# 1. Check dashboard
# https://grafana.bhukkad.com/d/bhukkad-<service>

# 2. Check database
kubectl exec -it <postgres-pod> -- psql -c "SELECT * FROM pg_stat_activity WHERE state='active';"

# 3. Check slow queries
kubectl exec -it <postgres-pod> -- psql -c "SELECT query, calls, mean_time FROM pg_stat_statements ORDER BY mean_time DESC LIMIT 10;"

# 3. Scale up
kubectl scale deployment/<service> --replicas=10

# 4. Enable circuit breaker
kubectl patch configmap <service>-config -p '{"data":{"circuit_breaker.enabled":"true"}}'
```

#### Database Issues (SEV-1)
```bash
# 1. Check connections
kubectl exec -it <postgres-pod> -- psql -c "SELECT count(*) FROM pg_stat_activity;"

# 2. Kill long-running queries
kubectl exec -it <postgres-pod> -- psql -c "SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE state='active' AND now() - query_start > interval '5 minutes';"

# 3. Check locks
kubectl exec -it <postgres-pod> -- psql -c "SELECT * FROM pg_locks WHERE NOT granted;"

# 4. Scale connection pool
kubectl patch configmap <service>-config -p '{"data":{"database.max_conns":"50"}}'
kubectl rollout restart deployment/<service>
```

#### Kafka Lag (SEV-2)
```bash
# 1. Check consumer lag
kubectl exec -it <kafka-pod> -- kafka-consumer-groups.sh --bootstrap-server localhost:9092 --group <group> --describe

# 2. Scale consumer
kubectl scale deployment/<service> --replicas=10

# 3. Increase partitions (requires topic recreation)
kubectl exec -it <kafka-pod> -- kafka-topics.sh --alter --topic <topic> --partitions 24 --bootstrap-server localhost:9092
```

#### High Error Rate (SEV-1/SEV-2)
```bash
# 1. Check error logs
kubectl logs -n bhukkad -l app=<service> --tail=500 | grep -i error

# 2. Check specific errors
kubectl logs -n bhukkad -l app=<service> --tail=1000 | grep -i "timeout\|connection refused\|connection reset"

# 3. Check dependencies
kubectl get pods -n bhukkad -l app=postgres,redis,kafka

# 4. Enable circuit breaker
kubectl patch configmap <service>-config -p '{"data":{"circuit_breaker.enabled":"true","circuit_breaker.failure_threshold":"0.3"}}'
```

---

## Database Operations

### Backup & Restore

```bash
# Backup (automated daily at 02:00 UTC)
kubectl exec -it <postgres-pod> -- pg_dump -U postgres -d bhukkad > backup_$(date +%Y%m%d).sql

# Restore
kubectl exec -i <postgres-pod> -- psql -U postgres -d bhukkad < backup_20240115.sql

# Point-in-time recovery
pg_basebackup -h <host> -U postgres -D /var/lib/postgresql/data -P -v -R -X stream
```

### Migration Management

```bash
# Run migrations
kubectl exec -it <service-pod> -- ./migrate up

# Rollback migration
kubectl exec -it <service-pod> -- ./migrate down 1

# Check migration status
kubectl exec -it <service-pod> -- ./migrate status

# Create new migration
kubectl exec -it <service-pod> -- ./migrate create "add_column_to_orders"
```

### Connection Pool Tuning

```bash
# Check current connections
kubectl exec -it <postgres-pod> -- psql -c "SELECT count(*), state FROM pg_stat_activity GROUP BY state;"

# Update pool size
kubectl patch configmap <service>-config -p '{"data":{"database.max_conns":"50","database.min_conns":"10"}}'
kubectl rollout restart deployment/<service>
```

---

## Kafka Operations

### Topic Management

```bash
# Create topic
kubectl exec -it <kafka-pod> -- kafka-topics.sh --create \
  --topic bhukkad.orders.created \
  --partitions 12 \
  --replication-factor 3 \
  --bootstrap-server localhost:9092

# List topics
kubectl exec -it <kafka-pod> -- kafka-topics.sh --list --bootstrap-server localhost:9092

# Describe topic
kubectl exec -it <kafka-pod> -- kafka-topics.sh --describe --topic bhukkad.orders.created --bootstrap-server localhost:9092

# Increase partitions
kubectl exec -it <kafka-pod> -- kafka-topics.sh --alter --topic bhukkad.orders.created --partitions 24 --bootstrap-server localhost:9092

# Delete topic
kubectl exec -it <kafka-pod> -- kafka-topics.sh --delete --topic old-topic --bootstrap-server localhost:9092
```

### Consumer Group Management

```bash
# List consumer groups
kubectl exec -it <kafka-pod> -- kafka-consumer-groups.sh --bootstrap-server localhost:9092 --list

# Describe consumer group
kubectl exec -it <kafka-pod> -- kafka-consumer-groups.sh --bootstrap-server localhost:9092 --group commerce-service --describe

# Reset offset (use with caution)
kubectl exec -it <kafka-pod> -- kafka-consumer-groups.sh --bootstrap-server localhost:9092 --group commerce-service --reset-offsets --to-earliest --topic bhukkad.orders.created --execute
```

### Monitoring

```bash
# Check consumer lag
kubectl exec -it <kafka-pod> -- kafka-consumer-groups.sh --bootstrap-server localhost:9092 --group commerce-service --describe

# Check under-replicated partitions
kubectl exec -it <kafka-pod> -- kafka-topics.sh --bootstrap-server localhost:9092 --describe --under-replicated-partitions

# Check controller
kubectl exec -it <kafka-pod> -- zookeeper-shell localhost:2181 get /controller
```

---

## Redis Operations

### Memory Management

```bash
# Check memory usage
kubectl exec -it <redis-pod> -- redis-cli INFO memory

# Check keyspace
kubectl exec -it <redis-pod> -- redis-cli INFO keyspace

# Flush specific DB
kubectl exec -it <redis-pod> -- redis-cli FLUSHDB

# Scan for large keys
kubectl exec -it <redis-pod> -- redis-cli --bigkeys

# Memory fragmentation
kubectl exec -it <redis-pod> -- redis-cli INFO memory | grep fragmentation
```

### Key Management

```bash
# Find keys by pattern
kubectl exec -it <redis-pod> -- redis-cli KEYS "session:*"

# Delete keys by pattern
kubectl exec -it <redis-pod> -- redis-cli KEYS "session:*" | xargs redis-cli DEL

# TTL management
kubectl exec -it <redis-pod> -- redis-cli TTL "session:123"
kubectl exec -it <redis-pod> -- redis-cli EXPIRE "session:123" 3600
```

### Memory Optimization

```bash
# Check fragmentation
kubectl exec -it <redis-pod> -- redis-cli INFO memory | grep mem_fragmentation_ratio

# Defragment (if ratio > 1.5)
kubectl exec -it <redis-pod> -- redis-cli MEMORY PURGE

# Set maxmemory policy
kubectl exec -it <redis-pod> -- redis-cli CONFIG SET maxmemory-policy allkeys-lru
```

---

## Disaster Recovery

### Recovery Time Objectives (RTO) & Recovery Point Objectives (RPO)

| Component | RTO | RPO |
|-----------|-----|-----|
| PostgreSQL | 30 min | 5 min |
| Redis | 15 min | 1 min |
| Kafka | 30 min | 0 (sync replication) |
| Services | 10 min | 0 (stateless) |

### Full Cluster Restore

```bash
#!/bin/bash
# disaster-recovery.sh

set -e

NAMESPACE="bhukkad"
BACKUP_DATE=${1:-$(date +%Y%m%d)}

echo "Starting disaster recovery for $BACKUP_DATE"

# 1. Restore PostgreSQL
echo "Restoring PostgreSQL..."
kubectl exec -i postgres-0 -n bhukkad -- psql -U postgres -d bhukkad < /backups/postgres_${BACKUP_DATE}.sql

# 2. Restore Redis
echo "Restoring Redis..."
kubectl exec -it redis-0 -n bhukkad -- redis-cli FLUSHALL
kubectl exec -i redis-0 -n bhukkad -- redis-cli < /backups/redis_${BACKUP_DATE}.rdb

# 3. Restore Kafka (if needed)
# Note: Kafka uses replication, usually no restore needed
# Only restore if data loss occurred
# kubectl exec -it kafka-0 -- kafka-topics.sh --create ...

# 4. Restart services
kubectl rollout restart deployment -n bhukkad

# 5. Verify
sleep 30
kubectl get pods -n bhukkad
kubectl get pods -n bhukkad -o wide

echo "Disaster recovery completed"
```

### Backup Verification

```bash
#!/bin/bash
# verify-backups.sh

BACKUP_DIR="/backups"
DATE=$(date +%Y%m%d)

# Check PostgreSQL backup
if [ -f "$BACKUP_DIR/postgres_${DATE}.sql" ]; then
    echo "PostgreSQL backup exists"
    # Test restore to temp DB
    createdb -h localhost -U postgres test_restore_${DATE}
    psql -h localhost -U postgres -d test_restore_${DATE} < $BACKUP_DIR/postgres_${DATE}.sql
    dropdb -h localhost -U postgres test_restore_${DATE}
    echo "PostgreSQL backup verified"
else
    echo "ERROR: PostgreSQL backup missing!"
    exit 1
fi

# Check Redis backup
if [ -f "$BACKUP_DIR/redis_${DATE}.rdb" ]; then
    echo "Redis backup exists"
else
    echo "ERROR: Redis backup missing!"
    exit 1
fi

echo "All backups verified successfully"
```

### Blue-Green Deployment

```yaml
# k8s/blue-green/service-blue-green.yaml
apiVersion: v1
kind: Service
metadata:
  name: commerce-service
  namespace: bhukkad
spec:
  selector:
    app: commerce-service
    version: blue  # Switch between blue/green
  ports:
    - port: 8080
      targetPort: 8080
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: commerce-service-blue
  namespace: bhukkad
spec:
  replicas: 3
  selector:
    matchLabels:
      app: commerce-service
      version: blue
  template:
    metadata:
      labels:
        app: commerce-service
        version: blue
    spec:
      containers:
      - name: commerce-service
        image: registry.bhukkad.com/bhukkad/commerce-service:v1.2.3
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: commerce-service-green
  namespace: bhukkad
spec:
  replicas: 0
  selector:
    matchLabels:
      app: commerce-service
      version: green
  template:
    metadata:
      labels:
        app: commerce-service
        version: green
    spec:
      containers:
      - name: commerce-service
        image: registry.bhukkad.com/bhukkad/commerce-service:v1.2.4
```

```bash
# Switch traffic to green
kubectl patch service commerce-service -p '{"spec":{"selector":{"version":"green"}}}'

# Verify
curl -f http://commerce-service.bhukkad:8080/health

# Rollback if issues
kubectl patch service commerce-service -p '{"spec":{"selector":{"version":"blue"}}}'
```

---

## Runbook Templates

### Incident Runbook Template

```markdown
# Incident Runbook: <INCIDENT_TITLE>

## Overview
- **Service**: <service-name>
- **Severity**: SEV-<1-4>
- **Owner**: <team-name>
- **Last Updated**: <date>

## Symptoms
- <symptom 1>
- <symptom 2>

## Diagnosis
1. Check <dashboard/link>
2. Run: `<diagnostic command>`
3. Expected: <expected result>
   - If not: <action>

## Resolution
1. <step 1>
2. <step 2>

## Verification
- [ ] <check 1>
- [ ] <check 2>

## Post-Incident
- [ ] Postmortem scheduled
- [ ] Action items created
- [ ] Documentation updated
```

### Postmortem Template

```markdown
# Postmortem: <INCIDENT_ID> - <TITLE>

## Summary
- **Date**: <date>
- **Duration**: <start> - <end> (<duration>)
- **Severity**: SEV-<1-4>
- **Impact**: <users affected, revenue loss, etc.>

## Timeline
- <timestamp>: <event>
- <timestamp>: <event>

## Root Cause
<root cause analysis>

## Resolution
<what fixed it>

## Action Items
- [ ] <action 1> - Owner: <owner> - Due: <date>
- [ ] <action 2> - Owner: <owner> - Due: <date>

## Lessons Learned
- <lesson 1>
- <lesson 2>
```

---

## Contact Information

### On-Call Rotation
- **Primary**: <name> - <pagerduty>
- **Secondary**: <name> - <pagerduty>

### Escalation Contacts
- **Engineering Manager**: <name> - <phone>
- **Director of Engineering**: <name> - <phone>
- **VP Engineering**: <name> - <phone>

### External Dependencies
- **PostgreSQL**: <cloud-provider> support - <case-url>
- **Redis**: <cloud-provider> support - <case-url>
- **Kafka**: <cloud-provider> support - <case-url>
- **Cloud Provider**: <provider> support - <case-url>

---

*Last Updated: <date> | Version: <version> | Owner: <team>*
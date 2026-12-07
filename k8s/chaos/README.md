# Chaos Engineering Experiments for Bhukkad Platform

This document describes the chaos engineering experiments designed to validate the resilience of the Bhukkad platform at 100K TPS.

## Experiment Categories

### 1. Infrastructure Chaos

#### PostgreSQL Primary Kill
- **Target**: `postgres-primary` StatefulSet (1 replica)
- **Action**: Pod kill for 30 seconds
- **Frequency**: Every 1 hour
- **Expected Behavior**: 
  - Automatic failover to replica within 30 seconds
  - PgBouncer redirects connections to new primary
  - No data loss (synchronous replication)
  - API returns 503 for < 30 seconds during failover

#### PgBouncer Kill
- **Target**: `pgbouncer` Deployment (3 replicas)
- **Action**: Pod kill for 15 seconds
- **Frequency**: Every 2 hours
- **Expected Behavior**:
  - Other PgBouncer instances handle traffic
  - Connection pool rebalances within 15 seconds
  - No connection drops for clients using health checks

#### Redis Cluster Kill
- **Target**: `redis-cluster` StatefulSet (6 replicas, 3 masters)
- **Action**: Pod kill for 30 seconds
- **Frequency**: Every 2 hours
- **Expected Behavior**:
  - Automatic failover to replica within 10 seconds
  - Cluster continues serving reads/writes
  - No data loss (AOF persistence)

#### Kafka Broker Kill
- **Target**: `kafka` StatefulSet (6 brokers)
- **Action**: Pod kill for 60 seconds
- **Frequency**: Every 4 hours
- **Expected Behavior**:
  - ISR (In-Sync Replicas) maintains quorum
  - Producer retries with exponential backoff
  - No message loss (min.insync.replicas=2)

### 2. Network Chaos

#### Service Latency Injection
- **Target**: `commerce` service
- **Action**: Add 200ms latency with 25% correlation, 50ms jitter
- **Frequency**: Every 3 hours
- **Expected Behavior**:
  - Circuit breakers trip after threshold
  - Fallback responses served
  - Latency p99 < 2 seconds

#### Network Partition
- **Target**: `catalog` service
- **Action**: Network partition (both directions)
- **Frequency**: Every 4 hours
- **Expected Behavior**:
  - Service detects partition via health checks
  - Graceful degradation (cached responses)
  - Automatic recovery when partition heals

### 3. Resource Chaos

#### CPU Stress
- **Target**: `gateway` service
- **Action**: 80% CPU load on 2 workers for 60 seconds
- **Frequency**: Every 2 hours
- **Expected Behavior**:
  - HPA scales up replicas
  - Request queuing with backpressure
  - Latency increases but stays within SLA

#### Memory Stress
- **Target**: `identity` service
- **Action**: 512MB memory allocation on 2 workers for 60 seconds
- **Frequency**: Every 3 hours
- **Expected Behavior**:
  - OOM killer doesn't trigger (limits set)
  - GC pressure handled gracefully
  - No request failures

#### Disk I/O Latency
- **Target**: `postgres-primary`
- **Action**: 50ms I/O latency
- **Frequency**: Every 4 hours
- **Expected Behavior**:
  - Query timeouts handled
  - Connection pool waits
  - No data corruption

### 4. Time Chaos

#### Clock Drift
- **Target**: `auth` service
- **Action**: -10 seconds clock offset
- **Frequency**: Every 6 hours
- **Expected Behavior**:
  - JWT validation handles clock skew
  - Token refresh works correctly
  - No authentication failures

## Running Experiments

### Prerequisites
```bash
# Install Chaos Mesh
helm repo add chaos-mesh https://charts.chaos-mesh.org
helm install chaos-mesh chaos-mesh/chaos-mesh -n chaos-mesh --create-namespace

# Verify installation
kubectl get pods -n chaos-mesh
```

### Running All Experiments
```bash
# Apply all chaos experiments
kubectl apply -f k8s/chaos/chaos-experiments.yaml

# Check status
kubectl get podchaos,networkchaos,stresschaos,iochaos,timechaos -n bhukkad-platform
```

### Running Individual Experiments
```bash
# Run specific experiment
kubectl apply -f - <<EOF
apiVersion: chaos-mesh.org/v1alpha1
kind: PodChaos
metadata:
  name: manual-postgres-kill
  namespace: bhukkad-platform
spec:
  action: pod-failure
  mode: one
  duration: "30s"
  selector:
    namespaces:
      - bhukkad-platform
    labelSelectors:
      app: postgres
      role: primary
EOF
```

### Monitoring During Experiments
```bash
# Watch metrics in Grafana
# Dashboard: Bhukkad Platform - Chaos Engineering

# Key metrics to watch:
# - Error rate (should stay < 1%)
# - Latency p99 (should stay < 2s)
# - Throughput (should recover within 30s)
# - Pod restarts (should be minimal)
```

## Expected Results

| Experiment | Max Downtime | Error Rate | Recovery Time |
|------------|-------------|------------|---------------|
| PostgreSQL Primary Kill | 30s | < 0.1% | < 30s |
| PgBouncer Kill | 15s | < 0.05% | < 15s |
| Redis Kill | 30s | < 0.1% | < 10s |
| Kafka Kill | 60s | < 0.1% | < 30s |
| Latency Injection | 0s | < 0.1% | Immediate |
| Network Partition | 30s | < 0.5% | < 60s |
| CPU Stress | 0s | < 0.1% | < 60s |
| Memory Stress | 0s | < 0.1% | < 60s |
| Disk I/O Latency | 0s | < 0.1% | < 60s |
| Clock Drift | 0s | < 0.1% | Immediate |

## Safety Guidelines

1. **Never run in production** without prior staging validation
2. **Always have rollback plan** - `kubectl delete` the chaos resource
2. **Monitor actively** during experiments
3. **Run during low-traffic hours** initially
4. **Document results** for each experiment run
5. **Gradually increase** blast radius (mode: one → fixed → percentage)

## CI/CD Integration

```yaml
# .github/workflows/chaos-engineering.yml
name: Chaos Engineering
on:
  schedule:
    - cron: '0 2 * * 1'  # Weekly on Monday 2 AM
  workflow_dispatch:

jobs:
  chaos-experiments:
    runs-on: self-hosted
    steps:
      - uses: actions/checkout@v4
      - name: Run Chaos Experiments
        run: |
          kubectl apply -f k8s/chaos/chaos-experiments.yaml
          sleep 3600  # Run for 1 hour
          kubectl delete -f k8s/chaos/chaos-experiments.yaml
      - name: Collect Metrics
        run: |
          # Export Grafana dashboards
          # Compare with baseline
      - name: Report Results
        run: |
          # Post results to Slack/Confluence
```
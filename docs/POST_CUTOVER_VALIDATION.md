# Post-Cutover Monitoring & Alerting Validation

## Overview
After the cutover, validate that all monitoring and alerting is working correctly.

## Validation Checklist

### 1. Metrics Collection
- [ ] Prometheus scraping all 6 services (`up{job=~".+"} == 1`)
- [ ] Custom business metrics present (orders_total, payments_total, etc.)
- [ ] No gaps in metric data

### 2. Logging
- [ ] Loki receiving logs from all services
- [ ] Log levels correct (INFO/WARN/ERROR)
- [ ] No sensitive data in logs

### 3. Tracing
- [ ] Jaeger receiving traces
- [ ] Trace propagation across services
- [ ] Span attributes correct

### 4. Alerting
- [ ] All alert rules loaded in Prometheus
- [ ] Alertmanager routing configured
- [ ] Test alerts firing correctly

### 5. Dashboards
- [ ] Grafana dashboards showing data
- [ ] All panels rendering
- [ ] No stale data

## Validation Commands

```bash
# 1. Check Prometheus targets
curl -s http://localhost:9090/api/v1/targets | jq '.data.activeTargets[] | {job: .labels.job, health: .health}'

# 2. Check Loki
curl -s http://localhost:3100/ready

# 3. Check Jaeger
curl -s http://localhost:16686/api/services

# 4. Check Alertmanager
curl -s http://localhost:9094/api/v1/alerts

# 5. Check Grafana
curl -s http://localhost:3000/api/health
```

## Sign-off
- [ ] All validations passed
- [ ] On-call team notified
- [ ] Documentation updated
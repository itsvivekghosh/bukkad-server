# Bhukkad Backend Operations Runbook

## Overview
This runbook covers the operational procedures for the Bhukkad backend services after the Go migration.

## Services
- **Identity** (port 8080): Authentication, JWT, user management
- **Catalog** (port 8081): Restaurant, menu, search
- **Commerce** (port 8082): Orders, payments, delivery
- **Engagement** (port 8083): Social, loyalty, chat
- **Admin** (port 8084): Analytics, admin operations
- **Gateway** (port 8000): API gateway, routing

## Infrastructure
- **PostgreSQL**: Databases on localhost:5432
- **Redis**: Ports 6379-6386
- **Kafka**: localhost:9092
- **Elasticsearch**: localhost:9200
- **Prometheus**: localhost:9090
- **Grafana**: localhost:3000
- **Loki**: localhost:3100
- **Jaeger**: localhost:16686

## Common Operations

### Health Checks
```bash
# Check all services
for port in 8080 8081 8082 8083 8084 8000; do
  curl -s http://localhost:$port/health | jq .
done
```

### View Logs
```bash
# Loki logs
curl -s "http://localhost:3100/loki/api/v1/query_range?query={job=~\"identity|catalog|commerce|engagement|admin\"}" | jq .

# Docker logs
docker logs -f identity
docker logs -f catalog
```

### Metrics
```bash
# Prometheus metrics
curl -s http://localhost:9090/api/v1/query?query=up | jq .

# Service-specific metrics
curl -s http://localhost:8080/metrics | grep http_
```

### Scaling
```bash
# Scale a service
docker-compose -f services/identity/docker-compose.yml up -d --scale identity=3
```

### Rollback
```bash
# Rollback to Java
./scripts/cutover.sh 0

# Rollback a specific service
docker-compose -f services/catalog/docker-compose.yml down
docker-compose -f services/catalog-java/docker-compose.yml up -d
```

## Alert Response

### High Error Rate (>5%)
1. Check Prometheus: `http://localhost:9090/graph?g0.expr=sum(rate(http_requests_total{status=~\"5..\"}[5m]))`
2. Check service logs in Loki
3. If persists, rollback: `./scripts/cutover.sh 0`

### Service Down
1. Check health: `curl http://localhost:<port>/health`
2. Check logs: `docker logs <service>`
3. Restart: `docker-compose restart <service>`

### Database Issues
1. Check connections: `psql -h localhost -U postgres -c "SELECT count(*) FROM pg_stat_activity;"`
2. Check slow queries: `psql -h localhost -U postgres -c "SELECT query, mean_exec_time FROM pg_stat_statements ORDER BY mean_exec_time DESC LIMIT 10;"`

## Cutover Schedule
- Week 1: 10% traffic to Go
- Week 2: 50% traffic to Go
- Week 3: 100% traffic to Go
- Week 4: Decommission Java

## Emergency Contacts
- On-call: [Your contact]
- Escalation: [Escalation contact]
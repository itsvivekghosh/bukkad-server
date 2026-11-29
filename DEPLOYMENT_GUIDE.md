# BHUKKAD Go Fiber — Deployment Guide

## Architecture

```
                    ┌─────────────┐
                    │   Gateway   │ :8000
                    │  (Fiber)    │
                    └──────┬──────┘
                           │
          ┌────────────────┼────────────────┐
          │                │                │
    ┌─────▼─────┐   ┌─────▼─────┐   ┌─────▼─────┐
    │ Identity  │   │  Catalog  │   │ Commerce  │
    │  :8080    │   │  :8081    │   │  :8082    │
    └───────────┘   └───────────┘   └───────────┘
          │                │                │
    ┌─────▼─────┐   ┌─────▼─────┐   ┌─────▼─────┐
    │Engagement │   │   Admin   │   │  Redis    │
    │  :8083    │   │  :8084    │   │  :6379    │
    └───────────┘   └───────────┘   └───────────┘
          │                │
    ┌─────▼────────────────▼─────┐
    │       PostgreSQL           │ :5432
    │  (5 databases: identity,   │
    │   catalog, commerce,       │
    │   engagement, admin)       │
    └────────────────────────────┘
```

## Prerequisites

- Docker 24+ and Docker Compose v2
- 4 CPU cores, 8GB RAM minimum
- 20GB disk space

## Quick Start (Docker Compose)

```bash
# 1. Clone and build
git clone <repo>
cd backend-server

# 2. Start all services
docker compose up -d

# 3. Verify health
curl http://localhost:8080/health   # identity
curl http://localhost:8081/health   # catalog
curl http://localhost:8082/health   # commerce
curl http://localhost:8083/health   # engagement
curl http://localhost:8084/health   # admin
curl http://localhost:8000/health   # gateway

# 4. Run database migrations
docker compose exec postgres psql -U postgres -d identity -f /docker-entrypoint-initdb.d/full_identity_schema.sql
docker compose exec postgres psql -U postgres -d catalog -f /docker-entrypoint-initdb.d/full_catalog_schema.sql
docker compose exec postgres psql -U postgres -d commerce -f /docker-entrypoint-initdb.d/full_commerce_schema.sql
docker compose exec postgres psql -U postgres -d engagement -f /docker-entrypoint-initdb.d/full_engagement_schema.sql
docker compose exec postgres psql -U postgres -d admin -f /docker-entrypoint-initdb.d/full_admin_schema.sql
```

## Environment Variables

| Variable | Service | Default | Description |
|----------|---------|---------|-------------|
| `PORT` | All | 8080 | HTTP listen port |
| `DATABASE_URL` | All | — | PostgreSQL connection string |
| `REDIS_ADDR` | All | localhost:6379 | Redis address |
| `JWT_SECRET` | identity, admin | — | HMAC secret for JWT |
| `JWT_PUBLIC_KEY` | All | — | RSA public key (optional) |
| `KAFKA_BROKERS` | All | localhost:9092 | Kafka broker list |
| `GATEWAY_PORT` | gateway | 8080 | Gateway listen port |
| `RAZORPAY_KEY` | commerce | — | Razorpay API key |
| `RAZORPAY_SECRET` | commerce | — | Razorpay API secret |

## Production Deployment (Kubernetes)

```yaml
# See k8s/ directory for full manifests
apiVersion: apps/v1
kind: Deployment
metadata:
  name: identity
spec:
  replicas: 3
  selector:
    matchLabels:
      app: identity
  template:
    metadata:
      labels:
        app: identity
    spec:
      containers:
      - name: identity
        image: bhukkad/identity:latest
        ports:
        - containerPort: 8080
        env:
        - name: DATABASE_URL
          valueFrom:
            secretKeyRef:
              name: db-secrets
              key: identity-url
        - name: JWT_SECRET
          valueFrom:
            secretKeyRef:
              name: jwt-secrets
              key: secret
        livenessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 10
          periodSeconds: 10
        readinessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 5
          periodSeconds: 5
```

## Monitoring

```bash
# Start Prometheus + Grafana
docker compose -f docker-compose.yml -f docker-compose.monitoring.yml up -d

# Prometheus: http://localhost:9090
# Grafana: http://localhost:3000 (admin/admin)
```

## CI/CD

GitHub Actions workflow at `.github/workflows/ci.yml`:
- Build & test all 7 modules
- Lint with golangci-lint
- Docker image build
- Parity audit
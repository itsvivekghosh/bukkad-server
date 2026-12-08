# Catalog Service

Enterprise-grade catalog management service built with Go Fiber v2, following Spring Boot-style architecture.

## Architecture

Follows the same layered architecture as the identity service:
- Controller → Service → Repository → Entity
- Standardized API responses, exception handling, validation
- Structured logging with trace/request ID propagation
- OpenTelemetry distributed tracing
- Prometheus metrics

## Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | /health/live | Liveness probe |
| GET | /health/ready | Readiness probe |
| GET | /metrics | Prometheus metrics |

## Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| APP_NAME | catalog-service | Service name |
| DB_HOST | localhost | Database host |
| DB_PORT | 5432 | Database port |
| SERVER_PORT | 8080 | HTTP server port |
| LOG_LEVEL | info | Log level |

## Running

```bash
cd services/catalog
go run ./cmd/api
```

## Testing

```bash
go test ./...
```

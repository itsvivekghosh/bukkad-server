# Dockerfile for gateway service (source build; context is repo root)
FROM golang:1.27-alpine AS builder
WORKDIR /app
RUN apk add --no-cache git
COPY go.work go.work.sum ./
COPY platform ./platform
COPY gen/go ./gen/go
COPY services/gateway ./services/gateway
COPY services/admin/go.mod services/admin/go.sum ./services/admin/
COPY services/admin/integration_test/go.mod services/admin/integration_test/go.sum ./services/admin/integration_test/
COPY services/auth/go.mod services/auth/go.sum ./services/auth/
COPY services/catalog/go.mod services/catalog/go.sum ./services/catalog/
COPY services/commerce/go.mod services/commerce/go.sum ./services/commerce/
COPY services/engagement/go.mod services/engagement/go.sum ./services/engagement/
COPY services/identity/go.mod services/identity/go.sum ./services/identity/
COPY services/notification/go.mod services/notification/go.sum ./services/notification/
COPY services/platform-lib/go.mod services/platform-lib/go.sum ./services/platform-lib/
COPY services/tenant/go.mod services/tenant/go.sum ./services/tenant/
WORKDIR /app/services/gateway
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /bin/server ./cmd/api
FROM alpine:3.19
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=builder /bin/server /app/server
EXPOSE 8000
ENTRYPOINT ["/app/server"]

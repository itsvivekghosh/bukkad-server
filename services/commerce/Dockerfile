# Dockerfile for commerce service (production)
FROM golang:1.23-alpine AS builder
WORKDIR /app
RUN apk add --no-cache git gcc musl-dev
COPY go.mod go.sum ./
RUN go mod download
COPY . .
WORKDIR /app/services/commerce
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /bin/server ./cmd/server

FROM alpine:3.19
RUN apk add --no-cache ca-certificates tzdata && \
    addgroup -g 1000 app && \
    adduser -u 1000 -G app -s /bin/sh -D app
WORKDIR /app
COPY --from=builder /bin/server /app/server
USER app
EXPOSE 8103
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD wget --no-verbose --tries=1 --spider http://localhost:8103/health/live || exit 1
ENTRYPOINT ["/app/server"]
# Dockerfile for engagement service (source build; context is repo root)
FROM golang:1.27-alpine AS builder
WORKDIR /app
RUN apk add --no-cache git
COPY . .
WORKDIR /app/services/engagement
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /bin/server ./cmd/api
FROM alpine:3.19
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=builder /bin/server /app/server
EXPOSE 8104
ENTRYPOINT ["/app/server"]

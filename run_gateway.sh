#!/bin/bash
export JWT_PRIVATE_KEY="$(cat /Users/vivekghosh/Documents/vivekghosh/bhukkad/backend-server/.jwt.env | head -1 | sed 's/JWT_PRIVATE_KEY=//' | sed 's/\\n/\n/g')"
export DATABASE_URL="postgres://bhukkad:bhukkad_pass@localhost:5432/bhukkad?sslmode=disable"
export REDIS_URL=redis://localhost:6379
export REDIS_HOST=localhost
export REDIS_PORT=6379
export KAFKA_BROKERS=localhost:9092
export JWT_ISSUER=bhukkad-auth
export JWT_AUDIENCE=bhukkad-api
export JWKS_URL=http://localhost:8107/.well-known/jwks.json
export GATEWAY_COOKIE_SIGN_KEY=dev-cookie-signing-key-change-me
export APP_ENV=development
export PORT=8090
export IDENTITY_SERVICE_URL=http://localhost:8107
export CATALOG_SERVICE_URL=http://localhost:8101
export COMMERCE_SERVICE_URL=http://localhost:8103
export TENANT_SERVICE_URL=http://localhost:8086
export NOTIFICATION_SERVICE_URL=http://localhost:8105
export ENGAGEMENT_SERVICE_URL=http://localhost:8104
export ADMIN_SERVICE_URL=http://localhost:8106
exec /tmp/gateway-server

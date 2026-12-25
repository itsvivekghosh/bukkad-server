#!/bin/bash
export JWT_PRIVATE_KEY="$(cat /Users/vivekghosh/Documents/vivekghosh/bhukkad/backend-server/.jwt.env | head -1 | sed 's/JWT_PRIVATE_KEY=//' | sed 's/\\n/\n/g')"
export DATABASE_URL="postgres://bhukkad:bhukkad_pass@localhost:5432/bhukkad?sslmode=disable"
export DATABASE_HOST=localhost
export DATABASE_PORT=5432
export REDIS_URL=redis://localhost:6379
export REDIS_HOST=localhost
export REDIS_PORT=6379
export KAFKA_BROKERS=localhost:9092
export NOTIFICATION_SERVICE_URL=http://localhost:8105
export JWT_ISSUER=bhukkad-auth
export JWT_AUDIENCE=bhukkad-api
export JWKS_URL=http://localhost:8107/.well-known/jwks.json
export DATABASE_USER=bhukkad
export DATABASE_PASSWORD=bhukkad_pass
export DATABASE_NAME=bhukkad
export DATABASE_DATABASE=bhukkad
export SERVER_PORT=8104
export PORT=8104
exec /tmp/engagement-server

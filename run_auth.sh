#!/bin/bash
export JWT_PRIVATE_KEY="$(cat /Users/vivekghosh/Documents/vivekghosh/bhukkad/backend-server/.jwt.env | head -1 | sed 's/JWT_PRIVATE_KEY=//' | sed 's/\\n/\n/g')"
export DATABASE_HOST=localhost
export DATABASE_PORT=5432
export DATABASE_DATABASE=auth
export DATABASE_USER=bhukkad
export DATABASE_PASSWORD=bhukkad_pass
export DATABASE_SSLMODE=disable
export REDIS_URL=redis://localhost:6379
export REDIS_HOST=localhost
export REDIS_PORT=6379
export KAFKA_BROKERS=localhost:9092
export JWT_ISSUER=bhukkad-auth
export JWT_AUDIENCE=bhukkad-api
export PORT=8080
exec /tmp/auth-server

#!/bin/bash
export JWT_PRIVATE_KEY="$(cat /Users/vivekghosh/Documents/vivekghosh/bhukkad/backend-server/.jwt.env | head -1 | sed 's/JWT_PRIVATE_KEY=//' | sed 's/\\n/\n/g')"
export DATABASE_URL="postgres://bhukkad:bhukkad_pass@localhost:5432/bhukkad?sslmode=disable"
export REDIS_ADDR=localhost:6379
export REDIS_HOST=localhost
export REDIS_PORT=6379
export PORT=8107
export KAFKA_BROKERS=localhost:9092
export JWT_ISSUER=bhukkad-auth
export JWT_AUDIENCE=bhukkad-api
exec /tmp/identity-server

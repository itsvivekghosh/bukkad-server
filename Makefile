.PHONY: all build test integration integration-up integration-down clean proto generate wire

SERVICES := auth tenant catalog commerce admin notification gateway

all: build test

build:
	@for s in $(SERVICES); do \
		echo "== build $$s =="; \
		(cd services/$$s && CGO_ENABLED=0 go build -buildvcs=false ./cmd/server) || exit 1; \
	done
	@echo "All services built."

test:
	@for s in $(SERVICES); do \
		echo "== test $$s =="; \
		(cd services/$$s && CGO_ENABLED=0 go test ./internal/...) || exit 1; \
	done
	@echo "All unit tests passed."

# Integration tests run against real Postgres/Redis from docker-compose.integration.yml.
integration-up:
	@docker compose -f docker-compose.integration.yml up -d
	@echo "Waiting for dependencies to become healthy..."
	@sleep 10

integration-down:
	@docker compose -f docker-compose.integration.yml down

integration: integration-up
	@for s in auth tenant catalog commerce admin; do \
		echo "== integration $$s =="; \
		(cd services/$$s && CGO_ENABLED=0 go test -tags=integration -timeout 120s ./test/integration/...) || exit 1; \
	done
	@$(MAKE) integration-down
	@echo "All integration tests passed."

proto:
	buf generate

generate: proto
	go generate ./...

wire:
	@for s in $(SERVICES); do \
		echo "== wire $$s =="; \
		(cd services/$$s && go generate ./...) || exit 1; \
	done

clean:
	@for s in $(SERVICES); do (cd services/$$s && go clean ./...); done
	@echo "Cleaned."
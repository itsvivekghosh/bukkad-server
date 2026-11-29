.PHONY: all build test integration integration-up integration-down clean

SERVICES := identity-go catalog-go commerce-go engagement-go admin-go gateway-go

all: build test

build:
	@for s in $(SERVICES); do \
		echo "== build $$s =="; \
		(cd $$s && CGO_ENABLED=0 go build -buildvcs=false ./cmd/server) || exit 1; \
	done
	@echo "All services built."

test:
	@for s in $(SERVICES); do \
		echo "== test $$s =="; \
		(cd $$s && CGO_ENABLED=0 go test ./internal/...) || exit 1; \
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
	@for s in identity-go catalog-go engagement-go admin-go; do \
		echo "== integration $$s =="; \
		(cd $$s && CGO_ENABLED=0 go test -tags=integration -timeout 120s ./test/integration/...) || exit 1; \
	done
	@$(MAKE) integration-down
	@echo "All integration tests passed."

clean:
	@for s in $(SERVICES); do (cd $$s && go clean ./...); done
	@echo "Cleaned."
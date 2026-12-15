.PHONY: test test-live vet build clean

# Offline smoke tests (no services required)
test:
	GOWORK=off go test ./...

# Live end-to-end tests (requires the full stack on localhost)
test-live:
	BHUKKAD_E2E_LIVE=1 GOWORK=off go test -run TestLive -v ./...

vet:
	GOWORK=off go vet ./...

build:
	GOWORK=off go build ./...

clean:
	rm -rf bin coverage.out coverage.html

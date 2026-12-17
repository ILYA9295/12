.DEFAULT_GOAL := verify

.PHONY: verify verify-full verify-foundation test test-race vet fmt

verify: verify-foundation test test-race vet

verify-full: verify
	./scripts/verify-foundation.sh --require-all

verify-foundation:
	./scripts/verify-foundation.sh

test:
	go test ./...

test-race:
	go test -race ./...

vet:
	go vet ./...

fmt:
	go fmt ./...

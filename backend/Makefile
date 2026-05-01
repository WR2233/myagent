.PHONY: test test-unit test-integration lint build clean help

help:
	@echo "Available commands:"
	@echo "  make test-unit         - Run unit tests (no DB needed)"
	@echo "  make test-integration  - Run integration tests with in-memory repo"
	@echo "  make test              - Run all tests"
	@echo "  make lint              - Run linter"
	@echo "  make build             - Build the server binary"
	@echo "  make clean             - Remove generated files"

test-unit:
	go test ./internal/usecase/... ./internal/domain/... -v -race

test-integration:
	go test ./internal/... -v -race

test: test-unit test-integration

lint:
	golangci-lint run ./...

build:
	go build -o bin/server ./cmd/server

clean:
	rm -rf bin/

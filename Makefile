# Makefile for Ethereum Indexer Project

.PHONY: help build build-indexer build-api test test-unit test-integration test-contract run-indexer run-api migrate-up migrate-down docker-build docker-up docker-down docker-logs clean

# Default target
help:
	@echo "Ethereum Indexer Project"
	@echo ""
	@echo "Available targets:"
	@echo "  build           Build both indexer and API"
	@echo "  build-indexer   Build indexer only"
	@echo "  build-api       Build API only"
	@echo "  test           Run all tests"
	@echo "  test-unit      Run unit tests"
	@echo "  test-integration Run integration tests (requires Docker)"
	@echo "  test-contract  Run contract tests"
	@echo "  run-indexer    Run indexer locally"
	@echo "  run-api        Run API locally"
	@echo "  migrate-up     Run database migrations up"
	@echo "  migrate-down   Rollback database migrations"
	@echo "  docker-build   Build Docker images"
	@echo "  docker-up      Start services with Docker Compose"
	@echo "  docker-down    Stop services with Docker Compose"
	@echo "  docker-logs    View Docker Compose logs"
	@echo "  clean          Clean build artifacts"
	@echo "  help           Show this help message"

# Build targets
build: build-indexer build-api

build-indexer:
	@echo "Building indexer..."
	go build -o bin/indexer ./cmd/indexer

build-api:
	@echo "Building API..."
	go build -o bin/api ./cmd/api

# Test targets
test: test-unit test-integration test-contract

test-unit:
	@echo "Running unit tests..."
	go test ./tests/unit/... -v

test-integration:
	@echo "Running integration tests..."
	@echo "Note: Requires Docker to be running"
	go test ./tests/integration/... -v

test-contract:
	@echo "Running contract tests..."
	go test ./tests/contract/... -v

# Run targets
run-indexer: build-indexer
	@echo "Starting indexer..."
	./bin/indexer --config configs/config.yaml

run-api: build-api
	@echo "Starting API..."
	./bin/api --config configs/config.yaml

# Migration targets
migrate-up:
	@echo "Running database migrations up..."
	@if [ -f scripts/migrate/main.go ]; then \
		go run scripts/migrate/main.go up; \
	else \
		echo "Migration script not found at scripts/migrate/main.go"; \
	fi

migrate-down:
	@echo "Rolling back database migrations..."
	@if [ -f scripts/migrate/main.go ]; then \
		go run scripts/migrate/main.go down; \
	else \
		echo "Migration script not found at scripts/migrate/main.go"; \
	fi

# Docker targets
docker-build:
	@echo "Building Docker images..."
	docker-compose build

docker-up:
	@echo "Starting services with Docker Compose..."
	docker-compose up -d

docker-down:
	@echo "Stopping services with Docker Compose..."
	docker-compose down

docker-logs:
	@echo "Showing Docker Compose logs..."
	docker-compose logs -f

# Clean target
clean:
	@echo "Cleaning build artifacts..."
	rm -rf bin/
	rm -rf coverage/
	go clean
	docker-compose down -v 2>/dev/null || true

# Development helpers
dev-indexer:
	@echo "Starting indexer with hot reload (requires air)..."
	@if command -v air >/dev/null 2>&1; then \
		air -c .air.indexer.toml; \
	else \
		echo "air not installed. Installing..."; \
		go install github.com/cosmtrek/air@latest; \
		air -c .air.indexer.toml; \
	fi

dev-api:
	@echo "Starting API with hot reload (requires air)..."
	@if command -v air >/dev/null 2>&1; then \
		air -c .air.api.toml; \
	else \
		echo "air not installed. Installing..."; \
		go install github.com/cosmtrek/air@latest; \
		air -c .air.api.toml; \
	fi

# Code quality
lint:
	@echo "Running linter..."
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run; \
	else \
		echo "golangci-lint not installed. Installing..."; \
		go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest; \
		golangci-lint run; \
	fi

fmt:
	@echo "Formatting code..."
	go fmt ./...

vet:
	@echo "Running go vet..."
	go vet ./...

# Dependency management
deps:
	@echo "Downloading dependencies..."
	go mod download

tidy:
	@echo "Tidying go.mod..."
	go mod tidy

vendor:
	@echo "Creating vendor directory..."
	go mod vendor
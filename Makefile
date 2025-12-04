.PHONY: help dev run build clean docker-up docker-down test

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

dev: ## Run with hot reload using Air
	air

run: ## Run without hot reload
	go run cmd/api/main.go

build: ## Build the application
	go build -o bin/api cmd/api/main.go

clean: ## Clean build artifacts
	rm -rf tmp/ bin/

docker-up: ## Start Docker services (postgres, redis)
	docker compose -f docker-compose.dev.yml up -d

docker-down: ## Stop Docker services
	docker compose -f docker-compose.dev.yml down

docker-logs: ## View Docker logs
	docker compose -f docker-compose.dev.yml logs -f

test: ## Run tests
	go test -v ./...

test-coverage: ## Run tests with coverage
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out

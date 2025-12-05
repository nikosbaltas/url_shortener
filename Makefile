.PHONY: help dev run build clean docker-dev-up docker-dev-down docker-dev-logs docker-dev-build docker-prod-up docker-prod-down docker-prod-logs docker-prod-build docker-clean test

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-20s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

# Local development (without Docker)
dev: ## Run with hot reload using Air (local)
	air

run: ## Run without hot reload (local)
	go run cmd/api/main.go

build: ## Build the application (local)
	go build -o bin/api cmd/api/main.go

clean: ## Clean build artifacts
	rm -rf tmp/ bin/

# Development Docker commands
docker-dev-up: ## Start all services in development mode (with hot reload)
	docker compose -f docker-compose.dev.yml up

docker-dev-up-d: ## Start all services in development mode (detached)
	docker compose -f docker-compose.dev.yml up -d

docker-dev-down: ## Stop development services
	docker compose -f docker-compose.dev.yml down

docker-dev-down-v: ## Stop development services and remove volumes
	docker compose -f docker-compose.dev.yml down -v

docker-dev-logs: ## View development logs
	docker compose -f docker-compose.dev.yml logs -f

docker-dev-build: ## Rebuild development images
	docker compose -f docker-compose.dev.yml build

docker-dev-restart: ## Restart development services
	docker compose -f docker-compose.dev.yml restart

# Production Docker commands
docker-prod-up: ## Start all services in production mode
	docker compose up

docker-prod-up-d: ## Start all services in production mode (detached)
	docker compose up -d

docker-prod-down: ## Stop production services
	docker compose down

docker-prod-down-v: ## Stop production services and remove volumes
	docker compose down -v

docker-prod-logs: ## View production logs
	docker compose logs -f

docker-prod-build: ## Rebuild production images
	docker compose build

docker-prod-restart: ## Restart production services
	docker compose restart

# Docker utilities
docker-clean: ## Remove all containers, images, and volumes
	docker compose -f docker-compose.dev.yml down -v
	docker compose down -v
	docker system prune -f

docker-ps: ## Show running containers
	docker ps -a

# Testing
test: ## Run tests
	go test -v ./...

test-coverage: ## Run tests with coverage
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out

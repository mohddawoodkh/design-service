.PHONY: help build run test clean docker-build docker-up docker-down migrate

# Variables
BINARY_NAME=design-service
DOCKER_COMPOSE=docker-compose

help: ## Display this help screen
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'

build: ## Build the application
	@echo "Building $(BINARY_NAME)..."
	go build -o bin/$(BINARY_NAME) cmd/main.go

run: ## Run the application
	@echo "Running $(BINARY_NAME)..."
	go run cmd/main.go

test: ## Run all tests
	@echo "Running all tests..."
	go test -v ./...

test-unit: ## Run unit tests only
	@echo "Running unit tests..."
	go test -v ./internal/...

test-coverage: ## Run tests with coverage
	@echo "Running tests with coverage..."
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

test-race: ## Run tests with race detector
	@echo "Running tests with race detector..."
	go test -race ./...

test-bench: ## Run benchmarks
	@echo "Running benchmarks..."
	go test -bench=. -benchmem ./...

test-verbose: ## Run tests with verbose output
	@echo "Running tests with verbose output..."
	go test -v -count=1 ./...

clean: ## Clean build artifacts
	@echo "Cleaning..."
	rm -rf bin/
	go clean

deps: ## Download dependencies
	@echo "Downloading dependencies..."
	go mod download
	go mod tidy

docker-build: ## Build Docker image
	@echo "Building Docker image..."
	docker build -t $(BINARY_NAME):latest .

docker-up: ## Start all services with docker-compose
	@echo "Starting services..."
	$(DOCKER_COMPOSE) up -d

docker-down: ## Stop all services
	@echo "Stopping services..."
	$(DOCKER_COMPOSE) down

docker-logs: ## View logs
	$(DOCKER_COMPOSE) logs -f design-service

docker-restart: docker-down docker-up ## Restart all services

migrate: ## Run database migrations
	@echo "Running migrations..."
	docker exec -i $$(docker ps -qf "name=postgres") psql -U postgres -d design_service < migrations/001_init.sql

# Development helpers
dev: docker-up ## Start development environment
	@echo "Development environment started"
	@echo "Service: http://localhost:8080"
	@echo "MinIO Console: http://localhost:9001"
	@echo "PostgreSQL: localhost:5432"

format: ## Format code
	go fmt ./...

lint: ## Run linter
	golangci-lint run

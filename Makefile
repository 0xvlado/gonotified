.PHONY: help build test clean docker-build docker-up docker-down docker-logs publish-test

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-20s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build the Go binary
	@echo "Building gonotified..."
	@go build -o gonotified ./cmd/service
	@echo "✓ Build complete: ./gonotified"

test: ## Run all tests
	@echo "Running tests..."
	@go test ./... -v

test-coverage: ## Run tests with coverage
	@echo "Running tests with coverage..."
	@go test ./... -coverprofile=coverage.out
	@go tool cover -html=coverage.out -o coverage.html
	@echo "✓ Coverage report: coverage.html"

clean: ## Clean build artifacts
	@echo "Cleaning..."
	@rm -f gonotified coverage.out coverage.html
	@echo "✓ Clean complete"

docker-build: ## Build Docker image
	@echo "Building Docker image..."
	@docker compose build
	@echo "✓ Docker build complete"

docker-up: ## Start all services
	@echo "Starting services..."
	@docker compose up -d
	@echo "✓ Services started"
	@echo ""
	@echo "RabbitMQ Management: http://localhost:15672 (guest/guest)"
	@echo "MongoDB: mongodb://localhost:27017"
	@echo ""
	@echo "View logs: make docker-logs"

docker-down: ## Stop all services
	@echo "Stopping services..."
	@docker compose down
	@echo "✓ Services stopped"

docker-logs: ## View service logs
	@docker compose logs -f service

docker-restart: docker-down docker-up ## Restart all services

publish-test: ## Publish a test message (requires running services)
	@echo "Publishing test message..."
	@docker compose exec publisher sh /scripts/publish-test-message.sh

mongo-shell: ## Open MongoDB shell
	@docker compose exec mongodb mongosh gonotified

rabbitmq-ui: ## Open RabbitMQ Management UI in browser
	@echo "Opening RabbitMQ Management UI..."
	@open http://localhost:15672 || xdg-open http://localhost:15672 || echo "Open http://localhost:15672 in your browser"

lint: ## Run golangci-lint
	@echo "Running linter..."
	@golangci-lint run ./...

fmt: ## Format code
	@echo "Formatting code..."
	@go fmt ./...
	@echo "✓ Code formatted"

mod-tidy: ## Tidy go modules
	@echo "Tidying modules..."
	@go mod tidy
	@echo "✓ Modules tidied"

dev-setup: ## Setup development environment
	@echo "Setting up development environment..."
	@go mod download
	@echo "✓ Dependencies downloaded"
	@echo ""
	@echo "Next steps:"
	@echo "1. Place your firebase-adminsdk.json in the project root"
	@echo "2. Run: make docker-up"
	@echo "3. Run: make publish-test"

all: clean fmt mod-tidy test build ## Run all checks and build

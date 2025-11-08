.PHONY: help build run test clean lint fmt docker-build docker-up docker-down migrate-up migrate-down

# Variables
APP_NAME=app
DOCKER_IMAGE=go-template
MAIN_PATH=./cmd/app

help: ## Display this help screen
	@grep -h -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'

build: ## Build the application binary
	@echo "Building $(APP_NAME)..."
	@go build -o bin/$(APP_NAME) $(MAIN_PATH)

run: ## Run the application
	@echo "Running $(APP_NAME)..."
	@go run $(MAIN_PATH)

test: ## Run tests
	@echo "Running tests..."
	@go test -v -race -coverprofile=coverage.txt -covermode=atomic ./...

test-coverage: test ## Run tests with coverage report
	@go tool cover -html=coverage.txt -o coverage.html
	@echo "Coverage report generated: coverage.html"

clean: ## Clean build artifacts
	@echo "Cleaning..."
	@rm -rf bin/
	@rm -f coverage.txt coverage.html

lint: ## Run linter
	@echo "Running linter..."
	@golangci-lint run ./... || echo "Note: Install golangci-lint to run linting"

fmt: ## Format code
	@echo "Formatting code..."
	@go fmt ./...
	@go vet ./...

tidy: ## Tidy go modules
	@echo "Tidying modules..."
	@go mod tidy

install-tools: ## Install development tools
	@echo "Installing tools..."
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

docker-build: ## Build Docker image
	@echo "Building Docker image..."
	@docker build -t $(DOCKER_IMAGE):latest .

docker-up: ## Start services with docker-compose
	@echo "Starting services..."
	@docker-compose up -d

docker-down: ## Stop services with docker-compose
	@echo "Stopping services..."
	@docker-compose down

docker-logs: ## View docker-compose logs
	@docker-compose logs -f

migrate-up: ## Run database migrations up
	@echo "Running migrations up..."
	@go run $(MAIN_PATH) migrate up

migrate-down: ## Run database migrations down
	@echo "Running migrations down..."
	@go run $(MAIN_PATH) migrate down

migrate-create: ## Create a new migration file (usage: make migrate-create name=create_users_table)
	@echo "Creating migration..."
	@goose -dir migrations create $(name) sql

dev: ## Run in development mode with hot reload (requires air)
	@air || (echo "Install air: go install github.com/cosmtrek/air@latest" && exit 1)

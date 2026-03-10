.PHONY: help build run test clean lint fmt proto docker-build docker-up docker-down

# Variables
APP_NAME=app
DOCKER_IMAGE=hiring-service
MAIN_PATH=./cmd/app
PROTO_DIR=proto/hiring-service
OUT_DIR=proto/hiring-service/gen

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

proto: ## Generate Go code from proto files
	@echo "Generating Go code from proto files..."
	@mkdir -p $(OUT_DIR)
	@protoc --go_out=$(OUT_DIR) --go_opt=paths=source_relative \
		--go-grpc_out=$(OUT_DIR) --go-grpc_opt=paths=source_relative \
		--grpc-gateway_out=$(OUT_DIR) --grpc-gateway_opt=paths=source_relative \
		--grpc-gateway_opt=generate_unbound_methods=true \
		--proto_path=proto/hiring-service \
		--proto_path=proto/third_party \
		proto/hiring-service/*.proto
	@echo "Proto generation complete!"

proto-clean: ## Clean generated proto files
	@echo "Cleaning generated proto files..."
	@rm -f $(OUT_DIR)/*.pb.go
	@echo "Clean complete!"

install-tools: ## Install development tools
	@echo "Installing tools..."
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	@go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	@go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@latest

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

dev: ## Run in development mode with hot reload (requires air)
	@air || (echo "Install air: go install github.com/cosmtrek/air@latest" && exit 1)

otel-up: ## Start OpenTelemetry stack (Jaeger + Collector)
	@echo "Starting OpenTelemetry stack..."
	@docker-compose -f docker-compose.otel.yaml up -d
	@echo "Jaeger UI available at http://localhost:16686"

otel-down: ## Stop OpenTelemetry stack
	@echo "Stopping OpenTelemetry stack..."
	@docker-compose -f docker-compose.otel.yaml down

otel-logs: ## View OpenTelemetry stack logs
	@docker-compose -f docker-compose.otel.yaml logs -f

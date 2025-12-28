.PHONY: help build run test clean docker-build docker-up docker-down lint fmt

# Default target
help:
	@echo "Available targets:"
	@echo "  build         - Build the application binary"
	@echo "  run           - Run the application"
	@echo "  test          - Run all tests"
	@echo "  test-unit     - Run unit tests"
	@echo "  test-int      - Run integration tests"
	@echo "  bench         - Run benchmarks"
	@echo "  clean         - Remove build artifacts"
	@echo "  docker-build  - Build Docker image"
	@echo "  docker-up     - Start services with docker-compose"
	@echo "  docker-down   - Stop services"
	@echo "  lint          - Run golangci-lint"
	@echo "  fmt           - Format code"
	@echo "  deps          - Install dependencies"

# Build the application
build:
	@echo "Building..."
	@go build -o bin/api cmd/api/main.go

# Run the application
run:
	@echo "Running application..."
	@go run cmd/api/main.go

# Run all tests
test:
	@echo "Running tests..."
	@go test -v -race -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html

# Run unit tests only
test-unit:
	@echo "Running unit tests..."
	@go test -v -race -short ./...

# Run integration tests
test-int:
	@echo "Running integration tests..."
	@go test -v -race -tags=integration ./tests/integration/...

# Run benchmarks
bench:
	@echo "Running benchmarks..."
	@go test -bench=. -benchmem ./...

# Clean build artifacts
clean:
	@echo "Cleaning..."
	@rm -rf bin/
	@rm -f coverage.out coverage.html
	@go clean

# Build Docker image
docker-build:
	@echo "Building Docker image..."
	@docker build -t stablecoin-aggregator:latest -f deployments/docker/Dockerfile .

# Start services with docker-compose
docker-up:
	@echo "Starting services..."
	@docker-compose up -d

# Stop services
docker-down:
	@echo "Stopping services..."
	@docker-compose down

# Run linter
lint:
	@echo "Running linter..."
	@golangci-lint run ./...

# Format code
fmt:
	@echo "Formatting code..."
	@go fmt ./...
	@gofmt -s -w .

# Install dependencies
deps:
	@echo "Installing dependencies..."
	@go mod download
	@go mod tidy

# Install dev tools
install-tools:
	@echo "Installing development tools..."
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
start: 
	@echo "cleaning go cache"
	go clean
	@echo "building hawkeye"
	go build -o api cmd/api/main.go
	@echo "starting server"
	./api
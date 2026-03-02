.PHONY: build test test-coverage test-integration run docker-build docker-up docker-down clean lint format bench help

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOTEST=$(GOCMD) test
GOLINT=$(GOCMD) vet
BINARY_NAME=go-play-api
PORT=3000

# Default target
help:
	@echo "Go Play API - Makefile Commands"
	@echo "================================"
	@echo "make build           - Build the binary"
	@echo "make test            - Run unit tests"
	@echo "make test-coverage   - Run tests with coverage"
	@echo "make test-integration - Run integration tests"
	@echo "make run             - Run the API server"
	@echo "make docker-build    - Build Docker image"
	@echo "make docker-up       - Start services with docker-compose"
	@echo "make docker-down     - Stop services"
	@echo "make clean           - Clean build artifacts"
	@echo "make lint            - Run linter"
	@echo "make format          - Format code"
	@echo "make bench           - Run benchmarks"

# Build the binary
build:
	@echo "Building $(BINARY_NAME)..."
	$(GOBUILD) -o $(BINARY_NAME) -buildvcs=false ./cmd/api
	@echo "Build complete: ./$(BINARY_NAME)"

# Run tests
test:
	@echo "Running unit tests..."
	$(GOTEST) -v -race -short ./...

# Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	$(GOTEST) -v -race -coverprofile=coverage.out -covermode=atomic ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

# Run integration tests
test-integration:
	@echo "Running integration tests..."
	RUN_INTEGRATION_TESTS=1 $(GOTEST) -v -race -run "Integration" ./...

# Run the API server
run:
	@echo "Starting API server on port $(PORT)..."
	$(GOBUILD) -o $(BINARY_NAME) -buildvcs=false ./cmd/api && ./$(BINARY_NAME)

# Build Docker image
docker-build:
	@echo "Building Docker image..."
	docker build -t go-play-api:latest .
	@echo "Image built: go-play-api:latest"

# Start services with docker-compose
docker-up:
	@echo "Starting services..."
	docker-compose up -d
	@echo "Services started. API available at http://localhost:$(PORT)"

# Stop services
docker-down:
	@echo "Stopping services..."
	docker-compose down

# Clean build artifacts
clean:
	@echo "Cleaning..."
	rm -f $(BINARY_NAME)
	rm -f coverage.out coverage.html
	rm -rf dist/
	@echo "Clean complete"

# Run linter
lint:
	@echo "Running linter..."
	$(GOLINT) ./...

# Format code
format:
	@echo "Formatting code..."
	$(GOCMD) fmt ./...
	$(GOCMD) mod tidy
	@echo "Format complete"

# Run benchmarks
bench:
	@echo "Running benchmarks..."
	$(GOCMD) test -bench=. -benchmem -memprofile=mem.out ./...
	$(GOCMD) tool pprof -text mem.out | head -30

# All-in-one: format, lint, test, build
all: format lint test build
# GoNova Makefile

.PHONY: help build run test clean docker-build docker-run docker-stop deps fmt lint vet

# Default target
help:
	@echo "Available targets:"
	@echo "  build       - Build the GoNova binary"
	@echo "  run         - Run GoNova locally"
	@echo "  test        - Run tests"
	@echo "  clean       - Clean build artifacts"
	@echo "  docker-build- Build Docker image"
	@echo "  docker-run  - Run with Docker Compose"
	@echo "  docker-stop - Stop Docker Compose services"
	@echo "  deps        - Download dependencies"
	@echo "  fmt         - Format code"
	@echo "  lint        - Run linter"
	@echo "  vet         - Run go vet"

# Build the application
build:
	@echo "Building GoNova..."
	go build -o bin/gonova ./cmd/main.go

# Run the application locally
run: build
	@echo "Starting GoNova..."
	./bin/gonova -config=config.yaml

# Run tests
test:
	@echo "Running tests..."
	go test -v ./...

# Clean build artifacts
clean:
	@echo "Cleaning..."
	rm -rf bin/
	go clean

# Build Docker image
docker-build:
	@echo "Building Docker image..."
	docker build -t gonova:latest .

# Run with Docker Compose
docker-run:
	@echo "Starting services with Docker Compose..."
	docker-compose up -d

# Stop Docker Compose services
docker-stop:
	@echo "Stopping services..."
	docker-compose down

# Download dependencies
deps:
	@echo "Downloading dependencies..."
	go mod download
	go mod tidy

# Format code
fmt:
	@echo "Formatting code..."
	go fmt ./...

# Run linter (requires golangci-lint)
lint:
	@echo "Running linter..."
	golangci-lint run

# Run go vet
vet:
	@echo "Running go vet..."
	go vet ./...

# Development setup
dev-setup: deps
	@echo "Setting up development environment..."
	@echo "Installing golangci-lint..."
	@which golangci-lint > /dev/null || curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b $$(go env GOPATH)/bin v1.54.2

# Full development cycle
dev: fmt vet test build
	@echo "Development cycle complete!"

# Create binary directory
bin:
	mkdir -p bin

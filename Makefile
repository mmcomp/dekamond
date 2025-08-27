.PHONY: help build run test clean docker-build docker-run docker-stop

# Default target
help:
	@echo "Dekamond OTP Authentication Service"
	@echo "=================================="
	@echo ""
	@echo "Available commands:"
	@echo "  build        - Build the application"
	@echo "  run          - Run the application locally"
	@echo "  test         - Run all tests"
	@echo "  test-verbose - Run tests with verbose output"
	@echo "  clean        - Clean build artifacts"
	@echo "  docker-build - Build Docker image"
	@echo "  docker-run   - Run with Docker Compose"
	@echo "  docker-stop  - Stop Docker Compose services"
	@echo "  test-api     - Run API test script"
	@echo "  demo         - Run comprehensive API demo"
	@echo "  deps         - Download Go dependencies"
	@echo "  swagger      - Generate Swagger documentation"
	@echo "  install-tools - Install development tools"
	@echo "  lint         - Run code linter"
	@echo "  fmt          - Format code"

# Build the application
build:
	@echo "Building application..."
	go build -o main .

# Run the application locally
run:
	@echo "Running application locally..."
	go run main.go

# Run all tests
test:
	@echo "Running tests..."
	go test ./...

# Run tests with verbose output
test-verbose:
	@echo "Running tests with verbose output..."
	go test -v ./...

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	rm -f main
	go clean

# Download Go dependencies
deps:
	@echo "Downloading Go dependencies..."
	go mod tidy
	go mod download

# Build Docker image
docker-build:
	@echo "Building Docker image..."
	docker-compose build

# Run with Docker Compose
docker-run:
	@echo "Starting services with Docker Compose..."
	docker-compose up -d

# Stop Docker Compose services
docker-stop:
	@echo "Stopping Docker Compose services..."
	docker-compose down

# Run API test script
test-api:
	@echo "Running API test script..."
	./test_api.sh

# Run comprehensive API demo
demo:
	@echo "Running comprehensive API demo..."
	./demo_api.sh

# Install development tools
install-tools:
	@echo "Installing development tools..."
	go install github.com/swaggo/swag/cmd/swag@latest
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Generate Swagger documentation
swagger:
	@echo "Generating Swagger documentation..."
	swag init -g main.go

# Lint code
lint:
	@echo "Linting code..."
	golangci-lint run

# Format code
fmt:
	@echo "Formatting code..."
	go fmt ./...
	go vet ./...

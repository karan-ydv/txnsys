.PHONY: help setup dev test test-coverage build

# Default target
help:
	@echo "Available commands:"
	@echo "  make setup          - Install dependencies and set up the project"
	@echo "  make dev            - Run the application in development mode"
	@echo "  make test           - Run tests"
	@echo "  make test-coverage  - Run tests with coverage report"
	@echo "  make build          - Build the application"

# Setup project
setup:
	@echo "Setting up project..."
	@if [ ! -f .env ]; then \
		cp env.example .env; \
		cp env.test.example tests/.env.test; \
		echo "Created .env and tests/.env.test files from env.example and env.test.example"; \
	fi
	@go mod download
	@go mod tidy
	@echo "Checking if database 'txnsys' exists..."
	@if ! psql -U postgres -lqt | grep -qw txnsys; then \
		echo "Database 'txnsys' does not exist. Creating..."; \
		createdb -U postgres txnsys; \
		echo "Database 'txnsys' created successfully!"; \
	else \
		echo "Database 'txnsys' already exists."; \
	fi
	@echo "Checking if database 'txnsys_test' exists..."
	@if ! psql -U postgres -lqt | grep -qw txnsys_test; then \
		echo "Database 'txnsys_test' does not exist. Creating..."; \
		createdb -U postgres txnsys_test; \
		echo "Database 'txnsys_test' created successfully!"; \
	else \
		echo "Database 'txnsys_test' already exists."; \
	fi
	@if ! command -v goose > /dev/null 2>&1; then \
		echo ""; \
		echo "⚠️  goose is not installed."; \
		echo "Would you like to install it now? (y/n)"; \
		read -r response; \
		if [ "$$response" = "y" ] || [ "$$response" = "Y" ]; then \
			echo "Installing goose..."; \
			go install github.com/pressly/goose/v3/cmd/goose@latest; \
			echo "✅ goose installed successfully!"; \
			echo "Make sure $$(go env GOPATH)/bin is in your PATH"; \
		else \
			echo "You can install goose later with:"; \
			echo "  go install github.com/pressly/goose/v3/cmd/goose@latest"; \
		fi; \
	else \
		echo "✅ goose is already installed"; \
	fi
	@echo "Running migrations..."
	@goose up
	@echo "Migrations complete!"
	@echo ""
	@echo "Setup complete!"

# Run development server
dev:
	@echo "Starting development server..."
	@go run cmd/txnys/main.go

# Run tests
test:
	@echo "Running tests..."
	@cd tests && go test .

# Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	@cd tests && go test -coverprofile=coverage.out -coverpkg=txnsys/internal/... .
	@cd tests && go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: tests/coverage.html"

# Build the application
build:
	@echo "Building application..."
	@go build -o bin/txnys cmd/txnys/main.go
	@echo "Build complete: bin/txnys"

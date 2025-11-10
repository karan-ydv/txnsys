# Txnsys

A transaction system built with Go.

## Prerequisites

- Go 1.25.4 or later
- PostgreSQL 14.19 or later
- Make (recommended)
- [goose](https://github.com/pressly/goose) (for database migrations)

## Quick Start

### 1. Clone the repository

```bash
git clone <repository-url>
cd txnsys
```

### 2. Set up the project

```bash
make setup
```

This will:
- Create `.env` and `tests/.env.test` files from templates
- Install Go dependencies
- Create the databases (`txnsys` and `txnsys_test`)
- Install goose (if not already installed)
- Run database migrations

Note: If goose is not installed, `make setup` will prompt you to install it.

### 3. Run the application

```bash
make dev
```

Or manually:
```bash
go run cmd/txnys/main.go
```

## Development

### Available Make Commands

Run `make help` or `make` to see all available commands:

- `make setup` - Install dependencies, create databases, and run migrations
- `make dev` - Run the application in development mode
- `make test` - Run tests
- `make test-coverage` - Run tests with coverage report (generates `tests/coverage.html`)
- `make build` - Build the application (outputs to `bin/txnys`)

### Running the application

```bash
make dev
```

### Running tests

```bash
# Run tests
make test

# Run tests with coverage report
make test-coverage
```

### Building

```bash
# Build the application
make build
```

The binary will be created at `bin/txnys`.

## Project Structure

```
txnsys/
├── cmd/
│   └── txnys/          # Application entry point
├── internal/
│   └── db/             # Database layer
├── migrations/         # Database migrations
├── Makefile           # Common commands
├── docker-compose.yml  # Local development services
└── env.example        # Environment variables template
```

## Environment Variables

See `env.example` for all available environment variables.

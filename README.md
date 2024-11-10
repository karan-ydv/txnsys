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

### 2. Set up environment variables

```bash
cp env.example .env
```

Edit `.env` with your configuration (defaults work for local development).

### 3. Run database migrations

```bash
make setup
```

Note: If goose is not installed, `make setup` will prompt you to install it.

### 5. Install dependencies and run the application

```bash
make setup
make dev
```

Or manually:
```bash
go mod download
go run cmd/txnys/main.go
```

## Development

### Running the application

```bash
make dev
```

### Running tests

```bash
make test
```

### Building

```bash
# Build the application
make build

# Build for production
make build-prod
```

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

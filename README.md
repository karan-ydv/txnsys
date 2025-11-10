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

## Assumptions

The following assumptions were made during the design and implementation of this system:

### Business Logic
- **Account balances cannot be negative**: Accounts have a database constraint ensuring balance >= 0, preventing overdrafts
- **Transactions are immediately processed**: Transactions are created with a "completed" status and executed atomically within a database transaction
- **Single currency**: The system assumes a single currency and does not handle currency conversion
- **No transaction limits**: There are no maximum transaction amounts or daily limits enforced beyond balance availability
- **Self-transactions are not allowed**: The system does not allow transactions where source and destination accounts are the same. This is enforced by a database constraint.

### Technical
- **PostgreSQL database**: The system is designed to work with PostgreSQL 14.19 or later
- **Decimal precision**: Financial amounts use `NUMERIC(24, 10)` for precise decimal calculations (24 digits total, 10 decimal places)
- **Atomic transactions**: All transaction operations (balance updates, transaction record, history) are wrapped in a database transaction to ensure consistency
- **No authentication/authorization**: The API endpoints are not protected by authentication or authorization mechanisms
- **No rate limiting**: API endpoints do not implement rate limiting or throttling
- **Synchronous processing**: All operations are synchronous with no background job processing

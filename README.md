# Irrigation Analytics Service

A REST API service for irrigation analytics with year-over-year comparisons, built with Go, Gin, and PostgreSQL.

## Features

- **Irrigation Analytics Endpoint**: GET `/v1/farms/{farm_id}/irrigation/analytics`
- **Year-over-Year Comparisons**: Compare current period with same period in previous years
- **Flexible Aggregation**: Daily, weekly, and monthly time-series data
- **Sector Breakdown**: Analytics by irrigation sector
- **Efficiency Calculations**: Real vs nominal irrigation amounts with edge case handling
- **Database Seeding**: Realistic test data spanning multiple years

## Quick Start

### Prerequisites

- Docker and Docker Compose
- Make (optional, for convenient commands)

### 1. Clone and Setup

```bash
git clone <repository-url>
cd neutral-farming-test
cp .env.example .env
```

### 2. Start Database

```bash
docker-compose up -d db
```

### 3. Run Migrations

```bash
docker-compose run --rm migrate
```

### 4. Seed Test Data

```bash
# Via Makefile (recommended)
make seed

# Or directly with Docker
docker-compose run --rm seed

# Or run locally (if Go and PostgreSQL are installed)
go run cmd/seed/main.go
```

The seeding creates:
- **2 farms**: Green Valley Farm, Sunny Acres Farm
- **6 irrigation sectors**: 3 per farm (North Field, South Field, East Field)
- **1500 irrigation records**: Spanning 2021-2023 with realistic patterns
- **Edge cases**: Zero nominal amounts, extreme efficiencies for testing

### 5. Run the Application

```bash
# Via Docker
docker-compose up

# Or locally
make run
```

The API will be available at `http://localhost:9876`

## API Usage

### Health Check
```bash
curl http://localhost:9876/health
```

### Metrics
```bash
# Get current request metrics
curl http://localhost:9876/metrics
```

### Irrigation Analytics
```bash
# Get default analytics (last month of available data)
curl "http://localhost:9876/v1/farms/1/irrigation/analytics"

# Get daily analytics for specific date range
curl "http://localhost:9876/v1/farms/1/irrigation/analytics?start_date=2023-01-01T00:00:00Z&end_date=2023-01-31T23:59:59Z&aggregation=daily"

# Get weekly analytics for specific sector
curl "http://localhost:9876/v1/farms/1/irrigation/analytics?sector_id=2&aggregation=weekly"

# Get monthly analytics
curl "http://localhost:9876/v1/farms/1/irrigation/analytics?aggregation=monthly"
```

**Default Behavior:** When no dates are specified, returns the last month of available data in the database.

## Development

### Build
```bash
make build
```

### Test
```bash
make test
```

### Clean
```bash
make clean
```

### View Logs
```bash
make logs
```

### Full Docker Setup
```bash
# Build and run everything
make docker-run

# In another terminal, seed data
make seed
```

## Project Structure

```
.
├── cmd/
│   ├── seed/          # Database seeding tool
│   └── server/        # Main application
├── internal/
│   ├── config/        # Configuration and database setup
│   ├── controller/    # HTTP handlers (separated by domain)
│   │   ├── analytics.go  # Irrigation analytics endpoints
│   │   ├── health.go     # Health check endpoints
│   │   └── metrics.go    # Metrics endpoints
│   ├── middleware/    # Gin middleware for logging, metrics, errors
│   ├── model/         # GORM models and error types
│   ├── repository/    # Data access layer
│   └── service/       # Business logic
├── migrations/        # Database migrations
├── bin/               # Build outputs (gitignored)
├── docker-compose.yml # Local development setup
├── Dockerfile         # Container definition
├── Makefile           # Development commands
└── README.md          # This file
```

## Configuration

Environment variables in `.env`:

```env
DATABASE_URL=postgres://postgres:peterpan@db/neutrallocal?sslmode=disable
PORT=9876

# Seeding configuration
SEED_RECORDS_COUNT=1500
SEED_START_YEAR=2021
SEED_END_YEAR=2023
```

## Database Schema

- **Farms**: Basic farm information
- **Irrigation Sectors**: Sectors within each farm
- **Irrigation Data**: Time-series irrigation events with nominal/real amounts

## Project Structure

```
.
├── cmd/
│   ├── seed/          # Database seeding tool
│   └── server/        # Main application
├── internal/
│   ├── config/        # Configuration and database setup
│   ├── controller/    # HTTP handlers
│   ├── model/         # GORM models
│   ├── repository/    # Data access layer
│   └── service/       # Business logic
├── migrations/        # Database migrations
├── bin/               # Build outputs (gitignored)
├── docker-compose.yml # Local development setup
├── Dockerfile         # Container definition
├── Makefile           # Development commands
└── README.md          # This file
```

## Technologies

- **Go 1.23+**: Backend language
- **Gin**: HTTP web framework
- **GORM**: ORM for PostgreSQL
- **PostgreSQL**: Primary database
- **Docker**: Containerization
- **Docker Compose**: Local development orchestration
# Epic 0: Project Bootstrap & Scaffolding

## US-0.1 Initialize repository and project structure
_As a developer, I want a clean Go project skeleton so that features can be implemented consistently._

- [x] Initialize Go module and repository
  - [x] Create go.mod and go.sum
  - [x] Set Go version to 1.21+
- [x] Create required folder structure
  - [x] cmd/server/main.go
  - [x] internal/controller
  - [x] internal/service
  - [x] internal/repository
  - [x] internal/model
- [x] Add core dependencies
  - [x] Gin
  - [x] GORM + PostgreSQL driver
  - [x] Validator / logging library
- [x] Add basic health endpoint
- [x] Add .env.example and config loader

---

# Epic 1: Data Model, Migrations & Seeding

## US-1.1 Create database schema using GORM
_As a backend engineer, I want database models and migrations so that irrigation data can be persisted._

- [x] Implement Farm model
- [x] Implement IrrigationSector model
- [x] Implement IrrigationData model
- [x] Define relationships and foreign keys
- [x] Configure numeric precision for irrigation amounts
- [x] Run migrations on startup or via command

## US-1.2 Add database indexes for performance
_As a backend engineer, I want optimized indexes so analytics queries scale to millions of rows._

- [ ] Identify query patterns (farm, sector, time-range)
- [ ] Add index on farm_id
- [ ] Add index on irrigation_sector_id
- [ ] Add index on start_time
- [ ] Add composite index (farm_id, start_time)
- [ ] Validate indexes using EXPLAIN ANALYZE
- [ ] Document optimization decisions

## US-1.3 Implement data seeding for testing
_As a developer, I want seed data spanning multiple years so year-over-year comparisons can be tested._

- [x] Create seed runner (script or command)
- [x] Seed at least 2 farms
- [x] Seed at least 3 irrigation sectors per farm
- [x] Generate 1000+ irrigation records
- [x] Ensure data spans at least 3 years
- [x] Include overlapping date ranges across years
- [x] Include edge cases (zero nominal, extreme efficiency)
- [x] Document how to run seeding

---

# Epic 2: Irrigation Analytics Endpoint

## US-2.1 Implement request parsing and validation
_As an API consumer, I want clear validation so I understand incorrect requests._

- [x] Parse farm_id from path
- [x] Parse start_date and end_date query params
- [x] Parse optional sector_id
- [x] Parse aggregation (daily, weekly, monthly)
- [x] Apply default aggregation (daily)
- [x] Validate date range (start <= end)
- [x] Return meaningful 400 errors for invalid input

## US-2.2 Implement repository aggregation queries
_As a backend engineer, I want efficient queries so analytics are fast and scalable._

- [x] Implement time-series aggregation query
  - [x] Group by date bucket using date_trunc
  - [x] Support daily, weekly, monthly aggregation
- [x] Implement total metrics aggregation query
- [x] Implement sector breakdown aggregation query
- [x] Ensure no N+1 queries
- [x] Limit total query count per request

## US-2.3 Implement efficiency calculation logic
_As a product stakeholder, I want accurate efficiency metrics._

- [x] Calculate per-event efficiency (real / nominal)
- [x] Handle nominal = 0 safely
- [x] Compute weighted average efficiency
- [x] Compute efficiency min and max
- [x] Exclude invalid data from efficiency calculations
- [x] Document calculation assumptions

## US-2.4 Implement year-over-year comparisons
_As an analyst, I want year-over-year metrics to identify trends._

- [x] Calculate same_period_-1 date range
- [x] Calculate same_period_-2 date range
- [x] Fetch metrics for previous periods
- [x] Handle missing historical data
- [x] Calculate volume change percent
- [x] Calculate events change percent
- [x] Calculate efficiency change percent
- [x] Handle division by zero safely

## US-2.5 Build analytics API response
_As an API consumer, I want a consistent response format._

- [x] Build metrics response object
- [x] Build time_series response array
- [x] Build sector_breakdown response array
- [x] Format dates and timestamps correctly
- [x] Return 200 response with full payload

---

# Epic 3: Monitoring & Observability

## US-3.1 Add structured logging
_As an operator, I want logs with context for debugging._

- [x] Log request start and end
- [x] Log request parameters
- [x] Log execution duration
- [x] Log result counts
- [x] Log errors with context

## US-3.2 Add basic metrics
_As an operator, I want metrics for visibility._

- [x] Track request count
- [x] Track latency
- [x] Track error rate
- [x] Expose metrics endpoint or periodic logging

## US-3.3 Implement graceful error handling
_As a client, I want consistent error responses._

- [x] Centralize error handling middleware
- [x] Define error response schema
- [x] Map validation errors to 400
- [x] Map not found errors to 404
- [x] Map unexpected errors to 500

---

# Epic 4: Testing

## US-4.1 Unit test analytics logic
_As a developer, I want unit tests to prevent regressions._

- [x] Test efficiency calculations
- [x] Test zero nominal handling
- [x] Test percent change calculations
- [x] Test missing historical data cases
- [x] Test leap year date shifts

## US-4.2 Integration test analytics endpoint
_As a reviewer, I want proof the endpoint works end-to-end._

- [x] Setup test database
- [x] Seed minimal test data
- [x] Call analytics endpoint
- [x] Assert 200 response
- [x] Assert response structure

---

# Epic 5: Reverse Proxy & TLS

## US-5.1 Configure reverse proxy for TLS termination
_As a developer, I want HTTPS via a reverse proxy._

- [ ] Create nginx configuration
- [ ] Configure TLS listener (8443 or 443)
- [ ] Proxy requests to app over HTTP
- [ ] Forward required headers
- [ ] Support self-signed certificates for dev

## US-5.2 Docker-compose local setup
_As a reviewer, I want one-command local setup._

- [ ] Add PostgreSQL service
- [ ] Add application service
- [ ] Add nginx reverse proxy service
- [ ] Mount TLS certificates
- [ ] Configure environment variables
- [ ] Verify HTTPS access works

---

# Epic 6: Documentation & Delivery

## US-6.1 API documentation
_As an API consumer, I want clear documentation._

- [ ] Add OpenAPI / Swagger definitions
- [ ] Document query parameters
- [ ] Document response schema
- [ ] Document error responses

## US-6.2 README updates
_As a reviewer, I want clear setup instructions._

- [ ] Add local setup instructions
- [ ] Add TLS certificate generation steps
- [ ] Add database and index documentation
- [ ] Add example curl commands

## US-6.3 Final summary
_As a reviewer, I want a concise overview._

- [ ] Summarize implemented features
- [ ] Document design decisions
- [ ] Document trade-offs and limitations
- [ ] List potential future improvements

---

## Additional Improvements Completed

### Code Organization & Developer Experience
- [x] Separate controllers by business domain (analytics, health, metrics)
- [x] Implement enhanced console logging with emojis and colors
- [x] Add comprehensive error types with structured responses
- [x] Update project documentation with improved structure


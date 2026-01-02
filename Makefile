.PHONY: build run test clean seed docker-build docker-run docker-seed

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod

# Main binary
BINARY_NAME=irrigation-service
BINARY_UNIX=$(BINARY_NAME)_unix
BINARY_DIR=bin

# Build the project
build:
	mkdir -p $(BINARY_DIR)
	$(GOBUILD) -o $(BINARY_DIR)/$(BINARY_NAME) -v ./cmd/server

# Run the application
run:
	$(GOCMD) run ./cmd/server

# Run tests
test:
	$(GOTEST) -v ./...

# Run tests with coverage
test-cover:
	$(GOTEST) -v ./internal/... -coverprofile=coverage.out

# View coverage report
cover-report: test-cover
	$(GOCMD) tool cover -html=coverage.out -o coverage.html
	$(GOCMD) tool cover -func=coverage.out

# Run tests in Docker with coverage
docker-test-cover:
	docker-compose run --rm app go test ./internal/... -coverprofile=coverage.out

# Generate SSL certificates for HTTPS
certs:
	./scripts/generate-certs.sh

# Start all services with HTTPS
https-up: certs
	docker-compose up -d

# Start services in foreground with HTTPS
https-dev: certs
	docker-compose up

# View nginx logs
nginx-logs:
	docker-compose logs -f nginx

# Test HTTPS connection
test-https:
	curl -k https://localhost:8443/health

# Stop HTTPS services
https-down:
	docker-compose down

# View API documentation (Swagger UI over HTTPS)
docs:
	@echo "API Documentation: https://localhost:8443/docs/"
	@echo "Raw OpenAPI Spec: https://localhost:8443/api/openapi.yaml"

# Start all services including documentation
all-up: certs
	docker-compose up -d

# Stop all services
all-down:
	docker-compose down

# Clean build files
clean:
	$(GOCLEAN)
	rm -rf $(BINARY_DIR)

# Run database seeding
seed:
	docker-compose run --rm seed

# Build Docker image
docker-build:
	docker-compose build

# Run Docker containers
docker-run:
	docker-compose up

# Run seeding via Docker
docker-seed:
	docker-compose run --rm seed

# Run tests in Docker
docker-test:
	docker-compose run --rm app go test ./...

# View logs
logs:
	docker-compose logs -f

# Stop containers
stop:
	docker-compose down

# Clean up everything
destroy:
	docker-compose down -v
	docker system prune -f
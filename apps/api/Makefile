APP_NAME=api
BINARY=bin/server
MIGRATIONS_PATH=internal/database/migrations
DB_URL=postgres://postgres:postgres@localhost:5432/factionhub?sslmode=disable
TEST_DB_URL=postgres://test_user:test_pass@localhost:5433/test_db?sslmode=disable
COVERAGE_DIR=coverage
COVERAGE_FILE=$(COVERAGE_DIR)/coverage.out
COVERAGE_HTML=$(COVERAGE_DIR)/coverage.html

.PHONY: run build test test-unit test-integration test-all coverage migrate-up migrate-down swagger help

help:
	@echo "Available targets:"
	@echo "  run              - Run the application"
	@echo "  build            - Build the binary"
	@echo "  test             - Run unit tests"
	@echo "  test-unit        - Run unit tests with coverage"
	@echo "  test-integration - Run integration tests"
	@echo "  test-all         - Run all tests"
	@echo "  coverage         - Generate coverage report"
	@echo "  migrate-up       - Run database migrations"
	@echo "  migrate-down     - Rollback last migration"
	@echo "  swagger          - Generate Swagger docs"
run:
	go run ./cmd/server/main.go

build:
	go build -o $(BINARY) ./cmd/server/main.go

test:
	go test ./...

migrate-up:
	migrate -path $(MIGRATIONS_PATH) -database "$(DB_URL)" up

migrate-down:
	migrate -path $(MIGRATIONS_PATH) -database "$(DB_URL)" down 1

swagger:
	swag init -g ./cmd/server/main.go -o ./docs

test-unit:
	@echo "Running unit tests with coverage..."
	@mkdir -p $(COVERAGE_DIR)
	go test -v -race -coverprofile=$(COVERAGE_FILE) -covermode=atomic \
		./internal/service/...

test-integration:
	@echo "Starting test database..."
	docker-compose -f docker-compose.test.yml up -d postgres-test
	@sleep 3
	@echo "Running integration tests..."
	TEST_DB_URL=$(TEST_DB_URL) go test -v -race -timeout 10m ./tests/integration/...
	@echo "Stopping test database..."
	docker-compose -f docker-compose.test.yml down

test-all: test-unit test-integration
	@echo "All tests completed!"

coverage: test-unit
	@echo "Generating HTML coverage report..."
	go tool cover -html=$(COVERAGE_FILE) -o $(COVERAGE_HTML)
	@echo "Coverage report: $(COVERAGE_HTML)"

coverage-total: test-unit
	@go tool cover -func=$(COVERAGE_FILE) | grep total | awk '{print "Total coverage: " $$3}'

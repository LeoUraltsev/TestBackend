COVERAGE_FILE := coverage.out
COVERAGE_FILTERED := coverage_filtered.out
COVERAGE_HTML := coverage.html

gen-mock:
	mockery

run:
	go run ./cmd/main.go

run-test:
	go test ./...

cover-test:
	@echo "Running tests with coverage..."
	@go test ./... -coverprofile=coverage.out
	@go tool cover -func=coverage.out | grep total

up:
	docker compose up -d --build

down:
	docker compose down

.PHONY: coverage
coverage:
	@echo "=== Running tests with coverage for all packages ==="
	go test ./internal/service/... -covermode=count -coverprofile=$(COVERAGE_FILE)
	@echo "=== Filtering out mocks from coverage ==="
	grep -v '/mocks/' $(COVERAGE_FILE) > $(COVERAGE_FILTERED) || true
	@echo "=== Coverage report (without mocks) ==="
	go tool cover -func=$(COVERAGE_FILTERED)
	@echo "=== Generating HTML coverage report ==="
	go tool cover -html=$(COVERAGE_FILTERED) -o $(COVERAGE_HTML)
	@echo "HTML report generated: $(COVERAGE_HTML)"
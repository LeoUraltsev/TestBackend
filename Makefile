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
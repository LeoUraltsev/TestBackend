gen-mock:
	mockery

run:
	go run ./cmd/main.go

run-test:
	go test -cover ./...
	go test ./...

up:
	docker compose up --build
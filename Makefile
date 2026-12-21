.PHONY: init dev-server dev-quizsend build run-server run-quizsend lint fmt sqlc migrate-up migrate-down

init:
	brew install pre-commit
	pre-commit install
	go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0

dev-server:
	go tool air -c .air.server.toml

dev-quizsend:
	JOB_NAME=quizsend go tool air -c .air.worker.toml

build:
	go build -o bin/ ./cmd/...

run-server:
	./bin/server

run-quizsend:
	JOB_NAME=quizsend ./bin/worker

lint:
	golangci-lint run ./...

fmt:
	go tool gofumpt -l -w .

sqlc:
	go tool sqlc generate

migrate-up:
	go tool goose up --env=.env.dev

migrate-down:
	go tool goose down --env=.env.dev

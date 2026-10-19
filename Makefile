BINARY_DIR := bin
GO         := go

.PHONY: all build api worker run run-worker test itest vet lint tidy sqlc migrate docker-build up down clean

all: build

## build: compile both binaries into ./bin
build: api worker

api:
	$(GO) build -o $(BINARY_DIR)/api ./cmd/api

worker:
	$(GO) build -o $(BINARY_DIR)/worker ./cmd/worker

## run: run the API server locally
run:
	$(GO) run ./cmd/api

## run-worker: run the background workers locally
run-worker:
	$(GO) run ./cmd/worker

## test: unit and contract tests
test:
	$(GO) test ./...

## itest: integration and end-to-end tests (requires Docker)
itest:
	$(GO) test -tags integration -timeout 300s ./...

vet:
	$(GO) vet ./...

lint:
	golangci-lint run ./...

tidy:
	$(GO) mod tidy

## sqlc: regenerate the database access layer
sqlc:
	sqlc generate

## migrate: apply migrations against RECOVA_DATABASE_URL using the api binary
migrate:
	$(GO) run ./cmd/api --migrate-only

## docker-build: build the container image
docker-build:
	docker build -t recova:local .

## up: start the full stack via docker compose
up:
	docker compose up --build

## down: stop the stack
down:
	docker compose down -v

clean:
	rm -rf $(BINARY_DIR)

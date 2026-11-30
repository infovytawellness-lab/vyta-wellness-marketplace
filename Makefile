-include .env
export

BINARY := bin/api

.PHONY: help run build test vet fmt tidy db-up up down logs clean

help: ## Show available targets
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-10s\033[0m %s\n", $$1, $$2}'

run: ## Run the API on the host (needs Postgres: `make db-up`)
	go run ./cmd/api

build: ## Build the API binary into bin/
	CGO_ENABLED=0 go build -trimpath -o $(BINARY) ./cmd/api

test: ## Run all tests with the race detector
	go test -race -count=1 ./...

vet: ## Run go vet
	go vet ./...

fmt: ## Format all Go code
	gofmt -s -w .

tidy: ## Tidy go.mod / go.sum
	go mod tidy

db-up: ## Start only Postgres in Docker
	docker compose up -d postgres

up: ## Build and start Postgres + API in Docker
	docker compose up -d --build

down: ## Stop all containers
	docker compose down

logs: ## Follow API logs
	docker compose logs -f api

clean: ## Remove build output
	rm -rf bin

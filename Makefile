.PHONY: help build up down logs test clean

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build Docker images
	docker-compose build

up: ## Start all services
	docker-compose up -d

down: ## Stop all services
	docker-compose down

logs: ## View logs from all services
	docker-compose logs -f

logs-api: ## View API logs
	docker-compose logs -f api

logs-worker: ## View worker logs
	docker-compose logs -f worker

test: ## Run tests
	go test -v ./...

test-integration: ## Run integration tests
	go test -v ./internal/payments/... -tags=integration

clean: ## Clean up containers and volumes
	docker-compose down -v
	rm -f api worker

restart: down up ## Restart all services

ps: ## Show running containers
	docker-compose ps

exec-api: ## Execute shell in API container
	docker-compose exec api sh

exec-worker: ## Execute shell in worker container
	docker-compose exec worker sh

exec-db: ## Execute psql in database
	docker-compose exec postgres psql -U user -d paymentdb

exec-rabbitmq: ## Execute shell in RabbitMQ container
	docker-compose exec rabbitmq sh

dev-api: ## Run API locally
	go run cmd/api/main.go

dev-worker: ## Run worker locally
	go run cmd/worker/main.go

.PHONY: help dev-up dev-down dev-restart dev-logs build run migrate-up migrate-down migrate-status migrate-create sqlc swagger admin test clean

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

# Development services
dev-up: ## Start development services (PostgreSQL, Redis)
	docker-compose -f docker-compose.dev.yml up -d

dev-down: ## Stop development services
	docker-compose -f docker-compose.dev.yml down

dev-restart: ## Restart development services
	docker-compose -f docker-compose.dev.yml restart

dev-logs: ## View development services logs
	docker-compose -f docker-compose.dev.yml logs -f

dev-clean: ## Stop and remove all development data
	docker-compose -f docker-compose.dev.yml down -v

# Build
build: ## Build API and migration binaries
	go build -o bin/api ./cmd/api
	go build -o bin/migrate ./cmd/migrate

# Run application
run: ## Run the application locally
	go run ./cmd/api

# Database migrations
migrate-up: ## Run database migrations
	./bin/migrate up

migrate-down: ## Rollback last migration
	./bin/migrate down

migrate-status: ## Check migration status
	./bin/migrate status

migrate-create: ## Create new migration (usage: make migrate-create name=create_books)
	./bin/migrate create $(name) sql

# Code generation
sqlc: ## Generate type-safe Go code from SQL
	sqlc generate

swagger: ## Generate Swagger/OpenAPI documentation
	swag init -g cmd/api/main.go -o ./docs

# Admin user
admin: ## Create admin user
	go run scripts/create_admin.go

# Testing
test: ## Run all tests
	go test ./...

test-coverage: ## Run tests with coverage
	go test -cover ./...

# Code quality
fmt: ## Format code
	gofumpt -w .

lint: ## Run linter
	staticcheck ./...

# Clean
clean: ## Remove built binaries
	rm -rf bin/

# Full setup for new developers
setup: dev-up build migrate-up sqlc swagger admin ## Full development environment setup
	@echo "✓ Development environment ready!"
	@echo "Run 'make run' to start the application"

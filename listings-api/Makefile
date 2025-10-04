# Steam Market Listings API - Minimal Makefile
# ==============================================

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOTEST=$(GOCMD) test
GOMOD=$(GOCMD) mod
BINARY_NAME=listings-api
MAIN_PATH=./cmd/api/main.go

# Docker parameters
COMPOSE=docker-compose
DB_CONTAINER=steam-market-postgres

# Database parameters
DB_URL=postgres://postgres:postgres@localhost:5435/steam_market?sslmode=disable
MIGRATIONS_PATH=./migrations

# Colors
GREEN=\033[0;32m
YELLOW=\033[0;33m
RED=\033[0;31m
NC=\033[0m

.DEFAULT_GOAL := help

start: ## Start application (using go run)
	@echo "$(GREEN)Starting application...$(NC)"
	$(GOCMD) run $(MAIN_PATH)

## Help
help: ## Show available commands
	@echo "Steam Market Listings API Commands:"
	@echo ""
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-15s %s\n", $$1, $$2}'
	@echo ""

## Core Development
db-up: ## Start database services
	@printf "$(GREEN)Starting database...$(NC)\n"
	$(COMPOSE) up -d postgres redis
	@printf "$(YELLOW)Waiting for database to be ready...$(NC)\n"
	@until docker exec $(DB_CONTAINER) pg_isready -U postgres >/dev/null 2>&1; do \
		echo "Waiting for postgres..."; \
		sleep 2; \
	done
	@printf "$(GREEN)Database is ready!$(NC)\n"


build: ## Build the application
	@echo "$(GREEN)Building $(BINARY_NAME)...$(NC)"
	$(GOBUILD) -o $(BINARY_NAME) $(MAIN_PATH)

test: ## Run tests
	@echo "$(GREEN)Running tests...$(NC)"
	$(GOTEST) -v ./...

clean: ## Clean build artifacts
	@echo "$(YELLOW)Cleaning...$(NC)"
	rm -f $(BINARY_NAME)
	rm -rf tmp/

## Code Quality
fmt: ## Format code
	@echo "$(GREEN)Formatting code...$(NC)"
	$(GOCMD) fmt ./...

lint: ## Run golangci-lint
	@echo "$(GREEN)Running linter...$(NC)"
	golangci-lint run

check: fmt lint test ## Run all checks

## Database
db-up: ## Start database services
	@echo "$(GREEN)Starting database...$(NC)"
	$(COMPOSE) up -d postgres redis

db-down: ## Stop database services
	@echo "$(YELLOW)Stopping database...$(NC)"
	$(COMPOSE) down

db-logs: ## Show database logs
	@$(COMPOSE) logs -f postgres

db-nuke: ## Nuclear option - destroy all data and start fresh
	@printf "$(RED)⚠️  NUCLEAR OPTION: This will destroy ALL database data!$(NC)\n"
	@printf "$(RED)Are you sure? This action cannot be undone.$(NC)\n"
	@bash -c 'read -p "Type NUKE to confirm: " confirm; \
	if [ "$$confirm" = "NUKE" ]; then \
		printf "$(RED)💥 Nuking database...$(NC)\n"; \
		$(COMPOSE) down -v; \
		docker volume rm $$(docker volume ls -q | grep steam-market) 2>/dev/null || true; \
		docker system prune -f; \
		printf "$(GREEN)🔥 Database nuked! Run '\''make setup'\'' to start over.$(NC)\n"; \
	else \
		printf "$(YELLOW)Cancelled. Database is safe.$(NC)\n"; \
	fi'

db-shell: ## Connect to database
	@echo "$(GREEN)Connecting to database...$(NC)"
	docker exec -it $(DB_CONTAINER) psql -U postgres -d steam_market

db-create: ## Create steam_market database if not exists
	@printf "$(YELLOW)Ensuring database steam_market exists...$(NC)\n"
	@docker exec $(DB_CONTAINER) psql -U postgres -tc "SELECT 1 FROM pg_database WHERE datname = 'steam_market'" | grep -q 1 || \
	docker exec $(DB_CONTAINER) psql -U postgres -c "CREATE DATABASE steam_market;"
	@printf "$(GREEN)Database steam_market is ready!$(NC)\n"

## Migrations
migrate-up: ## Run migrations
	@echo "$(GREEN)Running migrations...$(NC)"
	migrate -path $(MIGRATIONS_PATH) -database "$(DB_URL)" up

migrate-down: ## Rollback one migration
	@echo "$(YELLOW)Rolling back migration...$(NC)"
	migrate -path $(MIGRATIONS_PATH) -database "$(DB_URL)" down 1

migrate-create: ## Create migration (make migrate-create name=add_users_table)
	@echo "$(GREEN)Creating migration: $(name)$(NC)"
	migrate create -ext sql -dir $(MIGRATIONS_PATH) -seq $(name)

## Documentation
docs: ## Generate API documentation
	@echo "$(GREEN)Generating documentation...$(NC)"
	swag init -g $(MAIN_PATH) -o ./docs --parseInternal

docs-clean: ## Clean documentation
	@rm -rf docs/

## Docker
up: ## Start all services
	@echo "$(GREEN)Starting all services...$(NC)"
	$(COMPOSE) up -d

down: ## Stop all services
	@echo "$(YELLOW)Stopping all services...$(NC)"
	$(COMPOSE) down

logs: ## Show all service logs
	@$(COMPOSE) logs -f

restart: down up ## Restart all services

## Dependencies
deps: ## Download dependencies
	@echo "$(GREEN)Downloading dependencies...$(NC)"
	$(GOMOD) download

tidy: ## Clean up dependencies
	@echo "$(GREEN)Tidying dependencies...$(NC)"
	$(GOMOD) tidy

## Setup
env: ## Create .env file from example
	@if [ ! -f .env ]; then \
		echo "$(GREEN)Creating .env file...$(NC)"; \
		cp .env.example .env 2>/dev/null || echo "Create .env.example first"; \
	else \
		echo ".env file already exists"; \
	fi

setup: env db-up db-create migrate-up ## Setup development environment
	@echo "$(GREEN)Setup complete!$(NC)"
	@echo "Run 'make dev' to start development server"

## Utilities
status: ## Show service status
	@echo "Services:"
	@$(COMPOSE) ps

reset: down ## Reset everything (clean slate)
	@echo "$(RED)Resetting environment...$(NC)"
	$(COMPOSE) down -v
	docker system prune -f
	@echo "$(GREEN)Reset complete. Run 'make setup' to start over.$(NC)"
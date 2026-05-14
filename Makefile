.PHONY: help
help: ## Show available commands
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

# === Database ===
db-up: ## Start PostgreSQL and Redis
	docker compose -f infra/docker/docker-compose.yml up -d

db-down: ## Stop and remove containers
	docker compose -f infra/docker/docker-compose.yml down -v

db-reset: db-down db-up ## Reset databases (destroy data)

# === Migration ===
migrate-up: ## Run pending migrations
	cd apps/api && go run -mod=mod github.com/rubenv/sql-migrate/sql-migrate up

migrate-down: ## Rollback last migration
	cd apps/api && go run -mod=mod github.com/rubenv/sql-migrate/sql-migrate down

# === Code Generation ===
sqlc: ## Generate DB code from SQL queries
	cd apps/api && sqlc generate

# === Development ===
dev-api: ## Start Go backend with hot-reload
	cd apps/api && air

dev-web: ## Start Next.js frontend
	cd apps/web && pnpm dev

dev: db-up migrate-up ## Start full stack (DB + migrations)
	@echo "Run 'make dev-api' and 'make dev-web' in separate terminals."

# === Build ===
build-api: ## Build Go binary
	cd apps/api && go build -ldflags="-s -w" -o bin/api .

build-web: ## Build Next.js
	cd apps/web && pnpm build

build: build-api build-web ## Build all apps

# === Install ===
install: ## Install all dependencies
	pnpm install && cd apps/api && go mod download

# === Lint & Format ===
fmt: ## Format code
	cd apps/web && pnpm format
	cd apps/api && go fmt ./...

lint: ## Lint code
	cd apps/api && go vet ./...

# === Clean ===
clean: ## Remove build artifacts
	rm -rf apps/api/bin
	rm -rf apps/web/.next

.PHONY: dev dev-daemon dev-down dev-db migrate-up migrate-down migrate-create seed tidy deps test test-coverage

# ==================== Development ====================

# Start development environment with hot reload
dev:
	@docker compose up --build

# Start development environment in background
dev-daemon:
	@docker compose up --build -d

# Stop development environment
dev-down:
	@docker compose down

# Start only PostgreSQL and Redis (for local app development)
dev-db:
	@docker compose up postgres redis -d

# ==================== Database ====================

# Run migrations up
migrate-up:
	@bash scripts/migrate.sh up

# Run migrations down (default 1 step)
migrate-down:
	@bash scripts/migrate.sh down 1

# Create new migration file
migrate-create:
	@bash scripts/migrate.sh create $(name)

# Seed initial data (admin user, roles, permissions)
seed:
	@go run cmd/seed/main.go

# ==================== Go Module ====================

# Tidy go modules
tidy:
	@go mod tidy

# Download dependencies
deps:
	@go mod download

# ==================== Testing ====================

# Run tests (when added)
test:
	@go test -v ./...

# Run tests with coverage
test-coverage:
	@go test -cover ./...

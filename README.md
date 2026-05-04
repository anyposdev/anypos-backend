# AnyPOS Backend

AnyPOS backend built in Go using **Hexagonal Architecture** (Ports & Adapters).

## Quick Start

```bash
# 1. Start the database
make dev-db

# 2. Run migrations
make migrate-up

# 3. Start the API
go run cmd/api/main.go
```

Or use full Docker workflow:

```bash
make dev-daemon
make migrate-up
```

API runs at **http://localhost:8080**

---

## API Examples

### Health Check
```bash
curl http://localhost:8080/health
```

### Todo CRUD
```bash
# Create
curl -X POST http://localhost:8080/api/v1/todos \
  -H "Content-Type: application/json" \
  -d '{"title":"Buy milk","description":"From 7-11","completed":false}'

# List
curl http://localhost:8080/api/v1/todos

# Get
curl http://localhost:8080/api/v1/todos/<id>

# Update
curl -X PUT http://localhost:8080/api/v1/todos/<id> \
  -H "Content-Type: application/json" \
  -d '{"title":"Buy milk and bread","completed":true}'

# Delete
curl -X DELETE http://localhost:8080/api/v1/todos/<id>
```

---

## Project Structure

```
cmd/api/main.go                # Entry point
config/                        # Config loader (Viper + .env)
internal/
  domain/                      # Business entities (zero deps)
  ports/driven/                # Outbound interfaces
  application/todo/            # Use cases
  adapters/
    http/                      # Echo handlers, middleware
    persistence/gorm/          # Repository implementations
    persistence/model/         # GORM models
pkg/                           # Shared utilities
migrations/                    # golang-migrate SQL files
```

---

## Commands

| Command | Description |
|---|---|
| `make dev-daemon` | Start app + DB in Docker (hot reload) |
| `make dev-db` | Start only PostgreSQL |
| `make dev-down` | Stop all containers |
| `make migrate-up` | Apply migrations |
| `make migrate-down` | Rollback 1 migration |
| `make migrate-create name=xyz` | Create migration files |
| `make test` | Run tests |

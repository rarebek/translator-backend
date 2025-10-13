# Go REST API Starter Template

A production-ready Go REST API starter template following cloud-native best practices and resource-oriented design patterns.

## Features

- ✅ **Clean Architecture** - Resource-oriented design with clear separation of concerns
- ✅ **Type-Safe Database Access** - Using sqlc for compile-time SQL validation
- ✅ **PostgreSQL** - Production-ready database with pgx/v5 driver
- ✅ **Redis/Dragonfly Cache** - High-performance caching layer
- ✅ **Structured Logging** - Using zerolog with request ID tracking
- ✅ **Request Validation** - go-playground/validator v10
- ✅ **API Documentation** - Auto-generated Swagger/OpenAPI docs
- ✅ **Database Migrations** - Version-controlled schema changes with golang-migrate
- ✅ **Docker Support** - Full Docker Compose setup for local development
- ✅ **Graceful Shutdown** - Proper signal handling and cleanup
- ✅ **Health Checks** - Built-in health endpoint
- ✅ **Middleware** - Request ID, logging, JSON content-type
- ✅ **Environment Config** - Using envdecode with .env support

## Tech Stack

- **Go** 1.23+
- **chi/v5** - Lightweight HTTP router
- **sqlc** - Generate type-safe Go from SQL
- **pgx/v5** - PostgreSQL driver
- **zerolog** - Structured logging
- **validator/v10** - Request validation
- **swaggo** - Swagger documentation
- **golang-migrate** - Database migrations
- **Docker & Docker Compose** - Containerization

## Project Structure

```
.
├── api/
│   ├── resource/          # Domain resources
│   │   ├── health/        # Health check endpoint
│   │   └── common/        # Shared utilities (errors, logging)
│   └── router/            # HTTP routing and middleware
├── cmd/
│   ├── api/               # API server entry point
│   └── migrate/           # Migration tool
├── config/                # Configuration management
├── internal/
│   ├── cache/             # Cache client
│   └── db/                # Generated sqlc code
├── migrations/            # Database migrations
├── util/                  # Shared utilities
│   ├── logger/            # Logger setup
│   └── validator/         # Validation setup
├── .env.example           # Environment variables template
├── compose.yml            # Docker Compose configuration
├── sqlc.yaml              # sqlc configuration
└── go.mod
```

## Quick Start

### Prerequisites

- Go 1.23 or higher
- Docker and Docker Compose
- sqlc (for database code generation)
- swag (for API documentation)

### 1. Clone and Setup

```bash
# Clone the repository
git clone <your-repo-url>
cd <your-project>

# Update module name in go.mod
# Replace "myapp" with your project name

# Copy environment variables
cp .env.example .env
# Edit .env with your settings
```

### 2. Install Tools

```bash
# Install sqlc
go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest

# Install swag
go install github.com/swaggo/swag/cmd/swag@latest

# Install migration tool (optional)
go build -o bin/migrate ./cmd/migrate
```

### 3. Run with Docker Compose

```bash
# Start PostgreSQL and Dragonfly cache
docker-compose up -d

# The API will be available at http://localhost:8080
```

### 4. Or Run Locally

```bash
# Make sure PostgreSQL and cache are running
# Update .env with connection details

# Run migrations
./bin/migrate up

# Start the API
go run ./cmd/api
```

## Development Workflow

### 1. Define Your Database Schema

Edit `internal/db/sql/schema.sql`:

```sql
CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY,
    email VARCHAR(255) UNIQUE NOT NULL,
    name TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);
```

### 2. Write SQL Queries

Edit `internal/db/sql/query.sql`:

```sql
-- name: GetUser :one
SELECT * FROM users WHERE id = $1;

-- name: CreateUser :one
INSERT INTO users (id, email, name, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;
```

### 3. Generate Type-Safe Code

```bash
sqlc generate
```

### 4. Create a Migration

```bash
./bin/migrate create add_users_table sql
```

Edit the generated migration file in `migrations/` directory.

### 5. Create a Resource

Create a new package under `api/resource/`, for example `api/resource/user/`:

```go
// handler.go - HTTP handlers with Swagger docs
// model.go - Domain models and DTOs
// repository.go - Database access using sqlc
```

### 6. Register Routes

Edit `api/router/router.go`:

```go
r.Route("/v1", func(r chi.Router) {
    r.Use(middleware.RequestID)
    r.Use(middleware.ContentTypeJSON)

    // Add your routes
    userAPI := user.New(l, v, db)
    r.Method(http.MethodGet, "/users/{id}", requestlog.NewHandler(userAPI.Get, l))
})
```

### 7. Generate API Documentation

```bash
swag init -g cmd/api/main.go -o ./docs
```

### 8. Run and Test

```bash
go run ./cmd/api

# Visit http://localhost:8080/swagger/ for API docs
# Visit http://localhost:8080/livez for health check
```

## Environment Variables

See `.env.example` for all available configuration options:

- **Server**: Host, port, timeouts, debug mode
- **Database**: PostgreSQL connection parameters
- **Cache**: Redis/Dragonfly connection settings

## Database Migrations

```bash
# Run all migrations
./bin/migrate up

# Rollback last migration
./bin/migrate down

# Check migration status
./bin/migrate status

# Create a new migration
./bin/migrate create <name> sql
```

## API Endpoints

### Default Endpoints

- `GET /livez` - Health check
- `GET /swagger/*` - Swagger UI
- `GET /swagger/doc.json` - OpenAPI spec

### Your API Routes

Add your routes under `/v1` prefix with proper middleware.

## Code Quality

```bash
# Format code
gofumpt -w .

# Run linter
staticcheck ./...

# Security scan
govulncheck ./...

# Run tests
go test ./...
```

## Docker

### Development

```bash
docker-compose up
```

### Production Build

```bash
docker build -f prod.Dockerfile -t myapp:latest .
docker run -p 8080:8080 --env-file .env myapp:latest
```

## Configuration

Configuration is loaded from environment variables or `.env` file. See `config/config.go` for structure.

Add new config fields as needed:

```go
type Config struct {
    Server   ServerConfig
    Database DatabaseConfig
    Cache    CacheConfig
    // Add your config here
}
```

## Best Practices

1. **Domain Organization**: Keep each resource in its own package under `api/resource/`
2. **Database Access**: Always use sqlc-generated code, never write raw SQL in Go
3. **Error Handling**: Use the error utilities in `api/resource/common/err/`
4. **Logging**: Include request ID in all log entries
5. **Validation**: Add validation tags to all request DTOs
6. **Documentation**: Add Swagger annotations to all endpoints
7. **Testing**: Write unit tests for handlers and integration tests for repositories
8. **Migrations**: Never modify existing migrations, always create new ones

## Customization Checklist

- [ ] Update module name in `go.mod`
- [ ] Update Swagger metadata in `cmd/api/main.go`
- [ ] Configure environment variables in `.env`
- [ ] Define your database schema in `internal/db/sql/schema.sql`
- [ ] Write your queries in `internal/db/sql/query.sql`
- [ ] Run `sqlc generate`
- [ ] Create your resource packages
- [ ] Register routes in `api/router/router.go`
- [ ] Generate Swagger docs with `swag init`
- [ ] Update this README with your project details

## License

[Your License Here]

## Contributing

[Your Contributing Guidelines Here]

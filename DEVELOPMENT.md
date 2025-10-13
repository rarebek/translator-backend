# Development Guide

## Local Development Setup

For local development, we run **services in Docker** but **run the app on the host** for fast iteration.

### Prerequisites

- Go 1.23+
- Docker & Docker Compose
- sqlc installed: `go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest`
- swag installed: `go install github.com/swaggo/swag/cmd/swag@latest`

### Quick Start

#### 1. Start Infrastructure Services

```bash
# Start PostgreSQL and Dragonfly cache in Docker
docker-compose -f docker-compose.dev.yml up -d

# Check they're running
docker-compose -f docker-compose.dev.yml ps
```

#### 2. Configure Environment

The `.env` file is already configured for local development (localhost connections).

#### 3. Run Database Migrations

```bash
# Build the migration tool
go build -o bin/migrate ./cmd/migrate

# Run migrations
./bin/migrate up

# Check migration status
./bin/migrate status
```

#### 4. Create First Admin User

```bash
go run scripts/create_admin.go
```

This will create an admin user with:
- **Username**: `admin`
- **Password**: `admin123`

#### 5. Run the Application

```bash
go run ./cmd/api
```

The API will be available at `http://localhost:8080`

#### 6. View API Documentation

Open your browser to:
- Swagger UI: `http://localhost:8080/swagger/`
- Health check: `http://localhost:8080/livez`

### Development Workflow

#### Making Database Changes

1. Update schema in `internal/db/sql/schema.sql`
2. Update queries in `internal/db/sql/query.sql`
3. Generate Go code: `sqlc generate`
4. Create migration: `./bin/migrate create <name> sql`
5. Write migration SQL in `migrations/` directory
6. Run migration: `./bin/migrate up`

#### Adding New Endpoints

1. Create resource package in `api/resource/<name>/`
2. Add `handler.go`, `model.go`, `repository.go`
3. Register routes in `api/router/router.go`
4. Add Swagger annotations to handlers
5. Regenerate docs: `swag init -g cmd/api/main.go -o ./docs`

#### Testing

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run specific package tests
go test ./api/resource/user/...
```

#### Code Quality

```bash
# Format code
gofumpt -w .

# Run linter (if installed)
staticcheck ./...

# Check for vulnerabilities
govulncheck ./...
```

### Useful Docker Commands

```bash
# View logs
docker-compose -f docker-compose.dev.yml logs -f db
docker-compose -f docker-compose.dev.yml logs -f cache

# Stop services
docker-compose -f docker-compose.dev.yml stop

# Stop and remove containers (keeps volumes)
docker-compose -f docker-compose.dev.yml down

# Stop and remove everything including volumes (clean slate)
docker-compose -f docker-compose.dev.yml down -v

# Restart services
docker-compose -f docker-compose.dev.yml restart
```

### Database Access

```bash
# Connect to PostgreSQL
docker exec -it myapp_db_dev psql -U myapp_user -d myapp_db

# Useful psql commands
\dt          # List tables
\d users     # Describe users table
\q           # Quit
```

### Troubleshooting

#### Port Already in Use

```bash
# Check what's using port 5432
lsof -i :5432
# or on Windows
netstat -ano | findstr :5432

# Kill the process or stop the conflicting service
```

#### Reset Database

```bash
# Stop and remove volumes
docker-compose -f docker-compose.dev.yml down -v

# Start fresh
docker-compose -f docker-compose.dev.yml up -d

# Run migrations again
./bin/migrate up

# Create admin user again
go run scripts/create_admin.go
```

#### Clean Build

```bash
# Remove binaries
rm -rf bin/

# Clean Go cache
go clean -cache

# Rebuild
go build -o bin/api ./cmd/api
go build -o bin/migrate ./cmd/migrate
```

## Production Deployment

For production, use `docker-compose.prod.yml` which includes the app container.

```bash
# Build and run everything
docker-compose -f docker-compose.prod.yml up -d

# View logs
docker-compose -f docker-compose.prod.yml logs -f app
```

## Environment Variables

Development (localhost):
- DB connects to `localhost:5432`
- Cache connects to `localhost:6379`
- Server runs on `localhost:8080`

Production:
- Update `.env` with production credentials
- Use strong JWT_SECRET
- Set appropriate timeouts
- Disable DEBUG mode

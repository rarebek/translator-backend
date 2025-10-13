# Authentication & Authorization Setup

This document explains the authentication and authorization system implementation using JWT and Casbin RBAC.

## Overview

The system uses:
- **JWT (JSON Web Tokens)** for authentication
- **Casbin** for role-based access control (RBAC)
- **PostgreSQL** for storing users and policies
- **bcrypt** for password hashing

## Roles

The system has two predefined roles:

### 1. Admin (`role_admin`)
- Full access to all endpoints
- Can manage users (create, update, delete, activate/deactivate)
- Can assign roles to users
- Can manage all book translations
- Platform administration

### 2. User (`role_user`)
- Can translate books using AI
- Manage own book translations
- Read-only access to own data

## API Endpoints

### Public Endpoints (No Authentication)

#### Login
```http
POST /v1/auth/login
Content-Type: application/json

{
  "username": "admin",
  "password": "yourpassword"
}
```

Response:
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "expires_at": "2025-10-07T22:00:00Z",
  "user": {
    "id": "uuid",
    "username": "admin",
    "full_name": "System Administrator",
    "is_active": true,
    "roles": ["role_admin"],
    "created_at": "2025-10-06T22:00:00Z",
    "updated_at": "2025-10-06T22:00:00Z"
  }
}
```

### Protected Endpoints (Requires Authentication)

All protected endpoints require the `Authorization` header:
```http
Authorization: Bearer <your-jwt-token>
```

#### User Management (Admin Only)

**Create User**
```http
POST /v1/users
Authorization: Bearer <token>
Content-Type: application/json

{
  "username": "user1",
  "password": "securepassword123",
  "full_name": "John User",
  "roles": ["role_user"]
}
```

**List Users**
```http
GET /v1/users?page=1&limit=10
Authorization: Bearer <token>
```

**Get User**
```http
GET /v1/users/{id}
Authorization: Bearer <token>
```

**Update User**
```http
PUT /v1/users/{id}
Authorization: Bearer <token>
Content-Type: application/json

{
  "full_name": "John Updated Name"
}
```

**Update Password**
```http
PUT /v1/users/{id}/password
Authorization: Bearer <token>
Content-Type: application/json

{
  "new_password": "newsecurepassword123"
}
```

**Assign Roles**
```http
PUT /v1/users/{id}/roles
Authorization: Bearer <token>
Content-Type: application/json

{
  "roles": ["role_admin"]
}
```

**Activate User**
```http
PUT /v1/users/{id}/activate
Authorization: Bearer <token>
```

**Deactivate User**
```http
PUT /v1/users/{id}/deactivate
Authorization: Bearer <token>
```

## Creating the First Admin User

Since users can only be created by admins, you need to manually create the first admin user in the database.

### Option 1: Using SQL

Connect to your PostgreSQL database and run:

```sql
-- Generate a bcrypt hash for your password
-- You can use online tools or the script below

INSERT INTO users (id, username, password_hash, full_name, is_active, created_at, updated_at, created_by)
VALUES (
    gen_random_uuid(),
    'admin',
    '$2a$10$YourBcryptHashHere', -- Replace with actual bcrypt hash
    'System Administrator',
    true,
    NOW(),
    NOW(),
    NULL
);

-- Get the user ID
SELECT id FROM users WHERE username = 'admin';

-- Assign admin role (replace <user-id> with the actual UUID)
INSERT INTO casbin_rule (ptype, v0, v1)
VALUES ('g', '<user-id>', 'role_admin');
```

### Option 2: Using Go Script

Create a file `scripts/create_admin.go`:

```go
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"golang.org/x/crypto/bcrypt"

	"myapp/config"
	"myapp/internal/auth"
	"myapp/internal/db"
)

func main() {
	// Load configuration
	cfg := config.New()

	// Connect to database
	connStr := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable",
		cfg.DB.Username, cfg.DB.Password, cfg.DB.Host, cfg.DB.Port, cfg.DB.DBName)
	conn, err := pgx.Connect(context.Background(), connStr)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer conn.Close(context.Background())

	// Hash password
	password := "admin123" // Change this!
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Fatal("Failed to hash password:", err)
	}

	// Create admin user
	queries := db.New(conn)
	now := time.Now()
	adminID := uuid.New()

	user, err := queries.CreateUser(context.Background(), db.CreateUserParams{
		ID:           adminID,
		Username:     "admin",
		PasswordHash: string(hashedPassword),
		FullName:     "System Administrator",
		IsActive:     true,
		CreatedAt:    pgtype.Timestamp{Time: now, Valid: true},
		UpdatedAt:    pgtype.Timestamp{Time: now, Valid: true},
		CreatedBy:    uuid.NullUUID{Valid: false},
	})
	if err != nil {
		log.Fatal("Failed to create admin user:", err)
	}

	fmt.Printf("Admin user created with ID: %s\n", user.ID)

	// Initialize Casbin and assign role
	enforcer, err := auth.NewCasbinEnforcer(&cfg.DB)
	if err != nil {
		log.Fatal("Failed to initialize Casbin:", err)
	}

	if err := auth.AssignRole(enforcer, user.ID.String(), "role_admin"); err != nil {
		log.Fatal("Failed to assign admin role:", err)
	}

	fmt.Println("Admin role assigned successfully!")
	fmt.Printf("You can now login with:\n  Username: admin\n  Password: %s\n", password)
}
```

Run it with:
```bash
go run scripts/create_admin.go
```

## Environment Variables

Add these to your `.env` file:

```env
# JWT Configuration
JWT_SECRET=your-secret-key-change-this-in-production
JWT_EXPIRATION=24h
```

## Testing the API

### 1. Login as Admin
```bash
curl -X POST http://localhost:8080/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "admin",
    "password": "admin123"
  }'
```

Save the token from the response.

### 2. Create a New User
```bash
curl -X POST http://localhost:8080/v1/users \
  -H "Authorization: Bearer <your-token>" \
  -H "Content-Type: application/json" \
  -d '{
    "username": "user1",
    "password": "user123",
    "full_name": "Jane User",
    "roles": ["role_user"]
  }'
```

### 3. List Users
```bash
curl -X GET "http://localhost:8080/v1/users?page=1&limit=10" \
  -H "Authorization: Bearer <your-token>"
```

## Security Best Practices

1. **Never commit JWT_SECRET**: Always use environment variables
2. **Use strong passwords**: Enforce minimum 8 characters
3. **Rotate tokens**: Implement token refresh mechanism
4. **HTTPS in production**: Always use HTTPS in production
5. **Rate limiting**: Implement rate limiting on login endpoint
6. **Password policy**: Enforce strong password requirements
7. **Audit logging**: Log all user management actions

## Casbin Model

The RBAC model is defined in `config/rbac_model.conf`:

```ini
[request_definition]
r = sub, obj, act

[policy_definition]
p = sub, obj, act

[role_definition]
g = _, _

[policy_effect]
e = some(where (p.eft == allow))

[matchers]
m = g(r.sub, p.sub) && r.obj == p.obj && r.act == p.act
```

This allows for flexible role-based permissions where:
- `sub` = subject (user ID)
- `obj` = object (resource path)
- `act` = action (HTTP method)

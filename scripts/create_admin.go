package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"

	"myapp/config"
	"myapp/internal/db"
)

func main() {
	// Load .env file if it exists
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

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
	password := "admin123" // Change this to your desired password!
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
		Roles:        []string{"role_admin"},
		IsActive:     true,
		CreatedAt:    pgtype.Timestamp{Time: now, Valid: true},
		UpdatedAt:    pgtype.Timestamp{Time: now, Valid: true},
		CreatedBy:    uuid.NullUUID{Valid: false},
	})
	if err != nil {
		log.Fatal("Failed to create admin user:", err)
	}

	fmt.Printf("✓ Admin user created with ID: %s\n", user.ID)
	fmt.Println("✓ Admin role assigned successfully!")
	fmt.Printf("\nYou can now login with:\n")
	fmt.Printf("  Username: admin\n")
	fmt.Printf("  Password: %s\n\n", password)
	fmt.Println("⚠️  IMPORTANT: Change this password after first login!")
}

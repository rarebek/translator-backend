package user

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/pgtype"
	"golang.org/x/crypto/bcrypt"

	"myapp/internal/db"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{db: pool}
}

// CreateUser creates a new user with hashed password
func (r *Repository) CreateUser(ctx context.Context, req CreateUserRequest, createdBy uuid.UUID) (*db.Users, error) {
	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	queries := db.New(r.db)

	now := time.Now()
	user, err := queries.CreateUser(ctx, db.CreateUserParams{
		ID:           uuid.New(),
		Username:     req.Username,
		PasswordHash: string(hashedPassword),
		FullName:     req.FullName,
		Roles:        req.Roles,
		IsActive:     true,
		CreatedAt:    pgtype.Timestamp{Time: now, Valid: true},
		UpdatedAt:    pgtype.Timestamp{Time: now, Valid: true},
		CreatedBy:    uuid.NullUUID{UUID: createdBy, Valid: true},
	})

	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return &user, nil
}

// GetUserByID retrieves a user by ID
func (r *Repository) GetUserByID(ctx context.Context, userID uuid.UUID) (*db.Users, error) {
	queries := db.New(r.db)
	user, err := queries.GetUserByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	return &user, nil
}

// GetUserByUsername retrieves a user by username
func (r *Repository) GetUserByUsername(ctx context.Context, username string) (*db.Users, error) {
	queries := db.New(r.db)
	user, err := queries.GetUserByUsername(ctx, username)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	return &user, nil
}

// ListUsers retrieves a paginated list of users
func (r *Repository) ListUsers(ctx context.Context, limit, offset int32) ([]db.Users, error) {
	queries := db.New(r.db)
	users, err := queries.ListUsers(ctx, db.ListUsersParams{
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list users: %w", err)
	}
	return users, nil
}

// CountUsers returns the total number of active users
func (r *Repository) CountUsers(ctx context.Context) (int64, error) {
	queries := db.New(r.db)
	count, err := queries.CountUsers(ctx)
	if err != nil {
		return 0, fmt.Errorf("failed to count users: %w", err)
	}
	return count, nil
}

// UpdateUser updates a user's information
func (r *Repository) UpdateUser(ctx context.Context, userID uuid.UUID, req UpdateUserRequest) (*db.Users, error) {
	queries := db.New(r.db)
	user, err := queries.UpdateUser(ctx, db.UpdateUserParams{
		ID:        userID,
		FullName:  req.FullName,
		UpdatedAt: pgtype.Timestamp{Time: time.Now(), Valid: true},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}
	return &user, nil
}

// UpdateUserPassword updates a user's password
func (r *Repository) UpdateUserPassword(ctx context.Context, userID uuid.UUID, newPassword string) error {
	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	queries := db.New(r.db)
	err = queries.UpdateUserPassword(ctx, db.UpdateUserPasswordParams{
		ID:           userID,
		PasswordHash: string(hashedPassword),
		UpdatedAt:    pgtype.Timestamp{Time: time.Now(), Valid: true},
	})
	if err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}
	return nil
}

// UpdateUserRoles updates a user's roles
func (r *Repository) UpdateUserRoles(ctx context.Context, userID uuid.UUID, roles []string) error {
	queries := db.New(r.db)
	err := queries.UpdateUserRoles(ctx, db.UpdateUserRolesParams{
		ID:        userID,
		Roles:     roles,
		UpdatedAt: pgtype.Timestamp{Time: time.Now(), Valid: true},
	})
	if err != nil {
		return fmt.Errorf("failed to update roles: %w", err)
	}
	return nil
}

// DeactivateUser deactivates a user
func (r *Repository) DeactivateUser(ctx context.Context, userID uuid.UUID) error {
	queries := db.New(r.db)
	err := queries.DeactivateUser(ctx, db.DeactivateUserParams{
		ID:        userID,
		UpdatedAt: pgtype.Timestamp{Time: time.Now(), Valid: true},
	})
	if err != nil {
		return fmt.Errorf("failed to deactivate user: %w", err)
	}
	return nil
}

// ActivateUser activates a user
func (r *Repository) ActivateUser(ctx context.Context, userID uuid.UUID) error {
	queries := db.New(r.db)
	err := queries.ActivateUser(ctx, db.ActivateUserParams{
		ID:        userID,
		UpdatedAt: pgtype.Timestamp{Time: time.Now(), Valid: true},
	})
	if err != nil {
		return fmt.Errorf("failed to activate user: %w", err)
	}
	return nil
}

// CheckUsernameExists checks if a username already exists
func (r *Repository) CheckUsernameExists(ctx context.Context, username string) (bool, error) {
	queries := db.New(r.db)
	exists, err := queries.CheckUsernameExists(ctx, username)
	if err != nil {
		return false, fmt.Errorf("failed to check username: %w", err)
	}
	return exists, nil
}

// VerifyPassword verifies a password against a hashed password
func (r *Repository) VerifyPassword(hashedPassword, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
}

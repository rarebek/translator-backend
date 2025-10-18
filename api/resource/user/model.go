package user

import (
	"time"

	"github.com/google/uuid"
)

// CreateUserRequest represents the request to create a new user
type CreateUserRequest struct {
	Username string   `json:"username" validate:"required,min=3,max=100"`
	Password string   `json:"password" validate:"required,min=8"`
	FullName string   `json:"full_name" validate:"required,min=1,max=255"`
	Roles    []string `json:"roles" validate:"required,min=1"`
}

// UpdateUserRequest represents the request to update a user
type UpdateUserRequest struct {
	FullName string `json:"full_name" validate:"required,min=1,max=255"`
}

// UpdatePasswordRequest represents the request to update a user's password
type UpdatePasswordRequest struct {
	NewPassword string `json:"new_password" validate:"required,min=8"`
}

// AssignRoleRequest represents the request to assign roles to a user
type AssignRoleRequest struct {
	Roles []string `json:"roles" validate:"required,min=1"`
}

// LoginRequest represents the login request
type LoginRequest struct {
	Username string `json:"username" validate:"required" example:"admin"` // example: admin
	Password string `json:"password" validate:"required" example:"admin123"` // example: admin123
}

// LoginResponse represents the login response
type LoginResponse struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	ExpiresAt    time.Time `json:"expires_at"`
	User         UserDTO   `json:"user"`
}

// UserDTO represents a user data transfer object
type UserDTO struct {
	ID        uuid.UUID `json:"id"`
	Username  string    `json:"username"`
	FullName  string    `json:"full_name"`
	IsActive  bool      `json:"is_active"`
	Roles     []string  `json:"roles"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// UserListResponse represents a paginated list of users
type UserListResponse struct {
	Users []UserDTO `json:"users"`
	Total int64     `json:"total"`
	Page  int32     `json:"page"`
	Limit int32     `json:"limit"`
}

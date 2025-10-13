package auth

import (
	"context"
	"fmt"

	"github.com/casbin/casbin/v2"
	gormadapter "github.com/casbin/gorm-adapter/v3"

	"myapp/config"
)

// NewCasbinEnforcer creates a new Casbin enforcer with PostgreSQL adapter
func NewCasbinEnforcer(cfg *config.ConfDB) (*casbin.Enforcer, error) {
	// Build PostgreSQL DSN for GORM
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%d sslmode=disable",
		cfg.Host, cfg.Username, cfg.Password, cfg.DBName, cfg.Port)

	// Initialize GORM adapter
	adapter, err := gormadapter.NewAdapter("postgres", dsn, true)
	if err != nil {
		return nil, fmt.Errorf("failed to create casbin adapter: %w", err)
	}

	// Create enforcer
	enforcer, err := casbin.NewEnforcer("config/rbac_model.conf", adapter)
	if err != nil {
		return nil, fmt.Errorf("failed to create casbin enforcer: %w", err)
	}

	// Load policy from database
	if err := enforcer.LoadPolicy(); err != nil {
		return nil, fmt.Errorf("failed to load policy: %w", err)
	}

	return enforcer, nil
}

// InitializeDefaultPolicies sets up default roles and permissions
func InitializeDefaultPolicies(ctx context.Context, enforcer *casbin.Enforcer) error {
	// Check if admin role already exists
	hasPolicy, _ := enforcer.HasPolicy("role_admin", "/v1/admin/*", "*")
	if hasPolicy {
		return nil // Already initialized
	}

	// Define admin role permissions - Full system access
	adminPolicies := [][]string{
		{"role_admin", "/v1/admin/*", "*"},         // Full access to admin endpoints
		{"role_admin", "/v1/users/*", "*"},         // Full access to user management
		{"role_admin", "/v1/users", "*"},           // Access to users list endpoint
		{"role_admin", "/v1/translations/*", "*"},  // Full access to translations
		{"role_admin", "/v1/books/*", "*"},         // Full access to books
	}

	// Define user role permissions - Can translate books with AI
	// Note: Currently no user management permissions. Book translation endpoints will be added later.
	userPolicies := [][]string{
		{"role_user", "/v1/translations/*", "*"},  // Full access to translations (future)
		{"role_user", "/v1/books/*", "*"},         // Full access to books (future)
	}

	// Add all policies
	allPolicies := append(adminPolicies, userPolicies...)

	for _, policy := range allPolicies {
		_, err := enforcer.AddPolicy(policy)
		if err != nil {
			return fmt.Errorf("failed to add policy %v: %w", policy, err)
		}
	}

	// Save policies to database
	if err := enforcer.SavePolicy(); err != nil {
		return fmt.Errorf("failed to save policies: %w", err)
	}

	return nil
}

// AssignRole assigns a role to a user
func AssignRole(enforcer *casbin.Enforcer, userID, role string) error {
	_, err := enforcer.AddRoleForUser(userID, role)
	if err != nil {
		return fmt.Errorf("failed to assign role: %w", err)
	}
	return enforcer.SavePolicy()
}

// RemoveRole removes a role from a user
func RemoveRole(enforcer *casbin.Enforcer, userID, role string) error {
	_, err := enforcer.DeleteRoleForUser(userID, role)
	if err != nil {
		return fmt.Errorf("failed to remove role: %w", err)
	}
	return enforcer.SavePolicy()
}

// GetUserRoles returns all roles for a user
func GetUserRoles(enforcer *casbin.Enforcer, userID string) ([]string, error) {
	return enforcer.GetRolesForUser(userID)
}

// CheckPermission checks if a user has permission for a resource and action
func CheckPermission(enforcer *casbin.Enforcer, userID, resource, action string) (bool, error) {
	return enforcer.Enforce(userID, resource, action)
}

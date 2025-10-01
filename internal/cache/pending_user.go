package cache

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	timeLayout = time.RFC3339 // Standard time format for Redis storage
)

// Key format constants for the cache schema
const (
	PendingUserDataKeyFormat  = "pending_user:data:%s"       // pending_user:data:<user_id>
	PendingUserEmailKeyFormat = "pending_user:email_to_userid:%s" // pending_user:email_to_userid:<email>
	PendingUserPhoneKeyFormat = "pending_user:phone_to_userid:%s" // pending_user:phone_to_userid:<phone_number>
)

// SetPendingUserWithPointers creates a pending user entry with data key and both pointer keys atomically
func (c *Client) SetPendingUserWithPointers(ctx context.Context, user *PendingUser) error {
	// Generate all three keys
	dataKey := fmt.Sprintf(PendingUserDataKeyFormat, user.UserID)
	emailKey := fmt.Sprintf(PendingUserEmailKeyFormat, user.Email)
	phoneKey := fmt.Sprintf(PendingUserPhoneKeyFormat, user.PhoneNumber)

	// Use a transaction to set all keys atomically
	pipe := c.rdb.TxPipeline()

	// Set data key with the user object as a Redis Hash
	pipe.HSet(ctx, dataKey, map[string]interface{}{
		"user_id":       user.UserID,
		"email":         user.Email,
		"phone_number":  user.PhoneNumber,
		"password_hash": user.PasswordHash,
		"first_name":    user.FirstName,
		"last_name":     user.LastName,
		"created_at":    user.CreatedAt.Format(timeLayout),
	})
	pipe.Expire(ctx, dataKey, c.ttl)

	// Set pointer keys with just the user ID
	pipe.Set(ctx, emailKey, user.UserID, c.ttl)
	pipe.Set(ctx, phoneKey, user.UserID, c.ttl)

	// Execute the transaction
	_, err := pipe.Exec(ctx)
	if err != nil {
		return fmt.Errorf("failed to set pending user with pointers: %w", err)
	}

	return nil
}

// GetPendingUserByID retrieves a pending user by their user ID
func (c *Client) GetPendingUserByID(ctx context.Context, userID string) (*PendingUser, error) {
	dataKey := fmt.Sprintf(PendingUserDataKeyFormat, userID)

	result, err := c.rdb.HGetAll(ctx, dataKey).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get pending user by ID: %w", err)
	}

	// Check if the hash exists (empty map means key doesn't exist)
	if len(result) == 0 {
		return nil, nil // Not found
	}

	// Parse the time field
	createdAt, err := time.Parse(timeLayout, result["created_at"])
	if err != nil {
		return nil, fmt.Errorf("failed to parse created_at: %w", err)
	}

	user := &PendingUser{
		UserID:       result["user_id"],
		Email:        result["email"],
		PhoneNumber:  result["phone_number"],
		PasswordHash: result["password_hash"],
		FirstName:    result["first_name"],
		LastName:     result["last_name"],
		CreatedAt:    createdAt,
	}

	return user, nil
}

// GetPendingUserByEmail retrieves a pending user by their email address
func (c *Client) GetPendingUserByEmail(ctx context.Context, email string) (*PendingUser, error) {
	emailKey := fmt.Sprintf(PendingUserEmailKeyFormat, email)

	// First get the user ID from the email pointer
	userID, err := c.rdb.Get(ctx, emailKey).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, nil // Not found
		}
		return nil, fmt.Errorf("failed to get user ID by email: %w", err)
	}

	// Then get the full user data by ID
	return c.GetPendingUserByID(ctx, userID)
}

// GetPendingUserByPhoneNumber retrieves a pending user by their phone number
func (c *Client) GetPendingUserByPhoneNumber(ctx context.Context, phoneNumber string) (*PendingUser, error) {
	phoneKey := fmt.Sprintf(PendingUserPhoneKeyFormat, phoneNumber)

	// First get the user ID from the phone pointer
	userID, err := c.rdb.Get(ctx, phoneKey).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, nil // Not found
		}
		return nil, fmt.Errorf("failed to get user ID by phone: %w", err)
	}

	// Then get the full user data by ID
	return c.GetPendingUserByID(ctx, userID)
}

// DeletePendingUserWithPointers removes all keys (data and pointers) for a pending user atomically
func (c *Client) DeletePendingUserWithPointers(ctx context.Context, user *PendingUser) error {
	// Generate all three keys
	dataKey := fmt.Sprintf(PendingUserDataKeyFormat, user.UserID)
	emailKey := fmt.Sprintf(PendingUserEmailKeyFormat, user.Email)
	phoneKey := fmt.Sprintf(PendingUserPhoneKeyFormat, user.PhoneNumber)

	// Use a transaction to delete all three keys atomically
	pipe := c.rdb.TxPipeline()
	pipe.Del(ctx, dataKey, emailKey, phoneKey)

	// Execute the transaction
	_, err := pipe.Exec(ctx)
	if err != nil {
		return fmt.Errorf("failed to delete pending user with pointers: %w", err)
	}

	return nil
}

// CheckPendingUserExists checks if a pending user exists by email or phone number
// Returns the conflicting field ("email" or "phone") if a conflict exists, or empty string if no conflict
func (c *Client) CheckPendingUserExists(ctx context.Context, email, phoneNumber string) (string, error) {
	// Check email pointer
	emailKey := fmt.Sprintf(PendingUserEmailKeyFormat, email)
	emailExists, err := c.rdb.Exists(ctx, emailKey).Result()
	if err != nil {
		return "", fmt.Errorf("failed to check email existence: %w", err)
	}
	if emailExists > 0 {
		return "email", nil
	}

	// Check phone pointer
	phoneKey := fmt.Sprintf(PendingUserPhoneKeyFormat, phoneNumber)
	phoneExists, err := c.rdb.Exists(ctx, phoneKey).Result()
	if err != nil {
		return "", fmt.Errorf("failed to check phone existence: %w", err)
	}
	if phoneExists > 0 {
		return "phone", nil
	}

	return "", nil // No conflicts found
}
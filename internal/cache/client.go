package cache

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"myapp/config"
)

// Client wraps the Redis client with our application-specific methods
type Client struct {
	rdb *redis.Client
	ttl time.Duration
}

// PendingUser represents the structure stored in cache for pending registrations
type PendingUser struct {
	UserID       string    `json:"user_id"`
	Email        string    `json:"email"`
	PhoneNumber  string    `json:"phone_number"`
	PasswordHash string    `json:"password_hash"`
	FirstName    string    `json:"first_name"`
	LastName     *string   `json:"last_name,omitempty"`
	OTPHash      string    `json:"otp_hash"`
	CreatedAt    time.Time `json:"created_at"`
}

// NewClient creates a new cache client instance
func NewClient(cfg *config.ConfCache) (*Client, error) {
	// Debug: log the password length and first/last chars for troubleshooting
	fmt.Printf("DEBUG: Cache password length: %d, password: %q\n",
		len(cfg.Password),
		string(cfg.Password))

	rdb := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		DB:       0,
		Password: cfg.Password,
	})

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := rdb.Ping(ctx).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to connect to cache: %w", err)
	}

	return &Client{
		rdb: rdb,
		ttl: 15 * time.Minute, // Default TTL for pending users
	}, nil
}

// Close closes the cache client connection
func (c *Client) Close() error {
	return c.rdb.Close()
}

// Ping tests the connection to the cache
func (c *Client) Ping(ctx context.Context) error {
	_, err := c.rdb.Ping(ctx).Result()
	return err
}

package authorization

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// OTPRepository defines the interface for OTP storage operations
type OTPRepository interface {
	// Set stores an OTP hash with the given key and TTL
	Set(ctx context.Context, key, hash string, ttl time.Duration) error
	// Get retrieves an OTP hash by key
	Get(ctx context.Context, key string) (string, error)
	// Delete removes an OTP by key
	Delete(ctx context.Context, key string) error
}

// redisOTPRepository implements OTPRepository using Redis
type redisOTPRepository struct {
	rdb *redis.Client
}

// NewOTPRepository creates a new Redis-backed OTP repository
func NewOTPRepository(rdb *redis.Client) OTPRepository {
	return &redisOTPRepository{
		rdb: rdb,
	}
}

// Set stores an OTP hash with the given key and TTL
func (r *redisOTPRepository) Set(ctx context.Context, key, hash string, ttl time.Duration) error {
	err := r.rdb.Set(ctx, key, hash, ttl).Err()
	if err != nil {
		return fmt.Errorf("failed to set OTP: %w", err)
	}
	return nil
}

// Get retrieves an OTP hash by key
func (r *redisOTPRepository) Get(ctx context.Context, key string) (string, error) {
	hash, err := r.rdb.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return "", ErrOTPNotFound
		}
		return "", fmt.Errorf("failed to get OTP: %w", err)
	}
	return hash, nil
}

// Delete removes an OTP by key
func (r *redisOTPRepository) Delete(ctx context.Context, key string) error {
	err := r.rdb.Del(ctx, key).Err()
	if err != nil {
		return fmt.Errorf("failed to delete OTP: %w", err)
	}
	return nil
}

// GenerateOTPKey creates a standardized OTP key for a given purpose and identifier
func GenerateOTPKey(purpose, identifier string) string {
	return fmt.Sprintf("otp:%s:%s", purpose, identifier)
}

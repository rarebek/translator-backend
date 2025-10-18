package auth

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"myapp/internal/db"
)

// Repository handles refresh token data access
type Repository struct {
	pool *db.Queries
}

// NewRepository creates a new refresh token repository
func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{
		pool: db.New(pool),
	}
}

// CreateRefreshToken stores a new refresh token in the database
func (r *Repository) CreateRefreshToken(ctx context.Context, userID uuid.UUID, tokenHash string, expiresAt time.Time) (*db.RefreshTokens, error) {
	// Convert uuid.UUID to pgtype.UUID
	newID := uuid.New()
	pgID := pgtype.UUID{
		Bytes: newID,
		Valid: true,
	}

	pgUserID := pgtype.UUID{
		Bytes: userID,
		Valid: true,
	}

	// Convert time.Time to pgtype.Timestamp
	pgExpiresAt := pgtype.Timestamp{
		Time:  expiresAt,
		Valid: true,
	}

	pgCreatedAt := pgtype.Timestamp{
		Time:  time.Now(),
		Valid: true,
	}

	token, err := r.pool.CreateRefreshToken(ctx, db.CreateRefreshTokenParams{
		ID:        pgID,
		UserID:    pgUserID,
		TokenHash: tokenHash,
		ExpiresAt: pgExpiresAt,
		CreatedAt: pgCreatedAt,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create refresh token: %w", err)
	}
	return &token, nil
}

// GetRefreshTokenByHash retrieves an active refresh token by its hash
func (r *Repository) GetRefreshTokenByHash(ctx context.Context, tokenHash string) (*db.RefreshTokens, error) {
	token, err := r.pool.GetRefreshTokenByHash(ctx, tokenHash)
	if err != nil {
		return nil, fmt.Errorf("failed to get refresh token: %w", err)
	}
	return &token, nil
}

// RevokeRefreshToken marks a refresh token as revoked
func (r *Repository) RevokeRefreshToken(ctx context.Context, tokenID uuid.UUID, replacedBy uuid.UUID) error {
	// Convert UUIDs to pgtype
	pgTokenID := pgtype.UUID{
		Bytes: tokenID,
		Valid: true,
	}

	var pgReplacedBy pgtype.UUID
	if replacedBy != uuid.Nil {
		pgReplacedBy = pgtype.UUID{
			Bytes: replacedBy,
			Valid: true,
		}
	}

	// Convert time to pgtype
	now := time.Now()
	pgRevokedAt := pgtype.Timestamp{
		Time:  now,
		Valid: true,
	}

	err := r.pool.RevokeRefreshToken(ctx, db.RevokeRefreshTokenParams{
		ID:         pgTokenID,
		RevokedAt:  pgRevokedAt,
		ReplacedBy: pgReplacedBy,
	})
	if err != nil {
		return fmt.Errorf("failed to revoke refresh token: %w", err)
	}
	return nil
}

// RevokeAllUserTokens revokes all active tokens for a user (logout from all devices)
func (r *Repository) RevokeAllUserTokens(ctx context.Context, userID uuid.UUID) error {
	// Convert UUID to pgtype
	pgUserID := pgtype.UUID{
		Bytes: userID,
		Valid: true,
	}

	// Convert time to pgtype
	now := time.Now()
	pgRevokedAt := pgtype.Timestamp{
		Time:  now,
		Valid: true,
	}

	err := r.pool.RevokeAllUserTokens(ctx, db.RevokeAllUserTokensParams{
		UserID:    pgUserID,
		RevokedAt: pgRevokedAt,
	})
	if err != nil {
		return fmt.Errorf("failed to revoke all user tokens: %w", err)
	}
	return nil
}

// DeleteExpiredTokens removes expired and revoked tokens from the database
func (r *Repository) DeleteExpiredTokens(ctx context.Context) error {
	err := r.pool.DeleteExpiredRefreshTokens(ctx)
	if err != nil {
		return fmt.Errorf("failed to delete expired tokens: %w", err)
	}
	return nil
}

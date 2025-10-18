package auth

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog"

	"myapp/api/resource/common/err"
	"myapp/config"
	"myapp/internal/auth"
)

type API struct {
	logger   *zerolog.Logger
	validate *validator.Validate
	repo     *Repository
	jwtCfg   *config.ConfJWT
}

func New(l *zerolog.Logger, v *validator.Validate, pool *pgxpool.Pool, jwtCfg *config.ConfJWT) *API {
	return &API{
		logger:   l,
		validate: v,
		repo:     NewRepository(pool),
		jwtCfg:   jwtCfg,
	}
}

// Refresh godoc
//
//	@summary		Refresh access token
//	@description	Exchange a valid refresh token for a new access token and refresh token
//	@tags			auth
//	@accept			json
//	@produce		json
//	@param			request	body		RefreshRequest	true	"Refresh token"
//	@success		200		{object}	RefreshResponse
//	@failure		400		{object}	err.Error
//	@failure		401		{object}	err.Error
//	@router			/auth/refresh [post]
func (a *API) Refresh(w http.ResponseWriter, r *http.Request) {
	var req RefreshRequest
	if decodeErr := json.NewDecoder(r.Body).Decode(&req); decodeErr != nil {
		err.BadRequest(w, err.RespJSONDecodeFailure)
		return
	}

	if validateErr := a.validate.Struct(req); validateErr != nil {
		err.ValidationErrors(w, []byte(validateErr.Error()))
		return
	}

	// Hash the provided refresh token to look it up in database
	tokenHash, hashErr := auth.HashRefreshToken(req.RefreshToken)
	if hashErr != nil {
		a.logger.Error().Err(hashErr).Msg("failed to hash refresh token")
		err.Unauthorized(w, "invalid refresh token")
		return
	}

	// Get refresh token from database
	refreshToken, getErr := a.repo.GetRefreshTokenByHash(r.Context(), tokenHash)
	if getErr != nil {
		a.logger.Debug().Err(getErr).Msg("refresh token not found")
		err.Unauthorized(w, "invalid or expired refresh token")
		return
	}

	// Verify the token hash matches
	if validateErr := auth.ValidateRefreshTokenHash(req.RefreshToken, refreshToken.TokenHash); validateErr != nil {
		a.logger.Debug().Err(validateErr).Msg("refresh token validation failed")
		err.Unauthorized(w, "invalid refresh token")
		return
	}

	// Check if token is expired (additional check, query should filter this)
	if refreshToken.ExpiresAt.Valid && time.Now().After(refreshToken.ExpiresAt.Time) {
		err.Unauthorized(w, "refresh token expired")
		return
	}

	// Convert pgtype.UUID to uuid.UUID
	var userID uuid.UUID
	if !refreshToken.UserID.Valid {
		a.logger.Error().Msg("invalid user ID in token")
		err.InternalServerError(w, "internal error")
		return
	}
	userID = uuid.UUID(refreshToken.UserID.Bytes)

	// Generate new access token
	newAccessToken, tokenErr := auth.GenerateToken(
		userID,
		"", // Username not stored in refresh token, could fetch from users table if needed
		[]string{}, // Roles not stored in refresh token, could fetch from users table if needed
		a.jwtCfg.Secret,
		a.jwtCfg.Expiration,
	)
	if tokenErr != nil {
		a.logger.Error().Err(tokenErr).Msg("failed to generate access token")
		err.InternalServerError(w, "failed to generate access token")
		return
	}

	// Generate new refresh token
	newRefreshToken, genErr := auth.GenerateRefreshToken()
	if genErr != nil {
		a.logger.Error().Err(genErr).Msg("failed to generate refresh token")
		err.InternalServerError(w, "failed to generate refresh token")
		return
	}

	// Hash new refresh token
	newTokenHash, hashErr := auth.HashRefreshToken(newRefreshToken)
	if hashErr != nil {
		a.logger.Error().Err(hashErr).Msg("failed to hash new refresh token")
		err.InternalServerError(w, "failed to create refresh token")
		return
	}

	// Store new refresh token in database
	expiresAt := time.Now().Add(30 * 24 * time.Hour) // 30 days
	newToken, createErr := a.repo.CreateRefreshToken(r.Context(), userID, newTokenHash, expiresAt)
	if createErr != nil {
		a.logger.Error().Err(createErr).Msg("failed to store refresh token")
		err.InternalServerError(w, "failed to create refresh token")
		return
	}

	// Convert token IDs for revocation
	if refreshToken.ID.Valid && newToken.ID.Valid {
		oldTokenID := uuid.UUID(refreshToken.ID.Bytes)
		newTokenID := uuid.UUID(newToken.ID.Bytes)

		// Revoke old refresh token (rotation)
		revokeErr := a.repo.RevokeRefreshToken(r.Context(), oldTokenID, newTokenID)
		if revokeErr != nil {
			a.logger.Error().Err(revokeErr).Msg("failed to revoke old refresh token")
			// Continue anyway, new token is already created
		}
	}

	// Return new tokens
	response := RefreshResponse{
		AccessToken:  newAccessToken,
		RefreshToken: newRefreshToken,
		ExpiresAt:    time.Now().Add(a.jwtCfg.Expiration),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if encodeErr := json.NewEncoder(w).Encode(response); encodeErr != nil {
		a.logger.Error().Err(encodeErr).Msg("failed to encode response")
	}
}

// Logout godoc
//
//	@summary		Logout user
//	@description	Revoke refresh token to logout user
//	@tags			auth
//	@accept			json
//	@produce		json
//	@param			request	body		LogoutRequest	true	"Refresh token to revoke"
//	@success		200		{object}	LogoutResponse
//	@failure		400		{object}	err.Error
//	@failure		401		{object}	err.Error
//	@router			/auth/logout [post]
func (a *API) Logout(w http.ResponseWriter, r *http.Request) {
	var req LogoutRequest
	if decodeErr := json.NewDecoder(r.Body).Decode(&req); decodeErr != nil {
		err.BadRequest(w, err.RespJSONDecodeFailure)
		return
	}

	if validateErr := a.validate.Struct(req); validateErr != nil {
		err.ValidationErrors(w, []byte(validateErr.Error()))
		return
	}

	// Hash the refresh token to look it up
	tokenHash, hashErr := auth.HashRefreshToken(req.RefreshToken)
	if hashErr != nil {
		a.logger.Error().Err(hashErr).Msg("failed to hash refresh token")
		err.BadRequest(w, []byte("invalid refresh token"))
		return
	}

	// Get refresh token from database
	refreshToken, getErr := a.repo.GetRefreshTokenByHash(r.Context(), tokenHash)
	if getErr != nil {
		a.logger.Debug().Err(getErr).Msg("refresh token not found")
		// Return success even if token not found (idempotent logout)
		response := LogoutResponse{
			Message: "logout successful",
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(response)
		return
	}

	// Convert pgtype.UUID to uuid.UUID
	if !refreshToken.ID.Valid {
		a.logger.Error().Msg("invalid token ID")
		err.InternalServerError(w, "internal error")
		return
	}
	tokenID := uuid.UUID(refreshToken.ID.Bytes)

	// Revoke the refresh token
	revokeErr := a.repo.RevokeRefreshToken(r.Context(), tokenID, uuid.Nil)
	if revokeErr != nil {
		a.logger.Error().Err(revokeErr).Msg("failed to revoke refresh token")
		err.InternalServerError(w, "logout failed")
		return
	}

	response := LogoutResponse{
		Message: "logout successful",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if encodeErr := json.NewEncoder(w).Encode(response); encodeErr != nil {
		a.logger.Error().Err(encodeErr).Msg("failed to encode response")
	}
}

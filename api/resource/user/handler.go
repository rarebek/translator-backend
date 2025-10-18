package user

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/casbin/casbin/v2"
	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog"

	authResource "myapp/api/resource/auth"
	"myapp/api/resource/common/err"
	"myapp/api/router/middleware"
	"myapp/config"
	"myapp/internal/auth"
)

type API struct {
	logger     *zerolog.Logger
	validate   *validator.Validate
	repo       *Repository
	authRepo   *authResource.Repository
	enforcer   *casbin.Enforcer
	jwtCfg     *config.ConfJWT
}

func New(l *zerolog.Logger, v *validator.Validate, pool *pgxpool.Pool, e *casbin.Enforcer, jwtCfg *config.ConfJWT) *API {
	return &API{
		logger:   l,
		validate: v,
		repo:     NewRepository(pool),
		authRepo: authResource.NewRepository(pool),
		enforcer: e,
		jwtCfg:   jwtCfg,
	}
}

// Login godoc
//
//	@summary		User login
//	@description	Authenticate user and return JWT token
//	@tags			auth
//	@accept			json
//	@produce		json
//	@param			request	body		LoginRequest	true	"Login credentials"
//	@success		200		{object}	LoginResponse
//	@failure		400		{object}	err.Error
//	@failure		401		{object}	err.Error
//	@router			/auth/login [post]
func (a *API) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if decodeErr := json.NewDecoder(r.Body).Decode(&req); decodeErr != nil {
		err.BadRequest(w, err.RespJSONDecodeFailure)
		return
	}

	if validateErr := a.validate.Struct(req); validateErr != nil {
		err.ValidationErrors(w, []byte(validateErr.Error()))
		return
	}

	// Get user by username
	user, getUserErr := a.repo.GetUserByUsername(r.Context(), req.Username)
	if getUserErr != nil {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"error":"invalid credentials"}`))
		return
	}

	// Verify password
	if verifyErr := a.repo.VerifyPassword(user.PasswordHash, req.Password); verifyErr != nil {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"error":"invalid credentials"}`))
		return
	}

	// Check if user is active
	if !user.IsActive {
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte(`{"error":"account is not active"}`))
		return
	}

	// Get user roles from database
	roles := user.Roles
	if roles == nil {
		roles = []string{}
	}

	// Generate JWT access token
	accessToken, tokenErr := auth.GenerateToken(user.ID, user.Username, roles, a.jwtCfg.Secret, a.jwtCfg.Expiration)
	if tokenErr != nil {
		err.ServerError(w, []byte(`{"error":"failed to generate token"}`))
		return
	}

	// Generate refresh token
	refreshToken, refreshErr := auth.GenerateRefreshToken()
	if refreshErr != nil {
		a.logger.Error().Err(refreshErr).Msg("failed to generate refresh token")
		err.ServerError(w, []byte(`{"error":"failed to generate refresh token"}`))
		return
	}

	// Hash refresh token for storage
	tokenHash, hashErr := auth.HashRefreshToken(refreshToken)
	if hashErr != nil {
		a.logger.Error().Err(hashErr).Msg("failed to hash refresh token")
		err.ServerError(w, []byte(`{"error":"failed to create refresh token"}`))
		return
	}

	// Store refresh token in database (expires in 30 days)
	refreshExpiresAt := time.Now().Add(30 * 24 * time.Hour)
	_, storeErr := a.authRepo.CreateRefreshToken(r.Context(), user.ID, tokenHash, refreshExpiresAt)
	if storeErr != nil {
		a.logger.Error().Err(storeErr).Msg("failed to store refresh token")
		err.ServerError(w, []byte(`{"error":"failed to create refresh token"}`))
		return
	}

	response := LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresAt:    time.Now().Add(a.jwtCfg.Expiration),
		User: UserDTO{
			ID:        user.ID,
			Username:  user.Username,
			FullName:  user.FullName,
			IsActive:  user.IsActive,
			Roles:     roles,
			CreatedAt: user.CreatedAt.Time,
			UpdatedAt: user.UpdatedAt.Time,
		},
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// CreateUser godoc
//
//	@summary		Create user
//	@description	Admin creates a new user (requires admin role)
//	@tags			users
//	@accept			json
//	@produce		json
//	@param			request	body		CreateUserRequest	true	"User data"
//	@success		201		{object}	UserDTO
//	@failure		400		{object}	err.Error
//	@failure		403		{object}	err.Error
//	@failure		500		{object}	err.Error
//	@security		ApiKeyAuth
//	@router			/users [post]
func (a *API) CreateUser(w http.ResponseWriter, r *http.Request) {
	var req CreateUserRequest
	if decodeErr := json.NewDecoder(r.Body).Decode(&req); decodeErr != nil {
		err.BadRequest(w, err.RespJSONDecodeFailure)
		return
	}

	if validateErr := a.validate.Struct(req); validateErr != nil {
		err.ValidationErrors(w, []byte(validateErr.Error()))
		return
	}

	// Check if username already exists
	exists, checkErr := a.repo.CheckUsernameExists(r.Context(), req.Username)
	if checkErr != nil {
		err.ServerError(w, err.RespDBDataAccessFailure)
		return
	}
	if exists {
		err.Conflict(w, "username already exists")
		return
	}

	// Get admin ID from context
	adminIDStr := middleware.GetUserIDFromContext(r.Context())
	adminID, parseErr := uuid.Parse(adminIDStr)
	if parseErr != nil {
		err.BadRequest(w, []byte(`{"error":"invalid admin ID"}`))
		return
	}

	// Create user
	user, createErr := a.repo.CreateUser(r.Context(), req, adminID)
	if createErr != nil {
		err.ServerError(w, err.RespDBDataInsertFailure)
		return
	}

	// Get roles from created user
	roles := user.Roles
	if roles == nil {
		roles = []string{}
	}

	response := UserDTO{
		ID:        user.ID,
		Username:  user.Username,
		FullName:  user.FullName,
		IsActive:  user.IsActive,
		Roles:     roles,
		CreatedAt: user.CreatedAt.Time,
		UpdatedAt: user.UpdatedAt.Time,
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

// ListUsers godoc
//
//	@summary		List users
//	@description	Get paginated list of users (requires admin role)
//	@tags			users
//	@produce		json
//	@param			page	query		int	false	"Page number"	default(1)
//	@param			limit	query		int	false	"Items per page"	default(10)
//	@success		200		{object}	UserListResponse
//	@failure		400		{object}	err.Error
//	@failure		500		{object}	err.Error
//	@security		ApiKeyAuth
//	@router			/users [get]
func (a *API) ListUsers(w http.ResponseWriter, r *http.Request) {
	// Parse pagination parameters
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit < 1 || limit > 100 {
		limit = 10
	}

	offset := (page - 1) * limit

	// Get users
	users, listErr := a.repo.ListUsers(r.Context(), int32(limit), int32(offset))
	if listErr != nil {
		err.ServerError(w, err.RespDBDataAccessFailure)
		return
	}

	// Get total count
	total, countErr := a.repo.CountUsers(r.Context())
	if countErr != nil {
		err.ServerError(w, err.RespDBDataAccessFailure)
		return
	}

	// Convert to DTOs
	userDTOs := make([]UserDTO, 0, len(users))
	for _, user := range users {
		roles := user.Roles
		if roles == nil {
			roles = []string{}
		}
		userDTOs = append(userDTOs, UserDTO{
			ID:        user.ID,
			Username:  user.Username,
			FullName:  user.FullName,
			IsActive:  user.IsActive,
			Roles:     roles,
			CreatedAt: user.CreatedAt.Time,
			UpdatedAt: user.UpdatedAt.Time,
		})
	}

	response := UserListResponse{
		Users: userDTOs,
		Total: total,
		Page:  int32(page),
		Limit: int32(limit),
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// GetUser godoc
//
//	@summary		Get user
//	@description	Get user by ID (requires admin role)
//	@tags			users
//	@produce		json
//	@param			id	path		string	true	"User ID"
//	@success		200	{object}	UserDTO
//	@failure		400	{object}	err.Error
//	@failure		404	{object}	err.Error
//	@security		ApiKeyAuth
//	@router			/users/{id} [get]
func (a *API) GetUser(w http.ResponseWriter, r *http.Request) {
	userID, parseErr := uuid.Parse(chi.URLParam(r, "id"))
	if parseErr != nil {
		err.BadRequest(w, err.RespInvalidURLParamID)
		return
	}

	user, getErr := a.repo.GetUserByID(r.Context(), userID)
	if getErr != nil {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"user not found"}`))
		return
	}

	roles := user.Roles
	if roles == nil {
		roles = []string{}
	}

	response := UserDTO{
		ID:        user.ID,
		Username:  user.Username,
		FullName:  user.FullName,
		IsActive:  user.IsActive,
		Roles:     roles,
		CreatedAt: user.CreatedAt.Time,
		UpdatedAt: user.UpdatedAt.Time,
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// UpdateUser godoc
//
//	@summary		Update user
//	@description	Update user information (requires admin role)
//	@tags			users
//	@accept			json
//	@produce		json
//	@param			id		path		string				true	"User ID"
//	@param			request	body		UpdateUserRequest	true	"User data"
//	@success		200		{object}	UserDTO
//	@failure		400		{object}	err.Error
//	@failure		404		{object}	err.Error
//	@security		ApiKeyAuth
//	@router			/users/{id} [put]
func (a *API) UpdateUser(w http.ResponseWriter, r *http.Request) {
	userID, parseErr := uuid.Parse(chi.URLParam(r, "id"))
	if parseErr != nil {
		err.BadRequest(w, err.RespInvalidURLParamID)
		return
	}

	var req UpdateUserRequest
	if decodeErr := json.NewDecoder(r.Body).Decode(&req); decodeErr != nil {
		err.BadRequest(w, err.RespJSONDecodeFailure)
		return
	}

	if validateErr := a.validate.Struct(req); validateErr != nil {
		err.ValidationErrors(w, []byte(validateErr.Error()))
		return
	}

	user, updateErr := a.repo.UpdateUser(r.Context(), userID, req)
	if updateErr != nil {
		err.ServerError(w, err.RespDBDataUpdateFailure)
		return
	}

	roles := user.Roles
	if roles == nil {
		roles = []string{}
	}

	response := UserDTO{
		ID:        user.ID,
		Username:  user.Username,
		FullName:  user.FullName,
		IsActive:  user.IsActive,
		Roles:     roles,
		CreatedAt: user.CreatedAt.Time,
		UpdatedAt: user.UpdatedAt.Time,
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// UpdatePassword godoc
//
//	@summary		Update password
//	@description	Update user password (requires admin role)
//	@tags			users
//	@accept			json
//	@produce		json
//	@param			id		path	string					true	"User ID"
//	@param			request	body	UpdatePasswordRequest	true	"New password"
//	@success		200
//	@failure		400	{object}	err.Error
//	@security		ApiKeyAuth
//	@router			/users/{id}/password [put]
func (a *API) UpdatePassword(w http.ResponseWriter, r *http.Request) {
	userID, parseErr := uuid.Parse(chi.URLParam(r, "id"))
	if parseErr != nil {
		err.BadRequest(w, err.RespInvalidURLParamID)
		return
	}

	var req UpdatePasswordRequest
	if decodeErr := json.NewDecoder(r.Body).Decode(&req); decodeErr != nil {
		err.BadRequest(w, err.RespJSONDecodeFailure)
		return
	}

	if validateErr := a.validate.Struct(req); validateErr != nil {
		err.ValidationErrors(w, []byte(validateErr.Error()))
		return
	}

	if updateErr := a.repo.UpdateUserPassword(r.Context(), userID, req.NewPassword); updateErr != nil {
		err.ServerError(w, err.RespDBDataUpdateFailure)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"message":"password updated successfully"}`))
}

// AssignRoles godoc
//
//	@summary		Assign roles
//	@description	Assign roles to a user (requires admin role)
//	@tags			users
//	@accept			json
//	@produce		json
//	@param			id		path	string				true	"User ID"
//	@param			request	body	AssignRoleRequest	true	"Roles"
//	@success		200
//	@failure		400	{object}	err.Error
//	@security		ApiKeyAuth
//	@router			/users/{id}/roles [put]
func (a *API) AssignRoles(w http.ResponseWriter, r *http.Request) {
	userID, parseErr := uuid.Parse(chi.URLParam(r, "id"))
	if parseErr != nil {
		err.BadRequest(w, err.RespInvalidURLParamID)
		return
	}

	var req AssignRoleRequest
	if decodeErr := json.NewDecoder(r.Body).Decode(&req); decodeErr != nil {
		err.BadRequest(w, err.RespJSONDecodeFailure)
		return
	}

	if validateErr := a.validate.Struct(req); validateErr != nil {
		err.ValidationErrors(w, []byte(validateErr.Error()))
		return
	}

	// Update roles in database
	if updateErr := a.repo.UpdateUserRoles(r.Context(), userID, req.Roles); updateErr != nil {
		err.ServerError(w, []byte(`{"error":"failed to assign roles"}`))
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"message":"roles assigned successfully"}`))
}

// DeactivateUser godoc
//
//	@summary		Deactivate user
//	@description	Deactivate a user (requires admin role)
//	@tags			users
//	@param			id	path	string	true	"User ID"
//	@success		200
//	@failure		400	{object}	err.Error
//	@security		ApiKeyAuth
//	@router			/users/{id}/deactivate [put]
func (a *API) DeactivateUser(w http.ResponseWriter, r *http.Request) {
	userID, parseErr := uuid.Parse(chi.URLParam(r, "id"))
	if parseErr != nil {
		err.BadRequest(w, err.RespInvalidURLParamID)
		return
	}

	if deactivateErr := a.repo.DeactivateUser(r.Context(), userID); deactivateErr != nil {
		err.ServerError(w, err.RespDBDataUpdateFailure)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"message":"user deactivated successfully"}`))
}

// ActivateUser godoc
//
//	@summary		Activate user
//	@description	Activate a user (requires admin role)
//	@tags			users
//	@param			id	path	string	true	"User ID"
//	@success		200
//	@failure		400	{object}	err.Error
//	@security		ApiKeyAuth
//	@router			/users/{id}/activate [put]
func (a *API) ActivateUser(w http.ResponseWriter, r *http.Request) {
	userID, parseErr := uuid.Parse(chi.URLParam(r, "id"))
	if parseErr != nil {
		err.BadRequest(w, err.RespInvalidURLParamID)
		return
	}

	if activateErr := a.repo.ActivateUser(r.Context(), userID); activateErr != nil {
		err.ServerError(w, err.RespDBDataUpdateFailure)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"message":"user activated successfully"}`))
}

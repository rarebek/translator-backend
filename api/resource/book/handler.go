package book

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog"

	"myapp/api/resource/common/err"
	"myapp/api/router/middleware"
)

type API struct {
	logger   *zerolog.Logger
	validate *validator.Validate
	repo     *Repository
}

func New(l *zerolog.Logger, v *validator.Validate, pool *pgxpool.Pool) *API {
	return &API{
		logger:   l,
		validate: v,
		repo:     NewRepository(pool),
	}
}

// CreateBook godoc
//
//	@summary		Create book translation project
//	@description	Create a new book translation project
//	@tags			books
//	@accept			json
//	@produce		json
//	@param			request	body		CreateBookRequest	true	"Book data"
//	@success		201		{object}	BookDTO
//	@failure		400		{object}	err.Error
//	@failure		500		{object}	err.Error
//	@security		ApiKeyAuth
//	@router			/books [post]
func (a *API) CreateBook(w http.ResponseWriter, r *http.Request) {
	var req CreateBookRequest
	if decodeErr := json.NewDecoder(r.Body).Decode(&req); decodeErr != nil {
		err.BadRequest(w, err.RespJSONDecodeFailure)
		return
	}

	if validateErr := a.validate.Struct(req); validateErr != nil {
		err.ValidationErrors(w, []byte(validateErr.Error()))
		return
	}

	// Get user ID from context
	userIDStr := middleware.GetUserIDFromContext(r.Context())
	userID, parseErr := uuid.Parse(userIDStr)
	if parseErr != nil {
		err.BadRequest(w, []byte(`{"error":"invalid user ID"}`))
		return
	}

	// Create book
	book, createErr := a.repo.CreateBook(r.Context(), req, userID)
	if createErr != nil {
		err.ServerError(w, err.RespDBDataInsertFailure)
		return
	}

	response := BookDTO{
		ID:               book.ID,
		UserID:           book.UserID,
		Title:            book.Title,
		Author:           book.Author,
		SourceLanguage:   book.SourceLanguage,
		TargetLanguage:   book.TargetLanguage,
		Status:           book.Status,
		TotalChunks:      book.TotalChunks.Int32,
		TranslatedChunks: book.TranslatedChunks.Int32,
		CreatedAt:        book.CreatedAt.Time,
		UpdatedAt:        book.UpdatedAt.Time,
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

// ListBooks godoc
//
//	@summary		List user's books
//	@description	Get paginated list of user's book translation projects
//	@tags			books
//	@produce		json
//	@param			page	query		int	false	"Page number"	default(1)
//	@param			limit	query		int	false	"Items per page"	default(10)
//	@success		200		{object}	BookListResponse
//	@failure		400		{object}	err.Error
//	@failure		500		{object}	err.Error
//	@security		ApiKeyAuth
//	@router			/books [get]
func (a *API) ListBooks(w http.ResponseWriter, r *http.Request) {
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

	// Get user ID from context
	userIDStr := middleware.GetUserIDFromContext(r.Context())
	userID, parseErr := uuid.Parse(userIDStr)
	if parseErr != nil {
		err.BadRequest(w, []byte(`{"error":"invalid user ID"}`))
		return
	}

	// Get books
	books, listErr := a.repo.ListUserBooks(r.Context(), userID, int32(limit), int32(offset))
	if listErr != nil {
		a.logger.Error().Err(listErr).Str("user_id", userID.String()).Msg("Failed to list user books")
		err.ServerError(w, err.RespDBDataAccessFailure)
		return
	}

	// Get total count
	total, countErr := a.repo.CountUserBooks(r.Context(), userID)
	if countErr != nil {
		a.logger.Error().Err(countErr).Str("user_id", userID.String()).Msg("Failed to count user books")
		err.ServerError(w, err.RespDBDataAccessFailure)
		return
	}

	// Convert to DTOs
	bookDTOs := make([]BookDTO, 0, len(books))
	for _, book := range books {
		bookDTOs = append(bookDTOs, BookDTO{
			ID:               book.ID,
			UserID:           book.UserID,
			Title:            book.Title,
			Author:           book.Author,
			SourceLanguage:   book.SourceLanguage,
			TargetLanguage:   book.TargetLanguage,
			Status:           book.Status,
			TotalChunks:      book.TotalChunks.Int32,
			TranslatedChunks: book.TranslatedChunks.Int32,
			CreatedAt:        book.CreatedAt.Time,
			UpdatedAt:        book.UpdatedAt.Time,
		})
	}

	response := BookListResponse{
		Books: bookDTOs,
		Total: total,
		Page:  int32(page),
		Limit: int32(limit),
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// GetBook godoc
//
//	@summary		Get book
//	@description	Get book translation project by ID
//	@tags			books
//	@produce		json
//	@param			id	path		string	true	"Book ID"
//	@success		200	{object}	BookDTO
//	@failure		400	{object}	err.Error
//	@failure		404	{object}	err.Error
//	@security		ApiKeyAuth
//	@router			/books/{id} [get]
func (a *API) GetBook(w http.ResponseWriter, r *http.Request) {
	bookID, parseErr := uuid.Parse(chi.URLParam(r, "id"))
	if parseErr != nil {
		err.BadRequest(w, err.RespInvalidURLParamID)
		return
	}

	book, getErr := a.repo.GetBookByID(r.Context(), bookID)
	if getErr != nil {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"book not found"}`))
		return
	}

	// Check if user owns the book
	userIDStr := middleware.GetUserIDFromContext(r.Context())
	userID, _ := uuid.Parse(userIDStr)
	if book.UserID != userID {
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte(`{"error":"access denied"}`))
		return
	}

	response := BookDTO{
		ID:               book.ID,
		UserID:           book.UserID,
		Title:            book.Title,
		Author:           book.Author,
		SourceLanguage:   book.SourceLanguage,
		TargetLanguage:   book.TargetLanguage,
		Status:           book.Status,
		TotalChunks:      book.TotalChunks.Int32,
		TranslatedChunks: book.TranslatedChunks.Int32,
		CreatedAt:        book.CreatedAt.Time,
		UpdatedAt:        book.UpdatedAt.Time,
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// UpdateBook godoc
//
//	@summary		Update book
//	@description	Update book translation project information
//	@tags			books
//	@accept			json
//	@produce		json
//	@param			id		path		string				true	"Book ID"
//	@param			request	body		UpdateBookRequest	true	"Book data"
//	@success		200		{object}	BookDTO
//	@failure		400		{object}	err.Error
//	@failure		404		{object}	err.Error
//	@security		ApiKeyAuth
//	@router			/books/{id} [put]
func (a *API) UpdateBook(w http.ResponseWriter, r *http.Request) {
	bookID, parseErr := uuid.Parse(chi.URLParam(r, "id"))
	if parseErr != nil {
		err.BadRequest(w, err.RespInvalidURLParamID)
		return
	}

	var req UpdateBookRequest
	if decodeErr := json.NewDecoder(r.Body).Decode(&req); decodeErr != nil {
		err.BadRequest(w, err.RespJSONDecodeFailure)
		return
	}

	if validateErr := a.validate.Struct(req); validateErr != nil {
		err.ValidationErrors(w, []byte(validateErr.Error()))
		return
	}

	// Check if book exists and user owns it
	existingBook, getErr := a.repo.GetBookByID(r.Context(), bookID)
	if getErr != nil {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"book not found"}`))
		return
	}

	userIDStr := middleware.GetUserIDFromContext(r.Context())
	userID, _ := uuid.Parse(userIDStr)
	if existingBook.UserID != userID {
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte(`{"error":"access denied"}`))
		return
	}

	book, updateErr := a.repo.UpdateBook(r.Context(), bookID, req)
	if updateErr != nil {
		err.ServerError(w, err.RespDBDataUpdateFailure)
		return
	}

	response := BookDTO{
		ID:               book.ID,
		UserID:           book.UserID,
		Title:            book.Title,
		Author:           book.Author,
		SourceLanguage:   book.SourceLanguage,
		TargetLanguage:   book.TargetLanguage,
		Status:           book.Status,
		TotalChunks:      book.TotalChunks.Int32,
		TranslatedChunks: book.TranslatedChunks.Int32,
		CreatedAt:        book.CreatedAt.Time,
		UpdatedAt:        book.UpdatedAt.Time,
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// UpdateBookProgress godoc
//
//	@summary		Update translation progress
//	@description	Update book translation progress (translated chunks count)
//	@tags			books
//	@accept			json
//	@produce		json
//	@param			id		path	string						true	"Book ID"
//	@param			request	body	UpdateBookProgressRequest	true	"Progress data"
//	@success		200
//	@failure		400	{object}	err.Error
//	@security		ApiKeyAuth
//	@router			/books/{id}/progress [put]
func (a *API) UpdateBookProgress(w http.ResponseWriter, r *http.Request) {
	bookID, parseErr := uuid.Parse(chi.URLParam(r, "id"))
	if parseErr != nil {
		err.BadRequest(w, err.RespInvalidURLParamID)
		return
	}

	var req UpdateBookProgressRequest
	if decodeErr := json.NewDecoder(r.Body).Decode(&req); decodeErr != nil {
		err.BadRequest(w, err.RespJSONDecodeFailure)
		return
	}

	if validateErr := a.validate.Struct(req); validateErr != nil {
		err.ValidationErrors(w, []byte(validateErr.Error()))
		return
	}

	// Check if book exists and user owns it
	existingBook, getErr := a.repo.GetBookByID(r.Context(), bookID)
	if getErr != nil {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"book not found"}`))
		return
	}

	userIDStr := middleware.GetUserIDFromContext(r.Context())
	userID, _ := uuid.Parse(userIDStr)
	if existingBook.UserID != userID {
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte(`{"error":"access denied"}`))
		return
	}

	if updateErr := a.repo.UpdateBookProgress(r.Context(), bookID, req.TranslatedChunks); updateErr != nil {
		err.ServerError(w, err.RespDBDataUpdateFailure)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"message":"progress updated successfully"}`))
}

// DeleteBook godoc
//
//	@summary		Delete book
//	@description	Delete a book translation project
//	@tags			books
//	@param			id	path	string	true	"Book ID"
//	@success		200
//	@failure		400	{object}	err.Error
//	@security		ApiKeyAuth
//	@router			/books/{id} [delete]
func (a *API) DeleteBook(w http.ResponseWriter, r *http.Request) {
	bookID, parseErr := uuid.Parse(chi.URLParam(r, "id"))
	if parseErr != nil {
		err.BadRequest(w, err.RespInvalidURLParamID)
		return
	}

	// Check if book exists and user owns it
	existingBook, getErr := a.repo.GetBookByID(r.Context(), bookID)
	if getErr != nil {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"book not found"}`))
		return
	}

	userIDStr := middleware.GetUserIDFromContext(r.Context())
	userID, _ := uuid.Parse(userIDStr)
	if existingBook.UserID != userID {
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte(`{"error":"access denied"}`))
		return
	}

	if deleteErr := a.repo.DeleteBook(r.Context(), bookID); deleteErr != nil {
		err.ServerError(w, err.RespDBDataAccessFailure)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"message":"book deleted successfully"}`))
}

// CreateSession godoc
//
//	@summary		Create translation session
//	@description	Create a new translation session for a book
//	@tags			sessions
//	@accept			json
//	@produce		json
//	@param			request	body		CreateSessionRequest	true	"Session data"
//	@success		201		{object}	SessionDTO
//	@failure		400		{object}	err.Error
//	@failure		500		{object}	err.Error
//	@security		ApiKeyAuth
//	@router			/sessions [post]
func (a *API) CreateSession(w http.ResponseWriter, r *http.Request) {
	var req CreateSessionRequest
	if decodeErr := json.NewDecoder(r.Body).Decode(&req); decodeErr != nil {
		err.BadRequest(w, err.RespJSONDecodeFailure)
		return
	}

	if validateErr := a.validate.Struct(req); validateErr != nil {
		err.ValidationErrors(w, []byte(validateErr.Error()))
		return
	}

	// Check if book exists and user owns it
	book, getErr := a.repo.GetBookByID(r.Context(), req.BookID)
	if getErr != nil {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"book not found"}`))
		return
	}

	userIDStr := middleware.GetUserIDFromContext(r.Context())
	userID, _ := uuid.Parse(userIDStr)
	if book.UserID != userID {
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte(`{"error":"access denied"}`))
		return
	}

	session, createErr := a.repo.CreateSession(r.Context(), req.BookID)
	if createErr != nil {
		err.ServerError(w, err.RespDBDataInsertFailure)
		return
	}

	response := SessionDTO{
		ID:        session.ID,
		BookID:    session.BookID,
		StartedAt: session.StartedAt.Time,
		IsActive:  session.IsActive,
	}
	if session.CompletedAt.Valid {
		response.CompletedAt = &session.CompletedAt.Time
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

// ListBookSessions godoc
//
//	@summary		List book sessions
//	@description	Get all translation sessions for a book
//	@tags			sessions
//	@produce		json
//	@param			id	path		string	true	"Book ID"
//	@success		200	{object}	SessionListResponse
//	@failure		400	{object}	err.Error
//	@failure		404	{object}	err.Error
//	@security		ApiKeyAuth
//	@router			/books/{id}/sessions [get]
func (a *API) ListBookSessions(w http.ResponseWriter, r *http.Request) {
	bookID, parseErr := uuid.Parse(chi.URLParam(r, "id"))
	if parseErr != nil {
		err.BadRequest(w, err.RespInvalidURLParamID)
		return
	}

	// Check if book exists and user owns it
	book, getErr := a.repo.GetBookByID(r.Context(), bookID)
	if getErr != nil {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"book not found"}`))
		return
	}

	userIDStr := middleware.GetUserIDFromContext(r.Context())
	userID, _ := uuid.Parse(userIDStr)
	if book.UserID != userID {
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte(`{"error":"access denied"}`))
		return
	}

	sessions, listErr := a.repo.ListBookSessions(r.Context(), bookID)
	if listErr != nil {
		err.ServerError(w, err.RespDBDataAccessFailure)
		return
	}

	sessionDTOs := make([]SessionDTO, 0, len(sessions))
	for _, session := range sessions {
		dto := SessionDTO{
			ID:        session.ID,
			BookID:    session.BookID,
			StartedAt: session.StartedAt.Time,
			IsActive:  session.IsActive,
		}
		if session.CompletedAt.Valid {
			dto.CompletedAt = &session.CompletedAt.Time
		}
		sessionDTOs = append(sessionDTOs, dto)
	}

	response := SessionListResponse{
		Sessions: sessionDTOs,
		Total:    len(sessionDTOs),
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// CreateMessage godoc
//
//	@summary		Save chat message
//	@description	Save a chat message in a translation session
//	@tags			messages
//	@accept			json
//	@produce		json
//	@param			request	body		CreateMessageRequest	true	"Message data"
//	@success		201		{object}	MessageDTO
//	@failure		400		{object}	err.Error
//	@failure		500		{object}	err.Error
//	@security		ApiKeyAuth
//	@router			/messages [post]
func (a *API) CreateMessage(w http.ResponseWriter, r *http.Request) {
	var req CreateMessageRequest
	if decodeErr := json.NewDecoder(r.Body).Decode(&req); decodeErr != nil {
		err.BadRequest(w, err.RespJSONDecodeFailure)
		return
	}

	if validateErr := a.validate.Struct(req); validateErr != nil {
		err.ValidationErrors(w, []byte(validateErr.Error()))
		return
	}

	// Check if session exists
	session, getErr := a.repo.GetSessionByID(r.Context(), req.SessionID)
	if getErr != nil {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"session not found"}`))
		return
	}

	// Check if user owns the book
	book, getBookErr := a.repo.GetBookByID(r.Context(), session.BookID)
	if getBookErr != nil {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"book not found"}`))
		return
	}

	userIDStr := middleware.GetUserIDFromContext(r.Context())
	userID, _ := uuid.Parse(userIDStr)
	if book.UserID != userID {
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte(`{"error":"access denied"}`))
		return
	}

	message, createErr := a.repo.CreateMessage(r.Context(), req)
	if createErr != nil {
		err.ServerError(w, err.RespDBDataInsertFailure)
		return
	}

	response := MessageDTO{
		ID:        message.ID,
		SessionID: message.SessionID,
		Role:      message.Role,
		Content:   message.Content,
		CreatedAt: message.CreatedAt.Time,
	}
	if message.ChunkIndex.Valid {
		chunkIndex := message.ChunkIndex.Int32
		response.ChunkIndex = &chunkIndex
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

// ListSessionMessages godoc
//
//	@summary		List session messages
//	@description	Get all chat messages for a translation session
//	@tags			messages
//	@produce		json
//	@param			id	path		string	true	"Session ID"
//	@success		200	{object}	MessageListResponse
//	@failure		400	{object}	err.Error
//	@failure		404	{object}	err.Error
//	@security		ApiKeyAuth
//	@router			/sessions/{id}/messages [get]
func (a *API) ListSessionMessages(w http.ResponseWriter, r *http.Request) {
	sessionID, parseErr := uuid.Parse(chi.URLParam(r, "id"))
	if parseErr != nil {
		err.BadRequest(w, err.RespInvalidURLParamID)
		return
	}

	// Check if session exists
	session, getErr := a.repo.GetSessionByID(r.Context(), sessionID)
	if getErr != nil {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"session not found"}`))
		return
	}

	// Check if user owns the book
	book, getBookErr := a.repo.GetBookByID(r.Context(), session.BookID)
	if getBookErr != nil {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"book not found"}`))
		return
	}

	userIDStr := middleware.GetUserIDFromContext(r.Context())
	userID, _ := uuid.Parse(userIDStr)
	if book.UserID != userID {
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte(`{"error":"access denied"}`))
		return
	}

	messages, listErr := a.repo.ListSessionMessages(r.Context(), sessionID)
	if listErr != nil {
		err.ServerError(w, err.RespDBDataAccessFailure)
		return
	}

	// Get total count
	total, countErr := a.repo.CountSessionMessages(r.Context(), sessionID)
	if countErr != nil {
		err.ServerError(w, err.RespDBDataAccessFailure)
		return
	}

	messageDTOs := make([]MessageDTO, 0, len(messages))
	for _, message := range messages {
		dto := MessageDTO{
			ID:        message.ID,
			SessionID: message.SessionID,
			Role:      message.Role,
			Content:   message.Content,
			CreatedAt: message.CreatedAt.Time,
		}
		if message.ChunkIndex.Valid {
			chunkIndex := message.ChunkIndex.Int32
			dto.ChunkIndex = &chunkIndex
		}
		messageDTOs = append(messageDTOs, dto)
	}

	response := MessageListResponse{
		Messages: messageDTOs,
		Total:    total,
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// DeleteMessage godoc
//
//	@summary		Delete chat message
//	@description	Delete a chat message by ID
//	@tags			messages
//	@param			id	path	string	true	"Message ID"
//	@success		200
//	@failure		400	{object}	err.Error
//	@failure		403	{object}	err.Error
//	@failure		404	{object}	err.Error
//	@security		ApiKeyAuth
//	@router			/messages/{id} [delete]
func (a *API) DeleteMessage(w http.ResponseWriter, r *http.Request) {
	messageID, parseErr := uuid.Parse(chi.URLParam(r, "id"))
	if parseErr != nil {
		err.BadRequest(w, err.RespInvalidURLParamID)
		return
	}

	// Check if message exists
	message, getErr := a.repo.GetMessage(r.Context(), messageID)
	if getErr != nil {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"message not found"}`))
		return
	}

	// Check if session exists
	session, getSessionErr := a.repo.GetSessionByID(r.Context(), message.SessionID)
	if getSessionErr != nil {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"session not found"}`))
		return
	}

	// Check if user owns the book
	book, getBookErr := a.repo.GetBookByID(r.Context(), session.BookID)
	if getBookErr != nil {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"book not found"}`))
		return
	}

	userIDStr := middleware.GetUserIDFromContext(r.Context())
	userID, _ := uuid.Parse(userIDStr)
	if book.UserID != userID {
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte(`{"error":"access denied"}`))
		return
	}

	// Delete the message
	if deleteErr := a.repo.DeleteMessage(r.Context(), messageID); deleteErr != nil {
		err.ServerError(w, err.RespDBDataAccessFailure)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"message":"message deleted successfully"}`))
}

// DeleteChunk godoc
//
//	@summary		Delete chunk messages
//	@description	Delete all messages (user + assistant) for a specific chunk index in a session
//	@tags			messages
//	@param			id			path	string	true	"Session ID"
//	@param			chunkIndex	path	int		true	"Chunk Index"
//	@success		200
//	@failure		400	{object}	err.Error
//	@failure		403	{object}	err.Error
//	@failure		404	{object}	err.Error
//	@security		ApiKeyAuth
//	@router			/sessions/{id}/chunks/{chunkIndex} [delete]
func (a *API) DeleteChunk(w http.ResponseWriter, r *http.Request) {
	sessionID, parseErr := uuid.Parse(chi.URLParam(r, "id"))
	if parseErr != nil {
		err.BadRequest(w, err.RespInvalidURLParamID)
		return
	}

	chunkIndexStr := chi.URLParam(r, "chunkIndex")
	chunkIndex, parseChunkErr := strconv.ParseInt(chunkIndexStr, 10, 32)
	if parseChunkErr != nil {
		err.BadRequest(w, []byte(`{"error":"invalid chunk index"}`))
		return
	}

	// Check if session exists
	session, getSessionErr := a.repo.GetSessionByID(r.Context(), sessionID)
	if getSessionErr != nil {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"session not found"}`))
		return
	}

	// Check if user owns the book
	book, getBookErr := a.repo.GetBookByID(r.Context(), session.BookID)
	if getBookErr != nil {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"book not found"}`))
		return
	}

	userIDStr := middleware.GetUserIDFromContext(r.Context())
	userID, _ := uuid.Parse(userIDStr)
	if book.UserID != userID {
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte(`{"error":"access denied"}`))
		return
	}

	// Delete all messages for this chunk
	if deleteErr := a.repo.DeleteChunkMessages(r.Context(), sessionID, int32(chunkIndex)); deleteErr != nil {
		err.ServerError(w, err.RespDBDataAccessFailure)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"message":"chunk deleted successfully"}`))
}

package book

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/pgtype"

	"myapp/internal/db"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{db: pool}
}

// Book operations

// CreateBook creates a new book translation project
func (r *Repository) CreateBook(ctx context.Context, req CreateBookRequest, userID uuid.UUID) (*db.Books, error) {
	queries := db.New(r.db)

	now := time.Now()
	book, err := queries.CreateBook(ctx, db.CreateBookParams{
		ID:               uuid.New(),
		UserID:           userID,
		Title:            req.Title,
		Author:           req.Author,
		SourceLanguage:   req.SourceLanguage,
		TargetLanguage:   req.TargetLanguage,
		Status:           "in_progress",
		TotalChunks:      pgtype.Int4{Int32: req.TotalChunks, Valid: true},
		TranslatedChunks: pgtype.Int4{Int32: 0, Valid: true},
		CreatedAt:        pgtype.Timestamp{Time: now, Valid: true},
		UpdatedAt:        pgtype.Timestamp{Time: now, Valid: true},
	})

	if err != nil {
		return nil, fmt.Errorf("failed to create book: %w", err)
	}

	return &book, nil
}

// GetBookByID retrieves a book by ID
func (r *Repository) GetBookByID(ctx context.Context, bookID uuid.UUID) (*db.Books, error) {
	queries := db.New(r.db)
	book, err := queries.GetBookByID(ctx, bookID)
	if err != nil {
		return nil, fmt.Errorf("failed to get book: %w", err)
	}
	return &book, nil
}

// ListUserBooks retrieves a paginated list of user's books
func (r *Repository) ListUserBooks(ctx context.Context, userID uuid.UUID, limit, offset int32) ([]db.Books, error) {
	queries := db.New(r.db)
	books, err := queries.ListUserBooks(ctx, db.ListUserBooksParams{
		UserID: userID,
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list books: %w", err)
	}
	return books, nil
}

// CountUserBooks returns the total number of books for a user
func (r *Repository) CountUserBooks(ctx context.Context, userID uuid.UUID) (int64, error) {
	queries := db.New(r.db)
	count, err := queries.CountUserBooks(ctx, userID)
	if err != nil {
		return 0, fmt.Errorf("failed to count books: %w", err)
	}
	return count, nil
}

// UpdateBook updates book information
func (r *Repository) UpdateBook(ctx context.Context, bookID uuid.UUID, req UpdateBookRequest) (*db.Books, error) {
	queries := db.New(r.db)
	book, err := queries.UpdateBook(ctx, db.UpdateBookParams{
		ID:               bookID,
		Title:            req.Title,
		Author:           req.Author,
		SourceLanguage:   req.SourceLanguage,
		TargetLanguage:   req.TargetLanguage,
		Status:           req.Status,
		TotalChunks:      pgtype.Int4{Int32: req.TotalChunks, Valid: true},
		TranslatedChunks: pgtype.Int4{Int32: req.TranslatedChunks, Valid: true},
		UpdatedAt:        pgtype.Timestamp{Time: time.Now(), Valid: true},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to update book: %w", err)
	}
	return &book, nil
}

// UpdateBookProgress updates the translation progress
func (r *Repository) UpdateBookProgress(ctx context.Context, bookID uuid.UUID, translatedChunks int32) error {
	queries := db.New(r.db)
	err := queries.UpdateBookProgress(ctx, db.UpdateBookProgressParams{
		ID:               bookID,
		TranslatedChunks: pgtype.Int4{Int32: translatedChunks, Valid: true},
		UpdatedAt:        pgtype.Timestamp{Time: time.Now(), Valid: true},
	})
	if err != nil {
		return fmt.Errorf("failed to update book progress: %w", err)
	}
	return nil
}

// DeleteBook deletes a book
func (r *Repository) DeleteBook(ctx context.Context, bookID uuid.UUID) error {
	queries := db.New(r.db)
	err := queries.DeleteBook(ctx, bookID)
	if err != nil {
		return fmt.Errorf("failed to delete book: %w", err)
	}
	return nil
}

// Translation Session operations

// CreateSession creates a new translation session for a book
func (r *Repository) CreateSession(ctx context.Context, bookID uuid.UUID) (*db.TranslationSessions, error) {
	queries := db.New(r.db)

	session, err := queries.CreateTranslationSession(ctx, db.CreateTranslationSessionParams{
		ID:        uuid.New(),
		BookID:    bookID,
		StartedAt: pgtype.Timestamp{Time: time.Now(), Valid: true},
		IsActive:  true,
	})

	if err != nil {
		return nil, fmt.Errorf("failed to create session: %w", err)
	}

	return &session, nil
}

// GetSessionByID retrieves a session by ID
func (r *Repository) GetSessionByID(ctx context.Context, sessionID uuid.UUID) (*db.TranslationSessions, error) {
	queries := db.New(r.db)
	session, err := queries.GetSessionByID(ctx, sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}
	return &session, nil
}

// ListBookSessions retrieves all sessions for a book
func (r *Repository) ListBookSessions(ctx context.Context, bookID uuid.UUID) ([]db.TranslationSessions, error) {
	queries := db.New(r.db)
	sessions, err := queries.ListBookSessions(ctx, bookID)
	if err != nil {
		return nil, fmt.Errorf("failed to list sessions: %w", err)
	}
	return sessions, nil
}

// GetActiveSession retrieves the active session for a book
func (r *Repository) GetActiveSession(ctx context.Context, bookID uuid.UUID) (*db.TranslationSessions, error) {
	queries := db.New(r.db)
	session, err := queries.GetActiveSession(ctx, bookID)
	if err != nil {
		return nil, fmt.Errorf("failed to get active session: %w", err)
	}
	return &session, nil
}

// CompleteSession marks a session as completed
func (r *Repository) CompleteSession(ctx context.Context, sessionID uuid.UUID) error {
	queries := db.New(r.db)
	err := queries.CompleteSession(ctx, db.CompleteSessionParams{
		ID:          sessionID,
		CompletedAt: pgtype.Timestamp{Time: time.Now(), Valid: true},
	})
	if err != nil {
		return fmt.Errorf("failed to complete session: %w", err)
	}
	return nil
}

// Chat Message operations

// CreateMessage saves a chat message
func (r *Repository) CreateMessage(ctx context.Context, req CreateMessageRequest) (*db.ChatMessages, error) {
	queries := db.New(r.db)

	var chunkIndex pgtype.Int4
	if req.ChunkIndex != nil {
		chunkIndex = pgtype.Int4{Int32: *req.ChunkIndex, Valid: true}
	}

	message, err := queries.CreateChatMessage(ctx, db.CreateChatMessageParams{
		ID:         uuid.New(),
		SessionID:  req.SessionID,
		Role:       req.Role,
		Content:    req.Content,
		ChunkIndex: chunkIndex,
		CreatedAt:  pgtype.Timestamp{Time: time.Now(), Valid: true},
	})

	if err != nil {
		return nil, fmt.Errorf("failed to create message: %w", err)
	}

	return &message, nil
}

// GetMessage retrieves a message by ID
func (r *Repository) GetMessage(ctx context.Context, messageID uuid.UUID) (*db.ChatMessages, error) {
	queries := db.New(r.db)
	message, err := queries.GetChatMessage(ctx, messageID)
	if err != nil {
		return nil, fmt.Errorf("failed to get message: %w", err)
	}
	return &message, nil
}

// ListSessionMessages retrieves all messages for a session
func (r *Repository) ListSessionMessages(ctx context.Context, sessionID uuid.UUID) ([]db.ChatMessages, error) {
	queries := db.New(r.db)
	messages, err := queries.ListSessionMessages(ctx, sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to list messages: %w", err)
	}
	return messages, nil
}

// CountSessionMessages returns the total number of messages in a session
func (r *Repository) CountSessionMessages(ctx context.Context, sessionID uuid.UUID) (int64, error) {
	queries := db.New(r.db)
	count, err := queries.CountSessionMessages(ctx, sessionID)
	if err != nil {
		return 0, fmt.Errorf("failed to count messages: %w", err)
	}
	return count, nil
}

// DeleteMessage deletes a chat message by ID
func (r *Repository) DeleteMessage(ctx context.Context, messageID uuid.UUID) error {
	queries := db.New(r.db)
	err := queries.DeleteChatMessage(ctx, messageID)
	if err != nil {
		return fmt.Errorf("failed to delete message: %w", err)
	}
	return nil
}

// DeleteChunkMessages deletes all messages for a specific chunk index in a session
func (r *Repository) DeleteChunkMessages(ctx context.Context, sessionID uuid.UUID, chunkIndex int32) error {
	queries := db.New(r.db)
	err := queries.DeleteChunkMessages(ctx, db.DeleteChunkMessagesParams{
		SessionID:  sessionID,
		ChunkIndex: pgtype.Int4{Int32: chunkIndex, Valid: true},
	})
	if err != nil {
		return fmt.Errorf("failed to delete chunk messages: %w", err)
	}
	return nil
}

package book

import (
	"time"

	"github.com/google/uuid"
)

// CreateBookRequest represents the request to create a new book translation project
type CreateBookRequest struct {
	Title           string `json:"title" validate:"required,min=1,max=500"`
	Author          string `json:"author" validate:"required,min=1,max=255"`
	SourceLanguage  string `json:"source_language" validate:"required,min=2,max=50"`
	TargetLanguage  string `json:"target_language" validate:"required,min=2,max=50"`
	TotalChunks     int32  `json:"total_chunks" validate:"min=0"`
}

// UpdateBookRequest represents the request to update book information
type UpdateBookRequest struct {
	Title           string `json:"title" validate:"required,min=1,max=500"`
	Author          string `json:"author" validate:"required,min=1,max=255"`
	SourceLanguage  string `json:"source_language" validate:"required,min=2,max=50"`
	TargetLanguage  string `json:"target_language" validate:"required,min=2,max=50"`
	TotalChunks     int32  `json:"total_chunks" validate:"min=0"`
	TranslatedChunks int32 `json:"translated_chunks" validate:"min=0"`
	Status          string `json:"status" validate:"required,oneof=in_progress completed paused"`
}

// UpdateBookProgressRequest represents updating translation progress
type UpdateBookProgressRequest struct {
	TranslatedChunks int32 `json:"translated_chunks" validate:"required,min=0"`
}

// BookDTO represents a book translation project for API responses
type BookDTO struct {
	ID               uuid.UUID `json:"id"`
	UserID           uuid.UUID `json:"user_id"`
	Title            string    `json:"title"`
	Author           string    `json:"author"`
	SourceLanguage   string    `json:"source_language"`
	TargetLanguage   string    `json:"target_language"`
	Status           string    `json:"status"`
	TotalChunks      int32     `json:"total_chunks"`
	TranslatedChunks int32     `json:"translated_chunks"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// BookListResponse represents a paginated list of books
type BookListResponse struct {
	Books []BookDTO `json:"books"`
	Total int64     `json:"total"`
	Page  int32     `json:"page"`
	Limit int32     `json:"limit"`
}

// CreateSessionRequest represents creating a new translation session
type CreateSessionRequest struct {
	BookID uuid.UUID `json:"book_id" validate:"required"`
}

// SessionDTO represents a translation session
type SessionDTO struct {
	ID          uuid.UUID  `json:"id"`
	BookID      uuid.UUID  `json:"book_id"`
	StartedAt   time.Time  `json:"started_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
	IsActive    bool       `json:"is_active"`
}

// SessionListResponse represents a list of sessions
type SessionListResponse struct {
	Sessions []SessionDTO `json:"sessions"`
	Total    int          `json:"total"`
}

// CreateMessageRequest represents saving a chat message
type CreateMessageRequest struct {
	SessionID  uuid.UUID `json:"session_id" validate:"required"`
	Role       string    `json:"role" validate:"required,oneof=user assistant"`
	Content    string    `json:"content" validate:"required"`
	ChunkIndex *int32    `json:"chunk_index,omitempty"`
}

// MessageDTO represents a chat message
type MessageDTO struct {
	ID         uuid.UUID `json:"id"`
	SessionID  uuid.UUID `json:"session_id"`
	Role       string    `json:"role"`
	Content    string    `json:"content"`
	ChunkIndex *int32    `json:"chunk_index,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
}

// MessageListResponse represents chat history
type MessageListResponse struct {
	Messages []MessageDTO `json:"messages"`
	Total    int64        `json:"total"`
}

-- User queries

-- name: CreateUser :one
INSERT INTO users (id, username, password_hash, full_name, roles, is_active, created_at, updated_at, created_by)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING *;

-- name: GetUserByID :one
SELECT * FROM users
WHERE id = $1 AND is_active = TRUE;

-- name: GetUserByUsername :one
SELECT * FROM users
WHERE username = $1 AND is_active = TRUE;

-- name: ListUsers :many
SELECT * FROM users
WHERE is_active = TRUE
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: UpdateUser :one
UPDATE users
SET full_name = $2, updated_at = $3
WHERE id = $1 AND is_active = TRUE
RETURNING *;

-- name: UpdateUserPassword :exec
UPDATE users
SET password_hash = $2, updated_at = $3
WHERE id = $1 AND is_active = TRUE;

-- name: UpdateUserRoles :exec
UPDATE users
SET roles = $2, updated_at = $3
WHERE id = $1 AND is_active = TRUE;

-- name: DeactivateUser :exec
UPDATE users
SET is_active = FALSE, updated_at = $2
WHERE id = $1;

-- name: ActivateUser :exec
UPDATE users
SET is_active = TRUE, updated_at = $2
WHERE id = $1;

-- name: CountUsers :one
SELECT COUNT(*) FROM users WHERE is_active = TRUE;

-- name: CheckUsernameExists :one
SELECT EXISTS(SELECT 1 FROM users WHERE username = $1);

-- Book queries

-- name: CreateBook :one
INSERT INTO books (id, user_id, title, author, source_language, target_language, status, total_chunks, translated_chunks, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
RETURNING *;

-- name: GetBookByID :one
SELECT * FROM books
WHERE id = $1;

-- name: ListUserBooks :many
SELECT * FROM books
WHERE user_id = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: CountUserBooks :one
SELECT COUNT(*) FROM books WHERE user_id = $1;

-- name: UpdateBook :one
UPDATE books
SET title = $2, author = $3, source_language = $4, target_language = $5, status = $6, total_chunks = $7, translated_chunks = $8, updated_at = $9
WHERE id = $1
RETURNING *;

-- name: UpdateBookProgress :exec
UPDATE books
SET translated_chunks = $2, updated_at = $3
WHERE id = $1;

-- name: UpdateBookStatus :exec
UPDATE books
SET status = $2, updated_at = $3
WHERE id = $1;

-- name: DeleteBook :exec
DELETE FROM books WHERE id = $1;

-- Translation Session queries

-- name: CreateTranslationSession :one
INSERT INTO translation_sessions (id, book_id, started_at, is_active)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetSessionByID :one
SELECT * FROM translation_sessions
WHERE id = $1;

-- name: ListBookSessions :many
SELECT * FROM translation_sessions
WHERE book_id = $1
ORDER BY started_at DESC;

-- name: GetActiveSession :one
SELECT * FROM translation_sessions
WHERE book_id = $1 AND is_active = TRUE
ORDER BY started_at DESC
LIMIT 1;

-- name: CompleteSession :exec
UPDATE translation_sessions
SET completed_at = $2, is_active = FALSE
WHERE id = $1;

-- name: DeactivateSession :exec
UPDATE translation_sessions
SET is_active = FALSE
WHERE id = $1;

-- Chat Message queries

-- name: CreateChatMessage :one
INSERT INTO chat_messages (id, session_id, role, content, chunk_index, created_at)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetChatMessage :one
SELECT * FROM chat_messages
WHERE id = $1;

-- name: ListSessionMessages :many
SELECT * FROM chat_messages
WHERE session_id = $1
ORDER BY created_at ASC;

-- name: ListSessionMessagesByChunk :many
SELECT * FROM chat_messages
WHERE session_id = $1 AND chunk_index = $2
ORDER BY created_at ASC;

-- name: CountSessionMessages :one
SELECT COUNT(*) FROM chat_messages WHERE session_id = $1;

-- name: DeleteSessionMessages :exec
DELETE FROM chat_messages WHERE session_id = $1;

-- name: DeleteChatMessage :exec
DELETE FROM chat_messages WHERE id = $1;

-- name: DeleteChunkMessages :exec
DELETE FROM chat_messages WHERE session_id = $1 AND chunk_index = $2;

-- Refresh Token queries

-- name: CreateRefreshToken :one
INSERT INTO refresh_tokens (id, user_id, token_hash, expires_at, created_at)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetRefreshTokenByID :one
SELECT * FROM refresh_tokens
WHERE id = $1 AND revoked_at IS NULL AND expires_at > NOW();

-- name: GetRefreshTokenByHash :one
SELECT * FROM refresh_tokens
WHERE token_hash = $1 AND revoked_at IS NULL AND expires_at > NOW();

-- name: RevokeRefreshToken :exec
UPDATE refresh_tokens
SET revoked_at = $2, replaced_by = $3
WHERE id = $1;

-- name: RevokeAllUserTokens :exec
UPDATE refresh_tokens
SET revoked_at = $2
WHERE user_id = $1 AND revoked_at IS NULL;

-- name: DeleteExpiredRefreshTokens :exec
DELETE FROM refresh_tokens
WHERE expires_at < NOW() OR revoked_at IS NOT NULL;

-- name: GetUserActiveTokensCount :one
SELECT COUNT(*) FROM refresh_tokens
WHERE user_id = $1 AND revoked_at IS NULL AND expires_at > NOW();

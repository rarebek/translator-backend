-- name: ListBooks :many
SELECT id, title, author, published_date, image_url, description, created_at, updated_at, deleted_at
FROM books
WHERE deleted_at IS NULL
ORDER BY created_at DESC;

-- name: CreateBook :one
INSERT INTO books (id, title, author, published_date, image_url, description, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING id, title, author, published_date, image_url, description, created_at, updated_at, deleted_at;

-- name: GetBook :one
SELECT id, title, author, published_date, image_url, description, created_at, updated_at, deleted_at
FROM books
WHERE id = $1 AND deleted_at IS NULL;

-- name: UpdateBook :exec
UPDATE books
SET title = $2, author = $3, published_date = $4, image_url = $5, description = $6, updated_at = $7
WHERE id = $1 AND deleted_at IS NULL;

-- name: DeleteBook :exec
UPDATE books
SET deleted_at = $2, updated_at = $2
WHERE id = $1 AND deleted_at IS NULL;

-- name: GetUpdateRowsAffected :one
SELECT COUNT(*) as affected_rows
FROM books
WHERE id = $1 AND deleted_at IS NULL;

-- name: CheckBookExistsForDelete :one
SELECT COUNT(*) as affected_rows
FROM books
WHERE id = $1 AND deleted_at IS NULL;

-- name: CreateUser :one
INSERT INTO users (id, email, password_hash, first_name, second_name, avatar_url, phone_number, is_verified, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
RETURNING id, email, password_hash, first_name, second_name, avatar_url, phone_number, is_verified, created_at, updated_at;

-- name: GetUserByEmail :one
SELECT id, email, password_hash, first_name, second_name, avatar_url, phone_number, is_verified, created_at, updated_at
FROM users
WHERE email = $1;

-- name: GetUserByPhoneNumber :one
SELECT id, email, password_hash, first_name, second_name, avatar_url, phone_number, is_verified, created_at, updated_at
FROM users
WHERE phone_number = $1;

-- name: GetUserByID :one
SELECT id, email, password_hash, first_name, second_name, avatar_url, phone_number, is_verified, created_at, updated_at
FROM users
WHERE id = $1;

-- name: UpdateUserVerificationStatus :exec
UPDATE users
SET is_verified = $2, updated_at = $3
WHERE id = $1;

-- name: CreateOTP :one
INSERT INTO user_otps (id, user_id, otp_hash, expires_at, created_at)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, user_id, otp_hash, expires_at, created_at;

-- name: GetActiveOTPByUserID :one
SELECT id, user_id, otp_hash, expires_at, created_at
FROM user_otps
WHERE user_id = $1 AND expires_at > NOW()
ORDER BY created_at DESC
LIMIT 1;

-- name: DeleteOTPByUserID :exec
DELETE FROM user_otps
WHERE user_id = $1;

-- name: DeleteExpiredOTPs :exec
DELETE FROM user_otps
WHERE expires_at <= NOW();
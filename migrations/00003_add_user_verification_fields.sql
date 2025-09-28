-- +goose Up
-- SQL in this section is executed when the migration is applied.
ALTER TABLE users
ADD COLUMN phone_number VARCHAR(20) UNIQUE NOT NULL DEFAULT '',
ADD COLUMN is_verified BOOLEAN NOT NULL DEFAULT FALSE;

-- +goose Down
-- SQL in this section is executed when the migration is rolled back.
ALTER TABLE users
DROP COLUMN IF EXISTS phone_number,
DROP COLUMN IF EXISTS is_verified;
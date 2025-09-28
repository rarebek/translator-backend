package dberr

import (
	"fmt"
)

// DBError is a structured error for database issues, enriching raw errors with context.
type DBError struct {
	OriginalError  error
	Code           string // e.g., "23505" for unique_violation
	ConstraintName string // e.g., "users_email_key"
}

func (e *DBError) Error() string {
	return fmt.Sprintf("db error: code=%s constraint=%s, original_error=%v", e.Code, e.ConstraintName, e.OriginalError)
}

// Unwrap allows for error chaining (e.g., using errors.Is).
func (e *DBError) Unwrap() error {
	return e.OriginalError
}
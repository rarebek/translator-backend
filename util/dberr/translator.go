package dberr

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

// Translate parses a raw DB error and returns a structured DBError if it's a known type.
// This is the single point of translation in the application.
func Translate(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return &DBError{
			OriginalError:  err,
			Code:           pgErr.Code,
			ConstraintName: pgErr.ConstraintName,
		}
	}
	// Return the original error if it's not a recognizable pgx error.
	return err
}
package book

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"myapp/internal/db"
)

type Repository struct {
	queries *db.Queries
}

func NewRepository(dbConn *pgx.Conn) *Repository {
	return &Repository{
		queries: db.New(dbConn),
	}
}

func (r *Repository) List() (Books, error) {
	ctx := context.Background()
	sqlcBooks, err := r.queries.ListBooks(ctx)
	if err != nil {
		return nil, err
	}

	books := make([]*Book, len(sqlcBooks))
	for i, sqlcBook := range sqlcBooks {
		books[i] = FromSqlcBook(sqlcBook)
	}

	return books, nil
}

func (r *Repository) Create(book *Book) (*Book, error) {
	ctx := context.Background()

	book.CreatedAt = time.Now()
	book.UpdatedAt = time.Now()

	params := book.ToSqlcCreateParams()
	createdBook, err := r.queries.CreateBook(ctx, params)
	if err != nil {
		return nil, err
	}

	return FromSqlcBook(createdBook), nil
}

func (r *Repository) Read(id uuid.UUID) (*Book, error) {
	ctx := context.Background()
	sqlcBook, err := r.queries.GetBook(ctx, id)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, pgx.ErrNoRows
		}
		return nil, err
	}

	return FromSqlcBook(sqlcBook), nil
}

func (r *Repository) Update(book *Book) (int64, error) {
	ctx := context.Background()

	book.UpdatedAt = time.Now()
	params := book.ToSqlcUpdateParams()

	err := r.queries.UpdateBook(ctx, params)
	if err != nil {
		return 0, err
	}

	rowsAffected, err := r.queries.GetUpdateRowsAffected(ctx, book.ID)
	if err != nil {
		return 0, err
	}

	return rowsAffected, nil
}

func (r *Repository) Delete(id uuid.UUID) (int64, error) {
	ctx := context.Background()

	rowsAffected, err := r.queries.CheckBookExistsForDelete(ctx, id)
	if err != nil {
		return 0, err
	}

	if rowsAffected == 0 {
		return 0, nil
	}

	now := time.Now()
	params := db.DeleteBookParams{
		ID:        id,
		DeletedAt: pgtype.Timestamptz{Time: now, Valid: true},
	}

	err = r.queries.DeleteBook(ctx, params)
	if err != nil {
		return 0, err
	}

	return rowsAffected, nil
}

func (r *Repository) DeleteAll() error {
	ctx := context.Background()
	now := pgtype.Timestamptz{Time: time.Now(), Valid: true}
	return r.queries.DeleteAllBooks(ctx, now)
}

package book

import (
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"myapp/internal/db"
)

type DTO struct {
	ID            string `json:"id"`
	Title         string `json:"title"`
	Author        string `json:"author"`
	PublishedDate string `json:"published_date"`
	ImageURL      string `json:"image_url"`
	Description   string `json:"description"`
}

type Form struct {
	Title         string `json:"title" validate:"required,max=255"`
	Author        string `json:"author" validate:"required,alpha_space,max=255"`
	PublishedDate string `json:"published_date" validate:"required,datetime=2006-01-02"`
	ImageURL      string `json:"image_url" validate:"url"`
	Description   string `json:"description"`
}

type Book struct {
	ID            uuid.UUID
	Title         string
	Author        string
	PublishedDate time.Time
	ImageURL      string
	Description   string
	CreatedAt     time.Time
	UpdatedAt     time.Time
	DeletedAt     *time.Time
}

type Books []*Book

func (b *Book) ToDto() *DTO {
	return &DTO{
		ID:            b.ID.String(),
		Title:         b.Title,
		Author:        b.Author,
		PublishedDate: b.PublishedDate.Format("2006-01-02"),
		ImageURL:      b.ImageURL,
		Description:   b.Description,
	}
}

func (bs Books) ToDto() []*DTO {
	dtos := make([]*DTO, len(bs))
	for i, v := range bs {
		dtos[i] = v.ToDto()
	}

	return dtos
}

func (f *Form) ToModel() *Book {
	pubDate, _ := time.Parse("2006-01-02", f.PublishedDate)

	return &Book{
		Title:         f.Title,
		Author:        f.Author,
		PublishedDate: pubDate,
		ImageURL:      f.ImageURL,
		Description:   f.Description,
	}
}

func FromSqlcBook(sqlcBook db.Books) *Book {
	var deletedAt *time.Time
	if sqlcBook.DeletedAt.Valid {
		deletedAt = &sqlcBook.DeletedAt.Time
	}

	var imageURL string
	if sqlcBook.ImageUrl.Valid {
		imageURL = sqlcBook.ImageUrl.String
	}

	var description string
	if sqlcBook.Description.Valid {
		description = sqlcBook.Description.String
	}

	return &Book{
		ID:            sqlcBook.ID,
		Title:         sqlcBook.Title,
		Author:        sqlcBook.Author,
		PublishedDate: sqlcBook.PublishedDate.Time,
		ImageURL:      imageURL,
		Description:   description,
		CreatedAt:     sqlcBook.CreatedAt.Time,
		UpdatedAt:     sqlcBook.UpdatedAt.Time,
		DeletedAt:     deletedAt,
	}
}

func (b *Book) ToSqlcCreateParams() db.CreateBookParams {
	var imageURL pgtype.Text
	if b.ImageURL != "" {
		imageURL = pgtype.Text{String: b.ImageURL, Valid: true}
	}

	var description pgtype.Text
	if b.Description != "" {
		description = pgtype.Text{String: b.Description, Valid: true}
	}

	return db.CreateBookParams{
		ID:            b.ID,
		Title:         b.Title,
		Author:        b.Author,
		PublishedDate: pgtype.Date{Time: b.PublishedDate, Valid: true},
		ImageUrl:      imageURL,
		Description:   description,
		CreatedAt:     pgtype.Timestamp{Time: b.CreatedAt, Valid: true},
		UpdatedAt:     pgtype.Timestamp{Time: b.UpdatedAt, Valid: true},
	}
}

func (b *Book) ToSqlcUpdateParams() db.UpdateBookParams {
	var imageURL pgtype.Text
	if b.ImageURL != "" {
		imageURL = pgtype.Text{String: b.ImageURL, Valid: true}
	}

	var description pgtype.Text
	if b.Description != "" {
		description = pgtype.Text{String: b.Description, Valid: true}
	}

	return db.UpdateBookParams{
		ID:            b.ID,
		Title:         b.Title,
		Author:        b.Author,
		PublishedDate: pgtype.Date{Time: b.PublishedDate, Valid: true},
		ImageUrl:      imageURL,
		Description:   description,
		UpdatedAt:     pgtype.Timestamp{Time: b.UpdatedAt, Valid: true},
	}
}

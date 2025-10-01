package authorization

import (
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"myapp/internal/db"
)

type UserDTO struct {
	ID          string `json:"id"`
	Email       string `json:"email"`
	FirstName   string `json:"firstName"`
	LastName    string `json:"lastName,omitempty"`
	AvatarURL   string `json:"avatarUrl,omitempty"`
	PhoneNumber string `json:"phoneNumber"`
	IsVerified  bool   `json:"isVerified"`
}

type RegisterForm struct {
	Email       string `json:"email" validate:"required,email,max=255"`
	Password    string `json:"password" validate:"required,min=8,max=255"`
	FirstName   string `json:"firstName" validate:"required,alpha_space,max=100"`
	LastName    string `json:"lastName" validate:"omitempty,alpha_space,max=100"`
	PhoneNumber string `json:"phoneNumber" validate:"required,phone_number"`
}

type VerifyOTPForm struct {
	UserID string `json:"userId" validate:"required,uuid"`
	OTP    string `json:"otp" validate:"required,len=6,numeric"`
}

type ResendOTPForm struct {
	UserID string `json:"userId" validate:"required,uuid"`
}

type RegisterResponseDTO struct {
	ID      string `json:"id"`
	Message string `json:"message"`
}

type User struct {
	ID           uuid.UUID
	Email        string
	PasswordHash string
	FirstName    string
	LastName     *string
	AvatarURL    *string
	PhoneNumber  string
	IsVerified   bool
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (u *User) ToDTO() *UserDTO {
	dto := &UserDTO{
		ID:          u.ID.String(),
		Email:       u.Email,
		FirstName:   u.FirstName,
		PhoneNumber: u.PhoneNumber,
		IsVerified:  u.IsVerified,
	}

	if u.LastName != nil {
		dto.LastName = *u.LastName
	}

	if u.AvatarURL != nil {
		dto.AvatarURL = *u.AvatarURL
	}

	return dto
}

func (f *RegisterForm) ToModel() *User {
	user := &User{
		Email:       f.Email,
		FirstName:   f.FirstName,
		PhoneNumber: f.PhoneNumber,
		IsVerified:  false, // New users start unverified
	}

	if f.LastName != "" {
		user.LastName = &f.LastName
	}

	return user
}

func FromSqlcUser(sqlcUser db.Users) *User {
	user := &User{
		ID:           sqlcUser.ID,
		Email:        sqlcUser.Email,
		PasswordHash: sqlcUser.PasswordHash,
		FirstName:    sqlcUser.FirstName,
		PhoneNumber:  sqlcUser.PhoneNumber,
		IsVerified:   sqlcUser.IsVerified,
		CreatedAt:    sqlcUser.CreatedAt.Time,
		UpdatedAt:    sqlcUser.UpdatedAt.Time,
	}

	if sqlcUser.SecondName.Valid {
		user.LastName = &sqlcUser.SecondName.String
	}

	if sqlcUser.AvatarUrl.Valid {
		user.AvatarURL = &sqlcUser.AvatarUrl.String
	}

	return user
}

func (u *User) ToSqlcCreateParams() db.CreateUserParams {
	var secondName pgtype.Text
	if u.LastName != nil {
		secondName = pgtype.Text{String: *u.LastName, Valid: true}
	}

	var avatarURL pgtype.Text
	if u.AvatarURL != nil {
		avatarURL = pgtype.Text{String: *u.AvatarURL, Valid: true}
	}

	return db.CreateUserParams{
		ID:           u.ID,
		Email:        u.Email,
		PasswordHash: u.PasswordHash,
		FirstName:    u.FirstName,
		SecondName:   secondName,
		AvatarUrl:    avatarURL,
		PhoneNumber:  u.PhoneNumber,
		IsVerified:   u.IsVerified,
		CreatedAt:    pgtype.Timestamp{Time: u.CreatedAt, Valid: true},
		UpdatedAt:    pgtype.Timestamp{Time: u.UpdatedAt, Valid: true},
	}
}

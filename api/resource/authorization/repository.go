package authorization

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"myapp/internal/db"
	"myapp/util/dberr"
)

type UserRepository interface {
	Create(user *User) (*User, error)
	GetByEmail(email string) (*User, error)
	GetByPhoneNumber(phoneNumber string) (*User, error)
	GetByID(id string) (*User, error)
	UpdateVerificationStatus(userID string, isVerified bool) error
	CreateOTP(userOTP *UserOTP) (*UserOTP, error)
	GetActiveOTPByUserID(userID string) (*UserOTP, error)
	DeleteOTPByUserID(userID string) error
}

type userRepository struct {
	queries *db.Queries
}

func NewUserRepository(dbConn *pgx.Conn) UserRepository {
	return &userRepository{
		queries: db.New(dbConn),
	}
}

func (r *userRepository) Create(user *User) (*User, error) {
	ctx := context.Background()

	params := user.ToSqlcCreateParams()
	createdUser, err := r.queries.CreateUser(ctx, params)
	if err != nil {
		// Translate the error before it leaves the data access layer.
		return nil, dberr.Translate(err)
	}

	return FromSqlcUser(createdUser), nil
}

func (r *userRepository) GetByEmail(email string) (*User, error) {
	ctx := context.Background()
	sqlcUser, err := r.queries.GetUserByEmail(ctx, email)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, pgx.ErrNoRows
		}
		return nil, dberr.Translate(err)
	}

	return FromSqlcUser(sqlcUser), nil
}

func (r *userRepository) GetByPhoneNumber(phoneNumber string) (*User, error) {
	ctx := context.Background()
	sqlcUser, err := r.queries.GetUserByPhoneNumber(ctx, phoneNumber)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, pgx.ErrNoRows
		}
		return nil, dberr.Translate(err)
	}

	return FromSqlcUser(sqlcUser), nil
}

func (r *userRepository) GetByID(id string) (*User, error) {
	ctx := context.Background()
	userID, err := uuid.Parse(id)
	if err != nil {
		return nil, err
	}

	sqlcUser, err := r.queries.GetUserByID(ctx, userID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, pgx.ErrNoRows
		}
		return nil, dberr.Translate(err)
	}

	return FromSqlcUser(sqlcUser), nil
}

func (r *userRepository) UpdateVerificationStatus(userID string, isVerified bool) error {
	ctx := context.Background()
	userUUID, err := uuid.Parse(userID)
	if err != nil {
		return err
	}

	params := db.UpdateUserVerificationStatusParams{
		ID:         userUUID,
		IsVerified: isVerified,
		UpdatedAt:  pgtype.Timestamp{Time: time.Now(), Valid: true},
	}

	err = r.queries.UpdateUserVerificationStatus(ctx, params)
	if err != nil {
		return dberr.Translate(err)
	}
	return nil
}

func (r *userRepository) CreateOTP(userOTP *UserOTP) (*UserOTP, error) {
	ctx := context.Background()

	params := userOTP.ToSqlcCreateParams()
	createdOTP, err := r.queries.CreateOTP(ctx, params)
	if err != nil {
		return nil, dberr.Translate(err)
	}

	return FromSqlcUserOTP(createdOTP), nil
}

func (r *userRepository) GetActiveOTPByUserID(userID string) (*UserOTP, error) {
	ctx := context.Background()
	userUUID, err := uuid.Parse(userID)
	if err != nil {
		return nil, err
	}

	sqlcOTP, err := r.queries.GetActiveOTPByUserID(ctx, userUUID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, pgx.ErrNoRows
		}
		return nil, dberr.Translate(err)
	}

	return FromSqlcUserOTP(sqlcOTP), nil
}

func (r *userRepository) DeleteOTPByUserID(userID string) error {
	ctx := context.Background()
	userUUID, err := uuid.Parse(userID)
	if err != nil {
		return err
	}

	err = r.queries.DeleteOTPByUserID(ctx, userUUID)
	if err != nil {
		return dberr.Translate(err)
	}
	return nil
}
